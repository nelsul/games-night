package com.nelsul.gamesnight

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/** Redraws the widgets after midnight (Widgets' alarm) and when the clock or the time zone changes, so the days left stay right. */
class WidgetClock : BroadcastReceiver() {
	override fun onReceive(context: Context, intent: Intent) {
		when (intent.action) {
			MIDNIGHT, Intent.ACTION_TIME_CHANGED, Intent.ACTION_TIMEZONE_CHANGED -> Widgets.refresh(context)
		}
	}

	companion object {
		const val MIDNIGHT = "com.nelsul.gamesnight.MIDNIGHT"
	}
}
