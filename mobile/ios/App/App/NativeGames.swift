import Capacitor
import UIKit

/// A game the app draws itself instead of the web view: a match screen in Metal, with the phone's own
/// sound and touch. The site still owns the room, the rules the server checks and everything around the
/// match; the game's web code opens the native screen with `playNative` and gets its answer back.
///
/// The app doesn't know its games' names. A game lives in `App/App/Games/<id>/` and has one class, named
/// for Objective-C `GNNativeGame_<id>`, that the app looks up by the id the site asks for:
///
///     @objc(GNNativeGame_quiz) final class QuizGame: NSObject, NativeGame { … }
///
/// Everything else a game declares stays inside a namespace of its own (`enum Quiz { … }`): every game
/// compiles into the same module.
@objc public protocol NativeGame: AnyObject {
	init()

	/// Goes up when the native side changes in a way the game's web code has to know about (a new field in
	/// the config or the result). The web code asks for it before it plays.
	static var stageVersion: Int { get }

	/// The game's full-screen stage. `config` is what the game's web code sent, `emit` sends it an event
	/// while the stage is open (progress worth saving), and `finish` closes the stage and answers the call.
	/// The stage calls `finish` exactly once, also when the person leaves early.
	func makeStage(config: [String: Any], emit: @escaping ([String: Any]) -> Void, finish: @escaping ([String: Any]) -> Void) -> UIViewController
}

enum NativeGames {
	/// The game's class in this build, or nil. Ids are the site's game ids: lower case letters, digits, `_`.
	static func find(_ id: String) -> NativeGame.Type? {
		guard !id.isEmpty, id.count <= 32, id.allSatisfy({ ($0.isLowercase && $0.isLetter && $0.isASCII) || $0.isNumber || $0 == "_" }) else { return nil }
		return NSClassFromString("GNNativeGame_\(id)") as? NativeGame.Type
	}

	/// The stage on screen, if any: one at a time.
	private(set) static weak var open: UIViewController?

	/// Shows the game's stage over `host`. False when the build has no such game or one is already open.
	@discardableResult
	static func play(_ id: String, config: [String: Any], over host: UIViewController, emit: @escaping ([String: Any]) -> Void, finish: @escaping ([String: Any]) -> Void) -> Bool {
		guard open == nil, let type = find(id) else { return false }
		let game = type.init()
		var done = false
		var stage: UIViewController?
		stage = game.makeStage(config: config, emit: emit) { result in
			DispatchQueue.main.async {
				guard !done else { return }
				done = true
				let closing = stage
				stage = nil
				// The answer goes once the site is back in sight, so its result screen isn't drawn under the stage.
				if let closing, closing.presentingViewController != nil {
					closing.dismiss(animated: true) { finish(result) }
				} else {
					finish(result)
				}
			}
		}
		guard let stage else { return false }
		// Over the web view, which stays in the window: its socket and timers keep running under the stage.
		stage.modalPresentationStyle = .overFullScreen
		stage.modalPresentationCapturesStatusBarAppearance = true
		stage.modalTransitionStyle = .crossDissolve
		open = stage
		host.present(stage, animated: true)
		return true
	}
}

extension GamesNightPlugin {
	/// `nativeGame({ game })`: whether this build draws that game, and its native side's version.
	@objc func nativeGame(_ call: CAPPluginCall) {
		guard let type = NativeGames.find(call.getString("game") ?? "") else {
			return call.resolve(["available": false, "version": 0])
		}
		call.resolve(["available": true, "version": type.stageVersion])
	}

	/// `playNative({ game, config })`: opens the game's stage and resolves with its result when it closes.
	/// While it is open, the game's events reach the site as `nativeGameEvent` (`{ game, event }`).
	@objc func playNative(_ call: CAPPluginCall) {
		guard let id = call.getString("game") else { return call.reject("game is required") }
		let config = call.getObject("config") ?? [:]
		DispatchQueue.main.async { [weak self] in
			guard let self, let host = self.bridge?.viewController else { return call.reject("no screen to show the game on") }
			let shown = NativeGames.play(id, config: config, over: host, emit: { [weak self] event in
				guard JSONSerialization.isValidJSONObject(event) else { return }
				self?.notifyListeners("nativeGameEvent", data: ["game": id, "event": event])
			}, finish: { result in
				call.resolve(["result": JSONSerialization.isValidJSONObject(result) ? result : [:]])
			})
			if !shown { call.reject("this build has no native \(id), or a game is already open") }
		}
	}
}

#if DEBUG
extension NativeGames {
	/// A debug build opens a game's stage by itself, with no site, room or server:
	///     xcrun simctl launch booted com.nelsul.gamesnight -nativeGame quiz -nativeGameConfig '{"stage":3}'
	/// What the stage emits and answers goes to the log.
	static func playFromLaunchArguments(over host: UIViewController) {
		// Read from the arguments themselves: UserDefaults would take a JSON object for a property list.
		let args = ProcessInfo.processInfo.arguments
		func value(after flag: String) -> String? {
			guard let i = args.firstIndex(of: flag), i + 1 < args.count else { return nil }
			return args[i + 1]
		}
		guard let id = value(after: "-nativeGame") else { return }
		var config: [String: Any] = [:]
		if let raw = value(after: "-nativeGameConfig"), let data = raw.data(using: .utf8),
			let parsed = try? JSONSerialization.jsonObject(with: data) as? [String: Any] {
			config = parsed
		}
		let shown = play(id, config: config, over: host, emit: { print("nativeGame \(id) event:", $0) }, finish: { print("nativeGame \(id) result:", $0) })
		if !shown { print("nativeGame: this build has no \(id)") }
	}
}
#endif
