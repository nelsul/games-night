package com.nelsul.gamesnight

import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.Context
import android.net.Uri
import android.view.View
import android.widget.RemoteViews
import java.time.LocalDate

/**
 * "Amigo oculto": my next exchange and how many days are left ("Faltam 12 dias", "Hoje!"). It never says who drew whom.
 * A tap opens the group, or the home page when there is none.
 */
class SantaWidget : AppWidgetProvider() {
	override fun onUpdate(context: Context, manager: AppWidgetManager, ids: IntArray) = Widgets.refresh(context)

	override fun onDisabled(context: Context) = Widgets.refresh(context)

	companion object {
		fun draw(ctx: Context, manager: AppWidgetManager, ids: IntArray) {
			manager.updateAppWidget(ids, views(ctx, Widgets.load(ctx)?.santa, LocalDate.now(), tap = true))
		}

		/** The widget for a group (null: none to come). Without the tap, it is the picker's preview (WidgetPreviews). */
		fun views(ctx: Context, s: SantaGlance?, today: LocalDate, tap: Boolean): RemoteViews {
			val left = s?.let { Widgets.countdown(it.exchangeOn, today) }
			val v = RemoteViews(ctx.packageName, R.layout.widget_santa)
			v.setTextViewText(R.id.label, "Amigo oculto")
			if (s == null || left == null) {
				v.setTextViewText(R.id.title, "Nenhum amigo oculto por vir")
				v.setViewVisibility(R.id.countdown, View.GONE)
				v.setViewVisibility(R.id.note, View.GONE)
				if (tap) v.setOnClickPendingIntent(R.id.root, Widgets.open(ctx, "/", 11))
			} else {
				v.setTextViewText(R.id.title, s.name)
				v.setTextViewText(R.id.countdown, left)
				v.setTextColor(R.id.countdown, ctx.getColor(if (left == "Hoje!") R.color.gn_red else R.color.gn_text))
				v.setViewVisibility(R.id.countdown, View.VISIBLE)
				v.setTextViewText(R.id.note, Widgets.shortDate(s.exchangeOn) + if (s.drawn) " · Sorteio feito" else " · A sortear")
				v.setViewVisibility(R.id.note, View.VISIBLE)
				if (tap) v.setOnClickPendingIntent(R.id.root, Widgets.open(ctx, "/amigo-oculto/" + Uri.encode(s.id), 11))
			}
			return v
		}
	}
}
