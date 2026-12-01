<script lang="ts">
	import { onDestroy } from 'svelte';
	import { app, errorMessage } from '#lib/state/app.svelte';
	import { href } from '#lib/paths';
	import { poiById } from '#lib/content/campus';
	import { faculties, facultyByCode } from '#lib/content';
	import { facultyColors } from '#lib/content/faculty-colors';
	import { normalize } from '#lib/content/search';
	import { time } from '#lib/time';
	import { enablePush } from '#lib/pwa/push';
	import { toast } from '#lib/state/toast.svelte';
	import TextField from '#lib/components/TextField.svelte';
	import Card from '#lib/components/Card.svelte';
	import Dialog from '#lib/components/Dialog.svelte';
	import Button from '#lib/components/Button.svelte';
	import FacultyBadge from '#lib/components/FacultyBadge.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import IconButton from '#lib/components/IconButton.svelte';
	import Skeleton from '#lib/components/Skeleton.svelte';
	import type { Session, Station } from '#lib/api';

	const KIND: Record<Station['kind'], string> = { workshop: 'Warsztat', presentation: 'Prezentacja', show: 'Pokaz', place: 'Miejsce' };
	const filterOptions = [
		{ code: null, name: 'Wszystkie wydziały', icon: 'filter_list' },
		...faculties.map(({ code, name }) => ({ code, name })),
		{ code: 'other', name: 'Kampus', icon: 'map' }
	] as const;

	let filter = $state<string | null>(null);
	let filterOpen = $state(false);
	const selectedFaculty = $derived(filter ? facultyByCode[filter] : undefined);
	let query = $state('');
	let now = $state(Date.now());
	const tick = setInterval(() => (now = Date.now()), 30_000);
	onDestroy(() => clearInterval(tick));

	const visited = $derived(new Set(app.progress?.scans.map((s) => s.stationId) ?? []));

	interface Item {
		station: Station;
		session: Session;
		bucket: 'now' | 'soon' | 'later' | 'past';
	}
	const items = $derived.by(() => {
		const out: Item[] = [];
		const search = normalize(query.trim());
		for (const st of app.stations) {
			if (filter === 'other' ? st.faculty !== null : filter && st.faculty !== filter) continue;
			if (search && !normalize(st.name).includes(search)) continue;
			for (const se of st.sessions) {
				const start = new Date(se.startsAt).getTime();
				const end = new Date(se.endsAt).getTime();
				const close = new Date(se.scanClosesAt).getTime();
				const bucket = now >= start && now <= close ? 'now' : start > now && start - now <= 60 * 60_000 ? 'soon' : start > now ? 'later' : end < now ? 'past' : 'later';
				out.push({ station: st, session: se, bucket });
			}
		}
		return out.sort((a, b) => a.session.startsAt.localeCompare(b.session.startsAt));
	});
	const groups = $derived(
		(
			[
				['now', 'Teraz'],
				['soon', 'W ciągu godziny'],
				['later', 'Później'],
				['past', 'Zakończone']
			] as const
		)
			.map(([key, title]) => ({ key, title, items: items.filter((i) => i.bucket === key) }))
			.filter((g) => g.items.length)
	);
	const total = $derived(app.stations.length);

	function chooseFaculty(code: string | null) {
		filter = code;
		filterOpen = false;
	}

	async function remind(sessionId: string) {
		try {
			const on = await app.toggleReminder(sessionId);
			if (on) {
				// Ask about push once; after "Nie teraz" reminders stay in-app only (settings can still enable push).
				const res = await enablePush(app.api, { skipIfDismissed: true }).catch(() => 'unsupported' as const);
				toast(res === 'enabled' ? 'Przypomnimy Ci 10 minut przed startem.' : 'Przypomnienie zapisane – zobaczysz je w aplikacji.');
			}
		} catch (e) {
			toast(errorMessage(e));
		}
	}
</script>

<svelte:head><title>Zadania · UniQuest</title></svelte:head>

