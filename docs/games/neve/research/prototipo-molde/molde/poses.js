// The eight key poses, posed for the camera of the game and for nothing else: whoever walks around him sees them wrong.
// The body looks at the enemy (x), but chest and face stay open to us (z), as in the paintings the game has today.
// The fields are those of prototipo3d/pagina/poses.js. lu and ru lift a foot from the ground. One foot is always nearer to us.
// The head turns and tilts in each one: with the same head on every body, he looks put together from parts.
export const CHAVES = {
	pronto: { face: 1, hp: [0.0, -0.075, 0], hr: [-52, 7, 0], c: [-6, 9, 0], k: [-48, 10, -3], rn: [-0.27, 0.95, 0.38], rd: [0.88, 0.38, 0.28], ln: [0.3, 1.13, 0.24], ld: [0.6, 0.04, 0.8], lf: [0.35, -0.1, -22], rf: [-0.3, 0.14, -78] },
	arma: { face: 2, hp: [-0.1, -0.12, 0.02], hr: [-60, -3, 5], c: [-12, -5, 4], k: [-58, 3, 8], rn: [-0.46, 1.56, 0.12], rd: [0.8, 0.56, 0.1], ln: [0.35, 1.13, 0.2], ld: [0.62, 0.05, 0.78], lf: [0.46, 0.12, -34], rf: [-0.34, -0.08, -74] },
	golpe: { face: 2, hp: [0.14, -0.15, 0], hr: [-38, 14, -4], c: [4, 16, -2], k: [-38, 0, -7], rn: [0.62, 0.92, 0.3], rd: [0.97, 0.1, 0.08], ln: [0.5, 1.1, -0.2], ld: [0.88, 0.04, -0.47], lf: [0.5, 0.1, -12], rf: [-0.56, -0.08, -58], rh: 30 },
	fim: { face: 1, hp: [0.03, -0.09, 0], hr: [-46, 8, -2], c: [8, 11, 2], k: [-46, 13, 3], rn: [0.33, 0.84, 0.42], rd: [0.95, -0.2, 0.18], ln: [0.36, 1.2, 0.08], ld: [0.84, 0.05, 0.54], lf: [0.36, -0.08, -18], rf: [-0.33, 0.14, -76] },
	defende: { face: 1, hp: [-0.03, -0.25, 0.02], hr: [-52, 14, 0], c: [-4, 17, 0], k: [-62, 10, 5], rn: [-0.38, 0.86, 0.46], rd: [0.74, 0.56, 0.34], ln: [0.29, 1.06, 0.42], ld: [0.4, 0.06, 0.91], lf: [0.38, -0.1, -30], rf: [-0.36, 0.14, -84] },
	gesto: { face: 2, hp: [0, -0.02, 0], hr: [-60, -3, 3], c: [-6, -6, -4], k: [-64, -10, -4], rn: [-0.28, 1.79, 0.16], rd: [0.84, 0.54, 0.02], ln: [0.42, 1.02, -0.06], ld: [0.88, -0.1, -0.46], lf: [0.2, -0.08, -30], rf: [-0.18, 0.12, -84] },
	apanha: { face: 3, hp: [-0.15, -0.08, 0.02], hr: [-54, -14, 9], c: [-6, -16, 8], k: [-58, -20, 17], rn: [-0.46, 0.96, 0.36], rd: [0.84, 0.5, 0.2], ln: [0.25, 1.32, 0.06], ld: [0.8, 0.3, 0.52], lf: [0.5, 0.1, -22], rf: [-0.3, -0.04, -76], lu: 0.24, lh: -30 },
	vence: { face: 4, hp: [0.03, -0.012, 0], hr: [-68, 0, 5], c: [-2, 0, -7], k: [-78, 3, 6], rn: [-0.33, 1.33, 0.1], rd: [0.9, 0.24, -0.34], ln: [0.31, 0.9, 0.12], ld: [0.62, 0.03, 0.78], lf: [0.15, 0.02, -40], rf: [-0.12, 0.06, -92] }
};
/** The same eight for who fights with a staff in both hands. rs: how much of the staff is above the right fist, in meters.
 *  ls: how far up the staff (or down, when negative) the left fist closes; without it the left hand is free, and goes where ln says. */
