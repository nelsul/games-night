package com.nelsul.gamesnight

import android.Manifest
import android.os.Build
import androidx.core.content.pm.PackageInfoCompat
import com.getcapacitor.JSObject
import com.getcapacitor.PermissionState
import com.getcapacitor.Plugin
import com.getcapacitor.PluginCall
import com.getcapacitor.PluginMethod
import com.getcapacitor.annotation.CapacitorPlugin
import com.getcapacitor.annotation.Permission
import com.getcapacitor.annotation.PermissionCallback
import com.google.firebase.FirebaseApp

/**
 * The app's own plugin, `GamesNight` in JS, with the same API as the iOS one: app info, the widgets' snapshot and the
 * live match. The web calls it only when Capacitor.isNativePlatform().
 */
@CapacitorPlugin(
	name = "GamesNight",
	permissions = [Permission(strings = [Manifest.permission.POST_NOTIFICATIONS], alias = GamesNightPlugin.NOTIFICATIONS)],
)
class GamesNightPlugin : Plugin() {
	companion object {
		const val NOTIFICATIONS = "notifications"
	}

	@PluginMethod
	fun info(call: PluginCall) {
		val p = context.packageManager.getPackageInfo(context.packageName, 0)
		call.resolve(
			JSObject()
				.put("platform", "android")
				.put("version", p.versionName ?: "")
				.put("build", PackageInfoCompat.getLongVersionCode(p).toString())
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

	@PluginMethod
	fun startMatch(call: PluginCall) {
		if (call.getString("room").isNullOrEmpty() || call.getObject("state") == null) return call.reject("room and state are required")
		// iOS shows a Live Activity without asking; here the notification permission is needed, so ask the first time.
		if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && getPermissionState(NOTIFICATIONS) == PermissionState.PROMPT) {
			requestPermissionForAlias(NOTIFICATIONS, call, "startAfterPermission")
			return
		}
		start(call)
	}

	@PermissionCallback
	private fun startAfterPermission(call: PluginCall) = start(call)

	private fun start(call: PluginCall) {
		val started = LiveMatch.start(context, call.getString("room")!!, call.getString("gameId") ?: "", MatchState.parse(call.getObject("state")))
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