<div class="page tab-page">
	<h1 class="visually-hidden">Zadania</h1>
	{#if !app.ready}
		<Skeleton lines={5} />
	{:else if !app.event}
		<Card variant="tertiary">
			<p class="body-medium">Teraz nie trwa żadne wydarzenie UniQuest. Agenda pojawi się tu przed najbliższym Dniem Otwartym.</p>
		</Card>
	{:else}
		<Card variant="primary">
			<div class="row">
				<Icon name="event" />
				<div class="grow">
					<p class="title-small">{app.event.name}</p>
					<p class="body-small">Odwiedzone stacje: {visited.size}/{total}</p>
				</div>
			</div>
		</Card>

		<div class="filters">
			<div role="search" aria-label="Warsztaty">
				<TextField type="search" label="Szukaj warsztatu" bind:value={query} />
			</div>
			<button class="filter interactive" type="button" aria-haspopup="dialog" aria-expanded={filterOpen} onclick={() => (filterOpen = true)}>
				{#if selectedFaculty}
					<FacultyBadge code={selectedFaculty.code} small />
				{:else}
					<Icon name="filter_list" size={20} />
				{/if}
				<span class="grow">{selectedFaculty?.name ?? (filter === 'other' ? 'Kampus' : 'Wybierz wydział')}</span>
				<span class="chevron"><Icon name="chevron_right" size={20} /></span>
			</button>
		</div>
		<div role="status" class:visually-hidden={items.length > 0}>
			{#if items.length === 0}
				<p class="body-medium muted">Brak zajęć pasujących do wyszukiwania i filtrów.</p>
			{/if}
		</div>

		{#each groups as g (g.key)}
			<section class="stack" aria-labelledby="g-{g.key}">
				<h2 id="g-{g.key}" class="section-title">{g.title}</h2>
				{#each g.items as { station, session } (session.id)}
					{@const done = visited.has(station.id)}
					{@const reminded = app.reminders.includes(session.id)}
					{@const faculty = station.faculty ? facultyByCode[station.faculty] : undefined}
					<article class="quest" class:done style:--faculty-accent={faculty && facultyColors[faculty.code]?.fill}>
						<div class="body">
							<div class="meta label-small">
								<span class="time muted">
									<time datetime={session.startsAt}>{time(session.startsAt)}</time> - <time datetime={session.endsAt}>{time(session.endsAt)}</time>
								</span>
								<span>{KIND[station.kind]}</span>
								{#if station.team}<span class="team"><Icon name="groups" size={14} /> drużynowe</span>{/if}
							</div>
							{#if station.description || faculty}
								<details>
									<summary class="title-medium">
										{station.name}
										<Icon name="chevron_right" size={20} />
									</summary>
									{#if station.description}<p class="body-small muted description">{station.description}</p>{/if}
									{#if faculty}<p class="body-small muted description">{faculty.name}</p>{/if}
								</details>
							{:else}
								<h3 class="title-medium">{station.name}</h3>
							{/if}
							<a class="where body-small" href={href('/map?poi=' + station.poi)}>
								<Icon name="location_on" size={16} />{poiById[station.poi]?.name ?? station.poi}{session.room ? ` · ${session.room}` : ''}
							</a>
						</div>
						<div class="side">
							{#if done}
								<span class="check" title="Zaliczone"><Icon name="check_circle" label="Zaliczone" /></span>
							{:else if g.key === 'soon' || g.key === 'later'}
								<IconButton icon={reminded ? 'notifications_active' : 'notifications'} label={reminded ? 'Wyłącz przypomnienie' : 'Przypomnij mi'} selected={reminded} onclick={() => remind(session.id)} />
							{/if}
						</div>
					</article>
				{/each}
			</section>
		{/each}
	{/if}
</div>

<Dialog bind:open={filterOpen} title="Wybierz wydział" sheet>
	<div class="filter-options">
		{#each filterOptions as option (option.code)}
			<button class="filter-option interactive" type="button" aria-pressed={option.code === filter} onclick={() => chooseFaculty(option.code)}>
				{#if 'icon' in option}
					<span class="filter-icon"><Icon name={option.icon} size={20} /></span>
				{:else}
					<FacultyBadge code={option.code} small />
				{/if}
				<span class="grow">{option.name}</span>
				{#if option.code === filter}<Icon name="check_circle" size={20} />{/if}
			</button>
		{/each}
	</div>
	{#snippet actions()}
		<Button variant="text" onclick={() => (filterOpen = false)}>Zamknij</Button>
	{/snippet}
</Dialog>

<style>
	.grow {
		flex: 1;
		min-width: 0;
	}
	.filters,
	.filter-options {
		display: grid;
		gap: 8px;
	}
	.filter-options {
		gap: 4px;
	}
	.filter,
	.filter-option {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 48px;
		padding: 6px 12px;
		border-radius: var(--md-sys-shape-corner-medium);
		text-align: left;
		overflow-wrap: anywhere;
		font: var(--md-sys-typescale-label-large);
	}
	.filter {
		border: 1px solid var(--md-sys-color-outline);
		background: var(--md-sys-color-surface-container-low);
	}
	.chevron {
		transform: rotate(90deg);
	}
	.filter-option {
		border: 1px solid transparent;
		background: transparent;
		color: var(--md-sys-color-on-surface);
	}
	.filter-option[aria-pressed='true'] {
		background: var(--md-sys-color-primary-container);
		color: var(--md-sys-color-on-primary-container);
	}
	.filter-icon {
		display: grid;
		place-items: center;
		width: 52px;
		flex: none;
	}
	.quest {
		display: flex;
		gap: 12px;
		padding: 12px;
		border-radius: var(--md-sys-shape-corner-large);
		background: var(--md-sys-color-surface-container-low);
		background: color-mix(in srgb, var(--faculty-accent, transparent) 9%, var(--md-sys-color-surface-container-low));
		border: 1px solid var(--md-sys-color-outline-variant);
		border-inline-start: 4px solid var(--faculty-accent, var(--md-sys-color-outline-variant));
	}
	.quest.done {
		background: color-mix(in srgb, var(--md-sys-color-success-container) 45%, var(--md-sys-color-surface));
		border-color: var(--md-sys-color-success-container);
		border-inline-start-color: var(--faculty-accent, var(--md-sys-color-success));
	}
	.time {
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.body {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 10px;
		align-items: center;
		color: var(--md-sys-color-primary);
		text-transform: uppercase;
		letter-spacing: 0.04em;
	}
	.team {
		display: inline-flex;
		align-items: center;
		gap: 2px;
		color: var(--md-sys-color-tertiary);
	}
	.where {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		text-decoration: none;
	}
	summary {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		min-height: 32px;
		list-style: none;
		cursor: pointer;
		overflow-wrap: anywhere;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	summary :global(svg),
	.where :global(svg) {
		flex: none;
	}
	summary :global(svg) {
		transform: rotate(90deg);
	}
	details[open] summary :global(svg) {
		transform: rotate(-90deg);
	}
	.description {
		margin-top: 4px;
	}
	.side {
		flex: none;
		display: flex;
		align-items: flex-start;
	}
	.check {
		color: var(--md-sys-color-success);
		padding: 12px;
	}
</style>
