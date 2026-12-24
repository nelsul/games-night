// The light of each place, over figures that are painted already: a low sun from the left and
// ahead, the color of the sky from everywhere, and an edge of light from behind that takes them
// off the picture. Measured against the approved pictures of the models.
import * as THREE from 'three';

// The shadows come up and the lights are held, as in those pictures. three asks for the curve by
// replacing its own.
const CURVE = 'vec3 CustomToneMapping( vec3 color ) { return color; }';
THREE.ShaderChunk.tonemapping_pars_fragment = THREE.ShaderChunk.tonemapping_pars_fragment.replace(
	CURVE,
	`vec3 CustomToneMapping( vec3 color ) {
		vec3 y = max( 1.74 * pow( max( color * toneMappingExposure, vec3( 0. ) ), vec3( .82 ) ) - .008, vec3( 0. ) );
		return y / ( 1. + .26 * y * y );
	}`
);

export interface Clima {
	sky: string;
	ground: string;
	/** How strong the light from everywhere is. */
	all: number;
	sun: string;
	strong: number;
	/** Where the sun is: to the side, up, to whoever watches. Shadows fall to the other side. */
	from: [number, number, number];
	rim: string;
	edge: number;
	/** What the picture behind is multiplied by. */
	tint: [number, number, number];
	/** How dark shadows on the ground are, and their color. */
	dark: number;
	shade: string;
	/** What is in the air. */
	air?: 'neve' | 'tempestade' | 'brasas' | 'bruma' | 'folhas';
}
const DAY: Clima = { sky: '#fff1dd', ground: '#9a8a92', all: 1.7, sun: '#ffe9c8', strong: 1.95, from: [-2.4, 3, 2.6], rim: '#ffab5e', edge: 2.6, tint: [1, 1, 1], dark: 0.34, shade: '#2b2130' };
/** Where the ice has come: less sun, and all of it cold. */
const COLD: Clima = { ...DAY, sky: '#e3eefb', ground: '#8593b0', all: 1.85, sun: '#e9f1ff', strong: 1.35, rim: '#a9d4ff', edge: 2.4, tint: [0.93, 0.96, 1], dark: 0.36, shade: '#1c2a46', air: 'neve' };
const CLIMAS: Record<string, Clima> = {
	'0': { ...DAY, air: 'folhas' },
	'1': { ...DAY, sun: '#ffdfae', rim: '#ff9a4a', air: 'folhas' },
	'2': { ...DAY, sky: '#e9efe6', ground: '#7f8c88', all: 1.8, sun: '#f3efd6', strong: 1.3, rim: '#cfe3c8', edge: 1.7, dark: 0.24, air: 'bruma' },
	'3': COLD,
	'0_neve': COLD,
	'1_neve': COLD,
	'2_neve': { ...COLD, strong: 1.1 },
	vila: { ...COLD, sky: '#b9c8ea', ground: '#5c5f80', all: 1.45, sun: '#ffcf96', strong: 1.35, from: [-2.6, 2.2, 1.8], rim: '#7fb4ff', edge: 3, dark: 0.4 },
	porta: { ...COLD, sky: '#c3d3f0', ground: '#6a6684', all: 1.55, sun: '#ffd3a0', strong: 1.2, from: [-1.6, 2, 2.2], rim: '#8cc4ff', edge: 2.8, dark: 0.36 },
	torre: { ...COLD, sky: '#c9d9f5', ground: '#6d7699', all: 1.6, sun: '#dfeaff', strong: 1.3, rim: '#9fd0ff', edge: 3, dark: 0.34, air: 'tempestade' },
	cume: { ...COLD, sky: '#d9def6', ground: '#8a7d98', all: 1.6, sun: '#ffd0b0', strong: 1.7, from: [2.2, 2.2, 1.8], rim: '#ff9f8a', edge: 3.2, dark: 0.3 }
};
export const climaDe = (scene: string): Clima => CLIMAS[scene] ?? DAY;

/** The hour, over the light of the place: 0 is the day, 1 is the night. */
export function hora(c: Clima, late: number): Clima {
	if (late < 0.02) return c;
	const mix = (a: string, b: string, k: number) => `#${new THREE.Color(a).lerp(new THREE.Color(b), k).getHexString()}`;
	return {
		...c,
		all: c.all * (1 - 0.14 * late),
		sky: mix(c.sky, '#c8c4f0', late * 0.5),
		sun: mix(c.sun, '#ff9d5c', late * 0.55),
		from: [c.from[0], c.from[1] * (1 - 0.35 * late), c.from[2]],
		tint: [c.tint[0] * (1 - 0.07 * late), c.tint[1] * (1 - 0.2 * late), c.tint[2] * (1 - 0.17 * late)]
	};
}

export class Luzes {
	private sky = new THREE.HemisphereLight();
	private sun = new THREE.DirectionalLight();
	private rim = new THREE.DirectionalLight();
	/** What flies or has just landed lights whoever is near. */
	readonly spark = new THREE.PointLight('#fff', 0, 6, 1.4);

	constructor(scene: THREE.Scene) {
		this.rim.position.set(-2.6, 1.7, -2.2);
		scene.add(this.sky, this.sun, this.rim, this.spark, this.sun.target, this.rim.target);
	}
	veste(c: Clima) {
		this.sky.color.set(c.sky);
		this.sky.groundColor.set(c.ground);
		this.sky.intensity = c.all;
		this.sun.color.set(c.sun);
		this.sun.intensity = c.strong;
		this.sun.position.set(...c.from);
		this.rim.color.set(c.rim);
		this.rim.intensity = c.edge;
	}
}
