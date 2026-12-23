import MetalKit
import SwiftUI
import UIKit

/// The app finds the game by this class's Objective-C name (NativeGames.swift).
@objc(GNNativeGame_folia)
final class FoliaGame: NSObject, NativeGame {
	/// 1: the first native stage.
	static var stageVersion: Int { 1 }

	override required init() { super.init() }

	func makeStage(config: [String: Any], emit: @escaping ([String: Any]) -> Void, finish: @escaping ([String: Any]) -> Void) -> UIViewController {
		Folia.StageController(config: Folia.Config(config), emit: emit, finish: finish)
	}
}

extension Folia {
	/// What the game's web code sends to open the stage (web/src/lib/games/folia/Folia.svelte): the run
	/// as the server keeps it, and the person's sound and haptics settings.
	struct Config {
		var seed: UInt64 = 1
		/// The street to play, 1...stages.
		var stage = 1
		var score = 0
		var upgrades = Upgrades()
		/// Upgrades of streets already taken that are still to be picked.
		var owed = 0
		var sound = true
		var haptics = true
		/// Fewer pixels and no shadows, for phones that ask for it.
		var lean = false
		/// The bot aims: for looking at the game with no finger on it (debug).
		var autoplay = false

		init(_ raw: [String: Any]) {
			if let n = raw["seed"] as? NSNumber { seed = n.uint64Value }
			if let n = raw["stage"] as? NSNumber { stage = min(Folia.stages, max(1, n.intValue)) }
			if let n = raw["score"] as? NSNumber { score = max(0, n.intValue) }
			if let u = raw["upgrades"] as? [String: Any] {
				upgrades = Upgrades(u)
				owed = max(0, stage - 1 - upgrades.total)
			}
			if let b = raw["sound"] as? Bool { sound = b }
			if let b = raw["haptics"] as? Bool { haptics = b }
			if let b = raw["lean"] as? Bool { lean = b }
			if let b = raw["autoplay"] as? Bool { autoplay = b }
		}
	}

	/// The stage: the street in Metal, the HUD over it, and the run from one street to the next.
	///
	/// To the web code it emits `{type: "cleared", cleared, score, upgrades}` as each street is taken and again
	/// once its upgrade is picked, and answers `{over, won, cleared, score, upgrades, sound}` when it closes:
	/// `over` false means the person left in the middle of a street and can come back to its start. A run that
	/// comes back with an upgrade still to pick is offered it first. `failed` true: Metal couldn't start here.
	final class StageController: UIViewController, MTKViewDelegate {
		private let config: Config
		private let emit: ([String: Any]) -> Void
		private let finish: ([String: Any]) -> Void

		private let metal = MTKView()
		private var renderer: Renderer?
		private var audio: Audio?
		private let model = HUDModel()
		private var sim: Sim
		private var bot = Bot()

		private var stage: Int
		private var score: Int
		private var upgrades: Upgrades
		private var cleared: Int
		private var owed: Int
		private var lastFrame: CFTimeInterval = 0
		private var sinceHUD: Float = 0
		private var clock: Float = 0
		private var dragging = false
		private var aimAtTouch: Float = 0
		private var dragAtTouch: CGFloat = 0
		private var closed = false
		private var lastTick: [String: CFTimeInterval] = [:]
		private let light = UIImpactFeedbackGenerator(style: .light)
		private let soft = UIImpactFeedbackGenerator(style: .soft)
		private let heavy = UIImpactFeedbackGenerator(style: .heavy)
		private let notice = UINotificationFeedbackGenerator()

		init(config: Config, emit: @escaping ([String: Any]) -> Void, finish: @escaping ([String: Any]) -> Void) {
			self.config = config
			self.emit = emit
			self.finish = finish
			stage = config.stage
			score = config.score
			upgrades = config.upgrades
			cleared = config.stage - 1
			owed = config.owed
			sim = Sim(seed: config.seed, stage: config.stage, upgrades: config.upgrades)
			super.init(nibName: nil, bundle: nil)
		}

		@available(*, unavailable)
		required init?(coder: NSCoder) { fatalError("not from a storyboard") }

