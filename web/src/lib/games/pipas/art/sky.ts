// The live sky: banks of clouds drifting under a sun that goes down as the match goes on.
// The clouds were ray marched once, offline, and saved as how much light reaches each point
// from the left, from the right and from above (see docs/games/pipas/style.md). Here one
// small shader lights them from wherever the sun is, so a single set of gray pictures does
// for every hour. It draws few frames a second and none at all while the page is hidden.
import { reducedMotion } from '$lib/feel.svelte';
import { paletteAt, type Palette } from './day';

const VERTEX = `#version 300 es
in vec2 p; void main(){ gl_Position = vec4(p, 0., 1.); }`;

const FRAGMENT = `#version 300 es
precision highp float;
uniform vec2 uSize;      // the canvas, in CSS pixels
uniform float uRatio;    // canvas pixels per CSS pixel
uniform float uHorizon;  // from the bottom, in CSS pixels
uniform float uUnit;     // 1 on a phone, more on a wide screen
uniform float uTime, uStars, uClouds, uRays;
uniform vec4 uDrift;     // far, middle, near and loose clouds, in turns of their picture
uniform vec2 uSun;       // in CSS pixels, from the bottom left
uniform vec3 uTop, uMid, uLow, uHaze, uLit, uShade, uGlow;
uniform sampler2D uFar, uMiddle, uNear, uPuff;
out vec4 color;

float hash(vec2 p){ p = fract(p*vec2(123.34, 456.21)); p += dot(p, p+45.32); return fract(p.x*p.y); }

// One cloud sample (light from the left, right, top; alpha) lit from where the sun is.
vec3 light(vec4 c, vec2 q, float near){
	float side = clamp((uSun.x - q.x)/(220.*uUnit), -1., 1.);
	float high = clamp((uSun.y - q.y)/(320.*uUnit), 0., 1.);
	float l = (c.r*max(0., -side) + c.g*max(0., side))*.66 + c.b*(.2 + .2*high + .36*(1.-abs(side)));
	float m = pow(clamp(l, 0., 1.), 1.2);
	vec3 col = mix(uShade*(.74 + .4*c.b), uLit, m);
	// Thin edges let the sun through.
	return col + (1.1 - col)*uGlow*near*(1.-c.a*.8)*.62;
}

void main(){
	vec2 q = gl_FragCoord.xy/uRatio;
	float up = clamp((q.y - uHorizon)/(uSize.y - uHorizon), 0., 1.);
	vec3 col = mix(uLow, uMid, smoothstep(0., .5, up));
	col = mix(col, uTop, smoothstep(.36, 1., up));

	vec2 toSun = q - uSun;
	float d = length(toSun)/uUnit;
	float near = exp(-d/95.);
	col += (1. - col)*uGlow*(exp(-d/190.)*.3 + near*.42);
	if(uRays > 0.){
		float a = atan(toSun.x, toSun.y);
		float ray = texture(uFar, vec2(a*.42 + uTime*.0016, .52)).b*texture(uFar, vec2(a*.17 - uTime*.0011, .4)).a;
		col += (1.15 - col)*uGlow*ray*exp(-d/280.)*.42*uRays;
	}
	col = mix(col, min(uGlow*1.12 + .06, 1.), smoothstep(25., 22., d)*.97);

	if(uStars > 0.){
		vec2 g = q/34., id = floor(g);
		float h = hash(id);
		vec2 at = vec2(hash(id + 7.1), hash(id + 3.7))*.7 + .15;
		float s = smoothstep(.055, .0, length(fract(g) - at)*(1.3 - h*.6));
		col += vec3(1., .96, .86)*s*step(.45, h)*uStars*smoothstep(.12, .5, up)*(.55 + .45*sin(uTime*(.7 + h) + h*40.));
	}

	// Loose clouds high up, kept faint: kites fly in front of them.
	for(int i = 0; i < 3; i++){
		float k = float(i);
		float w = (230. + 70.*k)*uUnit, hgt = w*.5;
		float span = uSize.x + w*1.4;
		float x = fract(uDrift.w*(1. + k*.35) + k*.37 + .12)*span - w*1.2;
		float y = uHorizon + (uSize.y - uHorizon)*(.34 + .25*k) - hgt*.5;
		vec2 uv = (q - vec2(x, y))/vec2(w, hgt);
		if(uv.x > 0. && uv.x < 1. && uv.y > 0. && uv.y < 1.){
			uv += .008*vec2(sin(uv.y*9. + uTime*.2 + k), cos(uv.x*11. + uTime*.17));
			vec4 c = texture(uPuff, uv);
			c.a *= smoothstep(0., .07, uv.x)*smoothstep(1., .93, uv.x);
			col = mix(col, mix(light(c, q, near), col, .3), c.a*mix(.66, .86, uStars)*uClouds);
		}
	}

	// The banks, from the horizon to us: each bigger, clearer and faster than the last.
	vec2 sway = vec2(sin(q.y*.021 + uTime*.19), cos(q.x*.017 + uTime*.15));
	{
		vec2 size = vec2(760., 142.)*uUnit;
		vec2 uv = vec2(q.x/size.x + uDrift.x, (q.y - uHorizon + 66.*uUnit)/size.y) + sway*.0022;
		if(uv.y < 1.){ vec4 c = texture(uFar, vec2(uv.x, max(uv.y, .02))); col = mix(col, mix(light(c, q, near), uHaze, .36), c.a*uClouds); }
	}
	{
		vec2 size = vec2(980., 367.)*uUnit;
		vec2 uv = vec2(q.x/size.x + uDrift.y, (q.y - uHorizon + 236.*uUnit)/size.y) + sway*.0032;
		if(uv.y < 1.){ vec4 c = texture(uMiddle, vec2(uv.x, max(uv.y, .02))); col = mix(col, mix(light(c, q, near), uHaze, .12), c.a*uClouds); }
	}
	{
		vec2 size = vec2(1240., 465.)*uUnit;
		vec2 uv = vec2(q.x/size.x + uDrift.z, (q.y - uHorizon + 420.*uUnit)/size.y) + sway*.004;
		if(uv.y < 1.){ vec4 c = texture(uNear, vec2(uv.x, max(uv.y, .02))); col = mix(col, light(c, q, near*.6), c.a*uClouds); }
	}
	color = vec4(col + (hash(q + fract(uTime)) - .5)/200., 1.);
}`;

