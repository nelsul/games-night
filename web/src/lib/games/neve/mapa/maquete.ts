// The land as a model on a table: hexes with a height each, woods, mountains, villages and the
// tower, all built in code with three.js. It is only loaded by who sees the map in relief, and it
// draws a frame only when something changed: a map at rest costs nothing.
//
// One unit is the side of a hex; x goes east and z goes south, from the drawing's own places (hex.ts).
import {
	BasicShadowMap,
	BoxGeometry,
	BufferAttribute,
	BufferGeometry,
	CanvasTexture,
	CircleGeometry,
	Color,
	ConeGeometry,
	CylinderGeometry,
	DataTexture,
	DirectionalLight,
	Fog,
	Group,
	HemisphereLight,
	IcosahedronGeometry,
	InstancedBufferAttribute,
	InstancedMesh,
	Mesh,
	MeshBasicMaterial,
	MeshToonMaterial,
	NearestFilter,
	Object3D,
	PerspectiveCamera,
	PlaneGeometry,
	Raycaster,
	RedFormat,
	RingGeometry,
	Scene,
	SphereGeometry,
	SRGBColorSpace,
	Vector2,
	Vector3,
	WebGLRenderer
} from 'three';
import type { JourneyMap, Place, Tile } from '../types';
import { center, height, R, width } from './hex';

export const PAPER = '#e6ddcb';
/** How high each kind of ground stands. Roads are all as high as each other. */
const HIGH: Record<string, number> = { estrada: 0.2, campo: 0.18, floresta: 0.22, charco: 0.1, encosta: 0.5, neve_funda: 0.4, agua: 0, penhasco: 0.6 };
/** Each season's ground, water and rock, and the colors of its leaves. Snow comes over them. */
const SEASONS: Record<string, { ground: string; water: string; rock: string; grass: string; leaves: string[] }> = {
	dourado: { ground: '#e4c880', water: '#9cc9dc', rock: '#a3a5ab', grass: '#a07c2c', leaves: ['#a3a860', '#cfa945', '#b9ad58', '#c7913f'] },
	folhas: { ground: '#dbb880', water: '#93bccb', rock: '#9d9ea5', grass: '#9a622c', leaves: ['#d9772f', '#e6953f', '#c4552c', '#e2a748'] },
	geada: { ground: '#d0c8ae', water: '#8db6c6', rock: '#9ba2ab', grass: '#8f8763', leaves: ['#a8794c', '#b98f5a', '#96684a', '#a88a62'] }
};
const TILT = (47 * Math.PI) / 180;
const FOV = 28;
/** The line of the screen that scrolling moves over the land. */
export const EYE = 0.58;

const hash = (x: number, y: number, k = 0) => {
	const s = Math.sin(x * 127.1 + y * 311.7 + k * 74.7) * 43758.5453;
	return s - Math.floor(s);
};

// ---- Pieces ----

