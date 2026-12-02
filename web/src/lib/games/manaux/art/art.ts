// Board art for Banco Manaux: the map in the middle, the pieces of the 3D landmarks,
// the corner pictures and the small icons. Plain SVG strings, drawn with {@html}.
/* eslint-disable @typescript-eslint/no-explicit-any */
const A: any = {};

// --- the map: Rio Negro and Rio Solimões meeting below Manaus (744 × 744) ---
// River edges, used to keep the city above the Negro and the forest between the rivers.
const lerp = (pts: number[][], x: number) => {
	for (let k = 1; k < pts.length; k++)
		if (x <= pts[k][0]) {
			const [x0, y0] = pts[k - 1],
				[x1, y1] = pts[k];
			return y0 + ((y1 - y0) * (x - x0)) / (x1 - x0);
		}
	return pts[pts.length - 1][1];
};
const negroTop = (x: number) =>
	lerp(
		[
			[0, 70],
			[400, 290],
			[744, 340]
		],
		x
	);
const negroBottom = (x: number) =>
	lerp(
		[
			[0, 200],
			[400, 380],
			[744, 440]
		],
		x
	);
const solTop = (x: number) =>
	lerp(
		[
			[0, 560],
			[420, 440],
			[744, 440]
		],
		x
	);
let seed = 7;
const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647;

let city = '';
for (let k = 0; k < 90; k++) {
	const x = 320 + rnd() * 410,
		w = 9 + rnd() * 16,
		h = 8 + rnd() * 14;
	const y = 12 + rnd() * (negroTop(x) - 40);
	if (x > 470 && x < 650 && y > 90 && y < 215) continue; // the theater's square
	const c = ['#3c4a45', '#4a5852', '#56635c', '#6b5a4a', '#7a6a58', '#5d6f78'][Math.floor(rnd() * 6)];
	city += `<rect x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${w.toFixed(1)}" height="${h.toFixed(1)}" rx="1.5" fill="${c}"/>`;
}
let forest = '';
const tree = (x: number, y: number, r: number) => {
	const c = ['#1f5a3a', '#2b6e45', '#174a30', '#2f7a4b'][Math.floor(rnd() * 4)];
	forest += `<circle cx="${x.toFixed(1)}" cy="${y.toFixed(1)}" r="${r.toFixed(1)}" fill="${c}"/>`;
};
for (let k = 0; k < 160; k++) {
	const x = rnd() * 420,
		y = negroBottom(x) + 8 + rnd() * (solTop(x) - negroBottom(x) - 16);
	if (solTop(x) - negroBottom(x) > 20) tree(x, y, 6 + rnd() * 9);
}
for (let k = 0; k < 40; k++) {
	const x = rnd() * 330;
	const top = negroTop(x);
	if (top > 40) tree(x, rnd() * (top - 20), 5 + rnd() * 8);
}

const waves = (y0: number, color: string, from: number, to: number) => {
	let s = '';
	for (let x = from; x < to; x += 46)
		s += `<path d="M${x} ${y0} q8 -5 16 0 t16 0" fill="none" stroke="${color}" stroke-width="2" stroke-linecap="round"/>`;
	return s;
};

