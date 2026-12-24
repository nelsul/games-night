// Somebody on the stage: a body put in key poses that were worked out beforehand, with what they
// hold. Going from one pose to another takes two frames of a cartoon; the game's own movements
// (animacao/) carry the whole body.
import * as THREE from 'three';
import { clone } from 'three/addons/utils/SkeletonUtils.js';
import { molde, peca, usa, type Chama, type Molde, type Trilha } from './carrega';
import { caraDe, CARAS, linha, manejo, modelo, SINAIS, type Manejo, type Quadro, type Vestido } from './quem';

/** The window on a face for its expressions, in heights of the body (the workshop's ROSTO). */
const FACE = { side: 0.3, middle: 0.885 };
/** A frame of a cartoon, in milliseconds. */
const FRAME = 1000 / 24;
/** Most of the way, a little too far, there. */
const arrive = (ms: number) => (ms < FRAME ? 0.58 : ms < FRAME * 2 ? 1.07 : 1);

const nothing = new THREE.DataTexture(new Uint8Array(4), 1, 1);
nothing.needsUpdate = true;

interface Uniforms {
	uRepouso: { value: THREE.Matrix4 };
	uJanela: { value: THREE.Vector3 };
	uFundo: { value: number };
	uCaras: { value: THREE.Texture };
	uCara: { value: number };
	uGelo: { value: number };
	uResto: { value: number };
	uPescoco: { value: number };
	uCinza: { value: number };
	uClarao: { value: THREE.Color };
}
/** The painted skin: with another expression laid over the face, ice over the frozen, and the color
 *  gone from whoever is out of reach or down. */
function skinOf(map: THREE.Texture | undefined, u: Uniforms): THREE.MeshLambertMaterial {
	const m = new THREE.MeshLambertMaterial({ map: map ?? null });
	m.onBeforeCompile = (s) => {
		Object.assign(s.uniforms, u);
		s.vertexShader = s.vertexShader
			.replace('#include <common>', '#include <common>\nuniform mat4 uRepouso;\nuniform vec3 uJanela;\nvarying vec3 vRosto;\nvarying float vFrente, vAltura;\n')
			.replace(
				'#include <begin_vertex>',
				`#include <begin_vertex>
				vec3 still = (uRepouso * vec4(position, 1.)).xyz;
				vRosto = vec3(.5 - (still.z - uJanela.x) / uJanela.z, .5 + (still.y - uJanela.y) / uJanela.z, normalize(mat3(uRepouso) * normal).x);
				vFrente = still.x;
				vAltura = still.y;`
			);
		s.fragmentShader = s.fragmentShader
			.replace('#include <common>', '#include <common>\nuniform sampler2D uCaras;\nuniform float uCara, uFundo, uGelo, uResto, uPescoco, uCinza;\nuniform vec3 uClarao;\nvarying vec3 vRosto;\nvarying float vFrente, vAltura;\n')
			.replace(
				'#include <map_fragment>',
				`#include <map_fragment>
				if (uCara >= 0. && vFrente > uFundo && vRosto.x > 0. && vRosto.x < 1. && vRosto.y > 0. && vRosto.y < 1.) {
					vec4 face = texture2D(uCaras, vec2((clamp(vRosto.x, .004, .996) + uCara) / ${CARAS.length}., vRosto.y));
					diffuseColor.rgb = mix(diffuseColor.rgb, face.rgb, face.a * smoothstep(.12, .34, vRosto.z));
				}
				if (uGelo > 0.) {
					// Their own light and dark, in blue.
					float light = dot(diffuseColor.rgb, vec3(.3, .59, .11));
					vec3 blue = light < .2 ? mix(vec3(.004, .026, .085), vec3(.03, .15, .33), light / .2) : light < .55 ? mix(vec3(.03, .15, .33), vec3(.2, .47, .69), (light - .2) / .35) : mix(vec3(.2, .47, .69), vec3(.55, .8, .93), min(1., (light - .55) / .35));
					// Rust, leather and gold still show, dulled, under the ice; not in a face.
					float warm = smoothstep(.04, .2, diffuseColor.r - diffuseColor.b) * .58 * (1. - smoothstep(uPescoco - .06, uPescoco, vAltura));
					diffuseColor.rgb = mix(diffuseColor.rgb, blue, uGelo * (1. - max(uResto, warm)));
					diffuseColor.rgb *= mix(vec3(1.), vec3(.74, .84, .96), warm * uGelo);
				}
				diffuseColor.rgb = mix(diffuseColor.rgb, vec3(dot(diffuseColor.rgb, vec3(.3, .59, .11))), uCinza);`
			)
			.replace(
				'#include <opaque_fragment>',
				`if (uGelo > 0.) {
					// White where snow would lie, and a bright edge that takes them off a white place.
					vec3 high = inverseTransformDirection(normal, viewMatrix);
					outgoingLight = mix(outgoingLight, vec3(.82, .9, .97), smoothstep(.78, .98, high.y) * .42 * uGelo);
					outgoingLight += pow(1. - clamp(abs(dot(normal, normalize(vViewPosition))), 0., 1.), 3.4) * vec3(.15, .31, .43) * uGelo;
				}
				#include <opaque_fragment>`
			)
			.replace('#include <emissivemap_fragment>', '#include <emissivemap_fragment>\ntotalEmissiveRadiance += uClarao * (.35 + diffuseColor.rgb);');
	};
	m.customProgramCacheKey = () => 'neve-boneco';
	return m;
}

