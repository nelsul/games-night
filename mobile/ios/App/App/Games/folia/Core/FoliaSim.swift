import Foundation

extension Folia {
	/// One street being played. The screen feeds it the aim and the time, draws what it holds and
	/// plays what it reports in `events`.
	final class Sim {
		struct Folk {
			var x: Float
			var z: Float
			/// Height off the ground: they pop out of the cannon and hop when an arch makes them.
			var y: Float
			var vy: Float
			var phase: Float
			/// Which of the bloco's outfits they wear.
			var look: UInt8
			/// The rows of arches already behind them, one bit each.
			var rows: UInt8
			var dead = false
			/// Where they are heading, once past the street: a rival or the truck.
			var tx: Float = 0
			var tz: Float = 0
			/// Sideways pull toward a rival group coming down the street.
			var pull: Float = 0
			var think: Float
		}

		struct Rival {
			var x: Float
			var z: Float
			var phase: Float
			var look: UInt8
			/// Coming down the street for the cannon, or standing in the square.
			var marching: Bool
			/// Goes straight for the cannon's line, whoever is on the street: only the aim stops it.
			var bold = false
			/// The group it came down with (its place in `tolls`).
			var group = 0
			var dead = false
			/// Sideways pull toward the foliões just ahead, and when to look again.
			var pull: Float = 0
			var think: Float = 0
		}

		struct Giant {
			var x: Float
			var z: Float
			var phase: Float
			var hp: Int
			var maxHP: Int
			/// 1 right after a hit, fading.
			var flash: Float = 0
		}

		struct GateState {
			let gate: Gate
			var x: Float
			var uses: Int
			var alive = true
			var flash: Float = 0
		}

		/// Once cleared or lost the street decides nothing more, but it goes on a little for the eyes.
		enum Phase { case playing, cleared, lost }

		enum Event {
			case shot
			/// People ran under arch `index` and `made` more appeared.
			case gate(index: Int, x: Float, z: Float, made: Int)
			case rain(x: Float, z: Float)
			case clash(x: Float, z: Float)
			case truckHit(x: Float)
			/// A rival reached the cannon's end of the street.
			case leak(x: Float)
			case giantHit(x: Float, z: Float)
			case giantDown(x: Float, z: Float)
			case giantIn(x: Float)
			case giantLeak(x: Float)
			case popped(index: Int)
			case wave(x: Float)
			/// A rival still on the street when it is taken leaves in a puff of paper.
			case gone(x: Float, z: Float)
			case cleared
			case lost
		}

		static let folkCap = 3200
		/// Places under the cap only the cannon fills: arches stop multiplying first, so it never goes quiet.
		static let cannonRoom = 200
		static let rivalCap = 3200
		static let reach: Float = 0.45

		let stage: Stage
		let upgrades: Upgrades

		private(set) var folks: [Folk] = []
		private(set) var rivals: [Rival] = []
		private(set) var giants: [Giant] = []
		private(set) var gates: [GateState] = []
		private(set) var phase: Phase = .playing
		private(set) var time: Float = 0
		private(set) var cannonX: Float = 0
		/// 1 right after a shot, fading: the cannon's recoil.
		private(set) var kick: Float = 0
		private(set) var hp: Int
		let maxHP: Int
		private(set) var truckHP: Int
		/// Rivals still standing in the square.
		private(set) var blockLeft: Int
		/// Where the person wants the cannon.
		var aim: Float = 0
		/// What happened in the last step; the screen empties it.
		var events: [Event] = []
		/// Encounters in the last step (there can be more of them than events).
		private(set) var clashes = 0

		private var rng: RNG
		private var fireClock: Float = 0
		private var nextWave: Float
		private var waveSize: Float
		/// The second side of a group, a moment behind the first.
		private var secondSide: (time: Float, count: Int)?
		/// What each group may still take from the line: never all of it, however big the group, so there is
		/// always a next moment to answer in.
		private var tolls: [Int] = []
		/// Once the street is taken, the rivals beyond the first of these and before the second are gone.
		private var goneFrom: Float = Street.truckZ
		private var goneTo: Float = 12
		private var giantPlan: [GiantPlan]
		private var born: [Folk] = []
		private var shots = 0
		private let lastGateZ: Float

