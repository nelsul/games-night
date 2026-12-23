import MetalKit
import simd

extension Folia {
	/// Draws a street with Metal: the sky, the ground, the houses, the arches, the cannon, the truck and
	/// the two blocos, every folião one instance of the same small mesh, with the sun's shadows.
	final class Renderer {
		struct Uniforms {
			var viewProj = Mat.identity
			var lightViewProj = Mat.identity
			var cameraPos = SIMD4<Float>(repeating: 0)
			var cameraRight = SIMD4<Float>(repeating: 0)
			var cameraUp = SIMD4<Float>(repeating: 0)
			var sunDir = SIMD4<Float>(repeating: 0)
			var sunColor = SIMD4<Float>(repeating: 0)
			var skyLight = SIMD4<Float>(repeating: 0)
			var groundLight = SIMD4<Float>(repeating: 0)
			var fogColor = SIMD4<Float>(repeating: 0)
			var fog = SIMD4<Float>(repeating: 0)
			var zenith = SIMD4<Float>(repeating: 0)
			var horizon = SIMD4<Float>(repeating: 0)
			var street = SIMD4<Float>(repeating: 0)
		}

		struct Instance {
			var posYaw: SIMD4<Float>
			var sizePhase: SIMD4<Float>
			/// Motion, flash, motion speed, material.
			var misc: SIMD4<Float>
			var c0: SIMD4<Float>
			var c1: SIMD4<Float>
			var c2: SIMD4<Float>
		}

		struct Glyph {
			var posHeight: SIMD4<Float>
			var uvRect: SIMD4<Float>
			var color: SIMD4<Float>
			var misc: SIMD4<Float>
		}

		struct Speck {
			var posSize: SIMD4<Float>
			var color: SIMD4<Float>
		}

		private struct Mesh {
			let vertices: MTLBuffer
			let indices: MTLBuffer
			let count: Int
		}

		private struct Particle {
			var p: SIMD3<Float>
			var v: SIMD3<Float>
			var life: Float
			var size: Float
			var color: SIMD3<Float>
			var turn: Float
			var spin: Float
		}

		/// What the sky and the light look like: afternoon, sunset, night.
		private struct Mood {
			let zenith, horizon, sun, sky, ground, fog: SIMD4<Float>
			let night: Float
			let shade: Float
		}

		private static let moods: [Mood] = [
			Mood(zenith: rgb(0x2E8BEF), horizon: rgb(0xBFE4FF), sun: rgb(0xFFF1D6) * 1.25, sky: rgb(0x9CC4F0) * 0.75, ground: rgb(0x8A7A66) * 0.5, fog: rgb(0xBFDFF7), night: 0, shade: 0.62),
			Mood(zenith: rgb(0x4B3AA6), horizon: rgb(0xFFA060), sun: rgb(0xFFB070) * 1.3, sky: rgb(0xA98BD6) * 0.7, ground: rgb(0x9A6A5A) * 0.5, fog: rgb(0xF0A68A), night: 0.35, shade: 0.66),
			Mood(zenith: rgb(0x080C2A), horizon: rgb(0x3B2A78), sun: rgb(0xB8C6FF) * 0.95, sky: rgb(0x6F78D8) * 0.85, ground: rgb(0x7A5A8A) * 0.55, fog: rgb(0x2A2260), night: 1, shade: 0.5)
		]

		static let folkOutfits: [SIMD4<Float>] = [0xFFC52E, 0xFF9A1F, 0xFFD84A, 0xF6B01E, 0xFFE36B, 0xFF7F2A, 0xFFC52E, 0xC7E63A].map { rgb($0) }
		static let folkHats: [SIMD4<Float>] = [0xFFFFFF, 0x19B7C9, 0xFF5A7A, 0xFFFFFF, 0x3BD16F, 0xFFFFFF, 0x19B7C9, 0xFF5A7A].map { rgb($0) }
		static let rivalOutfits: [SIMD4<Float>] = [0x7A3FE0, 0xB03AD6, 0x4B46D8, 0x8E2BC4, 0xD63AA8, 0x5A32B8, 0x9A48F0, 0x3F3AB0].map { rgb($0) }
		static let rivalHats: [SIMD4<Float>] = [0x1A1433, 0x1A1433, 0xF03A9A, 0x1A1433, 0x1A1433, 0xF03A9A, 0x1A1433, 0x2A2255].map { rgb($0) }
		static let skins: [SIMD4<Float>] = [0xF2C9A0, 0xD9A070, 0xA56A43, 0x7A4A2A, 0xF0B890, 0x5E3A22, 0xC98A5A, 0x8F5A38].map { rgb($0) }
		static let party: [SIMD4<Float>] = [0xFF4050, 0xFFC81E, 0x19B7E6, 0x3BD16F, 0xF25AD8, 0xFF8A1F].map { rgb($0) }
		private static let houses: [SIMD4<Float>] = [0xF2B8C6, 0xF6D46A, 0x8FC8E8, 0x9AD6A0, 0xF0A070, 0xE8E0D0, 0xC8A0E0, 0xF28A8A, 0x7FD0C8].map { rgb($0) }

		static func gateColor(_ kind: GateKind, popping: Bool) -> SIMD4<Float> {
			switch kind {
			case .rain: return rgb(0x55657A)
			case .times(let n):
				if popping { return rgb(0xF2A900) }
				switch n {
				case 2: return rgb(0x12A7BD)
				case 3: return rgb(0x2DB856)
				case 4: return rgb(0x2F7BFF)
				case 5: return rgb(0xF0479A)
				default: return rgb(0xF03A3A)
				}
			}
		}

