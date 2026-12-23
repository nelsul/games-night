import SwiftUI

extension Folia {
	static let streetNames = [
		"Rua do Sol", "Beco do Batuque", "Ladeira da Alegria", "Rua das Flores", "Largo do Mercado",
		"Travessa do Frevo", "Rua do Amanhecer", "Ladeira do Farol", "Avenida das Bandeiras", "Praça da Apoteose"
	]

	/// A street with its preposition: "na Rua do Sol", "no Beco do Batuque".
	static func inStreet(_ n: Int) -> String {
		let name = streetNames[min(max(n, 1), stages) - 1]
		return (name.hasPrefix("Beco") || name.hasPrefix("Largo") ? "no " : "na ") + name
	}

	private static let pointsFormat: NumberFormatter = {
		let f = NumberFormatter()
		f.numberStyle = .decimal
		f.locale = Locale(identifier: "pt_BR")
		return f
	}()

	/// 12340 as "12.340".
	static func points(_ n: Int) -> String { pointsFormat.string(from: NSNumber(value: n)) ?? String(n) }

	/// What the screen shows over the street. The stage fills it in; the views only read it.
	final class HUDModel: ObservableObject {
		enum Screen: Equatable {
			case intro
			case playing
			case paused
			case cleared(points: Int)
			case choosing([UpgradeKind])
			/// The line just gave way: the rivals run past the cannon, and then the panel.
			case falling
			case lost(points: Int)
			case won
		}

		@Published var screen: Screen = .intro
		@Published var stage = 1
		@Published var boss = false
		@Published var score = 0
		@Published var hp = 0
		@Published var maxHP = 1
		/// How much of the rival bloco and its truck is left, 1...0.
		@Published var rival: Float = 1
		@Published var folks = 0
		@Published var hint = false
		/// Enough rivals near the line to matter.
		@Published var danger = false
		@Published var sound = true
		@Published var upgrades = Upgrades()

		var drag: (_ translation: CGFloat, _ width: CGFloat, _ ended: Bool) -> Void = { _, _, _ in }
		var pause: () -> Void = {}
		var resume: () -> Void = {}
		var quit: () -> Void = {}
		var pick: (UpgradeKind) -> Void = { _ in }
		var leave: () -> Void = {}
		/// Leaves between two streets, with the upgrade still to pick.
		var later: () -> Void = {}
		var toggleSound: () -> Void = {}
	}

	private static let gold = Color(red: 1, green: 0.78, blue: 0.2)
	private static let ink = Color(red: 0.07, green: 0.05, blue: 0.14)
	private static let red = Color(red: 1, green: 0.3, blue: 0.4)
	private static let grape = Color(red: 0.6, green: 0.3, blue: 0.95)

	private static func heavy(_ size: CGFloat) -> Font { .system(size: size, weight: .black, design: .rounded) }

	struct HUD: View {
		@ObservedObject var model: HUDModel
		@Environment(\.accessibilityReduceMotion) private var calm

		var body: some View {
			GeometryReader { geo in
				ZStack {
					alarm

					// The whole screen aims the cannon: drag anywhere, from wherever the finger lands.
					Color.clear
						.contentShape(Rectangle())
						.gesture(DragGesture(minimumDistance: 0)
							.onChanged { model.drag($0.translation.width, geo.size.width, false) }
							.onEnded { model.drag($0.translation.width, geo.size.width, true) })
						.accessibilityLabel("Rua. Arraste para os lados para mirar o canhão.")

					VStack(spacing: 8) {
						top
						rivalBar
						Spacer()
						bottom
					}
					.padding(.horizontal, 14)
					.padding(.top, 6)
					.padding(.bottom, 6)

					if model.hint, model.screen == .playing {
						// Above the cannon's mouth, which is a quarter of the way up on every screen.
						VStack {
							Spacer()
							hint
						}
						.padding(.bottom, (geo.size.height + geo.safeAreaInsets.top + geo.safeAreaInsets.bottom) * 0.27 - geo.safeAreaInsets.bottom)
						.allowsHitTesting(false)
						.transition(.opacity)
					}

					overlay
				}
			}
			.animation(.easeOut(duration: 0.25), value: model.screen)
			.animation(.easeOut(duration: 0.3), value: model.hint)
			.animation(.easeOut(duration: 0.2), value: model.danger)
		}

