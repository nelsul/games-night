// Draws painted figures on a canvas as a grid of triangles each, so that one still picture can
// breathe, lean, sway and squash: the vertex shader bends the grid. Raw WebGL2, no library.

/** A picture ready to be drawn, and what was read from it. */
export interface Pintura {
	tex: WebGLTexture;
	/** Where the figure is inside its picture, as parts of it: its feet, its head's top, its middle. */
	base: number;
	top: number;
	mid: number;
	/** A few of its own colors, for the chips that fly off it. */
	colors: [number, number, number][];
}
/** A piece of a picture to draw instead of the whole: where it is in it, and where the figure is in the piece. */
export interface Recorte {
	/** Left, top, width, height, as parts of the picture. */
	uv: [number, number, number, number];
	base: number;
	top: number;
	mid: number;
}

/** How a figure is bent right now. Lengths are in heights of the figure; forward is where it faces. */
export interface Dobra {
	/** 1 when it faces right, -1 when it faces left. */
	dir: number;
	flip: boolean;
	sx: number;
	sy: number;
	lean: number;
	breath: number;
	wind: number;
	tail: number;
	nod: number;
	wings: number;
	/** A wave that grows toward the top (a flame) or the bottom (a ghost). */
	flame: number;
	ghost: number;
	rot: number;
	flash: number;
	alpha: number;
	/** 0 is its own colors, 1 is gray. */
	gray: number;
	tint: [number, number, number];
}

export const RETO: Dobra = { dir: 1, flip: false, sx: 1, sy: 1, lean: 0, breath: 0, wind: 0, tail: 0, nod: 0, wings: 0, flame: 0, ghost: 0, rot: 0, flash: 0, alpha: 1, gray: 0, tint: [1, 1, 1] };

const VERT = `#version 300 es
in vec2 q;
out vec2 uv;
uniform vec4 cut;               // which part of the picture
uniform vec4 box;               // left, top, width, height of the picture on the canvas
uniform vec3 fig;               // feet, head's top, middle, as parts of the picture
uniform vec2 res, sq;
uniform vec4 body;              // lean, breath, wind, tail
uniform vec4 more;              // nod, wings, flame, ghost
uniform vec3 way;               // direction, flip, rotation
uniform float t;
void main() {
	uv = cut.xy + vec2(way.y > .5 ? 1. - q.x : q.x, q.y) * cut.zw;
	float mid = way.y > .5 ? 1. - fig.z : fig.z;
	float h = (fig.x - fig.y) * box.w;
	// f: how far to its front; v: how high above its feet. Both in heights of the figure.
	float f = (q.x - mid) * box.z / h * way.x;
	float v = (fig.x - q.y) * box.w / h;
	float breath = body.y;
	f *= 1. + breath * .016 * exp(-pow((v - .62) / .2, 2.));
	v += breath * .009 * smoothstep(.15, .75, v);
	f += body.z * .006 * (sin(t * 2.1 + v * 9.) * smoothstep(.78, 1.05, v) + 1.4 * sin(t * 1.7 + v * 7.) * exp(-pow((v - .3) / .16, 2.)));
	v += body.w * sin(t * 2.6 + f * 3.) * .03 * smoothstep(.3, .9, -f);
	v += more.x * .02 * smoothstep(.2, .6, f);
	v += more.y * sin(t * 2.3) * .035 * smoothstep(.16, .6, abs(f));
	f += more.z * sin(t * 3.4 - v * 7.) * .035 * smoothstep(.45, 1., v);
	f += more.w * sin(t * 2. + v * 8.) * .04 * smoothstep(.55, 0., v);
	f += body.x * v * v;
	vec2 p = vec2(f * way.x * sq.x, -v * sq.y) * h;
	float c = cos(way.z), s = sin(way.z);
	p = vec2(p.x * c - p.y * s, p.x * s + p.y * c) + box.xy + vec2(mid * box.z, fig.x * box.w);
	gl_Position = vec4(p.x / res.x * 2. - 1., 1. - p.y / res.y * 2., 0., 1.);
}`;
const FRAG = `#version 300 es
precision mediump float;
in vec2 uv;
out vec4 o;
uniform sampler2D tex;
uniform vec3 look;              // flash, alpha, gray
uniform vec3 tint;
void main() {
	vec4 c = texture(tex, uv);
	c.rgb = mix(c.rgb, vec3(dot(c.rgb, vec3(.3, .59, .11))), look.z) * tint;
	// A warm light, which shows on snow and on a dark wood alike.
	o = vec4(mix(c.rgb, vec3(1., .88, .66) * c.a, look.x), c.a) * look.y;
}`;
const WHOLE: Recorte['uv'] = [0, 0, 1, 1];
const COLS = 10;
const ROWS = 18;
const NAMES = ['cut', 'box', 'fig', 'res', 'sq', 'body', 'more', 'way', 't', 'look', 'tint'] as const;