function paint(g: BufferGeometry, color: string): BufferGeometry {
	const o = g.index ? g.toNonIndexed() : g;
	const c = new Color(color);
	const n = o.attributes.position.count;
	const a = new Float32Array(n * 3);
	for (let i = 0; i < n; i++) a.set([c.r, c.g, c.b], i * 3);
	o.setAttribute('color', new BufferAttribute(a, 3));
	o.deleteAttribute('uv');
	return o;
}
function join(...gs: BufferGeometry[]): BufferGeometry {
	const out = new BufferGeometry();
	for (const k of ['position', 'normal', 'color']) {
		const all = gs.map((g) => g.attributes[k].array as Float32Array);
		const a = new Float32Array(all.reduce((n, b) => n + b.length, 0));
		let at = 0;
		for (const b of all) {
			a.set(b, at);
			at += b.length;
		}
		out.setAttribute(k, new BufferAttribute(a, 3));
	}
	for (const g of gs) g.dispose();
	return out;
}
const box = (w: number, h: number, d: number, x: number, y: number, z: number, c: string) => paint(new BoxGeometry(w, h, d).translate(x, y + h / 2, z), c);
const tube = (r0: number, r1: number, h: number, x: number, y: number, z: number, c: string, n = 7) => paint(new CylinderGeometry(r0, r1, h, n).translate(x, y + h / 2, z), c);
const cone = (r: number, h: number, x: number, y: number, z: number, c: string, n = 7) => paint(new ConeGeometry(r, h, n).translate(x, y + h / 2, z), c);
function lump(r: number, x: number, y: number, z: number, c: string, sy = 0.9, rough = 0.12): BufferGeometry {
	const g = new IcosahedronGeometry(r, 1);
	const p = g.attributes.position;
	for (let i = 0; i < p.count; i++) {
		const [a, b, d] = [p.getX(i), p.getY(i), p.getZ(i)];
		const k = 1 + rough * Math.sin((a / r) * 5 + x * 9) * Math.sin((b / r) * 5 + y * 7) * Math.sin((d / r) * 5 + z * 5 + 1);
		p.setXYZ(i, a * k, b * k * sy, d * k);
	}
	g.computeVertexNormals();
	return paint(g.translate(x, y, z), c);
}
/** A roof with two slopes, its ridge along x. */
function roof(w: number, h: number, d: number, x: number, y: number, z: number, c: string): BufferGeometry {
	const g = new BufferGeometry();
	const [a, b] = [w / 2, d / 2];
	const v = [-a, 0, b, a, 0, b, a, h, 0, -a, 0, b, a, h, 0, -a, h, 0, a, 0, -b, -a, 0, -b, -a, h, 0, a, 0, -b, -a, h, 0, a, h, 0, -a, 0, -b, -a, 0, b, -a, h, 0, a, 0, b, a, 0, -b, a, h, 0];
	g.setAttribute('position', new BufferAttribute(new Float32Array(v), 3));
	g.computeVertexNormals();
	return paint(g.translate(x, y, z), c);
}
const [WALL, BEAM, TILE, STONE, WOOD, BRASS, DARK] = ['#f3e7cb', '#7a5238', '#b9503a', '#aeaca6', '#8a5f3e', '#d09a3a', '#3b343c'];
const house = (x: number, z: number, s: number) => [box(0.36 * s, 0.32 * s, 0.24 * s, x, 0, z, WALL), box(0.37 * s, 0.03 * s, 0.25 * s, x, 0.19 * s, z, BEAM), box(0.09 * s, 0.17 * s, 0.02, x + 0.07 * s, 0, z + 0.12 * s, BEAM), box(0.07 * s, 0.07 * s, 0.02, x - 0.09 * s, 0.08 * s, z + 0.12 * s, DARK), roof(0.42 * s, 0.2 * s, 0.3 * s, x, 0.32 * s, z, TILE)];
const PIECES: Record<string, () => BufferGeometry> = {
	arvore: () => join(tube(0.035, 0.06, 0.34, 0, 0, 0, '#c9a58c', 5), lump(0.26, 0, 0.56, 0, '#ffffff'), lump(0.19, -0.2, 0.44, 0.07, '#e9e4dc'), lump(0.18, 0.19, 0.46, -0.05, '#f6f2ea'), lump(0.15, 0.04, 0.4, 0.2, '#ddd6cc')),
	pinheiro: () => join(tube(0.03, 0.05, 0.16, 0, 0, 0, '#5f4334', 5), cone(0.27, 0.36, 0, 0.12, 0, '#43705a'), cone(0.21, 0.32, 0, 0.34, 0, '#4b7a62'), cone(0.14, 0.3, 0, 0.54, 0, '#54846b')),
	capim: () => join(...[0, 1, 2, 3, 4].map((i) => paint(new ConeGeometry(0.017, 0.26 + 0.05 * (i % 2), 3).translate(0, 0.13, 0).rotateZ(0.4 * Math.cos(i * 1.26)).rotateX(0.4 * Math.sin(i * 1.26)), i % 2 ? '#ffffff' : '#d8d2c6'))),
	junco: () => join(...[0, 1, 2, 3].flatMap((i) => [paint(new CylinderGeometry(0.01, 0.012, 0.34, 3).translate(0, 0.17, 0).rotateZ(0.2 * Math.cos(i * 1.6)).translate(0.06 * Math.cos(i * 1.6), 0, 0.06 * Math.sin(i * 1.6)), '#7d8a58'), paint(new CylinderGeometry(0.022, 0.022, 0.09, 5).translate(0, 0.34, 0).rotateZ(0.2 * Math.cos(i * 1.6)).translate(0.06 * Math.cos(i * 1.6), 0, 0.06 * Math.sin(i * 1.6)), '#7a5638')])),
	penhasco: () => {
		const peak = (r: number, h: number, x: number, z: number, c: string) => {
			const g = new ConeGeometry(r, h, 7, 3);
			const p = g.attributes.position;
			for (let i = 0; i < p.count; i++) {
				const k = 1 + 0.2 * Math.sin(p.getX(i) * 9 + p.getY(i) * 7 + x * 5) * Math.cos(p.getZ(i) * 10);
				p.setXYZ(i, p.getX(i) * k, p.getY(i), p.getZ(i) * k);
			}
			const o = g.toNonIndexed();
			o.computeVertexNormals();
			return paint(o.translate(x, h / 2 - 0.05, z), c);
		};
		return join(peak(0.56, 1.15, -0.12, -0.05, '#ffffff'), peak(0.42, 0.8, 0.36, 0.12, '#ece7e0'), peak(0.3, 0.5, -0.42, 0.34, '#e0dad2'));
	},
	poca: () => paint(new CircleGeometry(0.5, 14).scale(1, 0.72, 1).rotateX(-Math.PI / 2), '#ffffff'),
	pedra: () => join(lump(0.17, 0, 0.06, 0, '#ffffff', 0.8, 0.3), lump(0.1, 0.2, 0.03, 0.08, '#e6e0d8', 0.8, 0.3)),
	vila: () => join(...house(-0.27, 0.2, 1.2), ...house(0.27, 0.14, 1.05), box(0.3, 0.44, 0.24, 0.04, 0, -0.26, WALL), roof(0.36, 0.2, 0.3, 0.04, 0.44, -0.26, TILE), box(0.16, 0.8, 0.16, -0.22, 0, -0.26, WALL), box(0.08, 0.1, 0.02, -0.22, 0.6, -0.175, DARK), cone(0.16, 0.32, -0.22, 0.8, -0.26, TILE, 4)),
	fogueira: () => join(...[0, 1, 2].map((i) => paint(new CylinderGeometry(0.045, 0.045, 0.44, 5).rotateZ(Math.PI / 2 - 0.25).rotateY(i * 1.05).translate(0, 0.08, 0), WOOD)), paint(new ConeGeometry(0.17, 0.5, 6).translate(0, 0.36, 0), '#ee7f35'), paint(new ConeGeometry(0.1, 0.32, 5).translate(0.03, 0.3, 0.09), '#f8cb58'), paint(new ConeGeometry(0.07, 0.26, 5).translate(-0.11, 0.26, 0.05), '#f2a545'), ...[0, 1, 2, 3, 4, 5].map((i) => lump(0.055, 0.27 * Math.cos(i * 1.05), 0.03, 0.27 * Math.sin(i * 1.05), STONE))),
	marco: () => join(lump(0.27, 0, 0.36, 0, '#93a487', 1.75, 0.2), box(0.2, 0.03, 0.05, 0, 0.6, 0.23, BEAM), tube(0.05, 0.12, 0.19, 0, 0.38, 0.28, BRASS, 8), lump(0.1, 0.28, 0.04, 0.16, '#a7a99c')),
	sitio: () => join(lump(0.42, 0, 0.14, -0.08, '#a08a72', 0.95, 0.25), lump(0.2, -0.36, 0.06, 0.14, '#8d7963'), lump(0.18, 0.37, 0.05, 0.12, '#b09a80'), paint(new CircleGeometry(0.22, 10).scale(1, 1.15, 1).translate(0, 0.17, 0.34), DARK)),
	evento: () => join(tube(0.035, 0.04, 0.78, 0, 0, 0, WOOD, 5), box(0.52, 0.16, 0.04, 0.06, 0.55, 0.03, '#f0dcaa'), box(0.44, 0.15, 0.04, -0.07, 0.33, 0.03, '#e3c88e'), box(0.34, 0.025, 0.02, 0.06, 0.62, 0.055, WOOD), box(0.28, 0.025, 0.02, -0.07, 0.395, 0.055, WOOD), lump(0.08, 0.05, 0.02, 0.06, STONE)),
	bau: () => join(box(0.42, 0.18, 0.28, 0, 0, 0, '#a8703f'), paint(new CylinderGeometry(0.14, 0.14, 0.42, 10, 1, false, 0, Math.PI).rotateZ(Math.PI / 2).rotateX(-Math.PI / 2).rotateX(Math.PI / 2).translate(0, 0.18, 0), '#c08a52'), box(0.05, 0.2, 0.29, -0.13, 0, 0, '#5e4a3a'), box(0.05, 0.2, 0.29, 0.13, 0, 0, '#5e4a3a'), box(0.09, 0.1, 0.03, 0, 0.12, 0.14, '#f2c14e')),
	passagem: () => join(...[-1, 1].flatMap((s) => [box(0.22, 0.72, 0.26, s * 0.44, 0, 0, STONE), box(0.26, 0.07, 0.3, s * 0.44, 0.72, 0, '#98958e')]), box(1.1, 0.12, 0.22, 0, 0.6, 0, STONE), ...[-2, -1, 0, 1, 2].map((i) => box(0.035, 0.6, 0.035, i * 0.13, 0, 0, '#5d5a64')), box(0.66, 0.035, 0.04, 0, 0.18, 0, '#5d5a64'), box(0.66, 0.035, 0.04, 0, 0.42, 0, '#5d5a64')),
	passagem_aberta: () => join(...[-1, 1].flatMap((s) => [box(0.22, 0.72, 0.26, s * 0.44, 0, 0, STONE), box(0.26, 0.07, 0.3, s * 0.44, 0.72, 0, '#98958e')]), box(1.1, 0.12, 0.22, 0, 0.6, 0, STONE), box(0.66, 0.07, 0.04, 0, 0.53, 0, '#5d5a64')),
	torre: () => join(box(0.62, 0.72, 0.62, 0, 0, 0, STONE), box(0.68, 0.06, 0.68, 0, 0.72, 0, '#c6c4be'), box(0.17, 0.3, 0.02, 0, 0, 0.312, DARK), ...[-1, 1].flatMap((a) => [-1, 1].map((b) => box(0.07, 0.86, 0.07, a * 0.23, 0.78, b * 0.23, '#5f4433'))), box(0.6, 0.07, 0.6, 0, 1.6, 0, '#5f4433'), cone(0.52, 0.32, 0, 1.66, 0, '#6d5140', 4).rotateY(Math.PI / 4), tube(0.07, 0.17, 0.26, 0, 1.2, 0, BRASS, 10), box(0.5, 0.05, 0.05, 0, 1.45, 0, '#5f4433'))
};
/** What stands on a place's hex. */
const pieceOf = (p: Place) => (p.kind === 'lenha' ? 'fogueira' : p.kind === 'passagem' && p.done ? 'passagem_aberta' : p.kind);

