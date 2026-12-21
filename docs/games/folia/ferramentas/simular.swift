// Plays runs of Folia with its bot, on a Mac, with no screen: how far each kind of player gets, and
// one street in detail. It is how the streets were tuned (rules.md > Balance).
//
// From the repository's root:
//   swiftc -O -parse-as-library -o /tmp/folia-sim mobile/ios/App/App/Games/folia/Core/*.swift docs/games/folia/ferramentas/simular.swift
//   /tmp/folia-sim 40        # 40 runs for each of four bots, from perfect aim to careless
//   /tmp/folia-sim 1 6       # street 6 of one run, a line every five seconds
import Foundation

// One street in detail: a line every 5 seconds.
func diag(seed: UInt64, n: Int, upgrades: Folia.Upgrades, skill: Float) {
	let sim = Folia.Sim(seed: seed, stage: n, upgrades: upgrades)
	var bot = Folia.Bot(skill: skill)
	var next: Float = 5
	var leaks = 0, giantLeaks = 0, made = 0, shots = 0, clash = 0
	print("rua \(n) par \(sim.stage.par) bloco \(sim.stage.block) trio \(sim.stage.truckHP) onda \(sim.stage.waveSize) gigantes \(sim.stage.giants.map { "\($0.hp)@\(Int($0.time))s" })")
	while sim.phase == .playing && sim.time < 150 {
		sim.aim = bot.aim(sim, dt: 1.0 / 60)
		sim.step(1.0 / 60)
		clash += sim.clashes
		for e in sim.events {
			switch e {
			case .leak: leaks += 1
			case .giantLeak: giantLeaks += 1
			case .gate(_, _, _, let m): made += m
			case .shot: shots += 1
			default: break
			}
		}
		if sim.time >= next {
			next += 5
			print(String(format: "  t %3.0f  mira %5.2f vale ×%4.1f  foliões %4d  marchando %4d  bloco %4d  trio %4d  vida %2d  vazaram %3d  gigantes %d (%@)  encontros %5d", sim.time, sim.cannonX, Folia.Bot.worth(sim, from: sim.cannonX), sim.folks.count, sim.marching, sim.blockLeft, sim.truckHP, sim.hp, leaks, sim.giants.count, sim.giants.map { "\($0.hp)@z\(Int($0.z))" }.joined(separator: ","), clash))
		}
	}
	print("  fim: \(sim.phase) em \(sim.time)s, vazaram \(leaks), bonecões que chegaram \(giantLeaks)")
}

// Plays runs with the bot and prints how far they get.
func play(seed: UInt64, skill: Float, verbose: Bool) -> (cleared: Int, score: Int) {
	var upgrades = Folia.Upgrades()
	var score = 0
	var pick = Folia.RNG(seed &+ 99)
	for n in 1...Folia.stages {
		let sim = Folia.Sim(seed: seed, stage: n, upgrades: upgrades)
		var bot = Folia.Bot(skill: skill)
		var peak = 0
		var maxStep = 0.0
		while sim.phase == .playing && sim.time < 150 {
			sim.aim = bot.aim(sim, dt: 1.0 / 60)
			let t0 = Date()
			sim.step(1.0 / 60)
			maxStep = max(maxStep, Date().timeIntervalSince(t0))
			peak = max(peak, sim.folks.count)
		}
		if verbose {
			print(String(format: "  rua %2d: %@ em %5.1fs  vida %2d/%2d  pico %4d foliões  bloco %4d trio %4d par %5.1f  passo máx %.2f ms  portões %@",
				n, sim.phase == .cleared ? "tomada " : (sim.phase == .lost ? "perdida" : "tempo  "), sim.time, sim.hp, sim.maxHP, peak, sim.stage.block, sim.stage.truckHP, sim.stage.par, maxStep * 1000,
				sim.stage.gates.map { $0.kind.label + ($0.uses > 0 ? "!" : "") + ($0.sway > 0 ? "~" : "") }.joined(separator: " ")))
		}
		guard sim.phase == .cleared else {
			return (n - 1, score + Folia.Run.lostScore(progress: sim.progress))
		}
		score += Folia.Run.clearScore(stage: n, time: sim.time, hp: sim.hp, maxHP: sim.maxHP)
		let offers = Folia.Run.offers(seed: seed, stage: n, upgrades: upgrades)
		if !offers.isEmpty { upgrades.add(offers[pick.int(offers.count)]) }
	}
	return (Folia.stages, score)
}

@main
enum Simular {
	static func main() {
		setvbuf(stdout, nil, _IOLBF, 0)
		if CommandLine.arguments.count > 2 {
			var up = Folia.Upgrades()
			// A typical run has about this many rate upgrades by that street.
			for _ in 0..<(Int(CommandLine.arguments[2]) ?? 1) / 3 { up.add(.rate) }
			diag(seed: 12345, n: Int(CommandLine.arguments[2]) ?? 3, upgrades: up, skill: 1)
			return
		}
		let runs = Int(CommandLine.arguments.dropFirst().first ?? "40") ?? 40
		for skill in [Float(1), 0.8, 0.6, 0.3] {
			var hist = [Int](repeating: 0, count: Folia.stages + 1)
			var total = 0
			for s in 0..<runs {
				let r = play(seed: UInt64(s) &* 0x9E37_79B9_7F4A_7C15 &+ 12345, skill: skill, verbose: s == 0 && skill == 1)
				hist[r.cleared] += 1
				total += r.score
			}
			print(String(format: "skill %.2f: ruas tomadas %@  média de pontos %d", skill, hist.map(String.init).joined(separator: " "), total / runs))
		}
	}
}
