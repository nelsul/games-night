import Foundation

extension Folia {
	/// What the person picks between streets. The raw values travel to the server and back: stable.
	enum UpgradeKind: String, CaseIterable {
		case rate, barrels, umbrella, heart, drums, glitter

		var max: Int {
			switch self {
			case .barrels: return 2
			case .rate: return 4
			default: return 3
			}
		}

		var name: String {
			switch self {
			case .rate: return "Fôlego"
			case .barrels: return "Cano duplo"
			case .umbrella: return "Sombrinha"
			case .heart: return "Coração"
			case .drums: return "Bateria"
			case .glitter: return "Purpurina"
			}
		}

		func text(level: Int) -> String {
			switch self {
			case .rate: return "O canhão dispara mais rápido."
			case .barrels: return level == 0 ? "Um disparo sim, um não, saem dois foliões." : "Todo disparo solta dois foliões."
			case .umbrella: return level >= 2 ? "A chuva não manda mais ninguém para casa." : "A chuva manda menos gente para casa."
			case .heart: return "Sua linha aguenta metade a mais de rivais."
			case .drums: return "Seus foliões valem mais quando chegam ao trio rival."
			case .glitter: return "Mais foliões continuam de pé depois de um encontro."
			}
		}

		/// An SF Symbol for the card.
		var symbol: String {
			switch self {
			case .rate: return "wind"
			case .barrels: return "plus.circle.fill"
			case .umbrella: return "umbrella.fill"
			case .heart: return "heart.fill"
			case .drums: return "music.note"
			case .glitter: return "sparkles"
			}
		}
	}

	struct Upgrades: Equatable {
		private(set) var levels: [UpgradeKind: Int] = [:]

		init() {}

		/// From the server's shape, `{"rate": 2, "heart": 1}`: unknown names and levels out of range are dropped.
		init(_ raw: [String: Any]) {
			for kind in UpgradeKind.allCases {
				if let n = (raw[kind.rawValue] as? NSNumber)?.intValue, n > 0 { levels[kind] = Swift.min(n, kind.max) }
			}
		}

		subscript(kind: UpgradeKind) -> Int { levels[kind] ?? 0 }

		mutating func add(_ kind: UpgradeKind) { levels[kind] = Swift.min(self[kind] + 1, kind.max) }

		var json: [String: Int] { Dictionary(uniqueKeysWithValues: levels.map { ($0.key.rawValue, $0.value) }) }
		var total: Int { levels.values.reduce(0, +) }

		var fireRate: Float { 4.5 * (1 + 0.18 * Float(self[.rate])) }
		/// Out of every two shots, how many send a second folião.
		var doubles: Int { self[.barrels] }
		/// How many rivals the line takes on a street whose own line is `base`.
		func line(_ base: Int) -> Int { base + Int(Float(base) * 0.5 * Float(self[.heart])) }
		/// The share of people rain sends home.
		var rain: Float { [0.5, 0.33, 0.16, 0][Swift.min(3, self[.umbrella])] }
		/// The chance that a folião at the truck counts twice.
		var encore: Float { 0.3 * Float(self[.drums]) }
		var survive: Float { 0.1 * Float(self[.glitter]) }
	}

	/// A run: ten streets, an upgrade between each two, over at the first street lost.
	enum Run {
		/// Points for a street taken: more for later streets, for speed and for the life left.
		static func clearScore(stage: Int, time: Float, hp: Int, maxHP: Int) -> Int {
			let quick = Swift.max(0, Int((75 - time) * 6))
			let whole = maxHP > 0 ? Int(Float(Swift.max(0, hp)) / Float(maxHP) * 300) : 0
			return 400 + 100 * stage + Swift.min(quick, 450) + whole
		}

		/// Points for the street where the run ended: `progress` is how much of the rival bloco and its
		/// truck was gone, 0...1.
		static func lostScore(progress: Float) -> Int { Int(Swift.max(0, Swift.min(1, progress)) * 200) }

		/// The most a run can be worth after `cleared` streets (the server refuses more).
		static func maxScore(cleared: Int) -> Int {
			(0..<Swift.max(0, cleared)).reduce(200) { $0 + 400 + 100 * ($1 + 1) + 750 }
		}

		/// The three upgrades offered after a street, the same for a seed and a street.
		static func offers(seed: UInt64, stage: Int, upgrades: Upgrades) -> [UpgradeKind] {
			var rng = RNG(seed ^ (UInt64(stage) &* 0xD6E8_FEB8_6659_FD93))
			var pool = UpgradeKind.allCases.filter { upgrades[$0] < $0.max }
			var out: [UpgradeKind] = []
			while out.count < 3, !pool.isEmpty {
				out.append(pool.remove(at: rng.int(pool.count)))
			}
			return out
		}
	}
}
