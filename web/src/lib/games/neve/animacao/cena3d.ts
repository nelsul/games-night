// The scene of a fight in 3D, made of the same paintings. The picture behind is cast from where
// it was painted onto a ground and a backdrop, and the figures stand on that ground, so the
// camera can go around a little. Everything is still said in pixels of the stage, as on the flat
// canvas (malha.ts): with the camera at rest, both draw the very same picture.
//
// The lens: a point (X, Y, Z), with the eye one unit over the ground, shows at
// (cx + F·X/Z, hy + F·(1 − Y)/Z). So a foot at height y of the canvas is F/(y − hy) away.
import { DOBRA, Malha, NAMES, RETO, type Dobra, type Pe, type Pintura, type Recorte } from './malha';

const LENTE = `
uniform vec2 res;
uniform vec3 lens;              // F, cx, hy
uniform mat4 view;
float longe(float y) { return lens.x / max(y - lens.z, 1.); }
vec4 tela(vec3 P) {
	vec3 v = (view * vec4(P, 1.)).xyz;
	vec2 s = vec2(lens.y * v.z + lens.x * v.x, lens.z * v.z + lens.x * (1. - v.y));
	return vec4(s.x * 2. / res.x - v.z, v.z - s.y * 2. / res.y, 1.02 * v.z - .404, v.z);
}`;
const VERT = `#version 300 es
in vec2 q;
out vec2 uv;
out vec3 base;                  // where the first camera saw it, times how far; of a shadow, where in its picture and how high
out vec3 world;
out float side;
uniform int kind;               // 0 a figure, 1 its shadow, 2 the scene, 3 a mark on the ground
uniform vec2 foot;
uniform vec4 area;              // the scene's piece: left, top, right, bottom, in the first camera's pixels
uniform vec2 turn;              // which way a figure faces (cos, sin)
uniform vec4 sun;               // where shadows fall, per unit of height (of a body, how much of its volume shows); how thick bodies are; wall
uniform sampler2D relief;
${DOBRA}
${LENTE}
void main() {
	uv = q;
	side = 0.;
	if (kind == 2) {
		vec2 s = mix(area.xy, area.zw, q);
		float Z = sun.w > .5 ? longe(area.w) : longe(s.y);
		world = vec3((s.x - lens.y) * Z / lens.x, 1. - (s.y - lens.z) * Z / lens.x, Z);
		base = vec3(s * Z, Z);
	} else if (kind == 3) {
		float Z = longe(foot.y);
		vec2 d = (q * 2. - 1.) * box.zw * Z / lens.x;
		world = vec3((foot.x - lens.y) * Z / lens.x + d.x, 0., Z - d.y);
		base = vec3(0.);
	} else {
		vec2 p = dobra(q, uv);
		float Z = longe(foot.y);
		float k = Z / lens.x;
		float X = (foot.x - lens.y) * k;
		float d = (p.x - foot.x) * k;
		float up = (foot.y - p.y) * k;
		base = vec3(q, up / (box.w * k));
		if (kind == 1) world = vec3(X + d + up * sun.x, 0., Z + max(up, 0.) * sun.y);
		else {
			float thick = sun.z > 0. ? texture(relief, uv).r * sun.z * box.w * k : 0.;
			world = vec3(X + d * turn.x + thick * turn.y, up, Z + d * turn.y - thick * turn.x);
			side = way.y > .5 ? -1. : 1.;
		}
	}
	gl_Position = tela(world);
}`;
const FRAG = `#version 300 es
precision highp float;
in vec2 uv;
in vec3 base;
in vec3 world;
in float side;
out vec4 o;
uniform highp int kind;
uniform vec4 sun;
uniform vec2 turn;
uniform sampler2D tex, relief;
uniform vec4 pic;               // the picture behind: left, top and side of its square, and how much paper is over it
uniform vec3 look;              // flash, alpha, gray
uniform vec3 tint;
uniform vec3 day;               // the light of the hour
uniform vec3 lamp[2], glow[2];  // the lights in the scene, and their colors: a fire, and what flies
uniform vec2 grain;             // a step in the relief
const vec3 PAPER = vec3(.957, .929, .878);
/** What a lamp adds to a color: less the brighter it already is, so that daylight never burns to white. */
vec3 raia(vec3 base, vec3 plus) { return base + plus * (1. - .88 * smoothstep(.42, .95, max(base.r, max(base.g, base.b)))); }
vec3 lit(int i, float facing) { vec3 d = lamp[i] - world; return glow[i] * facing / (1. + dot(d, d) * 5.); }
void main() {
	if (kind == 2) {
		vec2 u = (base.xy / base.z - pic.xy) / pic.z;
		u.x = 1. - abs(mod(u.x, 2.) - 1.);
		u.y = 1. - abs(mod(u.y, 2.) - 1.);
		vec3 c = mix(texture(tex, u).rgb, PAPER, pic.w);
		o = vec4(raia(c * day, c * (lit(0, 1.) + lit(1, 1.)) * (sun.w > .5 ? .22 : 1.)), 1.);
	} else if (kind == 3) {
		vec2 d = uv * 2. - 1.;
		float r = length(d);
		if (look.x < .5) o = vec4(tint, 1.) * look.y * smoothstep(1., .25, r);
		else {
			float w = fwidth(r);
			// A pale casing around the line, so that it reads on a warm ground and at night.
			float line = 1. - look.z * .3;
			float edge = smoothstep(1., 1. - w, r);
			float pale = smoothstep(1. - look.z * 1.5 - w, 1. - look.z * 1.5, r) * edge;
			float ring = smoothstep(line - look.z - w, line - look.z, r) * smoothstep(line + w, line, r);
			if (look.x > 1.5) ring *= smoothstep(-.12, .12, sin(atan(d.y, d.x) * 11.));
			vec3 c = mix(mix(look.x > 1.5 ? vec3(.86, .42, .36) : vec3(.95, .76, .31), vec3(1., .97, .88), pale), tint, ring);
			float a = max(max(ring, pale * .85), .34 * edge) * look.y;
			o = vec4(c * a, a);
		}
	} else if (kind == 1) {
		// Softer the higher what casts it, and never cut by the edge of its picture.
		vec2 rim = smoothstep(vec2(0.), vec2(.09), base.xy) * smoothstep(vec2(1.), vec2(.91), base.xy);
		float a = texture(tex, uv, 2.2).a * look.y * rim.x * mix(rim.y, 1., step(.5, base.y)) * (1. - .7 * clamp(base.z, 0., 1.));
		o = vec4(vec3(.17, .13, .2) * a, a);
	} else {
		vec4 c = texture(tex, uv);
		c.rgb = mix(c.rgb, vec3(dot(c.rgb, vec3(.3, .59, .11))), look.z) * tint;
		// Nobody is as dark as the place: they are what the game is about.
		vec3 light = mix(day, vec3(1.), .16);
		vec2 facing = vec2(.8);
		if (sun.z > 0.) {
			// The body's round, from how its thickness changes; the sun is up on the left.
			float a = texture(relief, uv - vec2(grain.x, 0.)).r - texture(relief, uv + vec2(grain.x, 0.)).r;
			float b = texture(relief, uv - vec2(0., grain.y)).r - texture(relief, uv + vec2(0., grain.y)).r;
			vec3 n = normalize(vec3(a * side, -b, .15));
			n = vec3(n.x * turn.x + n.z * turn.y, n.y, -n.z * turn.x + n.x * turn.y);
			float s = smoothstep(-.42, .5, dot(n, normalize(vec3(-.62, .5, -.6))));
			light *= mix(vec3(1.), mix(vec3(.72, .74, .87), vec3(1.10, 1.07, 1.02), s), sun.x);
			facing = mix(facing, vec2(smoothstep(-.35, .8, dot(n, normalize(lamp[0] - world))), smoothstep(-.35, .8, dot(n, normalize(lamp[1] - world)))) * 1.3 + .12, sun.x);
		}
		vec3 full = c.rgb / max(c.a, .004);
		c.rgb = raia(full * light, full * (lit(0, facing.x) + lit(1, facing.y))) * c.a;
		o = vec4(mix(c.rgb, vec3(1., .88, .66) * c.a, look.x), c.a) * look.y;
	}
}`;