const names = ['uSize', 'uRatio', 'uHorizon', 'uUnit', 'uTime', 'uStars', 'uClouds', 'uRays', 'uDrift', 'uSun', 'uTop', 'uMid', 'uLow', 'uHaze', 'uLit', 'uShade', 'uGlow', 'uFar', 'uMiddle', 'uNear', 'uPuff'] as const;

/** Unpacks a picture (four gray panels: light from the left, right and top, then alpha) into one RGBA texture. */
function unpack(img: HTMLImageElement): { data: Uint8Array; w: number; h: number } {
	const w = img.naturalWidth;
	const h = img.naturalHeight / 4;
	const canvas = document.createElement('canvas');
	canvas.width = w;
	canvas.height = h * 4;
	const g = canvas.getContext('2d', { willReadFrequently: true })!;
	g.drawImage(img, 0, 0);
	const px = g.getImageData(0, 0, w, h * 4).data;
	const panel = w * h * 4;
	const data = new Uint8Array(panel);
	for (let y = 0, to = 0; y < h; y++)
		for (let x = 0, from = (h - 1 - y) * w * 4; x < w; x++, from += 4) {
			// Textures start at the bottom row.
			data[to++] = px[from];
			data[to++] = px[from + panel];
			data[to++] = px[from + panel * 2];
			data[to++] = px[from + panel * 3];
		}
	return { data, w, h };
}

const pictures = ['far', 'mid', 'near', 'puff'].map((n) => `/games/pipas/sky/${n}.webp`);

export interface SkyOptions {
	/** Full quality: more frames and pixels, and rays of light. */
	rich: boolean;
	/** Where the horizon is, in CSS pixels from the bottom. */
	horizon: () => number;
	/** Called when the light changes, with the colors for everything in front of the sky. */
	onlight: (p: Palette) => void;
}

const pause = (n: number) => new Promise<void>((done) => setTimeout(done, n));