		override var prefersStatusBarHidden: Bool { true }
		override var prefersHomeIndicatorAutoHidden: Bool { true }
		override var preferredScreenEdgesDeferringSystemGestures: UIRectEdge { .all }
		override var supportedInterfaceOrientations: UIInterfaceOrientationMask { .portrait }

		override func viewDidLoad() {
			super.viewDidLoad()
			view.backgroundColor = .black
			metal.device = MTLCreateSystemDefaultDevice()
			metal.colorPixelFormat = .bgra8Unorm_srgb
			metal.depthStencilPixelFormat = .depth32Float
			metal.sampleCount = config.lean ? 1 : 4
			metal.clearColor = MTLClearColor(red: 0, green: 0, blue: 0, alpha: 1)
			metal.preferredFramesPerSecond = UIScreen.main.maximumFramesPerSecond
			metal.frame = view.bounds
			metal.autoresizingMask = [.flexibleWidth, .flexibleHeight]
			if config.lean { metal.contentScaleFactor = min(UIScreen.main.scale, 2) }
			view.addSubview(metal)
			metal.delegate = self

			let hud = UIHostingController(rootView: HUD(model: model))
			hud.view.backgroundColor = .clear
			hud.view.frame = view.bounds
			hud.view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
			addChild(hud)
			view.addSubview(hud.view)
			hud.didMove(toParent: self)

			model.sound = config.sound
			model.drag = { [weak self] translation, width, ended in self?.drag(translation, width, ended) }
			model.pause = { [weak self] in self?.pause() }
			model.resume = { [weak self] in self?.resume() }
			model.quit = { [weak self] in self?.close(over: false, won: false) }
			model.pick = { [weak self] in self?.pick($0) }
			model.leave = { [weak self] in
				guard let self else { return }
				self.close(over: true, won: self.model.screen == .won)
			}
			model.later = { [weak self] in self?.close(over: false, won: false) }
			model.toggleSound = { [weak self] in
				guard let self else { return }
				self.model.sound.toggle()
				self.audio?.on = self.model.sound
			}
			audio = Audio(on: config.sound)
			NotificationCenter.default.addObserver(self, selector: #selector(resigned), name: UIApplication.willResignActiveNotification, object: nil)
			begin()
			prepare()
		}

		/// Compiles the shaders and builds the models away from the main thread, with the street's name already
		/// on screen: the first time after an install it takes a second or two.
		private func prepare() {
			guard let device = metal.device else { return fail() }
			let samples = metal.sampleCount
			let pixels = metal.colorPixelFormat
			let lean = config.lean
			DispatchQueue.global(qos: .userInitiated).async { [weak self] in
				let made = Renderer(device: device, samples: samples, pixels: pixels, lean: lean)
				DispatchQueue.main.async {
					guard let self, !self.closed else { return }
					guard let made else { return self.fail() }
					made.calm = UIAccessibility.isReduceMotionEnabled
					made.build(stage: self.sim.stage, seed: self.config.seed)
					self.renderer = made
					self.lastFrame = 0
				}
			}
		}

		private func fail() {
			// Not while the stage is still coming on screen, which it couldn't leave.
			DispatchQueue.main.asyncAfter(deadline: .now() + 0.6) { [weak self] in self?.close(over: false, won: false, failed: true) }
		}

		deinit {
			NotificationCenter.default.removeObserver(self)
			audio?.stop()
		}

		// MARK: The run

		/// Lays out the current street and shows its name before it starts.
		private func begin() {
			sim = Sim(seed: config.seed, stage: stage, upgrades: upgrades)
			bot = Bot()
			renderer?.build(stage: sim.stage, seed: config.seed)
			clock = 0
			dragging = false
			model.stage = stage
			model.boss = sim.stage.boss
			model.score = score
			model.upgrades = upgrades
			model.hint = stage == 1 && !config.autoplay
			model.danger = false
			// An upgrade still to pick: the app was closed between the street and the choice.
			if !offerUpgrade() {
				model.screen = .intro
				audio?.play(.whistle, volume: 0.8)
			}
			refreshHUD()
		}

		/// Asks for the upgrade of the last street taken, if it is still to be picked. False when none is.
		private func offerUpgrade() -> Bool {
			guard owed > 0 else { return false }
			let offers = Run.offers(seed: config.seed, stage: cleared, upgrades: upgrades)
			guard !offers.isEmpty else { return false }
			model.screen = .choosing(offers)
			return true
		}

		private func drag(_ translation: CGFloat, _ width: CGFloat, _ ended: Bool) {
			defer { if ended { dragging = false } }
			// The cannon can be aimed while the street's name is up: it only fires once the street begins.
			guard model.screen == .playing || model.screen == .intro, !config.autoplay else { return }
			// From where the finger is now: it may have landed, or moved, while the street was paused.
			if !dragging {
				dragging = true
				aimAtTouch = sim.aim
				dragAtTouch = translation
			}
			// The street's width for about three quarters of the screen's: short thumb strokes cross it.
			sim.aim = max(-Street.cannonReach, min(Street.cannonReach, aimAtTouch + Float((translation - dragAtTouch) / max(1, width)) * Street.cannonReach * 2.7))
			if abs(translation - dragAtTouch) > 12 { model.hint = false }
		}

		private func pause() {
			guard model.screen == .playing else { return }
			tap()
			// A gesture the system cancels never says it ended.
			dragging = false
			model.screen = .paused
			audio?.pause()
		}

		private func resume() {
			guard model.screen == .paused else { return }
			audio?.resume()
			tap()
			lastFrame = 0
			dragging = false
			model.screen = .playing
		}

		@objc private func resigned() { pause() }

		private func tap() {
			audio?.play(.tap)
			if config.haptics { light.impactOccurred() }
		}

		private func pick(_ kind: UpgradeKind) {
			guard case .choosing = model.screen else { return }
			audio?.play(.pick)
			if config.haptics { notice.notificationOccurred(.success) }
			upgrades.add(kind)
			owed -= 1
			report()
			advance()
		}

		/// Tells the site where the run is, so the server keeps it.
		private func report() {
			emit(["type": "cleared", "cleared": cleared, "score": score, "upgrades": upgrades.json])
		}

		/// Goes to the street after the last one taken.
		private func advance() {
			stage = cleared + 1
			begin()
		}

		private func close(over: Bool, won: Bool, failed: Bool = false) {
			guard !closed else { return }
			closed = true
			tap()
			audio?.stop()
			metal.isPaused = true
			var result: [String: Any] = ["over": over, "won": won, "cleared": cleared, "score": score, "upgrades": upgrades.json, "sound": model.sound]
			if failed { result["failed"] = true }
			finish(result)
		}

		// MARK: A frame

		func mtkView(_ view: MTKView, drawableSizeWillChange size: CGSize) {}

		func draw(in view: MTKView) {
			let now = CACurrentMediaTime()
			let dt = lastFrame == 0 ? 1.0 / 60 : Float(min(0.1, now - lastFrame))
			lastFrame = now
			guard let renderer else { return }
			var step = dt
			switch model.screen {
			case .intro:
				clock += dt
				step = 0
				sim.turn(dt)
				if clock > 1.5 {
					clock = 0
					model.screen = .playing
				}
			case .playing:
				if config.autoplay { sim.aim = bot.aim(sim, dt: dt) }
				sim.step(dt)
				react()
				if sim.phase == .cleared {
					street(taken: true)
				} else if sim.phase == .lost {
					street(taken: false)
				}
			case .falling:
				clock += dt
				sim.step(dt)
				renderer.react(to: sim.events, sim: sim)
				renderer.fall = min(1, clock / 0.9)
				if clock > 1.5 {
					clock = 0
					model.screen = .lost(points: lostPoints)
				}
			case .paused:
				step = 0
			case .cleared:
				clock += dt
				sim.step(dt)
				renderer.react(to: sim.events, sim: sim)
				renderer.celebrate = min(1, clock / 1.4)
				renderer.rain(over: Street.truckZ - 6)
				if clock > 3.2 {
					clock = 0
					if stage >= Folia.stages {
						model.screen = .won
					} else if !offerUpgrade() {
						advance()
					}
				}
			case .won:
				renderer.rain(over: Street.truckZ - 6)
			case .choosing, .lost:
				break
			}
			sinceHUD += dt
			if sinceHUD > 0.1 {
				sinceHUD = 0
				refreshHUD()
				audio?.mix(crowd: sim.folks.count, heat: sim.stage.boss ? 1 : Float(stage) / 20, playing: model.screen == .playing)
			}
			renderer.draw(in: view, sim: sim, dt: step)
			#if DEBUG
			frames += 1
			frameTime += dt
			worst = max(worst, Float(CACurrentMediaTime() - now))
			if frameTime >= 2 {
				NSLog("Folia: %.0f fps, slowest frame's work %.1f ms, %d foliões, %d rivais", Float(frames) / frameTime, worst * 1000, sim.folks.count, sim.rivals.count)
				frames = 0
				frameTime = 0
				worst = 0
			}
			#endif
		}

		#if DEBUG
		private var frames = 0
		private var frameTime: Float = 0
		private var worst: Float = 0
		#endif

		private func refreshHUD() {
			if model.hp != sim.hp { model.hp = sim.hp }
			if model.maxHP != sim.maxHP { model.maxHP = sim.maxHP }
			let rival = 1 - sim.progress
			if abs(model.rival - rival) > 0.004 || (rival == 0 && model.rival != 0) { model.rival = rival }
			if model.folks != sim.folks.count { model.folks = sim.folks.count }
			if model.score != score { model.score = score }
			let danger = model.screen == .playing && sim.threat > 0 && sim.threat * 8 >= sim.hp
			if model.danger != danger { model.danger = danger }
		}

		/// What the street where the run ended was worth, for its panel.
		private var lostPoints = 0

		private func street(taken: Bool) {
			clock = 0
			if taken {
				let points = Run.clearScore(stage: stage, time: sim.time, hp: sim.hp, maxHP: sim.maxHP)
				score += points
				cleared = stage
				if stage < Folia.stages { owed += 1 }
				model.screen = .cleared(points: points)
				report()
				audio?.play(.cleared)
				if config.haptics { notice.notificationOccurred(.success) }
			} else {
				lostPoints = Run.lostScore(progress: sim.progress)
				score += lostPoints
				model.screen = .falling
				renderer?.jolt(1)
				audio?.play(.lost)
				if config.haptics { notice.notificationOccurred(.error) }
			}
			refreshHUD()
		}

		/// A haptic of a kind at most every `gap` seconds: the street can report a hundred things a frame.
		private func buzz(_ key: String, gap: CFTimeInterval, _ generator: UIImpactFeedbackGenerator, _ strength: CGFloat = 1) {
			guard config.haptics else { return }
			let now = CACurrentMediaTime()
			if let before = lastTick[key], now - before < gap { return }
			lastTick[key] = now
			generator.impactOccurred(intensity: strength)
		}

		/// Sound and touch for what the street reported.
		private func react() {
			renderer?.react(to: sim.events, sim: sim)
			var gates = 0
			var truck = 0
			for event in sim.events {
				switch event {
				case .shot:
					audio?.play(.shot, volume: 0.35, gap: 0.09)
				case .gate(_, _, _, let made):
					if made > 0 { gates += 1 }
				case .rain:
					audio?.play(.rain, volume: 0.6, gap: 0.12)
				case .truckHit:
					truck += 1
				case .leak:
					audio?.play(.leak, volume: 0.8, gap: 0.2)
					buzz("leak", gap: 0.15, heavy)
				case .giantIn:
					audio?.play(.giantIn)
				case .giantDown:
					audio?.play(.giantDown)
					buzz("giant", gap: 0.1, heavy)
				case .giantLeak:
					audio?.play(.leak)
					buzz("leak", gap: 0.05, heavy)
				case .popped:
					audio?.play(.pop)
					buzz("pop", gap: 0.1, heavy, 0.8)
				default:
					break
				}
			}
			if gates > 0 {
				audio?.gate()
				buzz("gate", gap: 0.11, light, 0.7)
			}
			if sim.clashes > 0 {
				audio?.play(.clash, volume: min(0.7, 0.25 + Float(sim.clashes) * 0.04), gap: 0.05)
				buzz("clash", gap: 0.09, soft, min(1, 0.4 + CGFloat(sim.clashes) * 0.05))
			}
			if truck > 0 {
				audio?.play(.truck, volume: 0.6, gap: 0.08)
				buzz("truck", gap: 0.1, soft, 0.9)
			}
		}
	}
}
