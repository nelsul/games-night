// The characters people pick at the start, as flat SVG (viewBox 0 0 64 80): Manaus
// animals and folklore. The ids match api/games/manaux/board.go (Characters).
export interface Char {
	id: string;
	name: string;
	svg: string;
}

export const CHARS: Char[] = [
	{
		id: 'boto',
		name: 'Boto',
		svg: `
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <path d="M22 72 L12 79 L32 76 L50 79 L40 72 Z" fill="#e3789b"/>
      <path d="M23 73 C13 55 15 30 27 18 C33 12 42 12 46 18 C48 22 47 26 43 28 C39 31 41 41 41 53 C41 63 39 70 37 73 Z" fill="#f4a3bd"/>
      <path d="M44 19 C52 18 59 19 61 22 C59 25 52 26 44 26 Z" fill="#f4a3bd"/>
      <path d="M22 44 L10 50 L23 53 Z" fill="#e3789b"/>
    </g>
    <path d="M29 34 C30 46 30 58 31 68" fill="none" stroke="#fbd3e0" stroke-width="4" stroke-linecap="round"/>
    <circle cx="38" cy="21" r="2.2" fill="#0b1311"/>`
	},
	{
		id: 'sauim',
		name: 'Sauim',
		svg: `
    <path d="M42 66 C58 66 60 48 50 42" fill="none" stroke="#0b1311" stroke-width="8" stroke-linecap="round"/>
    <path d="M42 66 C58 66 60 48 50 42" fill="none" stroke="#7a5534" stroke-width="4" stroke-linecap="round"/>
    <g stroke="#0b1311" stroke-width="2.5">
      <ellipse cx="32" cy="60" rx="14" ry="16" fill="#8a6440"/>
      <ellipse cx="32" cy="50" rx="13" ry="10" fill="#f4efe6"/>
      <circle cx="17" cy="26" r="6" fill="#1d1d1d"/>
      <circle cx="47" cy="26" r="6" fill="#1d1d1d"/>
      <circle cx="32" cy="28" r="15" fill="#f4efe6"/>
      <ellipse cx="32" cy="30" rx="10" ry="12" fill="#1d1d1d"/>
    </g>
    <circle cx="28" cy="27" r="2.6" fill="#f2c230"/><circle cx="36" cy="27" r="2.6" fill="#f2c230"/>
    <circle cx="28" cy="27" r="1.1" fill="#0b1311"/><circle cx="36" cy="27" r="1.1" fill="#0b1311"/>
    <path d="M29 36 Q32 38 35 36" fill="none" stroke="#5a5a5a" stroke-width="1.5" stroke-linecap="round"/>`
	},
	{
		id: 'tucano',
		name: 'Tucano',
		svg: `
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <path d="M20 70 L18 79 L34 79 L30 70 Z" fill="#1d1d1d"/>
      <ellipse cx="25" cy="52" rx="14" ry="21" fill="#1d1d1d"/>
      <ellipse cx="29" cy="40" rx="9" ry="9" fill="#f4efe6"/>
      <circle cx="27" cy="27" r="11" fill="#1d1d1d"/>
      <path d="M35 22 C49 17 61 23 62 30 C57 35 46 36 35 33 Z" fill="#f39a2b"/>
      <path d="M57 26 C60 27 62 29 62 30 C59 32 57 32 55 32 Z" fill="#1d1d1d"/>
    </g>
    <path d="M37 27 C45 26 53 27 58 29" fill="none" stroke="#c76a10" stroke-width="1.5"/>
    <circle cx="30" cy="26" r="4.5" fill="#5fb4e8"/><circle cx="30" cy="26" r="1.8" fill="#0b1311"/>
    <path d="M20 79 L17 80 M30 79 L33 80" stroke="#f39a2b" stroke-width="3" stroke-linecap="round"/>`
	},
	{
		id: 'onca',
		name: 'Onça',
		svg: `
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <ellipse cx="32" cy="61" rx="15" ry="16" fill="#e8a93a"/>
      <circle cx="19" cy="18" r="6" fill="#f0b545"/>
      <circle cx="45" cy="18" r="6" fill="#f0b545"/>
      <circle cx="32" cy="32" r="16" fill="#f0b545"/>
      <ellipse cx="32" cy="40" rx="8" ry="6" fill="#f8ecd4"/>
    </g>
    <circle cx="19" cy="18" r="2.4" fill="#0b1311"/><circle cx="45" cy="18" r="2.4" fill="#0b1311"/>
    <path d="M29 36 L35 36 L32 39 Z" fill="#0b1311"/>
    <circle cx="26" cy="29" r="2.3" fill="#0b1311"/><circle cx="38" cy="29" r="2.3" fill="#0b1311"/>
    <g fill="none" stroke="#5a3a12" stroke-width="2">
      <circle cx="22" cy="58" r="3"/><circle cx="40" cy="55" r="3"/><circle cx="31" cy="68" r="3"/><circle cx="41" cy="67" r="2.5"/>
      <circle cx="21" cy="38" r="2"/><circle cx="43" cy="38" r="2"/><circle cx="32" cy="21" r="2"/>
    </g>`
	},
	{
		id: 'peixeboi',
		name: 'Peixe-boi',
		svg: `
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <ellipse cx="32" cy="76" rx="13" ry="4" fill="#7d8992"/>
      <ellipse cx="32" cy="52" rx="19" ry="24" fill="#8e9aa3"/>
      <ellipse cx="12" cy="54" rx="5" ry="10" fill="#7d8992" transform="rotate(25 12 54)"/>
      <ellipse cx="52" cy="54" rx="5" ry="10" fill="#7d8992" transform="rotate(-25 52 54)"/>
      <ellipse cx="32" cy="30" rx="14" ry="12" fill="#9ca8b0"/>
      <ellipse cx="32" cy="37" rx="9" ry="6" fill="#b4bec4"/>
    </g>
    <ellipse cx="32" cy="58" rx="10" ry="14" fill="#a7b2b9"/>
    <circle cx="26" cy="27" r="2" fill="#0b1311"/><circle cx="38" cy="27" r="2" fill="#0b1311"/>
    <circle cx="29" cy="36" r="1" fill="#0b1311"/><circle cx="35" cy="36" r="1" fill="#0b1311"/>`
	},
	{
		id: 'boi',
		name: 'Boi-bumbá',
		svg: `
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <path d="M14 48 L50 48 L57 77 L7 77 Z" fill="#f2c230"/>
      <path d="M8 6 C10 16 16 20 22 20 M56 6 C54 16 48 20 42 20" fill="none" stroke-width="7"/>
      <path d="M8 6 C10 16 16 20 22 20 M56 6 C54 16 48 20 42 20" fill="none" stroke="#e6d3a3" stroke-width="3.5"/>
      <rect x="15" y="38" width="34" height="14" rx="6" fill="#1d1d1d"/>
      <ellipse cx="32" cy="27" rx="11" ry="14" fill="#f4efe6"/>
      <ellipse cx="32" cy="37" rx="7" ry="5" fill="#e8c9b8"/>
    </g>
    <path d="M17 52 L13 76 M25 52 L23 76 M32 52 L32 76 M39 52 L41 76 M47 52 L51 76" stroke="#e23d3d" stroke-width="3"/>
    <path d="M21 52 L18 76 M43 52 L46 76" stroke="#3a6ff0" stroke-width="3"/>
    <path d="M32 17 L33.6 20.6 L37.5 21 L34.6 23.5 L35.4 27.3 L32 25.3 L28.6 27.3 L29.4 23.5 L26.5 21 L30.4 20.6 Z" fill="#e23d3d"/>
    <circle cx="27" cy="29" r="1.8" fill="#0b1311"/><circle cx="37" cy="29" r="1.8" fill="#0b1311"/>`
	},
	{
		id: 'arara',
		name: 'Arara',
		svg: `
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <path d="M28 58 L22 80 L30 80 L36 58 Z" fill="#e23d3d"/>
      <path d="M30 62 L27 80 L31 80 L34 62 Z" fill="#3a6ff0" stroke-width="1.5"/>
      <ellipse cx="32" cy="45" rx="13" ry="18" fill="#e23d3d"/>
      <path d="M22 34 C13 44 15 60 26 65 C31 55 30 43 22 34 Z" fill="#3a6ff0"/>
      <circle cx="34" cy="22" r="11" fill="#e23d3d"/>
      <ellipse cx="39" cy="22" rx="5" ry="6.5" fill="#f4efe6"/>
      <path d="M42 16 C53 16 56 27 47 33 C47 28 45 26 41 26 Z" fill="#efe3c8"/>
      <path d="M41 26 C45 27 47 30 47 33 C43 33 40 30 40 28 Z" fill="#1d1d1d"/>
    </g>
    <path d="M20 41 C17 47 18 53 22 58" fill="none" stroke="#f2c230" stroke-width="4" stroke-linecap="round"/>
    <path d="M22 45 C20 50 21 55 24 59" fill="none" stroke="#3fbf6f" stroke-width="2.5" stroke-linecap="round"/>
    <circle cx="37.5" cy="20" r="2" fill="#0b1311"/>
    <path d="M28 63 v4 M36 63 v4" stroke="#5a5a5a" stroke-width="3" stroke-linecap="round"/>`
	},
	{
		id: 'jacare',
		name: 'Jacaré',
		svg: `
    <path d="M42 70 C56 72 61 62 58 50" fill="none" stroke="#0b1311" stroke-width="9" stroke-linecap="round"/>
    <path d="M42 70 C56 72 61 62 58 50" fill="none" stroke="#4f7a3a" stroke-width="5" stroke-linecap="round"/>
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <ellipse cx="30" cy="57" rx="15" ry="20" fill="#4f7a3a"/>
      <ellipse cx="30" cy="60" rx="9" ry="14" fill="#c9d39a"/>
      <path d="M14 31 C14 19 38 16 44 24 L60 28 C63 32 61 37 56 37 L20 41 C15 39 14 35 14 31 Z" fill="#5e8c44"/>
      <circle cx="22" cy="21" r="5.5" fill="#5e8c44"/>
      <circle cx="32" cy="20" r="5.5" fill="#5e8c44"/>
    </g>
    <circle cx="22" cy="20" r="3" fill="#f2c230"/><circle cx="32" cy="19" r="3" fill="#f2c230"/>
    <rect x="21.2" y="17.5" width="1.6" height="5" rx="0.8" fill="#0b1311"/><rect x="31.2" y="16.5" width="1.6" height="5" rx="0.8" fill="#0b1311"/>
    <path d="M24 38.5 l2 3 l2 -3.2 M34 37.4 l2 3 l2 -3.2 M44 36.3 l2 3 l2 -3.2" fill="#ffffff" stroke="#ffffff" stroke-width="1.2" stroke-linejoin="round"/>
    <path d="M22 54 h16 M21 60 h18 M22 66 h16" stroke="#9aa66a" stroke-width="1.5"/>
    <circle cx="56" cy="30" r="1.2" fill="#0b1311"/>`
	},
	{
		id: 'preguica',
		name: 'Preguiça',
		svg: `
    <path d="M18 46 C8 52 8 62 12 70 M46 46 C56 52 56 62 52 70" fill="none" stroke="#0b1311" stroke-width="10" stroke-linecap="round"/>
    <path d="M18 46 C8 52 8 62 12 70 M46 46 C56 52 56 62 52 70" fill="none" stroke="#9b8466" stroke-width="6" stroke-linecap="round"/>
    <path d="M9 70 l-1 6 M12 71 l0 6 M15 70 l1 6 M49 70 l-1 6 M52 71 l0 6 M55 70 l1 6" stroke="#e8dcc5" stroke-width="2" stroke-linecap="round"/>
    <g stroke="#0b1311" stroke-width="2.5">
      <ellipse cx="32" cy="57" rx="15" ry="20" fill="#9b8466"/>
      <circle cx="32" cy="28" r="15" fill="#b39d7d"/>
      <ellipse cx="32" cy="31" rx="11" ry="9" fill="#e8dcc5"/>
    </g>
    <ellipse cx="26.5" cy="29" rx="4.5" ry="3" fill="#4a3a2a" transform="rotate(-15 26.5 29)"/>
    <ellipse cx="37.5" cy="29" rx="4.5" ry="3" fill="#4a3a2a" transform="rotate(15 37.5 29)"/>
    <circle cx="27" cy="29" r="1.5" fill="#f4efe6"/><circle cx="37" cy="29" r="1.5" fill="#f4efe6"/>
    <ellipse cx="32" cy="34" rx="2.5" ry="1.8" fill="#3a2a1a"/>
    <path d="M28 37 Q32 40 36 37" fill="none" stroke="#3a2a1a" stroke-width="1.5" stroke-linecap="round"/>`
	},
	{
		id: 'pirarucu',
		name: 'Pirarucu',
		svg: `
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <path d="M24 70 L16 80 L48 80 L40 70 Z" fill="#c23a2e"/>
      <path d="M44 40 L56 48 L46 58 Z" fill="#4e5a52"/>
      <ellipse cx="32" cy="42" rx="14" ry="30" fill="#5d6b62"/>
      <path d="M18.5 48 C22 62 26 70 32 72 C38 70 42 62 45.5 48 C38 52 26 52 18.5 48 Z" fill="#c23a2e"/>
    </g>
    <g fill="none" stroke="#e8735f" stroke-width="1.5"><path d="M24 56 q3 3 6 0 q3 3 6 0 q3 3 6 0"/><path d="M26 63 q3 3 6 0 q3 3 6 0"/></g>
    <g fill="none" stroke="#7d8b82" stroke-width="1.5"><path d="M22 36 q3 3 6 0 q3 3 6 0 q3 3 6 0"/><path d="M22 43 q3 3 6 0 q3 3 6 0 q3 3 6 0"/></g>
    <circle cx="27" cy="22" r="3" fill="#f2c230" stroke="#0b1311" stroke-width="1.5"/><circle cx="27" cy="22" r="1.2" fill="#0b1311"/>
    <path d="M24 14 Q32 18 40 14" fill="none" stroke="#0b1311" stroke-width="2" stroke-linecap="round"/>`
	},
	{
		id: 'ariranha',
		name: 'Ariranha',
		svg: `
    <path d="M42 72 C58 74 60 58 54 52" fill="none" stroke="#0b1311" stroke-width="10" stroke-linecap="round"/>
    <path d="M42 72 C58 74 60 58 54 52" fill="none" stroke="#6b4a32" stroke-width="6" stroke-linecap="round"/>
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <ellipse cx="32" cy="58" rx="14" ry="19" fill="#6b4a32"/>
      <path d="M25 40 C29 35 39 37 39 43 C37 49 31 47 29 52 C24 48 23 44 25 40 Z" fill="#efe3c8" stroke-width="1.5"/>
      <circle cx="21" cy="19" r="4" fill="#7a5438"/><circle cx="43" cy="19" r="4" fill="#7a5438"/>
      <ellipse cx="32" cy="27" rx="13" ry="11" fill="#7a5438"/>
      <ellipse cx="32" cy="32" rx="7" ry="5" fill="#9a7458"/>
      <ellipse cx="25" cy="76" rx="6" ry="3" fill="#5a3c28"/><ellipse cx="39" cy="76" rx="6" ry="3" fill="#5a3c28"/>
    </g>
    <circle cx="27" cy="25" r="2" fill="#0b1311"/><circle cx="37" cy="25" r="2" fill="#0b1311"/>
    <ellipse cx="32" cy="30" rx="3" ry="2" fill="#0b1311"/>
    <path d="M24 33 h-6 M24 35 l-5 2 M40 33 h6 M40 35 l5 2" stroke="#efe3c8" stroke-width="1" stroke-linecap="round"/>`
	},
	{
		id: 'curupira',
		name: 'Curupira',
		svg: `
    <g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
      <path d="M26 68 L26 74 M38 68 L38 74" stroke-width="6" stroke-linecap="round"/>
      <path d="M26 68 L26 74 M38 68 L38 74" stroke="#8a5a3a" stroke-width="3" stroke-linecap="round"/>
      <path d="M27 76 C22 78 16 78 15 75 C16 72 22 72 27 73 Z" fill="#8a5a3a"/>
      <path d="M39 76 C34 78 28 78 27 75 C28 72 34 72 39 73 Z" fill="#8a5a3a"/>
      <path d="M18 44 C22 40 42 40 46 44 L50 66 L44 62 L40 68 L34 63 L29 69 L25 62 L19 67 L14 64 Z" fill="#2f7a4b"/>
      <ellipse cx="32" cy="46" rx="11" ry="6" fill="#8a5a3a"/>
      <path d="M14 22 L12 6 L20 14 L22 2 L28 12 L32 0 L36 12 L42 2 L44 14 L52 6 L50 22 Z" fill="#ff5a1f"/>
      <circle cx="32" cy="28" r="13" fill="#a36a44"/>
      <path d="M19 24 C22 15 42 15 45 24 C40 20 24 20 19 24 Z" fill="#ff8a1f"/>
    </g>
    <path d="M22 8 L24 16 M32 4 L32 14 M42 8 L40 16" stroke="#f2c230" stroke-width="2" stroke-linecap="round"/>
    <circle cx="27" cy="28" r="2.2" fill="#0b1311"/><circle cx="37" cy="28" r="2.2" fill="#0b1311"/>
    <path d="M27 34 Q32 38 37 34" fill="none" stroke="#0b1311" stroke-width="1.8" stroke-linecap="round"/>
    <path d="M18 50 l-4 4 M46 50 l4 4" stroke="#3fbf6f" stroke-width="3" stroke-linecap="round"/>`
	}
];

export const charById = (id: string | undefined) => CHARS.find((c) => c.id === id) ?? CHARS[0];

/** A character as an <svg> string, size px wide. */
export const charSvg = (id: string | undefined, size: number) =>
	`<svg viewBox="0 0 64 80" width="${size}" height="${size * 1.25}" aria-hidden="true">${charById(id).svg}</svg>`;
