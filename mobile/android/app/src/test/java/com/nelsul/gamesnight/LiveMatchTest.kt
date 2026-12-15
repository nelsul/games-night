package com.nelsul.gamesnight

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class LiveMatchTest {
	private val running = MatchState(
		game = "Banco Manaux",
		title = "Rodada 9 de 20",
		status = "Vez do Boto",
		yourTurn = false,
		rows = listOf(MatchRow("Seu saldo", "R$ 1,2 mi")),
		progress = 0.45,
		endsAt = null,
		over = false,
	)

	@Test
	fun myTurnLeadsTheTitle() {
		val mine = running.copy(yourTurn = true)
		assertEquals("Sua vez · Rodada 9 de 20", mine.heading)
		assertEquals(listOf("Vez do Boto", "Seu saldo: R$ 1,2 mi"), mine.lines)
		assertEquals("Rodada 9 de 20", running.heading)
	}

	@Test
	fun theEndNeverSaysSuaVez() {
		val over = running.copy(title = "", status = "Boto venceu!", yourTurn = true, over = true)
		assertEquals("Fim de jogo", over.heading)
	}

	@Test
	fun aGameWithoutAGlanceIsQuiet() {
		val bare = MatchState("Fofoca", "Partida em andamento", "", false, emptyList(), null, null, false)
		assertTrue(bare.quiet)
		assertEquals(emptyList<String>(), bare.lines)
		assertFalse(running.quiet)
		assertFalse(bare.copy(yourTurn = true).quiet)
		assertFalse(bare.copy(endsAt = 1797048000).quiet)
		// The end isn't a live view at all: it's never promoted anyway.
		assertFalse(bare.copy(over = true).quiet)
	}
}
