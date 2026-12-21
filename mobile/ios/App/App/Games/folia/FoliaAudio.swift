import AVFoundation

extension Folia {
	/// The street's sound, all of it made here from sines, noise and plucked strings: there are no audio
	/// files. A samba bateria plays in loops, one instrument per layer, and more of it joins in as the
	/// bloco grows; effects play over it.
	final class Audio {
		enum Effect: CaseIterable {
			case shot, gate0, gate1, gate2, gate3, gate4, clash, truck, leak, giantIn, giantDown, pop, rain, whistle, cleared, lost, tap, pick
		}

		private enum Layer: Int, CaseIterable {
			case surdo, shaker, strings, tamborim, agogo, caixa
		}

		private static let rate: Double = 44100
		private let engine = AVAudioEngine()
		private let speed = AVAudioUnitVarispeed()
		private let music = AVAudioMixerNode()
		private var layers: [AVAudioPlayerNode] = []
		private var voices: [AVAudioPlayerNode] = []
		private var nextVoice = 0
		private var effects: [Effect: AVAudioPCMBuffer] = [:]
		private var last: [Effect: TimeInterval] = [:]
		private var gateStep = 0
		private var lastGate: TimeInterval = 0
		private var ready = false
		private var wanted = true
		private let format = AVAudioFormat(standardFormatWithSampleRate: Audio.rate, channels: 1)!

		init(on: Bool) {
			wanted = on
			engine.attach(music)
			engine.attach(speed)
			engine.connect(music, to: speed, format: format)
			engine.connect(speed, to: engine.mainMixerNode, format: format)
			for _ in Layer.allCases {
				let node = AVAudioPlayerNode()
				engine.attach(node)
				engine.connect(node, to: music, format: format)
				node.volume = 0
				layers.append(node)
			}
			for _ in 0..<10 {
				let node = AVAudioPlayerNode()
				engine.attach(node)
				engine.connect(node, to: engine.mainMixerNode, format: format)
				voices.append(node)
			}
			music.outputVolume = 0.62
			// Making the sounds takes a moment: off the main thread, and the street starts without waiting.
			DispatchQueue.global(qos: .userInitiated).async { [weak self] in
				guard let self else { return }
				let loops = Layer.allCases.map { self.loop($0) }
				var made: [Effect: AVAudioPCMBuffer] = [:]
				for e in Effect.allCases { made[e] = self.effect(e) }
				DispatchQueue.main.async {
					self.effects = made
					self.start(loops)
				}
			}
		}

		private func start(_ loops: [AVAudioPCMBuffer]) {
			do {
				try AVAudioSession.sharedInstance().setActive(true)
				try engine.start()
			} catch {
				return
			}
			for (node, buffer) in zip(layers, loops) {
				node.scheduleBuffer(buffer, at: nil, options: .loops)
			}
			// All layers from the same instant, or they drift apart.
			if let now = engine.outputNode.lastRenderTime, now.isSampleTimeValid {
				let at = AVAudioTime(sampleTime: now.sampleTime + AVAudioFramePosition(Audio.rate * 0.15), atRate: Audio.rate)
				layers.forEach { $0.play(at: at) }
			} else {
				layers.forEach { $0.play() }
			}
			voices.forEach { $0.play() }
			ready = true
			engine.mainMixerNode.outputVolume = wanted ? 1 : 0
		}

		var on: Bool {
			get { wanted }
			set {
				wanted = newValue
				engine.mainMixerNode.outputVolume = newValue ? 1 : 0
			}
		}

		func pause() { if ready { engine.pause() } }

		func resume() {
			guard ready, !engine.isRunning else { return }
			try? engine.start()
		}

		func stop() {
			engine.stop()
			ready = false
		}

		/// How full the bateria plays: `crowd` foliões on the street, and `heat` for the big streets (they
		/// play a little faster and higher).
		func mix(crowd: Int, heat: Float, playing: Bool) {
			guard ready else { return }
			func ease(_ node: AVAudioPlayerNode, _ to: Float) { node.volume += (to - node.volume) * 0.06 }
			let c = Float(crowd)
			ease(layers[Layer.surdo.rawValue], playing ? 0.95 : 0.5)
			ease(layers[Layer.shaker.rawValue], playing ? 0.5 : 0.3)
			ease(layers[Layer.strings.rawValue], 0.55)
			ease(layers[Layer.tamborim.rawValue], playing ? min(0.6, max(0, (c - 20) / 60)) : 0)
			ease(layers[Layer.agogo.rawValue], playing ? min(0.42, max(0, (c - 100) / 200)) : 0)
			ease(layers[Layer.caixa.rawValue], playing ? min(0.55, max(0, (c - 300) / 500)) : 0)
			speed.rate += (1 + heat * 0.09 - speed.rate) * 0.02
		}

