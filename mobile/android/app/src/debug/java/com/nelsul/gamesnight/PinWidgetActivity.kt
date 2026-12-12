package com.nelsul.gamesnight

import android.app.Activity
import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.os.Bundle

/**
 * Debug builds only, for testing the widgets without dragging them from the picker:
 * `adb shell am start -n com.nelsul.gamesnight/.PinWidgetActivity --es widget santa` (or match) asks the launcher to add one.
 */
class PinWidgetActivity : Activity() {
	override fun onCreate(savedInstanceState: Bundle?) {
		super.onCreate(savedInstanceState)
		val provider = if (intent.getStringExtra("widget") == "match") MatchWidget::class.java else SantaWidget::class.java
		AppWidgetManager.getInstance(this).requestPinAppWidget(ComponentName(this, provider), null, null)
		finish()
	}
}
