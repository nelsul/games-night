package com.nelsul.gamesnight

import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Context

/** The notification channels, by the ids the server's FCM pushes name (android.notification.channel_id). */
object Notifications {
	/** "Sua vez", a match starting. */
	const val MATCH = "jogo"

	/** Room and Secret Santa invites, friend requests. Also FCM's default, for pushes that name no channel. */
	const val INVITES = "convites"

	/** The ongoing live match (LiveMatch): quiet, it only shows. */
	const val LIVE = "partida-ao-vivo"

	fun createChannels(ctx: Context) {
		ctx.getSystemService(NotificationManager::class.java).createNotificationChannels(
			listOf(
				NotificationChannel(MATCH, "Partidas", NotificationManager.IMPORTANCE_HIGH).apply {
					description = "Quando é a sua vez e quando uma partida começa"
				},
				NotificationChannel(INVITES, "Convites e amigo oculto", NotificationManager.IMPORTANCE_DEFAULT).apply {
					description = "Convites para salas e para amigos ocultos, pedidos de amizade"
				},
				NotificationChannel(LIVE, "Partida ao vivo", NotificationManager.IMPORTANCE_LOW).apply {
					description = "A partida em andamento, na tela de bloqueio e na barra de status"
					setShowBadge(false)
				},
			),
		)
	}
}
