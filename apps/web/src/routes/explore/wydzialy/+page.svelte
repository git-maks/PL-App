<script lang="ts">
	import { faculties } from '#lib/content';
	import { href } from '#lib/paths';
	import TopAppBar from '#lib/components/TopAppBar.svelte';
	import Card from '#lib/components/Card.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import FacultyBadge from '#lib/components/FacultyBadge.svelte';
</script>

<svelte:head><title>Wydziały Politechniki Lubelskiej · UniQuest</title></svelte:head>

<TopAppBar title="Wydziały" back={href('/explore')} />
<div class="page">
	{#each faculties as f (f.code)}
		<Card variant="filled" padding={false} href={href('/explore/wydzialy/' + f.slug)}>
			<div class="row top">
				<FacultyBadge code={f.code} />
				<div class="grow">
					<h2 class="title-medium">{f.name}</h2>
					<p class="body-small muted">{f.address}</p>
					<p class="body-small">{f.programs.length} kierunków · {f.clubs.length} kół naukowych</p>
				</div>
				<Icon name="chevron_right" />
			</div>
		</Card>
	{/each}
</div>

<style>
	.page {
		gap: 12px;
	}
	.top {
		align-items: flex-start;
		gap: 10px;
		padding: 14px;
	}
	.grow {
		flex: 1;
		min-width: 0;
		overflow-wrap: anywhere;
	}
</style>