interface Junta {
	o: THREE.Object3D;
	que: Trilha['que'];
	valores: ArrayLike<number>;
}
const q0 = new THREE.Quaternion();
const q1 = new THREE.Quaternion();
const v0 = new THREE.Vector3();

export class Boneco {
	readonly root = new THREE.Group();
	/** Meters. */
	readonly alto: number;
	/** Back and front, from where they stand. */
	readonly fundo: number[];
	readonly topo: number;
	readonly manejo: Manejo;
	readonly skins: THREE.SkinnedMesh[] = [];
	/** Where the feet are, for the dark under each. */
	readonly pes: THREE.Object3D[];
	/** Meters over the ground that its lowest place keeps, for those who float. */
	private joints: Junta[] = [];
	private nodes = new Map<string, THREE.Object3D>();
	private own: THREE.Material[] = [];
	private u: Uniforms;
	private stone: THREE.MeshLambertMaterial | null = null;
	private orb: THREE.Object3D | null = null;
	private arrow: THREE.Object3D[] = [];
	private string: THREE.Mesh[] = [];
	private bends: Chama[] = [];
	/** Parts that show only in some poses, and the row they are in. */
	private shows = new Map<THREE.Object3D, number[]>();
	private row = 0;
	private clear = false;
	private bow: THREE.Object3D | null = null;
	/** The pose they are in or going to, since when, and how the joints were then. */
	private want: Quadro | '' = '';
	private since = -1e9;
	private from: Float32Array;
	private now: Float32Array;
	private gone = false;

