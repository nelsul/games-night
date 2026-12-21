import SwiftUI
import Capacitor
import UserNotifications

public struct CapacitorView: UIViewControllerRepresentable {
	public func makeUIViewController(context: Context) -> CAPBridgeViewController {
		BridgeViewController()
	}

	public func updateUIViewController(_ vc: CAPBridgeViewController, context: Context) {}
}

/// Capacitor's web view plus the app's own plugin. npm plugins are found by class name from
/// capacitor.config.json; a plugin that lives in the app has to be registered by hand. Also keeps
/// cancelled navigations from opening the offline page (CancelledNavigationFilter).
class BridgeViewController: CAPBridgeViewController {
	/// Held here: a web view keeps its navigation delegate weakly.
	private var navigationFilter: CancelledNavigationFilter?

	override func capacitorDidLoad() {
		bridge?.registerPluginInstance(GamesNightPlugin())
		if let webView, let capacitor = webView.navigationDelegate {
			let filter = CancelledNavigationFilter(forwardingTo: capacitor)
			navigationFilter = filter
			webView.navigationDelegate = filter
		}
		// Pages Siri, Spotlight or the control asked for reach the site as opened links, like the widgets' taps.
		AppPages.ready { SceneDelegateProxy.shared.handle(openURL: $0) }
		// The bridge is Capacitor's notification delegate now: pass it the push that launched the app.
		// The push plugin keeps the event until the site listens.
		if let response = LaunchNotification.shared.take() {
			bridge?.notificationRouter.userNotificationCenter(.current(), didReceive: response) {}
		}
	}

	#if DEBUG
	private var askedForNativeGame = false

	override func viewDidAppear(_ animated: Bool) {
		super.viewDidAppear(animated)
		guard !askedForNativeGame else { return }
		askedForNativeGame = true
		NativeGames.playFromLaunchArguments(over: self)
	}
	#endif
}