		// Who is where, for encounters and elbow room: a grid of 0.6 m cells, each a linked list.
		private static let cell: Float = 0.6
		private static let cols = 44
		private static let rowsZ = 110
		private static let minX: Float = -13.2
		private static let minZ: Float = -2
		private var rivalHead = [Int32](repeating: -1, count: Sim.cols * Sim.rowsZ)
		private var rivalNext: [Int32] = []
		private var folkHead = [Int32](repeating: -1, count: Sim.cols * Sim.rowsZ)
		private var folkNext: [Int32] = []
		// The rival bloco's front, by 1 m columns across the square: the nearest standing rival in each.
		private static let buckets = 24
		private var frontZ = [Float](repeating: .infinity, count: Sim.buckets)
		private var frontX = [Float](repeating: 0, count: Sim.buckets)

		init(seed: UInt64, stage number: Int, upgrades: Upgrades) {
			let stage = Folia.stage(seed: seed, number: number)
			self.stage = stage
			self.upgrades = upgrades
			rng = RNG(seed ^ (UInt64(number) &* 0xA24B_AED4_963E_E407))
			maxHP = upgrades.line(stage.line)
			hp = maxHP
			truckHP = stage.truckHP
			blockLeft = stage.block
			nextWave = stage.firstWave
			waveSize = Float(stage.waveSize)
			giantPlan = stage.giants.sorted { $0.time < $1.time }
			gates = stage.gates.map { GateState(gate: $0, x: $0.x(at: 0), uses: $0.uses) }
			folks.reserveCapacity(Sim.folkCap + 64)
			rivals.reserveCapacity(Sim.rivalCap)
			lastGateZ = stage.gates.map(\.z).max() ?? 0
			placeBlock(stage.block)
		}

		/// Stands the rival bloco in the square, front rows first, tighter when it is big.
		private func placeBlock(_ count: Int) {
			let gap: Float = count > 700 ? 0.44 : 0.52
			var z = Street.blockZ
			var placed = 0
			var row = 0
			while placed < count, z < Street.truckZ - 2.2 {
				let half = Street.half(at: z) - 0.5
				let n = Int(half * 2 / gap)
				let shift: Float = row % 2 == 0 ? 0 : gap / 2
				// From the middle outward, so a small bloco stands in front of its truck.
				for k in 0..<n where placed < count {
					let side: Float = k % 2 == 0 ? 1 : -1
					let x = side * (Float((k + 1) / 2) * gap) + shift * side
					if abs(x) > half { continue }
					rivals.append(Rival(x: x + rng.range(-0.06, 0.06), z: z + rng.range(-0.06, 0.06), phase: rng.range(0, 6.28), look: UInt8(rng.int(8)), marching: false))
					placed += 1
				}
				z += gap * 0.9
				row += 1
			}
			blockLeft = placed
		}

		/// How much of the rival bloco and its truck is gone, 0...1.
		var progress: Float {
			if phase == .cleared { return 1 }
			let all = Float(stage.block + stage.truckHP)
			return all > 0 ? 1 - Float(blockLeft + max(0, truckHP)) / all : 1
		}

		var marching: Int { rivals.count - blockLeft }

		/// How much of the line whoever is about to reach it would take: rivals and giant puppets in the last meters.
		var threat: Int {
			var n = 0
			for r in rivals where r.marching && r.z < 10 { n += 1 }
			for g in giants where g.z < 10 { n += stage.giantCost }
			return n
		}

		// MARK: A step

		func step(_ elapsed: Float) {
			events.removeAll(keepingCapacity: true)
			clashes = 0
			let dt = min(max(elapsed, 0), 1.0 / 30)
			kick = max(0, kick - dt * 6)
			for i in gates.indices { gates[i].flash = max(0, gates[i].flash - dt * 4) }
			for i in giants.indices { giants[i].flash = max(0, giants[i].flash - dt * 2.6) }
			if phase == .cleared {
				// Whoever was in the air lands, to dance on the ground.
				for i in folks.indices where folks[i].y > 0 { folks[i].y = max(0, folks[i].y - dt * 4) }
				leave(dt)
				return
			}
			time += dt
			for i in gates.indices where gates[i].alive { gates[i].x = gates[i].gate.x(at: time) }
			if phase == .playing {
				turn(dt)
				fireClock += dt * upgrades.fireRate
				while fireClock >= 1 {
					fireClock -= 1
					fire()
				}
				if time >= nextWave {
					nextWave += stage.waveEvery
					wave()
				}
				if let side = secondSide, time >= side.time {
					secondSide = nil
					group(side.count)
				}
				while let plan = giantPlan.first, time >= plan.time {
					giantPlan.removeFirst()
					giants.append(Giant(x: plan.x, z: Street.squareStart + 2, phase: rng.range(0, 6.28), hp: plan.hp, maxHP: plan.hp))
					events.append(.giantIn(x: plan.x))
				}
			}

			index()
			moveRivals(dt)
			moveFolks(dt)
			meet()
			moveGiants(dt)
			sweep()

			guard phase == .playing else { return }
			if truckHP <= 0 {
				phase = .cleared
				events.append(.cleared)
			} else if hp <= 0 {
				phase = .lost
				events.append(.lost)
			}
		}

