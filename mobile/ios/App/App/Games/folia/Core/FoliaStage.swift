import Foundation

/// Folia: a street carnival. A confetti cannon at the near end of the street shoots revelers
/// ("foliões"); arches along the street multiply the ones who run under them; at the far end, in the
/// square, the rival bloco stands in front of its sound truck. Take the truck to win the street.
///
/// Everything the game declares lives in this namespace: all games share the app's module.
///
/// Core/ is the game without a screen: the streets, the simulation, the run. It builds on its own
/// (`swiftc Core/*.swift` with a main of your own) and into the app's unit tests.
enum Folia {}

extension Folia {
	/// A small seeded generator (SplitMix64): the same seed lays out the same streets on every phone.
	struct RNG {
		var state: UInt64

		init(_ seed: UInt64) { state = seed &+ 0x9E37_79B9_7F4A_7C15 }

		mutating func next() -> UInt64 {
			state &+= 0x9E37_79B9_7F4A_7C15
			var z = state
			z = (z ^ (z >> 30)) &* 0xBF58_476D_1CE4_E5B9
			z = (z ^ (z >> 27)) &* 0x94D0_49BB_1331_11EB
			return z ^ (z >> 31)
		}

		/// 0 ..< 1
		mutating func unit() -> Float { Float(next() >> 40) / Float(1 << 24) }
		mutating func range(_ a: Float, _ b: Float) -> Float { a + (b - a) * unit() }
		/// 0 ..< n
		mutating func int(_ n: Int) -> Int { n <= 1 ? 0 : Int(next() % UInt64(n)) }
		mutating func chance(_ p: Float) -> Bool { unit() < p }
	}

	/// The street, in meters. x runs across it (0 in the middle), z along it from the cannon (0) to the
	/// rival truck. Past `squareStart` the street opens into the square.
	enum Street {
		static let half: Float = 4.6
		static let squareStart: Float = 38
		static let squareFull: Float = 44
		static let squareHalf: Float = 11
		static let blockZ: Float = 45.5
		static let truckZ: Float = 60
		static let truckHalf: Float = 3.4
		static let cannonReach: Float = 4.1

		/// Half the width people can walk on at z.
		static func half(at z: Float) -> Float {
			if z <= squareStart { return half }
			if z >= squareFull { return squareHalf }
			let t = (z - squareStart) / (squareFull - squareStart)
			return half + (squareHalf - half) * t * t * (3 - 2 * t)
		}
	}

	enum GateKind: Equatable {
		/// Everyone who runs under it becomes this many.
		case times(Int)
		/// Rain: half of the ones who run under it go home.
		case rain

		var label: String {
			switch self {
			case .times(let n): return "×\(n)"
			case .rain: return "÷2"
			}
		}

		var factor: Float {
			switch self {
			case .times(let n): return Float(n)
			case .rain: return 0.5
			}
		}
	}

	/// An arch across part of the street.
	struct Gate {
		/// Arches at the same z share a row: nobody passes two of them.
		var row: Int
		var z: Float
		var centerX: Float
		var half: Float
		var kind: GateKind
		/// How many people it still multiplies before its balloons pop; negative for no limit.
		var uses: Int = -1
		/// It slides this far to each side of centerX…
		var sway: Float = 0
		/// …at this many radians a second.
		var swaySpeed: Float = 0
		var swayPhase: Float = 0

		func x(at time: Float) -> Float { sway == 0 ? centerX : centerX + sin(swayPhase + time * swaySpeed) * sway }
	}

	/// A giant puppet that walks down the street and takes many foliões to bring down.
	struct GiantPlan {
		var time: Float
		var hp: Int
		var x: Float
	}

	/// One street of a run.
	struct Stage {
		var number: Int
		var boss: Bool
		var gates: [Gate]
		/// The rival bloco standing in the square.
		var block: Int
		var truckHP: Int
		/// Groups that leave the square and come for the cannon: the first one, the seconds between
		/// them, how many come in the first, and how much each next one grows.
		var firstWave: Float
		var waveEvery: Float
		var waveSize: Int
		var waveGrowth: Float
		/// The share of each group that goes straight for the cannon's line instead of for the foliões.
		var bold: Float
		var giants: [GiantPlan]
		/// How many rivals the cannon's line takes before the street is lost, with no upgrade.
		var line: Int
		/// The most one side of a group takes from the line, however many of it cross: both sides together
		/// leave a little of a whole line standing.
		var groupToll: Int { max(1, line * 9 / 20) }
		/// How many of those a giant puppet counts for.
		var giantCost: Int { max(1, line * 2 / 5) }
		/// Foliões a second a good aim sends up this street: what the rival side was sized from.
		var par: Float = 0
		/// Which colors the street wears (the renderer's business): 0 afternoon, 1 sunset, 2 night.
		var mood: Int = 0
	}

	static let stages = 10