/** Where the camera is, from its place: degrees around and up, how much closer, and aside. */
export interface Camera {
	az: number;
	el: number;
	/** 0 is its place; 0.2 is a fifth of the way in. */
	near: number;
	/** Sideways and up, in pixels of the stage. */
	x: number;
	y: number;
}
export const PARADA: Camera = { az: 0, el: 0, near: 0, x: 0, y: 0 };

/** A light in the scene: where it is, over which ground, its color and how strong. */
export interface Luz {
	x: number;
	y: number;
	foot: Pe;
	color: [number, number, number];
	k: number;
}

/** The stage inside the canvas, and the picture behind it. */
export interface Lugares {
	left: number;
	top: number;
	width: number;
	height: number;
	/** Where the painted ground ends, as a part of the picture's height. */
	end: number;
	/** The feet of whoever stands furthest back. */
	back: number;
}

/** Only people and creatures have a body. */
const BODIES = /\/(poses|figuras)\//;
const SMALL = 6;
type M4 = Float32Array;

export class Cena3D extends Malha {
	protected sharp = 2;
	private F = 1;
	private cx = 0;
	private hy = 0;
	private view: M4 = new Float32Array(16);
	private cam = PARADA;
	private wall = 0;
	/** How thick bodies are, in parts of their picture's height; 0 for flat ones. */
	private thick: number;

