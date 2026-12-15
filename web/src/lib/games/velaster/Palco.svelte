<script lang="ts">
	// The stage: plays the story beat by beat like a handheld RPG's dialogue scenes. The
	// picture (place or cutscene), who is on stage and their faces, the dialogue box with
	// the text typing out, the dice, the effects, the mood's music and each character's
	// voice. It remembers on this phone which beat was seen last, so a reconnect only plays
	// what's new (and a long absence skips to the last few beats; the Diário has the rest).
	import { onDestroy, untrack } from 'svelte';
	import { fade, scale } from 'svelte/transition';
	import { ms, reducedMotion } from '$lib/feel.svelte';
	import { atributoNome, bonusTexto, C, cenaSrc, cenarioSrc, lugar, resultadoNome, retratoSrc, visual, type Batida, type Jogador, type Palco, type Presente, type Rolagem } from './types';
	import type { Sound } from './audio';

	let {
		batidas,
		palco,
		jogadores,
		som,
		chave,
		encerrada = false,
		onidle,
		onvisto
	}: {
		batidas: Batida[];
		palco: Palco;
		jogadores: Jogador[];
		som: Sound;
		chave: string;
		/** The host ended the campaign: there's nothing left worth playing. */
		encerrada?: boolean;
		onidle?: (idle: boolean) => void;
		onvisto?: (seq: number) => void;
	} = $props();

	type Stage = { cenario: string; cena: string; clima: string; presentes: Presente[] };
	const MAX_PALCO = 3;
	// A roll's pace (ms): the first die lands, then the second; Auto then leaves the result up
	// at least long enough to read it against the bands, and taps right after the dice land
	// don't skip it.
	const PRIMEIRO = 1000;
	const ROLAR = 1400;
	const LER = 3200;
	const TRAVA = 500;
	// How long Auto leaves a beat up, per character: with the typing, about 160 words a
	// minute, an easy pace with time for the picture too. A roll's sentence gets the same.
	const POR_LETRA = 50;
	// A die shows pips, as on a table (the pixel font's 5 reads as an S): where they sit on its
	// 3 by 3 grid for each face.
	const PIPS: Record<number, number[]> = { 1: [4], 2: [2, 6], 3: [2, 4, 6], 4: [0, 2, 6, 8], 5: [0, 2, 4, 6, 8], 6: [0, 2, 3, 5, 6, 8] };

	// The same rules as the server's State.add, so the stage can be rebuilt at any beat.
	function aplicar(st: Stage, b: Batida): Stage {
		const s: Stage = { ...st, presentes: st.presentes.map((p) => ({ ...p })) };
		if (b.cenario) {
			// A new place clears the stage; the same place again, by day or by night, keeps its people.
			if (!b.cena && lugar(b.cenario) !== lugar(s.cenario)) s.presentes = [];
			s.cenario = b.cenario;
			s.cena = '';
		}
		if (b.cena) s.cena = b.cena;
		if (b.clima) s.clima = b.clima;
		for (const q of b.sai ?? []) s.presentes = s.presentes.filter((p) => p.quem !== q);
		for (const q of b.entra ?? []) if (!s.presentes.some((p) => p.quem === q)) s.presentes.push({ quem: q });
		if (b.tipo === 'fala' && b.quem) {
			let p = s.presentes.find((x) => x.quem === b.quem);
			if (!p) s.presentes.push((p = { quem: b.quem }));
			p.estado = b.estado;
			s.cena = '';
		}
		if (s.presentes.length > MAX_PALCO) s.presentes = s.presentes.slice(-MAX_PALCO);
		return s;
	}
	const inicio = (): Stage => ({ cenario: 'portao_academia', cena: '', clima: 'calma', presentes: [] });
	function ate(seq: number): Stage {
		let s = inicio();
		for (const b of batidas) if ((b.seq ?? 0) <= seq) s = aplicar(s, b);
		return s;
	}

	const lastSeq = $derived(batidas.length ? (batidas[batidas.length - 1].seq ?? 0) : 0);
	function lerVisto(): number {
		try {
			const v = Number(localStorage.getItem(chave));
			return Number.isFinite(v) ? v : 0;
		} catch {
			return 0;
		}
	}
	function salvarVisto(seq: number) {
		try {
			localStorage.setItem(chave, String(seq));
		} catch {
			// private mode: replays from the start next time
		}
	}
	// Auto is on until someone turns it off; whoever would rather tap through keeps it off on
	// this phone, across rounds and reloads.
	function lerAuto(): boolean {
		try {
			return localStorage.getItem('velaster:auto') !== 'off';
		} catch {
			return true;
		}
	}
	function salvarAuto() {
		try {
			localStorage.setItem('velaster:auto', auto ? 'on' : 'off');
		} catch {
			// not remembered
		}
	}

	let visto = $state(0);
	let stage = $state<Stage>(inicio());
	let atual = $state<Batida | null>(null);
	let mostrados = $state(0); // characters typed so far
	let pronto = $state(true); // the current beat finished typing
	let tocando = $state(false);
	let auto = $state(lerAuto());
	let tremer = $state(false);
	let flash = $state('');
	let titulo = $state('');
	// The dice on stage: the roll, the faces showing now and how many dice have landed. They
	// stay up after the last beat (the master is still narrating) until the next beat comes.
	let dado = $state<{ b: Batida; r: Rolagem; rolando: boolean; faces: [number, number]; parados: number } | null>(null);
	let girando: ReturnType<typeof setInterval> | undefined;
	let revelouEm = 0;
	let typing: ReturnType<typeof setInterval> | undefined;
	let timer: ReturnType<typeof setTimeout> | undefined;

	// First load: where this phone stopped. A long gap skips ahead.
	let iniciado = false;
	$effect(() => {
		if (iniciado || !batidas) return;
		iniciado = true;
		let v = lerVisto();
		if (v > lastSeq) v = 0;
		if (lastSeq - v > 40) v = Math.max(0, lastSeq - 6);
		visto = v;
		stage = ate(v);
		const ultimo = batidas.findLast((b) => (b.seq ?? 0) <= v && (b.tipo === 'fala' || b.tipo === 'narracao'));
		atual = ultimo ?? null;
		mostrados = atual?.texto.length ?? 0;
		som.play(stage.clima);
	});

	// Which beat is on stage, so what the match screen shows beside it (the vigor bars) keeps
	// pace with the story. Declared after the first load, so its first report is where this
	// phone stopped, not the 0 before it.
	$effect(() => onvisto?.(visto));

	// The host ended the campaign: what was still to play is dropped (the Diário keeps it
	// all) and the box says so at once, rather than playing on to an end that tells nothing.
	// A real ending's epilogue plays as any beat does.
	let fechada = false;
	$effect(() => {
		if (fechada || !encerrada || !iniciado) return;
		fechada = true;
		untrack(() => pular(true));
	});

	// New beats arrive: play them. With Auto off, dice that have landed wait for a tap like
	// any beat does: the master's beats come a moment after them and mustn't sweep the result
	// away.
	$effect(() => {
		if (iniciado && !tocando && lastSeq > visto) {
			if (dado && !dado.rolando && !auto) tocando = true;
			else proxima();
		}
		onidle?.(!tocando && lastSeq <= visto);
	});

	function quemNome(q?: string) {
		if (!q) return '';
		const j = jogadores.find((x) => x.alias === q);
		if (j) return j.ficha?.nome ?? 'Jogador';
		return C.npcs[q]?.nome ?? q;
	}
	function quemCasa(q?: string) {
		const j = jogadores.find((x) => x.alias === q);
		const casa = j ? j.ficha?.casa : q ? C.npcs[q]?.casa : '';
		return casa ? C.casas[casa]?.cor : '';
	}
	function retrato(p: Presente) {
		const j = jogadores.find((x) => x.alias === p.quem);
		if (j) return j.ficha ? retratoSrc(j.ficha.retrato, p.estado) : '';
		return retratoSrc(p.quem, p.estado);
	}
	function voz(q?: string) {
		if (!q) return undefined;
		const j = jogadores.find((x) => x.alias === q);
		if (j) return j.ficha ? visual(j.ficha.retrato)?.voz : undefined;
		return C.npcs[q]?.voz;
	}

	function saltar(v: number) {
		visto = v;
		salvarVisto(v);
		stage = ate(v);
	}

	function proxima() {
		clearTimeout(timer);
		clearInterval(typing);
		clearInterval(girando);
		// After a long gap (a phone that slept, a table that played on), only the last few.
		if (lastSeq - visto > 40) saltar(lastSeq - 6);
		const b = batidas.find((x) => (x.seq ?? 0) > visto);
		if (!b) {
			tocando = false;
			return;
		}
		tocando = true;
		dado = null;
		visto = b.seq ?? visto + 1;
		salvarVisto(visto);
		stage = aplicar(stage, b);
		if (b.clima || b.cenario || b.cena) som.play(stage.clima);
		if (b.efeito) efeito(b.efeito);
		if (b.tipo === 'capitulo') {
			titulo = b.texto;
			atual = null;
			timer = setTimeout(() => {
				titulo = '';
				proxima();
			}, ms(2600) || 900);
			return;
		}
		if (b.tipo === 'rolagem' && b.rolagem) {
			const r = b.rolagem;
			const face = () => 1 + Math.floor(Math.random() * 6);
			dado = { b, r, rolando: true, faces: [face(), face()], parados: 0 };
			som.dice();
			atual = b;
			// Until the dice land the box says only who tests what: the rest gives the result away
			// (it keeps its space, hidden). Old beats that start some other way show nothing yet.
			const cabeca = `${quemNome(b.quem)} testa ${atributoNome(b.atributo)}`;
			mostrados = b.texto.startsWith(cabeca) ? cabeca.length : 0;
			pronto = false;
			if (reducedMotion) return revelar();
			const desde = performance.now();
			girando = setInterval(() => {
				if (!dado?.rolando) return;
				const parados = performance.now() - desde >= PRIMEIRO ? 1 : 0;
				dado = { ...dado, parados, faces: [parados ? r.dados[0] : face(), face()] };
			}, 80);
			timer = setTimeout(revelar, ROLAR);
			return;
		}
		if (b.tipo === 'fala') som.grunt(voz(b.quem), b.estado ?? 'neutro');
		if (b.tipo === 'mudanca' && /perde|cai/.test(b.texto)) {
			som.ouch(voz(b.quem));
			efeito('golpe');
		}
		atual = b;
		mostrados = 0;
		pronto = false;
		if (reducedMotion) return terminar();
		typing = setInterval(() => {
			mostrados += 2;
			if (mostrados >= b.texto.length) terminar();
		}, 28);
	}

	/** How long Auto keeps the beat on stage: its reading time, never less than minimo. */
	function tempoDeLer(minimo: number) {
		return Math.max(minimo, (atual?.texto.length ?? 0) * POR_LETRA);
	}

	function terminar() {
		clearInterval(typing);
		if (atual) mostrados = atual.texto.length;
		pronto = true;
		agendar(tempoDeLer(2000));
	}

	function agendar(t: number) {
		clearTimeout(timer);
		if (auto) timer = setTimeout(avancar, t);
		else if (!batidas.some((x) => (x.seq ?? 0) > visto)) tocando = false;
	}

	/** The dice land: both faces, the total and its band on stage, the whole sentence in the box. */
	function revelar() {
		clearTimeout(timer);
		clearInterval(girando);
		if (!dado?.rolando) return;
		dado = { ...dado, rolando: false, faces: [...dado.r.dados], parados: 2 };
		if (atual) mostrados = atual.texto.length;
		pronto = true;
		revelouEm = performance.now();
		som.diceResult(dado.r.resultado);
		// The whole sentence shows at once, so it gets its reading time all at once.
		agendar(tempoDeLer(LER));
	}

	/** A tap: land the dice, finish typing, or go to the next beat. */
	export function avancar() {
		if (titulo) return;
		if (dado?.rolando) return revelar();
		if (!pronto) return terminar();
		// The tap that landed the dice (or a quick second one) mustn't skip what they show.
		if (dado && performance.now() - revelouEm < TRAVA) return;
		if (batidas.some((x) => (x.seq ?? 0) > visto)) proxima();
		else tocando = false;
	}

	/** Skip everything still to play. fim: the campaign was ended, and the box keeps the last
	 *  word, the card that says so. */
	export function pular(fim = false) {
		clearTimeout(timer);
		clearInterval(typing);
		clearInterval(girando);
		som.stopDice();
		titulo = '';
		dado = null;
		visto = lastSeq;
		salvarVisto(visto);
		stage = ate(visto);
		atual = batidas.findLast((b) => b.tipo === 'fala' || b.tipo === 'narracao' || (fim && b.tipo === 'capitulo')) ?? null;
		mostrados = atual?.texto.length ?? 0;
		pronto = true;
		tocando = false;
		som.play(stage.clima);
	}

	function efeito(e: string) {
		som.fx(e);
		if (e === 'tremer' || e === 'golpe' || e === 'fogo') {
			tremer = false;
			requestAnimationFrame(() => (tremer = true));
			setTimeout(() => (tremer = false), 520);
		}
		const cor: Record<string, string> = { flash: '#ffffff', fogo: '#ff8a3a', gelo: '#9ae8ff', cura: '#9affb0', runas: '#c88aff', escudo: '#8ab8ff', golpe: '#ffffff' };
		if (cor[e]) {
			flash = '';
			requestAnimationFrame(() => (flash = cor[e]));
			setTimeout(() => (flash = ''), 600);
		}
	}

	onDestroy(() => {
		clearTimeout(timer);
		clearInterval(typing);
		clearInterval(girando);
		som.stopDice();
	});

	// Who stands where: the first on the left (facing right), the second on the right, a
	// third in the middle.
	const lados = ['esq', 'dir', 'meio'];
	const presentes = $derived(stage.presentes.slice(0, 3));
	const falando = $derived(atual?.tipo === 'fala' ? atual.quem : '');
	const ladoDe = (q?: string) => {
		const i = presentes.findIndex((p) => p.quem === q);
		return i < 0 ? 'esq' : lados[i];
	};
	const fundo = $derived(stage.cena ? cenaSrc(stage.cena) : cenarioSrc(stage.cenario || palco.cenario));
	const texto = $derived(atual ? atual.texto.slice(0, mostrados) : '');
	// The part not typed yet still takes its space, so the box doesn't grow line by line.
	const resto = $derived(atual ? atual.texto.slice(mostrados) : '');

	// The focused stage takes its keys itself, once: the match screen's own keys (on the
	// window) mustn't move the story a second time, landing dice the same press just threw.
	function tecla(e: KeyboardEvent) {
		if (e.key !== 'Enter' && e.key !== ' ') return;
		e.preventDefault();
		e.stopPropagation();
		avancar();
	}
	// A click mustn't leave the focus on Auto or Pular, or the next space presses that button
	// again instead of moving the story on. Tab still reaches them.
	const semFoco = (e: MouseEvent) => e.preventDefault();
