import XCTest

/// The game with no screen: the streets, a street played by the bot, the run's points.
final class FoliaTests: XCTestCase {
	/// Plays a street with the bot until it is taken or lost (or four minutes pass).
	private func play(seed: UInt64, stage: Int, upgrades: Folia.Upgrades = Folia.Upgrades(), aiming: Bool = true) -> Folia.Sim {
		let sim = Folia.Sim(seed: seed, stage: stage, upgrades: upgrades)
		var bot = Folia.Bot()
		while sim.phase == .playing, sim.time < 240 {
			if aiming { sim.aim = bot.aim(sim, dt: 1.0 / 60) }
			sim.step(1.0 / 60)
		}
		return sim
	}

	func testAStreetIsTheSameForItsSeed() {
		for n in 1...Folia.stages {
			let a = Folia.stage(seed: 99, number: n)
			let b = Folia.stage(seed: 99, number: n)
			XCTAssertEqual(a.gates.map(\.kind), b.gates.map(\.kind))
			XCTAssertEqual(a.gates.map(\.centerX), b.gates.map(\.centerX))
			XCTAssertEqual(a.block, b.block)
			XCTAssertEqual(a.truckHP, b.truckHP)
		}
		XCTAssertNotEqual(Folia.stage(seed: 1, number: 4).gates.map(\.centerX), Folia.stage(seed: 2, number: 4).gates.map(\.centerX))
	}

	func testEveryStreetCanBeWonByItsArches() {
		for seed in UInt64(1)...30 {
			for n in 1...Folia.stages {
				let stage = Folia.stage(seed: seed, number: n)
				XCTAssertGreaterThan(stage.par, 4.5, "street \(n) of seed \(seed) multiplies nobody")
				XCTAssertLessThanOrEqual(stage.block, 1400)
				XCTAssertTrue(stage.gates.allSatisfy { abs($0.centerX) + $0.half <= Folia.Street.half }, "an arch of street \(n) leaves the street")
				XCTAssertLessThanOrEqual(Set(stage.gates.map(\.row)).count, 8, "more rows than a folião's bits")
			}
		}
	}

	func testTheBotTakesTheFirstStreets() {
		for seed in UInt64(1)...3 {
			for n in 1...2 {
				let sim = play(seed: seed, stage: n)
				XCTAssertEqual(sim.phase, .cleared, "street \(n) of seed \(seed)")
				XCTAssertLessThan(sim.time, 90)
			}
		}
	}

	func testNobodyAimingLosesALateStreet() {
		let sim = play(seed: 777, stage: 9, aiming: false)
		XCTAssertEqual(sim.phase, .lost)
		XCTAssertLessThanOrEqual(sim.hp, 0)
	}

	/// Part of every group goes past the foliões, so the line is something to look after; and it is
	/// sized from the street's groups, so it isn't gone at the first one.
	func testTheLineIsWorthSomething() {
		var hurt = 0
		var taken = 0
		for seed in UInt64(1)...12 {
			for n in 2...3 {
				let sim = play(seed: seed, stage: n)
				XCTAssertEqual(sim.maxHP, sim.stage.line)
				if sim.phase == .cleared {
					taken += 1
					if sim.hp < sim.maxHP { hurt += 1 }
				}
			}
			for n in 1...Folia.stages {
				let stage = Folia.stage(seed: seed, number: n)
				XCTAssertGreaterThanOrEqual(stage.line, 15)
				XCTAssertGreaterThan(Float(stage.line) * 5, Float(stage.waveSize), "one group ends street \(n)")
				XCTAssertLessThan(stage.giantCost, stage.line)
			}
		}
		XCTAssertGreaterThan(taken, 12)
		XCTAssertGreaterThan(hurt, 0, "no street was taken with the line touched")
	}

	/// The street goes on for a moment after it is lost, for the eyes only: nothing is decided again.
	func testALostStreetStaysLost() {
		let sim = play(seed: 777, stage: 9, aiming: false)
		XCTAssertEqual(sim.phase, .lost)
		let hp = sim.hp
		for _ in 0..<120 {
			sim.step(1.0 / 60)
			XCTAssertFalse(sim.events.contains { if case .shot = $0 { return true } else { return false } })
		}
		XCTAssertEqual(sim.phase, .lost)
		XCTAssertLessThanOrEqual(sim.hp, hp)
	}

	/// A street with as many foliões as it holds: the arches stop multiplying, the cannon doesn't stop.
	func testTheCannonNeverGoesQuiet() {
		let up = Folia.Upgrades(["rate": 4, "barrels": 2, "glitter": 2, "heart": 1])
		for seed in [UInt64(1_212_619_152), 12345, 777] {
			let sim = Folia.Sim(seed: seed, stage: 10, upgrades: up)
			var bot = Folia.Bot()
			var last: Float = 0
			while sim.phase == .playing, sim.time < 60 {
				sim.aim = bot.aim(sim, dt: 1.0 / 60)
				sim.step(1.0 / 60)
				if sim.events.contains(where: { if case .shot = $0 { return true } else { return false } }) { last = sim.time }
				XCTAssertLessThan(sim.time - last, 0.3, "seed \(seed): a silence at \(sim.time) with \(sim.folks.count) foliões")
			}
		}
	}