export const CAJADO = {
	pronto: { face: 1, hp: [-0.02, -0.06, 0], hr: [-50, 5, 0], c: [-8, 6, 0], k: [-48, 8, -4], rn: [-0.15, 0.96, 0.36], rd: [0.68, 0.73, 0.06], rs: 0.96, ls: 0.46, ld: [0.2, 0.1, 0.9], lf: [0.27, -0.1, -22], rf: [-0.25, 0.14, -78] },
	arma: { face: 1, hp: [-0.12, -0.12, 0.02], hr: [-62, -4, 5], c: [-10, -7, 4], k: [-56, 2, 8], rn: [-0.4, 1.27, 0.3], rd: [-0.36, 0.92, 0.08], rs: 0.86, ls: -0.34, ld: [-0.6, -0.4, 0.6], lf: [0.42, 0.12, -30], rf: [-0.34, -0.06, -74] },
	golpe: { face: 2, hp: [0.12, -0.15, 0], hr: [-40, 12, -4], c: [2, 14, -2], k: [-38, -2, -7], rn: [0.26, 1.12, 0.32], rd: [0.96, 0.24, -0.06], rs: 0.98, ls: 0.36, ld: [0.3, -0.2, 0.9], lf: [0.46, 0.1, -12], rf: [-0.52, -0.08, -58], rh: 30 },
	fim: { face: 1, hp: [0.03, -0.09, 0], hr: [-46, 7, -2], c: [6, 10, 2], k: [-46, 10, 3], rn: [0.08, 0.9, 0.4], rd: [0.9, 0.42, 0.06], rs: 0.98, ls: 0.34, ld: [0.6, -0.2, 0.75], lf: [0.32, -0.08, -18], rf: [-0.29, 0.14, -76] },
	defende: { face: 1, hp: [-0.05, -0.22, 0.02], hr: [-52, 10, 0], c: [-4, 13, 0], k: [-58, 8, 5], rn: [0.2, 0.8, 0.4], rd: [0.14, 0.98, 0.02], rs: 0.84, ls: 0.42, ld: [0.5, 0.0, 0.85], lf: [0.34, -0.1, -30], rf: [-0.33, 0.14, -84] },
	gesto: { face: 2, hp: [0, -0.02, 0], hr: [-60, -3, 3], c: [-6, -6, -4], k: [-60, -10, -4], rn: [-0.34, 1.5, 0.24], rd: [0.1, 0.99, 0.02], rs: 0.72, ln: [0.2, 1.2, 0.2], ld: [-0.6, 0.35, 0.5], lb: [0.3, 0.9, 0.2], lf: [0.17, -0.08, -30], rf: [-0.15, 0.12, -84] },
	apanha: { face: 3, hp: [-0.15, -0.08, 0.02], hr: [-54, -14, 9], c: [-6, -16, 8], k: [-58, -20, 17], rn: [-0.44, 1.04, 0.34], rd: [-0.52, 0.85, 0.08], rs: 0.86, ln: [0.28, 1.3, 0.1], ld: [0.8, 0.3, 0.4], lf: [0.46, 0.1, -22], rf: [-0.28, -0.04, -76], lu: 0.22, lh: -30 },
	vence: { face: 4, hp: [0.03, -0.012, 0], hr: [-68, 0, 5], c: [-2, 0, -7], k: [-76, 2, 6], rn: [-0.32, 1.12, 0.26], rd: [0.03, 1, 0], rs: 0.52, ln: [0.29, 0.97, 0.0], ld: [-0.75, -0.25, 0.35], lb: [0.2, 0.5, 0.8], lf: [0.13, 0.02, -40], rf: [-0.11, 0.06, -92] }
};
/** Cheats a drawing takes: the head is bigger and sits lower than on the measured body, the shoulders wider, the shield smaller and thinner. */
export const DESENHO = { cabeca: 1.18, pescoco: 0.97, ombros: 1.14, escudo: 0.88, fino: 0.7 };
/** The camera looks a little from above: that is what puts one foot lower than the other in the picture. In degrees. */
export const DE_CIMA = 7;
