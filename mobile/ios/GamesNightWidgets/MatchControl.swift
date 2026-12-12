import AppIntents
import SwiftUI
import WidgetKit

/// "Minha partida" in Control Center, on the lock screen or on the Action button: opens the match I'm in.
/// It names the game, and says when it's my turn, from the widgets' snapshot (reloaded with it).
struct MatchControl: ControlWidget {
	var body: some ControlWidgetConfiguration {
		StaticControlConfiguration(kind: "com.nelsul.gamesnight.match", provider: Provider()) { match in
			ControlWidgetButton(action: OpenMatchIntent()) {
				Label(match?.game ?? "Games Night", systemImage: match?.yourTurn == true ? "dice.fill" : "dice")
				Text(match.map { $0.yourTurn ? "Sua vez!" : "Sala \($0.room)" } ?? "Minhas salas")
			}
		}
		.displayName("Minha partida")
		.description("Abre a partida em que você está no Games Night.")
	}

	struct Provider: ControlValueProvider {
		var previewValue: WidgetData.Match? { WidgetData.sample.match }

		func currentValue() async throws -> WidgetData.Match? {
			WidgetStore.load()?.shown(at: Date()).match
		}
	}
}
