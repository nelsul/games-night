// What needs no model: the will-o'-wisp, the heart of the winter, and the ice that covers the warriors who climbed and never came back.
import * as THREE from 'three';
import { mix } from './bichos.js';
import { pinta } from './armas.js';

const V = (x = 0, y = 0, z = 0) => new THREE.Vector3(x, y, z);
const Q = () => new THREE.Quaternion();
const rad = Math.PI / 180;
/** The same dice for everybody. */
const dado = (n) => {
	const x = Math.sin(n * 91.7 + 47.3) * 24634.6345;
	return x - Math.floor(x);
};

/** What both have in common: a body that floats, and poses that say where it is and how it is stretched. */
function solto(quem, alto, POSES, corpo, aplica) {
	const root = new THREE.Group();
	const centro = new THREE.Group();
	centro.name = 'Centro';
	root.add(centro.add(corpo));
	const poses = Object.fromEntries(Object.entries(POSES).map(([n, P]) => [n, { nome: n, ...POSES.pronto, ...P }]));
	const eu = {
		quem, root, alto, poses, mix, bones: { Centro: centro }, itens: {},
		poe(P) {
			centro.position.set(P.hp[0] * alto, P.hp[1] * alto, P.hp[2] * alto);
			centro.rotation.set(P.hr[2] * rad, P.hr[0] * rad, -P.hr[1] * rad, 'YZX');
			aplica(P);
			root.updateMatrixWorld(true);
		},
		larga() {
			root.removeFromParent();
			root.traverse((o) => (o.geometry?.dispose(), o.material?.dispose?.()));
		}
	};
	eu.poe(poses.pronto);
	return eu;
}

/** A fire with nobody in it: tongues that lean and part, and in the middle a hollow, darker, where two slanted slits look out.
 *  estica: wider, taller · curva: where the tongues go (ahead, to its right) · abre: how far they part · olho: how open the slits are. */
