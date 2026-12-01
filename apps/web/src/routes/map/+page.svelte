<script lang="ts">
	import { page } from '$app/state';
	import { tick } from 'svelte';
	import { app } from '#lib/state/app.svelte';
	import { href } from '#lib/paths';
	import { campus, poiById, facultySlugByCode } from '#lib/content/campus';
	import { time } from '#lib/time';
	import { facultyColors } from '#lib/content/faculty-colors';
	import TopAppBar from '#lib/components/TopAppBar.svelte';
	import IconButton from '#lib/components/IconButton.svelte';
	import Dialog from '#lib/components/Dialog.svelte';
	import Button from '#lib/components/Button.svelte';
	import ListItem from '#lib/components/ListItem.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import type { Poi } from '#lib/content/types';

	const W = campus.map.width;
	const H = campus.map.height;
	// Separate closely spaced labels on narrow screens. Leader lines still point to the source locations.
	const labelPositions: Partial<Record<string, { x: number; y: number }>> = {
		canteen: { x: 123, y: 375 },
		dorms: { x: 59, y: 438 },
		wisie: { x: 177, y: 439 },
		wz: { x: 295, y: 411 },
		wmiit: { x: 321, y: 332 },
		rektorat: { x: 433, y: 284 }
	};
	const groups = [
		{ id: 'faculties', title: 'Wydziały', places: campus.pois.filter((p) => p.faculty) },
		{ id: 'places', title: 'Pozostałe miejsca', places: campus.pois.filter((p) => !p.faculty) }
	];

	let zoom = $state(1);
	let viewport: HTMLDivElement;
	let drawing: HTMLDivElement;
	let selected = $state<Poi | null>(null);
	let sheetOpen = $state(false);

	$effect(() => {
		const id = page.url.searchParams.get('poi');
		if (id && poiById[id]) open(poiById[id]);
	});

	const stationsAt = $derived(selected ? app.stations.filter((s) => s.poi === selected!.id) : []);
	const activePois = $derived(new Set(app.stations.map((s) => s.poi)));
	const visitedPois = $derived(
		new Set((app.progress?.scans ?? []).map((s) => app.stationById.get(s.stationId)?.poi).filter(Boolean) as string[])
	);

	async function changeZoom(delta: number) {
		const x = (viewport.scrollLeft + viewport.clientWidth / 2) / drawing.offsetWidth;
		const y = (viewport.scrollTop + viewport.clientHeight / 2) / drawing.offsetHeight;
		zoom = Math.min(3, Math.max(1, zoom + delta));
		await tick();
		viewport.scrollTo(x * drawing.offsetWidth - viewport.clientWidth / 2, y * drawing.offsetHeight - viewport.clientHeight / 2);
	}

	function open(p: Poi) {
		selected = p;
		sheetOpen = true;
	}
	function directions(p: Poi) {
		return `https://www.google.com/maps/dir/?api=1&destination=${p.lat},${p.lon}&travelmode=walking`;
	}
</script>

<svelte:head><title>Mapa kampusu · UniQuest</title></svelte:head>

