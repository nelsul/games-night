// The 3D board's solid pieces, built from code: low-poly boxes, roofs and cylinders with
// colors in their vertices, merged so a whole landmark or building is one draw call.
// Sizes follow the CSS board's boxes (board/Landmarks.svelte, board/Building.svelte).
import {
	BoxGeometry,
	BufferAttribute,
	BufferGeometry,
	Color,
	ConeGeometry,
	CylinderGeometry,
	ExtrudeGeometry,
	Matrix4,
	Quaternion,
	Shape,
	SphereGeometry,
	Vector3
} from 'three';
import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js';

const col = new Color();

/** Collects pieces in one coordinate system (x right, y down the board, z up, like the
 * CSS boxes) and merges them into one geometry for three's y-up world. */
export class Kit {
	parts: BufferGeometry[] = [];
	frame = new Matrix4();

	/** Moves later pieces: to (x, y) and turned deg clockwise, as a CSS group. */
	at(x: number, y: number, deg = 0) {
		this.frame = new Matrix4().makeTranslation(x, 0, y).multiply(new Matrix4().makeRotationY((-deg * Math.PI) / 180));
		return this;
	}

	add(g: BufferGeometry, m: Matrix4, colors: (face: number) => string) {
		const geo = g.index ? g.toNonIndexed() : g;
		geo.applyMatrix4(new Matrix4().multiplyMatrices(this.frame, m));
		geo.deleteAttribute('uv');
		const n = geo.attributes.position.count;
		const c = new Float32Array(n * 3);
		for (let v = 0; v < n; v++) {
			col.set(colors(Math.floor(v / 3)));
			c.set([col.r, col.g, col.b], v * 3);
		}
		geo.setAttribute('color', new BufferAttribute(c, 3));
		this.parts.push(geo);
	}

	/** A box like the CSS one: footprint from (x, y), w × d, h tall, lifted z. Its top
	 * can differ from its walls; shade darkens walls a little, as CSS faked light. */
	box(x: number, y: number, w: number, d: number, h: number, wall: string, top = wall, z = 0) {
		const m = new Matrix4().makeTranslation(x + w / 2, z + h / 2, y + d / 2);
		// BoxGeometry's faces: +x, -x, +y, -y, +z, -z, two triangles each.
		this.add(new BoxGeometry(w, h, d), m, (t) => (Math.floor(t / 2) === 2 ? top : wall));
	}

	/** A pitched roof over a w × d footprint, ridge along x, gable tall. */
	gable(x: number, y: number, w: number, d: number, gable: number, color: string, z: number) {
		const s = new Shape();
		s.moveTo(-d / 2 - 2, 0);
		s.lineTo(d / 2 + 2, 0);
		s.lineTo(0, gable);
		s.closePath();
		const g = new ExtrudeGeometry(s, { depth: w + 4, bevelEnabled: false });
		// The triangle stands in x–y; turn it so its depth runs along x.
		const m = new Matrix4().makeTranslation(x - 2, z, y + d / 2).multiply(new Matrix4().makeRotationY(Math.PI / 2));
		this.add(g, m, () => color);
	}

	cylinder(x: number, y: number, r: number, h: number, color: string, z = 0, top = r, sides = 8) {
		const m = new Matrix4().makeTranslation(x, z + h / 2, y);
		this.add(new CylinderGeometry(top, r, h, sides), m, () => color);
	}

	/** A squashed ball: a tree crown. */
	crown(x: number, y: number, r: number, squash: number, color: string, z: number) {
		const m = new Matrix4().makeTranslation(x, z, y).multiply(new Matrix4().makeScale(1, squash, 1));
		this.add(new SphereGeometry(r, 9, 6), m, () => color);
	}

	/** A thin beam from a to b ([x, y, z] in CSS terms). */
	beam(a: number[], b: number[], t: number, color: string) {
		const A = new Vector3(a[0], a[2], a[1]);
		const B = new Vector3(b[0], b[2], b[1]);
		const len = A.distanceTo(B);
		const q = new Quaternion().setFromUnitVectors(new Vector3(0, 1, 0), B.clone().sub(A).normalize());
		const m = new Matrix4().compose(A.clone().add(B).multiplyScalar(0.5), q, new Vector3(1, 1, 1));
		this.add(new BoxGeometry(t, len, t), m, () => color);
	}

	/** The Teatro Amazonas' dome: tiles in yellow, green and blue. */
	dome(x: number, y: number, r: number, z: number, tall: number) {
		const g = new SphereGeometry(r, 18, 6, 0, Math.PI * 2, 0, Math.PI / 2);
		const m = new Matrix4().makeTranslation(x, z, y).multiply(new Matrix4().makeScale(1, tall / r, 1));
		const tiles = ['#f2c230', '#2f9e5a', '#3a6ff0'];
		this.add(g, m, (t) => tiles[Math.floor(t / 2) % 3]);
	}

