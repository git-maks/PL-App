<script lang="ts">
	import { page } from '$app/state';
	import { tick } from 'svelte';
	import { app, errorMessage } from '#lib/state/app.svelte';
	import { isDemo, type AdminStation, type EditionInput, type EditionStatus, type Event, type StationDetails, type StationSlotInput } from '#lib/api';
	import { href } from '#lib/paths';
	import { faculties } from '#lib/content';
	import { campus } from '#lib/content/campus';
	import { ask } from '#lib/state/modal.svelte';
	import { toast } from '#lib/state/toast.svelte';
	import AuthGate from '#lib/components/AuthGate.svelte';
	import Button from '#lib/components/Button.svelte';
	import Card from '#lib/components/Card.svelte';
	import TextField from '#lib/components/TextField.svelte';
	import TopAppBar from '#lib/components/TopAppBar.svelte';

	const statuses = { draft: 'Szkic', active: 'Aktywna', finished: 'Zakończona' };
	let events = $state<Event[]>([]);
	let rows = $state<AdminStation[]>([]);
	let selectedID = $state('');
	const edition = $derived(events.find((event) => event.id === selectedID));
	let loading = $state(false);
	let saving = $state(false);
	let error = $state('');
	let ready = $state(false);
	let createEvent = $state(false);
	let editionInput = $state<EditionInput>({ name: '', startsAt: '', endsAt: '' });
	let editID = $state<string | null>(null);
	let form = $state<StationDetails | null>(null);
	let editor = $state<HTMLElement>();
	let moderationID = $state('');
	let moderators = $state('');

	function local(iso: string, timeZone: string) {
		const parts = new Intl.DateTimeFormat('pl-PL', {
			timeZone, year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23'
		}).formatToParts(new Date(iso));
		const d = Object.fromEntries(parts.map(({ type, value }) => [type, value]));
		return `${d.year}-${d.month}-${d.day}T${d.hour}:${d.minute}`;
	}

	function showSlot(slot: { startsAt: string; endsAt: string }, timeZone: string) {
		return new Intl.DateTimeFormat('pl-PL', { timeZone, day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
			.formatRange(new Date(slot.startsAt), new Date(slot.endsAt));
	}

	async function select(id: string) {
		selectedID = id;
		form = null;
		moderationID = '';
		rows = [];
		error = '';
		if (!id) return;
		loading = true;
		try {
			const result = await app.api.adminStations(id);
			if (selectedID === id) rows = result;
		} catch (e) {
			if (selectedID === id) error = errorMessage(e);
		} finally {
			if (selectedID === id) loading = false;
		}
	}

	async function load() {
		error = '';
		try {
			events = await app.api.adminEvents();
			const requested = page.url.searchParams.get('edycja');
			const target = events.find((e) => e.id === requested) ?? events.find((e) => e.status === 'active') ?? events[0];
			await select(target?.id ?? '');
			ready = true;
		} catch (e) {
			error = errorMessage(e);
		}
	}

	$effect(() => {
		if (!isDemo && app.me?.role === 'admin') void load();
	});

	async function saveEdition(e: SubmitEvent) {
		e.preventDefault();
		saving = true;
		error = '';
		try {
			const created = await app.api.createEdition(editionInput);
			events = [created, ...events];
			editionInput = { name: '', startsAt: '', endsAt: '' };
			createEvent = false;
			await select(created.id);
		} catch (e) {
			error = errorMessage(e);
		} finally {
			saving = false;
		}
	}

	async function changeStatus(target: Event, status: EditionStatus) {
		const ok = await ask({
			title: status === 'active' ? 'Uruchomić tę edycję?' : 'Zakończyć tę edycję?',
			body: status === 'active' ? 'Uczestnicy zobaczą ten program. Dotychczasowa aktywna edycja zostanie zakończona.' : 'Uczestnicy przestaną mieć dostęp do skanowania w tej edycji.',
			confirm: status === 'active' ? 'Uruchom' : 'Zakończ edycję'
		});
		if (!ok) return;
		saving = true;
		error = '';
		try {
			await app.api.setEditionStatus(target.id, status);
			events = await app.api.adminEvents();
			await app.reloadEvent();
			toast(status === 'active' ? 'Edycja jest aktywna.' : 'Edycja została zakończona.');
		} catch (e) {
			error = errorMessage(e);
		} finally {
			saving = false;
		}
	}

	function newSlot(event: Event): StationSlotInput {
		return { room: '', startsAt: local(event.startsAt, event.timezone), endsAt: '' };
	}

	async function openEditor(event: Event, row?: AdminStation) {
		moderationID = '';
		error = '';
		const st = row?.station;
		editID = st?.id ?? null;
		form = st ? {
			name: st.name, description: st.description, kind: st.kind, faculty: st.faculty ?? null, poi: st.poi,
			sessions: st.sessions.map((slot) => ({
				id: slot.id, room: slot.room, startsAt: local(slot.startsAt, event.timezone), endsAt: local(slot.endsAt, event.timezone)
			}))
		} : { name: '', description: '', kind: 'workshop', faculty: null, poi: '', sessions: [newSlot(event)] };
		await tick();
		editor?.querySelector('input')?.focus();
	}

	async function saveStation(e: SubmitEvent, event: Event) {
		e.preventDefault();
		if (!form) return;
		saving = true;
		error = '';
		try {
			if (editID) await app.api.patchStation(editID, { details: form });
			else await app.api.createStation(event.id, form);
			await select(event.id);
			if (event.status === 'active') await app.reloadEvent();
			toast('Stacja zapisana.');
		} catch (e) {
			error = errorMessage(e);
		} finally {
			saving = false;
		}
	}

	function editModerators(row: AdminStation) {
		form = null;
		moderationID = row.station.id;
		moderators = row.staffEmails.join('\n');
		error = '';
	}

	async function saveModerators(e: SubmitEvent, event: Event) {
		e.preventDefault();
		saving = true;
		error = '';
		try {
			await app.api.patchStation(moderationID, { staffEmails: moderators.split(/[\s,;]+/).filter(Boolean) });
			await select(event.id);
			toast('Moderatorzy zapisani.');
		} catch (e) {
			error = errorMessage(e);
		} finally {
			saving = false;
		}
	}

	async function archive(event: Event, row: AdminStation) {
		if (!row.archived && !(await ask({
			title: 'Wycofać stację z programu?',
			body: 'Stacja zniknie z programu i skanowanie zostanie zablokowane. Dotychczasowe wizyty zostaną w statystykach.',
			confirm: 'Wycofaj stację'
		}))) return;
		saving = true;
		error = '';
		try {
			await app.api.patchStation(row.station.id, { archived: !row.archived });
			await select(event.id);
			if (event.status === 'active') await app.reloadEvent();
			toast(row.archived ? 'Stacja wróciła do programu.' : 'Stacja została wycofana.');
		} catch (e) {
			error = errorMessage(e);
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Edycje i stacje · UniQuest</title></svelte:head>

<AuthGate>
	<TopAppBar title="Edycje i stacje" back={href('/admin')} />
	<div class="page">
		{#if app.me?.role !== 'admin'}
			<p>Brak uprawnień administratora.</p>
		{:else if isDemo}
			<p>Zarządzanie edycjami jest dostępne w wersji serwerowej.</p>
		{:else}
			{#if ready}
				<Card variant="outlined">
					<div class="stack">
						{#if events.length}
							<label class="field">Edycja
								<select value={selectedID} disabled={loading || saving} onchange={(e) => void select(e.currentTarget.value)}>
									{#each events as event (event.id)}
										<option value={event.id}>{event.name} · {statuses[event.status]}</option>
									{/each}
								</select>
							</label>
						{/if}
						{#if edition}
							<p class="body-small muted">{showSlot(edition, edition.timezone)} · {edition.timezone}</p>
						{/if}
						<div class="row wrap">
							<Button variant="tonal" icon="event" disabled={saving} onclick={() => (createEvent = !createEvent)}>Nowa edycja</Button>
							{#if edition && edition.status !== 'draft'}
								<Button variant="text" icon="download" href={app.api.analyticsCsvUrl(edition.id) ?? undefined}>Wyniki CSV</Button>
							{/if}
							{#if edition?.status === 'draft'}
								<Button disabled={saving || loading || !rows.some((row) => !row.archived)} onclick={() => changeStatus(edition!, 'active')}>Uruchom edycję</Button>
							{:else if edition?.status === 'active'}
								<Button variant="outlined" disabled={saving} onclick={() => changeStatus(edition!, 'finished')}>Zakończ edycję</Button>
							{/if}
						</div>
					</div>
				</Card>
			{/if}

			{#if createEvent}
				<Card variant="filled">
					<form class="stack" onsubmit={saveEdition}>
						<h2 class="title-medium">Nowa edycja</h2>
						<TextField label="Nazwa edycji" bind:value={editionInput.name} maxlength={120} required />
						<div class="times">
							<label class="field">Początek edycji <input type="datetime-local" bind:value={editionInput.startsAt} required /></label>
							<label class="field">Koniec edycji <input type="datetime-local" bind:value={editionInput.endsAt} required /></label>
						</div>
						<p class="body-small muted">Czas lokalny w Polsce.</p>
						<Button type="submit" loading={saving}>Zapisz szkic</Button>
					</form>
				</Card>
			{/if}

			{#if error}<p class="error body-medium" role="alert">{error}</p>{/if}
			{#if loading || (!ready && !error)}
				<p class="body-medium" role="status">Wczytuję dane…</p>
			{:else if edition}
				<div class="row wrap">
					<h2 class="section-title">Stacje</h2>
					<span class="spacer"></span>
					{#if edition.status !== 'finished'}
						<Button variant="tonal" disabled={saving} onclick={() => openEditor(edition!)}>Dodaj stację</Button>
					{/if}
				</div>

				{#if form}
					<section bind:this={editor}>
						<Card variant="filled">
							<form class="stack" onsubmit={(e) => saveStation(e, edition!)}>
								<h3 class="title-medium">{editID ? 'Edytuj stację' : 'Nowa stacja'}</h3>
								<TextField label="Nazwa stacji" bind:value={form.name} maxlength={120} required />
								<label class="field">Opis zajęć <textarea bind:value={form.description} rows="3" maxlength="1000"></textarea></label>
								<label class="field">Rodzaj zajęć
									<select bind:value={form.kind}>
										<option value="workshop">Warsztat</option><option value="presentation">Prezentacja</option>
										<option value="show">Pokaz</option><option value="place">Punkt na kampusie</option>
									</select>
								</label>
								<label class="field">Wydział
									<select bind:value={form.faculty}>
										<option value={null}>Kampus · bez wydziału</option>
										{#each faculties as faculty (faculty.code)}<option value={faculty.code}>{faculty.name}</option>{/each}
									</select>
								</label>
								<label class="field">Miejsce na mapie
									<select bind:value={form.poi} required>
										<option value="">Wybierz miejsce</option>
										{#each campus.pois as poi (poi.id)}<option value={poi.id}>{poi.name}</option>{/each}
									</select>
								</label>
								{#each form.sessions as slot, index (slot)}
									<fieldset class="stack">
										<legend class="label-large">Termin {index + 1}</legend>
										<TextField label="Sala" bind:value={slot.room} maxlength={120} />
										<div class="times">
											<label class="field">Początek zajęć <input type="datetime-local" bind:value={slot.startsAt} required /></label>
											<label class="field">Koniec zajęć <input type="datetime-local" bind:value={slot.endsAt} required /></label>
										</div>
										{#if form.sessions.length > 1}
											<Button variant="text" disabled={saving} onclick={() => form?.sessions.splice(index, 1)}>Usuń termin {index + 1}</Button>
										{/if}
									</fieldset>
								{/each}
								<p class="body-small muted">Skanowanie zaczyna się do 10 min przed końcem zajęć i trwa 15 min po zakończeniu. Obsługa może sterować oknem ręcznie.</p>
								<Button variant="outlined" disabled={saving || form.sessions.length >= 50} onclick={() => form?.sessions.push(newSlot(edition!))}>Dodaj termin</Button>
								<div class="row wrap">
									<Button type="submit" loading={saving}>Zapisz stację</Button>
									<Button variant="text" disabled={saving} onclick={() => (form = null)}>Anuluj</Button>
								</div>
							</form>
						</Card>
					</section>
				{/if}

				{#if rows.length === 0}<p class="body-medium muted">W tej edycji nie ma jeszcze stacji.</p>{/if}
				{#each rows as row (row.station.id)}
					<Card variant="outlined">
						<div class="stack">
							<div>
								<h3 class="title-medium">{row.station.name}</h3>
								{#if row.archived}<p class="label-medium muted">Wycofana z programu</p>{/if}
								{#each row.station.sessions as slot (slot.id)}
									<p class="body-small muted">{showSlot(slot, edition.timezone)}{slot.room ? ' · ' + slot.room : ''}</p>
								{/each}
								<p class="body-small">Moderatorzy: {row.staffEmails.join(', ') || 'brak'}</p>
							</div>
							{#if edition.status !== 'finished'}
								<div class="row wrap">
									{#if !row.archived}
										<Button variant="tonal" icon="download" href={href('/staff/poster?id=' + row.station.id + '&edycja=' + edition.id)}>Plakat QR</Button>
										<Button variant="text" disabled={saving} onclick={() => openEditor(edition!, row)}>Edytuj</Button>
										<Button variant="text" disabled={saving} onclick={() => editModerators(row)}>Przypisz moderatorów</Button>
									{/if}
									<Button variant="text" disabled={saving} onclick={() => archive(edition!, row)}>{row.archived ? 'Przywróć' : 'Wycofaj'}</Button>
								</div>
								{#if moderationID === row.station.id}
									<form class="stack" onsubmit={(e) => saveModerators(e, edition!)}>
										<label class="field">E-maile moderatorów <textarea bind:value={moderators} rows="3" autocomplete="off"></textarea></label>
										<p class="body-small muted">Wpisz adresy zweryfikowanych kont, po jednym w wierszu. Pusta lista usuwa przypisania tej stacji.</p>
										<div class="row wrap">
											<Button type="submit" loading={saving}>Zapisz moderatorów</Button>
											<Button variant="text" disabled={saving} onclick={() => (moderationID = '')}>Anuluj</Button>
										</div>
									</form>
								{/if}
							{/if}
						</div>
					</Card>
				{/each}
			{/if}
		{/if}
	</div>
</AuthGate>

<style>
	.field {
		display: grid;
		gap: 4px;
		min-width: 0;
		font: var(--md-sys-typescale-body-medium);
	}
	.field :is(input, select, textarea) {
		width: 100%;
		min-width: 0;
		min-height: 44px;
		padding: 8px;
		border: 1px solid var(--md-sys-color-outline);
		border-radius: var(--md-sys-shape-corner-small);
		background: var(--md-sys-color-surface);
	}
	.times {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 210px), 1fr));
		gap: 12px;
	}
	fieldset {
		min-width: 0;
		margin: 0;
		padding: 12px;
		border: 1px solid var(--md-sys-color-outline-variant);
		border-radius: var(--md-sys-shape-corner-medium);
	}
	.error {
		color: var(--md-sys-color-error);
	}
</style>