interface Stand {
	x: number;
	y: number;
	z: number;
	/** The hex it belongs to. */
	tile?: { x: number; y: number };
	/** Scale, and around itself. */
	s: number;
	turn: number;
	/** Seen before, but not now: 0 to 1. Two more for what snow doesn't settle on, and four for what
	 *  it only dusts, so that a roof is still red and a road is still a road. */
	far: number;
	color?: string;
}

/** What is drawn over the land for whoever plays. */
export interface Marks {
	reach: { x: number; y: number }[];
	way: [number, number][];
	target: { x: number; y: number } | null;
	cursor: { x: number; y: number } | null;
}

export class Maquete {
	private gl: WebGLRenderer;
	private scene = new Scene();
	private cam = new PerspectiveCamera(FOV, 1, 1, 200);
	private sun = new DirectionalLight('#fff2dc', 2.1);
	private sky = new HemisphereLight('#e6eef5', '#d8c6a4', 1.75);
	private land = new Group();
	private over = new Group();
	private hexes?: InstancedMesh;
	private tiles: Tile[] = [];
	private tops = new Map<string, number>();
	private geos = new Map<string, BufferGeometry>();
	private steps: DataTexture;
	private toon: MeshToonMaterial;
	private inks = new Map<string, MeshBasicMaterial>();
	private snow = { line: { value: -99 }, much: { value: 0.8 } };
	private map?: JourneyMap;
	private w = 1;
	private h = 1;
	private at = new Vector3();