	private constructor(
		readonly vestido: Vestido,
		m: Molde
	) {
		const about = modelo(vestido.modelo);
		this.alto = about?.alto ?? 1.5;
		this.fundo = about?.medida?.x ?? [-this.alto * 0.3, this.alto * 0.3];
		this.topo = about?.medida?.y[1] ?? this.alto;
		this.manejo = manejo(vestido.arma);
		const body = clone(m.raiz);
		this.root.add(body);
		body.traverse((o) => this.nodes.set(o.name, o));
		this.joints = m.trilhas.flatMap((t) => {
			const o = this.nodes.get(t.no);
			return o ? [{ o, que: t.que, valores: t.valores }] : [];
		});
		const size = this.joints.reduce((n, j) => n + (j.que === 'quaternion' ? 4 : 3), 0);
		this.from = new Float32Array(size);
		this.now = new Float32Array(size);
		this.u = {
			uRepouso: { value: new THREE.Matrix4() },
			uJanela: { value: new THREE.Vector3(0, FACE.middle * this.alto, FACE.side * this.alto) },
			uFundo: { value: 0 },
			uCaras: { value: m.rosto ?? nothing },
			uCara: { value: -1 },
			uGelo: { value: vestido.gelo ? 1 : (about?.gelo?.forca ?? 0) },
			uResto: { value: about?.gelo?.resto ?? 0.14 },
			uPescoco: { value: 1e6 },
			uCinza: { value: 0 },
			uClarao: { value: new THREE.Color(0) }
		};
		this.root.updateMatrixWorld(true);
		body.traverse((o) => {
			const mesh = o as THREE.SkinnedMesh;
			const bend = (mesh.material as THREE.Material | undefined)?.userData?.chama as Chama | undefined;
			if (bend) this.bends.push(bend);
			if (!mesh.isSkinnedMesh) return;
			mesh.material = skinOf(m.pele, this.u);
			mesh.frustumCulled = false;
			this.own.push(mesh.material as THREE.Material);
			this.skins.push(mesh);
			// At rest every bone tells the same: where the model's own corners are.
			const bone = mesh.skeleton.bones[0];
			this.u.uRepouso.value.multiplyMatrices(bone.matrixWorld, mesh.skeleton.boneInverses[0]);
		});
		for (const [name, when] of Object.entries(about?.vezes ?? {})) {
			const o = this.nodes.get(name);
			if (o) this.shows.set(o, when);
		}
		const head = this.bone('Head');
		const neck = this.bone('Neck');
		if (neck && (vestido.gelo || about?.gelo)) this.u.uPescoco.value = neck.getWorldPosition(v0).y + 0.01 * this.alto;
		if (head) this.u.uFundo.value = head.getWorldPosition(v0).x + 0.025 * this.alto;
		const feet = [this.bone('LeftToeBase'), this.bone('RightToeBase')].filter((b) => !!b) as THREE.Object3D[];
		this.pes = feet.length ? feet : [...this.nodes].filter(([n]) => /^(Frente|Tras|Pe|Pata)\w*[23]$|^Pe[ED]$/.test(n)).map(([, o]) => o);
	}

	static async faz(v: Vestido): Promise<Boneco> {
		usa(v.modelo, 1);
		try {
			const b = new Boneco(v, await molde(v.modelo));
			await b.arms();
			b.poe('pronto', 0);
			return b;
		} catch (e) {
			usa(v.modelo, -1);
			throw e;
		}
	}
	private bone(name: string) {
		return this.nodes.get(`mixamorig${name}`) ?? this.nodes.get(name);
	}