	/// One group, both its sides, never takes a whole line: it can't fall in the time between two groups.
	func testOneGroupNeverTakesTheLine() {
		for seed in UInt64(1)...6 {
			for n in 4...Folia.stages {
				let sim = Folia.Sim(seed: seed, stage: n, upgrades: Folia.Upgrades())
				XCTAssertLessThan(sim.stage.groupToll * 2, sim.stage.line)
				sim.aim = 4
				var touched: Float?
				while sim.phase == .playing, sim.time < 60 {
					sim.step(1.0 / 60)
					// A giant puppet is no group: streets where one crosses first don't count.
					if sim.events.contains(where: { if case .giantLeak = $0 { return true } else { return false } }) { break }
					if touched == nil, sim.hp < sim.maxHP { touched = sim.time }
				}
				if sim.phase == .lost, let touched { XCTAssertGreaterThan(sim.time - touched, 1.5, "street \(n) of seed \(seed)") }
			}
		}
	}

	/// Aiming while the street's name is up moves the cannon and starts nothing.
	func testTurningTheCannonStartsNothing() {
		let sim = Folia.Sim(seed: 1, stage: 1, upgrades: Folia.Upgrades())
		sim.aim = 3
		for _ in 0..<60 { sim.turn(1.0 / 60) }
		XCTAssertEqual(sim.cannonX, 3, accuracy: 0.01)
		XCTAssertEqual(sim.time, 0)
		XCTAssertTrue(sim.folks.isEmpty)
	}

	func testTheRivalsLeaveATakenStreet() {
		let sim = play(seed: 1, stage: 1)
		XCTAssertEqual(sim.phase, .cleared)
		XCTAssertEqual(sim.progress, 1)
		let left = sim.rivals.count
		var puffs = 0
		for _ in 0..<20 {
			sim.step(1.0 / 60)
			puffs += sim.events.filter { if case .gone = $0 { return true } else { return false } }.count
			XCTAssertFalse(sim.rivals.contains { $0.z < 12 }, "a rival by the cannon stayed")
		}
		XCTAssertEqual(puffs, left, "every rival leaves in paper")
		XCTAssertTrue(sim.rivals.isEmpty)
		XCTAssertTrue(sim.giants.isEmpty)
	}

	func testCrowdsStayInsideTheirCaps() {
		var all = Folia.Upgrades()
		for _ in 0..<4 { all.add(.rate) }
		for _ in 0..<2 { all.add(.barrels) }
		let sim = Folia.Sim(seed: 12345, stage: 10, upgrades: all)
		var bot = Folia.Bot()
		while sim.phase == .playing, sim.time < 20 {
			sim.aim = bot.aim(sim, dt: 1.0 / 60)
			sim.step(1.0 / 60)
			XCTAssertLessThanOrEqual(sim.folks.count, Folia.Sim.folkCap)
			XCTAssertLessThanOrEqual(sim.rivals.count, Folia.Sim.rivalCap)
		}
	}

	func testPointsStayUnderWhatTheServerAllows() {
		// The same numbers as api/games/folia (MaxScore).
		XCTAssertEqual(Folia.Run.maxScore(cleared: 0), 200)
		XCTAssertEqual(Folia.Run.maxScore(cleared: 1), 1450)
		XCTAssertEqual(Folia.Run.maxScore(cleared: Folia.stages), 17200)
		var total = 0
		for n in 1...Folia.stages {
			total += Folia.Run.clearScore(stage: n, time: 0, hp: 15, maxHP: 15)
			XCTAssertLessThanOrEqual(total + Folia.Run.lostScore(progress: 1), Folia.Run.maxScore(cleared: n))
		}
		XCTAssertEqual(Folia.Run.lostScore(progress: 7), 200)
		XCTAssertEqual(Folia.Run.lostScore(progress: -1), 0)
	}

	func testUpgradesFromTheServer() {
		let u = Folia.Upgrades(["rate": 2, "barrels": 9, "laser": 3, "heart": -1, "glitter": 1.0])
		XCTAssertEqual(u[.rate], 2)
		XCTAssertEqual(u[.barrels], Folia.UpgradeKind.barrels.max)
		XCTAssertEqual(u[.heart], 0)
		XCTAssertEqual(u[.glitter], 1)
		XCTAssertEqual(u.json["rate"], 2)
		XCTAssertNil(u.json["laser"])
		XCTAssertEqual(Folia.Upgrades().line(15), 15)
		XCTAssertEqual(Folia.Upgrades(["heart": 1]).line(40), 60)
		XCTAssertEqual(Folia.Upgrades(["heart": 3]).line(40), 100)
	}

	func testThreeDifferentUpgradesAreOfferedUntilTheyRunOut() {
		var u = Folia.Upgrades()
		for n in 1..<Folia.stages {
			let offers = Folia.Run.offers(seed: 5, stage: n, upgrades: u)
			XCTAssertEqual(offers, Folia.Run.offers(seed: 5, stage: n, upgrades: u))
			XCTAssertEqual(Set(offers).count, offers.count)
			XCTAssertEqual(offers.count, 3)
			XCTAssertTrue(offers.allSatisfy { u[$0] < $0.max })
			u.add(offers[0])
		}
	}
}
