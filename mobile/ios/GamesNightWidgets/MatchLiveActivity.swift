import ActivityKit
import SwiftUI
import WidgetKit

/// A match on the lock screen and in the Dynamic Island: title, status, "SUA VEZ", up to 4 rows, the
/// progress, the turn's timer, and "Fim de jogo" at the end; its gist on the Apple Watch's Smart Stack
/// and in CarPlay. Everything comes from MatchState, the same for every game; a game gets this by
/// filling it on the server (its Glancer).
struct MatchLiveActivity: Widget {
	var body: some WidgetConfiguration {
		ActivityConfiguration(for: MatchAttributes.self) { ctx in
			MatchActivityView(room: ctx.attributes.room, state: ctx.isStale ? ctx.state.stale : ctx.state)
				.activityBackgroundTint(GN.bg)
				.activitySystemActionForegroundColor(.white)
				.widgetURL(GN.link("sala/\(ctx.attributes.room)"))
		} dynamicIsland: { ctx in
			let s = ctx.isStale ? ctx.state.stale : ctx.state
			return DynamicIsland {
				DynamicIslandExpandedRegion(.leading) {
					Text(s.game.uppercased())
						.font(GN.display(15))
						.foregroundStyle(GN.red)
						.lineLimit(1)
						.padding(.leading, 4)
				}
				DynamicIslandExpandedRegion(.trailing) {
					MatchBadge(state: s).padding(.trailing, 4)
				}
				DynamicIslandExpandedRegion(.bottom) {
					MatchBody(state: s, titleSize: 22)
						.padding(.horizontal, 4)
						.padding(.bottom, 6)
				}
			} compactLeading: {
				Text("GN").font(GN.display(16)).foregroundStyle(GN.red)
			} compactTrailing: {
				CompactTrailing(state: s)
			} minimal: {
				Minimal(state: s)
			}
			.widgetURL(GN.link("sala/\(ctx.attributes.room)"))
			.keylineTint(GN.red)
		}
		.supplementalActivityFamilies([.small])
	}
}

/// The lock screen's view, or the small one (the Watch, CarPlay).
struct MatchActivityView: View {
	@Environment(\.activityFamily) private var family
	let room: String
	let state: MatchAttributes.ContentState

	var body: some View {
		if family == .small {
			MatchSmall(state: state)
		} else {
			MatchLockScreen(room: room, state: state)
		}
	}
}

/// On the Apple Watch's Smart Stack and in CarPlay: the game, the badge, the title and the status.
struct MatchSmall: View {
	let state: MatchAttributes.ContentState

	var body: some View {
		VStack(alignment: .leading, spacing: 2) {
			HStack(alignment: .center, spacing: 4) {
				Text(state.game.uppercased())
					.font(GN.display(13))
					.foregroundStyle(GN.red)
					.lineLimit(1)
				Spacer(minLength: 0)
				MatchBadge(state: state)
			}
			Text(state.over && state.title.isEmpty ? "Fim de jogo" : state.title)
				.font(GN.display(20))
				.lineLimit(1)
				.minimumScaleFactor(0.7)
			if !state.status.isEmpty {
				Text(state.status)
					.font(.system(size: 12, weight: .medium))
					.foregroundStyle(GN.muted)
					.lineLimit(1)
			}
		}
		.padding(10)
		.foregroundStyle(.white)
	}
}

extension MatchAttributes.ContentState {
	/// What a stale activity shows (no update since its stale date: the match likely ended out of sight):
	/// no "SUA VEZ" and no timer, which may be long over, and a nudge to open the app.
	var stale: Self {
		guard !over else { return self }
		var s = self
		s.yourTurn = false
		s.endsAt = nil
		s.status = "Abra o app para atualizar"
		return s
	}
}

/// The lock screen (and the banner on phones without a Dynamic Island).
struct MatchLockScreen: View {
	let room: String
	let state: MatchAttributes.ContentState

	var body: some View {
		VStack(alignment: .leading, spacing: 6) {
			HStack(alignment: .center, spacing: 6) {
				Text(state.game.uppercased())
					.font(GN.display(16))
					.foregroundStyle(GN.red)
					.lineLimit(1)
				Text(room)
					.font(.system(size: 12, weight: .semibold, design: .monospaced))
					.foregroundStyle(GN.muted)
				Spacer(minLength: 0)
				MatchBadge(state: state)
			}
			MatchBody(state: state, titleSize: 26)
		}
		.padding(14)
		.foregroundStyle(.white)
	}
}

/// "SUA VEZ", "FIM DE JOGO" or the timer: the one thing worth seeing at a glance.
struct MatchBadge: View {
	let state: MatchAttributes.ContentState