	/** Puts in their hands what they hold. */
	private async arms() {
		const v = this.vestido;
		const about = modelo(v.modelo);
		const hold = async (id: string, slot: string, tint?: string) => {
			const at = this.nodes.get(slot);
			if (!at) return null;
			const o = (await peca(`armas/${id}`)).clone(true);
			if (tint) this.repaint(o, (m) => m.color.set(tint));
			at.add(o);
			return o;
		};
		const m = this.manejo;
		const jobs: Promise<unknown>[] = [];
		const weapon = (o: THREE.Object3D | null) => {
			if (!o) return;
			this.shines(o);
			if (v.boa) this.polish(o);
			if (m.corda) this.strung(o, m.corda);
		};
		if (v.fera) {
			// What is only theirs came with them; what can be taken from them is the game's own.
			this.shines(this.root);
			if (about?.arma && v.arma) jobs.push(hold(v.arma, 'no_arma', about.tinge?.arma).then(weapon));
			if (about?.escudo && v.escudo) jobs.push(hold(v.escudo, 'no_escudo', about.tinge?.escudo));
		} else {
			if (v.arma) jobs.push(hold(v.arma, m.esquerda ? 'no_esquerda' : 'no_direita').then(weapon));
			if (m.par) jobs.push(hold(m.par, 'no_escudo'));
			else if (v.escudo) jobs.push(hold(v.escudo, m.duas ? 'no_costas' : 'no_escudo'));
			if (m.livro) jobs.push(hold('orbe', 'no_palma').then((o) => o && ((this.orb = o), (o.visible = false))));
			if (v.gelo)
				jobs.push(
					peca(`gelo-${v.modelo}`).then((o) => {
						// Headgear, splinters and icicles, each on its bone.
						const parts: THREE.Object3D[] = [];
						o.clone(true).traverse((c) => c.name.startsWith('em_') && parts.push(c));
						for (const c of parts) this.bone(c.name.slice(3))?.add(c);
					})
				);
		}
		await Promise.all(jobs.map((j) => j.catch(() => {})));
		if (v.gelo) this.freeze();
	}
	/** Their own copy of the paints of a thing, changed. */
	private repaint(o: THREE.Object3D, change: (m: THREE.MeshLambertMaterial) => void, skip: (m: THREE.Mesh) => boolean = () => false) {
		o.traverse((x) => {
			const mesh = x as THREE.Mesh;
			if (!mesh.isMesh || (mesh as THREE.SkinnedMesh).isSkinnedMesh || skip(mesh)) return;
			const m = (mesh.material as THREE.MeshLambertMaterial).clone();
			change(m);
			this.own.push(m);
			mesh.material = m;
		});
	}
	/** The stone of a staff, the ember of a blade: they shine more in a blow. */
	private shines(o: THREE.Object3D) {
		o.traverse((x) => {
			const mesh = x as THREE.Mesh;
			if (!/^pedra/.test(mesh.name) || !mesh.isMesh) return;
			this.stone = (mesh.material as THREE.MeshLambertMaterial).clone();
			this.own.push(this.stone);
			mesh.material = this.stone;
		});
	}
	/** It went through a forge: cleaner, and warmer where the light catches it. */
	private polish(o: THREE.Object3D) {
		this.repaint(
			o,
			(m) => {
				m.color.setRGB(1.18, 1.14, 1.04);
				m.emissive.set('#6b4a1c');
				m.emissiveIntensity = Math.max(m.emissiveIntensity, 0.22);
			},
			(m) => /^pedra/.test(m.name)
		);
	}
	/** Rime over what the frozen carry too: their own colors, colder. */
	private freeze() {
		this.repaint(this.root, (m) => {
			if (m.emissiveIntensity > 0.25) return; // it is ice already
			m.color.setRGB(0.6, 0.82, 1.04);
			m.emissive.set('#173d58');
			m.emissiveIntensity = 0.4;
		});
	}
	/** The string of a bow, in two halves, and the arrow that goes with it. */
	private strung(o: THREE.Object3D, tips: number[][]) {
		this.bow = o;
		o.traverse((x) => x.name.startsWith('flecha') && this.arrow.push(x));
		const thread = new THREE.CylinderGeometry(0.0042, 0.0042, 1, 4).translate(0, 0.5, 0);
		const m = new THREE.MeshLambertMaterial({ color: '#b9a37c' });
		this.own.push(m);
		this.string = [0, 1].map((i) => {
			const s = new THREE.Mesh(thread, m);
			s.position.set(tips[i][0], tips[i][1], 0);
			o.add(s);
			return s;
		});
	}
	private draw(pulled: boolean) {
		const rest = this.manejo.corda![2];
		const at = v0.set(rest[0], rest[1], 0);
		if (pulled) {
			this.root.updateMatrixWorld(true);
			this.bow!.worldToLocal(this.nodes.get('no_palma')!.getWorldPosition(at));
		}
		const up = new THREE.Vector3(0, 1, 0);
		for (const s of this.string) {
			const way = at.clone().sub(s.position);
			s.scale.set(1, way.length(), 1);
			s.quaternion.setFromUnitVectors(up, way.normalize());
		}
		const aim = new THREE.Vector3(0.02, 0.03, 0).sub(at).normalize();
		for (const a of this.arrow) {
			a.visible = pulled;
			a.position.copy(at);
			a.quaternion.setFromUnitVectors(up, aim);
		}
	}

