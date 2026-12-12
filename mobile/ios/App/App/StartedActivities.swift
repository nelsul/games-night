import ActivityKit
import Foundation
import UIKit

/// Live Activities the server started by push (a match began while the app was closed). Each reports its own
/// push token, with the key that came in its attributes, so the server can keep it up to date. iOS wakes the
/// app in the background for this, before any web view (and so any session) exists: it runs from launch, and
/// the key is all the proof it needs (POST /api/live-activities).
@MainActor
final class StartedActivities {
	static let shared = StartedActivities()

	private var watching: Set<String> = []
	private var started = false

	func start() {
		guard !started else { return }
		started = true
		Activity<MatchAttributes>.activities.forEach(watch)
		Task {
			for await activity in Activity<MatchAttributes>.activityUpdates {
				watch(activity)
			}
		}
	}

	private func watch(_ activity: Activity<MatchAttributes>) {
		guard let key = activity.attributes.key, watching.insert(activity.id).inserted else { return }
		Task {
			defer { watching.remove(activity.id) }
			// The app already shows this room's match (the site started it as the push arrived): one is enough,
			// and the server keeps that one up to date.
			let room = activity.attributes.room
			if Activity<MatchAttributes>.activities.contains(where: { $0.attributes.key == nil && $0.attributes.room == room && Self.isOn($0) }) {
				await activity.end(nil, dismissalPolicy: .immediate)
				return
			}
			for await data in activity.pushTokenUpdates {
				if await report(key: key, token: data.hexString) == .over {
					// The match ended before the server knew this activity: nothing else would ever end it.
					await activity.end(nil, dismissalPolicy: .immediate)
					return
				}
			}
		}
	}

	private enum Outcome { case kept, over, failed }

	/// A few tries: a phone just woken may still be getting its connection back. All within the little
	/// background time iOS gives, which it may cut short.
	private func report(key: String, token: String) async -> Outcome {
		guard let request = Self.request(site: Site.url, key: key, token: token) else { return .failed }
		let time = BackgroundTime(name: "Live Activity token")
		defer { time.end() }
		for attempt in 0..<3 {
			if attempt > 0 {
				try? await Task.sleep(for: .seconds(attempt))
			}
			guard let (_, response) = try? await URLSession.shared.data(for: request),
				let status = (response as? HTTPURLResponse)?.statusCode
			else { continue }
			if status == 404 { return .over }
			if status < 500 { return .kept }
		}
		return .failed
	}

	private static func isOn(_ activity: Activity<MatchAttributes>) -> Bool {
		activity.activityState == .active || activity.activityState == .stale
	}

	nonisolated static func request(site: URL, key: String, token: String) -> URLRequest? {
		guard let body = try? JSONEncoder().encode(["key": key, "token": token]) else { return nil }
		var request = URLRequest(url: site.appending(path: "api/live-activities"), timeoutInterval: 8)
		request.httpMethod = "POST"
		request.setValue("application/json", forHTTPHeaderField: "Content-Type")
		request.httpBody = body
		return request
	}
}

/// A little time to finish in the background, handed back when done or when iOS asks for it.
@MainActor
private final class BackgroundTime {
	private var id = UIBackgroundTaskIdentifier.invalid

	init(name: String) {
		id = UIApplication.shared.beginBackgroundTask(withName: name) { [weak self] in
			MainActor.assumeIsolated { self?.end() }
		}
	}

	func end() {
		guard id != .invalid else { return }
		UIApplication.shared.endBackgroundTask(id)
		id = .invalid
	}
}

/// The site the app opens: capacitor.config.json's server.url (a dev build's GN_APP_URL), else the real one.
enum Site {
	static let url: URL = {
		guard let file = Bundle.main.url(forResource: "capacitor.config", withExtension: "json") else { return production }
		return url(config: try? Data(contentsOf: file)) ?? production
	}()

	static let production = URL(string: "https://gamesnight.nelsul.com")!

	static func url(config: Data?) -> URL? {
		guard let config,
			let json = try? JSONSerialization.jsonObject(with: config) as? [String: Any],
			let server = json["server"] as? [String: Any],
			let text = server["url"] as? String,
			let url = URL(string: text), url.scheme == "https" || url.scheme == "http"
		else { return nil }
		return url
	}
}

extension Data {
	/// A push token as APNs takes it.
	var hexString: String { map { String(format: "%02x", $0) }.joined() }
}