	/** Throws when this device can't: the drawn board stays. */
	constructor(canvas: HTMLCanvasElement) {
		this.gl = new WebGLRenderer({ canvas, antialias: true, powerPreference: 'low-power' });
		this.gl.setClearColor(PAPER);
		this.gl.shadowMap.enabled = true;
		// The comparison is made in the shader: the hardware's own fails in some WebKits.
		this.gl.shadowMap.type = BasicShadowMap;
		this.gl.shadowMap.autoUpdate = false;
		this.steps = new DataTexture(new Uint8Array([120, 205, 255]), 3, 1, RedFormat);
		this.steps.minFilter = this.steps.magFilter = NearestFilter;
		this.steps.needsUpdate = true;
		this.toon = this.snowy(new MeshToonMaterial({ vertexColors: true, gradientMap: this.steps }));
		this.sun.castShadow = true;
		this.sun.shadow.bias = -0.0008;
		this.sun.shadow.normalBias = 0.03;
		this.scene.fog = new Fog(PAPER, 1, 2);
		this.scene.add(this.sun, this.sun.target, this.sky, this.land, this.over);
	}

	/** Snow on whatever looks up, north of a line; and what isn't in sight now goes pale. */
	private snowy(m: MeshToonMaterial): MeshToonMaterial {
		m.onBeforeCompile = (s) => {
			s.uniforms.snowLine = this.snow.line;
			s.uniforms.snowMuch = this.snow.much;
			s.vertexShader = `attribute float far; varying float vFar, vDry; varying vec3 vAt, vUp;\n${s.vertexShader.replace('#include <project_vertex>', '#include <project_vertex>\n\tvFar = mod(far, 2.); vDry = far < 2. ? 1. : far < 4. ? 0. : .42; vAt = (modelMatrix * instanceMatrix * vec4(transformed, 1.)).xyz; vUp = mat3(instanceMatrix) * objectNormal;')}`;
			s.fragmentShader = `varying float vFar, vDry; varying vec3 vAt, vUp; uniform float snowLine, snowMuch;\n${s.fragmentShader
				.replace('#include <color_fragment>', '#include <color_fragment>\n\tfloat fallen = smoothstep(snowLine + 1.6, snowLine - 1.6, vAt.z + sin(vAt.x * 2.3) * .5 + sin(vAt.x * 5.1 + vAt.z * 4.) * .25) * snowMuch * vDry;\n\tdiffuseColor.rgb = mix(diffuseColor.rgb, vec3(.78, .85, .95), fallen * smoothstep(.46, .68, normalize(vUp).y + .05 * sin(vAt.x * 9.) * sin(vAt.z * 8.)));')
				.replace('#include <opaque_fragment>', '#include <opaque_fragment>\n\tgl_FragColor.rgb = mix(gl_FragColor.rgb, vec3(.785, .723, .597), vFar * .4);')}`;
		};
		return m;
	}

	private geo(name: string): BufferGeometry {
		let g = this.geos.get(name);
		if (!g) this.geos.set(name, (g = PIECES[name]()));
		return g;
	}

