// What the body does. A pose is a handful of numbers: where the hands and feet go (from each shoulder, from each
// foot's own place), how the trunk leans, the weapon's angle. Between two marks each number goes on its own.
//
// x y root · pz hips down · pr cr hr lean of hips, chest, head · yaw turn · n* near arm, f* far arm (x y place, b elbow)
// fn* near foot, ff* far foot (x y r) · wa weapon's angle (0 = to the right, -90 = up) · g2 the other hand holds too
// ex expression (1 closed, 2 shout, 3 pain, 4 joy, 5 worry, 6 resolve)

export const BASE = { x: 0, y: 0, pz: 0, pr: 0, cr: 0, hr: 0, yaw: 0, breath: 0, foot: 1, fnx: 0, fny: 0, fnr: 0, ffx: 0, ffy: 0, ffr: 0, nk: -1, fk: -1, nx: 60, ny: 430, nb: 1, nl: 1, fx: 90, fy: 420, fb: 1, wa: -60, g2: 0, gd: 1, ex: 0, wind: 0, draw: 0, arrow: 0, shield: 0.84, sa: 0, behind: 0, flip: 0, trail: 0, glow: 0, dark: 0, zoom: 0 };

/** How each kind of weapon is carried. */
export const GUARDA = {
	nada: { nx: 70, ny: 430, fx: 80, fy: 425, fnx: -10, ffx: 14, pz: 4 },
	espada: { nx: 120, ny: 325, wa: -50, fx: 130, fy: 285, fnx: -70, ffx: 70, pz: 26, cr: 2 },
	machado: { nx: 40, ny: 385, wa: -57, g2: 1, fnx: -70, ffx: 70, pz: 26, cr: 2 },
	lanca: { nx: -60, ny: 360, wa: -15, g2: 1, fnx: -80, ffx: 80, pz: 34, cr: 3 },
	cajado: { nx: -80, ny: 330, wa: -86, fx: 100, fy: 380, fnx: -30, ffx: 34, pz: 10, behind: 0 },
	arco: { arco: 1, nx: 90, ny: 400, fx: 190, fy: 330, wa: 24, fnx: -60, ffx: 60, pz: 18 },
	besta: { nx: 60, ny: 330, wa: 14, g2: 1, fnx: -60, ffx: 60, pz: 20, cr: 2 }
};
const COM_ESCUDO = { fx: 170, fy: 215 };
export const guarda = (kind, shield) => ({ ...BASE, ...GUARDA[kind], ...(shield && !['machado', 'lanca', 'arco', 'besta'].includes(kind) ? COM_ESCUDO : {}) });

const E = { out: (k) => 1 - (1 - k) ** 3, in: (k) => k ** 3, io: (k) => k * k * (3 - 2 * k), back: (k) => 1 + 2.2 * (k - 1) ** 3 + 1.2 * (k - 1) ** 2, line: (k) => k, snap: (k) => 1 - (1 - k) ** 5 };
const HARD = new Set(['ex', 'behind', 'flip', 'arrow', 'trail']); // these change at once

/** Marks into one track for each number, from the guard and back to it. */
function tracks(marks, rest) {
	const out = {}, end = marks[marks.length - 1].t;
	for (const m of marks) for (const k in m) if (k in BASE) (out[k] ??= [[0, rest[k], 'io']]).push([m.t, m[k], m.e ?? 'io']);
	for (const k in out) { const l = out[k][out[k].length - 1]; if (l[0] < end) out[k].push([end, rest[k], 'io']); }
	return { out, end };
}
const value = (tr, t, hard) => {
	for (let i = 1; i < tr.length; i++) if (t < tr[i][0]) { if (hard) return tr[i - 1][1]; const [a, v] = tr[i - 1], [b, w, e] = tr[i]; return v + (w - v) * E[e]((t - a) / (b - a)); }
	return tr[tr.length - 1][1];
};
const BACK = (t) => ({ t, back: true });

