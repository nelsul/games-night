import Foundation
import Testing

/// The JSON contract (mobile/README.md): what the server and the site send must decode into the shapes the
/// widgets and the Live Activity read, the way the system decodes it.
struct MatchStateTests {
	/// A Live Activity push, as the server sends it: the system decodes "content-state" with a plain
	/// JSONDecoder.
	@Test func decodesTheServersPush() throws {
		let push = """
		{"aps": {"timestamp": 1797048000, "event": "update", "content-state": {
			"game": "Banco Manaux", "title": "Rodada 7 de 20", "status": "Vez de Ana", "yourTurn": false,
			"rows": [{"label": "Seu saldo", "value": "R$ 1,2 mi"}], "progress": 0.35, "endsAt": 1797048000, "over": false
		}}}
		"""
		struct Push: Decodable {
			struct APS: Decodable {
				let state: MatchAttributes.ContentState
				enum CodingKeys: String, CodingKey { case state = "content-state" }
			}
			let aps: APS
		}
		let s = try JSONDecoder().decode(Push.self, from: Data(push.utf8)).aps.state
		#expect(s.game == "Banco Manaux")
		#expect(s.rows == [.init(label: "Seu saldo", value: "R$ 1,2 mi")])
		#expect(s.progress == 0.35)
		#expect(!s.yourTurn && !s.over)
		// Unix seconds, not seconds since 2001 (what a Date would decode as).
		#expect(s.deadline == Date(timeIntervalSince1970: 1_797_048_000))
	}

	@Test func nullsAndMissingKeysHaveTheirMeaning() throws {
		let s = try JSONDecoder().decode(MatchAttributes.ContentState.self, from: Data("""
		{"game": "Escala", "title": "Partida em andamento", "progress": null, "endsAt": null}
		""".utf8))
		#expect(s.status == "" && s.rows.isEmpty && !s.yourTurn && !s.over)
		#expect(s.progress == nil && s.deadline == nil)
	}

	@Test func turnsStaleAnHourOnOrWhenTheTimerEnds() {
		let now = Date(timeIntervalSince1970: 1_797_048_000)
		func state(endsAt: Double?) -> MatchAttributes.ContentState {
			.init(game: "g", title: "t", status: "s", yourTurn: true, rows: [], progress: nil, endsAt: endsAt, over: false)
		}
		#expect(state(endsAt: nil).staleDate(from: now) == now.addingTimeInterval(3600))
		#expect(state(endsAt: 1_797_048_060).staleDate(from: now) == now.addingTimeInterval(3600))
		#expect(state(endsAt: 1_797_048_000 + 2 * 3600).staleDate(from: now) == now.addingTimeInterval(2 * 3600))
	}

	@Test func encodesTheSameKeys() throws {
		let s = MatchAttributes.ContentState(game: "g", title: "t", status: "s", yourTurn: true, rows: [], progress: 0.5, endsAt: 10, over: false)
		let keys = try #require(JSONSerialization.jsonObject(with: JSONEncoder().encode(s)) as? [String: Any]).keys
		#expect(Set(keys) == ["game", "title", "status", "yourTurn", "rows", "progress", "endsAt", "over"])
	}
}

struct WidgetDataTests {
	@Test func decodesTheContractsExample() throws {
		let d = try JSONDecoder().decode(WidgetData.self, from: Data("""
		{"updatedAt": "2026-12-11T22:10:00Z",
		 "santa": {"id": "uuid", "name": "Natal da Família", "exchangeOn": "2026-12-24", "drawn": true},
		 "match": {"room": "WJT2", "game": "Banco Manaux", "gameId": "manaux", "status": "playing", "yourTurn": true, "line": "Rodada 7 de 20 · Vez de Ana"},
		 "inbox": 2}
		""".utf8))
		#expect(d.santa?.name == "Natal da Família")
		#expect(d.match?.room == "WJT2" && d.match?.yourTurn == true)
		#expect(d.inbox == 2)
	}