		let device: MTLDevice
		private let queue: MTLCommandQueue
		private let lit, shadowed, ground, sky, text, specks: MTLRenderPipelineState
		private let depthWrite, depthRead, depthNone: MTLDepthStencilState
		private let compare, linear: MTLSamplerState
		private let shadowMap: MTLTexture
		private let atlas: GlyphAtlas

		private let folk, folkFar, rival, rivalFar, giant, cannon, truck, box, roof, balloon, flag: Mesh

		private static let maxInstances = 8200
		private static let maxGlyphs = 400
		private static let maxSpecks = 2600
		private static let frames = 3
		private var instanceBuffers: [MTLBuffer] = []
		private var glyphBuffers: [MTLBuffer] = []
		private var speckBuffers: [MTLBuffer] = []
		private var uniformBuffers: [MTLBuffer] = []
		private var frame = 0
		private let inFlight = DispatchSemaphore(value: Renderer.frames)

		/// The houses, the church and the flags: laid out once per street.
		private var houses: [Instance] = []
		private var roofs: [Instance] = []
		private var flags: [Instance] = []
		private var decor: [Instance] = []
		private var mood = Renderer.moods[0]
		private var particles: [Particle] = []
		private var rng = RNG(11)
		private var time: Float = 0
		private var shake: Float = 0
		private var truckBump: Float = 0
		/// 0 while the street is played, rising to 1 when it is taken: the camera lifts to the square.
		var celebrate: Float = 0
		/// 0 until the line gives way, rising to 1: the camera comes down to the cannon.
		var fall: Float = 0
		/// The person asked the phone for less motion: no shaking, no camera flight.
		var calm = false
		let shadows: Bool

		init?(device: MTLDevice, samples: Int, pixels: MTLPixelFormat, lean: Bool) {
			guard let queue = device.makeCommandQueue(),
				let library = Renderer.library(device), let atlas = GlyphAtlas(device: device)
			else { return nil }
			self.device = device
			self.queue = queue
			self.atlas = atlas
			shadows = !lean

			let layout = MTLVertexDescriptor()
			let floats = MemoryLayout<Float>.stride
			layout.attributes[0].format = .float3
			layout.attributes[1].format = .float3
			layout.attributes[1].offset = 3 * floats
			layout.attributes[2].format = .float2
			layout.attributes[2].offset = 6 * floats
			layout.attributes[3].format = .float
			layout.attributes[3].offset = 8 * floats
			layout.layouts[0].stride = MeshData.stride * floats

			func pipeline(_ vertex: String, _ fragment: String?, layout: MTLVertexDescriptor? = nil, blend: Bool = false, depthOnly: Bool = false) -> MTLRenderPipelineState? {
				let d = MTLRenderPipelineDescriptor()
				d.vertexFunction = library.makeFunction(name: vertex)
				d.fragmentFunction = fragment.flatMap { library.makeFunction(name: $0) }
				d.vertexDescriptor = layout
				d.depthAttachmentPixelFormat = .depth32Float
				if depthOnly {
					d.rasterSampleCount = 1
				} else {
					d.rasterSampleCount = samples
					d.colorAttachments[0].pixelFormat = pixels
					if blend {
						// The glyphs' alpha is already multiplied into their color.
						d.colorAttachments[0].isBlendingEnabled = true
						d.colorAttachments[0].sourceRGBBlendFactor = .one
						d.colorAttachments[0].sourceAlphaBlendFactor = .one
						d.colorAttachments[0].destinationRGBBlendFactor = .oneMinusSourceAlpha
						d.colorAttachments[0].destinationAlphaBlendFactor = .oneMinusSourceAlpha
					}
				}
				return try? device.makeRenderPipelineState(descriptor: d)
			}
			guard let lit = pipeline("folia_lit_vertex", "folia_lit_fragment", layout: layout),
				let shadowed = pipeline("folia_shadow_vertex", nil, layout: layout, depthOnly: true),
				let ground = pipeline("folia_ground_vertex", "folia_ground_fragment"),
				let sky = pipeline("folia_sky_vertex", "folia_sky_fragment"),
				let text = pipeline("folia_text_vertex", "folia_text_fragment", blend: true),
				let specks = pipeline("folia_speck_vertex", "folia_speck_fragment")
			else { return nil }
			self.lit = lit
			self.shadowed = shadowed
			self.ground = ground
			self.sky = sky
			self.text = text
			self.specks = specks

			func depth(_ compare: MTLCompareFunction, write: Bool) -> MTLDepthStencilState? {
				let d = MTLDepthStencilDescriptor()
				d.depthCompareFunction = compare
				d.isDepthWriteEnabled = write
				return device.makeDepthStencilState(descriptor: d)
			}
			let sampler = MTLSamplerDescriptor()
			sampler.minFilter = .linear
			sampler.magFilter = .linear
			sampler.compareFunction = .lessEqual
			let smooth = MTLSamplerDescriptor()
			smooth.minFilter = .linear
			smooth.magFilter = .linear
			let side = lean ? 16 : 2048
			let shadowDescriptor = MTLTextureDescriptor.texture2DDescriptor(pixelFormat: .depth32Float, width: side, height: side, mipmapped: false)
			shadowDescriptor.usage = [.renderTarget, .shaderRead]
			shadowDescriptor.storageMode = .private
			guard let depthWrite = depth(.less, write: true), let depthRead = depth(.lessEqual, write: false), let depthNone = depth(.always, write: false),
				let compare = device.makeSamplerState(descriptor: sampler), let linear = device.makeSamplerState(descriptor: smooth),
				let shadowMap = device.makeTexture(descriptor: shadowDescriptor)
			else { return nil }
			self.depthWrite = depthWrite
			self.depthRead = depthRead
			self.depthNone = depthNone
			self.compare = compare
			self.linear = linear
			self.shadowMap = shadowMap

			func mesh(_ data: MeshData) -> Mesh? {
				guard let v = device.makeBuffer(bytes: data.vertices, length: data.vertices.count * floats),
					let i = device.makeBuffer(bytes: data.indices, length: data.indices.count * MemoryLayout<UInt16>.stride)
				else { return nil }
				return Mesh(vertices: v, indices: i, count: data.indices.count)
			}
			guard let folk = mesh(Models.reveler(tall: false, detail: 1)), let folkFar = mesh(Models.reveler(tall: false, detail: 0)),
				let rival = mesh(Models.reveler(tall: true, detail: 1)), let rivalFar = mesh(Models.reveler(tall: true, detail: 0)),
				let giant = mesh(Models.giant()), let cannon = mesh(Models.cannon()), let truck = mesh(Models.truck()),
				let box = mesh(Models.box()), let roof = mesh(Models.roof()), let balloon = mesh(Models.balloon()), let flag = mesh(Models.flag())
			else { return nil }
			self.folk = folk
			self.folkFar = folkFar
			self.rival = rival
			self.rivalFar = rivalFar
			self.giant = giant
			self.cannon = cannon
			self.truck = truck
			self.box = box
			self.roof = roof
			self.balloon = balloon
			self.flag = flag

			for _ in 0..<Renderer.frames {
				guard let a = device.makeBuffer(length: Renderer.maxInstances * MemoryLayout<Instance>.stride, options: .storageModeShared),
					let b = device.makeBuffer(length: Renderer.maxGlyphs * MemoryLayout<Glyph>.stride, options: .storageModeShared),
					let c = device.makeBuffer(length: Renderer.maxSpecks * MemoryLayout<Speck>.stride, options: .storageModeShared),
					let d = device.makeBuffer(length: MemoryLayout<Uniforms>.stride, options: .storageModeShared)
				else { return nil }
				instanceBuffers.append(a)
				glyphBuffers.append(b)
				speckBuffers.append(c)
				uniformBuffers.append(d)
			}
		}

