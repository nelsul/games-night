package com.nelsul.gamesnight

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import java.time.Instant
import java.time.LocalDate

class WidgetsTest {
	private val today = LocalDate.of(2026, 12, 11)

	@Test
	fun countdownCountsCalendarDays() {
		assertEquals("Faltam 13 dias", Widgets.countdown(LocalDate.of(2026, 12, 24), today))
		assertEquals("Falta 1 dia", Widgets.countdown(LocalDate.of(2026, 12, 12), today))
		assertEquals("Hoje!", Widgets.countdown(today, today))
		// Across the new year and a leap day.
		assertEquals("Faltam 448 dias", Widgets.countdown(LocalDate.of(2028, 3, 3), today))
	}

	@Test
	fun countdownShowsNothingAfterTheDay() {
		assertNull(Widgets.countdown(LocalDate.of(2026, 12, 10), today))
	}

	@Test
	fun shortDateIsPortuguese() {
		assertEquals("24 de dez.", Widgets.shortDate(LocalDate.of(2026, 12, 24)))
	}

	@Test
	fun deepLinksMapPathsToTheScheme() {
		assertEquals("gamesnight://sala/WJT2", Widgets.deepLink("/sala/WJT2"))
		assertEquals("gamesnight://amigo-oculto/abc", Widgets.deepLink("/amigo-oculto/abc"))
		assertEquals("gamesnight://", Widgets.deepLink("/"))
	}

	@Test
	fun staleMatchesAreHidden() {
		val match = MatchGlance("WJT2", "Banco Manaux", "manaux", "playing", true, "Rodada 7 de 20")
		val at = Instant.parse("2026-12-11T22:10:00Z")
		val data = WidgetData(at, null, match, 0)
		assertEquals(match, Widgets.freshMatch(data, at.plusSeconds(3600)))
		assertNull(Widgets.freshMatch(data, at.plusSeconds(13 * 3600)))
		assertEquals(match, Widgets.freshMatch(data.copy(updatedAt = null), at))
	}
}