A.map = `<svg viewBox="0 0 744 744" width="744" height="744" aria-hidden="true">
    <rect width="744" height="744" fill="#16352a"/>
    <rect width="744" height="744" fill="#1a3d2f" opacity="0.6"/>
    ${forest}
    <path d="M0 70 C130 100 280 240 400 290 C520 330 640 340 744 340 L744 440 C640 440 520 420 400 380 C280 330 130 230 0 200 Z" fill="#2a1d14"/>
    <path d="M0 560 C150 540 300 470 420 440 C520 438 640 440 744 440 L744 540 C640 545 520 560 400 580 C260 605 120 660 0 680 Z" fill="#a98050"/>
    <path d="M0 70 C130 100 280 240 400 290 C520 330 640 340 744 340" fill="none" stroke="#c9b48a" stroke-width="3" opacity="0.5"/>
    <path d="M0 680 C120 660 260 605 400 580 C520 560 640 545 744 540" fill="none" stroke="#d9c39a" stroke-width="3" opacity="0.5"/>
    <g opacity="0.35">${waves(150, '#6b5642', 60, 380)}${waves(330, '#6b5642', 300, 740)}${waves(390, '#6b5642', 460, 740)}${waves(520, '#e6cfa0', 120, 400)}${waves(600, '#e6cfa0', 60, 300)}${waves(490, '#e6cfa0', 470, 740)}</g>
    <path d="M420 440 C520 436 640 444 744 438" fill="none" stroke="#5a4330" stroke-width="10" stroke-dasharray="2 14" stroke-linecap="round" opacity="0.8"/>
    ${city}
    <path d="M112 118 L96 84 L120 40 L320 30" fill="none" stroke="#8a8478" stroke-width="8" stroke-linecap="round" stroke-linejoin="round"/>
    <path d="M196 300 L206 330 L190 380" fill="none" stroke="#8a8478" stroke-width="8" stroke-linecap="round" stroke-linejoin="round"/>
    <rect x="474" y="96" width="172" height="116" rx="6" fill="#d9d2c3"/>
    <g fill="none" stroke="#2a2a2a" stroke-width="4" opacity="0.85">${[0, 1, 2, 3, 4, 5, 6].map((k) => `<path d="M478 ${110 + k * 15} q11 -8 22 0 t22 0 t22 0 t22 0 t22 0 t22 0 t22 0 t20 0"/>`).join('')}</g>
    <g font-family="Inter, sans-serif" font-style="italic" font-weight="600" fill="#e6d8bd" opacity="0.85">
      <text x="250" y="232" font-size="20" transform="rotate(27 250 232)">Rio Negro</text>
      <text x="120" y="610" font-size="20" fill="#3b2816" transform="rotate(-14 120 610)">Rio Solimões</text>
      <text x="520" y="476" font-size="16" fill="#f4efe6">Encontro das Águas</text>
      <text x="610" y="40" font-size="18" font-style="normal" font-weight="800" letter-spacing="3" fill="#f4efe6">MANAUS</text>
      <text x="78" y="330" font-size="12" fill="#b9d6bf">Ponte Rio Negro</text>
    </g>
  </svg>`;
A.mapPoints = { negroTop, negroBottom, solTop };

// --- landmarks that stand up on the map (cut-outs facing the camera) ---
A.teatro = `<svg viewBox="0 0 140 118" aria-hidden="true">
    <defs><pattern id="tiles" width="8" height="8" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
      <rect width="8" height="8" fill="#f2c230"/><rect width="4" height="4" fill="#2f9e5a"/><rect x="4" y="4" width="4" height="4" fill="#3a6ff0"/></pattern></defs>
    <g stroke="#3b2430" stroke-width="2" stroke-linejoin="round">
      <rect x="4" y="66" width="132" height="44" fill="#ee9fb2"/>
      <rect x="38" y="56" width="64" height="54" fill="#f6bccb"/>
      <path d="M34 57 L70 38 L106 57 Z" fill="#f6bccb"/>
      <rect x="50" y="30" width="40" height="12" fill="#efe3c8"/>
      <path d="M46 31 Q70 -6 94 31 Z" fill="url(#tiles)"/>
      <rect x="66" y="2" width="8" height="10" fill="#efe3c8"/>
      <rect x="0" y="108" width="140" height="8" fill="#d8cdb8"/>
    </g>
    <g fill="#ffffff" stroke="#3b2430" stroke-width="1">
      <rect x="44" y="70" width="5" height="34"/><rect x="56" y="70" width="5" height="34"/><rect x="79" y="70" width="5" height="34"/><rect x="91" y="70" width="5" height="34"/>
    </g>
    <path d="M64 104 V86 a6 6 0 0 1 12 0 V104 Z" fill="#6a3d2b"/>
    <g fill="#5a2f3e"><path d="M12 100 V86 a4 4 0 0 1 8 0 V100 Z"/><path d="M24 100 V86 a4 4 0 0 1 8 0 V100 Z"/><path d="M108 100 V86 a4 4 0 0 1 8 0 V100 Z"/><path d="M120 100 V86 a4 4 0 0 1 8 0 V100 Z"/></g>
  </svg>`;