/** What is in a picture: read from a small copy of it. */
function read(img: HTMLImageElement): Omit<Pintura, 'tex'> {
	const w = 48;
	const h = 72;
	const c = document.createElement('canvas');
	c.width = w;
	c.height = h;
	const g = c.getContext('2d', { willReadFrequently: true })!;
	g.drawImage(img, 0, 0, w, h);
	const d = g.getImageData(0, 0, w, h).data;
	const solid = (x: number, y: number) => d[(y * w + x) * 4 + 3] > 110;
	const full: number[] = [];
	for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) if (solid(x, y)) full.push(y * w + x);
	if (!full.length) return { base: 1, top: 0, mid: 0.5, colors: [[1, 1, 1]] };
	const rows = full.map((i) => Math.floor(i / w));
	const [first, last] = [rows[0], rows[rows.length - 1]];
	// The middle of whatever stands on the ground: the lowest tenth of it.
	const feet = full.filter((i) => Math.floor(i / w) > last - (last - first) / 10).map((i) => i % w);
	const mid = (Math.min(...feet) + Math.max(...feet) + 1) / 2 / w;
	const colors: Pintura['colors'] = [];
	for (let k = 0; k < 40 && colors.length < 5; k++) {
		const i = full[Math.floor(((k * 0.618) % 1) * full.length)] * 4;
		// Not the ink of the outline.
		if (d[i] + d[i + 1] + d[i + 2] > 150) colors.push([d[i] / 255, d[i + 1] / 255, d[i + 2] / 255]);
	}
	return { base: (last + 1) / h, top: first / h, mid, colors: colors.length ? colors : [[0.6, 0.6, 0.6]] };
}

export class Malha {
	private gl: WebGL2RenderingContext;
	private at: Record<(typeof NAMES)[number], WebGLUniformLocation | null>;
	private w = 1;
	private h = 1;

	/** Throws when this device can't: whoever calls falls back to the still pictures. */
	constructor(private canvas: HTMLCanvasElement) {
		const gl = canvas.getContext('webgl2', { premultipliedAlpha: true, antialias: true, powerPreference: 'low-power' });
		if (!gl) throw new Error('no WebGL2');
		this.gl = gl;
		const p = gl.createProgram();
		for (const [kind, src] of [
			[gl.VERTEX_SHADER, VERT],
			[gl.FRAGMENT_SHADER, FRAG]
		] as const) {
			const s = gl.createShader(kind)!;
			gl.shaderSource(s, src);
			gl.compileShader(s);
			if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s) ?? 'shader');
			gl.attachShader(p, s);
		}
		gl.bindAttribLocation(p, 0, 'q');
		gl.linkProgram(p);
		if (!gl.getProgramParameter(p, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(p) ?? 'program');
		gl.useProgram(p);
		this.at = Object.fromEntries(NAMES.map((n) => [n, gl.getUniformLocation(p, n)])) as typeof this.at;
		const pts: number[] = [];
		for (let y = 0; y < ROWS; y++)
			for (let x = 0; x < COLS; x++) {
				const [a, b, c, d] = [x / COLS, (x + 1) / COLS, y / ROWS, (y + 1) / ROWS];
				pts.push(a, c, b, c, a, d, b, c, b, d, a, d);
			}
		gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
		gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(pts), gl.STATIC_DRAW);
		gl.enableVertexAttribArray(0);
		gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
		gl.enable(gl.BLEND);
		gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
		gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true);
		gl.clearColor(0, 0, 0, 0);
	}

	private texture(source: TexImageSource): WebGLTexture {
		const gl = this.gl;
		const tex = gl.createTexture();
		gl.bindTexture(gl.TEXTURE_2D, tex);
		gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, source);
		gl.generateMipmap(gl.TEXTURE_2D);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
		return tex!;
	}

	async load(src: string): Promise<Pintura> {
		const img = new Image();
		img.src = src;
		await img.decode();
		return { tex: this.texture(img), ...read(img) };
	}

	/** A small picture made here (an arrow, a chip): its middle is what it is placed by. */
	make(w: number, h: number, paint: (g: CanvasRenderingContext2D) => void): Pintura {
		const c = document.createElement('canvas');
		c.width = w;
		c.height = h;
		paint(c.getContext('2d')!);
		return { tex: this.texture(c), base: 0.5, top: -0.5, mid: 0.5, colors: [] };
	}

	/** Ready for a new frame of a canvas this large, in CSS pixels. */
	begin(w: number, h: number) {
		// Three times is as sharp as a phone shows; a big window needs no more than it has.
		const d = Math.min(window.devicePixelRatio || 1, 3, 2400 / Math.max(w, 1));
		const [cw, ch] = [Math.round(w * d), Math.round(h * d)];
		if (this.canvas.width !== cw || this.canvas.height !== ch) {
			this.canvas.width = cw;
			this.canvas.height = ch;
		}
		this.w = w;
		this.h = h;
		this.gl.viewport(0, 0, cw, ch);
		this.gl.clear(this.gl.COLOR_BUFFER_BIT);
	}

	draw(p: Pintura, x: number, y: number, w: number, h: number, b: Dobra, t: number, piece?: Recorte) {
		const { gl, at } = this;
		gl.bindTexture(gl.TEXTURE_2D, p.tex);
		const f = piece ?? p;
		gl.uniform4f(at.cut, ...(piece?.uv ?? WHOLE));
		gl.uniform4f(at.box, x, y, w, h);
		gl.uniform3f(at.fig, f.base, f.top, f.mid);
		gl.uniform2f(at.res, this.w, this.h);
		gl.uniform2f(at.sq, b.sx, b.sy);
		gl.uniform4f(at.body, b.lean, b.breath, b.wind, b.tail);
		gl.uniform4f(at.more, b.nod, b.wings, b.flame, b.ghost);
		gl.uniform3f(at.way, b.dir, b.flip ? 1 : 0, b.rot);
		gl.uniform1f(at.t, t);
		gl.uniform3f(at.look, b.flash, b.alpha, b.gray);
		gl.uniform3f(at.tint, ...b.tint);
		gl.drawArrays(gl.TRIANGLES, 0, COLS * ROWS * 6);
	}

	/** Phones keep few of these at once: it is given back when the fight leaves the screen. */
	free() {
		this.gl.getExtension('WEBGL_lose_context')?.loseContext();
	}
}
