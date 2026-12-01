<script lang="ts">
	import { goto } from '$app/navigation';
	import { href } from '#lib/paths';
	import { guide } from '#lib/state/guide.svelte';
	import { app } from '#lib/state/app.svelte';
	import { defaultGameConfig } from '#lib/content/archetypes';
	import Button from './Button.svelte';

	let { path }: { path: string } = $props();

	const destination = ['/quests', '/map', '/hero'];
	const current = $derived(guide.step);
	const minimum = $derived(app.event?.config.minScansForCard ?? defaultGameConfig.minScansForCard);
	const steps = $derived([
		{ title: 'Zacznijmy od zadań', text: 'Tu wybierzesz warsztat, sprawdzisz godziny i rozwiniesz jego opis.', action: 'Otwórz Zadania' },
		{ title: 'Teraz znajdź drogę', text: 'Na mapie pulsują miejsca z zadaniami. Stuknij punkt, by zobaczyć, co się tam odbywa.', action: 'Otwórz Mapę' },
		{ title: 'Na stacji użyj skanera', text: 'Kodu szukaj na ekranie lub plakacie. Po skanie oceń zajęcia, żeby zdobyć punkty.', action: 'Przejdź do Bohatera' },
		{ title: 'Tu rośnie Twój bohater', text: `Po ocenieniu co najmniej ${minimum} aktywności odblokujesz kartę postaci i rekomendacje.`, action: 'Zakończ samouczek' }
	]);
	const step = $derived(steps[current]);

	$effect(() => {
		if (current >= 0 && current < destination.length && path === destination[current]) {
			guide.step = current + 1;
		}
	});

	function advance() {
		const next = destination[current];
		if (next) void goto(href(next));
		else guide.step = -1;
	}
</script>

{#if step}
	<aside class="guide" aria-label="Samouczek">
		<div aria-live="polite">
			<p class="label-small muted">Samouczek · {current + 1}/{steps.length}</p>
			<p class="title-medium">{step.title}</p>
			<p class="body-small">{step.text}</p>
		</div>
		<div class="actions">
			<Button variant="text" onclick={() => (guide.step = -1)}>Pomiń samouczek</Button>
			<Button onclick={advance}>{step.action}</Button>
		</div>
	</aside>
{/if}

<style>
	.guide {
		position: fixed;
		z-index: 19;
		inset-inline: var(--uq-gutter);
		bottom: calc(var(--uq-nav-height) + var(--uq-safe-bottom) + 32px);
		max-width: 430px;
		max-height: 48dvh;
		overflow-y: auto;
		margin-inline: auto;
		padding: 14px;
		border: 1px solid var(--md-sys-color-outline-variant);
		border-radius: var(--md-sys-shape-corner-large);
		background: var(--md-sys-color-surface-container-lowest);
		color: var(--md-sys-color-on-surface);
		box-shadow: var(--md-sys-elevation-3);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 4px;
		margin-top: 8px;
	}
</style>
