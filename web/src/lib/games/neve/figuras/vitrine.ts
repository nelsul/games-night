// One hero at a time on nothing, outside a fight: the same models and light as on the stage. One
// small renderer serves every place that shows somebody, and each of them keeps a copy of its own
// picture; when the last one leaves, it goes too.
import * as THREE from 'three';
import type { Boneco } from './boneco';
import { climaDe, Luzes } from './luz';

/** How wide the picture is, for its height: a spear needs the room. */
export const LARGO = 1.36;
/** Degrees the lens opens: little, as on the stage. */
const LENS = 14;

let renderer: THREE.WebGLRenderer | null = null;
let scene: THREE.Scene;
let camera: THREE.PerspectiveCamera;
let turn: THREE.Group;
let users = 0;
let rest: ReturnType<typeof setTimeout> | undefined;

export function entra() {
	users++;
	clearTimeout(rest);
}
export function sai() {
	users--;
	clearTimeout(rest);
	// Sheets open and close one after another.
	if (!users)
		rest = setTimeout(() => {
			renderer?.dispose();
			renderer?.forceContextLoss();
			renderer = null;
		}, 8000);
}

function make() {
	const r = new THREE.WebGLRenderer({ antialias: true, alpha: true, powerPreference: 'low-power' });
	r.toneMapping = THREE.CustomToneMapping;
	r.setClearColor(0, 0);
	scene = new THREE.Scene();
	new Luzes(scene).veste({ ...climaDe('0'), rim: '#ffd9a8', edge: 1.6 });
	turn = new THREE.Group();
	scene.add(turn);
	camera = new THREE.PerspectiveCamera(LENS, LARGO, 0.1, 60);
	return r;
}

/** Draws somebody turned by `angle` (0 looks to the right) in `to`, `height` pixels tall; `mirror`, as whoever
 *  faces the heroes is their mirror. */
export function desenha(b: Boneco, angle: number, to: HTMLCanvasElement, height: number, mirror = false) {
	renderer ??= make();
	const h = Math.round(height * Math.min(3, devicePixelRatio || 1));
	const w = Math.round(h * LARGO);
	const now = renderer.getSize(new THREE.Vector2());
	if (now.x !== w || now.y !== h) renderer.setSize(w, h, false);
	turn.clear();
	turn.add(b.root);
	turn.rotation.y = angle;
	turn.scale.z = mirror ? -1 : 1;
	// From the ground to a little over the head, whatever they hold.
	const tall = b.topo * 1.2;
	const far = tall / 2 / Math.tan(((LENS / 2) * Math.PI) / 180);
	camera.position.set(0, tall * 0.47 + far * 0.1, far);
	camera.lookAt(0, tall * 0.47, 0);
	renderer.render(scene, camera);
	if (to.width !== w || to.height !== h) (to.width = w), (to.height = h);
	const c = to.getContext('2d');
	c?.clearRect(0, 0, w, h);
	c?.drawImage(renderer.domElement, 0, 0);
	b.root.removeFromParent();
}
