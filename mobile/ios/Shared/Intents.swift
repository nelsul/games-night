import AppIntents
import Foundation

// Siri, Spotlight, the Shortcuts app, the Action button and the Control Center control (MatchControl) open
// the app on one of its pages. They run in the app (supportedModes .foreground) and hand the page to the site
// as an opened gamesnight:// link, the way the widgets do. Compiled into the widget extension too, so the
// control can name its intent; the app is what runs it.

/// "Minha partida": the match I'm in (from the widgets' snapshot), else my rooms.
struct OpenMatchIntent: AppIntent {
	static let title: LocalizedStringResource = "Abrir minha partida"
	static let description = IntentDescription("Abre a partida em que você está no Games Night.")
	static let supportedModes: IntentModes = .foreground

	@MainActor
	func perform() async throws -> some IntentResult {
		AppPages.open(AppPages.matchPath(WidgetStore.load()?.shown(at: Date())))
		return .result()
	}
}

/// "Entrar numa sala": the room with the code, or the page that asks for one.
struct JoinRoomIntent: AppIntent {
	static let title: LocalizedStringResource = "Entrar numa sala"
	static let description = IntentDescription("Entra numa sala do Games Night pelo código de 4 letras.")
	static let supportedModes: IntentModes = .foreground

	@Parameter(title: "Código", description: "As 4 letras da sala, como WJT2.")
	var code: String?

	@MainActor
	func perform() async throws -> some IntentResult {
		AppPages.open(AppPages.roomPath(code: code))
		return .result()
	}
}

/// "Amigo oculto": the soonest exchange's group, else the list of groups.
struct OpenSantaIntent: AppIntent {
	static let title: LocalizedStringResource = "Abrir amigo oculto"
	static let description = IntentDescription("Abre o amigo oculto com a próxima troca de presentes.")
	static let supportedModes: IntentModes = .foreground

	@MainActor
	func perform() async throws -> some IntentResult {
		let santa = WidgetStore.load()?.santa
		AppPages.open(santa.map { "amigo-oculto/\($0.id)" } ?? "amigo-oculto")
		return .result()
	}
}

/// Pages an intent opens. The app hands them to the site once its web view exists (deliver); until then, as
/// on a launch the intent caused, the page waits.
@MainActor
enum AppPages {
	private static var deliver: ((URL) -> Void)?
	private static var pending: URL?

	/// A page of the site, like "sala/WJT2"; "" is the start page.
	static func open(_ path: String) {
		guard let url = URL(string: "gamesnight:///" + path) else { return }
		if let deliver {
			deliver(url)
		} else {
			pending = url
		}
	}

	/// The web view is up: pages go to it from now on, starting with any that waited.
	static func ready(_ deliver: @escaping (URL) -> Void) {
		self.deliver = deliver
		if let url = pending {
			pending = nil
			deliver(url)
		}
	}

	nonisolated static func matchPath(_ data: WidgetData?) -> String {
		data?.match.map { "sala/\($0.room)" } ?? "salas"
	}

	/// The room for a code someone typed or said ("wjt 2" works), else the page that asks for the code.
	nonisolated static func roomPath(code: String?) -> String {
		let alphabet = Set("ABCDEFGHJKMNPQRSTUVWXYZ23456789")
		let code = (code ?? "").uppercased().filter { !$0.isWhitespace && $0 != "-" }
		guard code.count == 4, code.allSatisfy(alphabet.contains) else { return "codigo" }
		return "sala/\(code)"
	}
}
