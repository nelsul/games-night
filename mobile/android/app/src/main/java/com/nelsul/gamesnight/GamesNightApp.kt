package com.nelsul.gamesnight

import android.app.Application
import androidx.appcompat.app.AppCompatDelegate

class GamesNightApp : Application() {
	override fun onCreate() {
		super.onCreate()
		// The site is dark only. Night mode keeps the theme dark and makes Capacitor's SystemBars pick light icons.
		AppCompatDelegate.setDefaultNightMode(AppCompatDelegate.MODE_NIGHT_YES)
		Notifications.createChannels(this)
		// Redraws the widgets with today's countdown and keeps their midnight alarm set (alarms don't survive a reboot).
		Widgets.refresh(this)
		// The widget picker's sample previews, once per installed build.
		WidgetPreviews.publish(this)
	}
}
