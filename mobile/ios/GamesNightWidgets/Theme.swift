import SwiftUI
import WidgetKit

/// The site's look (web/src/app.css): near-black, the brand red, and a condensed bold display face in
/// place of Bebas Neue.
enum GN {
	static let bg = Color(red: 0x14 / 255, green: 0x14 / 255, blue: 0x14 / 255)
	static let surface = Color(red: 0x2a / 255, green: 0x2a / 255, blue: 0x2a / 255)
	static let red = Color(red: 0xe5 / 255, green: 0x38 / 255, blue: 0x3b / 255)
	static let muted = Color(red: 0xb3 / 255, green: 0xb3 / 255, blue: 0xb3 / 255)

	static func display(_ size: CGFloat) -> Font {
		.system(size: size, weight: .heavy).width(.condensed)
	}

	/// What a tap opens: gamesnight://sala/WJT2 becomes /sala/WJT2 on the site, and gamesnight:/// the start
	/// page (iOS won't open a bare "gamesnight://").
	static func link(_ path: String = "") -> URL? {
		URL(string: path.isEmpty ? "gamesnight:///" : "gamesnight://" + path)
	}
}

/// A filled "SUA VEZ" style tag.
struct Tag: View {
	let text: String
	var color: Color = GN.red

	var body: some View {
		Text(text)
			.font(.system(size: 11, weight: .heavy))
			.padding(.horizontal, 7)
			.padding(.vertical, 3)
			.background(color, in: Capsule())
			.foregroundStyle(.white)
	}
}

extension View {
	/// A home-screen widget's background: containerBackground from iOS 17, where it's required, and a
	/// padded background before, where widgets get no margins of their own.
	@ViewBuilder
	func widgetBackground(_ color: Color, padded: Bool = true) -> some View {
		if #available(iOS 17.0, *) {
			containerBackground(color, for: .widget)
		} else if padded {
			padding(16).frame(maxWidth: .infinity, maxHeight: .infinity).background(color)
		} else {
			background(color)
		}
	}
}

/// "Hoje!", "Falta 1 dia", "Faltam 12 dias".
func daysLabel(_ days: Int) -> String {
	switch days {
	case 0: return "Hoje!"
	case 1: return "Falta 1 dia"
	default: return "Faltam \(days) dias"
	}
}