	/** An açaí palm's fronds: thin cones fanned out from the top. */
	fronds(x: number, y: number, z: number, color: string) {
		for (let k = 0; k < 6; k++) {
			const a = (k / 6) * Math.PI * 2;
			const m = new Matrix4()
				.makeTranslation(x, z, y)
				.multiply(new Matrix4().makeRotationY(a))
				.multiply(new Matrix4().makeRotationZ(-1.05))
				.multiply(new Matrix4().makeTranslation(0, 11, 0));
			this.add(new ConeGeometry(2.6, 22, 4), m, () => color);
		}
	}

	build() {
		const g = mergeGeometries(this.parts) ?? new BufferGeometry();
		for (const p of this.parts) p.dispose();
		this.parts = [];
		g.computeBoundingSphere();
		return g;
	}
}

// ---------- the landmarks on the map (map units, 744 × 744) ----------

export const TREES: [number, number, 'acai' | 'samauma'][] = [
	[360, 70, 'acai'],
	[700, 120, 'samauma'],
	[430, 220, 'acai'],
	[40, 300, 'samauma'],
	[120, 262, 'acai'],
	[330, 440, 'samauma'],
	[40, 470, 'acai'],
	[700, 250, 'acai'],
	[250, 470, 'samauma'],
	[410, 40, 'samauma']
];

/** Ponte Rio Negro: from one bank to the other. */
const A = [112, 118];
const B = [196, 300];
export const BRIDGE = {
	x: (A[0] + B[0]) / 2,
	y: (A[1] + B[1]) / 2,
	len: Math.hypot(B[0] - A[0], B[1] - A[1]) + 20,
	deg: (Math.atan2(B[1] - A[1], B[0] - A[0]) * 180) / Math.PI
};

/** What stands on land: the Teatro Amazonas, the bridge and the trees. */
export function landmarks() {
	const k = new Kit();
	// Teatro Amazonas on its square.
	k.at(560, 150);
	k.box(-86, -36, 172, 84, 4, '#cfc4ae', '#e8e0cf');
	k.box(-80, -30, 160, 58, 30, '#ee9fb2', '#e3879d', 4);
	for (const [wx, wy] of [
		[-70, 28],
		[-50, 28],
		[34, 28],
		[54, 28]
	])
		k.box(wx, wy, 10, 0.8, 14, '#6a3d4c', '#6a3d4c', 10);
	k.box(-34, -36, 68, 64, 44, '#f6bccb', '#eaa3b5', 4);
	for (const cx of [-26, -10, 6, 22]) k.box(cx, 40, 5, 5, 30, '#ffffff', '#ffffff', 4);
	k.box(-30, 26, 60, 22, 5, '#f6bccb', '#eaa3b5', 34);
	k.gable(-30, 26, 60, 22, 9, '#f6bccb', 39);
	k.box(-4, 27.6, 8, 0.8, 14, '#6a3d2b', '#6a3d2b', 4);
	k.box(-20, -24, 40, 40, 12, '#efe3c8', '#efe3c8', 48);
	k.dome(0, -4, 22, 60, 28);
	k.box(-4, -8, 8, 8, 9, '#efe3c8', '#f2c230', 86);
	// Ponte Rio Negro: piers, the deck, the pylon and its fan of cables.
	k.at(BRIDGE.x, BRIDGE.y, BRIDGE.deg);
	const half = BRIDGE.len / 2;
	for (let x = -half + 14; x < half - 8; x += 34) k.box(x - 3, -4, 6, 8, 22, '#bfb8a8');
	k.box(-half, -6, BRIDGE.len, 12, 3, '#cfc8b8', '#8a8478', 22);
	k.box(-4, -4, 8, 8, 72, '#e8e1d2');
	for (const side of [-1, 1])
		for (let n = 1; n <= 4; n++) k.beam([0, 0, 70 - n * 5], [side * (half - 8) * (n / 4.4), 0, 25], 0.9, '#f4efe6');
	// Trees.
	for (const [x, y, kind] of TREES) {
		k.at(x, y);
		if (kind === 'samauma') {
			k.cylinder(0, 0, 3.4, 50, '#6b4a2f', 0, 2.4, 6);
			k.crown(0, 0, 28, 0.42, '#2b6e45', 52);
			k.crown(-6, -4, 16, 0.5, '#3a8a55', 60);
		} else {
			k.cylinder(0, 0, 1.6, 52, '#7a6a4a', 0, 1.2, 5);
			k.fronds(0, 0, 52, '#2f7a4b');
			k.crown(1.5, 3, 3.5, 1, '#4a2a4a', 47);
		}
	}
	return k.build();
}

/** What floats: the recreio on the Negro and the ferry on the Solimões. They rise and
 * fall with the river. */