	constructor(canvas: HTMLCanvasElement, volume: boolean) {
		super(canvas, {
			vert: VERT,
			frag: FRAG,
			names: [...NAMES, 'kind', 'foot', 'area', 'turn', 'sun', 'relief', 'lens', 'view', 'pic', 'day', 'lamp', 'glow', 'grain'],
			// A plain grid for the place and what is flat, and a fine one for bodies with volume.
			grids: volume ? [[14, 20], [40, 50]] : [[14, 20]]
		});
		this.thick = volume ? 0.2 : 0;
		this.gl.uniform1i(this.at.relief, 1);
	}

	private line: Promise<unknown> = Promise.resolve();
	/** What each picture's thickness is read from, one at a time and with a breath in between: it is
	 *  work for the page itself. */
	protected extra(img: HTMLImageElement, p: Pintura) {
		if (!this.thick || !BODIES.test(img.src)) return;
		this.line = this.line.then(() => new Promise<void>((done) => setTimeout(() => {
			if (!this.gl.isContextLost()) (p.relevo = this.relief(img)), (p.desde = performance.now() / 1000);
			done();
		}, 24)));
	}

	/** The silhouettes as cushions: the height of a skin held at the edge of the drawing and blown up. */
	private relief(img: HTMLImageElement): WebGLTexture {
		const [w, h] = [Math.ceil(img.naturalWidth / SMALL), Math.ceil(img.naturalHeight / SMALL)];
		const c = document.createElement('canvas');
		c.width = w;
		c.height = h;
		const g = c.getContext('2d', { willReadFrequently: true })!;
		g.drawImage(img, 0, 0, w, h);
		const d = g.getImageData(0, 0, w, h).data;
		const inside: number[][] = [[], []];
		for (let y = 1; y < h - 1; y++) for (let x = 1; x < w - 1; x++) if (d[(y * w + x) * 4 + 3] > 120) inside[(x + y) & 1].push(y * w + x);
		const u = new Float32Array(w * h);
		for (let n = 0; n < 90; n++) for (const half of inside) for (const i of half) u[i] += 1.75 * ((u[i - 1] + u[i + 1] + u[i - w] + u[i + w] + 1) / 4 - u[i]);
		// As thick as a tenth of a body is wide there, more or less, with a round edge.
		const top = h * 0.95;
		const out = new Uint8Array(w * h);
		for (const half of inside) for (const i of half) out[i] = Math.min(255, (Math.sqrt(Math.max(0, u[i])) * 5.2 * 255) / top);
		const gl = this.gl;
		const tex = gl.createTexture()!;
		gl.bindTexture(gl.TEXTURE_2D, tex);
		gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
		gl.texImage2D(gl.TEXTURE_2D, 0, gl.R8, w, h, 0, gl.RED, gl.UNSIGNED_BYTE, out);
		gl.pixelStorei(gl.UNPACK_ALIGNMENT, 4);
		for (const [k, v] of [
			[gl.TEXTURE_MIN_FILTER, gl.LINEAR],
			[gl.TEXTURE_MAG_FILTER, gl.LINEAR],
			[gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE],
			[gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE]
		])
			gl.texParameteri(gl.TEXTURE_2D, k, v);
		return tex;
	}

