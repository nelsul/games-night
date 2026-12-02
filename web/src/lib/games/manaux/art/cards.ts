// A small picture for each of the 30 cards (viewBox 0 0 160 90), in the same thick-outline
// style as the characters. The ids match api/games/manaux/board.go (Cards).

const O = 'stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round"';
const water = (y = 66, c = '#2a1d14') => `<path d="M0 ${y} q10 -5 20 0 t20 0 t20 0 t20 0 t20 0 t20 0 t20 0 t20 0 V90 H0 Z" fill="${c}"/>`;
const coin = (x: number, y: number, r = 9) =>
	`<circle cx="${x}" cy="${y}" r="${r}" fill="#f2c230" ${O}/><text x="${x}" y="${y + r * 0.42}" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="${r * 1.1}" fill="#7a5a00">$</text>`;

const art: Record<string, string> = {
	// ---- Notícia do Porto ----
	atraso: `${water()}
		<g ${O}><path d="M30 62 L110 62 L102 74 L38 74 Z" fill="#5d6f78"/><rect x="44" y="50" width="24" height="12" fill="#e23d3d"/><rect x="74" y="52" width="20" height="10" fill="#3a6ff0"/></g>
		<g ${O}><circle cx="128" cy="30" r="18" fill="#f4efe6"/><path d="M128 30 V18 M128 30 L137 35" fill="none"/></g>`,
	carona: `${water(62)}
		<g ${O}><path d="M40 58 L120 58 L108 70 L46 70 Z" fill="#f4efe6"/><path d="M70 58 L80 46 L100 46 L104 58 Z" fill="#8fd3e8"/></g>
		<path d="M10 66 h22 M14 74 h18 M20 58 h14" stroke="#f4efe6" stroke-width="3" stroke-linecap="round"/>
		<path d="M126 30 h22 m-8 -8 l8 8 l-8 8" fill="none" stroke="#f2c230" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>`,
	onibus: `<rect x="0" y="70" width="160" height="20" fill="#3a3f3d"/>
		<g ${O}><rect x="30" y="26" width="90" height="44" rx="8" fill="#f2c230"/><rect x="30" y="56" width="90" height="6" fill="#3a6ff0"/><circle cx="50" cy="72" r="7" fill="#1d1d1d"/><circle cx="100" cy="72" r="7" fill="#1d1d1d"/></g>
		<g fill="#2c4a5a"><rect x="38" y="33" width="14" height="13" rx="2"/><rect x="56" y="33" width="14" height="13" rx="2"/><rect x="74" y="33" width="14" height="13" rx="2"/><rect x="94" y="33" width="18" height="20" rx="2"/></g>
		<circle cx="138" cy="26" r="13" fill="#e23d3d" ${O}/><text x="138" y="32" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="17" fill="#fff">?</text>`,
	parintins: `<path d="M0 0 H80 V90 H0 Z" fill="#e23d3d"/><path d="M80 0 H160 V90 H80 Z" fill="#3a6ff0"/>
		<g ${O}><path d="M50 22 C52 32 60 36 66 36 M110 22 C108 32 100 36 94 36" fill="none" stroke-width="6"/><path d="M50 22 C52 32 60 36 66 36 M110 22 C108 32 100 36 94 36" fill="none" stroke="#e6d3a3" stroke-width="3"/>
		<ellipse cx="80" cy="50" rx="18" ry="22" fill="#f4efe6"/></g>
		<path d="M80 36 l3 7 7 1 -5 5 1 7 -6 -3 -6 3 1 -7 -5 -5 7 -1 z" fill="#f2c230" stroke="#0b1311" stroke-width="1.5"/>
		<circle cx="73" cy="54" r="2.2" fill="#0b1311"/><circle cx="87" cy="54" r="2.2" fill="#0b1311"/>`,
	show: `<rect width="160" height="90" fill="#1b1430"/><path d="M0 72 H160 V90 H0 Z" fill="#e6cfa0"/>
		<g ${O}><rect x="40" y="46" width="80" height="26" fill="#3b2f55"/><path d="M36 46 H124 L118 38 H42 Z" fill="#ff5fa2"/></g>
		<path d="M50 0 L64 46 M110 0 L96 46" stroke="#f2c230" stroke-width="7" opacity="0.35"/>
		<g fill="#f4efe6" ${O}><circle cx="30" cy="30" r="5"/><path d="M35 30 V14 l10 -3 v14" fill="none"/><circle cx="130" cy="24" r="5"/><path d="M135 24 V10" fill="none"/></g>`,
	aeroporto: `<rect width="160" height="90" fill="#8fd3e8"/><g fill="#2f7a4b"><circle cx="20" cy="84" r="16"/><circle cx="50" cy="88" r="14"/><circle cx="140" cy="86" r="18"/></g>
		<g ${O}><path d="M38 62 L132 30 L138 36 L120 46 L124 68 L114 70 L104 52 L74 62 L74 72 L66 74 L62 64 L44 68 Z" fill="#f4efe6"/></g>
		<path d="M14 60 h18 M20 50 h12" stroke="#fff" stroke-width="3" stroke-linecap="round"/>`,
	chuva: `<rect width="160" height="90" fill="#5d6f78"/>${water(70, '#3a6c7e')}
		<g ${O}><path d="M44 46 C30 46 30 26 46 26 C48 12 72 10 76 24 C88 18 102 26 98 38 C110 38 110 54 98 54 L48 54 C40 54 38 46 44 46 Z" fill="#dfe6e8"/></g>
		<g stroke="#8fd3e8" stroke-width="3" stroke-linecap="round"><path d="M56 60 l-4 10 M72 60 l-4 10 M88 60 l-4 10"/></g>
		<g ${O}><circle cx="130" cy="30" r="15" fill="#f4efe6"/><path d="M130 30 V20 M130 30 h9" fill="none"/></g>`,
	reforma: `<rect y="70" width="160" height="20" fill="#3a3f3d"/>
		<g ${O}><path d="M40 72 L52 28 L64 72 Z" fill="#ff8a1f"/><rect x="34" y="70" width="36" height="6" fill="#ff8a1f"/>
		<rect x="84" y="40" width="60" height="12" fill="#f4efe6"/><rect x="88" y="52" width="6" height="22" fill="#5d6f78"/><rect x="134" y="52" width="6" height="22" fill="#5d6f78"/></g>
		<path d="M46 50 h12 M44 60 h16" stroke="#fff" stroke-width="4"/>
		<path d="M92 40 l10 12 M108 40 l10 12 M124 40 l10 12" stroke="#e23d3d" stroke-width="4"/>`,
	catraia: `${water(58, '#2a1d14')}
		<g ${O}><path d="M30 56 L130 56 C124 70 40 70 30 56 Z" fill="#c9a27a"/><rect x="60" y="40" width="28" height="16" fill="#3fbf6f"/><path d="M56 40 H92 L88 34 H60 Z" fill="#f2c230"/></g>
		<path d="M114 30 L98 62" stroke="#6b4a2f" stroke-width="4" stroke-linecap="round"/>
		<path d="M134 26 h16 m-6 -6 l6 6 l-6 6" fill="none" stroke="#f2c230" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>`,
	embargo: `<g ${O}><rect x="40" y="18" width="80" height="60" fill="#dfe6e8"/><rect x="34" y="12" width="92" height="8" fill="#b9c4c7"/></g>
		<g fill="#2c4a5a"><rect x="50" y="28" width="12" height="10"/><rect x="74" y="28" width="12" height="10"/><rect x="98" y="28" width="12" height="10"/><rect x="50" y="48" width="12" height="10"/><rect x="98" y="48" width="12" height="10"/></g>
		<g transform="rotate(-12 80 50)"><rect x="22" y="40" width="116" height="20" rx="3" fill="#e23d3d" stroke="#0b1311" stroke-width="2.5"/><text x="80" y="55" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="13" letter-spacing="2" fill="#fff">EMBARGADO</text></g>`,
	// ---- Conversa de Feira ----
	cupuacu: `<g ${O}><path d="M30 50 H130 L120 80 H40 Z" fill="#c9a27a"/><ellipse cx="62" cy="46" rx="20" ry="14" fill="#8a5a3a"/><ellipse cx="98" cy="44" rx="20" ry="14" fill="#9b6a4a"/><ellipse cx="80" cy="36" rx="18" ry="13" fill="#7a4a2a"/></g>
		<path d="M40 60 H120 M44 70 H116" stroke="#8a6a4a" stroke-width="2"/>${coin(140, 24, 11)}`,
	tambaqui: `<g ${O}><ellipse cx="78" cy="48" rx="44" ry="26" fill="#5d6b62"/><path d="M118 48 L146 28 L146 68 Z" fill="#c23a2e"/><path d="M34 56 C46 70 100 74 116 58 C100 62 56 62 34 56 Z" fill="#2b2b2b"/></g>
		<circle cx="52" cy="42" r="4" fill="#f2c230" stroke="#0b1311" stroke-width="1.5"/>
		<g transform="rotate(-10 40 16)"><rect x="12" y="6" width="54" height="20" rx="4" fill="#f4efe6" stroke="#0b1311" stroke-width="2"/><text x="39" y="21" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="12" fill="#e23d3d">-50%</text></g>`,
	aniversario: `<g ${O}><rect x="44" y="46" width="72" height="32" rx="4" fill="#ff8a5c"/><rect x="50" y="30" width="60" height="18" rx="4" fill="#f4efe6"/></g>
		<path d="M44 58 q9 6 18 0 t18 0 t18 0 t18 0" fill="none" stroke="#f4efe6" stroke-width="3"/>
		<g stroke="#0b1311" stroke-width="2"><rect x="62" y="16" width="5" height="14" fill="#3a6ff0"/><rect x="78" y="16" width="5" height="14" fill="#3fbf6f"/><rect x="94" y="16" width="5" height="14" fill="#e23d3d"/></g>
		<g fill="#f2c230"><path d="M64.5 6 c3 4 3 7 0 9 c-3 -2 -3 -5 0 -9 Z"/><path d="M80.5 6 c3 4 3 7 0 9 c-3 -2 -3 -5 0 -9 Z"/><path d="M96.5 6 c3 4 3 7 0 9 c-3 -2 -3 -5 0 -9 Z"/></g>`,
	luz: `<g ${O}><rect x="18" y="20" width="70" height="30" rx="5" fill="#f4efe6"/><path d="M26 42 H80" fill="none"/></g>
		<path d="M30 54 q4 8 0 16 M50 54 q4 8 0 16 M70 54 q4 8 0 16" fill="none" stroke="#8fd3e8" stroke-width="3" stroke-linecap="round"/>
		<g ${O}><path d="M120 16 C102 16 98 40 110 50 V62 H130 V50 C142 40 138 16 120 16 Z" fill="#f2c230"/><rect x="110" y="62" width="20" height="10" fill="#b9c4c7"/></g>
		<path d="M116 40 l4 -6 l4 6 l-4 6 Z" fill="#ff8a1f"/>`,
	rifa: `<g transform="rotate(-8 80 45)"><path d="M26 22 H134 V40 a6 6 0 0 0 0 12 V70 H26 V52 a6 6 0 0 0 0 -12 Z" fill="#f2c230" ${O}/>
		<path d="M100 24 V68" stroke="#0b1311" stroke-width="2" stroke-dasharray="4 4"/>
		<text x="62" y="52" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="18" fill="#7a3a00">Nº 027</text>
		<path d="M117 36 l3 7 7 1 -5 5 1 7 -6 -3 -6 3 1 -7 -5 -5 7 -1 z" fill="#e23d3d"/></g>`,
	mutirao: `<g ${O}><circle cx="44" cy="40" r="12" fill="#a36a44"/><circle cx="80" cy="34" r="12" fill="#e8c9a8"/><circle cx="116" cy="40" r="12" fill="#7a4a2a"/>
		<path d="M26 84 C26 60 62 60 62 84 Z" fill="#3fbf6f"/><path d="M62 84 C62 54 98 54 98 84 Z" fill="#ff8a5c"/><path d="M98 84 C98 60 134 60 134 84 Z" fill="#7aa7ff"/></g>
		${coin(80, 12, 8)}`,
	acai: `<g ${O}><path d="M40 40 C40 66 120 66 120 40 Z" fill="#f4efe6" transform="rotate(24 80 50)"/></g>
		<path d="M96 70 C110 78 140 74 150 82 C130 88 100 88 84 80 Z" fill="#4a1a4a"/>
		<g fill="#6a2a6a" stroke="#0b1311" stroke-width="1.5"><circle cx="118" cy="66" r="4"/><circle cx="132" cy="72" r="3.5"/><circle cx="104" cy="74" r="3"/></g>
		<path d="M52 34 C60 24 72 26 80 30" fill="none" stroke="#4a1a4a" stroke-width="8" stroke-linecap="round"/>`,
	devolucao: `<g ${O}><rect x="28" y="26" width="84" height="54" rx="4" fill="#f4efe6"/><path d="M28 28 L70 56 L112 28" fill="none"/></g>
		${coin(118, 30, 12)}${coin(136, 50, 10)}${coin(110, 62, 9)}`,
	vaquinha: `<g ${O}><ellipse cx="78" cy="52" rx="42" ry="26" fill="#f4efe6"/><circle cx="118" cy="42" r="14" fill="#f4efe6"/><ellipse cx="126" cy="48" rx="8" ry="6" fill="#ff9fb0"/>
		<rect x="50" y="72" width="8" height="12" fill="#f4efe6"/><rect x="92" y="72" width="8" height="12" fill="#f4efe6"/><path d="M112 30 L108 22 M124 30 L128 22" fill="none"/></g>
		<g fill="#1d1d1d"><ellipse cx="62" cy="46" rx="9" ry="7"/><ellipse cx="88" cy="58" rx="7" ry="5"/></g>
		<rect x="70" y="26" width="16" height="4" rx="2" fill="#1d1d1d"/>${coin(78, 14, 8)}`,
	habeas: `<g ${O}><rect x="22" y="14" width="66" height="66" rx="4" fill="#5d6f78"/></g>
		<path d="M34 14 V80 M48 14 V80 M62 14 V80 M76 14 V80" stroke="#1d1d1d" stroke-width="5"/>
		<g ${O}><circle cx="118" cy="34" r="14" fill="#f2c230"/><circle cx="118" cy="34" r="5" fill="#5d6f78"/><path d="M118 48 V78 M118 66 h10 M118 74 h8" fill="none" stroke="#f2c230" stroke-width="6"/></g>`,
	// ---- Edital de P&D ----
	projeto: `<g ${O}><rect x="40" y="10" width="64" height="74" rx="4" fill="#f4efe6"/></g>
		<path d="M50 26 H94 M50 36 H94 M50 46 H80" stroke="#b9c4c7" stroke-width="4" stroke-linecap="round"/>
		<g transform="rotate(-14 110 62)"><circle cx="110" cy="62" r="20" fill="none" stroke="#3fbf6f" stroke-width="4"/><path d="M100 62 l7 7 l13 -14" fill="none" stroke="#3fbf6f" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/></g>`,
	bolsa: `<g ${O}><path d="M30 40 L80 20 L130 40 L80 60 Z" fill="#1d1d1d"/><path d="M52 50 V66 C66 76 94 76 108 66 V50" fill="#2b2b2b"/></g>
		<path d="M122 44 V64" stroke="#f2c230" stroke-width="3"/><circle cx="122" cy="68" r="5" fill="#f2c230"/>
		<g ${O}><path d="M16 84 L24 64 V54 H32 V64 L40 84 Z" fill="#39d0b8"/></g>`,
	hackathon: `<g ${O}><rect x="24" y="22" width="78" height="48" rx="4" fill="#1d2b26"/><path d="M14 70 H112 L106 78 H20 Z" fill="#b9c4c7"/></g>
		<text x="63" y="52" text-anchor="middle" font-family="ui-monospace, monospace" font-weight="800" font-size="18" fill="#39d0b8">&lt;/&gt;</text>
		<g ${O}><path d="M120 22 H148 V34 C148 46 134 50 134 50 C134 50 120 46 120 34 Z" fill="#f2c230"/><rect x="130" y="50" width="8" height="12" fill="#f2c230"/><rect x="122" y="62" width="24" height="8" fill="#c9a26b"/></g>`,
	startup: `<path d="M14 20 V78 H150" fill="none" stroke="#5d6f78" stroke-width="3"/>
		<path d="M20 30 L50 40 L74 34 L104 60 L140 72" fill="none" stroke="#e23d3d" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
		<g transform="rotate(130 120 30)" ${O}><path d="M120 10 C130 18 132 34 126 44 H114 C108 34 110 18 120 10 Z" fill="#f4efe6"/><path d="M114 44 L108 52 H116 Z M126 44 L132 52 H124 Z" fill="#e23d3d"/></g>`,
	patente: `<g ${O}><rect x="22" y="16" width="92" height="62" rx="4" fill="#f4efe6"/></g>
		<path d="M34 32 H102 M34 44 H90 M34 56 H96" stroke="#b9c4c7" stroke-width="4" stroke-linecap="round"/>
		<g ${O}><circle cx="122" cy="58" r="16" fill="#e23d3d"/><path d="M114 72 L110 88 L122 82 L134 88 L130 72" fill="#e23d3d"/></g>
		<text x="122" y="64" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="16" fill="#fff">®</text>`,
	visita: `<g ${O}><rect x="70" y="26" width="64" height="54" fill="#39d0b8"/><rect x="88" y="44" width="28" height="22" rx="2" fill="#0f3d36"/></g>
		<path d="M94 38 v6 M102 38 v6 M110 38 v6 M94 66 v6 M102 66 v6 M110 66 v6" stroke="#0b1311" stroke-width="2.5"/>
		<g ${O}><path d="M18 50 C18 30 54 30 54 50 Z" fill="#f2c230"/><rect x="14" y="48" width="44" height="6" rx="3" fill="#f2c230"/></g>
		<path d="M28 64 h20 m-6 -6 l6 6 l-6 6" fill="none" stroke="#f4efe6" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>`,
	auditoria: `<g fill="#5d6f78"><rect x="24" y="54" width="14" height="24"/><rect x="44" y="40" width="14" height="38"/><rect x="64" y="28" width="14" height="50"/></g>
		<g ${O}><circle cx="104" cy="40" r="22" fill="#dcecf2" fill-opacity="0.8"/><path d="M120 56 L142 78" stroke-width="8"/></g>
		<path d="M96 40 h16 M104 32 v16" stroke="#e23d3d" stroke-width="4" stroke-linecap="round"/>`,
	contrato: `<g ${O}><rect x="22" y="16" width="62" height="66" rx="4" fill="#f4efe6" transform="rotate(-6 53 49)"/><rect x="58" y="14" width="62" height="66" rx="4" fill="#f4efe6" transform="rotate(6 89 47)"/></g>
		<path d="M70 66 C80 56 88 70 98 60 C104 54 108 62 112 58" fill="none" stroke="#3a6ff0" stroke-width="3" stroke-linecap="round"/>
		<g ${O}><path d="M124 20 L146 42 L138 50 L116 28 Z" fill="#f2c230"/><path d="M116 28 L110 22 L118 20 Z" fill="#1d1d1d"/></g>`,
	incubadora: `<g ${O}><path d="M80 12 C104 12 116 44 116 58 C116 76 100 84 80 84 C60 84 44 76 44 58 C44 44 56 12 80 12 Z" fill="#f4efe6"/></g>
		<path d="M46 50 L56 44 L64 52 L74 42 L84 52 L94 42 L104 50 L114 46" fill="none" stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round"/>
		<g ${O}><rect x="66" y="22" width="28" height="22" rx="3" fill="#39d0b8"/></g>
		<path d="M72 20 v-6 M80 20 v-6 M88 20 v-6" stroke="#0b1311" stroke-width="2.5" stroke-linecap="round"/>
		<g fill="#f2c230"><path d="M24 24 l3 6 6 1 -4 4 1 6 -6 -3 -6 3 1 -6 -4 -4 6 -1 z"/><path d="M134 30 l2 4 4 1 -3 3 1 4 -4 -2 -4 2 1 -4 -3 -3 4 -1 z"/></g>`,
	promo: `<g ${O}><path d="M44 30 H108 L114 84 H38 Z" fill="#ff5fa2"/><path d="M60 30 C60 14 92 14 92 30" fill="none"/></g>
		<g transform="rotate(14 116 34)"><path d="M100 18 H140 L148 34 L140 50 H100 Z" fill="#f2c230" stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round"/><circle cx="106" cy="34" r="3" fill="#0b1311"/>
		<text x="126" y="39" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="13" fill="#7a3a00">50%</text></g>`
};

/** The card's picture as an <svg> string; it fills its box. */
export function cardArt(id: string): string {
	return `<svg viewBox="0 0 160 90" preserveAspectRatio="xMidYMid meet" aria-hidden="true">${art[id] ?? ''}</svg>`;
}