export function boats() {
	const k = new Kit();
	k.at(300, 292, 27);
	k.box(-46, -14, 92, 28, 10, '#f4efe6', '#c9bfa8');
	k.box(-46, -14.4, 92, 0.6, 3, '#3a6ff0', '#3a6ff0', 4);
	k.box(-36, -11, 68, 22, 12, '#f4efe6', '#e23d3d', 10);
	for (let x = -32; x < 28; x += 8) k.box(x, -11.6, 4, 0.8, 5, ['#f2c230', '#3fbf6f', '#ff8a5c'][Math.abs(x / 8) % 3], '#f2c230', 14);
	k.box(-22, -8, 40, 16, 10, '#f4efe6', '#e23d3d', 22);
	k.box(-18, -8.6, 32, 0.8, 4, '#2c4a5a', '#2c4a5a', 26);
	k.at(330, 524, -9);
	k.box(-54, -18, 108, 36, 6, '#5d6f78', '#7c8d95');
	for (const [x, c] of [
		[-46, '#e23d3d'],
		[-10, '#3a6ff0']
	] as const) {
		k.box(x, -8, 24, 14, 14, c, c, 6);
		k.box(x + 24, -7, 9, 12, 10, '#efe3c8', '#c9c0ae', 6);
	}
	k.box(32, -10, 16, 20, 18, '#f4efe6', '#f4efe6', 6);
	k.box(32, 9.6, 16, 0.8, 5, '#2c4a5a', '#2c4a5a', 16);
	return k.build();
}

/** Where shadows fall on the map, as [x, y, w, h] ellipses. */
export const MAP_SHADOWS: number[][] = [
	[560, 156, 210, 110],
	...TREES.map(([x, y, kind]) => (kind === 'samauma' ? [x + 4, y + 2, 66, 36] : [x + 2, y + 1, 28, 16]))
];

// ---------- constructions ----------

/** A construction by level, standing on (0, 0) of its footprint (board px): a wooden
 * puxadinho, a house, a two-floor sobrado, a tower with a water tank. Its roof takes
 * the owner's color; by the river it stands on stilts. As board/Building.svelte. */
export function building(level: number, color: string, river: boolean) {
	const k = new Kit();
	const z = river ? 10 : 0;
	const specs = [null, { w: 26, d: 22, h: 15 }, { w: 30, d: 26, h: 20 }, { w: 32, d: 28, h: 38 }, { w: 34, d: 34, h: 92 }];
	const { w, d, h } = specs[level]!;
	if (river) for (const [sx, sy] of [[1, 1], [w - 4, 1], [1, d - 4], [w - 4, d - 4]]) k.box(sx, sy, 3, 3, z, '#5a3a22');
	const glass = '#2c4a5a';
	if (level === 1) {
		k.box(0, 0, w, d, h, '#c9a27a', '#c9a27a', z);
		k.box(9, d, 8, 0.6, 11, '#3b2a1c', '#3b2a1c', z);
		// A tin roof, a little tilted.
		k.add(new BoxGeometry(w + 6, 1.4, d + 6), new Matrix4().makeTranslation(w / 2, z + h + 1.5, d / 2).multiply(new Matrix4().makeRotationX(0.2)), () => color);
	} else if (level === 2) {
		k.box(0, 0, w, d, h, '#f1e3c8', '#f1e3c8', z);
		k.gable(0, 0, w, d, 13, color, z + h);
		k.box(6, d, 7, 0.6, 13, '#3b2a1c', '#3b2a1c', z);
		k.box(17, d, 8, 0.6, 7, glass, glass, z + 6);
	} else if (level === 3) {
		k.box(0, 0, w, d, h, '#f4c9c9', '#f4c9c9', z);
		k.gable(0, 0, w, d, 12, color, z + h);
		k.box(12, d, 8, 0.6, 13, '#3b2a1c', '#3b2a1c', z);
		for (const [x, y] of [[4, 22], [20, 22], [21, 5]]) k.box(x, d, 8, 0.6, 10, glass, glass, z + y);
	} else {
		k.box(0, 0, w, d, h, '#dfe6e8', color, z);
		// Glass bands around every floor.
		for (let y = 8; y < h - 6; y += 11) k.box(-0.4, -0.4, w + 0.8, d + 0.8, 5, glass, glass, z + y);
		k.box(6, 6, 12, 12, 9, '#3a8fd0', '#5fb4e8', z + h);
	}
	return k.build();
}

/** A construction's footprint (w, d) by level, as geometry.ts places it. */
export const FOOT = [
	[0, 0],
	[26, 22],
	[30, 26],
	[32, 28],
	[34, 34]
];

/** A coin: a short gold cylinder. */
export function coin() {
	const k = new Kit();
	k.cylinder(0, 0, 11, 3.2, '#f2c230', -1.6, 11, 16);
	return k.build();
}
