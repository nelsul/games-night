package com.nelsul.gamesnight

import android.app.AlarmManager
import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.Uri
import org.json.JSONObject
import java.time.Duration
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.temporal.ChronoUnit
import java.util.Locale

/** The next Secret Santa exchange among my groups (WidgetData.santa). */
data class SantaGlance(val id: String, val name: String, val exchangeOn: LocalDate, val drawn: Boolean)

/** My current match (WidgetData.match); status is "lobby" or "playing". */
data class MatchGlance(val room: String, val game: String, val gameId: String, val status: String, val yourTurn: Boolean, val line: String)

/** The widget snapshot the server builds (GET /api/me/widget) and the web hands over with setWidgetData. */
data class WidgetData(val updatedAt: Instant?, val santa: SantaGlance?, val match: MatchGlance?, val inbox: Int) {
	companion object {
		fun parse(o: JSONObject): WidgetData {
			val s = o.optJSONObject("santa")
			val m = o.optJSONObject("match")
			return WidgetData(
				updatedAt = o.str("updatedAt").takeIf { it.isNotEmpty() }?.let { runCatching { Instant.parse(it) }.getOrNull() },
				santa = s?.let {
					val day = runCatching { LocalDate.parse(it.str("exchangeOn")) }.getOrNull() ?: return@let null
					SantaGlance(it.str("id"), it.str("name"), day, it.optBoolean("drawn"))
				},
				match = m?.takeIf { it.str("room").isNotEmpty() }?.let {
					MatchGlance(it.str("room"), it.str("game"), it.str("gameId"), it.str("status"), it.optBoolean("yourTurn"), it.str("line"))
				},
				inbox = o.optInt("inbox"),
			)
		}
	}
}

/** optString turns a JSON null into "null"; this keeps it empty. */
internal fun JSONObject.str(key: String): String = if (isNull(key)) "" else optString(key)

/**
 * Where the widgets and the launcher's dynamic shortcuts read from: the last snapshot the web saved, in private
 * SharedPreferences. Saving redraws every widget and rebuilds the shortcuts; WidgetClock redraws them after midnight,
 * since the days left are computed at draw time.
 */
object Widgets {
	private fun prefs(ctx: Context) = ctx.getSharedPreferences("widget", Context.MODE_PRIVATE)

	// A match snapshot older than this is likely over: the app hasn't been opened to say so.
	private val MATCH_FRESH = Duration.ofHours(12)

	fun save(ctx: Context, data: JSONObject) {
		prefs(ctx).edit().putString("data", data.toString()).apply()
		refresh(ctx)
	}

	fun load(ctx: Context): WidgetData? =
		prefs(ctx).getString("data", null)?.let { runCatching { WidgetData.parse(JSONObject(it)) }.getOrNull() }

	/**
	 * Redraws every placed widget, keeps the midnight redraw scheduled while any is placed, and brings the launcher
	 * shortcuts in line with the snapshot (a stale match or a past exchange drops out, as on the widgets).
	 */
	fun refresh(ctx: Context) {
		Shortcuts.update(ctx, load(ctx))
		val m = AppWidgetManager.getInstance(ctx) ?: return
		val santa = m.getAppWidgetIds(ComponentName(ctx, SantaWidget::class.java))
		val match = m.getAppWidgetIds(ComponentName(ctx, MatchWidget::class.java))
		if (santa.isNotEmpty()) SantaWidget.draw(ctx, m, santa)
		if (match.isNotEmpty()) MatchWidget.draw(ctx, m, match)
		scheduleMidnight(ctx, santa.isNotEmpty() || match.isNotEmpty())
	}

	/** "Hoje!" on the day, "Falta 1 dia" / "Faltam N dias" before it, null after it. */
	fun countdown(exchangeOn: LocalDate, today: LocalDate): String? {
		val days = ChronoUnit.DAYS.between(today, exchangeOn)
		return when {
			days < 0 -> null
			days == 0L -> "Hoje!"
			days == 1L -> "Falta 1 dia"
			else -> "Faltam $days dias"
		}
	}

	/** "24 de dez." */
	fun shortDate(day: LocalDate): String = day.format(DateTimeFormatter.ofPattern("d 'de' MMM", Locale.forLanguageTag("pt-BR")))

	/** The match to show, or null when there is none or the snapshot is too old to trust. */
	fun freshMatch(d: WidgetData, now: Instant): MatchGlance? =
		d.match?.takeIf { d.updatedAt == null || Duration.between(d.updatedAt, now) < MATCH_FRESH }

	/** "/sala/WJT2" → gamesnight://sala/WJT2; "/" → gamesnight:// (the web maps it back to the path). */
	fun deepLink(path: String): String = "gamesnight://" + path.trimStart('/')

	/** Opens the app at a site path, through the same deep link the web hears as appUrlOpen. */
	fun open(ctx: Context, path: String, requestCode: Int): PendingIntent =
		PendingIntent.getActivity(
			ctx, requestCode,
			Intent(Intent.ACTION_VIEW, Uri.parse(deepLink(path)), ctx, MainActivity::class.java),
			PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
		)

	/**
	 * Wakes WidgetClock a little after the next local midnight. A non-waking alarm with a 10-minute window: nobody
	 * looks at a widget while the screen is off, and it needs no exact-alarm permission.
	 */
	private fun scheduleMidnight(ctx: Context, on: Boolean) {
		val am = ctx.getSystemService(AlarmManager::class.java) ?: return
		val pi = PendingIntent.getBroadcast(ctx, 0, Intent(ctx, WidgetClock::class.java).setAction(WidgetClock.MIDNIGHT), PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
		if (!on) { am.cancel(pi); return }
		val midnight = LocalDate.now().plusDays(1).atStartOfDay(ZoneId.systemDefault()).toInstant().toEpochMilli()
		am.setWindow(AlarmManager.RTC, midnight + 1000, 10 * 60 * 1000L, pi)
	}
}
