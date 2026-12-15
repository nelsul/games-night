package com.nelsul.gamesnight

import com.getcapacitor.JSObject
import com.getcapacitor.Plugin
import com.getcapacitor.PluginCall
import com.getcapacitor.PluginMethod
import com.getcapacitor.annotation.CapacitorPlugin
import com.google.firebase.FirebaseApp

/**
 * The app's own plugin, `GamesNight` in JS, with the same API as the iOS one: app info, the widgets' snapshot and the
 * live match. The web calls it only when Capacitor.isNativePlatform().
 */
@CapacitorPlugin(name = "GamesNight")
class GamesNightPlugin : Plugin() {
	@PluginMethod
	fun info(call: PluginCall) {
		val p = context.packageManager.getPackageInfo(context.packageName, 0)
		call.resolve(
			JSObject()
				.put("platform", "android")
				.put("version", p.versionName ?: "")
				.put("build", p.longVersionCode.toString())
				// Firebase starts only when google-services.json was in the build; without it the web must not register for push.
				.put("push", FirebaseApp.getApps(context).isNotEmpty())
				.put("liveActivities", true)
				.put("sandbox", false),
		)
	}

	@PluginMethod
	fun setWidgetData(call: PluginCall) {
		val data = call.getObject("data") ?: return call.reject("data is required")
		Widgets.save(context, data)
		call.resolve()
	}

	/**
	 * Needs the notification permission, unlike iOS's Live Activity, and never asks for it: over a match's board the
	 * system's prompt would come out of the blue. The site asks first in its own words, in a lobby (notify-ask.svelte.ts),
	 * then through the push plugin. Without it this answers started: false.
	 */
	@PluginMethod
	fun startMatch(call: PluginCall) {
		val room = call.getString("room")
		val state = call.getObject("state")
		if (room.isNullOrEmpty() || state == null) return call.reject("room and state are required")
		val started = LiveMatch.start(context, room, call.getString("gameId") ?: "", MatchState.parse(state))
		call.resolve(JSObject().put("started", started))
	}

	@PluginMethod
	fun updateMatch(call: PluginCall) {
		val room = call.getString("room")
		val state = call.getObject("state")
		if (room.isNullOrEmpty() || state == null) return call.reject("room and state are required")
		LiveMatch.update(context, room, MatchState.parse(state))
		call.resolve()
	}

	@PluginMethod
	fun endMatch(call: PluginCall) {
		LiveMatch.end(context, call.getString("room")?.takeIf { it.isNotEmpty() }, call.getObject("state")?.let { MatchState.parse(it) })
		call.resolve()
	}
}