		/// Red from the bottom of the screen: rivals about to reach the line, or the line just gone.
		private var alarm: some View {
			LinearGradient(colors: [.clear, Color(red: 0.9, green: 0.05, blue: 0.15)], startPoint: .center, endPoint: .bottom)
				.opacity(model.screen == .falling ? 0.75 : model.danger ? 0.4 : 0)
				.ignoresSafeArea()
				.allowsHitTesting(false)
				.accessibilityHidden(true)
		}

		private var hint: some View {
			VStack(spacing: 6) {
				Image(systemName: "hand.point.up.left.fill")
					.font(.system(size: 34, weight: .black))
					.foregroundStyle(.white)
					.shadow(color: Folia.ink.opacity(0.8), radius: 3)
					.modifier(Sway(on: !calm))
				Text("Arraste para mirar")
					.font(Folia.heavy(20))
					.foregroundStyle(.white)
					.padding(.horizontal, 18)
					.padding(.vertical, 10)
					.background(Capsule().fill(Folia.ink.opacity(0.7)))
			}
		}

		private var top: some View {
			HStack(spacing: 10) {
				Button(action: model.pause) {
					Image(systemName: "pause.fill")
						.font(.system(size: 18, weight: .black))
						.foregroundStyle(.white)
						.frame(width: 46, height: 46)
						.background(Circle().fill(Folia.ink.opacity(0.6)))
				}
				.accessibilityLabel("Pausar")
				.opacity(model.screen == .playing ? 1 : 0)
				VStack(alignment: .leading, spacing: 0) {
					Text("RUA \(model.stage) DE \(Folia.stages)")
						.font(Folia.heavy(12))
						.foregroundStyle(Folia.gold)
					Text(Folia.streetNames[min(max(model.stage, 1), Folia.stages) - 1])
						.font(Folia.heavy(17))
						.foregroundStyle(.white)
						.lineLimit(1)
						.minimumScaleFactor(0.7)
				}
				Spacer(minLength: 4)
				VStack(alignment: .trailing, spacing: 0) {
					Text("PONTOS")
						.font(Folia.heavy(12))
						.foregroundStyle(Folia.gold)
					Text(Folia.points(model.score))
						.font(Folia.heavy(17))
						.foregroundStyle(.white)
						.monospacedDigit()
				}
			}
			.padding(.horizontal, 10)
			.padding(.vertical, 6)
			.background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Folia.ink.opacity(0.5)))
			.allowsHitTesting(model.screen == .playing)
		}

		private func bar(_ value: Float, color: Color) -> some View {
			GeometryReader { geo in
				ZStack(alignment: .leading) {
					Capsule().fill(Folia.ink.opacity(0.65))
					// Never less than its own round ends, but nothing at zero.
					Capsule().fill(color).frame(width: value > 0 ? max(10, geo.size.width * CGFloat(min(1, value))) : 0)
				}
			}
			.frame(height: 12)
			.animation(.easeOut(duration: 0.2), value: value)
		}

		private var rivalBar: some View {
			HStack(spacing: 8) {
				Image(systemName: model.boss ? "crown.fill" : "music.mic")
					.font(.system(size: 13, weight: .black))
					.foregroundStyle(Folia.grape)
				bar(model.rival, color: Folia.grape)
				Text("Bloco rival")
					.font(Folia.heavy(12))
					.foregroundStyle(.white)
			}
			.padding(.horizontal, 12)
			.padding(.vertical, 7)
			.background(Capsule().fill(Folia.ink.opacity(0.5)))
			.allowsHitTesting(false)
			.accessibilityElement(children: .ignore)
			.accessibilityLabel("Bloco rival: \(Int(model.rival * 100)) por cento")
		}

		private var bottom: some View {
			HStack(spacing: 10) {
				HStack(spacing: 8) {
					Image(systemName: "heart.fill")
						.font(.system(size: 14, weight: .black))
						.foregroundStyle(Folia.red)
					bar(Float(model.hp) / Float(max(1, model.maxHP)), color: Folia.red)
					Text("\(max(0, model.hp))")
						.font(Folia.heavy(15))
						.foregroundStyle(.white)
						.monospacedDigit()
						.frame(minWidth: 24, alignment: .trailing)
				}
				.accessibilityElement(children: .ignore)
				.accessibilityLabel("Sua ponta da rua aguenta mais \(max(0, model.hp)) rivais")
				HStack(spacing: 5) {
					Image(systemName: "person.3.fill")
						.font(.system(size: 13, weight: .black))
						.foregroundStyle(Folia.gold)
					Text(Folia.points(model.folks))
						.font(Folia.heavy(15))
						.foregroundStyle(.white)
						.monospacedDigit()
						.frame(minWidth: 44, alignment: .trailing)
				}
				.accessibilityElement(children: .ignore)
				.accessibilityLabel("\(model.folks) foliões na rua")
			}
			.padding(.horizontal, 14)
			.padding(.vertical, 9)
			.background(Capsule().fill(Folia.ink.opacity(0.5)))
			.overlay(Capsule().stroke(Folia.red, lineWidth: 2).opacity(model.danger ? 1 : 0))
			.allowsHitTesting(false)
		}

		@ViewBuilder private var overlay: some View {
			switch model.screen {
			case .intro:
				VStack(spacing: 6) {
					Text(model.boss ? "RUA GRANDE" : "RUA \(model.stage)")
						.font(Folia.heavy(18))
						.foregroundStyle(Folia.gold)
					Text(Folia.streetNames[min(max(model.stage, 1), Folia.stages) - 1])
						.font(Folia.heavy(34))
						.foregroundStyle(.white)
						.multilineTextAlignment(.center)
						.minimumScaleFactor(0.6)
					Text(model.boss ? "O bloco rival veio com tudo." : "Tome o trio do bloco rival.")
						.font(Folia.heavy(16))
						.foregroundStyle(.white.opacity(0.85))
				}
				.padding(24)
				.frame(maxWidth: 330)
				.background(RoundedRectangle(cornerRadius: 28, style: .continuous).fill(Folia.ink.opacity(0.78)))
				.allowsHitTesting(false)
				.transition(.scale(scale: 0.85).combined(with: .opacity))
			case .playing, .falling:
				EmptyView()
			case .paused:
				panel {
					Text("Pausa").font(Folia.heavy(30)).foregroundStyle(.white)
					big("Continuar", action: model.resume)
					plain(model.sound ? "Som ligado" : "Som desligado", symbol: model.sound ? "speaker.wave.2.fill" : "speaker.slash.fill", action: model.toggleSound)
					plain("Sair da rua", symbol: "rectangle.portrait.and.arrow.right", action: model.quit)
					Text("Saindo agora, você volta depois ao começo desta rua.")
						.font(.system(size: 13, weight: .semibold, design: .rounded))
						.foregroundStyle(.white.opacity(0.7))
						.multilineTextAlignment(.center)
				}
			case .cleared(let points):
				VStack(spacing: 4) {
					Text("RUA TOMADA!")
						.font(Folia.heavy(38))
						.foregroundStyle(Folia.gold)
					Text("+\(Folia.points(points)) pontos")
						.font(Folia.heavy(22))
						.foregroundStyle(.white)
				}
				.padding(22)
				.background(RoundedRectangle(cornerRadius: 28, style: .continuous).fill(Folia.ink.opacity(0.72)))
				.allowsHitTesting(false)
				.transition(.scale(scale: 0.7).combined(with: .opacity))
			case .choosing(let offers):
				panel {
					Text("Escolha um reforço").font(Folia.heavy(24)).foregroundStyle(.white)
					ForEach(offers, id: \.self) { kind in
						Button { model.pick(kind) } label: {
							HStack(spacing: 12) {
								Image(systemName: kind.symbol)
									.font(.system(size: 22, weight: .black))
									.foregroundStyle(Folia.ink)
									.frame(width: 48, height: 48)
									.background(Circle().fill(Folia.gold))
								VStack(alignment: .leading, spacing: 2) {
									HStack(spacing: 6) {
										Text(kind.name).font(Folia.heavy(18)).foregroundStyle(.white)
										ForEach(0..<kind.max, id: \.self) { i in
											Circle()
												.fill(i < model.upgrades[kind] ? Folia.gold : Color.white.opacity(0.25))
												.frame(width: 7, height: 7)
										}
									}
									Text(kind.text(level: model.upgrades[kind]))
										.font(.system(size: 14, weight: .semibold, design: .rounded))
										.foregroundStyle(.white.opacity(0.85))
										.multilineTextAlignment(.leading)
										.fixedSize(horizontal: false, vertical: true)
								}
								Spacer(minLength: 0)
							}
							.padding(12)
							.frame(maxWidth: .infinity, minHeight: 72)
							.background(RoundedRectangle(cornerRadius: 20, style: .continuous).fill(Color.white.opacity(0.12)))
						}
						.accessibilityLabel("\(kind.name). \(kind.text(level: model.upgrades[kind]))")
					}
					plain("Continuar depois", symbol: "rectangle.portrait.and.arrow.right", action: model.later)
				}
			case .lost(let points):
				panel {
					Text("A folia parou aqui").font(Folia.heavy(28)).foregroundStyle(.white).multilineTextAlignment(.center)
					Text("O bloco rival chegou ao seu canhão \(Folia.inStreet(model.stage)).")
						.font(.system(size: 16, weight: .semibold, design: .rounded))
						.foregroundStyle(.white.opacity(0.85))
						.multilineTextAlignment(.center)
					total(extra: points)
					big("Ver resultado", action: model.leave)
				}
			case .won:
				panel {
					Text("O carnaval é seu!").font(Folia.heavy(30)).foregroundStyle(Folia.gold).multilineTextAlignment(.center)
					Text("Dez ruas tomadas, da Rua do Sol à Praça da Apoteose.")
						.font(.system(size: 16, weight: .semibold, design: .rounded))
						.foregroundStyle(.white.opacity(0.85))
						.multilineTextAlignment(.center)
					total(extra: 0)
					big("Ver resultado", action: model.leave)
				}
			}
		}

		private func total(extra: Int) -> some View {
			VStack(spacing: 0) {
				Text(Folia.points(model.score)).font(Folia.heavy(44)).foregroundStyle(.white).monospacedDigit()
				Text(extra > 0 ? "pontos, \(Folia.points(extra)) desta rua" : "pontos")
					.font(Folia.heavy(14))
					.foregroundStyle(Folia.gold)
			}
		}

		private func panel<Content: View>(@ViewBuilder _ content: () -> Content) -> some View {
			ZStack {
				Folia.ink.opacity(0.55).ignoresSafeArea()
				VStack(spacing: 14, content: content)
					.padding(20)
					.frame(maxWidth: 350)
					.background(RoundedRectangle(cornerRadius: 30, style: .continuous).fill(Folia.ink.opacity(0.94)))
					.overlay(RoundedRectangle(cornerRadius: 30, style: .continuous).stroke(Folia.gold.opacity(0.5), lineWidth: 2))
					.padding(.horizontal, 16)
			}
			.transition(.opacity)
		}

		private func big(_ title: String, action: @escaping () -> Void) -> some View {
			Button(action: action) {
				Text(title)
					.font(Folia.heavy(20))
					.foregroundStyle(Folia.ink)
					.frame(maxWidth: .infinity, minHeight: 56)
					.background(Capsule().fill(Folia.gold))
			}
		}

		private func plain(_ title: String, symbol: String, action: @escaping () -> Void) -> some View {
			Button(action: action) {
				Label(title, systemImage: symbol)
					.font(Folia.heavy(17))
					.foregroundStyle(.white)
					.frame(maxWidth: .infinity, minHeight: 50)
					.background(Capsule().fill(Color.white.opacity(0.14)))
			}
		}
	}

	/// A finger going from side to side.
	private struct Sway: ViewModifier {
		let on: Bool
		@State private var right = false

		func body(content: Content) -> some View {
			content
				.offset(x: on ? (right ? 44 : -44) : 0)
				.animation(on ? .easeInOut(duration: 0.8).repeatForever(autoreverses: true) : nil, value: right)
				.onAppear { right = true }
		}
	}
}
