import AppIntents

/// What Siri, Spotlight and the Shortcuts app offer without any setup (Shared/Intents.swift).
struct GamesNightShortcuts: AppShortcutsProvider {
	static var appShortcuts: [AppShortcut] {
		AppShortcut(intent: OpenMatchIntent(), phrases: [
			"Abrir minha partida no \(.applicationName)",
			"Minha partida no \(.applicationName)",
			"É minha vez no \(.applicationName)?"
		], shortTitle: "Minha partida", systemImageName: "dice.fill")
		AppShortcut(intent: JoinRoomIntent(), phrases: [
			"Entrar numa sala do \(.applicationName)",
			"Entrar com código no \(.applicationName)"
		], shortTitle: "Entrar com código", systemImageName: "number.square")
		AppShortcut(intent: OpenSantaIntent(), phrases: [
			"Abrir amigo oculto no \(.applicationName)",
			"Amigo oculto no \(.applicationName)"
		], shortTitle: "Amigo oculto", systemImageName: "gift.fill")
	}
}
