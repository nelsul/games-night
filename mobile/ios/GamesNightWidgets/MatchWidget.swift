import SwiftUI
import WidgetKit

/// "Partida": the match I'm in (game, room, whether it's my turn) and what's waiting in my inbox.
struct MatchWidget: Widget {
	var body: some WidgetConfiguration {
		StaticConfiguration(kind: "match", provider: SnapshotProvider()) { entry in
			MatchWidgetView(entry: entry)
		}
		.configurationDisplayName("Partida")
		.description("A partida em que você está, se é a sua vez, e as novidades.")
		.supportedFamilies([.accessoryRectangular, .systemSmall])
	}
}

struct MatchWidgetView: View {
	@Environment(\.widgetFamily) private var family
	let entry: SnapshotEntry

	private var match: WidgetData.Match? { entry.data?.match }
	private var inbox: Int { entry.data?.inbox ?? 0 }

	var body: some View {
		Group {
			if family == .accessoryRectangular { rectangular } else { small }
		}
		.widgetURL(GN.link(match.map { "sala/\($0.room)" } ?? ""))
	}

	/// "Sua vez!", else the server's line, else where the match is.
	private func line(_ match: WidgetData.Match) -> String {
		if match.yourTurn { return "Sua vez!" }
		if !match.line.isEmpty { return match.line }
		return match.status == "lobby" ? "Esperando começar" : "Em andamento"
	}

	private var inboxText: String { inbox == 1 ? "1 novidade" : "\(inbox) novidades" }

	private var rectangular: some View {
		VStack(alignment: .leading, spacing: 0) {
			if let match {
				Text(match.game).font(.headline).lineLimit(1).minimumScaleFactor(0.8).widgetAccentable()
				Text(line(match))
					.font(.system(size: 15, weight: match.yourTurn ? .bold : .medium))
					.lineLimit(1)
				// The room's code, and what's waiting in the inbox.
				HStack(spacing: 8) {
					Text(match.room).font(.system(size: 13, weight: .semibold, design: .monospaced))
					if inbox > 0 {
						Label(inboxText, systemImage: "bell.fill").font(.system(size: 13, weight: .medium))
					}
				}
			} else {
				Text("Games Night").font(.headline).widgetAccentable()
				Text("Nenhuma partida agora").font(.system(size: 15, weight: .medium)).lineLimit(1)
				if inbox > 0 {
					Label(inboxText, systemImage: "bell.fill").font(.system(size: 13, weight: .medium))
				}
			}
		}
		.frame(maxWidth: .infinity, alignment: .leading)
		.widgetBackground(.clear, padded: false)
	}

	private var small: some View {
		VStack(alignment: .leading, spacing: 4) {
			HStack {
				Text(match?.room ?? "PARTIDA")
					.font(.system(size: 12, weight: .bold, design: .monospaced))
					.padding(.horizontal, 6)
					.padding(.vertical, 2)
					.background(GN.surface, in: RoundedRectangle(cornerRadius: 4))
					.foregroundStyle(GN.muted)
				Spacer(minLength: 0)
				if inbox > 0 {
					Label("\(inbox)", systemImage: "bell.fill")
						.font(.system(size: 12, weight: .bold))
						.foregroundStyle(.white)
						.padding(.horizontal, 6)
						.padding(.vertical, 2)
						.background(GN.red, in: Capsule())
				}
			}
			Spacer(minLength: 0)
			if let match {
				Text(match.game.uppercased())
					.font(GN.display(26))
					.foregroundStyle(.white)
					.lineLimit(2)
					.minimumScaleFactor(0.7)
				if match.yourTurn {
					Tag(text: "SUA VEZ!")
				} else {
					Text(line(match))
						.font(.system(size: 13, weight: .medium))
						.foregroundStyle(GN.muted)
						.lineLimit(2)
				}
			} else {
				Text("Nenhuma partida agora")
					.font(.system(size: 15, weight: .semibold))
					.foregroundStyle(.white)
				Text(inbox > 0 ? "Você tem \(inboxText)." : "Chame os amigos para jogar.")
					.font(.system(size: 12, weight: .medium))
					.foregroundStyle(GN.muted)
			}
		}
		.frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
		.widgetBackground(GN.bg)
	}
}