		/// Moves the cannon toward the aim, and nothing else: before the street begins, that is all that moves.
		func turn(_ dt: Float) {
			let want = max(-Street.cannonReach, min(Street.cannonReach, aim))
			let most = 18 * dt
			cannonX += max(-most, min(most, want - cannonX))
		}

		private func fire() {
			shots += 1
			let n = upgrades.doubles == 2 || (upgrades.doubles == 1 && shots % 2 == 0) ? 2 : 1
			guard folks.count + born.count + n <= Sim.folkCap else { return }
			for b in 0..<n {
				let off = n == 1 ? 0 : (Float(b) - Float(n - 1) / 2) * 0.55
				born.append(Folk(x: cannonX + off + rng.range(-0.05, 0.05), z: 1.1, y: 0.9, vy: 2.8, phase: rng.range(0, 6.28), look: UInt8(rng.int(8)), rows: 0, think: rng.unit() * 0.2))
			}
			kick = 1
			events.append(.shot)
		}

		/// A group leaves the square for the cannon.
		private func wave() {
			let all = min(Int(waveSize), Sim.rivalCap - rivals.count)
			waveSize *= stage.waveGrowth
			guard all > 0 else { return }
			if all >= 40, stage.number >= 4 {
				group(all / 2)
				secondSide = (time + 1.4, all - all / 2)
			} else {
				group(all)
			}
		}

		/// Rivals side by side somewhere across the street.
		private func group(_ count: Int) {
			let n = min(count, Sim.rivalCap - rivals.count)
			guard n > 0 else { return }
			let cx = rng.range(-3.4, 3.4)
			let spread = min(2.6, 0.35 + sqrt(Float(n)) * 0.17)
			tolls.append(stage.groupToll)
			for _ in 0..<n {
				let x = max(-Street.half + 0.4, min(Street.half - 0.4, cx + rng.range(-spread, spread)))
				rivals.append(Rival(x: x, z: Street.squareStart + rng.range(0, 1 + spread * 2.4), phase: rng.range(0, 6.28), look: UInt8(rng.int(8)), marching: true, bold: rng.chance(stage.bold), group: tolls.count - 1))
			}
			events.append(.wave(x: cx))
		}

		/// The street is taken: whoever is left of the rivals goes, from both ends to the middle in a fifth of
		/// a second. The ones by the cannon go at once, before the camera lifts and leaves them out of sight.
		private func leave(_ dt: Float) {
			func gone(_ z: Float) -> Bool { z >= goneFrom || z <= goneTo }
			defer {
				goneFrom -= dt * 130
				goneTo += dt * 130
			}
			guard !rivals.isEmpty || !giants.isEmpty else { return }
			for i in rivals.indices where gone(rivals[i].z) {
				rivals[i].dead = true
				events.append(.gone(x: rivals[i].x, z: rivals[i].z))
			}
			for g in giants where gone(g.z) { events.append(.giantDown(x: g.x, z: g.z)) }
			giants.removeAll { gone($0.z) }
			blockLeft = 0
			sweep()
		}

		private func moveRivals(_ dt: Float) {
			let pace = 3.1 + Float(stage.number) * 0.09
			for i in rivals.indices where rivals[i].marching {
				rivals[i].think -= dt
				if rivals[i].think <= 0 {
					rivals[i].think = 0.25 + Float(i % 7) * 0.01
					rivals[i].pull = rivals[i].bold ? 0 : seek(x: rivals[i].x, z: rivals[i].z)
				}
				let wall = Street.half(at: rivals[i].z) - 0.3
				rivals[i].x = max(-wall, min(wall, rivals[i].x + rivals[i].pull * dt))
				rivals[i].z -= pace * dt
				if phase == .lost {
					// The line is gone: they run on past the cannon.
					if rivals[i].z < -9 { rivals[i].dead = true }
				} else if rivals[i].z <= 0.5 {
					rivals[i].dead = true
					let from = rivals[i].group
					if tolls[from] > 0 {
						tolls[from] -= 1
						hp -= 1
					}
					if events.count < 96 { events.append(.leak(x: rivals[i].x)) }
				}
			}
		}

