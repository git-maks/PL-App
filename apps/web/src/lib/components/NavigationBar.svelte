<script lang="ts" module>
	import type { IconName } from '#lib/icons/paths';

	export interface NavItem {
		href: string;
		label: string;
		icon: IconName;
		active: boolean;
		badge?: number;
		primary?: boolean;
	}
</script>

<script lang="ts">
	import Icon from './Icon.svelte';
	import { href } from '#lib/paths';

	let { items, guideIndex }: { items: NavItem[]; guideIndex?: number } = $props();
</script>

<nav class="nav" aria-label="Główna nawigacja">
	<div class="rail">
		{#if guideIndex !== undefined}
			<span class="mascot" style:left={`calc(8px + (100% - 16px) * ${(guideIndex + 0.5) / items.length})`}>
				{#key guideIndex}
					<img src={href('/icons/icon.svg')} width="36" height="36" alt="" />
				{/key}
			</span>
		{/if}
		<ul>
			{#each items as item, i (item.href)}
				<li>
					<a href={item.href} class="item" class:active={item.active} class:guided={i === guideIndex} class:primary={item.primary} aria-current={item.active ? 'page' : undefined}>
						<span class="indicator interactive">
							<Icon name={item.icon} />
							{#if item.badge}<span class="badge" aria-label="{item.badge} nowych">{item.badge}</span>{/if}
						</span>
						<span class="label">{item.label}</span>
					</a>
				</li>
			{/each}
		</ul>
	</div>
</nav>

<style>
	.nav {
		position: fixed;
		left: 0;
		right: 0;
		bottom: 0;
		z-index: 20;
		background: var(--md-sys-color-surface-container);
		padding-bottom: var(--uq-safe-bottom);
	}
	.rail {
		position: relative;
		max-width: var(--uq-max-width);
		margin-inline: auto;
	}
	.mascot {
		position: absolute;
		top: -26px;
		z-index: 1;
		image-rendering: pixelated;
		transform: translateX(-50%);
		transition: left 360ms ease-in-out;
		pointer-events: none;
	}
	.mascot img {
		animation: steps 120ms ease-in-out 3 alternate;
	}
	@keyframes steps {
		to { transform: translateY(-4px) rotate(5deg); }
	}
	@media (prefers-reduced-motion: reduce) {
		.mascot { transition: none; }
		.mascot img { animation: none; }
	}
	:global(:root[data-motion='reduced']) .mascot { transition: none; }
	:global(:root[data-motion='reduced']) .mascot img { animation: none; }
	.guided .indicator {
		outline: 2px solid var(--md-sys-color-primary);
		outline-offset: 3px;
	}
	ul {
		list-style: none;
		margin: 0 auto;
		padding: 0 8px;
		max-width: var(--uq-max-width);
		height: var(--uq-nav-height);
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
	}
	.item {
		height: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 4px;
		color: var(--md-sys-color-on-surface-variant);
		text-decoration: none;
		font: var(--md-sys-typescale-label-medium);
	}
	.indicator {
		position: relative;
		width: min(64px, 100%);
		height: 32px;
		border-radius: 16px;
		display: grid;
		place-items: center;
		overflow: visible;
	}
	.indicator::before {
		content: '';
		position: absolute;
		inset: 0;
		border-radius: inherit;
		background: var(--md-sys-color-secondary-container);
		transform: scaleX(0.4);
		opacity: 0;
		transition:
			transform var(--md-sys-motion-duration-medium2) var(--md-sys-motion-easing-emphasized-decelerate),
			opacity var(--md-sys-motion-duration-short2) linear;
		z-index: -1;
	}
	.indicator::after {
		border-radius: inherit;
	}
	.active {
		color: var(--md-sys-color-on-surface);
	}
	.active .indicator {
		color: var(--md-sys-color-on-secondary-container);
	}
	.active .indicator::before {
		transform: scaleX(1);
		opacity: 1;
	}
	.primary .indicator {
		width: min(56px, 100%);
		height: 40px;
		border-radius: 14px;
		margin-top: -8px;
		background: var(--md-sys-color-primary);
		color: var(--md-sys-color-on-primary);
		box-shadow: var(--md-sys-elevation-2);
	}
	.primary .indicator::before {
		display: none;
	}
	.label {
		font-weight: 500;
	}
	.active .label {
		font-weight: 700;
	}
	.badge {
		position: absolute;
		top: 0;
		right: 14px;
		min-width: 16px;
		height: 16px;
		padding: 0 4px;
		border-radius: 8px;
		background: var(--md-sys-color-error);
		color: var(--md-sys-color-on-error);
		font: var(--md-sys-typescale-label-small);
		line-height: 16px;
		text-align: center;
	}
</style>
