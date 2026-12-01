<script lang="ts">
	import { facultyColors } from '#lib/content/faculty-colors';

	let { code, small = false }: { code: string; small?: boolean } = $props();
	const colors = $derived(facultyColors[code]);
</script>

<span class="code pixel" class:small style:--fill={colors?.fill} style:--ink={colors?.ink} aria-hidden="true">{code}</span>

<style>
	.code {
		flex: none;
		min-width: 60px;
		min-height: 44px;
		padding: 2px 6px;
		border-radius: var(--md-sys-shape-corner-medium);
		display: grid;
		place-items: center;
		background: var(--fill, var(--md-sys-color-surface-variant));
		color: var(--ink, var(--md-sys-color-on-surface-variant));
	}
	.small {
		min-width: 52px;
		min-height: 28px;
		border-radius: var(--md-sys-shape-corner-small);
		font-size: 0.875rem;
	}
</style>