// Each attack: its marks, when it lands, and what else happens (page.js knows the names).
const golpes = {
	nada: { marks: [{ t: 0.2, x: -30, cr: -14, yaw: -0.7, nx: -40, ny: 170, fx: 190, fy: 190, pz: 40, ex: 6 }, { t: 0.32, e: 'in', x: 340, cr: 16, yaw: 0.9, nx: 480, ny: 20, fx: 40, fy: 260, pz: 70, fnx: -170, fnr: 14, ffx: 130, ex: 2 }, { t: 0.5, nx: 470 }, { t: 0.95 }], hits: [0.32] },
	espada: { marks: [{ t: 0.24, e: 'out', x: -50, cr: -15, yaw: -0.9, hr: 6, nx: -110, ny: -150, nb: -1, wa: -140, pz: 58, fx: 230, fy: 150, fnx: -90, ex: 6 }, { t: 0.31, nx: -124, nb: -1, wa: -148, trail: 1 }, { t: 0.42, e: 'in', nb: 1, x: 350, cr: 19, yaw: 0.9, hr: -8, nx: 430, ny: 90, wa: 16, pz: 96, fnx: -190, fnr: 16, ffx: 150, fx: 10, fy: 330, ex: 2 }, { t: 0.54, e: 'out', nx: 270, ny: 400, wa: 98, cr: 27, x: 372, trail: 0 }, { t: 0.76, nx: 262, ny: 404, wa: 102, x: 372, cr: 26, yaw: 0.9, pz: 92, fnx: -190, ffx: 150, fx: 14, fy: 330, ex: 6 }, { t: 1.2 }], hits: [0.43] },
	machado: { marks: [{ t: 0.42, e: 'out', x: -40, cr: -17, yaw: -0.6, hr: 8, nx: -80, ny: -90, nb: -1, fb: -1, wa: -126, gd: -0.5, pz: 6, fnx: -90, ex: 6 }, { t: 0.52, wa: -136, ny: -104, nb: -1, fb: -1, gd: -0.5, trail: 1 }, { t: 0.65, e: 'in', nb: 1, fb: 1, x: 300, cr: 28, yaw: 0.7, hr: -12, nx: 390, ny: 210, wa: 36, gd: -0.5, pz: 150, fnx: -200, fnr: 18, ffx: 170, ex: 2 }, { t: 0.72, trail: 0, wa: 40 }, { t: 1, x: 300, cr: 26, yaw: 0.7, nx: 384, ny: 218, wa: 39, gd: -0.5, pz: 142, fnx: -200, ffx: 170, ex: 6 }, { t: 1.5 }], hits: [0.65], heavy: true },
	lanca: { marks: [{ t: 0.28, e: 'out', x: -70, cr: -11, yaw: -0.8, nx: -230, ny: 210, wa: -5, pz: 66, fnx: -100, ex: 6 }, { t: 0.36, nx: -240, trail: 1 }, { t: 0.45, e: 'in', x: 300, cr: 13, yaw: 0.9, nx: 230, ny: 220, wa: -1, gd: 0.7, pz: 120, fnx: -260, fnr: 20, ffx: 190, ex: 2 }, { t: 0.55, trail: 0 }, { t: 0.66, x: 306, cr: 13, yaw: 0.9, nx: 226, ny: 222, wa: -1, gd: 0.7, pz: 118, fnx: -260, ffx: 190, ex: 6 }, { t: 1.1 }], hits: [0.45] },
	cajado: { marks: [{ t: 0.4, e: 'out', nx: -60, ny: 130, wa: -84, fx: 230, fy: 110, cr: -8, hr: -5, pz: -4, ex: 1, glow: 1, wind: 1 }, { t: 0.72, nx: -70, ny: 110, wa: -90, cr: -11, ex: 1, glow: 1, wind: 1.4, fx: 200, fy: 90 }, { t: 0.86, e: 'in', x: 70, nx: 350, ny: 40, wa: -42, fx: 400, fy: 60, cr: 12, yaw: 0.8, pz: 60, fnx: -110, ffx: 110, ex: 2, glow: 0, wind: 2 }, { t: 1.15, x: 60, nx: 340, ny: 50, wa: -44, fx: 390, fy: 66, cr: 11, yaw: 0.8, pz: 54, fnx: -110, ffx: 110, ex: 6, wind: 0.6 }, { t: 1.65 }], cast: [0.86], hits: [1.12] },
	arco: { marks: [{ t: 0.3, e: 'out', fx: 420, fy: -40, wa: -3, nx: 420, ny: -10, yaw: -0.4, ex: 6, arrow: 1, fnx: -90, ffx: 100, cr: -2 }, { t: 0.42, nx: 420, ny: -16, arrow: 1 }, { t: 0.85, e: 'io', fx: 486, fy: -52, wa: -4, nx: 96, ny: -78, nb: -1, nl: 0.78, draw: 1, yaw: -1, cr: -7, hr: 2, ex: 6, arrow: 1 }, { t: 1.05, nx: 88, ny: -80, nb: -1, nl: 0.78, draw: 1, fx: 488, fy: -54, wa: -4, arrow: 1 }, { t: 1.09, e: 'snap', draw: 0, nx: -10, ny: -96, nb: -1, nl: 0.7, arrow: 0, cr: -9, ex: 6 }, { t: 1.4, fx: 484, fy: -50, wa: -4, nx: -20, ny: -80, nb: -1, nl: 0.7, yaw: -1, cr: -8 }, { t: 1.9 }], shot: [1.06], hits: [1.2] },
	besta: { marks: [{ t: 0.32, e: 'out', nx: 150, ny: 40, wa: -2, gd: 0.9, yaw: 0.3, cr: 3, hr: 4, pz: 44, fnx: -90, ffx: 100, ex: 6 }, { t: 0.62, nx: 150, ny: 36, wa: -2, gd: 0.9 }, { t: 0.66, e: 'snap', nx: 96, ny: 20, wa: -11, cr: -6, x: -26, gd: 0.9, ex: 6 }, { t: 0.95, nx: 140, ny: 60, wa: -3, x: 0, cr: 2 }, { t: 1.3, nx: 120, ny: 330, wa: 48, g2: 0, fx: 90, fy: 470, cr: 16, hr: 12 }, { t: 1.55, nx: 120, ny: 330, wa: 48, g2: 0, fx: -10, fy: 340, cr: 10, hr: 10 }, { t: 1.95 }], shot: [0.63], hits: [0.74] }
};