export function fogoFatuo(alto) {
	const H = alto;
	/** One tongue: thick near the ground, a point at the end, bent as an S. */
	const lingua = (l, r, cores, mais) => {
		const n = 7;
		const lados = 6;
		const g = new THREE.CylinderGeometry(1, 1, 1, lados, n, false).toNonIndexed();
		const p = g.attributes.position;
		const base = new Float32Array(p.count * 3);
		const c = new Float32Array(p.count * 3);
		const [a, b, d] = cores.map((x) => new THREE.Color(x));
		const cor = new THREE.Color();
		for (let i = 0; i < p.count; i++) {
			const t = p.getY(i) + 0.5;
			const raio = r * Math.sin(Math.PI * Math.min(1, 0.05 + 0.95 * t ** 0.6)) ** 0.85;
			base.set([p.getX(i) * raio, t * l, p.getZ(i) * raio], i * 3);
			cor.copy(a).lerp(b, Math.min(1, t * 1.9)).lerp(d, Math.max(0, t * 1.9 - 0.9)).multiplyScalar(0.93 + dado(Math.floor(i / 3) + l * 50) * 0.14);
			c.set([cor.r, cor.g, cor.b], i * 3);
		}
		g.setAttribute('color', new THREE.BufferAttribute(c, 3));
		const m = new THREE.Mesh(g, new THREE.MeshLambertMaterial({ vertexColors: true, flatShading: true, side: THREE.DoubleSide, emissive: '#1c8a7c', emissiveIntensity: 0.5, ...mais }));
		m.userData = { base, l };
		return m;
	};
	const FORA = ['#2c8f86', '#58cdb6', '#c6f7dd'];
	const vidro = { transparent: true, opacity: 0.8, depthWrite: false };
	// [across, ahead, how long, how thick, how far it leans to its own side]
	const linguas = [[0, -0.02, 0.98, 0.2, 0], [-0.17, 0.02, 0.62, 0.14, -1], [0.18, 0.0, 0.7, 0.145, 1], [-0.27, -0.03, 0.36, 0.09, -1.7], [0.28, -0.02, 0.4, 0.095, 1.7], [0.05, -0.16, 0.76, 0.13, 0.4], [-0.08, -0.15, 0.55, 0.12, -0.6]].map(([z, x, l, r, lado], i) => {
		const m = lingua(l * H, r * H, FORA, vidro);
		m.position.set(x * H * 0.8, 0.03 * H * Math.abs(lado), z * H * 0.72);
		m.userData.lado = lado;
		m.userData.fase = i * 1.7;
		return m;
	});
	// The hollow: a darker fire, ahead of the others.
	const oco = [[0, 0.6, 0.15], [-0.07, 0.44, 0.1], [0.075, 0.48, 0.105]].map(([z, l, r], i) => {
		const m = lingua(l * H, r * H, ['#0d3b45', '#0f4650', '#1d7a78'], { emissive: '#04191f', emissiveIntensity: 0.4 });
		m.position.set(0.075 * H, 0.05 * H, z * H);
		m.userData.lado = z * 6;
		m.userData.fase = i + 0.5;
		return m;
	});
	const fenda = new THREE.Shape([[-0.5, 0.06], [-0.1, 0.3], [0.5, 0.42], [0.16, -0.1], [-0.2, -0.16]].map(([x, y]) => new THREE.Vector2(x, y)));
	const olhos = [-1, 1].map((s) => {
		const o = new THREE.Mesh(new THREE.ShapeGeometry(fenda), new THREE.MeshBasicMaterial({ color: '#eafff0', side: THREE.DoubleSide }));
		o.scale.set(0.095 * H * s, 0.1 * H, 1);
		const g = new THREE.Group();
		g.add(o);
		g.rotation.set(0, Math.PI / 2 - s * 0.32, 0);
		g.position.set(0.215 * H, 0.275 * H, s * -0.054 * H);
		return g;
	});
	const corpo = new THREE.Group();
	corpo.add(...oco, ...olhos, ...linguas);
	const curva = (m, a, abre) => {
		const p = m.geometry.attributes.position;
		const { base, l, lado, fase } = m.userData;
		for (let i = 0; i < p.count; i++) {
			const t = base[i * 3 + 1] / l;
			const s = Math.sin(t * 4.2 + fase) * 0.035 * H * t;
			p.setXYZ(i, base[i * 3] + a[0] * t * t * l * 0.42 + s * 0.6, base[i * 3 + 1] * (1 - 0.12 * Math.abs(a[0]) * t), base[i * 3 + 2] + (a[1] * 0.42 + lado * 0.2 * abre) * t * t * l + s);
		}
		p.needsUpdate = true;
		m.geometry.computeVertexNormals();
	};
	return solto('fogo_fatuo', alto, {
		pronto: { hp: [0, 0.16, 0], hr: [52, 0, 0], estica: [1, 1], curva: [-0.25, 0.1], abre: 1, olho: 1 },
		arma: { hp: [-0.14, 0.12, 0], hr: [46, -12, 0], estica: [1.18, 0.78], curva: [-0.9, 0], abre: 0.4, olho: 0.45 },
		golpe: { hp: [0.3, 0.3, 0], hr: [42, 26, 0], estica: [0.92, 1.3], curva: [-1.5, 0], abre: 1.7, olho: 1.5 },
		fim: { hp: [0.08, 0.18, 0], hr: [46, 10, 0], estica: [1.05, 0.94], curva: [-0.9, 0], abre: 1.3, olho: 0.9 },
		defende: { hp: [-0.06, 0.1, 0], hr: [54, 4, 0], estica: [0.84, 0.72], curva: [0.3, 0], abre: 0.1, olho: 0.35 },
		gesto: { hp: [0, 0.26, 0], hr: [62, -4, 6], estica: [1.16, 1.16], curva: [0.2, 0.3], abre: 2.4, olho: 1.35 },
		apanha: { hp: [-0.2, 0.2, 0], hr: [58, -28, -12], estica: [0.86, 0.96], curva: [1.4, 0.4], abre: 1.6, olho: 0.3 },
		vence: { hp: [0, 0.24, 0], hr: [58, 0, 6], estica: [1, 1.12], curva: [0, 0.5], abre: 1.2, olho: 0.7 },
		cai: { hp: [0, 0.01, 0], hr: [54, 0, 0], estica: [1.05, 0.2], curva: [-0.3, 0.2], abre: 1.6, olho: 0.12 }
	}, corpo, (P) => {
		corpo.scale.set(P.estica[0], P.estica[1], P.estica[0]);
		for (const m of [...linguas, ...oco]) curva(m, P.curva, P.abre);
		for (const o of olhos) o.children[0].scale.y = 0.1 * H * P.olho, (o.position.x = (0.215 + P.curva[0] * 0.036) * H);
	});
}