</script>

<div class="palco-wrap">
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<div class="palco" class:tremer role="button" tabindex="0" aria-label="Avançar a história" onclick={avancar} onkeydown={tecla}>
		{#key fundo}
			<img class="fundo" src={fundo} alt="" in:fade={{ duration: ms(450) }} />
		{/key}
		{#if !stage.cena}
			{#each presentes as p, i (p.quem)}
				{@const src = retrato(p)}
				{#if src}
					<img
						class="retrato {lados[i]}"
						class:apagado={falando && falando !== p.quem}
						{src}
						alt={quemNome(p.quem)}
						in:fade={{ duration: ms(250) }}
						out:fade={{ duration: ms(200) }}
						onerror={(e) => ((e.currentTarget as HTMLImageElement).src = retratoSrc(p.quem))}
					/>
				{/if}
			{/each}
		{/if}
		{#if flash}<div class="flash" style="--f:{flash}"></div>{/if}
		{#if dado}
			{@const r = dado.r}
			{@const atributo = atributoNome(dado.b.atributo)}
			<!-- Who tests what, the dice landing one by one, the bonus all along; once they land, the
			     total and its band lit on the ladder, so the result reads without the rules page. -->
			<div class="dados" transition:fade={{ duration: ms(150) }}>
				{#key dado.b.seq}
					<div class="rolagem" in:fade={{ duration: ms(200) }}>
						<p class="quem">{quemNome(dado.b.quem)} testa {atributo}</p>
						<div class="par">
							{#each [0, 1] as k (k)}
								<span class="dado" class:rolando={k >= dado.parados} class:pousou={k < dado.parados}>
									{#each PIPS[dado.faces[k]] ?? [] as p (p)}<i style:grid-area="{1 + Math.floor(p / 3)} / {1 + (p % 3)}"></i>{/each}
								</span>
							{/each}
							<span class="bonus">{bonusTexto(r.bonus)}<small>{atributo}</small></span>
						</div>
						<p class="total {dado.rolando ? '' : r.resultado}">
							{#if !dado.rolando}<span in:scale={{ start: 0.7, duration: ms(220) }}>= <b>{r.total}</b> · {resultadoNome[r.resultado]}</span>{/if}
						</p>
						<ol class="faixas">
							{#each C.teste.faixas as f (f.id)}
								<li class={f.id} class:on={!dado.rolando && r.resultado === f.id}><b>{f.faixa}</b><span>{f.nome}</span></li>
							{/each}
						</ol>
					</div>
				{/key}
			</div>
		{/if}
		{#if titulo}
			<div class="titulo" transition:fade={{ duration: ms(400) }}><span>{titulo}</span></div>
		{/if}
		<span class="clima" aria-hidden="true">{stage.clima}</span>
	</div>

	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="caixa" class:narracao={atual?.tipo !== 'fala'} onclick={avancar}>
		{#if atual?.tipo === 'fala'}
			<span class="placa {ladoDe(atual.quem)}" style="--casa:{quemCasa(atual.quem) || '#4a4560'}">{quemNome(atual.quem)}</span>
		{/if}
		<p class="texto" aria-live="polite">{texto}{#if !pronto}<span class="cursor" aria-hidden="true">▍</span>{/if}<span class="resto" aria-hidden="true">{resto}</span></p>
		{#if pronto && tocando}<span class="seta" aria-hidden="true">▼</span>{/if}
		<!-- Each button is a full 44 px for a finger; the chip it draws stays small on the box. -->
		<div class="ctl">
			<button
				class="mini"
				class:on={auto}
				onmousedown={semFoco}
				onclick={(e) => {
					e.stopPropagation();
					auto = !auto;
					salvarAuto();
					// Turning it off also drops the wait already running, so the beat being read
					// stays. A chapter card's own timer is left alone either way.
					if (pronto && !titulo) agendar(auto ? 800 : 0);
				}}
				aria-pressed={auto}><span>Auto</span></button
			>
			{#if tocando}<button class="mini" onmousedown={semFoco} onclick={(e) => (e.stopPropagation(), pular())}><span>Pular</span></button>{/if}
		</div>
	</div>
</div>

<style>
	/* The box and the dice are sized by the room they get, not by the window: a narrow
	   computer gives them less than a big phone does. */
	.palco-wrap {
		container: palco-wrap / inline-size;
		display: flex;
		flex-direction: column;
		gap: 0;
	}
	.palco {
		/* Its size comes from the width and the 3:2 ratio alone, so it can be queried. */
		container: palco / size;
		position: relative;
		width: 100%;
		aspect-ratio: 3 / 2;
		overflow: hidden;
		border-radius: 6px 6px 0 0;
		background: #0c0a14;
		cursor: pointer;
		image-rendering: pixelated;
		outline: none;
	}
	.palco.tremer {
		animation: tremer 0.5s;
	}
	.fundo {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
		image-rendering: pixelated;
	}
	.retrato {
		position: absolute;
		bottom: 0;
		width: 40%;
		height: 50%;
		image-rendering: pixelated;
		transition: filter 0.25s;
	}
	.retrato.esq {
		left: 0;
		transform: scaleX(-1);
	}
	.retrato.dir {
		right: 0;
	}
	.retrato.meio {
		left: 30%;
	}
	.retrato.apagado {
		filter: brightness(0.62) saturate(0.8);
	}
	.flash {
		position: absolute;
		inset: 0;
		background: var(--f);
		animation: flash 0.6s ease-out forwards;
		pointer-events: none;
	}
	/* The roll fits the smallest stage (an iPhone SE's, about 347 by 231) in about 160 px. */
	.dados {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		padding: 8px;
		background: rgba(8, 6, 16, 0.62);
	}
	.rolagem {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		max-width: 100%;
	}
	.quem {
		margin: 0;
		text-align: center;
		font: 14px/1.2 'Pixelify Sans', monospace;
		color: #f4d78a;
		text-shadow: 2px 2px 0 #000;
	}
	.par {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.dado {
		width: 52px;
		height: 52px;
		display: grid;
		grid-template: repeat(3, 1fr) / repeat(3, 1fr);
		padding: 5px;
		background: #f6eedb;
		border: 3px solid #2a1a10;
		box-shadow: inset -3px -3px 0 #d8c8a0;
	}
	.dado i {
		place-self: center;
		width: 9px;
		height: 9px;
		background: #2a1a10;
	}
	.dado.rolando {
		animation: rolar 0.4s linear infinite;
	}
	.dado.pousou {
		animation: pousar 0.18s ease-out;
	}
	/* The numbers in the hub's face: the pixel font's 5 reads as an S. */
	.bonus {
		display: flex;
		flex-direction: column;
		align-items: center;
		font: 800 24px/1 var(--sans);
		color: #fff6d8;
		text-shadow: 2px 2px 0 #000;
	}
	.bonus small {
		margin-top: 3px;
		font: 12px 'Pixelify Sans', monospace;
		color: #d8cdb0;
	}
	/* The total's line keeps its height while the dice roll, so nothing jumps when it shows:
	   the big number takes no line height of its own, or the two faces' baselines would make
	   the line taller than the empty one. */
	.total {
		margin: 0;
		min-height: 30px;
		text-align: center;
		font: 16px/30px 'Pixelify Sans', monospace;
		color: #fff6d8;
		text-shadow: 2px 2px 0 #000;
	}
	.total span {
		display: inline-block;
	}
	.total b {
		font: 800 26px/0 var(--sans);
	}
	/* One row, always: on the narrowest phones a band's name wraps inside its cell instead. */
	.faixas {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		justify-content: center;
		gap: 4px;
		max-width: 100%;
	}
	.faixas li {
		min-width: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 3px 7px;
		border: 2px solid rgba(255, 246, 216, 0.22);
		background: rgba(8, 6, 16, 0.6);
		color: #b3a8c6;
		font: 12px/1.25 'Pixelify Sans', monospace;
		text-align: center;
		transition:
			color 0.2s,
			border-color 0.2s;
	}
	.faixas b {
		font-weight: 400;
		white-space: nowrap;
		color: #fff6d8;
	}
	.faixas li.on {
		border-color: currentColor;
		background: rgba(8, 6, 16, 0.85);
	}
	.faixas li.on b {
		color: inherit;
	}
	.total.sucesso,
	.faixas li.on.sucesso {
		color: #b8ff9a;
	}
	.total.parcial,
	.faixas li.on.parcial {
		color: #ffe28a;
	}
	.total.falha,
	.faixas li.on.falha {
		color: #ff9a9a;
	}
	/* A stage at least 280 px tall (a computer's or a tablet's) has room for bigger dice, and
	   its 420 px of width keep the ladder on one row. */
	@container palco (min-height: 280px) {
		.rolagem {
			gap: 10px;
		}
		.quem {
			font-size: 18px;
		}
		.par {
			gap: 14px;
		}
		.dado {
			width: 72px;
			height: 72px;
			padding: 7px;
			border-width: 4px;
		}
		.dado i {
			width: 13px;
			height: 13px;
		}
		.bonus {
			font-size: 32px;
		}
		.bonus small {
			font-size: 14px;
		}
		.total {
			min-height: 42px;
			font-size: 20px;
			line-height: 42px;
		}
		.total b {
			font-size: 34px;
		}
		.faixas {
			gap: 6px;
		}
		.faixas li {
			padding: 4px 10px;
			font-size: 14px;
		}
	}
	/* A very short stage (the narrowest phones): the box already says who tests what, so that
	   line goes, and the dice and the total shrink. */
	@container palco (max-height: 189px) {
		.rolagem {
			gap: 4px;
		}
		.quem {
			display: none;
		}
		.dado {
			width: 40px;
			height: 40px;
			padding: 4px;
			border-width: 2px;
		}
		.dado i {
			width: 7px;
			height: 7px;
		}
		.bonus {
			font-size: 20px;
		}
		.total {
			min-height: 24px;
			font-size: 14px;
			line-height: 24px;
		}
		.total b {
			font-size: 22px;
		}
		.faixas li {
			padding: 2px 5px;
		}
	}
	.titulo {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		background: rgba(6, 4, 12, 0.82);
	}
	.titulo span {
		font: 22px 'Pixelify Sans', monospace;
		color: #f4d78a;
		text-align: center;
		padding: 0 16px;
		text-shadow: 2px 2px 0 #000;
	}
	.clima {
		display: none;
	}
	.caixa {
		position: relative;
		margin-top: -4px;
		/* Four lines of text, plus the padding and borders: the box keeps one size from beat to
		   beat. */
		min-height: calc(4 * 1.5 * 17px + 54px);
		padding: 18px 14px 30px;
		background: #f6eedb;
		color: #2a1a10;
		border: 3px solid #2a1a10;
		box-shadow:
			inset 0 0 0 2px #e2c36a,
			inset 0 -5px 0 2px #e6d8b8;
		border-radius: 0 0 6px 6px;
		cursor: pointer;
	}
	/* Narration reads apart from speech by a softer ink and weight, not a slant: the pixel
	   face has no italic, and a slanted one is the hardest to read. */
	.caixa.narracao .texto {
		color: #4a3424;
		font-weight: 400;
	}
	.placa {
		position: absolute;
		top: -14px;
		padding: 2px 12px 3px;
		background: var(--casa);
		color: #fff;
		border: 2px solid #2a1a10;
		font: 15px 'Pixelify Sans', monospace;
		text-shadow: 1px 1px 0 rgba(0, 0, 0, 0.45);
	}
	.placa.esq,
	.placa.meio {
		left: 12px;
	}
	.placa.dir {
		right: 12px;
	}
	/* The story is whole paragraphs, so it's set in the hub's text face; the pixel face stays
	   on the short labels (the name plate, the chapter card, the buttons, the dice). */
	.texto {
		margin: 0;
		font: 500 17px/1.5 var(--sans);
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.cursor {
		display: inline-block;
		width: 0;
		opacity: 0.6;
	}
	.resto {
		visibility: hidden;
	}
	.seta {
		position: absolute;
		right: 14px;
		bottom: 8px;
		font-size: 12px;
		animation: bob 0.9s ease-in-out infinite;
	}
	/* The chips sit where they always did (10 px in, 6 px up); the buttons around them reach
	   a little past the box's edge and over the text's last line. */
	.ctl {
		position: absolute;
		left: 7px;
		bottom: -4px;
		display: flex;
	}
	.mini {
		min-width: 44px;
		min-height: 44px;
		padding: 0 3px;
		border: 0;
		background: none;
		display: grid;
		place-items: center;
		cursor: pointer;
	}
	.mini span {
		font: 12px 'Pixelify Sans', monospace;
		padding: 2px 8px;
		min-height: 22px;
		display: grid;
		place-items: center;
		border: 2px solid #2a1a10;
		background: #efe2c0;
		color: #2a1a10;
	}
	.mini.on span {
		background: #2a1a10;
		color: #f6eedb;
	}
	@keyframes tremer {
		0%,
		100% {
			transform: none;
		}
		20% {
			transform: translate(-6px, 3px);
		}
		40% {
			transform: translate(5px, -4px);
		}
		60% {
			transform: translate(-4px, 2px);
		}
		80% {
			transform: translate(3px, -1px);
		}
	}
	@keyframes flash {
		from {
			opacity: 0.85;
		}
		to {
			opacity: 0;
		}
	}
	@keyframes rolar {
		0% {
			transform: rotate(0) scale(1);
		}
		50% {
			transform: rotate(180deg) scale(0.9);
		}
		100% {
			transform: rotate(360deg) scale(1);
		}
	}
	@keyframes pousar {
		from {
			transform: scale(1.18);
		}
		to {
			transform: scale(1);
		}
	}
	@keyframes bob {
		50% {
			transform: translateY(3px);
		}
	}
	/* A wide box (a computer's): a bigger hand, still four lines tall, and lines kept to about
	   80 characters, which the eye follows without losing its place. A narrower box keeps the
	   phone's hand, so its lines are never shorter than a phone's. */
	@container palco-wrap (min-width: 600px) {
		.caixa {
			min-height: calc(4 * 1.5 * 20px + 58px);
			padding: 20px 20px 32px;
		}
		.texto {
			font-size: 20px;
			max-width: 40em;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.palco.tremer,
		.dado.rolando,
		.dado.pousou,
		.seta {
			animation: none;
		}
	}
</style>
