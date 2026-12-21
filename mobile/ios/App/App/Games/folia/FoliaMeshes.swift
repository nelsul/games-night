import Foundation
import simd

extension Folia {
	/// Matrices for a world where x is right, y is up and z goes into the screen, with Metal's 0...1 depth.
	enum Mat {
		static let identity = matrix_identity_float4x4

		static func perspective(fovY: Float, aspect: Float, near: Float, far: Float) -> simd_float4x4 {
			let ys = 1 / tan(fovY / 2)
			let zs = far / (far - near)
			return simd_float4x4(columns: (
				SIMD4(ys / aspect, 0, 0, 0), SIMD4(0, ys, 0, 0), SIMD4(0, 0, zs, 1), SIMD4(0, 0, -near * zs, 0)))
		}

		static func ortho(left: Float, right: Float, bottom: Float, top: Float, near: Float, far: Float) -> simd_float4x4 {
			simd_float4x4(columns: (
				SIMD4(2 / (right - left), 0, 0, 0), SIMD4(0, 2 / (top - bottom), 0, 0), SIMD4(0, 0, 1 / (far - near), 0),
				SIMD4((left + right) / (left - right), (top + bottom) / (bottom - top), near / (near - far), 1)))
		}

		static func look(from eye: SIMD3<Float>, at target: SIMD3<Float>, up: SIMD3<Float> = SIMD3(0, 1, 0)) -> simd_float4x4 {
			let z = simd_normalize(target - eye)
			let x = simd_normalize(simd_cross(up, z))
			let y = simd_cross(z, x)
			return simd_float4x4(columns: (
				SIMD4(x.x, y.x, z.x, 0), SIMD4(x.y, y.y, z.y, 0), SIMD4(x.z, y.z, z.z, 0),
				SIMD4(-simd_dot(x, eye), -simd_dot(y, eye), -simd_dot(z, eye), 1)))
		}

		static func move(_ t: SIMD3<Float>) -> simd_float4x4 {
			var m = identity
			m.columns.3 = SIMD4(t, 1)
			return m
		}

		static func turnX(_ a: Float) -> simd_float4x4 {
			simd_float4x4(columns: (SIMD4(1, 0, 0, 0), SIMD4(0, cos(a), sin(a), 0), SIMD4(0, -sin(a), cos(a), 0), SIMD4(0, 0, 0, 1)))
		}

		static func turnZ(_ a: Float) -> simd_float4x4 {
			simd_float4x4(columns: (SIMD4(cos(a), sin(a), 0, 0), SIMD4(-sin(a), cos(a), 0, 0), SIMD4(0, 0, 1, 0), SIMD4(0, 0, 0, 1)))
		}
	}

	/// A color as people write it (0xRRGGBB, sRGB) turned into the linear light the shaders work in.
	static func rgb(_ hex: UInt32, _ alpha: Float = 1) -> SIMD4<Float> {
		func linear(_ c: UInt32) -> Float {
			let v = Float(c & 0xFF) / 255
			return v <= 0.04045 ? v / 12.92 : pow((v + 0.055) / 1.055, 2.4)
		}
		return SIMD4(linear(hex >> 16), linear(hex >> 8), linear(hex), alpha)
	}

	/// Triangles being put together: position, normal, uv and part (which of the thing's colors) per vertex.
	/// Everything the game draws is built here from boxes, turned profiles and balls; there are no model files.
	struct MeshData {
		static let stride = 9
		private(set) var vertices: [Float] = []
		private(set) var indices: [UInt16] = []

		private mutating func add(_ p: SIMD3<Float>, _ n: SIMD3<Float>, _ uv: SIMD2<Float>, _ part: Float, _ m: simd_float4x4) -> UInt16 {
			let w = m * SIMD4(p, 1)
			let t = m * SIMD4(n, 0)
			let wn = simd_normalize(SIMD3(t.x, t.y, t.z))
			vertices += [w.x, w.y, w.z, wn.x, wn.y, wn.z, uv.x, uv.y, part]
			return UInt16(vertices.count / MeshData.stride - 1)
		}