		private static func library(_ device: MTLDevice) -> MTLLibrary? {
			do {
				return try device.makeLibrary(source: Folia.shaders, options: nil)
			} catch {
				print("Folia: the shaders did not compile:", error)
				return nil
			}
		}

		/// Where the camera sits while a street is played.
		private static let eye = SIMD3<Float>(0, 15, -11.5)

		/// Whether something between heights `low` and `high` at `z` would stand between the camera and an
		/// arch's sign further up the street.
		private static func hides(z: Float, low: Float, high: Float, gates: [Gate]) -> Bool {
			for g in gates where g.z > z {
				let t = (z - eye.z) / (g.z - eye.z)
				let top = eye.y - (eye.y - 4.5) * t
				let bottom = eye.y - (eye.y - 1.6) * t
				if low < top, high > bottom { return true }
			}
			return false
		}

		// MARK: The street's fixed part

		private func thing(_ x: Float, _ y: Float, _ z: Float, size: SIMD3<Float>, color: SIMD4<Float>, yaw: Float = 0, material: Float = 0,
			motion: Float = 0, phase: Float = 0, speed: Float = 0, flash: Float = 0, c1: SIMD4<Float>? = nil, c2: SIMD4<Float>? = nil) -> Instance {
			Instance(posYaw: SIMD4(x, y, z, yaw), sizePhase: SIMD4(size, phase), misc: SIMD4(motion, flash, speed, material), c0: color, c1: c1 ?? color, c2: c2 ?? color)
		}

