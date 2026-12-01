<script lang="ts">
	import { page } from '$app/state';
	import { app, errorMessage } from '#lib/state/app.svelte';
	import { href } from '#lib/paths';
	import type { StationPoster } from '#lib/api';
	import AuthGate from '#lib/components/AuthGate.svelte';
	import Button from '#lib/components/Button.svelte';
	import IconButton from '#lib/components/IconButton.svelte';
	import QrCode from '#lib/qr/QrCode.svelte';

	const id = $derived(page.url.searchParams.get('id'));
	const edition = $derived(page.url.searchParams.get('edycja'));
	const back = $derived(href(edition ? '/admin/stations?edycja=' + encodeURIComponent(edition) : '/staff'));
	let poster = $state<StationPoster | null>(null);
	let error = $state<string | null>(null);
	let qr = $state<HTMLDivElement>();
	const formatSlot = $derived(poster && new Intl.DateTimeFormat('pl-PL', {
		timeZone: poster.timezone, day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit'
	}));

	$effect(() => {
		const stationID = id;
		poster = null;
		error = null;
		if (!app.me || !stationID) return;
		let current = true;
		app.api.stationPoster(stationID).then(
			(result) => { if (current) poster = result; },
			(err) => { if (current) error = errorMessage(err); }
		);
		return () => { current = false; };
	});

	function download() {
		const svg = qr?.querySelector('svg');
		if (!poster || !svg) return;
		const url = URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(svg)], { type: 'image/svg+xml' }));
		const a = document.createElement('a');
		a.href = url;
		a.download = `uniquest-${poster.station.slug}.svg`;
		a.click();
		setTimeout(() => URL.revokeObjectURL(url), 5000);
	}
</script>

<svelte:head><title>Plakat stacji · UniQuest</title></svelte:head>

<AuthGate>
	<div class="actions no-print">
		<IconButton icon="close" label="Zamknij" href={back} />
		<span class="spacer"></span>
		<Button variant="outlined" icon="download" disabled={!poster} onclick={download}>Pobierz QR (SVG)</Button>
		<Button variant="tonal" disabled={!poster} onclick={() => print()}>Drukuj / zapisz PDF</Button>
	</div>
	{#if error}
		<p class="poster" role="alert">{error}</p>
	{:else if poster && formatSlot}
		<article class="poster">
			<p class="kicker label-large">UniQuest · Politechnika Lubelska</p>
			<p class="body-medium">{poster.eventName}</p>
			<h1 class="headline-medium">{poster.station.name}</h1>
			<div class="qr" bind:this={qr}>
				<QrCode text={poster.payload} size={360} label="Kod QR stacji {poster.station.name}" />
			</div>
			<p class="title-medium">Zeskanuj kod i oceń zajęcia</p>
			{#each poster.station.sessions as slot (slot.id)}
				<p class="body-medium">{formatSlot.formatRange(new Date(slot.startsAt), new Date(slot.endsAt))}{slot.room ? ' · ' + slot.room : ''}</p>
			{/each}
			<p class="body-small note">Kod działa podczas tej edycji w otwartym oknie skanowania stacji.</p>
		</article>
	{:else if id}
		<p class="poster" role="status">Przygotowuję plakat…</p>
	{:else}
		<p class="poster">Wybierz stację, aby otworzyć plakat.</p>
	{/if}
</AuthGate>

<style>
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		padding: 8px 12px;
	}
	.poster {
		max-width: 560px;
		margin: 0 auto;
		padding: 24px 16px 48px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		text-align: center;
	}
	.qr {
		width: min(100%, 360px);
	}
	.kicker {
		color: var(--md-sys-color-primary);
	}
	.note {
		color: var(--md-sys-color-on-surface-variant);
	}
	@media print {
		.no-print { display: none !important; }
		:global(body) { background: white; }
		.poster, .kicker, .note { color: black; }
		.poster { break-inside: avoid; }
	}
</style>