		/// A box of this size around `center`.
		mutating func box(_ size: SIMD3<Float>, at center: SIMD3<Float>, part: Float, m: simd_float4x4 = Mat.identity) {
			let h = size / 2
			// Each face: its normal and the two directions across it.
			let faces: [(SIMD3<Float>, SIMD3<Float>, SIMD3<Float>)] = [
				(SIMD3(0, 0, -1), SIMD3(1, 0, 0), SIMD3(0, 1, 0)), (SIMD3(0, 0, 1), SIMD3(-1, 0, 0), SIMD3(0, 1, 0)),
				(SIMD3(-1, 0, 0), SIMD3(0, 0, -1), SIMD3(0, 1, 0)), (SIMD3(1, 0, 0), SIMD3(0, 0, 1), SIMD3(0, 1, 0)),
				(SIMD3(0, 1, 0), SIMD3(1, 0, 0), SIMD3(0, 0, 1)), (SIMD3(0, -1, 0), SIMD3(1, 0, 0), SIMD3(0, 0, -1))
			]
			for (n, u, v) in faces {
				var corner: [UInt16] = []
				for (a, b) in [(Float(-1), Float(-1)), (1, -1), (1, 1), (-1, 1)] {
					let p = center + (n + u * a + v * b) * h
					corner.append(add(p, n, SIMD2((a + 1) / 2, (b + 1) / 2), part, m))
				}
				indices += [corner[0], corner[1], corner[2], corner[0], corner[2], corner[3]]
			}
		}

		/// A profile of (radius, height) points turned around the y axis: bodies, hats, barrels, wheels.
		mutating func lathe(_ profile: [SIMD2<Float>], segments: Int, part: Float, m: simd_float4x4 = Mat.identity) {
			guard profile.count >= 2 else { return }
			// A normal per profile point, between the two stretches that meet there.
			var normals = [SIMD2<Float>](repeating: .zero, count: profile.count)
			for i in 0..<profile.count - 1 {
				let d = profile[i + 1] - profile[i]
				let n = simd_normalize(SIMD2(d.y, -d.x) + SIMD2(0.0001, 0))
				normals[i] += n
				normals[i + 1] += n
			}
			var ring: [[UInt16]] = []
			for (i, point) in profile.enumerated() {
				let n = simd_normalize(normals[i])
				var row: [UInt16] = []
				for s in 0...segments {
					let a = Float(s) / Float(segments) * 2 * .pi
					row.append(add(SIMD3(point.x * cos(a), point.y, point.x * sin(a)), SIMD3(n.x * cos(a), n.y, n.x * sin(a)),
						SIMD2(Float(s) / Float(segments), Float(i) / Float(profile.count - 1)), part, m))
				}
				ring.append(row)
			}
			for i in 0..<profile.count - 1 {
				for s in 0..<segments {
					indices += [ring[i][s], ring[i + 1][s], ring[i + 1][s + 1], ring[i][s], ring[i + 1][s + 1], ring[i][s + 1]]
				}
			}
		}

		mutating func ball(_ radius: SIMD3<Float>, at center: SIMD3<Float>, segments: Int, rings: Int, part: Float, m: simd_float4x4 = Mat.identity) {
			var grid: [[UInt16]] = []
			for r in 0...rings {
				let v = Float(r) / Float(rings) * .pi
				var row: [UInt16] = []
				for s in 0...segments {
					let a = Float(s) / Float(segments) * 2 * .pi
					let n = SIMD3(sin(v) * cos(a), -cos(v), sin(v) * sin(a))
					row.append(add(center + n * radius, n, SIMD2(Float(s) / Float(segments), Float(r) / Float(rings)), part, m))
				}
				grid.append(row)
			}
			for r in 0..<rings {
				for s in 0..<segments {
					indices += [grid[r][s], grid[r + 1][s], grid[r + 1][s + 1], grid[r][s], grid[r + 1][s + 1], grid[r][s + 1]]
				}
			}
		}

		mutating func triangle(_ a: SIMD3<Float>, _ b: SIMD3<Float>, _ c: SIMD3<Float>, part: Float) {
			let n = simd_normalize(simd_cross(b - a, c - a))
			indices += [add(a, n, SIMD2(0, 0), part, Mat.identity), add(b, n, SIMD2(1, 0), part, Mat.identity), add(c, n, SIMD2(0.5, 1), part, Mat.identity)]
		}
	}

	/// The things on the street. Parts: 0, 1 and 2 take the instance's three colors, 3 is white, 4 is dark.
	enum Models {
		/// A folião: a skittle of a body, a head, two hands in the air and a hat. `tall` gives the rival
		/// bloco's top hat instead of the party cone, so the two blocos differ in shape and not just in color.
		static func reveler(tall: Bool, detail: Int) -> MeshData {
			var m = MeshData()
			let seg = detail > 0 ? 8 : 5
			m.lathe([SIMD2(0.02, 0), SIMD2(0.13, 0.01), SIMD2(0.18, 0.08), SIMD2(0.185, 0.2), SIMD2(0.13, 0.36), SIMD2(0.07, 0.43)], segments: seg, part: 0)
			m.ball(SIMD3(repeating: 0.135), at: SIMD3(0, 0.53, 0), segments: seg, rings: detail > 0 ? 5 : 3, part: 1)
			if detail > 0 {
				m.ball(SIMD3(repeating: 0.05), at: SIMD3(0.21, 0.44, 0.02), segments: 4, rings: 3, part: 1)
				m.ball(SIMD3(repeating: 0.05), at: SIMD3(-0.21, 0.44, 0.02), segments: 4, rings: 3, part: 1)
			}
			if tall {
				m.lathe([SIMD2(0.15, 0.63), SIMD2(0.15, 0.65), SIMD2(0.09, 0.65), SIMD2(0.1, 0.8), SIMD2(0.01, 0.8)], segments: seg, part: 2)
			} else {
				m.lathe([SIMD2(0.1, 0.62), SIMD2(0.01, 0.88)], segments: seg, part: 2)
			}
			return m
		}

