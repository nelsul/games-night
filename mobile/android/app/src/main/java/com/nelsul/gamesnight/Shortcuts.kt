package com.nelsul.gamesnight

import android.content.Context
import android.content.Intent
import android.content.pm.ShortcutInfo
import android.content.pm.ShortcutManager
import android.graphics.drawable.Icon
import androidx.core.net.toUri
import java.net.URLEncoder
import java.time.Instant
import java.time.LocalDate

/** A dynamic launcher shortcut before it becomes a ShortcutInfo: what it says, and the site path it opens. */
data class ShortcutSpec(val id: String, val shortLabel: String, val longLabel: String, val path: String, val icon: Kind) {
	enum class Kind { MATCH, SANTA }
}

/**
 * Long-pressing the app icon. The static shortcuts ("Entrar com código", "Amigo oculto") are in xml/shortcuts.xml; these
 * are the dynamic ones, from the widget snapshot: the current match and the next Secret Santa. They are rebuilt with the
 * widgets (each setWidgetData, app start, midnight), so they follow the snapshot: the match goes when it ends or grows
 * stale, and signing out (an empty snapshot) removes both. Each opens its page through the widgets' deep link
 * (gamesnight://sala/WJT2), which the site hears as appUrlOpen.
 */
object Shortcuts {
	/** The shortcut's id on its intent, so MainActivity can tell the launcher it was used (launchers rank by use). */
	const val EXTRA = "com.nelsul.gamesnight.SHORTCUT"

	/** The dynamic shortcuts for a snapshot, in rank order. Mirrors the widgets: no stale match, no past exchange. */
	fun plan(d: WidgetData?, now: Instant, today: LocalDate): List<ShortcutSpec> = buildList {
		if (d == null) return@buildList
		Widgets.freshMatch(d, now)?.let { m ->
			val name = m.game.ifEmpty { m.room }
			val label = (if (m.status == "lobby") "Sala: " else "Partida: ") + name
			add(ShortcutSpec("match", name, label, "/sala/" + segment(m.room), ShortcutSpec.Kind.MATCH))
		}
		d.santa?.takeIf { Widgets.countdown(it.exchangeOn, today) != null }?.let { s ->
			add(ShortcutSpec("santa", s.name, s.name, "/amigo-oculto/" + segment(s.id), ShortcutSpec.Kind.SANTA))
		}
	}

	/** A path segment, percent-encoded (pure Java, so the plan stays testable off the device). */
	internal fun segment(s: String): String = URLEncoder.encode(s, Charsets.UTF_8).replace("+", "%20")

	fun update(ctx: Context, d: WidgetData?) {
		val sm = ctx.getSystemService(ShortcutManager::class.java) ?: return
		val list = plan(d, Instant.now(), LocalDate.now()).take(sm.maxShortcutCountPerActivity)
		// Changes made while the app is in the background count against a daily limit (app start, midnight): only
		// publish when something differs.
		val want = list.map { listOf(it.id, it.shortLabel, it.longLabel, Widgets.deepLink(it.path)) }
		val have = sm.dynamicShortcuts.sortedBy { it.rank }.map { listOf(it.id, it.shortLabel?.toString(), it.longLabel?.toString(), it.intent?.dataString) }
		if (want == have) return
		val infos = list.mapIndexed { i, s ->
			ShortcutInfo.Builder(ctx, s.id)
				.setShortLabel(s.shortLabel)
				.setLongLabel(s.longLabel)
				.setIcon(Icon.createWithResource(ctx, if (s.icon == ShortcutSpec.Kind.MATCH) R.drawable.ic_shortcut_match else R.drawable.ic_shortcut_santa))
				.setIntent(Intent(Intent.ACTION_VIEW, Widgets.deepLink(s.path).toUri(), ctx, MainActivity::class.java).putExtra(EXTRA, s.id))
				.setRank(i)
				.build()
		}
		runCatching { sm.dynamicShortcuts = infos }
	}

	/** The activity was opened from a shortcut (static or dynamic): tell the launcher, which ranks them by use. */
	fun reportUsed(ctx: Context, intent: Intent?) {
		val id = intent?.getStringExtra(EXTRA)?.takeIf { it.isNotEmpty() } ?: return
		runCatching { ctx.getSystemService(ShortcutManager::class.java)?.reportShortcutUsed(id) }
	}
}