		/// Plays an effect, unless the same one played less than `gap` seconds ago.
		func play(_ effect: Effect, volume: Float = 1, gap: TimeInterval = 0) {
			guard ready, wanted, let buffer = effects[effect] else { return }
			let now = CACurrentMediaTime()
			if gap > 0, let before = last[effect], now - before < gap { return }
			last[effect] = now
			let node = voices[nextVoice]
			nextVoice = (nextVoice + 1) % voices.count
			node.volume = volume
			node.scheduleBuffer(buffer, at: nil, options: .interrupts)
		}

		/// An arch multiplying people: each one a step higher than the last, back to the bottom after a pause.
		func gate() {
			let now = CACurrentMediaTime()
			if now - lastGate < 0.055 { return }
			if now - lastGate > 0.6 { gateStep = 0 }
			lastGate = now
			let steps: [Effect] = [.gate0, .gate1, .gate2, .gate3, .gate4]
			play(steps[min(gateStep, steps.count - 1)], volume: 0.5)
			gateStep = (gateStep + 1) % 8
		}

		// MARK: Making the sounds

		private func buffer(seconds: Double, _ fill: (inout [Float]) -> Void) -> AVAudioPCMBuffer {
			let frames = Int(seconds * Audio.rate)
			var samples = [Float](repeating: 0, count: frames)
			fill(&samples)
			let out = AVAudioPCMBuffer(pcmFormat: format, frameCapacity: AVAudioFrameCount(frames))!
			out.frameLength = AVAudioFrameCount(frames)
			let channel = out.floatChannelData![0]
			for i in 0..<frames { channel[i] = max(-1, min(1, samples[i])) }
			return out
		}

		private struct Noise {
			var state: UInt32 = 22222
			mutating func next() -> Float {
				state ^= state << 13
				state ^= state >> 17
				state ^= state << 5
				return Float(state & 0xFFFF) / 32768 - 1
			}
		}

		/// A tone that slides from one pitch to another and dies away.
		private func tone(_ s: inout [Float], at start: Double, from f0: Double, to f1: Double, seconds: Double, gain: Float, decay: Double = 5, wave: (Double) -> Double = sin) {
			let a = Int(start * Audio.rate)
			let n = Int(seconds * Audio.rate)
			var phase = 0.0
			for i in 0..<n where a + i < s.count {
				let t = Double(i) / Double(n)
				let f = f0 + (f1 - f0) * t
				phase += 2 * .pi * f / Audio.rate
				let attack = min(1, Double(i) / 90)
				s[a + i] += Float(wave(phase) * exp(-t * decay) * attack) * gain
			}
		}

		/// A burst of noise through a simple filter: `bright` 0 is dull, 1 is all hiss.
		private func hiss(_ s: inout [Float], at start: Double, seconds: Double, gain: Float, decay: Double = 6, bright: Float = 1, noise: inout Noise) {
			let a = Int(start * Audio.rate)
			let n = Int(seconds * Audio.rate)
			var low: Float = 0
			for i in 0..<n where a + i < s.count {
				let t = Double(i) / Double(n)
				let x = noise.next()
				low += (x - low) * 0.25
				let v = low + (x - low) * bright
				s[a + i] += v * Float(exp(-t * decay)) * gain
			}
		}

		/// A plucked string (Karplus-Strong): a burst of noise going round a short delay, losing its edge.
		private func pluck(_ s: inout [Float], at start: Double, hz: Double, seconds: Double, gain: Float, noise: inout Noise) {
			let period = max(2, Int(Audio.rate / hz))
			var line = (0..<period).map { _ in noise.next() }
			let a = Int(start * Audio.rate)
			let n = Int(seconds * Audio.rate)
			var k = 0
			for i in 0..<n where a + i < s.count {
				let next = (k + 1) % period
				let v = (line[k] + line[next]) * 0.497
				line[k] = v
				k = next
				s[a + i] += v * gain * Float(min(1, Double(n - i) / 600))
			}
		}

		private static let bpm = 104.0
		/// Four bars of 2/4: 32 sixteenth notes.
		private static let steps = 32
		private static var step: Double { 60 / bpm / 4 }