	private stand(name: string, all: Stand[], shadow = true) {
		if (!all.length) return;
		// Each crowd has its own copy of what differs from one to the next.
		const g = this.geo(name).clone();
		g.setAttribute('far', new InstancedBufferAttribute(new Float32Array(all.map((a) => a.far)), 1));
		const m = new InstancedMesh(g, this.toon, all.length);
		const o = new Object3D();
		const c = new Color();
		all.forEach((a, i) => {
			o.position.set(a.x, a.y, a.z);
			o.rotation.set(0, a.turn, 0);
			o.scale.setScalar(a.s);
			o.updateMatrix();
			m.setMatrixAt(i, o.matrix);
			if (a.color) m.setColorAt(i, c.set(a.color));
		});
		m.castShadow = shadow;
		m.receiveShadow = true;
		m.frustumCulled = false;
		m.userData.tiles = all.map((a) => a.tile);
		this.land.add(m);
	}

	/** Where a hex's middle is, on its top. */
	spot(x: number, y: number): { x: number; y: number; z: number } {
		const c = center(x, y, this.map!.rows);
		return { x: (c.cx - width(this.map!.cols) / 2) / R, y: this.tops.get(`${x},${y}`) ?? 0.18, z: c.cy / R };
	}

	private empty(g: Group) {
		for (const o of [...g.children] as Mesh[]) {
			g.remove(o);
			o.geometry?.dispose();
			const m = o.material as MeshBasicMaterial;
			// Only the names' own: the others are kept.
			if (m.map) {
				m.map.dispose();
				m.dispose();
			}
			if (o instanceof InstancedMesh) o.dispose();
		}
	}