A.samauma = `<svg viewBox="0 0 60 80" aria-hidden="true">
    <path d="M27 80 L29 44 L31 44 L33 80 Z M22 80 L30 62 L38 80 Z" fill="#6b4a2f"/>
    <ellipse cx="30" cy="30" rx="28" ry="16" fill="#2b6e45" stroke="#123222" stroke-width="2"/>
    <ellipse cx="22" cy="24" rx="14" ry="9" fill="#3a8a55"/><ellipse cx="40" cy="27" rx="12" ry="8" fill="#3a8a55"/>
  </svg>`;
A.acai = `<svg viewBox="0 0 50 80" aria-hidden="true">
    <path d="M24 80 C23 60 25 40 25 22" stroke="#7a6a4a" stroke-width="3" fill="none"/>
    <g fill="none" stroke="#2f7a4b" stroke-width="3.5" stroke-linecap="round">
      <path d="M25 22 C15 16 8 20 3 28"/><path d="M25 22 C35 16 42 20 47 28"/><path d="M25 22 C18 10 12 8 6 10"/><path d="M25 22 C32 10 38 8 44 10"/><path d="M25 22 C25 12 24 6 25 2"/>
    </g>
    <circle cx="27" cy="27" r="3" fill="#4a2a4a"/><circle cx="23" cy="28" r="2.5" fill="#4a2a4a"/>
  </svg>`;
A.recreio = `<svg viewBox="0 0 100 56" aria-hidden="true">
    <g stroke="#1d2b26" stroke-width="2" stroke-linejoin="round">
      <path d="M2 38 L98 38 L90 52 L10 52 Z" fill="#f4efe6"/>
      <rect x="14" y="22" width="70" height="16" fill="#f4efe6"/>
      <rect x="24" y="10" width="50" height="12" fill="#f4efe6"/>
      <path d="M20 22 L88 22 L84 18 L24 18 Z M30 10 L78 10 L74 6 L34 6 Z" fill="#e23d3d"/>
    </g>
    <rect x="4" y="42" width="90" height="4" fill="#3a6ff0"/>
    <g fill="#2c4a5a"><rect x="18" y="26" width="8" height="6"/><rect x="30" y="26" width="8" height="6"/><rect x="42" y="26" width="8" height="6"/><rect x="54" y="26" width="8" height="6"/><rect x="66" y="26" width="8" height="6"/></g>
    <g><path d="M28 14 q4 4 8 0" stroke="#f2c230" stroke-width="2.5" fill="none"/><path d="M40 14 q4 4 8 0" stroke="#3fbf6f" stroke-width="2.5" fill="none"/><path d="M52 14 q4 4 8 0" stroke="#ff8a5c" stroke-width="2.5" fill="none"/></g>
  </svg>`;
A.balsa = `<svg viewBox="0 0 110 44" aria-hidden="true">
    <g stroke="#1d2b26" stroke-width="2" stroke-linejoin="round">
      <path d="M2 30 L108 30 L102 42 L8 42 Z" fill="#5d6f78"/>
      <rect x="10" y="16" width="26" height="14" rx="2" fill="#e23d3d"/><rect x="36" y="20" width="12" height="10" fill="#c9c0ae"/>
      <rect x="54" y="18" width="22" height="12" rx="2" fill="#3a6ff0"/><rect x="76" y="21" width="9" height="9" fill="#c9c0ae"/>
      <rect x="90" y="8" width="12" height="22" fill="#f4efe6"/>
    </g>
    <rect x="92" y="12" width="8" height="5" fill="#2c4a5a"/>
  </svg>`;