		private func loop(_ layer: Layer) -> AVAudioPCMBuffer {
			let step = Audio.step
			var noise = Noise(state: UInt32(7919 * (layer.rawValue + 3)))
			return buffer(seconds: step * Double(Audio.steps)) { s in
				for i in 0..<Audio.steps {
					let at = Double(i) * step
					let inBar = i % 8
					switch layer {
					case .surdo:
						// The big drum: a short dry hit on the first beat, the open one on the second.
						if inBar == 0 { tone(&s, at: at, from: 96, to: 74, seconds: 0.14, gain: 0.5, decay: 7) }
						if inBar == 4 { tone(&s, at: at, from: 82, to: 52, seconds: 0.46, gain: 0.95, decay: 3.4) }
						if inBar == 7, i % 16 == 15 { tone(&s, at: at, from: 90, to: 70, seconds: 0.1, gain: 0.4, decay: 7) }
					case .shaker:
						hiss(&s, at: at, seconds: 0.07, gain: [0.3, 0.12, 0.16, 0.24][i % 4], decay: 7, bright: 1, noise: &noise)
					case .tamborim:
						if [0, 2, 3, 5, 7, 8, 10, 12, 13, 15].contains(i % 16) {
							tone(&s, at: at, from: 1900, to: 1500, seconds: 0.05, gain: 0.3, decay: 9)
							hiss(&s, at: at, seconds: 0.03, gain: 0.18, decay: 9, bright: 0.9, noise: &noise)
						}
					case .agogo:
						let bell: [Int: Double] = [0: 1046, 2: 1046, 4: 784, 5: 784, 7: 1046, 9: 784, 11: 784, 12: 1046, 14: 784]
						if let hz = bell[i % 16] {
							tone(&s, at: at, from: hz, to: hz, seconds: 0.16, gain: 0.2, decay: 6)
							tone(&s, at: at, from: hz * 2.76, to: hz * 2.76, seconds: 0.1, gain: 0.07, decay: 9)
						}
					case .caixa:
						let accent = inBar == 0 || inBar == 3 || inBar == 4 || inBar == 7
						hiss(&s, at: at, seconds: accent ? 0.09 : 0.05, gain: accent ? 0.34 : 0.1, decay: 6, bright: 0.75, noise: &noise)
						if accent { tone(&s, at: at, from: 240, to: 180, seconds: 0.05, gain: 0.12, decay: 8) }
					case .strings:
						// A cavaquinho strumming C, A7, Dm, G7, one chord a bar.
						let chords: [[Double]] = [[392.0, 523.3, 659.3, 784.0], [392.0, 554.4, 659.3, 880.0], [349.2, 440.0, 587.3, 698.5], [349.2, 493.9, 587.3, 784.0]]
						let chord = chords[i / 8]
						if [0, 3, 4, 6].contains(inBar) {
							let up = inBar == 3 || inBar == 6
							for (k, hz) in (up ? chord.reversed() : chord).enumerated() {
								pluck(&s, at: at + Double(k) * 0.011, hz: hz, seconds: inBar == 4 ? 0.3 : 0.2, gain: up ? 0.1 : 0.15, noise: &noise)
							}
						}
					}
				}
			}
		}

