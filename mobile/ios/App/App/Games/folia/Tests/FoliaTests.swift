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
		XCTAssertEqual(Folia.Upgrades().maxHP, 15)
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