const especiais = {
	espada_brasa: { marks: [{ t: 0.5, e: 'out', nx: 330, ny: 90, wa: -84, cr: -3, pz: 30, ex: 1, glow: 1, dark: 1, zoom: 0.5, wind: 1.6, fx: 60, fy: 250 }, { t: 0.95, nx: 330, ny: 66, wa: -86, ex: 1, glow: 1, dark: 1, zoom: 1, wind: 2.4 }, { t: 1.08, nx: -130, ny: 40, nb: -1, wa: -186, cr: -16, x: 60, ex: 6, trail: 1, dark: 1, zoom: 1 }, { t: 1.2, e: 'in', nb: 1, x: 330, nx: 470, ny: 40, wa: 4, cr: 14, pz: 90, fnx: -180, ffx: 140, ex: 2 }, { t: 1.38, e: 'out', nx: 180, ny: 420, wa: 120, cr: 22, x: 350, pz: 130 }, { t: 1.56, e: 'in', y: -120, nx: 330, ny: -330, wa: -62, cr: -12, pz: 0, x: 370, fnx: -60, ffx: 70 }, { t: 1.78, e: 'out', y: -430, nx: -90, ny: -190, nb: -1, wa: -142, cr: -20, x: 390, fny: -60, fnr: 40, ffy: -120, ffr: 20, ffx: 120, zoom: 1.2 }, { t: 1.86, y: -440, wa: -150, nb: -1 }, { t: 2, e: 'in', nb: 1, y: 0, x: 480, nx: 360, ny: 270, wa: 44, cr: 30, pz: 190, fnx: -230, fnr: 22, fny: 0, ffy: 0, ffr: 0, ffx: 180, ex: 2, glow: 1, dark: 1 }, { t: 2.08, trail: 0 }, { t: 2.6, x: 480, nx: 354, ny: 276, wa: 47, cr: 27, pz: 176, fnx: -230, ffx: 180, ex: 6, glow: 0.5, dark: 0.4, zoom: 0.4, wind: 1 }, { t: 3.2 }], hits: [1.2, 1.56, 2], big: 2, fx: 'brasa' },
	machado_gelo: { marks: [{ t: 0.35, e: 'out', nx: 40, ny: -370, nb: -1, wa: -90, g2: 0, fx: 200, fy: 200, ex: 6, glow: 1, dark: 1, zoom: 0.6, trail: 1, pz: 10, wind: 1.5 }, { t: 1.15, e: 'io', nx: 60, ny: -390, nb: -1, wa: -90 - 1080, g2: 0, fx: 220, fy: 160, ex: 2, glow: 1, dark: 1, zoom: 1, pz: 0, wind: 3 }, { t: 1.4, e: 'out', y: -400, x: 190, nx: -80, ny: -120, nb: -1, fb: -1, wa: -1210, g2: 1, gd: -0.5, cr: -20, fny: -80, fnr: 40, ffy: -140, ffr: 20, glow: 1, dark: 1, zoom: 1.2 }, { t: 1.5, y: -405, wa: -1218, nb: -1, fb: -1, g2: 1, gd: -0.5 }, { t: 1.64, e: 'in', nb: 1, fb: 1, y: 0, x: 330, nx: 390, ny: 230, wa: -1040, g2: 1, gd: -0.5, cr: 32, pz: 200, fnx: -230, fnr: 22, fny: 0, ffy: 0, ffr: 0, ffx: 190, ex: 2, glow: 1, dark: 1 }, { t: 1.72, trail: 0 }, { t: 2.4, x: 330, nx: 384, ny: 238, wa: -1037, g2: 1, gd: -0.5, cr: 30, pz: 188, fnx: -230, ffx: 190, ex: 6, glow: 0.5, dark: 0.5, zoom: 0.5 }, { t: 3.1, wa: -1080 - 57 }], hits: [1.66, 1.8], big: 1.64, fx: 'gelo' },
	cajado_sol: { marks: [{ t: 0.6, e: 'out', y: -60, nx: -60, ny: -150, nb: -1, wa: -84, fx: 210, fy: 120, ex: 1, glow: 1, dark: 1, zoom: 0.4, wind: 1.6, ffr: 18, fnr: 24, cr: -6, hr: -7, pz: 0, ffx: 40, fnx: -10 }, { t: 1.6, y: -220, nx: -70, ny: -190, nb: -1, wa: -86, fx: 260, fy: -60, ex: 1, glow: 1, dark: 1, zoom: 1, wind: 2.6, ffr: 26, fnr: 34, cr: -10, hr: -10, ffx: 46, fnx: -4 }, { t: 1.78, e: 'in', nb: 1, y: -190, x: 40, nx: 390, ny: -70, wa: -34, fx: 420, fy: 30, cr: 12, yaw: 0.9, ex: 2, glow: 1, dark: 1, zoom: 1.1, wind: 4 }, { t: 2.6, y: -170, x: 20, nx: 384, ny: -60, wa: -35, fx: 416, fy: 36, cr: 10, yaw: 0.9, ex: 2, glow: 1, dark: 1, zoom: 0.8, wind: 3 }, { t: 3, y: 0, pz: 90, cr: 14, ex: 6, dark: 0, zoom: 0, ffr: 0, fnr: 0 }, { t: 3.5 }], hits: [1.9, 2.1, 2.3, 2.5], big: 1.86, fx: 'sol' },
	arco_lua: { marks: [{ t: 0.3, e: 'out', pz: 130, cr: 14, fx: 260, fy: 260, ex: 6, dark: 0.6, zoom: 0.2 }, { t: 0.62, e: 'out', y: -360, x: -140, pz: 0, fx: 440, fy: -20, wa: 8, nx: 420, ny: 10, ffr: 24, fnr: 40, fny: -70, ffx: 70, ex: 6, arrow: 1, glow: 0.4, dark: 1, zoom: 0.8, wind: 2 }, { t: 1.15, y: -420, x: -150, fx: 486, fy: 20, wa: 9, nx: 96, ny: -70, nb: -1, nl: 0.78, draw: 1, yaw: -1, cr: -5, arrow: 1, glow: 1, dark: 1, zoom: 1.1, ffr: 24, fnr: 40, fny: -80, wind: 1.4 }, { t: 1.45, y: -424, x: -150, fx: 488, fy: 20, wa: 9, nx: 88, ny: -72, nb: -1, nl: 0.78, draw: 1, arrow: 1, glow: 1, dark: 1, zoom: 1.2 }, { t: 1.49, e: 'snap', draw: 0, nx: -10, ny: -90, nb: -1, nl: 0.7, arrow: 0, cr: -8, ex: 2, glow: 0.4 }, { t: 1.75, y: -380, x: -150, fx: 480, fy: 10, wa: 6, nx: -14, ny: -80, nb: -1, nl: 0.7 }, { t: 2.1, e: 'in', y: 0, x: -150, pz: 160, cr: 12, ffr: 0, fnr: 0, fny: 0, fx: 220, fy: 260, nx: 60, ny: 330, nb: 1, dark: 0.3, zoom: 0.2 }, { t: 2.8 }], shot: [1.46], hits: [1.72, 1.84, 1.96, 2.08], big: 1.72, fx: 'lua' }
};

