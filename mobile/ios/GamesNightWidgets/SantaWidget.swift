import SwiftUI
import WidgetKit

/// "Amigo oculto": the days left to the soonest exchange, on the lock screen and the home screen.
struct SantaWidget: Widget {
	var body: some WidgetConfiguration {
		StaticConfiguration(kind: "santa", provider: SnapshotProvider()) { entry in
			SantaWidgetView(entry: entry)
		}
		.configurationDisplayName("Amigo oculto")
		.description("Quantos dias faltam para a troca de presentes.")
		.supportedFamilies([.accessoryCircular, .accessoryRectangular, .accessoryInline, .systemSmall])
	}
}

struct SantaWidgetView: View {
	@Environment(\.widgetFamily) private var family
	let entry: SnapshotEntry

	/// The exchange still ahead (today counts), with its days left; nil after the day.
	private var next: (santa: WidgetData.Santa, days: Int)? {
		guard let santa = entry.data?.santa, let days = santa.daysLeft(from: entry.date) else { return nil }
		return (santa, days)
	}

	var body: some View {
		content
			.widgetURL(GN.link(next.map { "amigo-oculto/\($0.santa.id)" } ?? ""))
	}

	@ViewBuilder
	private var content: some View {
		switch family {
		case .accessoryCircular: circular
		case .accessoryRectangular: rectangular
		case .accessoryInline: inline
		default: small
		}
	}

	private var circular: some View {
		ZStack {
			AccessoryWidgetBackground()
			if let next {
				if next.days == 0 {
					VStack(spacing: 0) {
						Image(systemName: "gift.fill").font(.system(size: 16, weight: .semibold))
						Text("Hoje").font(.system(size: 12, weight: .bold))
					}
				} else {
					VStack(spacing: -3) {
						Text("\(next.days)").font(GN.display(24)).minimumScaleFactor(0.6)
						Text(next.days == 1 ? "dia" : "dias").font(.system(size: 11, weight: .semibold))
					}
				}
			} else {
				Image(systemName: "gift").font(.system(size: 20, weight: .semibold))
			}
		}
		.widgetAccentable()
		.widgetBackground(.clear)
	}

	private var rectangular: some View {
		VStack(alignment: .leading, spacing: 0) {
			Label("Amigo oculto", systemImage: "gift.fill")
				.font(.system(size: 13, weight: .semibold))
				.widgetAccentable()
			if let next {
				Text(next.santa.name).font(.headline).lineLimit(1)
				Text(daysLabel(next.days)).font(.system(size: 15, weight: .medium))
			} else {
				Text("Nenhuma troca marcada").font(.system(size: 15, weight: .medium)).lineLimit(2)
			}
		}
		.frame(maxWidth: .infinity, alignment: .leading)
		.widgetBackground(.clear)
	}

	private var inline: some View {
		Group {
			if let next {
				// The days first: the lock screen puts the date on the same line and cuts the end.
				Label("\(daysLabel(next.days)) · \(next.santa.name)", systemImage: "gift")
			} else {
				// The lock screen puts the date on the same line: short, or its end is cut.
				Label("Sem amigo oculto", systemImage: "gift")
			}
		}
		.widgetBackground(.clear)
	}

	private var small: some View {
		VStack(alignment: .leading, spacing: 2) {
			Label {
				Text("AMIGO OCULTO").font(GN.display(15))
			} icon: {
				Image(systemName: "gift.fill").font(.system(size: 13, weight: .bold))
			}
			.foregroundStyle(GN.red)
			.widgetAccentable()
			Spacer(minLength: 0)
			if let next {
				if next.days == 0 {
					Text("HOJE!").font(GN.display(48)).foregroundStyle(.white).widgetAccentable()
				} else {
					Text(next.days == 1 ? "Falta" : "Faltam").font(.system(size: 13, weight: .semibold)).foregroundStyle(GN.muted)
					HStack(alignment: .firstTextBaseline, spacing: 4) {
						Text("\(next.days)").font(GN.display(48)).minimumScaleFactor(0.6)
						Text(next.days == 1 ? "DIA" : "DIAS").font(GN.display(20))
					}
					.foregroundStyle(.white)
					.widgetAccentable()
				}
				Text(next.santa.name)
					.font(.system(size: 14, weight: .semibold))
					.foregroundStyle(.white)
					.lineLimit(2)
				if !next.santa.drawn {
					Text("Falta o sorteio").font(.system(size: 12, weight: .medium)).foregroundStyle(GN.muted)
				}
			} else {
				Text("Nenhuma troca marcada")
					.font(.system(size: 15, weight: .semibold))
					.foregroundStyle(.white)
				Text("Crie um grupo no Games Night.")
					.font(.system(size: 12, weight: .medium))
					.foregroundStyle(GN.muted)
			}
		}
		.frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
		.widgetBackground(GN.bg)
	}
}
