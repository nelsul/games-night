// Brings the models, once each, and keeps the last ones for whoever comes back. A model is shared
// by everybody who looks like it: what is each one's own is made in boneco.ts.
import * as THREE from 'three';
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import { MeshoptDecoder } from 'three/addons/libs/meshopt_decoder.module.js';
import { modelo, PASTA, type Vestido } from './quem';

/** A joint that moves: how it is in every pose, one after the other. */
export interface Trilha {
	/** The joint's name, and what of it: how it turns, where it is, how large. */
	no: string;
	que: 'quaternion' | 'position' | 'scale';
	valores: ArrayLike<number>;
}
/** A flame's tip, to be bent: in heights of the flame. */
export interface Chama {
	value: THREE.Vector2;
}
export interface Molde {
	raiz: THREE.Object3D;
	pele?: THREE.Texture;
	rosto?: THREE.Texture;
	trilhas: Trilha[];
}

const loader = new GLTFLoader().setMeshoptDecoder(MeshoptDecoder);
const pictures = new THREE.TextureLoader();

async function picture(name: string, color = true): Promise<THREE.Texture> {
	const t = await pictures.loadAsync(`${PASTA}${name}.webp`);
	t.flipY = false;
	if (color) t.colorSpace = THREE.SRGBColorSpace;
	return t;
}

async function bring(id: string): Promise<Molde> {
	const about = modelo(id);
	const [gltf, pele, rosto] = await Promise.all([
		loader.loadAsync(`${PASTA}${id}.glb`),
		// One made of light and ice alone has no painting.
		about?.liso ? undefined : picture(id).catch(() => undefined),
		about?.rosto ? picture(`rosto-${id}`).catch(() => undefined) : undefined
	]);
	if (pele) pele.anisotropy = 4;
	if (rosto) {
		rosto.flipY = true;
		rosto.generateMipmaps = false;
		rosto.minFilter = THREE.LinearFilter;
	}
	await tinge(gltf.scene);
	const trilhas = (gltf.animations[0]?.tracks ?? []).map((t): Trilha => {
		const at = t.name.lastIndexOf('.');
		return { no: t.name.slice(0, at), que: t.name.slice(at + 1) as Trilha['que'], valores: t.values };
	});
	return { raiz: gltf.scene, pele, rosto, trilhas };
}

/** The last ones asked for are at the end. */
const moldes = new Map<string, Promise<Molde>>();
/** Models that stay after nobody uses them: a company and what it fought last. */
const KEEP = 8;
const using = new Map<string, number>();

export function molde(id: string): Promise<Molde> {
	const had = moldes.get(id);
	if (had) moldes.delete(id);
	const p = had ?? bring(id);
	moldes.set(id, p);
	if (!had) p.catch(() => moldes.delete(id));
	return p;
}
export function usa(id: string, n: 1 | -1) {
	using.set(id, (using.get(id) ?? 0) + n);
	if (n > 0) return;
	const spare = [...moldes.keys()].filter((k) => !(using.get(k)! > 0));
	for (const k of spare.slice(0, Math.max(0, spare.length - KEEP))) {
		moldes.get(k)?.then(free, () => {});
		moldes.delete(k);
	}
}
function free(m: Molde) {
	m.raiz.traverse((o) => (o as THREE.Mesh).geometry?.dispose());
	m.pele?.dispose();
	m.rosto?.dispose();
}

// ---- Weapons, shields and headgear: a few facets, painted with four brushes ----

/** How many times the brush repeats over the packed corners (assar.js says the same). */
const REPEATS = 16;
const brushes = new Map<string, Promise<THREE.Texture>>();
function brush(name: string): Promise<THREE.Texture> {
	const had = brushes.get(name);
	if (had) return had;
	const p = picture(`armas/pincel-${name}`).then((t) => {
		t.wrapS = t.wrapT = THREE.RepeatWrapping;
		t.repeat.setScalar(REPEATS);
		return t;
	});
	brushes.set(name, p);
	p.catch(() => brushes.delete(name));
	return p;
}
const pieces = new Map<string, Promise<THREE.Object3D>>();
/** A thing's facets, to be cloned. Its paints are named "brush|glow|how strong|how clear". */
export function peca(file: string): Promise<THREE.Object3D> {
	const had = pieces.get(file);
	if (had) return had;
	const p = loader.loadAsync(`${PASTA}${file}.glb`).then(async (g) => {
		await tinge(g.scene);
		return g.scene as THREE.Object3D;
	});
	pieces.set(file, p);
	p.catch(() => pieces.delete(file));
	return p;
}
/** Paints with the workshop's brushes whatever is made of facets. */
export async function tinge(o: THREE.Object3D) {
	const meshes: THREE.Mesh[] = [];
	o.traverse((x) => (x as THREE.Mesh).isMesh && !(x as THREE.SkinnedMesh).isSkinnedMesh && meshes.push(x as THREE.Mesh));
	await Promise.all(
		meshes.map(async (m) => {
			const [name, glow, strong, clear] = (m.material as THREE.Material).name.split('|');
			const own = m.geometry.attributes.color ? { vertexColors: true } : {};
			// Eyes and mouths have no light of their own to lose.
			if (name === 'liso') return void (m.material = new THREE.MeshBasicMaterial(own));
			if (name === 'chama') return void (m.material = flame(m.geometry, glow, Number(strong), Number(clear) || 1));
			const map = await brush(name).catch(() => null);
			m.material = new THREE.MeshLambertMaterial({ map, vertexColors: true, flatShading: true, side: THREE.DoubleSide, emissive: `#${glow || '000000'}`, emissiveIntensity: Number(strong) || 0, transparent: !!clear, opacity: Number(clear) || 1 });
		})
	);
}

/** Everything one of them needs, asked for ahead of time. */
export function antes(v: Vestido) {
	molde(v.modelo).catch(() => {});
	for (const id of [v.arma, v.escudo]) if (id && id !== 'sua') peca(`armas/${id}`).catch(() => {});
	if (v.gelo) peca(`gelo-${v.modelo}`).catch(() => {});
}

/** What burns: its tip goes where the pose says, as the square of how high it is. */
function flame(g: THREE.BufferGeometry, glow: string, strong: number, clear: number): THREE.Material {
	g.computeBoundingBox();
	const { min, max } = g.boundingBox!;
	const m = new THREE.MeshLambertMaterial({ vertexColors: true, flatShading: true, emissive: `#${glow}`, emissiveIntensity: strong, transparent: clear < 1, opacity: clear, depthWrite: clear === 1 });
	const bend: Chama = { value: new THREE.Vector2() };
	m.userData.chama = bend;
	// The flame's shape goes from 1 below its middle to 2.3 above it.
	const unit = (max.y - min.y) / 3.3;
	m.onBeforeCompile = (s) => {
		s.uniforms.uChama = bend;
		s.uniforms.uBase = { value: new THREE.Vector2(min.y + unit, unit) };
		s.vertexShader = s.vertexShader
			.replace('#include <common>', '#include <common>\nuniform vec2 uChama, uBase;')
			.replace('#include <begin_vertex>', '#include <begin_vertex>\nfloat high = max(0., (position.y - uBase.x) / uBase.y);\ntransformed.xz += uChama * high * high * uBase.y * .3;');
	};
	m.customProgramCacheKey = () => 'neve-chama';
	return m;
}
