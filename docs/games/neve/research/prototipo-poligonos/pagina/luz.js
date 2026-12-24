// One light for everybody: a warm sun from the left and above, the cool sky from everywhere else. It has to give the picture that was approved.
import * as THREE from 'three';
/** Brings the shadows up and holds the lights, as in that picture: measured on the green of the robe, the red of the tabard and the skin. */
THREE.ShaderChunk.tonemapping_pars_fragment = THREE.ShaderChunk.tonemapping_pars_fragment.replace('vec3 CustomToneMapping( vec3 color ) { return color; }', 'vec3 CustomToneMapping( vec3 color ) { vec3 y = max( 1.74 * pow( max( color * toneMappingExposure, vec3( 0. ) ), vec3( .82 ) ) - .008, vec3( 0. ) ); return y / ( 1. + .26 * y * y ); }');
export const revela = (renderer) => { renderer.toneMapping = THREE.CustomToneMapping; renderer.toneMappingExposure = 1; };
export function luzes(scene, { sombra = false, tarde = false } = {}) {
	const sky = new THREE.HemisphereLight('#fff6ea', '#a8a0b4', 2.15), sun = new THREE.DirectionalLight('#fff0d8', 1.7), rim = new THREE.DirectionalLight('#ffd9a8', 0.5); sun.position.set(-1.2, 3.2, 3.4); rim.position.set(2.5, 2, -2.5); if (tarde) { sky.intensity = 1.7; sky.color.set('#fff1dd'); sky.groundColor.set('#9a8a92'); sun.color.set('#ffe9c8'); sun.position.set(-2.4, 3, 2.6); sun.intensity = 1.95; rim.color.set('#ffab5e'); rim.position.set(-2.6, 1.7, -2.2); rim.intensity = 3; } scene.add(sky, sun, rim, sun.target); // tarde: the sun is low behind them, to the left, as in the painting
	sun.castShadow = sombra; return { sky, sun, rim };
}
/** Under load the browser can lose the graphics card and hand over a black picture: better none than that one. fotografar.py asks again. */
export function viva(canvas) {
	const c = Object.assign(document.createElement('canvas'), { width: 24, height: 24 }), g = c.getContext('2d', { willReadFrequently: true });
	g.drawImage(canvas, 0, 0, 24, 24);
	if (!g.getImageData(0, 0, 24, 24).data.some((x, i) => i % 4 < 3 && x > 8)) throw new Error('saiu preta');
	return canvas;
}