	/** The land as it is known now. `line`: how far south the snow is, in rows from the north. */
	build(map: JourneyMap, season: string, snowRows: number, lands: readonly string[]) {
		this.map = map;
		this.tiles = map.tiles;
		this.empty(this.land);
		this.tops.clear();
		const winter = season === 'neve';
		const look = SEASONS[winter ? 'geada' : season] ?? SEASONS.dourado;
		this.snow.line.value = snowRows * 1.5 + 0.4;
		this.snow.much.value = winter ? 1 : 0.85;
		const mix = (a: string, b: string, k: number) => `#${new Color(a).lerp(new Color(b), k).getHexString()}`;
		const ground: Record<string, string> = { agua: look.water, charco: mix(look.ground, '#8fa07c', 0.55), floresta: mix(look.ground, look.leaves[0], 0.22), encosta: mix(look.ground, '#9aa86c', 0.6), penhasco: mix(look.ground, look.rock, 0.7), neve_funda: '#dfe7ee' };

		// The hexes: one prism, as tall as each ground is high.
		const g = new CylinderGeometry(0.965, 0.985, 1, 6).translate(0, -0.5, 0);
		const prism = paint(g, '#ffffff');
		const [n, q] = [prism.attributes.normal, prism.attributes.color];
		for (let i = 0; i < n.count; i++) if (n.getY(i) < 0.5) q.setXYZ(i, 0.55, 0.42, 0.32);
		prism.setAttribute('far', new InstancedBufferAttribute(new Float32Array(map.tiles.map((t) => (t.near ? 0 : 1) + (t.t === 'agua' ? 2 : 0))), 1));
		const hexes = new InstancedMesh(prism, this.toon, map.tiles.length);
		const o = new Object3D();
		const c = new Color();
		const crowd: Record<string, Stand[]> = { arvore: [], pinheiro: [], capim: [], junco: [], penhasco: [], pedra: [], poca: [] };
		const grounds = new Map(map.tiles.map((t) => [`${t.x},${t.y}`, t.t]));
		const taken = new Set(map.places.filter((p) => !(p.kind === 'grupo' || p.kind === 'pressagio')).map((p) => `${p.x},${p.y}`));
		const roads = new Set<string>();
		map.tiles.forEach((t, i) => {
			const key = `${t.x},${t.y}`;
			const top = (HIGH[t.t] ?? 0.18) + (t.t === 'estrada' || t.t === 'agua' ? 0 : (hash(t.x, t.y) - 0.5) * 0.08);
			this.tops.set(key, top);
			if (t.t === 'estrada') roads.add(key);
			const p = this.spot(t.x, t.y);
			o.position.set(p.x, top, p.z);
			o.scale.set(1, top + 0.7, 1);
			o.updateMatrix();
			hexes.setMatrixAt(i, o.matrix);
			hexes.setColorAt(i, c.set(ground[t.t] ?? look.ground).offsetHSL(0, 0, (hash(t.x, t.y, 1) - 0.5) * 0.045));
			const far = t.near ? 0 : 1;
			// Around the edge: the middle belongs to whoever stands there.
			const busy = taken.has(key);
			const dust = t.near ? 4 : 5;
			// With something standing there, only behind it.
			const ring = (name: string, many: number, r: number, s: number, colors?: string[]) => {
				const from = hash(t.x, t.y, 2) * 6.28;
				for (let k = 0; k < many; k++) {
					const a = (busy ? Math.PI * (1.12 + (0.76 * (k + 0.5)) / many) : from + (k / many) * 6.28) + (hash(t.x, t.y, k + 3) - 0.5) * (busy ? 0.2 : 0.5);
					const d = r * (0.92 + hash(t.x, t.y, k + 9) * 0.16);
					crowd[name].push({ x: p.x + Math.cos(a) * d, y: top, z: p.z + Math.sin(a) * d, s: s * (0.85 + hash(t.x, t.y, k + 5) * 0.3), turn: a * 3, far: dust, tile: t, color: colors?.[Math.floor(hash(t.x, t.y, k + 7) * colors.length)] });
				}
			};
			if (t.t === 'floresta') ring(t.y >= 24 ? 'pinheiro' : 'arvore', busy ? 3 : 4, 0.6, busy ? 0.95 : 1.22, t.y >= 24 ? undefined : look.leaves);
			else if (t.t === 'campo') ring('capim', busy ? 2 : 5, 0.58, 1.6, [look.grass]);
			else if (t.t === 'charco') {
				ring('junco', busy ? 3 : 5, 0.6, 1.3);
				crowd.poca.push({ x: p.x, y: top + 0.008, z: p.z, s: 1.15, turn: 0, far: far + 2, tile: t, color: look.water });
			}
			else if (t.t === 'encosta') ring('pedra', busy ? 2 : 3, 0.52, busy ? 1.3 : 1.7, ['#a4ad78', '#98a56e', look.rock]);
			else if (t.t === 'penhasco') {
				// Lower in front of anywhere somebody may want to see or stand.
				const s = t.y & 1;
				const hides = [[t.x - 1 + s, t.y + 1], [t.x + s, t.y + 1]].some(([x, y]) => taken.has(`${x},${y}`) || !['penhasco', 'agua', undefined].includes(grounds.get(`${x},${y}`)));
				crowd.penhasco.push({ x: p.x, y: top - 0.04, z: p.z, s: (hides ? 0.82 : 1.2) + hash(t.x, t.y, 4) * 0.3, turn: hash(t.x, t.y, 5) * 6, far, tile: t, color: look.rock });
			}
		});
		hexes.castShadow = hexes.receiveShadow = true;
		hexes.frustumCulled = false;
		this.hexes = hexes;
		this.land.add(hexes);
		for (const [name, all] of Object.entries(crowd)) this.stand(name, all, !['capim', 'junco', 'poca'].includes(name));

		const near = new Map(map.tiles.map((t) => [`${t.x},${t.y}`, t.near]));
		const by: Record<string, Stand[]> = {};
		for (const p of map.places) {
			const kind = pieceOf(p);
			if (!PIECES[kind]) continue;
			const s = this.spot(p.x, p.y);
			const size: Record<string, number> = { torre: 1.5, passagem: 1.35, passagem_aberta: 1.35, vila: 1.5, bau: 2, evento: 1.75, marco: 1.7, sitio: 1.75, fogueira: 1.6 };
			(by[kind] ??= []).push({ ...s, tile: p, s: size[kind] ?? 1.5, turn: kind === 'torre' || kind.startsWith('passagem') ? 0 : (hash(p.x, p.y, 6) - 0.5) * 0.5, far: (near.get(`${p.x},${p.y}`) ? 0 : 0.6) + 4 });
		}
		for (const [kind, all] of Object.entries(by)) this.stand(kind, all);

		this.roads(roads);
		this.water(map.tiles);
		this.names(lands);
		this.light(map);
	}

	/** One ribbon through the hexes the road crosses. */
	private roads(roads: Set<string>) {
		const at: Stand[] = [];
		const knots: Stand[] = [];
		for (const key of roads) {
			const [x, y] = key.split(',').map(Number);
			const a = this.spot(x, y);
			knots.push({ ...a, y: a.y + 0.012, s: 1, turn: 0, far: 4 });
			const s = y & 1;
			for (const [nx, ny] of [[x + 1, y], [x - 1 + s, y + 1], [x + s, y + 1]]) {
				if (!roads.has(`${nx},${ny}`)) continue;
				const b = this.spot(nx, ny);
				at.push({ x: (a.x + b.x) / 2, y: a.y + 0.012, z: (a.z + b.z) / 2, s: 1, turn: -Math.atan2(b.z - a.z, b.x - a.x), far: 4 });
			}
		}
		// A darker edge keeps it in sight on sand and on snow.
		this.geos.get('trecho') ?? this.geos.set('trecho', join(paint(new PlaneGeometry(Math.sqrt(3), 0.52).rotateX(-Math.PI / 2), '#b08a5c'), paint(new PlaneGeometry(Math.sqrt(3), 0.4).rotateX(-Math.PI / 2).translate(0, 0.006, 0), '#f2e2b8')));
		this.geos.get('curva') ?? this.geos.set('curva', join(paint(new CircleGeometry(0.26, 14).rotateX(-Math.PI / 2), '#b08a5c'), paint(new CircleGeometry(0.2, 14).rotateX(-Math.PI / 2).translate(0, 0.009, 0), '#f2e2b8')));
		this.stand('trecho', at, false);
		this.stand('curva', knots, false);
	}