const gelo = (g, cor = '#8cc6e4', mais = {}) => pinta(g, cor, { feito: 'metal', mancha: 0.16, brilho: { emissive: '#1d5f94', emissiveIntensity: 0.32 }, ...mais });
/** One splinter: it grows along y from 0. */
const lasca = (l, r, cor, lados = 5) => {
	const g = new THREE.ConeGeometry(r * 0.6, l * 0.3, lados).rotateX(Math.PI).translate(0, l * 0.15, 0); // both ends come to a point
	const ponta = new THREE.ConeGeometry(r * 0.6, l * 0.7, lados).rotateY(lados % 2 ? Math.PI : 0).translate(0, l * 0.65, 0);
	const o = new THREE.Group();
	const claro = (v) => 0.72 + (v.y / l) * 0.62;
	o.add(gelo(g, cor, { sombra: claro }), gelo(ponta, cor, { sombra: claro }));
	return o;
};

/** The winter she shut inside herself: a heart of ice with a warm light in it. abre: how far its splinters stand · luz: how bright it is. */
export function coracao(alto) {
	const R = alto * 0.24;
	const nucleo = new THREE.IcosahedronGeometry(1, 1);
	{
		const p = nucleo.attributes.position;
		for (let i = 0; i < p.count; i++) {
			const [a, b, c] = [p.getZ(i), p.getY(i), p.getX(i)];
			const m = Math.abs(a);
			// Two lobes above, one point below.
			const y = b > 0 ? b * (0.42 + 1.5 * m * (1.3 - m)) + 0.16 * m : b * (1.45 - 0.75 * m);
			p.setXYZ(i, c * 0.55 * R, y * R, a * (b < 0 ? 1.12 + b * 0.3 : 1.2) * R);
		}
	}
	const corpo = new THREE.Group();
	const coracao_ = gelo(nucleo, '#2f6fb4', { mancha: 0.42, sombra: (v) => 0.78 + Math.max(0, v.y / R) * 0.5, brilho: { emissive: '#123f8c', emissiveIntensity: 0.5 } });
	const luz = pinta(new THREE.OctahedronGeometry(R * 0.42, 0).scale(0.6, 1.4, 0.9), '#ffd6a0', { feito: 'papel', brilho: { emissive: '#ff6f1f', emissiveIntensity: 1 } });
	luz.position.set(R * 0.42, R * 0.02, 0);
	corpo.add(coracao_, luz);
	const lascas = Array.from({ length: 17 }, (_, i) => {
		const a = (i / 17) * Math.PI * 2 + (dado(i) - 0.5) * 0.24; // around the heart, in the plane that faces whoever fights it
		const cima = Math.cos(a);
		const l = R * (0.7 + 0.95 * Math.max(0, cima) + 0.5 * dado(i + 40) + (i % 3 === 0 ? 0.45 : 0));
		const o = lasca(l, R * (0.3 + 0.16 * dado(i + 9)), i % 4 === 1 ? '#c9ecfb' : i % 4 === 3 ? '#5fa6d6' : '#8cc6e4');
		const vira = Q().setFromEuler(new THREE.Euler(a, 0, 0)).multiply(Q().setFromEuler(new THREE.Euler(0, 0, (dado(i + 20) - 0.35) * 0.9)));
		// raio: which way it stands from the heart · alvo: where it is when they all fly ahead (ahead, up, across)
		o.userData = { vira, raio: V(0, 1, 0).applyEuler(new THREE.Euler(a, 0, 0)), longe: R * (0.82 + 0.16 * Math.max(0, cima)), alvo: [R * (0.9 + 1.7 * dado(i + 31)), R * 1.5 * (dado(i + 51) - 0.42), R * 1.5 * (dado(i + 91) - 0.5)] };
		corpo.add(o);
		return o;
	});
	const soltas = Array.from({ length: 6 }, (_, i) => {
		const o = gelo(new THREE.OctahedronGeometry(R * (0.07 + 0.05 * dado(i + 70)), 0).scale(0.7, 1.6, 0.8), '#c9ecfb');
		o.userData = { a: i * 1.05 + 0.4, r: R * (1.9 + 0.5 * dado(i + 80)), y: (dado(i + 60) - 0.4) * R * 1.6 };
		corpo.add(o);
		return o;
	});
	return solto('coracao_da_invernia', alto, {
		pronto: { hp: [0, 0.6, 0], hr: [62, 0, 0], abre: 1, luz: 1, voa: 0 },
		arma: { hp: [-0.06, 0.64, 0], hr: [66, -12, 0], abre: 0.42, luz: 1.5 },
		golpe: { hp: [-0.06, 0.6, 0], hr: [44, 8, 0], abre: 1, luz: 2.2, voa: 1 },
		fim: { hp: [0.03, 0.6, 0], hr: [56, 4, 0], abre: 1.3, luz: 1.2 },
		defende: { hp: [-0.05, 0.58, 0], hr: [54, 6, 0], abre: 0.62, luz: 0.7 },
		gesto: { hp: [0, 0.74, 0], hr: [72, -8, 10], abre: 1.35, luz: 2.4 },
		apanha: { hp: [-0.1, 0.6, 0], hr: [74, -16, -20], abre: 0.86, luz: 0.5 },
		vence: { hp: [0, 0.72, 0], hr: [68, 0, 0], abre: 1.2, luz: 1.6 },
		cai: { hp: [0, 0.27, 0], hr: [64, 14, -62], abre: 0.3, luz: 0.16 }
	}, corpo, (P) => {
		// Ahead is ahead for whoever is hit, however the heart is turned.
		const frente = V(1, -0.06, 0).normalize().applyQuaternion(Q().setFromEuler(new THREE.Euler(P.hr[2] * rad, P.hr[0] * rad, -P.hr[1] * rad, 'YZX')).invert());
		const lado = V(0, 1, 0).cross(frente).normalize();
		const reto = Q().setFromUnitVectors(V(0, 1, 0), frente);
		for (const o of lascas) {
			const { vira, raio, longe, alvo } = o.userData;
			o.position.copy(raio).multiplyScalar(longe * (0.62 + 0.38 * P.abre)).lerp(frente.clone().multiplyScalar(alvo[0] * 1.6).addScaledVector(V(0, 1, 0), alvo[1]).addScaledVector(lado, alvo[2]), P.voa);
			o.quaternion.copy(vira).slerp(reto, P.voa);
			o.scale.set(1, 0.45 + 0.55 * P.abre, 1);
		}
		for (const o of soltas) o.position.set(Math.sin(o.userData.a) * o.userData.r * 0.4 * P.abre, o.userData.y * P.abre, Math.cos(o.userData.a) * o.userData.r * P.abre * 0.9);
		luz.material.emissiveIntensity = Math.min(1.1, P.luz * 0.8);
		luz.scale.setScalar(0.7 + 0.3 * Math.min(2, P.luz));
	});
}

