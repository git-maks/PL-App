<script lang="ts">
	import { page } from '$app/state';
	import { app } from '#lib/state/app.svelte';
	import { defaultGameConfig } from '#lib/content/archetypes';
	import { href } from '#lib/paths';
	import TopAppBar from '#lib/components/TopAppBar.svelte';
	import Card from '#lib/components/Card.svelte';

	const minimum = $derived(app.event?.config.minScansForCard ?? defaultGameConfig.minScansForCard);
	const back = $derived(href(page.url.searchParams.get('z') === 'ustawienia' ? '/settings' : '/'));
</script>

<svelte:head>
	<title>Zasady gry · UniQuest</title>
	<meta name="description" content="Jak zdobywać punkty i odblokować kartę postaci w UniQuest." />
</svelte:head>

<TopAppBar title="Zasady gry" {back} />
<article class="page">
	<Card variant="primary">
		<p class="title-medium">Dołącz za darmo. Zacznij od dowolnych zajęć.</p>
	</Card>
	<Card variant="outlined">
		<ol class="rules body-medium">
			<li><strong>Wybierz zajęcia.</strong> Godziny znajdziesz w Zadaniach, a drogę na Mapie.</li>
			<li><strong>Zeskanuj QR.</strong> Prowadzący pokaże kod na ekranie lub plakacie. Na stacji możesz też poprosić o dostępny kod ręczny.</li>
			<li><strong>Oceń zajęcia od 1 do 5.</strong> Ocena daje punkty. Każdą stację zaliczysz raz.</li>
			<li><strong>Odblokuj kartę postaci.</strong> Potrzebujesz ocen z co najmniej {minimum} aktywności.</li>
			<li><strong>Skanuj na miejscu.</strong> Kod działa w oknie skanowania stacji. Nie udostępniaj go osobom spoza zajęć.</li>
			<li><strong>Graj fair.</strong> Wybierz pseudonim i nazwę drużyny bez obraźliwych treści. Wynik gry nie wpływa na rekrutację.</li>
		</ol>
	</Card>
	<a class="body-medium" href={href('/legal')}>Polityka prywatności i dostępność</a>
</article>

<style>
	.rules {
		margin: 0;
		padding-inline-start: 1.5em;
		display: grid;
		gap: 12px;
	}
	.rules li::marker {
		color: var(--md-sys-color-primary);
		font-weight: 700;
	}
</style>