		private func cellOf(_ x: Float, _ z: Float) -> Int {
			let cx = min(Sim.cols - 1, max(0, Int((x - Sim.minX) / Sim.cell)))
			let cz = min(Sim.rowsZ - 1, max(0, Int((z - Sim.minZ) / Sim.cell)))
			return cz * Sim.cols + cx
		}

		/// Rebuilds the two grids and the rival front.
		private func index() {
			for i in rivalHead.indices { rivalHead[i] = -1 }
			for i in folkHead.indices { folkHead[i] = -1 }
			for b in 0..<Sim.buckets { frontZ[b] = .infinity }
			if rivalNext.count < rivals.count { rivalNext = [Int32](repeating: -1, count: rivals.count + 256) }
			if folkNext.count < folks.count { folkNext = [Int32](repeating: -1, count: folks.count + 256) }
			var standing = 0
			for i in rivals.indices where !rivals[i].dead {
				let r = rivals[i]
				let c = cellOf(r.x, r.z)
				rivalNext[i] = rivalHead[c]
				rivalHead[c] = Int32(i)
				if !r.marching {
					standing += 1
					let b = min(Sim.buckets - 1, max(0, Int(r.x + Float(Sim.buckets) / 2)))
					if r.z < frontZ[b] {
						frontZ[b] = r.z
						frontX[b] = r.x
					}
				}
			}
			blockLeft = standing
			for i in folks.indices {
				let c = cellOf(folks[i].x, folks[i].z)
				folkNext[i] = folkHead[c]
				folkHead[c] = Int32(i)
			}
		}