/** Paints the sky on a canvas until destroyed. Where there is no WebGL the CSS gradient behind stays. */
export function paintSky(canvas: HTMLCanvasElement, opts: SkyOptions) {
	let gl: WebGL2RenderingContext | null = null;
	let program: WebGLProgram | null = null;
	let at: Record<(typeof names)[number], WebGLUniformLocation | null>;
	let first = 0;
	let raf = 0;
	let timer = 0;
	let last = 0;
	let time = 20 + Math.random() * 40;
	let day = 0;
	let target = 0;
	let gust = 0;
	let clouds = 0;
	let loaded = false;
	let gone = false;
	let drift = [Math.random(), Math.random(), Math.random(), Math.random()];
	let palette = paletteAt(0);
	const gap = 1000 / (opts.rich ? 30 : 15);

	async function build() {
		if (!gl) return;
		loaded = false;
		clouds = 0;
		const p = gl.createProgram()!;
		for (const [type, src] of [
			[gl.VERTEX_SHADER, VERTEX],
			[gl.FRAGMENT_SHADER, FRAGMENT]
		] as const) {
			const s = gl.createShader(type)!;
			gl.shaderSource(s, src);
			gl.compileShader(s);
			gl.attachShader(p, s);
		}
		gl.linkProgram(p);
		// Asking for the result waits for it; where the browser says when it is ready, nothing waits.
		const ready = gl.getExtension('KHR_parallel_shader_compile');
		while (ready && !gl.isContextLost() && !gl.getProgramParameter(p, ready.COMPLETION_STATUS_KHR)) {
			await pause(30);
			if (gone) return;
		}
		if (!gl.getProgramParameter(p, gl.LINK_STATUS)) return; // the gradient will do
		program = p;
		gl.useProgram(p);
		at = {} as typeof at;
		for (const n of names) at[n] = gl.getUniformLocation(p, n);
		gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
		gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
		const loc = gl.getAttribLocation(p, 'p');
		gl.enableVertexAttribArray(loc);
		gl.vertexAttribPointer(loc, 2, gl.FLOAT, false, 0, 0);
		for (const [i, name] of (['uFar', 'uMiddle', 'uNear', 'uPuff'] as const).entries()) {
			gl.activeTexture(gl.TEXTURE0 + i);
			gl.bindTexture(gl.TEXTURE_2D, gl.createTexture());
			gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, 1, 1, 0, gl.RGBA, gl.UNSIGNED_BYTE, new Uint8Array(4));
			gl.uniform1i(at[name], i);
		}
		wake();
		await load();
	}

	async function load() {
		const images = await Promise.all(
			pictures.map(async (src) => {
				const img = new Image();
				img.src = src;
				await img.decode();
				return img;
			})
		);
		for (const [i, img] of images.entries()) {
			await pause(20); // one at a time, so the kites keep moving meanwhile
			if (gone || !gl || !program) return;
			const { data, w, h } = unpack(img);
			gl.activeTexture(gl.TEXTURE0 + i);
			gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, w, h, 0, gl.RGBA, gl.UNSIGNED_BYTE, data);
			gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
			gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
			gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, i < 3 ? gl.REPEAT : gl.CLAMP_TO_EDGE);
			gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
		}
		loaded = true;
		if (reducedMotion) clouds = 1;
		wake();
	}

	function resize() {
		const r = Math.min(window.devicePixelRatio || 1, opts.rich ? 1.5 : 1);
		const w = Math.max(1, Math.round(canvas.clientWidth * r));
		const h = Math.max(1, Math.round(canvas.clientHeight * r));
		if (canvas.width !== w || canvas.height !== h) {
			canvas.width = w;
			canvas.height = h;
		}
		return r;
	}

	function draw() {
		if (!gl || !program || gl.isContextLost()) return;
		const ratio = resize();
		const w = canvas.clientWidth;
		const unit = Math.min(2.3, Math.max(1, w / 520));
		const horizon = opts.horizon();
		gl.viewport(0, 0, canvas.width, canvas.height);
		gl.uniform2f(at.uSize, w, canvas.clientHeight);
		gl.uniform1f(at.uRatio, ratio);
		gl.uniform1f(at.uHorizon, horizon);
		gl.uniform1f(at.uUnit, unit);
		gl.uniform1f(at.uTime, time);
		gl.uniform1f(at.uStars, palette.stars);
		gl.uniform1f(at.uClouds, clouds);
		gl.uniform1f(at.uRays, opts.rich && loaded ? 1 - palette.stars : 0);
		gl.uniform4f(at.uDrift, drift[0], drift[1], drift[2], drift[3]);
		gl.uniform2f(at.uSun, palette.sunX * w, horizon + palette.sunY * 390 * unit);
		for (const [name, c] of [
			[at.uTop, palette.top],
			[at.uMid, palette.mid],
			[at.uLow, palette.low],
			[at.uHaze, palette.haze],
			[at.uLit, palette.lit],
			[at.uShade, palette.shade],
			[at.uGlow, palette.glow]
		] as const)
			gl.uniform3f(name, c[0], c[1], c[2]);
		gl.drawArrays(gl.TRIANGLES, 0, 3);
		canvas.style.opacity = '1'; // it was black until now
	}

	function light() {
		palette = paletteAt(day);
		opts.onlight(palette);
	}

	function frame(now: number) {
		raf = 0;
		const dt = Math.min(0.12, (now - last) / 1000);
		last = now;
		time += dt;
		const blow = 1 + gust * 7;
		drift = drift.map((x, i) => x + dt * blow * [0.0011, 0.0021, 0.0038, 0.0034][i]);
		gust *= Math.exp(-dt * 1.1);
		if (loaded && clouds < 1) clouds = Math.min(1, clouds + dt / 1.2);
		if (moving()) {
			day += (target - day) * (1 - Math.exp(-dt * 0.55));
			light();
		}
		draw();
		next();
	}

	// The light also moves where the sky can't be painted: the town and the kites follow it.
	const moving = () => Math.abs(target - day) > 0.0004;
	function next() {
		if (gone || raf || timer || document.hidden || reducedMotion || !(program || moving())) return;
		timer = window.setTimeout(() => {
			timer = 0;
			raf = requestAnimationFrame(frame);
		}, gap - 8);
	}

	/** One frame now; with motion allowed, more follow by themselves. */
	function wake() {
		last = performance.now();
		if (reducedMotion) draw();
		else next();
	}

	const onhidden = () => {
		if (!document.hidden) wake();
	};
	const onlost = (e: Event) => {
		e.preventDefault();
		program = null;
		canvas.style.opacity = '';
	};
	const onback = () => void build().catch(() => {});

	// The match comes first. While the graphics card is busy with its first frames, anything
	// asked of it stops the whole page. A few frames in a row on time mean that it is free,
	// because the browser gives no more of them before it has caught up. The gradient is
	// there meanwhile, and phones that are never that smooth get their sky anyway.
	const born = performance.now();
	let before = born;
	let smooth = 0;
	function start(now: number) {
		smooth = now - before < 50 ? smooth + 1 : 0;
		before = now;
		if (smooth < 6 && now - born < 8000) {
			first = requestAnimationFrame(start);
			return;
		}
		resize();
		gl = canvas.getContext('webgl2', { antialias: false, alpha: false, depth: false, powerPreference: 'low-power' });
		onback();
	}

	light();
	first = requestAnimationFrame(start);
	const watch = new ResizeObserver(wake);
	watch.observe(canvas);
	document.addEventListener('visibilitychange', onhidden);
	canvas.addEventListener('webglcontextlost', onlost);
	canvas.addEventListener('webglcontextrestored', onback);

	return {
		/** Moves the sun towards this hour, slowly (at once the first time, or without motion). */
		day(to: number, now = false) {
			target = to;
			if (now || reducedMotion) {
				day = to;
				light();
			}
			wake();
		},
		/** A gust of wind pushes the clouds along. */
		gust(power = 1) {
			gust = Math.min(1.6, gust + power);
		},
		destroy() {
			gone = true;
			cancelAnimationFrame(first);
			cancelAnimationFrame(raf);
			clearTimeout(timer);
			watch.disconnect();
			document.removeEventListener('visibilitychange', onhidden);
			canvas.removeEventListener('webglcontextlost', onlost);
			canvas.removeEventListener('webglcontextrestored', onback);
			gl?.getExtension('WEBGL_lose_context')?.loseContext();
		}
	};
}

export type Sky = ReturnType<typeof paintSky>;