// --- pieces of the 3D landmarks (flat shapes that stand up on the board) ---
A.dome = `<svg viewBox="0 0 48 32" preserveAspectRatio="none" aria-hidden="true">
    <defs><pattern id="dtiles" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
      <rect width="6" height="6" fill="#f2c230"/><rect width="3" height="3" fill="#2f9e5a"/><rect x="3" y="3" width="3" height="3" fill="#3a6ff0"/></pattern></defs>
    <path d="M1 32 C1 8 47 8 47 32 Z" fill="url(#dtiles)" stroke="#3b2430" stroke-width="1"/>
    <path d="M1 32 C1 8 47 8 47 32" fill="none" stroke="#3b2430" stroke-width="1"/>
  </svg>`;
A.pediment = `<svg viewBox="0 0 60 14" preserveAspectRatio="none" aria-hidden="true"><path d="M0 14 L30 0 L60 14 Z" fill="#f6bccb" stroke="#3b2430" stroke-width="1.2"/><circle cx="30" cy="9" r="2.5" fill="#f2c230"/></svg>`;
A.cables = `<svg viewBox="0 0 200 72" preserveAspectRatio="none" aria-hidden="true"><g stroke="#f4efe6" stroke-width="1.2">${[16, 34, 52, 70, 88].map((d) => `<path d="M100 2 L${100 - d} 50 M100 2 L${100 + d} 50"/>`).join('')}</g></svg>`;

// --- corner pictures (122 × 122) ---
A.corner = {
	start: `<svg viewBox="0 0 122 122" aria-hidden="true">
      <rect width="122" height="122" fill="#a98050"/>
      <path d="M0 0 H72 C56 28 82 50 64 74 C50 94 72 108 62 122 H0 Z" fill="#2a1d14"/>
      <g fill="none" stroke-width="2" stroke-linecap="round" opacity="0.5"><path d="M14 30 q8 -5 16 0 t16 0" stroke="#6b5642"/><path d="M10 92 q8 -5 16 0 t16 0" stroke="#6b5642"/><path d="M82 40 q8 -5 16 0 t16 0" stroke="#e6cfa0"/><path d="M84 100 q8 -5 16 0 t16 0" stroke="#e6cfa0"/></g>
      <path d="M100 24 H38 M52 10 L38 24 L52 38" fill="none" stroke="#f2c230" stroke-width="7" stroke-linecap="round" stroke-linejoin="round"/>
    </svg>`,
	jam: `<svg viewBox="0 0 122 122" aria-hidden="true">
      <rect width="122" height="122" fill="#2f3634"/>
      <path d="M0 40 H122 M0 82 H122" stroke="#f4efe6" stroke-width="2" stroke-dasharray="10 8" opacity="0.5"/>
      <g stroke="#0b1311" stroke-width="2"><rect x="6" y="48" width="30" height="22" rx="6" fill="#e23d3d"/><rect x="44" y="48" width="30" height="22" rx="6" fill="#f2c230"/><rect x="82" y="48" width="30" height="22" rx="6" fill="#5fb4e8"/>
      <rect x="14" y="8" width="30" height="22" rx="6" fill="#f4efe6"/><rect x="52" y="8" width="30" height="22" rx="6" fill="#3fbf6f"/><rect x="30" y="90" width="30" height="22" rx="6" fill="#ff8a5c"/><rect x="68" y="90" width="30" height="22" rx="6" fill="#c79bff"/></g>
      <rect x="98" y="4" width="16" height="36" rx="4" fill="#0b1311"/><circle cx="106" cy="13" r="4.5" fill="#e23d3d"/><circle cx="106" cy="31" r="4.5" fill="#3a3a3a"/>
    </svg>`,
	igarape: `<svg viewBox="0 0 122 122" aria-hidden="true">
      <rect width="122" height="122" fill="#1f4d3a"/>
      <path d="M40 0 C20 30 70 50 50 80 C38 98 60 110 56 122 H86 C90 108 70 96 80 80 C98 52 52 28 72 0 Z" fill="#2b5d6b"/>
      <g fill="none" stroke="#8fd3e8" stroke-width="2" stroke-linecap="round" opacity="0.6"><path d="M56 30 q6 -4 12 0"/><path d="M62 92 q6 -4 12 0"/></g>
      <g fill="#2f7a4b"><circle cx="14" cy="18" r="12"/><circle cx="104" cy="104" r="14"/><circle cx="106" cy="20" r="10"/><circle cx="16" cy="100" r="11"/></g>
      <g fill="#3a8a55"><circle cx="22" cy="12" r="7"/><circle cx="98" cy="98" r="8"/></g>
    </svg>`,
	bus: `<svg viewBox="0 0 122 122" aria-hidden="true">
      <rect width="122" height="122" fill="#2f3634"/>
      <path d="M0 96 H122" stroke="#f4efe6" stroke-width="2" stroke-dasharray="10 8" opacity="0.5"/>
      <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
        <rect x="14" y="22" width="94" height="56" rx="8" fill="#f2c230"/>
        <rect x="14" y="60" width="94" height="8" fill="#3a6ff0"/>
        <circle cx="34" cy="80" r="8" fill="#1d1d1d"/><circle cx="88" cy="80" r="8" fill="#1d1d1d"/>
      </g>
      <g fill="#2c4a5a"><rect x="22" y="30" width="16" height="16" rx="2"/><rect x="42" y="30" width="16" height="16" rx="2"/><rect x="62" y="30" width="16" height="16" rx="2"/><rect x="82" y="30" width="18" height="24" rx="2"/></g>
      <text x="61" y="16" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="11" fill="#f4efe6">CENTRO</text>
    </svg>`
};

