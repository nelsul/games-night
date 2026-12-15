package com.nelsul.gamesnight

import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProviderInfo
import android.content.ComponentName
import android.content.Context
import android.util.Log
import androidx.core.content.edit
import java.time.LocalDate

/**
 * The widget picker's previews (generated previews, Android 15): each widget drawn by its own code from sample data, so
 * the picker shows what a placed widget really looks like ("Natal da turma · Faltam 12 dias", "Banco Manaux · Sua vez").
 * The system rate-limits setWidgetPreview, so this runs once per installed build, remembered in prefs. The layouts' own
 * sample texts (previewLayout) stay as the fallback for launchers that don't show generated previews.
 */
object WidgetPreviews {
	/** The sample snapshot: an exchange 12 days away and already drawn, my turn in Banco Manaux (its line names nobody else's turn), two invites. */
	fun sample(today: LocalDate) = WidgetData(
		updatedAt = null,
		santa = SantaGlance("", "Natal da turma", today.plusDays(12), drawn = true),
		match = MatchGlance("WJT2", "Banco Manaux", "manaux", "playing", yourTurn = true, line = "Rodada 7 de 20"),
		inbox = 2,
	)

	fun publish(ctx: Context) {
		val p = ctx.packageManager.getPackageInfo(ctx.packageName, 0)
		// The version and when it was installed. An update (or a reinstall) clears generated previews, so each one
		// publishes again, including a debug build reinstalled under the same version.
		val build = "${p.longVersionCode}@${p.lastUpdateTime}"
		val prefs = ctx.getSharedPreferences("widget-preview", Context.MODE_PRIVATE)
		if (prefs.getString("build", null) == build) return
		val m = AppWidgetManager.getInstance(ctx) ?: return
		val today = LocalDate.now()
		val d = sample(today)
		val where = AppWidgetProviderInfo.WIDGET_CATEGORY_HOME_SCREEN or AppWidgetProviderInfo.WIDGET_CATEGORY_KEYGUARD
		val done = listOf(
			ComponentName(ctx, SantaWidget::class.java) to SantaWidget.views(ctx, d.santa, today, tap = false),
			ComponentName(ctx, MatchWidget::class.java) to MatchWidget.views(ctx, d.match, d.inbox, tap = false),
		).map { (provider, views) -> runCatching { m.setWidgetPreview(provider, where, views) }.getOrDefault(false) }
		// Refused (rate-limited: about two calls an hour per widget) or failed: the next start tries again.
		val ok = done.all { it }
		if (ok) prefs.edit { putString("build", build) }
		Log.d("GamesNight", if (ok) "widget previews published for build $build" else "widget previews refused (santa, match: $done), trying again on the next start")
	}
}
