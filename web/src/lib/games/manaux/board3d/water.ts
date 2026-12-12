// The rivers on the map, as water that rises in the cheia and falls in the vazante. A
// mask holds, for each point, how deep inside the Negro (red) or the Solimões (green) it
// is: 0.5 on the banks, more inside, less outside. The water shows where the mask passes
// the level, so a lower level floods the banks (igapó) and a higher one leaves sand.
import { CanvasTexture, DoubleSide, ShaderMaterial, Vector3 } from 'three';
import { canvas } from './paint';

/** The level for each river state; the shader goes from one to the other. */
export const LEVEL = { cheia: 0.37, vazante: 0.64 };

// The rivers' outlines in map units (art.ts draws the same curves), stretched past the
// map's edges so the water doesn't pull back from them.
const NEGRO =
	'M-80 70 L0 70 C130 100 280 240 400 290 C520 330 640 340 744 340 L824 340 L824 440 L744 440 C640 440 520 420 400 380 C280 330 130 230 0 200 L-80 200 Z';
const SOLIMOES =
	'M-80 560 L0 560 C150 540 300 470 420 440 C520 438 640 440 744 440 L824 440 L824 540 L744 540 C640 545 520 560 400 580 C260 605 120 660 0 680 L-80 680 Z';

const M = 512; // mask pixels for the 744-unit map
const D = 30; // how far the level can move the bank, in map units

function riverMask(d: string, channel: 'r' | 'g') {
	const k = M / 744;
	const path = new Path2D(d);
	const out = canvas(M, M);
	const ctx = out.getContext('2d')!;
	const tmp = canvas(M, M);
	const t = tmp.getContext('2d')!;
	const gray = (v: number) => {
		const n = Math.round(Math.max(0, Math.min(1, v)) * 255);
		return channel === 'r' ? `rgb(${n},0,0)` : `rgb(0,${n},0)`;
	};
	ctx.scale(k, k);
	ctx.lineJoin = t.lineJoin = 'round';
	t.scale(k, k);
	const steps = 10;
	for (let j = -steps; j <= steps; j++) {
		const s = (j / steps) * D; // signed distance from the bank, + inside
		const v = 0.5 + s / (2 * D);
		if (s <= 0) {
			// Grown by -s: the shape and its outline drawn -2s wide.
			ctx.fillStyle = ctx.strokeStyle = gray(v);
			ctx.lineWidth = -2 * s;
			ctx.fill(path);
			if (s < 0) ctx.stroke(path);
		} else {
			// Shrunk by s: the shape with its outline cut away, then colored.
			t.setTransform(k, 0, 0, k, 0, 0);
			t.globalCompositeOperation = 'source-over';
			t.clearRect(0, 0, 744, 744);
			t.fillStyle = '#fff';
			t.fill(path);
			t.globalCompositeOperation = 'destination-out';
			t.lineWidth = 2 * s;
			t.stroke(path);
			t.globalCompositeOperation = 'source-in';
			t.fillStyle = gray(v);
			t.fillRect(-100, -100, 1000, 1000);
			ctx.setTransform(1, 0, 0, 1, 0, 0);
			ctx.drawImage(tmp, 0, 0);
			ctx.setTransform(k, 0, 0, k, 0, 0);
		}
	}
	return out;
}

/** The mask texture: the Negro in red, the Solimões in green. */
export function riverTexture() {
	const c = canvas(M, M);
	const ctx = c.getContext('2d')!;
	ctx.fillStyle = '#000';
	ctx.fillRect(0, 0, M, M);
	ctx.globalCompositeOperation = 'lighter';
	ctx.drawImage(riverMask(NEGRO, 'r'), 0, 0);
	ctx.drawImage(riverMask(SOLIMOES, 'g'), 0, 0);
	const tex = new CanvasTexture(c);
	return tex;
}

const rgb = (hex: string) => new Vector3(...[1, 3, 5].map((n) => parseInt(hex.slice(n, n + 2), 16) / 255));

/** Water over the map: dark Negro, muddy Solimões, sand where the river pulled back.
 * Colors are blended as sRGB, like the rest of the flat board. */
export function waterMaterial(mask: CanvasTexture, level: number) {
	return new ShaderMaterial({
		transparent: true,
		depthWrite: false,
		side: DoubleSide,
		uniforms: {
			mask: { value: mask },
			level: { value: level },
			negro: { value: rgb('#2b2017') },
			solimoes: { value: rgb('#a07a4c') },
			sand: { value: rgb('#d9c39a') }
		},
		vertexShader: /* glsl */ `
			varying vec2 vUv;
			void main() {
				vUv = uv;
				gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
			}`,
		fragmentShader: /* glsl */ `
			uniform sampler2D mask;
			uniform float level;
			uniform vec3 negro;
			uniform vec3 solimoes;
			uniform vec3 sand;
			varying vec2 vUv;
			void main() {
				vec4 m = texture2D(mask, vUv);
				float w = clamp(m.r + m.g, 0.0, 1.0);
				float e = fwidth(w) * 1.2 + 0.006;
				float water = smoothstep(level - e, level + e, w);
				// The riverbed the water left: only inside the banks.
				float bed = smoothstep(0.47 - e, 0.47 + e, w) * (1.0 - water);
				vec3 c = mix(negro, solimoes, m.g / max(m.r + m.g, 0.001));
				// A pale line where the water meets the land.
				float foam = water * (1.0 - smoothstep(level, level + 0.05, w));
				c = mix(c, vec3(0.93, 0.89, 0.8), foam * 0.45);
				vec4 color = vec4(c, water * 0.62);
				color = mix(color, vec4(sand, 0.94), bed);
				if (color.a < 0.01) discard;
				gl_FragColor = color;
			}`
	});
}
