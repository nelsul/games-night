import ActivityKit
import Foundation

/// A match on the lock screen and in the Dynamic Island. The app starts, updates and ends it for the
/// site (GamesNightPlugin); the server starts it by push when a match begins with the app closed, and
/// updates it by push while the app sleeps (topic com.nelsul.gamesnight.push-type.liveactivity); the
/// widget extension draws it (MatchLiveActivity).
struct MatchAttributes: ActivityAttributes {
	/// The match as the whole table may see it: never secrets (roles, hands, who drew whom), at most 4 KB.
	/// It mirrors the server's MatchState key for key: APNs decodes "content-state" with a plain
	/// JSONDecoder into this type.
	struct ContentState: Codable, Hashable {
		struct Row: Codable, Hashable {
			var label: String
			var value: String
		}

		/// The game's display name.
		var game: String
		var title: String
		var status: String
		var yourTurn: Bool
		/// 0 to 4 rows.
		var rows: [Row]
		/// 0...1, or nil.
		var progress: Double?
		/// Unix seconds when the current timer ends, or nil. Not a Date: JSONDecoder counts Dates from 2001.
		var endsAt: Double?
		/// The final state ("Fim de jogo").
		var over: Bool
	}

	var room: String
	var gameId: String
	/// Only in an activity the server started: the key it reports its push token with
	/// (StartedActivities), as the app may be woken for that in the background with no session.
	var key: String?
}

// Lenient like WidgetData: a missing list or flag has an obvious meaning, and an update that fails to
// decode is dropped by the system without a word.
extension MatchAttributes.ContentState {
	init(from decoder: Decoder) throws {
		let c = try decoder.container(keyedBy: CodingKeys.self)
		game = try c.decodeIfPresent(String.self, forKey: .game) ?? ""
		title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
		status = try c.decodeIfPresent(String.self, forKey: .status) ?? ""
		yourTurn = try c.decodeIfPresent(Bool.self, forKey: .yourTurn) ?? false
		rows = try c.decodeIfPresent([Row].self, forKey: .rows) ?? []
		progress = try c.decodeIfPresent(Double.self, forKey: .progress)
		endsAt = try c.decodeIfPresent(Double.self, forKey: .endsAt)
		over = try c.decodeIfPresent(Bool.self, forKey: .over) ?? false
	}

	/// When the current timer ends, if there is one.
	var deadline: Date? { endsAt.map { Date(timeIntervalSince1970: $0) } }

	/// When an activity showing this state turns stale if nothing updates it: an hour from now, or the
	/// timer's end if that's later. A backstop for an `end` that never reached the phone (APNs off, the
	/// app killed): the activity then stops claiming "SUA VEZ" instead of showing it for 8 hours.
	func staleDate(from now: Date) -> Date {
		max(deadline ?? now, now.addingTimeInterval(60 * 60))
	}
}