		private func effect(_ effect: Effect) -> AVAudioPCMBuffer {
			var noise = Noise(state: 99991)
			func saw(_ p: Double) -> Double { 2 * (p / (2 * .pi) - floor(p / (2 * .pi) + 0.5)) }
			let scale: [Double] = [523.3, 587.3, 659.3, 784.0, 880.0]
			switch effect {
			case .shot:
				return buffer(seconds: 0.12) { s in
					tone(&s, at: 0, from: 420, to: 150, seconds: 0.1, gain: 0.32, decay: 6)
					hiss(&s, at: 0, seconds: 0.04, gain: 0.14, decay: 8, bright: 0.4, noise: &noise)
				}
			case .gate0, .gate1, .gate2, .gate3, .gate4:
				let hz = scale[[Effect.gate0, .gate1, .gate2, .gate3, .gate4].firstIndex(of: effect) ?? 0]
				return buffer(seconds: 0.3) { s in
					tone(&s, at: 0, from: hz, to: hz, seconds: 0.28, gain: 0.3, decay: 5)
					tone(&s, at: 0, from: hz * 2, to: hz * 2, seconds: 0.2, gain: 0.12, decay: 7)
					tone(&s, at: 0, from: hz * 3.01, to: hz * 3.01, seconds: 0.1, gain: 0.05, decay: 9)
				}
			case .clash:
				return buffer(seconds: 0.07) { s in
					hiss(&s, at: 0, seconds: 0.06, gain: 0.3, decay: 7, bright: 0.85, noise: &noise)
					tone(&s, at: 0, from: 900, to: 500, seconds: 0.04, gain: 0.1, decay: 8)
				}
			case .truck:
				return buffer(seconds: 0.2) { s in
					tone(&s, at: 0, from: 150, to: 70, seconds: 0.18, gain: 0.5, decay: 5)
					hiss(&s, at: 0, seconds: 0.12, gain: 0.12, decay: 5, bright: 1, noise: &noise)
				}
			case .leak:
				return buffer(seconds: 0.32) { s in
					tone(&s, at: 0, from: 330, to: 150, seconds: 0.3, gain: 0.3, decay: 3, wave: saw)
					tone(&s, at: 0, from: 110, to: 60, seconds: 0.2, gain: 0.4, decay: 5)
				}
			case .giantIn:
				return buffer(seconds: 0.9) { s in
					tone(&s, at: 0, from: 98, to: 98, seconds: 0.36, gain: 0.3, decay: 1.5, wave: saw)
					tone(&s, at: 0.4, from: 73.4, to: 73.4, seconds: 0.5, gain: 0.34, decay: 1.8, wave: saw)
					tone(&s, at: 0, from: 49, to: 49, seconds: 0.9, gain: 0.3, decay: 1)
				}
			case .giantDown:
				return buffer(seconds: 1.0) { s in
					hiss(&s, at: 0, seconds: 0.95, gain: 0.4, decay: 3.5, bright: 1, noise: &noise)
					tone(&s, at: 0, from: 130, to: 40, seconds: 0.5, gain: 0.7, decay: 3.5)
					for (k, hz) in scale.enumerated() { tone(&s, at: 0.08 + Double(k) * 0.07, from: hz * 2, to: hz * 2, seconds: 0.25, gain: 0.14, decay: 5) }
				}
			case .pop:
				return buffer(seconds: 0.16) { s in
					hiss(&s, at: 0, seconds: 0.05, gain: 0.7, decay: 9, bright: 0.6, noise: &noise)
					tone(&s, at: 0, from: 700, to: 200, seconds: 0.08, gain: 0.3, decay: 7)
				}
			case .rain:
				return buffer(seconds: 0.16) { s in hiss(&s, at: 0, seconds: 0.15, gain: 0.16, decay: 4, bright: 0.3, noise: &noise) }
			case .whistle:
				// The bateria's whistle calling the street: long, short, short.
				return buffer(seconds: 0.95) { s in
					for (at, len) in [(0.0, 0.42), (0.5, 0.14), (0.72, 0.18)] {
						let a = Int(at * Audio.rate)
						let n = Int(len * Audio.rate)
						var phase = 0.0
						for i in 0..<n where a + i < s.count {
							let t = Double(i) / Audio.rate
							phase += 2 * .pi * (2350 + 60 * sin(t * 2 * .pi * 34)) / Audio.rate
							let env = min(1, Double(i) / 300) * min(1, Double(n - i) / 500)
							s[a + i] += Float(sin(phase) * env) * 0.2 + noise.next() * Float(env) * 0.03
						}
					}
				}
			case .cleared:
				return buffer(seconds: 1.5) { s in
					let notes: [Double] = [523.3, 659.3, 784.0, 1046.5, 784.0, 1046.5, 1318.5]
					for (k, hz) in notes.enumerated() {
						let at = Double(k) * 0.105
						pluck(&s, at: at, hz: hz, seconds: 0.5, gain: 0.3, noise: &noise)
						tone(&s, at: at, from: hz, to: hz, seconds: 0.4, gain: 0.14, decay: 4)
					}
					hiss(&s, at: 0.72, seconds: 0.75, gain: 0.22, decay: 3, bright: 1, noise: &noise)
				}
			case .lost:
				return buffer(seconds: 1.3) { s in
					for (k, hz) in [392.0, 349.2, 311.1, 233.1].enumerated() {
						tone(&s, at: Double(k) * 0.26, from: hz, to: hz * 0.94, seconds: 0.4, gain: 0.26, decay: 2.5, wave: saw)
					}
					tone(&s, at: 0.8, from: 90, to: 45, seconds: 0.5, gain: 0.5, decay: 3)
				}
			case .tap:
				return buffer(seconds: 0.05) { s in tone(&s, at: 0, from: 880, to: 660, seconds: 0.045, gain: 0.22, decay: 7) }
			case .pick:
				return buffer(seconds: 0.5) { s in
					for (k, hz) in [659.3, 880.0, 1318.5].enumerated() { pluck(&s, at: Double(k) * 0.07, hz: hz, seconds: 0.35, gain: 0.3, noise: &noise) }
				}
			}
		}
	}
}