	private water(tiles: Tile[]) {
		this.geos.get('onda') ?? this.geos.set('onda', paint(new RingGeometry(0.2, 0.235, 12, 1, 0.5, 1.9).rotateX(-Math.PI / 2), '#ffffff'));
		this.stand('onda', tiles.filter((t) => t.t === 'agua' || t.t === 'charco').flatMap((t) => [0, 1].map((k) => {
			const p = this.spot(t.x, t.y);
			return { x: p.x + (hash(t.x, t.y, k) - 0.5) * 0.8, y: p.y + 0.012, z: p.z + (k - 0.5) * 0.6, s: 1, turn: 0, far: t.near ? 2 : 3 };
		})), false);
	}

	/** The four lands, written on the paper nobody has drawn on yet. */
	private names(lands: readonly string[]) {
		const known = new Set(this.tiles.map((t) => t.y));
		lands.forEach((name, i) => {
			// Where somebody has been, the land itself is there.
			if ([2, 3, 4, 5].some((k) => known.has(i * 8 + k))) return;
			const k = document.createElement('canvas');
			k.width = 1024;
			k.height = 128;
			const g = k.getContext('2d')!;
			g.font = "600 76px 'Cormorant Garamond', Georgia, serif";
			g.fillStyle = '#6f6452';
			g.textAlign = 'center';
			g.textBaseline = 'middle';
			g.fillText(name, 512, 64);
			const map = new CanvasTexture(k);
			map.colorSpace = SRGBColorSpace;
			map.anisotropy = 4;
			const m = new Mesh(new PlaneGeometry(11.2, 1.9).rotateX(-Math.PI / 2), new MeshBasicMaterial({ map, transparent: true, depthWrite: false, fog: false }));
			m.position.set(0, -0.68, center(0, i * 8 + 4, this.map!.rows).cy / R);
			this.land.add(m);
		});
	}

	/** One sun over what is known, and its shadows, drawn once. */
	private light(map: JourneyMap) {
		const zs = map.tiles.map((t) => this.spot(t.x, t.y).z);
		const [a, b] = [Math.min(...zs) - 2, Math.max(...zs) + 2];
		const mid = (a + b) / 2;
		this.sun.position.set(-9, 17, mid + 5);
		this.sun.target.position.set(0, 0, mid);
		const s = this.sun.shadow;
		const c = s.camera;
		[c.left, c.right, c.near, c.far] = [-9.5, 9.5, 1, 60];
		// The light's own up is the map's north, more or less.
		[c.top, c.bottom] = [(b - a) / 2 + 3, -(b - a) / 2 - 3];
		c.up.set(0, 0, -1);
		c.updateProjectionMatrix();
		const tall = Math.min(4096, Math.max(1024, Math.round((b - a) * 90)));
		if (s.mapSize.y !== tall) {
			s.mapSize.set(1024, tall);
			s.map?.dispose();
			s.map = null;
		}
		this.gl.shadowMap.needsUpdate = true;
	}

	/** Where this person can go, the way there, and what is chosen. */
	mark({ reach, way, target, cursor }: Marks) {
		this.empty(this.over);
		const o = new Object3D();
		// The materials are kept: made again at each tap, so would their shaders be.
		const many = (g: BufferGeometry, color: string, opacity: number, at: { x: number; y: number; z: number }[], up: number, front = false) => {
			const key = `${color}${opacity}${front}`;
			let ink = this.inks.get(key);
			if (!ink) this.inks.set(key, (ink = new MeshBasicMaterial({ color, transparent: true, opacity, depthWrite: false, depthTest: !front, fog: false })));
			if (!at.length) return g.dispose();
			const m = new InstancedMesh(g, ink, at.length);
			at.forEach((p, i) => {
				o.position.set(p.x, p.y + up, p.z);
				o.updateMatrix();
				m.setMatrixAt(i, o.matrix);
			});
			m.frustumCulled = false;
			m.renderOrder = front ? 3 : 1;
			this.over.add(m);
		};
		// RingGeometry starts on the x axis: a pointy-top hex starts a twelfth of a turn away.
		const rim = (a: number, b: number) => new RingGeometry(a, b, 6, 1, Math.PI / 6).rotateX(-Math.PI / 2);
		const spots = reach.map((t) => this.spot(t.x, t.y));
		many(rim(0, 0.9), '#fffaf0', 0.24, spots, 0.016);
		many(rim(0.845, 0.915), '#3b3a45', 0.7, spots, 0.03);
		if (way.length > 1) {
			const dots: { x: number; y: number; z: number }[] = [];
			for (let i = 1; i < way.length; i++) {
				const [a, b] = [this.spot(...way[i - 1]), this.spot(...way[i])];
				for (let k = 0; k < 4; k++) {
					const t = (k + 0.5) / 4;
					dots.push({ x: a.x + (b.x - a.x) * t, y: t < 0.5 ? a.y : b.y, z: a.z + (b.z - a.z) * t });
				}
			}
			many(new SphereGeometry(0.135, 10, 8), '#fffaf0', 0.95, dots, 0.07, true);
			many(new SphereGeometry(0.088, 10, 8), '#3b3a45', 1, dots, 0.08, true);
		}
		if (target) {
			many(rim(0, 0.9), '#e07b39', 0.3, [this.spot(target.x, target.y)], 0.03);
			many(rim(0.76, 0.985), '#fffaf0', 0.9, [this.spot(target.x, target.y)], 0.032, true);
			many(rim(0.8, 0.94), '#a8501f', 1, [this.spot(target.x, target.y)], 0.034, true);
		}
		if (cursor) many(rim(0.82, 0.94), '#3b5a7a', 1, [this.spot(cursor.x, cursor.y)], 0.04, true);
	}

