<script lang="ts" module>
	export interface SantaFormValues {
		name: string;
		/** YYYY-MM-DD */
		exchange_on: string;
		budget: number | null;
		note: string;
	}
</script>

<script lang="ts">
	// The Secret Santa's details: name, exchange date, suggested value and the organizer's note.
	// Creates a group (/amigo-oculto) and edits one (the organizer, on the group's page).
	import { untrack } from 'svelte';
	import { ApiError } from '$lib/api';
	import { addDays } from '$lib/secret-santa';
	import Icon from './Icon.svelte';

	let {
		initial,
		today,
		submitLabel,
		busyLabel,
		onsubmit,
		oncancel
	}: {
		initial?: SantaFormValues;
		/** YYYY-MM-DD: the first day the date picker offers (the API checks it again). */
		today: string;
		submitLabel: string;
		busyLabel: string;
		/** Throws an ApiError to show its message. */
		onsubmit: (values: SantaFormValues) => Promise<void>;
		oncancel?: () => void;
	} = $props();

	const uid = $props.id();
	const start = untrack(() => initial);
	let name = $state(start?.name ?? '');
	let exchangeOn = $state(start?.exchange_on ?? '');
	let budget = $state(start?.budget != null ? String(start.budget) : '');
	let note = $state(start?.note ?? '');
	let busy = $state(false);
	let error = $state('');

	const maxDay = $derived(addDays(today, 366));
	// An old date stays pickable while editing, so the form opens without complaining.
	const minDay = $derived(start?.exchange_on && start.exchange_on < today ? start.exchange_on : today);

	function onBudget(e: Event) {
		// Whole reais only: the phone's number pad may still slip in a comma or a dot.
		budget = (e.currentTarget as HTMLInputElement).value.replace(/\D/g, '').slice(0, 6);
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		const values: SantaFormValues = {
			name: name.trim(),
			exchange_on: exchangeOn,
			budget: budget ? Number(budget) : null,
			note: note.trim()
		};
		if (!values.name || values.name.length > 60) return void (error = 'Dê um nome ao amigo oculto.');
		if (!/^\d{4}-\d{2}-\d{2}$/.test(values.exchange_on)) return void (error = 'Escolha a data da troca.');
		if (values.budget !== null && (!Number.isInteger(values.budget) || values.budget < 1 || values.budget > 100000)) {
			return void (error = 'Valor sugerido inválido.');
		}
		busy = true;
		try {
			await onsubmit(values);
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}
</script>

<form onsubmit={submit} novalidate>
	<div class="field">
		<label for="{uid}-name">Nome</label>
		<input id="{uid}-name" class="input" maxlength="60" placeholder="Amigo oculto da família" autocomplete="off" bind:value={name} required />
	</div>
	<div class="field">
		<label for="{uid}-date">Data da troca</label>
		<span class="date">
			<input id="{uid}-date" class="input" type="date" min={minDay} max={maxDay} bind:value={exchangeOn} required />
			{#if !exchangeOn}<span class="date-hint" aria-hidden="true">Escolha o dia</span>{/if}
		</span>
	</div>
	<div class="field">
		<label for="{uid}-budget">Valor sugerido <span class="optional">(opcional)</span></label>
		<span class="money">
			<span class="prefix" aria-hidden="true">R$</span>
			<input
				id="{uid}-budget"
				class="input"
				inputmode="numeric"
				pattern="[0-9]*"
				autocomplete="off"
				placeholder="100"
				value={budget}
				oninput={onBudget}
			/>
		</span>
	</div>
	<div class="field">
		<label for="{uid}-note">Recado <span class="optional">(opcional)</span></label>
		<textarea id="{uid}-note" class="input" rows="3" maxlength="500" placeholder="Onde e quando vai ser a troca?" bind:value={note}></textarea>
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<div class="buttons">
		{#if oncancel}
			<button type="button" class="btn btn-ghost" onclick={oncancel}>Cancelar</button>
		{/if}
		<button class="btn btn-primary" disabled={busy}>
			<Icon name="gift" size={18} />{busy ? busyLabel : submitLabel}
		</button>
	</div>
</form>

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	.optional {
		color: #8c8c8c;
	}
	.money {
		position: relative;
		display: block;
	}
	.money .input {
		padding-left: 44px;
	}
	.prefix {
		position: absolute;
		left: 14px;
		top: 50%;
		transform: translateY(-50%);
		color: var(--muted);
	}
	textarea.input {
		height: auto;
		min-height: 88px;
		padding: 12px 14px;
		resize: vertical;
		line-height: 1.4;
		font-family: inherit;
	}
	/* Safari draws an empty date input shorter than the others, and a date at the top of a box
	   this tall unless it is centered. */
	input[type='date'] {
		display: flex;
		align-items: center;
		min-width: 0;
		-webkit-appearance: none;
		appearance: none;
		text-align: left;
	}
	input[type='date']::-webkit-date-and-time-value {
		text-align: left;
	}
	/* iPhones draw an empty date input as a blank box, with no format to fill in like other
	   browsers show: a placeholder says what it's for. Only there (the feature query is iOS's). */
	.date {
		position: relative;
		display: block;
	}
	.date-hint {
		display: none;
	}
	@supports (-webkit-touch-callout: none) {
		.date-hint {
			display: block;
			position: absolute;
			left: 15px;
			top: 50%;
			transform: translateY(-50%);
			color: #8c8c8c;
			pointer-events: none;
		}
	}
	.buttons {
		display: flex;
		gap: 10px;
	}
	.buttons .btn {
		flex: 1;
	}
</style>