	/// The street for a seed and a number (1...stages). Later streets have more rows of arches, bigger
	/// numbers on them and more rain. The rival side is sized from the arches themselves: `par` is how
	/// many foliões a second a good aim sends up this street, and the rival bloco, its truck and the
	/// groups it sends down are all multiples of it. A street is then a tug of war that a good aim wins
	/// in about half a minute and a careless one loses, whatever the numbers on its arches.
	static func stage(seed: UInt64, number n: Int) -> Stage {
		var rng = RNG(seed &* 0x9E37_79B9 &+ UInt64(n) &* 0x85EB_CA6B)
		let boss = n % 5 == 0
		let rows = n == 1 ? 2 : (n <= 4 ? 3 : 4)
		let rowZ: [Float] = rows == 2 ? [12, 24] : (rows == 3 ? [10, 19, 28] : [9, 16.5, 24, 31.5])
		// How big the numbers get.
		let top = min(2 + n / 3, 5)
		let patterns = n == 1 ? 2 : (n <= 2 ? 3 : 5)

		func value(_ rng: inout RNG, big: Bool) -> Int {
			big ? top : 2 + rng.int(max(1, top - 2))
		}

		var gates: [Gate] = []
		let lane = Street.half - 0.25
		var lastPattern = -1
		for row in 0..<rows {
			let z = rowZ[row]
			var pattern = rng.int(patterns)
			if pattern == lastPattern { pattern = (pattern + 1) % patterns }
			lastPattern = pattern
			switch pattern {
			case 0:
				// Two halves: a small number and a bigger one.
				let left = rng.chance(0.5)
				let a = value(&rng, big: false)
				let b = max(a + 1, value(&rng, big: true))
				gates.append(Gate(row: row, z: z, centerX: -lane / 2 - 0.1, half: lane / 2 - 0.25, kind: .times(left ? b : a)))
				gates.append(Gate(row: row, z: z, centerX: lane / 2 + 0.1, half: lane / 2 - 0.25, kind: .times(left ? a : b)))
			case 1:
				// One arch somewhere in the middle of the street: easy to hit, small number.
				gates.append(Gate(row: row, z: z, centerX: rng.range(-1.6, 1.6), half: 1.9, kind: .times(value(&rng, big: false))))
			case 2:
				// Three thirds, with rain in one of them.
				let third = lane * 2 / 3
				let wet = rng.int(3)
				let best = (wet + 1 + rng.int(2)) % 3
				for i in 0..<3 {
					let x = -lane + third * (Float(i) + 0.5)
					let kind: GateKind = i == wet ? .rain : .times(value(&rng, big: i == best))
					gates.append(Gate(row: row, z: z, centerX: x, half: third / 2 - 0.22, kind: kind))
				}
			case 3:
				// A narrow arch with a big number that slides from side to side, over a wide small one.
				let half: Float = 1.3
				gates.append(Gate(row: row, z: z, centerX: 0, half: half, kind: .times(top + 1),
					sway: lane - half - 0.1, swaySpeed: rng.range(0.55, 0.85) + Float(n) * 0.025, swayPhase: rng.range(0, 6.28)))
			default:
				// Balloons that pop: a big number for a while, next to rain or a small number.
				let side: Float = rng.chance(0.5) ? -1 : 1
				gates.append(Gate(row: row, z: z, centerX: side * (lane / 2 + 0.1), half: lane / 2 - 0.3, kind: .times(top + 2), uses: 20 + n * 12))
				gates.append(Gate(row: row, z: z, centerX: -side * (lane / 2 + 0.1), half: lane / 2 - 0.3, kind: rng.chance(0.4) ? .rain : .times(2)))
			}
		}

		// Par: the best the arches give, averaged over the first seconds (arches slide), with balloons
		// counted as the small number they leave behind once popped.
		var product: Float = 0
		for t in 0..<8 {
			var best: Float = 1
			var c = -Street.cannonReach
			while c <= Street.cannonReach {
				var f: Float = 1
				var seen = -1
				for g in gates where g.row != seen {
					if abs(c - g.x(at: Float(t) + (g.z - 1.1) / speed)) < g.half - 0.15 {
						f *= g.uses > 0 ? 2 : g.kind.factor
						seen = g.row
					}
				}
				best = max(best, f)
				c += 0.25
			}
			product += best / 8
		}
		let par = 4.5 * product * (1 + 0.11 * Float(n - 1))

		var giants: [GiantPlan] = []
		if n >= 3 {
			let count = boss ? (n >= 10 ? 3 : 2) : (n >= 7 ? 2 : 1)
			for i in 0..<count {
				giants.append(GiantPlan(time: 8 + Float(i) * (boss ? 9 : 14) + rng.range(0, 4), hp: Int(par * (boss ? 1.0 : 0.8)), x: rng.range(-3, 3)))
			}
		}
		let hard: Float = boss ? 1.15 : 1
		let wave = max(3, Int(par * 4.5 * (0.14 + 0.0055 * Float(n))))
		return Stage(
			number: n, boss: boss, gates: gates,
			block: min(1400, max(24, Int(par * 3.4 * hard))),
			truckHP: max(30, Int(par * 5.3 * hard)),
			firstWave: n == 1 ? 8 : 5,
			waveEvery: 4.5,
			waveSize: wave,
			waveGrowth: 1.075,
			bold: n == 1 ? 0.3 : 0.6,
			giants: giants,
			line: max(15, Int(Float(wave) * 0.3)),
			par: par,
			mood: boss ? 2 : (n - 1) % 5 >= 2 ? 1 : 0
		)
	}

	/// How fast foliões run, in meters a second.
	static let speed: Float = 7
}
