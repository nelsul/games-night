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

/// A filled "SUA VEZ" style tag. Where the system draws the widget in one or two tints (tinted and
/// clear home screens, the Watch's Smart Stack) a fill would swallow its own text, so it becomes an
/// outline in the accent tint.
struct Tag: View {
	@Environment(\.widgetRenderingMode) private var mode
	let text: String
	var systemImage: String?
	var color: Color = GN.red

	var body: some View {
		let label = Group {
			if let systemImage {
				Label(text, systemImage: systemImage)
			} else {
				Text(text)
			}
		}
		.font(.system(size: 11, weight: .heavy))
		.padding(.horizontal, 7)
		.padding(.vertical, 3)
		if mode == .fullColor {
			label.background(color, in: Capsule()).foregroundStyle(.white)
		} else {
			label.overlay(Capsule().strokeBorder(lineWidth: 1.5)).widgetAccentable()
		}
	}
}

/// The room's code in a small box ("WJT2"); an outline where the widget is tinted, like Tag.
struct CodeChip: View {
	@Environment(\.widgetRenderingMode) private var mode
	let text: String

	var body: some View {
		let label = Text(text)
			.font(.system(size: 12, weight: .bold, design: .monospaced))
			.padding(.horizontal, 6)
			.padding(.vertical, 2)
		if mode == .fullColor {
			label.background(GN.surface, in: RoundedRectangle(cornerRadius: 4)).foregroundStyle(GN.muted)
		} else {
			label.overlay(RoundedRectangle(cornerRadius: 4).strokeBorder(lineWidth: 1)).opacity(0.8)
		}
	}
}

extension View {
	/// A widget's background. The system leaves it out where it draws its own: the lock screen, StandBy,
	/// and tinted or clear home screens.
	func widgetBackground(_ color: Color) -> some View {
		containerBackground(color, for: .widget)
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