/** Ice over whoever wears this material: their own light and dark, in blue, white where snow would lie, and a bright edge.
 *  forca: from 0 to 1 · resto: how much of their own color still shows · repouso, pescoco: the body at rest, and how high its neck is. */
export function gela(material, { forca = 1, resto = 0.14, repouso, pescoco = 1e6 } = {}) {
	const antes = material.onBeforeCompile;
	const u = { uGelo: { value: forca }, uResto: { value: resto }, uCorpo: { value: repouso ?? new THREE.Matrix4() }, uPescoco: { value: pescoco } };
	material.onBeforeCompile = (s, r) => {
		antes?.call(material, s, r);
		Object.assign(s.uniforms, u);
		s.vertexShader = s.vertexShader.replace('#include <common>', '#include <common>\nuniform mat4 uCorpo; varying float vAltura;').replace('#include <begin_vertex>', '#include <begin_vertex>\nvAltura = (uCorpo * vec4(position, 1.)).y;');
		s.fragmentShader = s.fragmentShader
			.replace('#include <common>', '#include <common>\nuniform float uGelo; uniform float uResto; uniform float uPescoco; varying float vAltura;')
			.replace('#include <color_fragment>', `#include <color_fragment>
				{ float claro = dot(diffuseColor.rgb, vec3(.3, .59, .11));
				vec3 azul = claro < .2 ? mix(vec3(.004, .026, .085), vec3(.03, .15, .33), claro / .2) : claro < .55 ? mix(vec3(.03, .15, .33), vec3(.2, .47, .69), (claro - .2) / .35) : mix(vec3(.2, .47, .69), vec3(.55, .8, .93), min(1., (claro - .55) / .35));
				// Rust, leather and gold still show, dulled, under the ice.
				float quente = smoothstep(.04, .2, diffuseColor.r - diffuseColor.b) * .58 * (1. - smoothstep(uPescoco - .06, uPescoco, vAltura)); // but not in a face
				diffuseColor.rgb = mix(diffuseColor.rgb, azul, uGelo * (1. - max(uResto, quente)));
				diffuseColor.rgb *= mix(vec3(1.), vec3(.74, .84, .96), quente * uGelo); }`)
			.replace('#include <opaque_fragment>', `{ vec3 paraCima = inverseTransformDirection(normal, viewMatrix); float neve = smoothstep(.78, .98, paraCima.y);
				outgoingLight = mix(outgoingLight, vec3(.86, .93, .98), neve * .42 * uGelo);
				outgoingLight += pow(1. - clamp(abs(dot(normal, normalize(vViewPosition))), 0., 1.), 4.) * vec3(.14, .3, .4) * uGelo; }
				#include <opaque_fragment>`);
	};
	const chave = material.customProgramCacheKey?.() ?? '';
	material.customProgramCacheKey = () => chave + 'gelo';
	material.needsUpdate = true;
	return u;
}

