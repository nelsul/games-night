package com.nelsul.gamesnight

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant
import java.time.LocalDate

class ShortcutsTest {
	private val at = Instant.parse("2026-12-11T22:10:00Z")
	private val today = LocalDate.of(2026, 12, 11)
	private val match = MatchGlance("WJT2", "Banco Manaux", "manaux", "playing", true, "Rodada 7 de 20")
	private val santa = SantaGlance("4f1c-uuid", "Natal da Família", LocalDate.of(2026, 12, 24), true)

	@Test
	fun matchThenSecretSanta() {
		val plan = Shortcuts.plan(WidgetData(at, santa, match, 2), at, today)
		assertEquals(
			listOf(
				ShortcutSpec("match", "Banco Manaux", "Partida: Banco Manaux", "/sala/WJT2", ShortcutSpec.Kind.MATCH),
				ShortcutSpec("santa", "Natal da Família", "Natal da Família", "/amigo-oculto/4f1c-uuid", ShortcutSpec.Kind.SANTA),
			),
			plan,
		)
	}

	@Test
	fun theMatchOnlyWhileThereIsOne() {
		assertEquals(listOf("santa"), Shortcuts.plan(WidgetData(at, santa, null, 0), at, today).map { it.id })
		// A snapshot too old to trust, as on the widget.
		assertEquals(listOf("santa"), Shortcuts.plan(WidgetData(at, santa, match, 0), at.plusSeconds(13 * 3600), today).map { it.id })
	}

	@Test
	fun aLobbyIsARoom() {
		val lobby = match.copy(status = "lobby", game = "")
		assertEquals("Sala: WJT2", Shortcuts.plan(WidgetData(at, null, lobby, 0), at, today).single().longLabel)
	}

	@Test
	fun noSecretSantaAfterTheExchange() {
		assertEquals(listOf("match"), Shortcuts.plan(WidgetData(at, santa, match, 0), at, LocalDate.of(2026, 12, 25)).map { it.id })
		assertEquals("santa", Shortcuts.plan(WidgetData(at, santa, null, 0), at, LocalDate.of(2026, 12, 24)).single().id)
	}

	@Test
	fun signingOutRemovesThem() {
		// Sign-out saves an empty snapshot; no snapshot at all is the same.
		assertTrue(Shortcuts.plan(WidgetData(at, null, null, 0), at, today).isEmpty())
		assertTrue(Shortcuts.plan(null, at, today).isEmpty())
	}

	@Test
	fun pathsAreEscaped() {
		val odd = santa.copy(id = "a b/c?")
		assertEquals("/amigo-oculto/a%20b%2Fc%3F", Shortcuts.plan(WidgetData(at, odd, null, 0), at, today).single().path)
		assertEquals("gamesnight://amigo-oculto/a%20b%2Fc%3F", Widgets.deepLink(Shortcuts.plan(WidgetData(at, odd, null, 0), at, today).single().path))
	}

	@Test
	fun previewSampleReadsLikeTheRealThing() {
		val d = WidgetPreviews.sample(today)
		assertEquals("Faltam 12 dias", Widgets.countdown(d.santa!!.exchangeOn, today))
		assertEquals(d.match, Widgets.freshMatch(d, at))
		assertTrue(d.match!!.yourTurn)
	}
}