<TopAppBar title="Mapa kampusu" back={page.url.searchParams.has('poi') || undefined}>
	{#snippet actions()}
		<IconButton icon="zoom_out" label="Oddal" disabled={zoom <= 1} onclick={() => changeZoom(-0.5)} />
		<IconButton icon="zoom_in" label="Przybliż" disabled={zoom >= 3} onclick={() => changeZoom(0.5)} />
	{/snippet}
</TopAppBar>

{#snippet marker(p: Poi)}
	{@const colors = p.faculty ? facultyColors[p.faculty] : undefined}
	<span class="marker" class:faculty={!!colors} class:with-tasks={activePois.has(p.id) && !visitedPois.has(p.id)} style:--fill={colors?.fill} style:--ink={colors?.ink} aria-hidden="true">
		{p.faculty ?? p.n}
		{#if visitedPois.has(p.id)}
			<span class="visited"><Icon name="check_circle" size={14} /></span>
		{/if}
	</span>
{/snippet}

{#snippet placeStatus(p: Poi)}
	{visitedPois.has(p.id) ? ', odwiedzone' : activePois.has(p.id) ? ', są tu zadania' : ''}
{/snippet}

<div class="page">
	<figure class="map-card">
		<div class="viewport" bind:this={viewport} role="region" aria-label="Plan kampusu Politechniki Lubelskiej">
			<div class="drawing" bind:this={drawing} style:--map-zoom={zoom} style:--map-ratio={W + ' / ' + H}>
				<svg class="terrain" viewBox="0 0 {W} {H}" preserveAspectRatio="none" aria-hidden="true">
					<defs>
						<pattern id="map-grid" width="32" height="32" patternUnits="userSpaceOnUse">
							<path d="M 0 32 V 0 H 32" fill="none" stroke="var(--map-grid)" />
						</pattern>
					</defs>
					<rect width={W} height={H} fill="url(#map-grid)" />
					<!-- The road and river are geographic reference points on the schematic. -->
					<path d="M 336 536 C 486 415, 630 463, 760 366 L 760 536 Z" fill="var(--map-green)" />
					<path d="M 412 553 C 526 450, 640 494, 782 402" fill="none" stroke="var(--map-water)" stroke-width="16" />
					<path d="M -8 48 C 221 30, 507 40, 768 19" fill="none" stroke="var(--map-road)" stroke-width="22" />
					<path d="M -8 48 C 221 30, 507 40, 768 19" fill="none" stroke="var(--map-grid)" stroke-width="2" stroke-dasharray="6 6" />
					{#each campus.pois as p (p.id)}
						{@const label = labelPositions[p.id]}
						{#if label}
							<path class="leader" d="M {p.x} {p.y} L {label.x} {label.y}" />
							<circle cx={p.x} cy={p.y} r="3" class="anchor" />
						{/if}
					{/each}
				</svg>
				<span class="map-label street" aria-hidden="true">{campus.map.street}</span>
				<span class="map-label north" aria-hidden="true">↑ N</span>
				<span class="map-label river" aria-hidden="true">{campus.map.river}</span>
				{#each campus.pois as p (p.id)}
					{@const label = labelPositions[p.id] ?? p}
					<button class="pin" type="button" aria-haspopup="dialog" style:left={label.x / W * 100 + '%'} style:top={label.y / H * 100 + '%'} onclick={() => open(p)}>
						{@render marker(p)}
						<span class="visually-hidden">{p.name}{@render placeStatus(p)}</span>
					</button>
				{/each}
			</div>
		</div>
		<figcaption class="map-caption body-small muted">
			<div class="map-key">
				<span><span class="key-tasks" aria-hidden="true"></span>Miejsce z zadaniami</span>
				<span><span class="key-visited"><Icon name="check_circle" size={17} /></span>Odwiedzone</span>
			</div>
			<p>Plan orientacyjny · <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">© współtwórcy OpenStreetMap</a></p>
		</figcaption>
	</figure>

	{#each groups as group (group.id)}
		<section class="legend-group" aria-labelledby={'map-' + group.id}>
			<h2 id={'map-' + group.id} class="title-small">{group.title}</h2>
			<ul class="legend">
				{#each group.places as p (p.id)}
					<li>
						<button type="button" class="leg interactive" aria-haspopup="dialog" onclick={() => open(p)}>
							{@render marker(p)}
							<span class="body-medium">{p.name}<span class="visually-hidden">{@render placeStatus(p)}</span></span>
						</button>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</div>

<Dialog bind:open={sheetOpen} title={selected?.name} sheet>
	{#if selected}
		<div class="stack">
			{#if selected.address}<p class="row"><Icon name="location_on" size={18} />{selected.address}</p>{/if}
			{#if stationsAt.length}
				<p class="title-small on-surface">Zadania w tym miejscu</p>
				{#each stationsAt as st (st.id)}
					<ListItem
						headline={st.name}
						supporting={st.sessions.map((s) => `${time(s.startsAt)}–${time(s.endsAt)}`).join(', ')}
						icon={app.progress?.scans.some((s) => s.stationId === st.id) ? 'check_circle' : 'flag'}
					/>
				{/each}
			{/if}
			<div class="row wrap">
				<Button icon="directions" href={directions(selected)} target="_blank" rel="noopener">Nawiguj</Button>
				{#if selected.faculty}
					<Button variant="tonal" icon="school" href={href('/explore/wydzialy/' + facultySlugByCode[selected.faculty])}>O wydziale</Button>
				{/if}
			</div>
		</div>
	{/if}
</Dialog>

<style>
	.page {
		gap: 16px;
	}
	.map-card {
		--map-ground: var(--md-sys-color-surface-container);
		--map-grid: color-mix(in srgb, var(--md-sys-color-outline) 30%, var(--map-ground));
		--map-green: color-mix(in srgb, #4a9f64 20%, var(--map-ground));
		--map-water: color-mix(in srgb, #3186a1 48%, var(--map-ground));
		--map-road: var(--md-sys-color-surface-container-lowest);
		border: 1px solid var(--md-sys-color-outline-variant);
		border-radius: var(--md-sys-shape-corner-large);
		overflow: hidden;
		background: var(--md-sys-color-surface-container-low);
	}
	.viewport {
		overflow: auto;
		background: var(--map-ground);
		max-height: 65dvh;
	}
	.drawing {
		position: relative;
		isolation: isolate;
		width: calc(var(--map-zoom) * 100%);
		min-height: calc(var(--map-zoom) * 264px);
		aspect-ratio: var(--map-ratio);
	}
	.terrain {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
	}
	.map-label {
		position: absolute;
		padding: 0 5px;
		border-radius: 4px;
		background: var(--md-sys-color-surface-container);
		color: var(--md-sys-color-on-surface-variant);
		font: var(--md-sys-typescale-label-small);
		pointer-events: none;
	}
	.street {
		left: 7%;
		top: 2%;
	}
	.north {
		right: 3%;
		top: 7%;
	}
	.river {
		right: 4%;
		bottom: 3%;
	}
	.leader {
		fill: none;
		stroke: var(--md-sys-color-outline);
		stroke-width: 1.25;
		vector-effect: non-scaling-stroke;
	}
	.anchor {
		fill: var(--md-sys-color-on-surface-variant);
	}
	.pin {
		position: absolute;
		transform: translate(-50%, -50%);
		display: grid;
		place-items: center;
		min-width: 26px;
		min-height: 26px;
		padding: 0;
		border: 0;
		border-radius: 8px;
		background: transparent;
		cursor: pointer;
	}
	.pin:hover,
	.pin:focus-visible {
		z-index: 1;
	}
	.marker {
		position: relative;
		min-width: 24px;
		height: 24px;
		display: grid;
		place-items: center;
		padding: 0 4px;
		border-radius: 7px;
		border: 1px solid var(--md-sys-color-outline-variant);
		background: var(--fill, var(--md-sys-color-surface-container-lowest));
		color: var(--ink, var(--md-sys-color-on-surface));
		font: var(--md-sys-typescale-label-small);
		flex: none;
	}
	.marker.faculty {
		min-width: 38px;
		height: 26px;
		border-color: transparent;
		font-family: var(--md-ref-typeface-pixel);
	}
	.pin .marker {
		box-shadow: var(--md-sys-elevation-1);
	}
	.marker.with-tasks {
		outline: 1px dashed var(--md-sys-color-on-surface-variant);
		outline-offset: 2px;
	}
	.pin:focus-visible .marker {
		outline: none;
	}
	.visited {
		position: absolute;
		right: -6px;
		top: -7px;
		border-radius: 50%;
		background: var(--md-sys-color-success-container);
		color: var(--md-sys-color-on-success-container);
	}
	.map-caption {
		display: grid;
		gap: 6px;
		padding: 10px 12px;
	}
	.map-key {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 14px;
	}
	.map-key > span {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.key-tasks {
		width: 14px;
		height: 14px;
		border: 1px dashed currentColor;
		border-radius: 4px;
	}
	.key-visited {
		color: var(--md-sys-color-success);
	}
	.legend-group {
		display: grid;
		gap: 4px;
	}
	.legend {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 265px), 1fr));
		gap: 2px 12px;
	}
	.leg {
		width: 100%;
		min-height: 48px;
		display: grid;
		grid-template-columns: 44px 1fr;
		justify-items: start;
		align-items: center;
		gap: 8px;
		padding: 6px;
		border: none;
		background: transparent;
		text-align: left;
		border-radius: var(--md-sys-shape-corner-medium);
	}
	.on-surface {
		color: var(--md-sys-color-on-surface);
	}
</style>