		private func moveFolks(_ dt: Float) {
			let speed = Folia.speed
			let rain = upgrades.rain
			let encore = upgrades.encore
			let streetEnd = Street.squareStart - 1.5
			let cap = Sim.folkCap - Sim.cannonRoom
			let count = folks.count
			let gateCount = gates.count
			folks.withUnsafeMutableBufferPointer { fp in
				for i in 0..<count {
					var f = fp[i]
					if f.y > 0 || f.vy != 0 {
						f.vy -= 15 * dt
						f.y += f.vy * dt
						if f.y <= 0 {
							f.y = 0
							f.vy = 0
						}
					}
					let was = f.z
					var vx: Float = 0
					var vz: Float = speed
					f.think -= dt
					if f.z < streetEnd {
						if f.think <= 0 {
							f.think = 0.22
							f.pull = self.pull(x: f.x, z: f.z)
						}
						vx = f.pull
					} else {
						if f.think <= 0 {
							f.think = 0.3
							(f.tx, f.tz) = self.target(x: f.x, z: f.z)
						}
						let dx = f.tx - f.x
						let dz = f.tz - f.z
						let d = max(0.001, (dx * dx + dz * dz).squareRoot())
						vx = dx / d * speed
						vz = dz / d * speed
						// Down the last of the street they still walk forward, drifting to their target.
						if f.z < Street.squareFull, vz < speed * 0.6 {
							vz = speed * 0.6
						}
					}
					// Elbow room: a push away from whoever stands too close.
					var px: Float = 0
					var pz: Float = 0
					let cx = min(Sim.cols - 1, max(0, Int((f.x - Sim.minX) / Sim.cell)))
					let cz = min(Sim.rowsZ - 1, max(0, Int((f.z - Sim.minZ) / Sim.cell)))
					var seen = 0
					scan: for gz in max(0, cz - 1)...min(Sim.rowsZ - 1, cz + 1) {
						for gx in max(0, cx - 1)...min(Sim.cols - 1, cx + 1) {
							var j = self.folkHead[gz * Sim.cols + gx]
							while j >= 0 {
								if Int(j) != i {
									let o = fp[Int(j)]
									let dx = f.x - o.x
									let dz = f.z - o.z
									let d2 = dx * dx + dz * dz
									if d2 < 0.2 {
										let d = max(0.02, d2.squareRoot())
										let push = (0.447 - d) / 0.447
										px += dx / d * push
										pz += dz / d * push
										seen += 1
										if seen >= 6 { break scan }
									}
								}
								j = self.folkNext[Int(j)]
							}
						}
					}
					f.x += (vx + px * 3.2) * dt
					f.z += (vz + pz * 1.6) * dt
					if f.z < was, was < streetEnd { f.z = was }
					let wall = Street.half(at: f.z) - 0.28
					f.x = max(-wall, min(wall, f.x))
					f.phase += dt * 11

					// Arches.
					if f.z < streetEnd + 2 {
						for g in 0..<gateCount {
							let gate = self.gates[g]
							let bit = UInt8(1) << UInt8(gate.gate.row)
							if f.rows & bit != 0 || !(was < gate.gate.z && f.z >= gate.gate.z) { continue }
							guard gate.alive, abs(f.x - gate.x) < gate.gate.half else { continue }
							f.rows |= bit
							switch gate.gate.kind {
							case .times(let k):
								let room = cap - count - self.born.count
								let made = max(0, min(k - 1, room))
								for _ in 0..<made {
									var twin = f
									twin.x = max(-wall, min(wall, f.x + self.rng.range(-0.7, 0.7)))
									twin.z = f.z - self.rng.range(0, 0.7)
									twin.y = 0.05
									twin.vy = self.rng.range(2.2, 3.6)
									twin.phase = self.rng.range(0, 6.28)
									twin.look = UInt8(self.rng.int(8))
									twin.think = self.rng.unit() * 0.2
									self.born.append(twin)
								}
								self.gates[g].flash = min(1, self.gates[g].flash + 0.35)
								if self.events.count < 96 { self.events.append(.gate(index: g, x: f.x, z: f.z, made: made)) }
								if gate.uses > 0 {
									self.gates[g].uses -= 1
									if self.gates[g].uses == 0 {
										self.gates[g].alive = false
										self.events.append(.popped(index: g))
									}
								}
							case .rain:
								self.gates[g].flash = 1
								if rain > 0, self.rng.chance(rain) {
									f.dead = true
									if self.events.count < 96 { self.events.append(.rain(x: f.x, z: f.z)) }
								}
							}
						}
						// The rows they ran past beside an arch are behind them too.
						for g in 0..<gateCount where was < self.gates[g].gate.z && f.z >= self.gates[g].gate.z {
							f.rows |= UInt8(1) << UInt8(self.gates[g].gate.row)
						}
					}

					// The truck.
					if !f.dead, f.z >= Street.truckZ - 1.5, abs(f.x) < Street.truckHalf + 0.5, self.blockLeft == 0 || f.z >= Street.truckZ - 1.2 {
						f.dead = true
						self.truckHP -= encore > 0 && self.rng.chance(encore) ? 2 : 1
						if self.events.count < 96 { self.events.append(.truckHit(x: f.x)) }
					}
					f.z = min(f.z, Street.truckZ - 1)
					fp[i] = f
				}
			}
		}

		/// A marching rival's sideways speed: toward the nearest folião down the street, or the cannon.
		private func seek(x: Float, z: Float) -> Float {
			let cx = min(Sim.cols - 1, max(0, Int((x - Sim.minX) / Sim.cell)))
			let cz = min(Sim.rowsZ - 1, max(0, Int((z - Sim.minZ) / Sim.cell)))
			var best: Float = .infinity
			var bx = cannonX
			for gz in max(0, cz - 9)...cz {
				for gx in max(0, cx - 7)...min(Sim.cols - 1, cx + 7) {
					var j = folkHead[gz * Sim.cols + gx]
					while j >= 0 {
						let f = folks[Int(j)]
						if f.z <= z {
							let d = abs(f.x - x) * 1.5 + (z - f.z)
							if d < best {
								best = d
								bx = f.x
							}
						}
						j = folkNext[Int(j)]
					}
				}
			}
			let want = (bx - x) * (best.isFinite ? 3 : 0.5)
			return max(-2.6, min(2.6, want))
		}

