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

	/** Cotinha's news: a cotinha with you, a payment to confirm, yours confirmed or refused. */
	const val COTINHA = "cotinha"

	fun createChannels(ctx: Context) {
		ctx.getSystemService(NotificationManager::class.java).createNotificationChannels(
			listOf(
				NotificationChannel(MATCH, "Partidas", NotificationManager.IMPORTANCE_HIGH).apply {
					description = "Quando é a sua vez e quando uma partida começa"
				},
				NotificationChannel(INVITES, "Convites e amigo oculto", NotificationManager.IMPORTANCE_DEFAULT).apply {
					description = "Convites para salas e para amigos ocultos, pedidos de amizade"
				},
				NotificationChannel(COTINHA, "Cotinha", NotificationManager.IMPORTANCE_DEFAULT).apply {
					description = "Cotinhas com você, pagamentos para conferir e os seus confirmados"
				},
				NotificationChannel(LIVE, "Partida ao vivo", NotificationManager.IMPORTANCE_LOW).apply {
					description = "A partida em andamento, na tela de bloqueio e na barra de status"
					setShowBadge(false)
				},
			),
		)
	}
}
