// The 3D board's camera speaks the CSS board's language (board/Board.svelte): a point it
// looks at (cx, cy in board pixels), a zoom, a tilt from straight down and a turn. The
// three.js camera sits PERSP away like the CSS perspective's eye, and zooms like CSS
// scales the projected board: by narrowing its lens. So both boards frame the same
// view, and the gestures and buttons work the same.
import { MathUtils, Plane, Raycaster, Vector2, Vector3, type PerspectiveCamera } from 'three';
import { CENTER_AT, CENTER_SIZE, SIZE, rect } from '../board/geometry';

export const PERSP = 1700;

export interface Cam {
	cx: number;
	cy: number;
	z: number;
	tilt: number;
	rot: number;
}

/** Board pixels to world units: x right, y up from the board top, z toward the viewer. */
export const wx = (x: number) => x - SIZE / 2;
export const wz = (y: number) => y - SIZE / 2;

/** The zoom that fits the whole board, with room for the pills above and buttons below
 * (the same numbers as the CSS board). */
export function fitZoom(w: number, h: number, tilt: number) {
	const t = (tilt * Math.PI) / 180;
	const m = PERSP / (PERSP - (SIZE / 2) * Math.sin(t));
	return Math.min(w / ((SIZE + 30) * m), (h - Math.min(100, h * 0.3)) / (SIZE * Math.cos(t) * m + 120));
}

/** Puts the camera where cam says. focusY is where the point it looks at sits on the
 * stage, from the top (0..1). */
export function place(camera: PerspectiveCamera, cam: Cam, w: number, h: number, focusY: number) {
	const t = MathUtils.degToRad(cam.tilt);
	const r = MathUtils.degToRad(cam.rot);
	const tx = wx(cam.cx);
	const tz = wz(cam.cy);
	camera.position.set(tx + PERSP * Math.sin(t) * Math.sin(r), PERSP * Math.cos(t), tz + PERSP * Math.sin(t) * Math.cos(r));
	// "Up" on screen is away from the eye across the board, even looking straight down.
	camera.up.set(-Math.sin(r), 0, -Math.cos(r));
	camera.lookAt(tx, 0, tz);
	camera.fov = MathUtils.radToDeg(2 * Math.atan(h / (2 * PERSP * cam.z)));
	camera.aspect = w / h;
	camera.near = 40;
	camera.far = PERSP * 3;
	camera.setViewOffset(w, h, 0, -(focusY - 0.5) * h, w, h);
	camera.updateProjectionMatrix();
	camera.updateMatrixWorld();
}

const ray = new Raycaster();
const floor = new Plane(new Vector3(0, 1, 0), 0);
const hit = new Vector3();
const ndc = new Vector2();

/** The board point (board pixels) under a point of the stage, or null off the board. */
export function pick(camera: PerspectiveCamera, x: number, y: number, w: number, h: number): [number, number] | null {
	ndc.set((x / w) * 2 - 1, -(y / h) * 2 + 1);
	ray.setFromCamera(ndc, camera);
	if (!ray.ray.intersectPlane(floor, hit)) return null;
	return [hit.x + SIZE / 2, hit.z + SIZE / 2];
}

/** The space at a board point, or -1. */
export function spaceAt(x: number, y: number) {
	for (let i = 0; i < 40; i++) {
		const r = rect(i);
		if (x >= r.x && x < r.x + r.w && y >= r.y && y < r.y + r.h) return i;
	}
	return -1;
}

/** Whether a board point is on the map in the middle rather than on the ring. */
export const onMap = (x: number, y: number) =>
	x > CENTER_AT && x < CENTER_AT + CENTER_SIZE && y > CENTER_AT && y < CENTER_AT + CENTER_SIZE;