		/// A giant puppet, about 1 tall here: the instance scales it up.
		static func giant() -> MeshData {
			var m = MeshData()
			m.lathe([SIMD2(0.02, 0), SIMD2(0.3, 0.01), SIMD2(0.27, 0.25), SIMD2(0.2, 0.5), SIMD2(0.17, 0.62), SIMD2(0.06, 0.66)], segments: 12, part: 0)
			// A ruff at the neck.
			m.lathe([SIMD2(0.08, 0.64), SIMD2(0.21, 0.66), SIMD2(0.08, 0.7)], segments: 12, part: 3)
			m.ball(SIMD3(0.19, 0.2, 0.19), at: SIMD3(0, 0.84, 0), segments: 12, rings: 8, part: 1)
			// Arms held out, a little down, with hands.
			for side in [Float(-1), 1] {
				let arm = Mat.move(SIMD3(side * 0.16, 0.58, 0)) * Mat.turnZ(side * -1.25)
				m.lathe([SIMD2(0.055, 0), SIMD2(0.045, 0.34)], segments: 6, part: 0, m: arm)
				m.ball(SIMD3(repeating: 0.06), at: SIMD3(side * 0.5, 0.69, 0), segments: 6, rings: 4, part: 1)
			}
			// A wide hat.
			m.lathe([SIMD2(0.3, 0.98), SIMD2(0.3, 1.0), SIMD2(0.15, 1.0), SIMD2(0.14, 1.14), SIMD2(0.01, 1.15)], segments: 12, part: 2)
			// The face looks down the street (+z here; the instance turns it around).
			for side in [Float(-1), 1] {
				m.ball(SIMD3(0.03, 0.04, 0.02), at: SIMD3(side * 0.07, 0.87, 0.175), segments: 6, rings: 4, part: 4)
			}
			m.ball(SIMD3(0.07, 0.025, 0.02), at: SIMD3(0, 0.77, 0.175), segments: 6, rings: 4, part: 2)
			return m
		}

		/// The confetti cannon on its cart, muzzle toward +z. Part 0 the cart, 1 and 2 the barrel's stripes.
		static func cannon() -> MeshData {
			var m = MeshData()
			m.box(SIMD3(1.05, 0.26, 1.3), at: SIMD3(0, 0.5, -0.05), part: 0)
			m.box(SIMD3(0.8, 0.2, 0.5), at: SIMD3(0, 0.72, -0.3), part: 0)
			for x in [Float(-0.62), 0.62] {
				for z in [Float(-0.45), 0.38] {
					let wheel = Mat.move(SIMD3(x - 0.08, 0.34, z)) * Mat.turnZ(-.pi / 2)
					m.lathe([SIMD2(0.01, 0), SIMD2(0.34, 0), SIMD2(0.34, 0.16), SIMD2(0.01, 0.16)], segments: 14, part: 4, m: wheel)
					m.lathe([SIMD2(0.01, -0.02), SIMD2(0.14, -0.02), SIMD2(0.14, 0.18), SIMD2(0.01, 0.18)], segments: 10, part: 3, m: wheel)
				}
			}
			// The barrel: striped, wider at the mouth, tipped up the street.
			let barrel = Mat.move(SIMD3(0, 0.74, -0.25)) * Mat.turnX(0.68)
			let bands = 6
			for b in 0..<bands {
				let y0 = Float(b) * 0.27
				let r0 = 0.27 + Float(b) * 0.012
				m.lathe([SIMD2(r0, y0), SIMD2(r0 + 0.012, y0 + 0.27)], segments: 16, part: b % 2 == 0 ? 1 : 2, m: barrel)
			}
			m.lathe([SIMD2(0.01, -0.06), SIMD2(0.22, -0.05), SIMD2(0.27, 0)], segments: 16, part: 1, m: barrel)
			m.lathe([SIMD2(0.34, 1.62), SIMD2(0.41, 1.66), SIMD2(0.41, 1.74), SIMD2(0.3, 1.74), SIMD2(0.29, 1.3)], segments: 16, part: 3, m: barrel)
			m.lathe([SIMD2(0.29, 1.3), SIMD2(0.01, 1.3)], segments: 16, part: 4, m: barrel)
			return m
		}