		/// Lays out the houses along the street and around the square, the church behind the truck and
		/// the strings of flags, in the street's own colors.
		func build(stage: Stage, seed: UInt64) {
			mood = Renderer.moods[min(stage.mood, Renderer.moods.count - 1)]
			var rng = RNG(seed &+ UInt64(stage.number) &* 977)
			houses.removeAll()
			roofs.removeAll()
			flags.removeAll()
			decor.removeAll()
			particles.removeAll()
			celebrate = 0
			fall = 0
			let white = rgb(0xF4EFE6)

			func house(x: Float, z: Float, width: Float, depth: Float, height: Float, alongZ: Bool) {
				let color = Renderer.houses[rng.int(Renderer.houses.count)]
				let size = alongZ ? SIMD3(depth, height, width) : SIMD3(width, height, depth)
				houses.append(thing(x, 0, z, size: size, color: color, material: 1))
				// A white cornice, and a tiled roof on some.
				houses.append(thing(x, height, z, size: SIMD3(size.x + 0.3, 0.22, size.z + 0.3), color: white))
				if rng.chance(0.55) {
					roofs.append(thing(x, height + 0.22, z, size: SIMD3(size.x + 0.2, 1.1 + rng.unit() * 0.8, size.z + 0.2), color: rgb(0xB5532F)))
				}
			}
			// Both sides of the street.
			for side in [Float(-1), 1] {
				var z: Float = -14
				while z < Street.squareStart - 1 {
					let width = rng.range(3.2, 5.4)
					let depth = rng.range(4, 6)
					house(x: side * (Street.half + 1.5 + depth / 2), z: z + width / 2, width: width, depth: depth, height: rng.range(4.6, 8.4), alongZ: true)
					z += width + 0.12
				}
				// Around the square.
				z = Street.squareFull - 1
				while z < Street.truckZ + 8 {
					let width = rng.range(3.6, 6)
					let depth = rng.range(4, 6)
					house(x: side * (Street.squareHalf + 1.6 + depth / 2), z: z + width / 2, width: width, depth: depth, height: rng.range(5, 9.5), alongZ: true)
					z += width + 0.12
				}
				// The corner where the street opens.
				house(x: side * (Street.half + 4.6), z: Street.squareStart + 2.2, width: 5.2, depth: 6.4, height: rng.range(6, 8), alongZ: true)
			}
			// The far side of the square: houses with a church in the middle.
			let back = Street.truckZ + 9
			var x: Float = -Street.squareHalf - 6
			while x < Street.squareHalf + 6 {
				let width = rng.range(3.6, 5.6)
				if abs(x + width / 2) > 7.4 {
					house(x: x + width / 2, z: back + 2.5, width: width, depth: 5, height: rng.range(5, 8.5), alongZ: false)
				}
				x += width + 0.12
			}
			houses.append(thing(0, 0, back + 3, size: SIMD3(8.4, 8.5, 6), color: white, material: 1))
			roofs.append(thing(0, 8.5, back + 3, size: SIMD3(8.8, 3, 6.4), color: rgb(0xB5532F)))
			for side in [Float(-1), 1] {
				houses.append(thing(side * 5.4, 0, back + 1.6, size: SIMD3(2.6, 13, 2.6), color: white, material: 1))
				houses.append(thing(side * 5.4, 13, back + 1.6, size: SIMD3(3, 0.3, 3), color: rgb(0xE9C46A)))
				roofs.append(thing(side * 5.4, 13.3, back + 1.6, size: SIMD3(2.6, 3.2, 2.6), color: rgb(0x2A6F97)))
			}
			houses.append(thing(0, 0, back - 0.05, size: SIMD3(2.2, 3.6, 0.2), color: rgb(0x5A3A22)))

			// Strings of little flags across the street and the square, sagging in the middle.
			var string = 0
			var z: Float = 4.5
			while z < Street.truckZ - 3 {
				defer {
					string += 1
					z += z < Street.squareStart ? 3.4 : 5.4
				}
				// A string that would hang in front of an arch's sign is left out.
				if Renderer.hides(z: z, low: 4.9, high: 6.9, gates: stage.gates) { continue }
				let half = Street.half(at: z) + 1.4
				let count = Int(half * 2 / 0.62)
				for i in 0..<count {
					let t = (Float(i) + 0.5) / Float(count)
					let sag = 4 * t * (1 - t)
					let color = Renderer.party[(i + string) % Renderer.party.count]
					flags.append(thing(-half + t * half * 2, 6.6 - sag * (0.9 + half * 0.06), z, size: SIMD3(0.42, 0.52, 1), color: color, material: 2,
						motion: 4, phase: rng.range(0, 6.28), speed: 3.2))
				}
			}
			// And strings along the house fronts, which hide nothing.
			for side in [Float(-1), 1] {
				var i = 0
				var z: Float = -3
				while z < Street.squareStart - 1 {
					let t = (z + 3).truncatingRemainder(dividingBy: 6.2) / 6.2
					flags.append(thing(side * (Street.half + 1.42), 5.3 - 4 * t * (1 - t) * 0.7, z, size: SIMD3(0.42, 0.52, 1), color: Renderer.party[i % Renderer.party.count],
						yaw: .pi / 2, material: 2, motion: 4, phase: rng.range(0, 6.28), speed: 3.2))
					i += 1
					z += 0.62
				}
			}
			// Lamp posts with balloons.
			for side in [Float(-1), 1] {
				var z: Float = 2
				while z < Street.squareStart - 2 {
					let x = side * (Street.half + 0.75)
					houses.append(thing(x, 0, z, size: SIMD3(0.12, 3.4, 0.12), color: rgb(0x2B2B33)))
					for k in 0..<3 {
						decor.append(thing(x + Float(k - 1) * 0.3, 3.7 + (k == 1 ? 0.28 : 0), z, size: SIMD3(repeating: 0.62), color: Renderer.party[rng.int(Renderer.party.count)],
							motion: 5, phase: rng.range(0, 6.28), speed: 1.6))
					}
					z += 9.5
				}
			}
		}

		// MARK: Confetti

		/// A burst of paper at a point: `colors` to pick from, flying up and out.
		func burst(at p: SIMD3<Float>, count: Int, colors: [SIMD4<Float>], power: Float = 1) {
			for _ in 0..<count where particles.count < Renderer.maxSpecks {
				let a = rng.range(0, 6.28)
				let out = rng.range(0.4, 2.4) * power
				let c = colors[rng.int(colors.count)]
				particles.append(Particle(p: p + SIMD3(rng.range(-0.1, 0.1), rng.range(0, 0.3), rng.range(-0.1, 0.1)),
					v: SIMD3(cos(a) * out, rng.range(2.2, 5.2) * power, sin(a) * out), life: rng.range(0.6, 1.25), size: rng.range(0.09, 0.17),
					color: SIMD3(c.x, c.y, c.z), turn: rng.range(0, 6.28), spin: rng.range(-9, 9)))
			}
		}