const outras = (kind, shield) => ({
	defender: { marks: [{ t: 0.16, e: 'out', pz: 120, cr: 7, hr: 8, x: -10, fnx: -120, ffx: 100, ex: 6, ...(shield ? { fx: 290, fy: 70, nx: 20, ny: 300 } : { nx: 260, ny: 90, wa: -98, fx: 190, fy: 170 }) }, { t: 0.5, pz: 124, cr: 8 }, { t: 0.56, e: 'snap', x: -70, cr: -4, pz: 140, ex: 3, ...(shield ? { fx: 220, fy: 90 } : { nx: 200, ny: 100, wa: -106 }) }, { t: 0.95, x: -60, pz: 122, cr: 6, ex: 6, fnx: -120, ffx: 100, ...(shield ? { fx: 285, fy: 74, nx: 20, ny: 300 } : { nx: 255, ny: 92, wa: -98, fx: 190, fy: 170 }) }, { t: 1.4 }], block: [0.55] },
	apanhar: { marks: [{ t: 0.05, e: 'snap', x: -100, cr: -19, pr: -5, hr: -14, yaw: -0.8, ex: 3, nx: 40, ny: 340, fx: 260, fy: 170, g2: 0, pz: 20, fnx: -70, ffx: 40, ffr: -14 }, { t: 0.34, x: -118, cr: -12, hr: -4, ex: 3, ffr: 0, pz: 60, g2: 0 }, { t: 0.8 }], hurt: [0.03] },
	cair: { marks: [{ t: 0.06, e: 'snap', x: -80, cr: -18, hr: -14, ex: 3, g2: 0, fx: 240, fy: 190 }, { t: 0.5, x: -60, cr: 6, ex: 3, g2: 0 }, { t: 0.85, e: 'in', x: -40, pz: 390, cr: 26, hr: 22, fnx: -250, fnr: 52, ffx: 130, nx: 290, ny: 190, wa: 84, fx: 130, fy: 420, ex: 3, g2: 0, wind: 0 }, { t: 0.95, pz: 372, cr: 31 }, { t: 2.3, x: -40, pz: 376, cr: 29, hr: 24, fnx: -250, fnr: 52, ffx: 130, nx: 290, ny: 186, wa: 84, fx: 130, fy: 420, ex: 1, g2: 0 }, { t: 3 }], hurt: [0.03] },
	vencer: { marks: [{ t: 0.14, pz: 90, cr: 12, ex: 4, g2: 0 }, { t: 0.36, e: 'out', y: -170, pz: 0, cr: -8, hr: -8, nx: -50, ny: -440, nb: -1, wa: -84, fx: 210, fy: 120, ffr: 22, fnr: 30, ex: 4, g2: 0, wind: 1 }, { t: 0.56, e: 'in', y: 0, pz: 50, ffr: 0, fnr: 0, nx: -56, ny: -400, nb: -1, g2: 0 }, { t: 0.72, pz: 6, nx: -52, ny: -432, nb: -1, g2: 0 }, { t: 1.7, y: 0, pz: 10, cr: -5, hr: -8, nx: -52, ny: -432, nb: -1, wa: -86, fx: 200, fy: 150, ex: 4, g2: 0, wind: 0.4 }, { t: 2.2 }] },
	acenar: { marks: [{ t: 0.3, fx: 230, fy: -330, fb: -1, ex: 4, cr: -3, hr: -6, g2: 0 }, { t: 0.5, fx: 310, fy: -300, fb: -1, g2: 0 }, { t: 0.7, fx: 200, fy: -340, fb: -1, g2: 0 }, { t: 0.9, fx: 310, fy: -300, fb: -1, g2: 0 }, { t: 1.1, fx: 210, fy: -336, fb: -1, g2: 0 }, { t: 1.4, fx: 250, fy: -326, fb: -1, ex: 4, cr: -3, hr: -6, g2: 0 }, { t: 1.8 }] }
});

