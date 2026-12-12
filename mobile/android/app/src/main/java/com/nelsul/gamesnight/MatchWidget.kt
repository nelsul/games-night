package com.nelsul.gamesnight

import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.Context
import android.net.Uri
import android.view.View
import android.widget.RemoteViews
import java.time.Instant

/**
 * "Partida": my current match, its line ("Rodada 7 de 20 · Vez de Ana") and a red "Sua vez" when it's my turn,
 * plus how much is waiting in the inbox. A tap opens the room, or the home page when there is no match.
 */
class MatchWidget : AppWidgetProvider() {
	override fun onUpdate(context: Context, manager: AppWidgetManager, ids: IntArray) = Widgets.refresh(context)

	override fun onDisabled(context: Context) = Widgets.refresh(context)

	companion object {
		fun draw(ctx: Context, manager: AppWidgetManager, ids: IntArray) {
			val d = Widgets.load(ctx)
			manager.updateAppWidget(ids, views(ctx, d?.let { Widgets.freshMatch(it, Instant.now()) }, d?.inbox ?: 0, tap = true))
		}

		/** The widget for a match (null: none now). Without the tap, it is the picker's preview (WidgetPreviews). */
		fun views(ctx: Context, m: MatchGlance?, inbox: Int, tap: Boolean): RemoteViews {
			val v = RemoteViews(ctx.packageName, R.layout.widget_match)
			if (m == null) {
				v.setTextViewText(R.id.label, "Partida")
				v.setTextViewText(R.id.title, "Nenhuma partida agora")
				v.setViewVisibility(R.id.line, View.GONE)
				v.setViewVisibility(R.id.chip, View.GONE)
				if (tap) v.setOnClickPendingIntent(R.id.root, Widgets.open(ctx, "/", 12))
			} else {
				v.setTextViewText(R.id.label, (if (m.status == "lobby") "Sala · " else "Partida · ") + m.room)
				v.setTextViewText(R.id.title, m.game)
				v.setTextViewText(R.id.line, m.line)
				v.setViewVisibility(R.id.line, if (m.line.isEmpty()) View.GONE else View.VISIBLE)
				v.setViewVisibility(R.id.chip, if (m.yourTurn) View.VISIBLE else View.GONE)
				if (tap) v.setOnClickPendingIntent(R.id.root, Widgets.open(ctx, "/sala/" + Uri.encode(m.room), 12))
			}
			v.setTextViewText(R.id.note, if (inbox == 1) "1 novidade" else "$inbox novidades")
			v.setViewVisibility(R.id.note, if (inbox > 0) View.VISIBLE else View.GONE)
			return v
		}
	}
}