	/** Takes them a step further into a pose. `clock` is the stage's, in milliseconds. */
	poe(want: Quadro, clock: number, still = false) {
		if (want !== this.want) {
			// Straight away the first time, and for whoever asked for less motion.
			this.since = this.want && !still ? clock : -1e9;
			this.want = want;
			this.from.set(this.now);
			this.u.uCara.value = this.u.uCaras.value === nothing ? -1 : caraDe(want);
			if (this.stone) this.stone.emissiveIntensity = ['arma', 'mira', 'golpe', 'gesto'].includes(want) ? 1.6 : 0.5;
		} else if (clock - this.since > FRAME * 3) return;
		const k = arrive(clock - this.since);
		const row = (this.row = linha(this.vestido, want));
		for (const [o, when] of this.shows) o.visible = !this.clear && !!when[row];
		let n = 0;
		for (const j of this.joints) {
			if (j.que === 'quaternion') {
				q1.fromArray(j.valores as number[], row * 4);
				if (k !== 1) q1.copy(q0.fromArray(this.from, n).slerp(q1, k));
				j.o.quaternion.copy(q1);
				q1.toArray(this.now, n);
				n += 4;
			} else {
				v0.fromArray(j.valores as number[], row * 3);
				for (let i = 0; i < 3; i++) this.now[n + i] = k === 1 ? v0.getComponent(i) : this.from[n + i] + (v0.getComponent(i) - this.from[n + i]) * k;
				j.o[j.que].fromArray(this.now, n);
				n += 3;
			}
		}
		const about = modelo(this.vestido.modelo);
		for (const b of this.bends) b.value.fromArray(about?.curvas?.[row] ?? [0, 0]);
		if (k !== 1) return;
		const sign = (this.vestido.fera ? about?.sinais : SINAIS)?.[row] ?? 0;
		if (this.string.length) this.draw((sign & 1) > 0);
		if (this.orb) this.orb.visible = (sign & 2) > 0;
	}

	/** A flash of light over them, and how much of their color is gone. */
	luz(flash: number, gray: number) {
		this.u.uClarao.value.setRGB(1, 0.94, 0.82).multiplyScalar(flash);
		this.u.uCinza.value = gray;
	}
	/** How much of them is seen. */
	some(alpha: number) {
		const clear = alpha < 0.995;
		this.root.visible = alpha > 0.01;
		for (const s of this.skins) {
			const m = s.material as THREE.MeshLambertMaterial;
			if (m.transparent !== clear) (m.transparent = clear), (m.needsUpdate = true);
			m.opacity = alpha;
		}
		// What they hold goes at once, near the end: it would need a paint of its own to fade.
		if (this.skins.length) for (const [n, o] of this.nodes) if (n.startsWith('no_') || n.startsWith('em_')) o.visible = alpha > 0.45 && (this.shows.get(o)?.[this.row] ?? 1) > 0;
		this.clear = alpha <= 0.45;
	}
	/** Where the point of the weapon is, in the world: for what it leaves in the air. */
	ponta(to: THREE.Vector3): boolean {
		const at = this.nodes.get(this.nodes.has('no_arma') ? 'no_arma' : this.manejo.esquerda ? 'no_esquerda' : 'no_direita');
		if (!at || !this.vestido.arma) return false;
		at.localToWorld(to.set(0, this.manejo.ponta ?? 0.6, 0));
		return true;
	}

	larga() {
		if (this.gone) return;
		this.gone = true;
		this.root.removeFromParent();
		for (const m of this.own) m.dispose();
		if (this.string[0]) this.string[0].geometry.dispose();
		for (const s of this.skins) s.skeleton.dispose();
		usa(this.vestido.modelo, -1);
	}
}