		/// The rival bloco's sound truck, across the far end of the square, facing down the street (-z).
		static func truck() -> MeshData {
			var m = MeshData()
			m.box(SIMD3(6.6, 1.0, 2.8), at: SIMD3(0, 1.0, 0), part: 0)
			m.box(SIMD3(6.9, 0.22, 3.0), at: SIMD3(0, 1.62, 0), part: 1)
			m.box(SIMD3(6.7, 0.5, 0.12), at: SIMD3(0, 0.62, -1.42), part: 2)
			for x in [Float(-2.5), -0.9, 0.9, 2.5] {
				let wheel = Mat.move(SIMD3(x, 0.5, -1.5)) * Mat.turnX(.pi / 2)
				m.lathe([SIMD2(0.01, 0), SIMD2(0.5, 0), SIMD2(0.5, 0.25), SIMD2(0.01, 0.25)], segments: 14, part: 4, m: wheel)
				m.lathe([SIMD2(0.01, -0.02), SIMD2(0.2, -0.02)], segments: 10, part: 3, m: wheel)
			}
			// Walls of speakers on each side.
			for side in [Float(-1), 1] {
				m.box(SIMD3(1.9, 2.5, 1.2), at: SIMD3(side * 2.35, 2.98, 0.2), part: 4)
				for (dx, dy, r) in [(Float(-0.45), Float(3.6), Float(0.36)), (0.45, 3.6, 0.36), (-0.45, 2.6, 0.36), (0.45, 2.6, 0.36), (0, 1.98, 0.2)] {
					let cone = Mat.move(SIMD3(side * 2.35 + dx, dy, -0.41)) * Mat.turnX(-.pi / 2)
					m.lathe([SIMD2(r, 0), SIMD2(r * 0.9, 0.02), SIMD2(r * 0.35, -0.08), SIMD2(0.01, -0.08)], segments: 12, part: 1, m: cone)
					m.lathe([SIMD2(r * 1.12, 0), SIMD2(r, 0.02)], segments: 12, part: 3, m: cone)
				}
			}
			// The stage between them, its rail and its arch.
			for x in stride(from: Float(-1.3), through: 1.3, by: 0.52) {
				m.box(SIMD3(0.07, 0.75, 0.07), at: SIMD3(x, 2.1, -1.3), part: 3)
			}
			m.box(SIMD3(2.8, 0.08, 0.08), at: SIMD3(0, 2.5, -1.3), part: 3)
			m.box(SIMD3(0.2, 3.0, 0.2), at: SIMD3(-1.3, 3.2, 0.7), part: 1)
			m.box(SIMD3(0.2, 3.0, 0.2), at: SIMD3(1.3, 3.2, 0.7), part: 1)
			m.box(SIMD3(3.0, 0.9, 0.18), at: SIMD3(0, 4.9, 0.7), part: 2)
			return m
		}

		/// A box one unit on each side, standing on the ground: houses, posts, banners.
		static func box() -> MeshData {
			var m = MeshData()
			m.box(SIMD3(1, 1, 1), at: SIMD3(0, 0.5, 0), part: 0)
			return m
		}

		/// A four-sided roof, one unit wide and tall, standing on y = 0.
		static func roof() -> MeshData {
			var m = MeshData()
			let top = SIMD3<Float>(0, 1, 0)
			let c: [SIMD3<Float>] = [SIMD3(-0.5, 0, -0.5), SIMD3(0.5, 0, -0.5), SIMD3(0.5, 0, 0.5), SIMD3(-0.5, 0, 0.5)]
			for i in 0..<4 { m.triangle(c[(i + 1) % 4], c[i], top, part: 0) }
			return m
		}

		static func balloon() -> MeshData {
			var m = MeshData()
			m.ball(SIMD3(0.5, 0.6, 0.5), at: SIMD3(0, 0, 0), segments: 10, rings: 7, part: 0)
			m.lathe([SIMD2(0.01, -0.68), SIMD2(0.08, -0.68), SIMD2(0.01, -0.58)], segments: 6, part: 0)
			return m
		}

		/// A little flag hanging from y = 0.
		static func flag() -> MeshData {
			var m = MeshData()
			m.triangle(SIMD3(-0.5, 0, 0), SIMD3(0.5, 0, 0), SIMD3(0, -1, 0), part: 0)
			return m
		}
	}
}
