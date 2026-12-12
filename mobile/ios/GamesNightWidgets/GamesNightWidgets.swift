import SwiftUI
import WidgetKit

@main
struct GamesNightWidgets: WidgetBundle {
	var body: some Widget {
		SantaWidget()
		MatchWidget()
		MatchLiveActivity()
		MatchControl()
	}
}

// MARK: The snapshot, for both widgets

struct SnapshotEntry: TimelineEntry {
	let date: Date
	let data: WidgetData?
}

struct SnapshotProvider: TimelineProvider {
	func placeholder(in context: Context) -> SnapshotEntry {
		SnapshotEntry(date: Date(), data: .sample)
	}

	func getSnapshot(in context: Context, completion: @escaping (SnapshotEntry) -> Void) {
		// The widget gallery shows the sample until the app has saved something.
		let now = Date()
		let data = WidgetStore.load()?.shown(at: now) ?? (context.isPreview ? .sample : nil)
		completion(SnapshotEntry(date: now, data: data))
	}

	func getTimeline(in context: Context, completion: @escaping (Timeline<SnapshotEntry>) -> Void) {
		// Now, then each midnight for a week: the countdown follows the day with the app closed. Plus the
		// moment the match gets too old to show. The app reloads the timelines whenever the snapshot changes.
		let data = WidgetStore.load()
		let now = Date()
		let calendar = Calendar.current
		let today = calendar.startOfDay(for: now)
		var dates = [now]
		for day in 1...7 {
			if let midnight = calendar.date(byAdding: .day, value: day, to: today) {
				dates.append(midnight)
			}
		}
		if let hidden = data?.matchHiddenAt, hidden > now {
			dates.append(hidden)
		}
		let entries = dates.sorted().map { SnapshotEntry(date: $0, data: data?.shown(at: $0)) }
		completion(Timeline(entries: entries, policy: .atEnd))
	}
}

extension WidgetData {
	/// What the gallery shows before the app has saved anything.
	static var sample: WidgetData {
		let day = Calendar.current.date(byAdding: .day, value: 12, to: Date()) ?? Date()
		let parts = Calendar.current.dateComponents([.year, .month, .day], from: day)
		let exchangeOn = String(format: "%04d-%02d-%02d", parts.year ?? 2026, parts.month ?? 12, parts.day ?? 24)
		return WidgetData(
			updatedAt: "",
			santa: Santa(id: "", name: "Natal da Família", exchangeOn: exchangeOn, drawn: true),
			match: Match(room: "WJT2", game: "Banco Manaux", gameId: "manaux", status: "playing", yourTurn: true, line: "Rodada 7 de 20 · Vez de Ana"),
			inbox: 2
		)
	}
}
