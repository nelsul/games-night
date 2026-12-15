package com.nelsul.gamesnight

import android.annotation.SuppressLint
import android.app.Notification
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.util.Log
import org.json.JSONObject
import kotlin.math.roundToInt

data class MatchRow(val label: String, val value: String)

/** One person's view of a running match: the contract's MatchState, the same JSON the iOS Live Activity shows. */
data class MatchState(
	val game: String,
	val title: String,
	val status: String,
	val yourTurn: Boolean,
	val rows: List<MatchRow>,
	val progress: Double?,
	val endsAt: Long?,
	val over: Boolean,
) {
	/** The match's own title, or what stands in for it ("Fim de jogo" at the end, else the game). */
	val name: String
		get() = title.ifEmpty { if (over) "Fim de jogo" else game.ifEmpty { "Partida" } }

	/** The notification's title. On my turn it starts with "Sua vez", the one thing to see at a glance (iOS's SUA VEZ tag). */
	val heading: String
		get() = if (yourTurn && !over) "Sua vez · $name" else name

	/** The notification's text: the status, then the rows ("Seu saldo: R$ 1,2 mi"). */
	val lines: List<String>
		get() = listOfNotNull(status.ifEmpty { null }) + rows.map { "${it.label}: ${it.value}" }

	/**
	 * Nothing to follow beyond the title: a game without a glance on the server (games.Glancer) only says "Partida em
	 * andamento". Such a view isn't promoted to the status bar chip and the top of the lock screen.
	 */
	val quiet: Boolean
		get() = !over && !yourTurn && status.isEmpty() && rows.isEmpty() && progress == null && endsAt == null

	companion object {
		fun parse(o: JSONObject): MatchState {
			val rows = o.optJSONArray("rows")
			return MatchState(
				game = o.str("game"),
				title = o.str("title"),
				status = o.str("status"),
				yourTurn = o.optBoolean("yourTurn"),
				rows = (0 until (rows?.length() ?: 0)).mapNotNull { i -> rows?.optJSONObject(i)?.let { MatchRow(it.str("label"), it.str("value")) } }.take(4),
				progress = if (o.isNull("progress")) null else o.optDouble("progress").takeUnless { it.isNaN() }?.coerceIn(0.0, 1.0),
				endsAt = if (o.isNull("endsAt")) null else o.optDouble("endsAt").takeUnless { it.isNaN() }?.toLong(),
				over = o.optBoolean("over"),
			)
		}
	}
}

/**
 * The match on the lock screen: Android's side of the iOS Live Activity. It is a Live Update (Android 16): a promoted
 * ongoing notification with ProgressStyle and a "Sua vez" chip in the status bar. A quiet one (nothing to follow but
 * "Partida em andamento") stays a plain ongoing notification. One per room, tagged "match:<room>". The rooms the web
 * started are kept in prefs, so updates after the person swiped the notification away don't bring it back, as on iOS.
 */
object LiveMatch {
	private const val TAG = "match:"
	private const val ID = 1
	private const val LOG = "GamesNight"

	// How long the final state ("Fim de jogo") stays up after endMatch.
	private const val FINAL_MS = 30 * 60 * 1000L

	// How long a running match stays up with no new post. Every post starts it over, so it only runs out after 3 h
	// with no news: a view the app can no longer end (killed mid-match, then opened cold) doesn't stay forever.
	private const val LIVE_MS = 3 * 60 * 60 * 1000L

	private fun prefs(ctx: Context) = ctx.getSharedPreferences("live-match", Context.MODE_PRIVATE)
	private fun nm(ctx: Context) = ctx.getSystemService(NotificationManager::class.java)

	/** False when notifications are off for the app or for the live match channel. */
	fun allowed(ctx: Context): Boolean {
		val nm = nm(ctx)
		return nm.areNotificationsEnabled() && nm.getNotificationChannel(Notifications.LIVE)?.importance != NotificationManager.IMPORTANCE_NONE
	}

	fun start(ctx: Context, room: String, gameId: String, state: MatchState): Boolean {
		if (!allowed(ctx)) return false
		prefs(ctx).edit().putString(room, gameId).apply()
		post(ctx, room, state)
		return true
	}

	fun update(ctx: Context, room: String, state: MatchState) {
		if (prefs(ctx).contains(room)) post(ctx, room, state)
	}