	@Test func nullsAndMissingKeys() throws {
		let d = try JSONDecoder().decode(WidgetData.self, from: Data(#"{"santa": null, "match": null}"#.utf8))
		#expect(d.santa == nil && d.match == nil && d.inbox == 0)
		// A Santa or match without what identifies it is no Santa or match.
		#expect(throws: DecodingError.self) {
			try JSONDecoder().decode(WidgetData.self, from: Data(#"{"santa": {"name": "x"}}"#.utf8))
		}
	}

	@Test func hidesAMatchTwelveHoursOld() throws {
		let match = WidgetData.Match(room: "WJT2", game: "Banco Manaux", gameId: "manaux", status: "playing", yourTurn: true, line: "")
		let santa = WidgetData.Santa(id: "1", name: "n", exchangeOn: "2026-12-24", drawn: true)
		let data = WidgetData(updatedAt: "2026-12-11T22:10:00Z", santa: santa, match: match, inbox: 2)
		let at = Date(timeIntervalSince1970: 1_797_027_000)  // 2026-12-11T22:10:00Z
		#expect(data.updated == at)
		#expect(data.matchHiddenAt == at.addingTimeInterval(12 * 3600))
		#expect(data.shown(at: at.addingTimeInterval(3600)) == data)
		#expect(data.shown(at: at.addingTimeInterval(12 * 3600 - 1)).match == match)
		// From then on only the match goes: the Santa and the inbox stay.
		let old = data.shown(at: at.addingTimeInterval(12 * 3600))
		#expect(old.match == nil && old.santa == santa && old.inbox == 2)
		#expect(data.shown(at: at.addingTimeInterval(13 * 3600)).match == nil)
	}

	@Test func agesTheSitesDatesAndKeepsUndatedMatches() {
		let match = WidgetData.Match(room: "WJT2", game: "g", gameId: "", status: "lobby", yourTurn: false, line: "")
		let at = Date(timeIntervalSince1970: 1_797_027_000)
		// The site's own snapshot (clearWidget) has milliseconds.
		#expect(WidgetData(updatedAt: "2026-12-11T22:10:00.000Z", santa: nil, match: match, inbox: 0).updated == at)
		// No date to age it by: the match stays, as on Android.
		for updatedAt in ["", "ontem"] {
			let data = WidgetData(updatedAt: updatedAt, santa: nil, match: match, inbox: 0)
			#expect(data.matchHiddenAt == nil)
			#expect(data.shown(at: at.addingTimeInterval(30 * 24 * 3600)).match == match)
		}
		// No match: nothing to hide, so no extra timeline entry.
		#expect(WidgetData(updatedAt: "2026-12-11T22:10:00Z", santa: nil, match: nil, inbox: 0).matchHiddenAt == nil)
	}

	@Test func countsTheDaysInThePhonesCalendar() throws {
		var calendar = Calendar(identifier: .gregorian)
		calendar.timeZone = try #require(TimeZone(identifier: "America/Sao_Paulo"))
		// 23:30 on Dec 23 in Brasília: tomorrow is the 24th, whatever the UTC date.
		let now = try #require(calendar.date(from: DateComponents(year: 2026, month: 12, day: 23, hour: 23, minute: 30)))
		func santa(_ day: String) -> WidgetData.Santa { .init(id: "1", name: "n", exchangeOn: day, drawn: true) }
		#expect(santa("2026-12-23").daysLeft(from: now, calendar: calendar) == 0)
		#expect(santa("2026-12-24").daysLeft(from: now, calendar: calendar) == 1)
		#expect(santa("2027-01-06").daysLeft(from: now, calendar: calendar) == 14)
		#expect(santa("2026-12-22").daysLeft(from: now, calendar: calendar) == nil)
		#expect(santa("24/12/2026").daysLeft(from: now, calendar: calendar) == nil)
	}
}
