<script lang="ts">
	import { untrack } from 'svelte';
	import { accounts } from '$lib/api';
	import { handleCandidates, handleRe, handleStem } from '$lib/handle';
	import Icon from './Icon.svelte';

	// `ok` is true only once the server confirmed the @ is valid and free (or already yours).
	// With `suggestFrom` (the name being typed next to it), an empty field fills itself with a
	// free @ made from the name, and keeps following the name until the person types in the
	// field. After that the field is theirs: only changing the name while the field is empty
	// brings the suggestion back.
	let {
		handle = $bindable(''),
		ok = $bindable(false),
		label = 'Seu @',
		current = '',
		suggestFrom
	}: { handle: string; ok: boolean; label?: string; current?: string; suggestFrom?: string } = $props();

	type Status = 'idle' | 'checking' | 'free' | 'taken' | 'invalid' | 'error';
	type Answer = 'free' | 'taken' | 'invalid';
	let status = $state<Status>('idle');
	// Starts on only for an empty field: an @ the account already has stays as it is.
	let auto = $state(untrack(() => suggestFrom !== undefined && !handle));
	let suggesting = $state(false);
	// The name gave no @ (no plain letters in it) or none was free or the check failed.
	let noSuggestion = $state(false);
	// What the server already said about each @, so a suggestion isn't checked twice.
	const known = new Map<string, Answer>();

	async function ask(h: string): Promise<Answer> {
		const cached = known.get(h);
		if (cached) return cached;
		const r = await accounts.get<{ handle: string; valid: boolean; available: boolean }>(
			`/handles/available?handle=${encodeURIComponent(h)}`
		);
		const answer: Answer = !r.valid ? 'invalid' : r.available ? 'free' : 'taken';
		known.set(h, answer);
		return answer;
	}

	// A new name with the field empty turns the suggestion (back) on.
	$effect(() => {
		const name = suggestFrom;
		untrack(() => {
			if (name !== undefined && !handle) auto = true;
		});
	});

	// The suggestion: a moment after the name stops changing, the first free @ made from it,
	// or the first word with a number when those are all taken.
	$effect(() => {
		if (!auto || suggestFrom === undefined) return;
		const name = suggestFrom;
		let cancelled = false;
		const t = setTimeout(async () => {
			const tries = handleCandidates(name);
			const stem = handleStem(name);
			for (let i = 0; stem && i < 4; i++) tries.push(stem + (10 + Math.floor(Math.random() * (i < 2 ? 90 : 990))));
			noSuggestion = false;
			if (!tries.length) {
				handle = '';
				noSuggestion = name.trim() !== '';
				return;
			}
			suggesting = true;
			try {
				for (const h of tries) {
					if (!handleRe.test(h)) continue;
					const answer = await ask(h);
					if (cancelled) return;
					if (answer === 'free') {
						handle = h;
						return;
					}
				}
				noSuggestion = true;
			} catch {
				// Offline or the check failed: the person types an @ themselves.
				if (!cancelled) noSuggestion = true;
			} finally {
				if (!cancelled) suggesting = false;
			}
		}, 400);
		return () => {
			cancelled = true;
			clearTimeout(t);
			suggesting = false;
		};
	});

	$effect(() => {
		const h = handle;
		ok = false;
		if (!h || h === current) {
			status = 'idle';
			return;
		}
		if (!handleRe.test(h)) {
			status = 'invalid';
			return;
		}
		const cached = known.get(h);
		if (cached) {
			status = cached;
			ok = cached === 'free';
			return;
		}
		status = 'checking';
		const t = setTimeout(async () => {
			try {
				const answer = await ask(h);
				if (h !== handle) return; // typed more meanwhile
				status = answer;
				ok = answer === 'free';
			} catch {
				status = 'error';
			}
		}, 350);
		return () => clearTimeout(t);
	});

	function onInput() {
		handle = handle.toLowerCase().replace(/[^a-z0-9._]/g, '');
		auto = false;
		noSuggestion = false;
	}

	const messages: Record<Status, string> = {
		idle: 'É assim que seus amigos te acham. De 3 a 20 caracteres: letras minúsculas, números, ponto ou _.',
		checking: 'Verificando se o @ está livre…',
		free: 'Disponível! Esse @ é seu.',
		taken: 'Esse @ já está em uso. Tente outro.',
		invalid: 'Use de 3 a 20 caracteres: letras minúsculas, números, ponto ou _.',
		error: 'Não foi possível verificar agora.'
	};
	const message = $derived(
		auto && status === 'free'
			? 'Criamos a partir do seu nome e está livre. Pode trocar se quiser.'
			: auto && status === 'idle' && suggesting
				? 'Criando seu @ a partir do nome…'
				: auto && status === 'idle' && noSuggestion
					? 'Não deu para criar um @ a partir do nome. Escolha o seu: de 3 a 20 caracteres, letras minúsculas, números, ponto ou _.'
					: auto && status === 'idle'
						? 'Ele aparece aqui quando você escrever seu nome. Depois, se quiser, é só trocar.'
						: messages[status]
	);
</script>

<div class="field">
	<label for="handle">{label}</label>
	<div class="at" class:good={status === 'free'} class:bad={status === 'taken' || status === 'invalid'}>
		<span class="prefix">@</span>
		<input
			id="handle"
			class="input"
			autocapitalize="none"
			autocomplete="username"
			spellcheck="false"
			maxlength="20"
			required
			aria-describedby="handle-status"
			aria-invalid={status === 'taken' || status === 'invalid'}
			bind:value={handle}
			oninput={onInput}
		/>
		<span class="state" aria-hidden="true">
			{#if status === 'checking' || suggesting}<span class="spinner"></span>
			{:else if status === 'free'}<Icon name="check" size={18} />
			{:else if status === 'taken' || status === 'invalid'}<Icon name="close" size={18} />{/if}
		</span>
	</div>
	<span id="handle-status" class="msg {status}" aria-live="polite">{message}</span>
</div>

<style>
	.at {
		position: relative;
	}
	.prefix {
		position: absolute;
		left: 14px;
		top: 50%;
		transform: translateY(-50%);
		color: var(--muted);
		font-size: 16px;
	}
	.at .input {
		padding-left: 32px;
		padding-right: 44px;
	}
	.at.good .input {
		border-color: var(--ok);
	}
	.at.bad .input {
		border-color: var(--danger);
	}
	.state {
		position: absolute;
		right: 14px;
		top: 50%;
		transform: translateY(-50%);
		display: flex;
		color: var(--ok);
	}
	.at.bad .state {
		color: var(--danger);
	}
	.spinner {
		width: 16px;
		height: 16px;
		border-radius: 50%;
		border: 2px solid var(--line-strong);
		border-top-color: var(--ok);
		animation: spin 0.8s linear infinite;
	}
	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}
	.msg {
		font-size: 13px;
		color: var(--muted);
	}
	.msg.free {
		color: var(--ok);
	}
	.msg.taken,
	.msg.invalid {
		color: var(--danger);
	}
</style>