// --- small icons for the special spaces (stroke, currentColor) ---
const ic = (d: string) =>
	`<svg viewBox="0 0 24 24" width="34" height="34" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${d}</svg>`;
A.icon = {
	boat: ic('<path d="M3 16l2 4h14l2-4H3z"/><path d="M6 16v-5h12v5"/><path d="M9 11V7h6v4"/><path d="M2 22c2-1 4-1 6 0s4 1 6 0 4-1 6 0"/>'),
	chip: ic(
		'<rect x="7" y="7" width="10" height="10" rx="1.5"/><path d="M9 3v4M15 3v4M9 17v4M15 17v4M3 9h4M3 15h4M17 9h4M17 15h4"/><path d="M10 12h4"/>'
	),
	news: ic('<path d="M4 5h13v14H6a2 2 0 0 1-2-2z"/><path d="M17 9h3v8a2 2 0 0 1-2 2"/><path d="M7 9h7M7 12h7M7 15h4"/>'),
	feira: ic(
		'<path d="M3 10l2-5h14l2 5"/><path d="M3 10c0 1.7 1.3 3 3 3s3-1.3 3-3c0 1.7 1.3 3 3 3s3-1.3 3-3c0 1.7 1.3 3 3 3s3-1.3 3-3"/><path d="M5 13v7h14v-7"/>'
	),
	lab: ic('<path d="M9 3h6M10 3v6l-5 9a2 2 0 0 0 2 3h10a2 2 0 0 0 2-3l-5-9V3"/><path d="M7.5 15h9"/>'),
	tag: ic('<path d="M3 12V4h8l10 10-8 8z"/><circle cx="7.5" cy="7.5" r="1.5"/>')
};

// A low skyline drawn faintly along the bottom of a neighborhood space.
A.skyline = `<svg viewBox="0 0 122 30" width="122" height="30" aria-hidden="true"><path d="M0 30 V18 h10 v-6 h8 v10 h6 V8 h10 v14 h8 v-8 h6 v-6 h8 v16 h10 V12 h8 v8 h10 V4 h8 v18 h10 v-6 h10 V30 Z" fill="currentColor"/></svg>`;

export const ART = A as {
	map: string;
	teatro: string;
	samauma: string;
	acai: string;
	recreio: string;
	balsa: string;
	dome: string;
	pediment: string;
	cables: string;
	corner: Record<string, string>;
	icon: Record<string, string>;
	skyline: string;
};
