import ActivityKit
import Capacitor
import Foundation
import WidgetKit

/// The site's way to what only the app can do: the widgets' snapshot and a match's Live Activity.
/// JS name `GamesNight`, the same API as on Android (mobile/README.md); registered in BridgeViewController.
@objc(GamesNightPlugin)
public class GamesNightPlugin: CAPPlugin, CAPBridgedPlugin {
	public let identifier = "GamesNightPlugin"
	public let jsName = "GamesNight"
	public let pluginMethods: [CAPPluginMethod] = [
		CAPPluginMethod(name: "info", returnType: CAPPluginReturnPromise),
		CAPPluginMethod(name: "setWidgetData", returnType: CAPPluginReturnPromise),
		CAPPluginMethod(name: "startMatch", returnType: CAPPluginReturnPromise),
		CAPPluginMethod(name: "updateMatch", returnType: CAPPluginReturnPromise),
		CAPPluginMethod(name: "endMatch", returnType: CAPPluginReturnPromise),
		// Games the app draws itself: NativeGames.swift.
		CAPPluginMethod(name: "nativeGame", returnType: CAPPluginReturnPromise),
		CAPPluginMethod(name: "playNative", returnType: CAPPluginReturnPromise)
	]

	/// How long a match's final state stays on the lock screen after endMatch.
	private static let finalStateFor: TimeInterval = 15 * 60

	/// The tasks reporting each running activity's push token, by activity id.
	private var tokenTasks: [String: Task<Void, Never>] = [:]
	private var startTokenTask: Task<Void, Never>?
	private let lock = NSLock()

	override public func load() {
		// Activities outlive the app: after a relaunch the server may still need their (new) tokens.
		Self.running().forEach(watchToken)
		// The token that lets the server start a match's activity by push; the site sends it with the phone's
		// push token ('liveStartToken').
		startTokenTask = Task { [weak self] in
			for await data in Activity<MatchAttributes>.pushToStartTokenUpdates {
				self?.notifyListeners("liveStartToken", data: ["token": data.hexString], retainUntilConsumed: true)
			}
		}
	}

	@objc func info(_ call: CAPPluginCall) {
		let live = ActivityAuthorizationInfo().areActivitiesEnabled
		let bundle = Bundle.main.infoDictionary ?? [:]
		call.resolve([
			"platform": "ios",
			"version": bundle["CFBundleShortVersionString"] as? String ?? "",
			"build": bundle["CFBundleVersion"] as? String ?? "",
			"push": true,
			"liveActivities": live,
			"sandbox": Self.sandbox
		])
	}

	@objc func setWidgetData(_ call: CAPPluginCall) {
		guard let json = Self.json(call.getObject("data")),
			let snapshot = try? JSONDecoder().decode(WidgetData.self, from: json)
		else { return call.reject("data is not a WidgetData") }
		// The site sends it on every resume: only a change is worth the widgets' work.
		if WidgetStore.load() == snapshot { return call.resolve() }
		do {
			try WidgetStore.save(snapshot)
		} catch {
			return call.reject("could not save the widget data (no App Group?)", nil, error)
		}
		WidgetCenter.shared.reloadAllTimelines()
		ControlCenter.shared.reloadAllControls()
		call.resolve()
	}

	@objc func startMatch(_ call: CAPPluginCall) {
		guard let room = call.getString("room"), let gameId = call.getString("gameId") else {
			return call.reject("room and gameId are required")
		}
		guard let state = Self.state(call) else { return call.reject("state is not a MatchState under 4 KB") }
		guard ActivityAuthorizationInfo().areActivitiesEnabled else { return call.resolve(["started": false]) }

		let content = ActivityContent(state: state, staleDate: state.staleDate(from: Date()))
		if let activity = Self.running(room).first {
			Task {
				await activity.update(content)
				call.resolve(["started": true])
			}
			return
		}
		let attributes = MatchAttributes(room: room, gameId: gameId)
		do {
			let activity = try Activity.request(attributes: attributes, content: content, pushType: .token)
			watchToken(activity)
			call.resolve(["started": true])
		} catch {
			// Without push (a build signed without aps-environment) the match still shows; it just updates only
			// while the app is open.
			CAPLog.print("GamesNight: Live Activity with push refused (\(error)), trying without")
			if (try? Activity.request(attributes: attributes, content: content, pushType: nil)) != nil {
				call.resolve(["started": true])
			} else {
				call.resolve(["started": false])
			}
		}
	}

