import Foundation

extension Folia {
	/// A player that aims by itself: it tunes the streets (Tests/) and plays the debug stage, and it is
	/// the hint of where to aim on the first street.
	struct Bot {
		/// 1 reads the street perfectly; lower looks again less often and aims off by more.
		var skill: Float = 1
		private var x: Float = 0
		private var wait: Float = 0
		private var rng = RNG(7)

		init(skill: Float = 1) { self.skill = skill }

		/// How much the arches ahead multiply someone shot from x now.
		static func worth(_ sim: Sim, from x: Float) -> Float {
			var factor: Float = 1
			var row = -1
			for g in sim.gates where g.alive && g.gate.row != row {
				let at = sim.time + max(0, g.gate.z - 1.1) / Folia.speed
				if abs(x - g.gate.x(at: at)) < g.gate.half - 0.15 {
					factor *= g.gate.kind.factor
					row = g.gate.row
				}
			}
			return factor
		}

		mutating func aim(_ sim: Sim, dt: Float) -> Float {
			wait -= dt
			if wait > 0 { return x }
			wait = 0.12 + (1 - skill) * 1.3
			var best = -Float.infinity
			var bestX = x
			var c = -Street.cannonReach
			while c <= Street.cannonReach {
				var score = log(Bot.worth(sim, from: c)) * 2.2
				// Rivals coming down the street: the nearer, the more they matter.
				var threat: Float = 0
				for r in sim.rivals where r.marching && r.z < 24 && abs(r.x - c) < 0.9 {
					threat += (24 - r.z) / 24 * 0.25
				}
				score += min(threat, 1.6)
				for g in sim.giants where g.z < 30 && abs(g.x - c) < 1 {
					score += 2.5 + (30 - g.z) / 6
				}
				if abs(c - x) < 0.2 { score += 0.25 }
				if score > best {
					best = score
					bestX = c
				}
				c += 0.25
			}
			x = bestX + (1 - skill) * rng.range(-1.1, 1.1)
			return x
		}
	}
}