/** Splinters that hold them to the ground and to what they wore, and icicles that hang. b: a person of bonecos.js, before being mirrored. */
export function crosta(b, { quantos = 1 } = {}) {
	const h = b.alto;
	const at = b.corpo.at;
	b.poe(b.poses.pronto);
	b.corpo.rested();
	b.root.updateMatrixWorld(true);
	const prende = (osso, o, p) => {
		const B = b.bones[osso];
		if (!B) return;
		B.add(o);
		const inv = B.getWorldQuaternion(Q()).invert();
		o.quaternion.premultiply(inv);
		o.scale.multiplyScalar(1 / B.getWorldScale(V()).x);
		o.position.copy(B.worldToLocal(p.clone()));
		return o;
	};
	const pontas = [];
	const pingo = (osso, p, l) => {
		const o = lasca(l * h, 0.016 * h * (0.8 + l * 4), '#b9e2f4', 4);
		const g = new THREE.Group();
		o.rotation.x = Math.PI;
		g.add(o);
		pontas.push(prende(osso, g, p));
	};
	for (const [s, lado] of [['Left', -1], ['Right', 1]]) {
		const [A, B, C] = [at[s + 'Arm'], at[s + 'ForeArm'], at[s + 'Hand']];
		// On the shoulders, pointing up and out.
		for (let i = 0; i < 3; i++) {
			const o = lasca((0.07 + 0.045 * dado(i + lado * 3)) * h, 0.022 * h, i % 2 ? '#c9ecfb' : '#8cc6e4');
			o.rotation.set(lado * (0.3 + i * 0.32), 0, 0.5 - i * 0.45);
			if (i < 1 + quantos * 2) prende(s + 'Arm', o, A.clone().add(V((0.02 - i * 0.03) * h, 0.03 * h, lado * (0.0 + i * 0.012) * h)));
		}
		// From the elbow and the wrist.
		pingo(s + 'ForeArm', B.clone().lerp(C, 0.25).add(V(0, -0.035 * h, 0)), 0.075);
		if (quantos > 0.5) pingo(s + 'ForeArm', B.clone().lerp(C, 0.62).add(V(0, -0.03 * h, 0)), 0.05);
		// Around the boots.
		const F = at[s + 'Foot'];
		for (let i = 0; i < 4; i++) {
			const a = i * 1.55 + (lado > 0 ? 0.4 : 1.1);
			const o = lasca((0.06 + 0.07 * dado(i * 3 + lado)) * h, 0.026 * h, i % 2 ? '#c9ecfb' : '#8cc6e4');
			o.rotation.set(Math.cos(a) * 0.5, 0, -Math.sin(a) * 0.5);
			if (i < 1 + quantos * 3) prende(s + 'Foot', o, V(F.x + 0.03 * h + Math.sin(a) * 0.055 * h, 0.0, F.z + Math.cos(a) * 0.055 * h));
		}
	}
	return pontas.filter(Boolean);
}