		/// Paper falling over the whole square: the street is taken.
		func rain(over z: Float) {
			for _ in 0..<26 where particles.count < Renderer.maxSpecks {
				let c = Renderer.party[rng.int(Renderer.party.count)]
				particles.append(Particle(p: SIMD3(rng.range(-11, 11), rng.range(9, 14), z + rng.range(-16, 8)), v: SIMD3(rng.range(-0.6, 0.6), rng.range(-2.4, -1.2), rng.range(-0.6, 0.6)),
					life: rng.range(2.4, 4), size: rng.range(0.16, 0.3), color: SIMD3(c.x, c.y, c.z), turn: rng.range(0, 6.28), spin: rng.range(-6, 6)))
			}
		}

		func jolt(_ amount: Float) { shake = min(1, shake + amount) }
		func bumpTruck() { truckBump = 1 }

		/// Plays what the street reported: paper where people met, a bump on the truck, a jolt when rivals cross the line.
		func react(to events: [Sim.Event], sim: Sim) {
			for event in events {
				switch event {
				case .clash(let x, let z):
					burst(at: SIMD3(x, 0.4, z), count: 3, colors: [Renderer.folkOutfits[0], Renderer.rivalOutfits[0], Renderer.party[2]], power: 0.7)
				case .gate(let index, let x, let z, let made):
					if made > 0, rng.chance(0.5) {
						burst(at: SIMD3(x, 0.5, z), count: 2, colors: [Renderer.gateColor(sim.gates[index].gate.kind, popping: sim.gates[index].gate.uses > 0), rgb(0xFFFFFF)], power: 0.8)
					}
				case .rain(let x, let z):
					burst(at: SIMD3(x, 0.4, z), count: 3, colors: [rgb(0x8FB8E8), rgb(0xD0E4FF)], power: 0.5)
				case .truckHit(let x):
					truckBump = 1
					burst(at: SIMD3(x, 1.2, Street.truckZ - 1.6), count: 3, colors: Renderer.party, power: 1)
				case .leak(let x):
					shake = min(1, shake + 0.3)
					burst(at: SIMD3(x, 0.4, 0.6), count: 6, colors: [rgb(0xFF3040), Renderer.rivalOutfits[1]], power: 0.9)
				case .giantHit(let x, let z):
					if rng.chance(0.5) { burst(at: SIMD3(x, 1.4, z), count: 2, colors: Renderer.folkOutfits, power: 0.9) }
				case .giantDown(let x, let z):
					burst(at: SIMD3(x, 2.2, z), count: 90, colors: Renderer.party, power: 1.7)
				case .giantLeak(let x):
					shake = 1
					burst(at: SIMD3(x, 1, 0.8), count: 40, colors: [rgb(0xFF3040), Renderer.rivalOutfits[1]], power: 1.4)
				case .popped(let index):
					let g = sim.gates[index]
					burst(at: SIMD3(g.x, 3.4, g.gate.z), count: 50, colors: [rgb(0xF2A900), rgb(0xFFE08A), rgb(0xFFFFFF)], power: 1.5)
				case .gone(let x, let z):
					// Fewer papers far away, where they are small: there is one puff for each rival left.
					burst(at: SIMD3(x, 0.5, z), count: z < 25 ? 4 : 1, colors: [Renderer.rivalOutfits[0], Renderer.rivalOutfits[1], Renderer.party[4]], power: 1)
				case .shot:
					burst(at: SIMD3(sim.cannonX, 1.9, 1.3), count: 1, colors: Renderer.party, power: 0.6)
				default:
					break
				}
			}
		}

		private func updateParticles(_ dt: Float) {
			var i = 0
			while i < particles.count {
				particles[i].life -= dt
				if particles[i].life <= 0 {
					particles.swapAt(i, particles.count - 1)
					particles.removeLast()
					continue
				}
				particles[i].v.y -= 7.5 * dt
				particles[i].v *= 1 - 1.4 * dt
				particles[i].p += particles[i].v * dt
				if particles[i].p.y < 0.03 {
					particles[i].p.y = 0.03
					particles[i].v = .zero
					particles[i].spin = 0
				}
				particles[i].turn += particles[i].spin * dt
				i += 1
			}
		}

		// MARK: A frame

		private struct Draw {
			let mesh: Mesh
			let start: Int
			let count: Int
			/// The mesh its shadow is drawn with, if it has one.
			let shadow: Mesh?
		}