	var body: some View {
		if state.over {
			Tag(text: "FIM DE JOGO", color: GN.surface)
		} else if state.yourTurn {
			Tag(text: "SUA VEZ")
		} else if let end = state.deadline, end > Date() {
			Countdown(end: end).font(GN.display(20)).foregroundStyle(GN.red)
		}
	}
}

/// Title (with the timer when it isn't already the badge), status, rows and progress.
struct MatchBody: View {
	let state: MatchAttributes.ContentState
	let titleSize: CGFloat

	var body: some View {
		VStack(alignment: .leading, spacing: 6) {
			HStack(alignment: .firstTextBaseline) {
				// The server's own last word ("Ana venceu!"); the badge already says it's over.
				Text(state.over && state.title.isEmpty ? "Fim de jogo" : state.title)
					.font(GN.display(titleSize))
					.lineLimit(1)
					.minimumScaleFactor(0.7)
				Spacer(minLength: 0)
				// With "SUA VEZ" in the badge, the timer goes here.
				if state.yourTurn, !state.over, let end = state.deadline, end > Date() {
					Countdown(end: end).font(GN.display(titleSize)).foregroundStyle(GN.red)
				}
			}
			if !state.status.isEmpty {
				Text(state.status)
					.font(.system(size: 14, weight: .medium))
					.foregroundStyle(GN.muted)
					.lineLimit(1)
			}
			if !state.rows.isEmpty {
				HStack(alignment: .top, spacing: 10) {
					ForEach(Array(state.rows.prefix(4).enumerated()), id: \.offset) { _, row in
						VStack(alignment: .leading, spacing: 0) {
							Text(row.label)
								.font(.system(size: 11, weight: .medium))
								.foregroundStyle(GN.muted)
								.lineLimit(1)
							Text(row.value)
								.font(.system(size: 15, weight: .bold))
								.lineLimit(1)
								.minimumScaleFactor(0.7)
						}
						.frame(maxWidth: .infinity, alignment: .leading)
					}
				}
			}
			if let progress = state.progress {
				ProgressView(value: state.over ? 1 : min(max(progress, 0), 1))
					.tint(GN.red)
			}
		}
	}
}

/// A countdown the system ticks by itself, no updates needed.
struct Countdown: View {
	let end: Date

	var body: some View {
		Text(timerInterval: min(Date(), end)...end, countsDown: true)
			.monospacedDigit()
			.multilineTextAlignment(.trailing)
			.frame(maxWidth: 80, alignment: .trailing)
	}
}

/// Right of the camera: the turn, else the timer, else the progress.
struct CompactTrailing: View {
	let state: MatchAttributes.ContentState

	var body: some View {
		if state.over {
			Text("Fim").font(.system(size: 13, weight: .bold)).foregroundStyle(GN.muted)
		} else if state.yourTurn {
			Text("Sua vez").font(.system(size: 13, weight: .heavy)).foregroundStyle(GN.red)
		} else if let end = state.deadline, end > Date() {
			Text(timerInterval: min(Date(), end)...end, countsDown: true)
				.font(.system(size: 13, weight: .bold))
				.monospacedDigit()
				.foregroundStyle(GN.red)
				.frame(maxWidth: 44)
		} else if let progress = state.progress {
			Ring(value: progress).frame(width: 16, height: 16)
		} else {
			Image(systemName: "dice.fill").foregroundStyle(GN.red)
		}
	}
}

/// When another app shares the Dynamic Island: on my turn the GN mark in white on a red disc (a plain red dot would read
/// as the system's recording light), else the progress or the red mark.
struct Minimal: View {
	let state: MatchAttributes.ContentState

	var body: some View {
		if state.yourTurn, !state.over {
			Text("GN")
				.font(GN.display(12))
				.foregroundStyle(.white)
				.frame(width: 22, height: 22)
				.background(Circle().fill(GN.red))
				.accessibilityLabel("Sua vez")
		} else if let progress = state.progress {
			Ring(value: state.over ? 1 : progress).frame(width: 16, height: 16)
		} else {
			Text("GN").font(GN.display(14)).foregroundStyle(GN.red)
		}
	}
}

struct Ring: View {
	let value: Double

	var body: some View {
		ZStack {
			Circle().stroke(Color.white.opacity(0.2), lineWidth: 3)
			Circle()
				.trim(from: 0, to: min(max(value, 0), 1))
				.stroke(GN.red, style: StrokeStyle(lineWidth: 3, lineCap: .round))
				.rotationEffect(.degrees(-90))
		}
	}
}