	/** Ends one room's view, or all of them; with a final state, that state stays up for a while. */
	fun end(ctx: Context, room: String?, state: MatchState?) {
		val nm = nm(ctx)
		val started = prefs(ctx).all.keys
		val showing = nm.activeNotifications.mapNotNull { n -> n.tag?.takeIf { it.startsWith(TAG) }?.removePrefix(TAG) }
		val rooms = if (room != null) setOf(room) else started + showing
		for (r in rooms) {
			val wasRunning = r in started
			forget(ctx, r)
			// If the final state can't be posted, the ongoing one must not stay: it goes instead.
			if (state != null && wasRunning && allowed(ctx)) runCatching { nm.notify(TAG + r, ID, build(ctx, r, state, final = true)) }.onFailure { nm.cancel(TAG + r, ID) }
			else nm.cancel(TAG + r, ID)
		}
	}

	fun forget(ctx: Context, room: String) = prefs(ctx).edit().remove(room).apply()

	private fun post(ctx: Context, room: String, state: MatchState) {
		val n = build(ctx, room, state, final = state.over)
		Log.d(LOG, "live match $room: promotable=${n.hasPromotableCharacteristics()} canPostPromoted=${nm(ctx).canPostPromotedNotifications()}")
		runCatching { nm(ctx).notify(TAG + room, ID, n) }.onFailure {
			Log.w(LOG, "live match $room", it)
			// An over state that can't be posted must not leave the ongoing one up.
			if (state.over) nm(ctx).cancel(TAG + room, ID)
		}
		if (state.over) forget(ctx, room)
	}

	@SuppressLint("InlinedApi") // EXTRA_REQUEST_PROMOTED_ONGOING is a string constant, read by 36.0 too.
	private fun build(ctx: Context, room: String, s: MatchState, final: Boolean): Notification {
		val lines = s.lines
		// A quiet view says at least which room it opens.
		val text = lines.joinToString(" · ").ifEmpty { if (s.quiet) "Sala $room" else "" }
		val b = Notification.Builder(ctx, Notifications.LIVE)
			.setSmallIcon(R.drawable.ic_notification)
			.setColor(ctx.getColor(R.color.gn_red))
			.setContentTitle(s.heading)
			.setContentText(text)
			.setSubText(s.game.takeIf { it.isNotEmpty() && it != s.name })
			.setCategory(Notification.CATEGORY_STATUS)
			.setOnlyAlertOnce(true)
			.setContentIntent(open(ctx, room))

		// The turn timer counts down in the notification (and in the status bar chip when there is no "Sua vez").
		val endsAt = s.endsAt?.takeIf { !final && it * 1000 > System.currentTimeMillis() }
		if (endsAt != null) b.setWhen(endsAt * 1000).setShowWhen(true).setUsesChronometer(true).setChronometerCountDown(true)
		else b.setShowWhen(false)

		if (final) {
			// Over: no longer ongoing, so it can be swiped away, and it leaves by itself.
			return b.setOngoing(false).setAutoCancel(true).setTimeoutAfter(FINAL_MS)
				.setStyle(Notification.BigTextStyle().bigText(lines.joinToString("\n")))
				.build()
		}

		b.setOngoing(true).setTimeoutAfter(LIVE_MS).setDeleteIntent(dismissed(ctx, room))
		// Promoted (the chip, the top of the lock screen) only with something to follow. The setter arrived in 16 QPR2
		// (36.1); Android 16.0 reads the same extra.
		val promoted = !s.quiet
		if (Build.VERSION.SDK_INT_FULL >= Build.VERSION_CODES_FULL.BAKLAVA_1) b.setRequestPromotedOngoing(promoted)
		else b.addExtras(Bundle().apply { putBoolean(Notification.EXTRA_REQUEST_PROMOTED_ONGOING, promoted) })
		if (s.yourTurn) b.setShortCriticalText("Sua vez")
		val pct = s.progress?.let { (it * 100).roundToInt() }
		if (pct != null) {
			b.setStyle(
				Notification.ProgressStyle()
					.setStyledByProgress(true)
					.setProgressSegments(listOf(Notification.ProgressStyle.Segment(100).setColor(ctx.getColor(R.color.gn_red))))
					.setProgress(pct),
			)
		} else {
			b.setStyle(Notification.BigTextStyle().bigText(lines.joinToString("\n")))
		}
		return b.build()
	}

	private fun open(ctx: Context, room: String): PendingIntent =
		Widgets.open(ctx, "/sala/" + Uri.encode(room), 100 + room.hashCode())

	private fun dismissed(ctx: Context, room: String): PendingIntent =
		PendingIntent.getBroadcast(
			ctx, 0,
			Intent(ctx, Dismissed::class.java).setData(Uri.parse(Widgets.deepLink("/sala/" + Uri.encode(room)))),
			PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
		)

	/** The person swiped the live match away: later updates for that room stay quiet. */
	class Dismissed : BroadcastReceiver() {
		override fun onReceive(context: Context, intent: Intent) {
			val room = intent.data?.lastPathSegment ?: return
			forget(context, room)
		}
	}
}