		func draw(in view: MTKView, sim: Sim, dt: Float) {
			guard let pass = view.currentRenderPassDescriptor, let drawable = view.currentDrawable else { return }
			inFlight.wait()
			guard let commands = queue.makeCommandBuffer() else {
				inFlight.signal()
				return
			}
			let done = inFlight
			commands.addCompletedHandler { _ in done.signal() }
			time += dt
			shake = max(0, shake - dt * 2.6)
			truckBump = max(0, truckBump - dt * 7)
			updateParticles(dt)
			frame = (frame + 1) % Renderer.frames

			// The camera sits behind and above the cannon, wide enough to show the whole street at its
			// feet, and follows the cannon a little.
			let aspect = Float(view.drawableSize.width / max(1, view.drawableSize.height))
			let fovY = min(1.4, max(1.15, 2 * atan(0.29 / aspect)))
			let rise = celebrate * celebrate * (3 - 2 * celebrate)
			var eye = SIMD3<Float>(sim.cannonX * 0.22, Renderer.eye.y + rise * 7, Renderer.eye.z + rise * 20)
			var target = SIMD3<Float>(sim.cannonX * 0.12, 0, 17.9 + rise * 34)
			if fall > 0, !calm {
				let near = fall * fall * (3 - 2 * fall)
				eye = simd_mix(eye, SIMD3(sim.cannonX * 0.6, 10.5, -9.5), SIMD3(repeating: near))
				target = simd_mix(target, SIMD3(sim.cannonX * 0.8, 0, 6), SIMD3(repeating: near))
			}
			if shake > 0, !calm {
				eye += SIMD3(sin(time * 61), cos(time * 47), 0) * shake * shake * 0.35
			}
			let viewMatrix = Mat.look(from: eye, at: target)
			let proj = Mat.perspective(fovY: fovY, aspect: aspect, near: 1, far: 220)

			// The sun: from behind the cannon and to the left, its box around everything that casts a shadow.
			let sun = simd_normalize(SIMD3<Float>(-0.42, 0.78, -0.46))
			let lightView = Mat.look(from: SIMD3(0, 0, 28) + sun * 80, at: SIMD3(0, 0, 28))
			var lo = SIMD3<Float>(repeating: .infinity)
			var hi = SIMD3<Float>(repeating: -.infinity)
			for cx in [Float(-19), 19] {
				for cy in [Float(0), 16] {
					for cz in [Float(-16), 76] {
						let p = lightView * SIMD4(cx, cy, cz, 1)
						lo = simd_min(lo, SIMD3(p.x, p.y, p.z))
						hi = simd_max(hi, SIMD3(p.x, p.y, p.z))
					}
				}
			}
			let lightProj = Mat.ortho(left: lo.x, right: hi.x, bottom: lo.y, top: hi.y, near: lo.z - 2, far: hi.z + 2)

			var u = Uniforms()
			u.viewProj = proj * viewMatrix
			u.lightViewProj = lightProj * lightView
			u.cameraPos = SIMD4(eye, time)
			u.cameraRight = SIMD4(viewMatrix.columns.0.x, viewMatrix.columns.1.x, viewMatrix.columns.2.x, 0)
			u.cameraUp = SIMD4(viewMatrix.columns.0.y, viewMatrix.columns.1.y, viewMatrix.columns.2.y, 0)
			u.sunDir = SIMD4(sun, shadows ? mood.shade : 0)
			u.sunColor = mood.sun
			u.skyLight = mood.sky
			u.groundLight = mood.ground
			u.fogColor = mood.fog
			u.fog = SIMD4(48, 130, mood.night, 0)
			u.zenith = mood.zenith
			u.horizon = mood.horizon
			u.street = SIMD4(Street.half, Street.squareStart, Street.squareFull, Street.squareHalf)
			uniformBuffers[frame].contents().copyMemory(from: &u, byteCount: MemoryLayout<Uniforms>.stride)

			// Everything solid goes into one buffer of instances, mesh after mesh.
			let instances = instanceBuffers[frame].contents().bindMemory(to: Instance.self, capacity: Renderer.maxInstances)
			var used = 0
			var draws: [Draw] = []
			func put(_ list: [Instance], _ mesh: Mesh, shadow: Bool = true) {
				let n = min(list.count, Renderer.maxInstances - used)
				guard n > 0 else { return }
				list.withUnsafeBufferPointer { (instances + used).update(from: $0.baseAddress!, count: n) }
				draws.append(Draw(mesh: mesh, start: used, count: n, shadow: shadow ? mesh : nil))
				used += n
			}

			let glyphs = glyphBuffers[frame].contents().bindMemory(to: Glyph.self, capacity: Renderer.maxGlyphs)
			var glyphCount = 0
			func width(_ string: String, height: Float) -> Float {
				string.reduce(0) { $0 + (atlas.glyphs[$1]?.width ?? 0.5) * height * 0.86 }
			}
			func write(_ string: String, at p: SIMD3<Float>, height: Float, color: SIMD4<Float>, facing: Bool, flash: Float = 0) {
				let chars = Array(string)
				let widths = chars.map { (atlas.glyphs[$0]?.width ?? 0.5) * height * 0.86 }
				var x = -widths.reduce(0, +) / 2
				let right: SIMD3<Float> = facing ? SIMD3(u.cameraRight.x, u.cameraRight.y, u.cameraRight.z) : SIMD3(1, 0, 0)
				for (i, ch) in chars.enumerated() {
					guard let g = atlas.glyphs[ch], glyphCount < Renderer.maxGlyphs else { continue }
					let w = g.width * height
					glyphs[glyphCount] = Glyph(posHeight: SIMD4(p + right * (x + widths[i] / 2), height), uvRect: g.uv, color: SIMD4(color.x, color.y, color.z, facing ? 1 : 0), misc: SIMD4(w, flash, 0, 0))
					glyphCount += 1
					x += widths[i]
				}
			}

			// Boxes: the houses, then the arches.
			var boxes = houses
			var balloons = decor
			let white = rgb(0xF6F2EA)
			for g in sim.gates where g.alive {
				let gate = g.gate
				let popping = gate.uses > 0
				let color = Renderer.gateColor(gate.kind, popping: popping)
				let z = gate.z
				for side in [Float(-1), 1] {
					boxes.append(thing(g.x + side * gate.half, 0, z, size: SIMD3(0.16, 4.1, 0.16), color: white))
				}
				boxes.append(thing(g.x, 2.5, z, size: SIMD3(gate.half * 2 + 0.16, 1.6, 0.14), color: color, material: 2, flash: g.flash))
				boxes.append(thing(g.x, 0.02, z, size: SIMD3(gate.half * 2, 0.02, 0.7), color: color, material: 2, flash: g.flash * 0.6))
				switch gate.kind {
				case .rain:
					// A dark cloud over it.
					for k in 0..<3 {
						balloons.append(thing(g.x + Float(k - 1) * min(0.5, gate.half * 0.45), 4.22 + (k == 1 ? 0.12 : 0), z + 0.3, size: SIMD3(0.92, 0.56, 0.8), color: rgb(0x3F4A5C), motion: 5, phase: Float(k), speed: 0.9))
					}
				case .times:
					if popping {
						// The balloons go as it is used up.
						let left = Int((Float(g.uses) / Float(max(1, gate.uses)) * 6).rounded(.up))
						for k in 0..<left {
							let side: Float = k % 2 == 0 ? -1 : 1
							balloons.append(thing(g.x + side * (gate.half - Float(k / 2) * 0.42), 4.55 + Float(k / 2 % 2) * 0.3, z, size: SIMD3(repeating: 0.78),
								color: Renderer.party[(k + gate.row) % Renderer.party.count], motion: 5, phase: Float(k) * 1.3, speed: 1.8))
						}
					}
				}
				write(gate.kind.label, at: SIMD3(g.x, 3.3, z - 0.12), height: 1.5, color: rgb(0xFFFFFF), facing: false, flash: g.flash)
				if popping {
					write(String(g.uses), at: SIMD3(g.x, 1.95, z - 0.12), height: 0.8, color: rgb(0xFFE08A), facing: false)
				}
			}
			put(boxes, box)
			put(roofs, roof)
			put(flags, flag, shadow: false)
			put(balloons, balloon)

			// The cannon rolls back with each shot; the truck jumps when it is hit.
			put([thing(sim.cannonX, 0, 0.2 - sim.kick * 0.16, size: SIMD3(1 + sim.kick * 0.05, 1 - sim.kick * 0.04, 1), color: rgb(0xE23D4F), c1: rgb(0xFFC81E), c2: rgb(0x19B7E6))], cannon)
			let gone = sim.truckHP <= 0
			put([thing(0, truckBump * 0.12 - (gone ? 0.25 : 0), Street.truckZ + 1.4, size: SIMD3(1 + truckBump * 0.02, 1 + truckBump * 0.03, 1), color: rgb(0x5A2CB8), yaw: gone ? 0.06 : 0,
				flash: truckBump * 0.5, c1: rgb(0xF03A9A), c2: rgb(0xFFC81E))], truck)
			if !gone {
				write(Folia.points(max(0, sim.truckHP)), at: SIMD3(0, 7.3, Street.truckZ + 1.4), height: 2.3, color: rgb(0xFFFFFF), facing: true, flash: truckBump)
			}
			var puppets: [Instance] = []
			var plates: [Instance] = []
			for g in sim.giants {
				let h: Float = 4.3
				puppets.append(thing(g.x, 0, g.z, size: SIMD3(repeating: h), color: rgb(0xD63AA8), yaw: .pi, motion: 3, phase: g.phase, flash: g.flash * 0.45,
					c1: rgb(0xF2C9A0), c2: rgb(0x2A2255)))
				// On a dark plate, which also hides an arch's number behind it: a "6" over a "×2" read "×6".
				let left = Folia.points(g.hp)
				let at = SIMD3<Float>(g.x, h * 1.15 + 0.9, g.z)
				plates.append(thing(at.x, at.y - 0.62, at.z, size: SIMD3(width(left, height: 1.3) + 0.5, 1.24, 0.08), color: rgb(0x17122B), material: 2))
				write(left, at: at + simd_normalize(eye - at) * 0.8, height: 1.3, color: rgb(0xFFD0F0), facing: true, flash: g.flash)
			}
			put(puppets, giant)
			put(plates, box, shadow: false)

			// The two blocos: the ones near the camera with the full mesh, the rest with the plain one.
			let farZ: Float = 30 + rise * 40
			func crowd(_ count: Int, near: Mesh, far: Mesh, fill: (Int) -> Instance, z: (Int) -> Float) {
				let n = min(count, Renderer.maxInstances - used)
				guard n > 0 else { return }
				var front = used
				var back = used + n - 1
				for i in 0..<n {
					if z(i) < farZ {
						instances[front] = fill(i)
						front += 1
					} else {
						instances[back] = fill(i)
						back -= 1
					}
				}
				if front > used { draws.append(Draw(mesh: near, start: used, count: front - used, shadow: far)) }
				if front < used + n { draws.append(Draw(mesh: far, start: front, count: used + n - front, shadow: far)) }
				used += n
			}
			// The street is taken: the bloco dances where it stands, and the rivals stop until they go.
			let party = sim.phase == .cleared
			let folkMove = party ? SIMD4<Float>(2, 0, 6, 0) : SIMD4<Float>(1, 0, 0, 0)
			sim.folks.withUnsafeBufferPointer { folks in
				crowd(folks.count, near: folk, far: folkFar, fill: { i in
					let f = folks[i]
					let look = Int(f.look) & 7
					let size = 0.94 + Float(look) * 0.022
					return Instance(posYaw: SIMD4(f.x, f.y, f.z, 0), sizePhase: SIMD4(size, size, size, f.phase), misc: folkMove,
						c0: Renderer.folkOutfits[look], c1: Renderer.skins[(look * 3 + 1) & 7], c2: Renderer.folkHats[look])
				}, z: { folks[$0].z })
			}
			sim.rivals.withUnsafeBufferPointer { rivals in
				crowd(rivals.count, near: rival, far: rivalFar, fill: { i in
					let r = rivals[i]
					let look = Int(r.look) & 7
					let size = 0.94 + Float(look) * 0.022
					return Instance(posYaw: SIMD4(r.x, 0, r.z, .pi), sizePhase: SIMD4(size, size, size, r.phase), misc: party ? SIMD4(2, 0, 0, 0) : SIMD4(r.marching ? 1 : 2, 0, r.marching ? 10 : 4.5, 0),
						c0: Renderer.rivalOutfits[look], c1: Renderer.skins[(look * 5 + 2) & 7], c2: Renderer.rivalHats[look])
				}, z: { rivals[$0].z })
			}

			let speckBuffer = speckBuffers[frame].contents().bindMemory(to: Speck.self, capacity: Renderer.maxSpecks)
			let speckCount = min(particles.count, Renderer.maxSpecks)
			for i in 0..<speckCount {
				let p = particles[i]
				speckBuffer[i] = Speck(posSize: SIMD4(p.p, p.size * min(1, p.life * 4)), color: SIMD4(p.color, p.turn))
			}

			// The shadows first, then the picture.
			if shadows {
				let shadowPass = MTLRenderPassDescriptor()
				shadowPass.depthAttachment.texture = shadowMap
				shadowPass.depthAttachment.loadAction = .clear
				shadowPass.depthAttachment.storeAction = .store
				shadowPass.depthAttachment.clearDepth = 1
				if let enc = commands.makeRenderCommandEncoder(descriptor: shadowPass) {
					enc.setRenderPipelineState(shadowed)
					enc.setDepthStencilState(depthWrite)
					enc.setDepthBias(0.004, slopeScale: 1.6, clamp: 0.02)
					enc.setVertexBuffer(uniformBuffers[frame], offset: 0, index: 1)
					for d in draws {
						guard let mesh = d.shadow else { continue }
						enc.setVertexBuffer(mesh.vertices, offset: 0, index: 0)
						enc.setVertexBuffer(instanceBuffers[frame], offset: d.start * MemoryLayout<Instance>.stride, index: 2)
						enc.drawIndexedPrimitives(type: .triangle, indexCount: mesh.count, indexType: .uint16, indexBuffer: mesh.indices, indexBufferOffset: 0, instanceCount: d.count)
					}
					enc.endEncoding()
				}
			}

			guard let enc = commands.makeRenderCommandEncoder(descriptor: pass) else {
				commands.commit()
				return
			}
			enc.setVertexBuffer(uniformBuffers[frame], offset: 0, index: 1)
			enc.setFragmentBuffer(uniformBuffers[frame], offset: 0, index: 1)

			enc.setRenderPipelineState(sky)
			enc.setDepthStencilState(depthNone)
			enc.drawPrimitives(type: .triangle, vertexStart: 0, vertexCount: 3)

			enc.setDepthStencilState(depthWrite)
			enc.setFragmentTexture(shadowMap, index: 0)
			enc.setFragmentSamplerState(compare, index: 0)
			enc.setRenderPipelineState(ground)
			enc.drawPrimitives(type: .triangleStrip, vertexStart: 0, vertexCount: 4)

			enc.setRenderPipelineState(lit)
			for d in draws {
				enc.setVertexBuffer(d.mesh.vertices, offset: 0, index: 0)
				enc.setVertexBuffer(instanceBuffers[frame], offset: d.start * MemoryLayout<Instance>.stride, index: 2)
				enc.drawIndexedPrimitives(type: .triangle, indexCount: d.mesh.count, indexType: .uint16, indexBuffer: d.mesh.indices, indexBufferOffset: 0, instanceCount: d.count)
			}

			if speckCount > 0 {
				enc.setRenderPipelineState(specks)
				enc.setVertexBuffer(speckBuffers[frame], offset: 0, index: 2)
				enc.drawPrimitives(type: .triangleStrip, vertexStart: 0, vertexCount: 4, instanceCount: speckCount)
			}
			if glyphCount > 0 {
				enc.setRenderPipelineState(text)
				enc.setDepthStencilState(depthRead)
				enc.setVertexBuffer(glyphBuffers[frame], offset: 0, index: 2)
				enc.setFragmentTexture(atlas.texture, index: 0)
				enc.setFragmentSamplerState(linear, index: 0)
				enc.drawPrimitives(type: .triangleStrip, vertexStart: 0, vertexCount: 4, instanceCount: glyphCount)
			}
			enc.endEncoding()
			commands.present(drawable)
			commands.commit()
		}
	}
}