const wave = (t, p = 0) => Math.sin((t + p) * Math.PI * 2);
/** Loops, worked out at each moment: standing, walking, running. */
export function laco(name, t, rest) {
	const P = { ...rest };
	if (name === 'andar' || name === 'correr') {
		const run = name === 'correr', T = run ? 0.62 : 1.06, k = t / T, A = run ? 250 : 165, lift = run ? 190 : 78;
		const foot = (p) => { const s = ((k + p) % 1 + 1) % 1; if (s < 0.5) { const q = s * 2; return [A * (1 - 2 * q), 0, q > 0.72 ? (q - 0.72) * 110 : q < 0.12 ? -16 * (1 - q / 0.12) : 0]; } const q = (s - 0.5) * 2; return [-A + 2 * A * (q * q * (3 - 2 * q)), -lift * Math.sin(q * Math.PI) * (run && q < 0.5 ? 1.3 : 1), 44 * (1 - q) - 14 * q]; };
		const n = foot(0), f = foot(0.5), b = Math.abs(wave(k)), swing = wave(k, 0.25);
		Object.assign(P, { fnx: n[0] + 80, fny: n[1], fnr: n[2], ffx: f[0] - 90, ffy: f[1], ffr: f[2], pz: (run ? 46 : 16) + (run ? 34 : 14) * (1 - b), y: run ? -34 * b : 0, cr: (run ? 13 : 4) + swing, pr: swing * 1.5, yaw: -swing * (run ? 0.9 : 0.6), hr: run ? -7 : -2, wind: run ? 1.6 : 0.6, ex: 0 });
		const two = rest.g2 > 0.5; P.nx = (two ? rest.nx : 70) - swing * (two ? 26 : run ? 190 : 110); P.ny = (two ? rest.ny : run ? 300 : 400) - Math.abs(swing) * (run ? 60 : 24); P.wa = rest.wa + swing * (two ? 5 : 12);
		if (!two) { P.fx = 100 + swing * (run ? 190 : 110); P.fy = (run ? 300 : 400) - Math.abs(swing) * (run ? 60 : 24); }
		if (rest.arco) { P.fx = 130 + swing * 70; P.fy = 420; P.wa = 74 + swing * 6; } // the bow is carried low, along the leg
		return P;
	}
	const b = wave(t / 3.4), c = wave(t / 3.4, 0.18);
	Object.assign(P, { breath: b, pz: rest.pz + 5 + b * 5, hr: rest.hr + c * 1.3, cr: rest.cr + wave(t / 6.8) * 0.8, pr: wave(t / 6.8, 0.1) * 0.6, ny: rest.ny + c * 7, fy: rest.fy + wave(t / 3.4, 0.3) * 7, wa: rest.wa + c * 1.5, yaw: wave(t / 9) * 0.22 });
	if (t % 3.7 < 0.13 || (t % 11.1 > 0.26 && t % 11.1 < 0.38)) P.ex = 1; // a blink
	return P;
}

export function animacao(name, kind, weapon, shield) {
	const a = name === 'atacar' ? golpes[kind] : name === 'especial' ? especiais[weapon] : outras(kind, shield)[name];
	if (!a) return null;
	const rest = guarda(kind, shield), tr = tracks(a.marks, rest);
	const spun = a.marks.at(-1).wa; // a weapon that went around ends whole turns away from where it began
	return { ...a, name, end: tr.end, at(t) { const P = { ...rest }; for (const k in tr.out) P[k] = value(tr.out[k], t, HARD.has(k)); if (spun !== undefined && t >= tr.end) P.wa = rest.wa; const l = laco('parado', t, rest); P.breath = l.breath * 0.5; if (!('ex' in tr.out)) P.ex = l.ex; return P; } };
}
export const temEspecial = (weapon) => weapon in especiais;