		/// Sideways speed toward the nearest rival coming down the street just ahead, or 0.
		private func pull(x: Float, z: Float) -> Float {
			let cx = min(Sim.cols - 1, max(0, Int((x - Sim.minX) / Sim.cell)))
			let cz = min(Sim.rowsZ - 1, max(0, Int((z - Sim.minZ) / Sim.cell)))
			var best: Float = .infinity
			var bx: Float = x
			// Before the last arch people keep to their lane, or they would miss it; past it they go
			// after whoever comes down the street.
			let wide = z > lastGateZ ? 8 : 3
			for gz in cz...min(Sim.rowsZ - 1, cz + (z > lastGateZ ? 9 : 6)) {
				for gx in max(0, cx - wide)...min(Sim.cols - 1, cx + wide) {
					var j = rivalHead[gz * Sim.cols + gx]
					while j >= 0 {
						let r = rivals[Int(j)]
						if !r.dead, r.z >= z {
							let d = abs(r.x - x) * 1.5 + (r.z - z)
							if d < best {
								best = d
								bx = r.x
							}
						}
						j = rivalNext[Int(j)]
					}
				}
			}
			for g in giants where g.z > z && g.z - z < 7 && abs(g.x - x) < 3.2 {
				bx = g.x
				best = 0
			}
			guard best.isFinite else { return 0 }
			return max(-4, min(4, (bx - x) * 4))
		}

		/// Where someone in the square goes: the nearest of the rival front, or the truck once it is alone.
		private func target(x: Float, z: Float) -> (Float, Float) {
			var best: Float = .infinity
			var out: (Float, Float) = (max(-Street.truckHalf, min(Street.truckHalf, x * 0.4)), Street.truckZ)
			guard blockLeft > 0 else { return out }
			for b in 0..<Sim.buckets where frontZ[b].isFinite {
				let dx = abs(frontX[b] - x)
				let dz = frontZ[b] - z
				let cost = dx + abs(dz) * 0.55
				if cost < best {
					best = cost
					out = (frontX[b], frontZ[b])
				}
			}
			return out
		}

		/// Encounters: a folião and a rival who touch both go home.
		private func meet() {
			let survive = upgrades.survive
			for i in folks.indices where !folks[i].dead && folks[i].y < 0.7 {
				let f = folks[i]
				let cx = min(Sim.cols - 1, max(0, Int((f.x - Sim.minX) / Sim.cell)))
				let cz = min(Sim.rowsZ - 1, max(0, Int((f.z - Sim.minZ) / Sim.cell)))
				found: for gz in max(0, cz - 1)...min(Sim.rowsZ - 1, cz + 1) {
					for gx in max(0, cx - 1)...min(Sim.cols - 1, cx + 1) {
						var j = rivalHead[gz * Sim.cols + gx]
						while j >= 0 {
							let k = Int(j)
							if !rivals[k].dead {
								let dx = rivals[k].x - f.x
								let dz = rivals[k].z - f.z
								if dx * dx + dz * dz < Sim.reach * Sim.reach {
									rivals[k].dead = true
									clashes += 1
									if events.count < 96 { events.append(.clash(x: (f.x + rivals[k].x) / 2, z: (f.z + rivals[k].z) / 2)) }
									if survive <= 0 || !rng.chance(survive) { folks[i].dead = true }
									break found
								}
							}
							j = rivalNext[k]
						}
					}
				}
			}
		}

		private func moveGiants(_ dt: Float) {
			var i = 0
			while i < giants.count {
				giants[i].z -= 1.25 * dt
				giants[i].phase += dt * 3
				let g = giants[i]
				var hp = g.hp
				for k in folks.indices where !folks[k].dead && hp > 0 {
					let dx = folks[k].x - g.x
					let dz = folks[k].z - g.z
					if dx * dx + dz * dz < 0.9 {
						folks[k].dead = true
						hp -= 1
						if events.count < 96 { events.append(.giantHit(x: folks[k].x, z: folks[k].z)) }
					}
				}
				if hp != g.hp {
					giants[i].hp = hp
					// One wink at a time: under a stream of hits it would stay lit, a white shape.
					if giants[i].flash <= 0 { giants[i].flash = 1 }
				}
				if hp <= 0 {
					events.append(.giantDown(x: g.x, z: g.z))
					giants.remove(at: i)
				} else if g.z <= 1 {
					self.hp -= stage.giantCost
					events.append(.giantLeak(x: g.x))
					giants.remove(at: i)
				} else {
					i += 1
				}
			}
		}

		/// Takes out who went home and lets in who was born this step.
		private func sweep() {
			var i = 0
			while i < folks.count {
				if folks[i].dead {
					folks.swapAt(i, folks.count - 1)
					folks.removeLast()
				} else {
					i += 1
				}
			}
			i = 0
			while i < rivals.count {
				if rivals[i].dead {
					rivals.swapAt(i, rivals.count - 1)
					rivals.removeLast()
				} else {
					i += 1
				}
			}
			if !born.isEmpty {
				folks.append(contentsOf: born)
				born.removeAll(keepingCapacity: true)
			}
		}
	}
}
