import Foundation
import Testing

/// A Live Activity the server starts by push, and the pages Siri, Spotlight and the control open.
struct StartedActivityTests {
	/// The push-to-start's "attributes", as the server sends them: the system decodes them with a plain
	/// JSONDecoder, and an activity the app starts itself has no key.
	@Test func decodesTheServersAttributes() throws {
		let a = try JSONDecoder().decode(MatchAttributes.self, from: Data("""
		{"room": "WJT2", "gameId": "manaux", "key": "k3y-from-the-server"}
		""".utf8))
		#expect(a.room == "WJT2" && a.gameId == "manaux" && a.key == "k3y-from-the-server")
		let own = try JSONDecoder().decode(MatchAttributes.self, from: JSONEncoder().encode(MatchAttributes(room: "WJT2", gameId: "manaux")))
		#expect(own.key == nil)
	}

	/// The token goes to the site the app opens, with the key: no cookie needed.
	@Test func reportsTheTokenWithTheKey() throws {
		let request = try #require(StartedActivities.request(site: URL(string: "https://gamesnight.nelsul.com")!, key: "k3y", token: "0f0f"))
		#expect(request.url?.absoluteString == "https://gamesnight.nelsul.com/api/live-activities")
		#expect(request.httpMethod == "POST")
		#expect(request.value(forHTTPHeaderField: "Content-Type") == "application/json")
		let body = try JSONDecoder().decode([String: String].self, from: try #require(request.httpBody))
		#expect(body == ["key": "k3y", "token": "0f0f"])
		#expect(Data([0x0f, 0xa0, 0x01]).hexString == "0fa001")
	}

	/// The site comes from capacitor.config.json (a dev build's GN_APP_URL), else it's the real one.
	@Test func findsTheSite() {
		let dev = Data(#"{"appId": "com.nelsul.gamesnight", "server": {"url": "http://localhost:5173", "errorPath": "offline.html"}}"#.utf8)
		#expect(Site.url(config: dev)?.absoluteString == "http://localhost:5173")
		#expect(Site.url(config: Data(#"{"server": {"url": "file:///etc"}}"#.utf8)) == nil)
		#expect(Site.url(config: Data("{}".utf8)) == nil)
		#expect(Site.url(config: nil) == nil)
		#expect(Site.production.absoluteString == "https://gamesnight.nelsul.com")
	}
}

struct AppPagesTests {
	@Test func opensTheRoomForACode() {
		#expect(AppPages.roomPath(code: "WJT2") == "sala/WJT2")
		#expect(AppPages.roomPath(code: " wjt 2 ") == "sala/WJT2")
		#expect(AppPages.roomPath(code: "wj-t2") == "sala/WJT2")
		// Not a code (O, I and 1 aren't in the alphabet; too short): the page that asks for one.
		#expect(AppPages.roomPath(code: "WOT1") == "codigo")
		#expect(AppPages.roomPath(code: "WJT") == "codigo")
		#expect(AppPages.roomPath(code: nil) == "codigo")
	}

	@Test func opensMyMatchOrMyRooms() {
		let match = WidgetData.Match(room: "WJT2", game: "Banco Manaux", gameId: "manaux", status: "playing", yourTurn: true, line: "")
		#expect(AppPages.matchPath(WidgetData(updatedAt: "", santa: nil, match: match, inbox: 0)) == "sala/WJT2")
		#expect(AppPages.matchPath(WidgetData(updatedAt: "", santa: nil, match: nil, inbox: 0)) == "salas")
		#expect(AppPages.matchPath(nil) == "salas")
	}

	/// A page asked for before the web view exists (a launch the intent caused) waits for it.
	@MainActor @Test func holdsAPageUntilTheWebViewIsUp() {
		AppPages.open("sala/WJT2")
		var opened: [String] = []
		AppPages.ready { opened.append($0.absoluteString) }
		AppPages.open("amigo-oculto")
		#expect(opened == ["gamesnight:///sala/WJT2", "gamesnight:///amigo-oculto"])
	}
}
