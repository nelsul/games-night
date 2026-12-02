<script lang="ts">
	// The Banco Manaux poster for the billboard and the game page: the Rio Negro and the
	// Solimões meeting side by side, the Teatro Amazonas on the bank, a corner of the board
	// with a neighborhood deed, a pawn with a photo bubble and two dice.
	let { height = 290 }: { height?: number } = $props();
	const id = $props.id();
</script>

<svg viewBox="0 0 358 290" width="100%" {height} preserveAspectRatio="xMidYMid slice" style="display: block" role="img" aria-label="Arte do Banco Manaux: o encontro do Rio Negro com o Solimões, o Teatro Amazonas na margem, uma casa do tabuleiro, um peão e dois dados">
	<defs>
		<pattern id="tiles{id}" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
			<rect width="6" height="6" fill="#f2c230" /><rect width="3" height="3" fill="#2f9e5a" /><rect x="3" y="3" width="3" height="3" fill="#3a6ff0" />
		</pattern>
		<linearGradient id="fade{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0.55" stop-color="#0b1311" stop-opacity="0" />
			<stop offset="1" stop-color="#0b1311" stop-opacity="1" />
		</linearGradient>
	</defs>
	<rect width="358" height="290" fill="#16352a" />
	<!-- the two rivers side by side -->
	<path d="M0 120 C90 130 160 170 220 180 C280 190 320 186 358 184 L358 222 C320 222 280 222 220 214 C150 204 80 176 0 170 Z" fill="#2a1d14" />
	<path d="M0 250 C90 240 160 222 220 216 C280 222 320 222 358 222 L358 262 C300 262 240 268 180 276 C110 286 50 290 0 290 Z" fill="#a98050" />
	<path d="M220 216 C270 219 320 223 358 221" stroke="#5a4330" stroke-width="5" stroke-dasharray="2 9" stroke-linecap="round" />
	<!-- city and the theater -->
	<g fill="#4a5852">
		<rect x="190" y="70" width="16" height="22" /><rect x="210" y="60" width="12" height="32" /><rect x="300" y="76" width="18" height="18" /><rect x="324" y="64" width="14" height="30" />
	</g>
	<g stroke="#3b2430" stroke-width="2" stroke-linejoin="round">
		<rect x="226" y="108" width="76" height="34" fill="#ee9fb2" />
		<rect x="246" y="98" width="36" height="44" fill="#f6bccb" />
		<path d="M243 99 L264 88 L285 99 Z" fill="#f6bccb" />
		<rect x="254" y="76" width="20" height="8" fill="#efe3c8" />
		<path d="M251 77 Q264 52 277 77 Z" fill="url(#tiles{id})" />
	</g>
	<g fill="#fff"><rect x="250" y="112" width="3" height="26" /><rect x="258" y="112" width="3" height="26" /><rect x="267" y="112" width="3" height="26" /><rect x="275" y="112" width="3" height="26" /></g>
	<!-- trees -->
	<g fill="#2b6e45"><circle cx="40" cy="70" r="20" /><circle cx="70" cy="86" r="14" /><circle cx="150" cy="96" r="16" /><circle cx="24" cy="210" r="14" /><circle cx="100" cy="218" r="12" /></g>
	<!-- a deed card -->
	<g transform="rotate(-8 60 200)">
		<rect x="18" y="150" width="96" height="120" rx="8" fill="#f1ead9" stroke="#0b1311" stroke-width="2" />
		<rect x="18" y="150" width="96" height="26" rx="8" fill="#f2c230" />
		<rect x="18" y="168" width="96" height="8" fill="#f2c230" />
		<text x="66" y="167" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="10" letter-spacing="1.5" fill="#3a2a00">LUXO</text>
		<text x="66" y="200" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="13" fill="#1b2420">Ponta Negra</text>
		<text x="66" y="222" text-anchor="middle" font-family="Inter, sans-serif" font-weight="700" font-size="12" fill="#4a5650">R$ 350 mil</text>
		<g fill="#1f6f8b" opacity="0.8"><rect x="34" y="236" width="64" height="4" rx="2" /><rect x="34" y="246" width="50" height="4" rx="2" /></g>
	</g>
	<!-- a pawn with a photo bubble -->
	<ellipse cx="170" cy="252" rx="22" ry="8" fill="rgba(0,0,0,0.4)" />
	<g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
		<path d="M160 250 L156 260 L184 260 L180 250 Z" fill="#e3789b" />
		<path d="M160 252 C150 230 154 206 168 196 C176 190 184 192 188 198 C190 202 188 206 184 208 C180 212 182 222 182 236 C182 244 180 250 178 252 Z" fill="#f4a3bd" />
		<path d="M186 199 C194 198 200 200 202 203 C200 206 194 207 186 207 Z" fill="#f4a3bd" />
	</g>
	<circle cx="180" cy="201" r="2" fill="#0b1311" />
	<circle cx="172" cy="168" r="17" fill="#ff8a5c" />
	<circle cx="172" cy="168" r="14" fill="#2f80ed" />
	<text x="172" y="174" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="15" fill="#fff">N</text>
	<!-- dice -->
	<g stroke="#cfc6b3" stroke-width="1.5">
		<rect x="300" y="236" width="34" height="34" rx="6" fill="#fbf7ee" transform="rotate(12 317 253)" />
		<rect x="262" y="246" width="30" height="30" rx="5" fill="#fbf7ee" transform="rotate(-10 277 261)" />
	</g>
	<g fill="#1d1d1d"><circle cx="309" cy="246" r="3" /><circle cx="317" cy="254" r="3" /><circle cx="325" cy="262" r="3" /><circle cx="271" cy="255" r="2.6" /><circle cx="283" cy="266" r="2.6" /></g>
	<rect width="358" height="290" fill="url(#fade{id})" />
</svg>
