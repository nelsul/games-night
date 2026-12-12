import Foundation

/// What the widgets show: the same JSON on iOS and Android, built by the server (GET /api/me/widget).
/// The site hands it to GamesNight.setWidgetData, the app saves it in the App Group, and the widgets
/// read it from there. Widgets never use the network or the session.
struct WidgetData: Codable, Equatable {
	/// The soonest Secret Santa exchange, today or later, among the groups I belong to. Never who drew whom.
	struct Santa: Codable, Equatable {
		var id: String
		var name: String
		/// A calendar day, yyyy-MM-dd: widgets count the days left in the phone's own calendar.
		var exchangeOn: String
		var drawn: Bool
	}

	/// A match I'm in, in the lobby or being played.
	struct Match: Codable, Equatable {
		var room: String
		var game: String
		var gameId: String
		/// "lobby" or "playing".
		var status: String
		var yourTurn: Bool
		/// e.g. "Rodada 7 de 20 · Vez de Ana".
		var line: String
	}

	var updatedAt: String
	var santa: Santa?
	var match: Match?
	/// Pending invites (rooms, Secret Santa) and friend requests.
	var inbox: Int
}

// Lenient where a missing field has an obvious meaning, so a server that adds or drops one doesn't
// blank the widgets. Kept in extensions so the memberwise initializers stay.
extension WidgetData {
	init(from decoder: Decoder) throws {
		let c = try decoder.container(keyedBy: CodingKeys.self)
		updatedAt = try c.decodeIfPresent(String.self, forKey: .updatedAt) ?? ""
		santa = try c.decodeIfPresent(Santa.self, forKey: .santa)
		match = try c.decodeIfPresent(Match.self, forKey: .match)
		inbox = try c.decodeIfPresent(Int.self, forKey: .inbox) ?? 0
	}
}

// A match in the snapshot goes stale: only the app refreshes the snapshot, so with the app closed the
// widgets would say "Sua vez!" about a match long over. Same rule as Android's Widgets.freshMatch.
extension WidgetData {
	/// How long the snapshot's match is shown: the server drops rooms idle this long from it too.
	static let matchShownFor: TimeInterval = 12 * 60 * 60

	/// updatedAt as a date: the server's "2026-12-11T22:10:00Z", or the site's own toISOString(), with
	/// milliseconds. Nil when missing or unreadable.
	var updated: Date? {
		let f = ISO8601DateFormatter()
		if let date = f.date(from: updatedAt) { return date }
		f.formatOptions.insert(.withFractionalSeconds)
		return f.date(from: updatedAt)
	}

	/// When the match stops being shown; nil when there is none, or no date to age it by (then it stays).
	var matchHiddenAt: Date? {
		guard match != nil, let updated else { return nil }
		return updated.addingTimeInterval(Self.matchShownFor)
	}

	/// The snapshot as the widgets show it at `date`: without its match from matchHiddenAt on.
	func shown(at date: Date) -> WidgetData {
		guard let hidden = matchHiddenAt, date >= hidden else { return self }
		var data = self
		data.match = nil
		return data
	}
}

extension WidgetData.Santa {
	init(from decoder: Decoder) throws {
		let c = try decoder.container(keyedBy: CodingKeys.self)
		id = try c.decode(String.self, forKey: .id)
		name = try c.decode(String.self, forKey: .name)
		exchangeOn = try c.decode(String.self, forKey: .exchangeOn)
		drawn = try c.decodeIfPresent(Bool.self, forKey: .drawn) ?? false
	}

	/// Days from `now` to the exchange, in the phone's calendar: 0 on the day, nil once it's past (the
	/// widgets then show nothing) or when the date can't be read.
	func daysLeft(from now: Date, calendar: Calendar = .current) -> Int? {
		let parts = exchangeOn.split(separator: "-").compactMap { Int($0) }
		guard parts.count == 3,
			let day = calendar.date(from: DateComponents(year: parts[0], month: parts[1], day: parts[2])),
			let n = calendar.dateComponents([.day], from: calendar.startOfDay(for: now), to: day).day, n >= 0
		else { return nil }
		return n
	}
}

extension WidgetData.Match {
	init(from decoder: Decoder) throws {
		let c = try decoder.container(keyedBy: CodingKeys.self)
		room = try c.decode(String.self, forKey: .room)
		game = try c.decode(String.self, forKey: .game)
		gameId = try c.decodeIfPresent(String.self, forKey: .gameId) ?? ""
		status = try c.decodeIfPresent(String.self, forKey: .status) ?? "playing"
		yourTurn = try c.decodeIfPresent(Bool.self, forKey: .yourTurn) ?? false
		line = try c.decodeIfPresent(String.self, forKey: .line) ?? ""
	}
}

/// The snapshot's file in the App Group the app and the widgets share. Without that capability (a build
/// signed without it) there is no folder: saving fails and the widgets show their empty state.
enum WidgetStore {
	static let group = "group.com.nelsul.gamesnight"

	static var url: URL? {
		FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: group)?.appendingPathComponent("widget.json")
	}

	static func load() -> WidgetData? {
		guard let url, let data = try? Data(contentsOf: url) else { return nil }
		return try? JSONDecoder().decode(WidgetData.self, from: data)
	}

	static func save(_ snapshot: WidgetData) throws {
		guard let url else { throw CocoaError(.fileNoSuchFile) }
		try JSONEncoder().encode(snapshot).write(to: url, options: .atomic)
	}
}