	@objc func updateMatch(_ call: CAPPluginCall) {
		guard let room = call.getString("room") else { return call.reject("room is required") }
		guard let state = Self.state(call) else { return call.reject("state is not a MatchState under 4 KB") }
		let activities = Self.running(room)
		let content = ActivityContent(state: state, staleDate: state.staleDate(from: Date()))
		Task {
			for activity in activities {
				await activity.update(content)
			}
			call.resolve()
		}
	}

	@objc func endMatch(_ call: CAPPluginCall) {
		let room = call.getString("room")
		var final: MatchAttributes.ContentState?
		if call.getObject("state") != nil {
			guard let state = Self.state(call) else { return call.reject("state is not a MatchState under 4 KB") }
			final = state
		}
		let activities = room.map { Self.running($0) } ?? Self.running()
		activities.forEach { stopWatching($0.id) }
		Task {
			for activity in activities {
				if let final {
					let until = Date().addingTimeInterval(Self.finalStateFor)
					await activity.end(ActivityContent(state: final, staleDate: nil), dismissalPolicy: .after(until))
				} else {
					await activity.end(nil, dismissalPolicy: .immediate)
				}
			}
			call.resolve()
		}
	}

	// MARK: Live Activity push tokens

	/// Sends the site each token the activity gets ('matchToken'), so the server can update it while the app
	/// sleeps. Kept until a listener takes it: the first token can come before the site listens.
	private func watchToken(_ activity: Activity<MatchAttributes>) {
		let room = activity.attributes.room
		let task = Task { [weak self] in
			for await data in activity.pushTokenUpdates {
				self?.notifyListeners("matchToken", data: ["room": room, "token": data.hexString], retainUntilConsumed: true)
			}
		}
		lock.lock()
		tokenTasks[activity.id]?.cancel()
		tokenTasks[activity.id] = task
		lock.unlock()
	}

	private func stopWatching(_ id: String) {
		lock.lock()
		tokenTasks.removeValue(forKey: id)?.cancel()
		lock.unlock()
	}

	// MARK: Helpers

	/// This app's match activities still on screen: all of them, or one room's.
	private static func running(_ room: String? = nil) -> [Activity<MatchAttributes>] {
		Activity<MatchAttributes>.activities.filter {
			($0.activityState == .active || $0.activityState == .stale) && (room == nil || $0.attributes.room == room)
		}
	}

	/// The call's `state`, decoded the way APNs decodes a push's content-state, so a state that works from
	/// the site works from the server too.
	private static func state(_ call: CAPPluginCall) -> MatchAttributes.ContentState? {
		guard let json = json(call.getObject("state")), json.count <= 4096 else { return nil }
		return try? JSONDecoder().decode(MatchAttributes.ContentState.self, from: json)
	}

	private static func json(_ object: JSObject?) -> Data? {
		guard let object, JSONSerialization.isValidJSONObject(object) else { return nil }
		return try? JSONSerialization.data(withJSONObject: object)
	}

	/// Whether this build's push tokens belong to APNs' sandbox (as in Albums' Push.swift). It follows the
	/// signing, not the build configuration: anything installed from Xcode is signed for development, Release
	/// included, and gets sandbox tokens; TestFlight and the App Store get production ones. Told wrong, the
	/// server pushes to the other host and APNs answers BadDeviceToken.
	static let sandbox: Bool = {
		#if targetEnvironment(simulator)
		return true
		#else
		let url = Bundle.main.url(forResource: "embedded", withExtension: "mobileprovision")
		return isSandbox(provision: url.flatMap { try? Data(contentsOf: $0) })
		#endif
	}()

	/// Only development and ad-hoc builds carry `embedded.mobileprovision` (TestFlight and the App Store
	/// strip it): a signed envelope around a plist whose entitlements name the `aps-environment`.
	static func isSandbox(provision: Data?) -> Bool {
		guard let provision, let start = provision.range(of: Data("<?xml".utf8)),
			let end = provision.range(of: Data("</plist>".utf8), in: start.lowerBound..<provision.endIndex),
			let plist = try? PropertyListSerialization.propertyList(from: provision[start.lowerBound..<end.upperBound], format: nil) as? [String: Any],
			let entitlements = plist["Entitlements"] as? [String: Any]
		else { return false }
		return entitlements["aps-environment"] as? String == "development"
	}
}