	/** How many pixels a hex's side is, for a frame this large: the whole width fits. */
	static scale(w: number, map: JourneyMap) {
		return (Math.min(w, 760) / (width(map.cols) / R)) * 0.86;
	}
	/** How tall the scroll is, so a finger moves the land as far as itself. */
	static length(w: number, map: JourneyMap, h: number) {
		return (h / R) * Maquete.scale(w, map) * Math.sin(TILT);
	}

	/** How far the scroll has to go past the land's two ends, so that its first row and its last
	 *  come to a comfortable place, however tall the frame: a journey starts on the first, with
	 *  little else known, and it isn't seen in a corner. */
	slack(w: number, h: number): { north: number; south: number } {
		const rows = this.map!.rows;
		const unit = Maquete.length(w, this.map!, R);
		/** The line to look at for a row to show at this part of the frame. */
		const line = (z: number, at: number) => {
			let [a, b] = [z - 40, z + 40];
			for (let i = 0; i < 24; i++) {
				const m = (a + b) / 2;
				this.look(w, h, m, 0);
				if (this.seen(0, 0.2, z).y > at) a = m;
				else b = m;
			}
			return (a + b) / 2;
		};
		const south = line(center(0, 0, rows).cy / R, h * 0.7);
		const north = line(center(0, rows - 1, rows).cy / R, h * 0.42);
		return { north: Math.max(0, EYE * h - north * unit), south: Math.max(0, south * unit + (1 - EYE) * h - (height(rows) / R) * unit) };
	}

	/** Looks at a line of the land, `z` from the north, turned a few degrees. */
	look(w: number, h: number, z: number, turn: number) {
		if (this.w !== w || this.h !== h) {
			this.w = w;
			this.h = h;
			this.gl.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
			this.gl.setSize(w, h, false);
		}
		const c = this.cam;
		const far = h / (2 * Math.tan((FOV * Math.PI) / 360) * Maquete.scale(w, this.map!));
		const a = (turn * Math.PI) / 180;
		c.aspect = w / h;
		c.near = far * 0.3;
		c.far = far * 2.6;
		// The line it looks at isn't the middle of the screen.
		c.setViewOffset(w, h, 0, -(EYE - 0.5) * h, w, h);
		c.position.set(Math.sin(a) * Math.cos(TILT) * far, 0.2 + Math.sin(TILT) * far, z + Math.cos(a) * Math.cos(TILT) * far);
		c.lookAt(0, 0.2, z);
		c.updateMatrixWorld();
		const fog = this.scene.fog as Fog;
		fog.near = far * 1.12;
		fog.far = far * 1.75;
	}

	/** Where something shows, in pixels of the frame. */
	seen(x: number, y: number, z: number): { x: number; y: number } {
		this.at.set(x, y, z).project(this.cam);
		return { x: ((this.at.x + 1) * this.w) / 2, y: ((1 - this.at.y) * this.h) / 2 };
	}

	/** The hex under a finger. */
	hit(px: number, py: number): { x: number; y: number } | null {
		if (!this.hexes) return null;
		const r = new Raycaster();
		r.setFromCamera(new Vector2((px / this.w) * 2 - 1, 1 - (py / this.h) * 2), this.cam);
		// Whatever stands on a hex is part of it: a tap on a roof is a tap on the village.
		const all = this.land.children.filter((o) => o === this.hexes || o.userData.tiles?.[0]);
		const on = r.intersectObjects(all, false)[0];
		if (on?.instanceId === undefined) return null;
		const t = on.object === this.hexes ? this.tiles[on.instanceId] : on.object.userData.tiles[on.instanceId];
		return t ? { x: t.x, y: t.y } : null;
	}

	draw() {
		this.gl.render(this.scene, this.cam);
	}

	free() {
		this.empty(this.land);
		this.empty(this.over);
		for (const g of this.geos.values()) g.dispose();
		this.toon.dispose();
		this.steps.dispose();
		for (const m of this.inks.values()) m.dispose();
		this.sun.shadow.map?.dispose();
		this.gl.dispose();
		this.gl.forceContextLoss();
	}
}