	/** The camera for this frame, and the light: how the hour colors everything, and one lamp. */
	look(s: Lugares, cam: Camera, day: [number, number, number], lamps: (Luz | null)[]) {
		const { gl, at } = this;
		const [w, h] = [this.w, this.h];
		this.F = 1.45 * Math.max(s.width, s.height * 0.9);
		this.cx = s.left + s.width / 2;
		// The eye's height is where people at the back (a third up the stage) are as much smaller
		// as the stage already makes them.
		this.hy = s.top - s.height * 0.12;
		this.cam = cam;
		const side = Math.max(w, h);
		this.wall = Math.min((h - side) / 2 + side * s.end, s.back - 3);
		// Around the middle of the ground they stand on.
		const Zp = this.F / (s.top + s.height * 0.84 - this.hy);
		const [a, e] = [(cam.az * Math.PI) / 180, (-cam.el * Math.PI) / 180];
		const [ca, sa, ce, se] = [Math.cos(a), Math.sin(a), Math.cos(e), Math.sin(e)];
		// Turned around (0, 0, Zp), tilted, then closer. Columns first.
		const k = Zp / this.F;
		const [tx, ty, tz] = [-cam.x * k, cam.y * k, Zp * (1 - cam.near)];
		this.view.set([ca, se * sa, -ce * sa, 0, 0, ce, se, 0, sa, -se * ca, ce * ca, 0, -sa * Zp + tx, se * ca * Zp + ty, -ce * ca * Zp + tz, 1]);
		gl.uniformMatrix4fv(at.view, false, this.view);
		gl.uniform3f(at.lens, this.F, this.cx, this.hy);
		gl.uniform2f(at.res, w, h);
		gl.uniform4f(at.pic, (w - side) / 2, (h - side) / 2, side, 0.2);
		gl.uniform3f(at.day, ...day);
		const [where, color] = [new Float32Array(6), new Float32Array(6)];
		lamps.forEach((l, i) => {
			if (!l || l.k <= 0) return;
			const [x, y, z] = this.point(l.foot, l.foot.y - l.y);
			where.set([x, y, z - 0.12], i * 3);
			color.set(l.color.map((c) => c * l.k), i * 3);
		});
		gl.uniform3fv(at.lamp, where);
		gl.uniform3fv(at.glow, color);
	}

	/** The end of the painted ground, in pixels of the canvas. */
	get end(): number {
		return this.wall;
	}

	private point(foot: Pe, up: number): [number, number, number] {
		const Z = this.F / Math.max(foot.y - this.hy, 1);
		return [((foot.x - this.cx) * Z) / this.F, (up * Z) / this.F, Z];
	}

	/** Where something over the ground shows with the camera as it is, and how much larger. */
	seen(foot: Pe, up = 0): { x: number; y: number; k: number } {
		const [X, Y, Z] = this.point(foot, up);
		const m = this.view;
		const [x, y, z] = [0, 1, 2].map((i) => m[i] * X + m[4 + i] * Y + m[8 + i] * Z + m[12 + i]);
		return { x: this.cx + (this.F * x) / z, y: this.hy + (this.F * (1 - y)) / z, k: Z / z };
	}

	/** The picture of a place, made as large as it will show (`side`, in the page's pixels) before the
	 *  graphics card has it: less than half the memory, and nothing left for the card to shrink. */
	async loadPlace(src: string, side: number): Promise<Pintura> {
		const img = new Image();
		img.src = src;
		await img.decode();
		const c = document.createElement('canvas');
		c.width = c.height = Math.min(img.naturalWidth, Math.max(900, Math.ceil(side * Math.min(window.devicePixelRatio || 1, this.sharp) * 1.1)));
		const g = c.getContext('2d')!;
		g.imageSmoothingQuality = 'high';
		g.drawImage(img, 0, 0, c.width, c.height);
		const tex = this.texture(c, true);
		c.width = c.height = 0;
		return { tex, base: 1, top: 0, mid: 0.5, colors: [] };
	}

	/** The painted place: its ground, and what stands at the end of it. */
	scenery(p: Pintura) {
		const { gl, at, w, h } = this;
		gl.uniform1i(at.kind, 2);
		gl.bindTexture(gl.TEXTURE_2D, p.tex);
		for (const wall of [1, 0]) {
			gl.uniform4f(at.sun, 0, 0, 0, wall);
			if (wall) gl.uniform4f(at.area, -w * 1.6, -h * 1.2, w * 2.6, this.wall);
			else gl.uniform4f(at.area, -w * 1.6, h * 1.9, w * 2.6, this.wall);
			this.grid();
		}
	}

	/** A dark patch under somebody (`ring` 0), or the ring that marks them: 1 whole, 2 dashed. */
	mark(foot: Pe, rx: number, color: [number, number, number], alpha: number, ring: 0 | 1 | 2 = 0) {
		const { gl, at } = this;
		gl.uniform1i(at.kind, 3);
		gl.uniform2f(at.foot, foot.x, foot.y);
		gl.uniform4f(at.box, 0, 0, rx, rx * 0.62);
		// A line as thick as on the cards, whatever its size.
		gl.uniform3f(at.look, ring, alpha, Math.min(0.3, (ring === 2 ? 5.5 : 4.2) / rx));
		gl.uniform3f(at.tint, ...color);
		this.grid();
	}

	/** Somebody's shadow, cast on the ground by the same painting. `long`, how low the sun is. */
	shadow(p: Pintura, x: number, y: number, w: number, h: number, b: Dobra, t: number, piece: Recorte | undefined, foot: Pe, long: number, fire?: Pe | null) {
		const { gl, at } = this;
		this.bend(p, x, y, w, h, b, t, piece);
		gl.uniform1i(at.kind, 1);
		gl.uniform2f(at.foot, foot.x, foot.y);
		// Away from the sun, or from the fire.
		let [sx, sz] = [0.62 * long, 0.42 * long];
		if (fire) {
			const [a, b] = [this.point(foot, 0), this.point(fire, 0)];
			const [dx, dz] = [a[0] - b[0], a[2] - b[2]];
			const far = Math.hypot(dx, dz) || 1;
			[sx, sz] = [(dx / far) * 0.6, (dz / far) * 0.6];
		}
		gl.uniform4f(at.sun, sx, sz, 0, 0);
		gl.uniform3f(at.look, 0, 0.34 * b.alpha, 0);
		this.grid();
	}

	draw(p: Pintura, x: number, y: number, w: number, h: number, b: Dobra, t: number, piece?: Recorte, foot: Pe = { x: x + w / 2, y: y + h }) {
		const { gl, at } = this;
		this.bend(p, x, y, w, h, b, t, piece);
		const round = p.relevo && this.thick;
		// It is ready after the picture is: it swells up, instead of showing at once.
		const full = round ? Math.min(1, Math.max(0, (performance.now() / 1000 - (p.desde ?? 0)) / 0.35)) : 0;
		// Flat ones always face the camera; the round ones turn away from it a little.
		const yaw = (-this.cam.az * (round ? 0.55 : 1) * Math.PI) / 180;
		gl.uniform1i(at.kind, 0);
		gl.uniform2f(at.foot, foot.x, foot.y);
		gl.uniform2f(at.turn, Math.cos(yaw), Math.sin(-yaw));
		gl.uniform4f(at.sun, full, 0, round ? this.thick * full : 0, 0);
		if (round) {
			gl.activeTexture(gl.TEXTURE1);
			gl.bindTexture(gl.TEXTURE_2D, p.relevo!);
			gl.activeTexture(gl.TEXTURE0);
			const cut = piece?.uv ?? [0, 0, 1, 1];
			gl.uniform2f(at.grain, (cut[2] * 5) / Math.max(w, 1), (cut[3] * 5) / Math.max(h, 1));
		}
		this.grid(round ? 1 : 0);
	}

	/** A small painting standing on the ground: a tuft of grass, a fire. */
	stand(p: Pintura, foot: Pe, size: number, tint: [number, number, number] = [1, 1, 1], sway = 0, t = 0) {
		const h = size;
		this.draw(p, foot.x - h * p.mid, foot.y - h * p.base, h, h, { ...RETO, tint, wind: sway }, t, undefined, foot);
	}
}
