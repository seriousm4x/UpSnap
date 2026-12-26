<script lang="ts">
	import { getLocale } from '$lib/paraglide/runtime';
	import { m } from '$lib/paraglide/messages';
	import type { Device } from '$lib/types/device';

	import { duration } from '$lib/helpers/uptime';
	let { history, name }: { history: NonNullable<Device['uptime']>; name: string } = $props();
	const labels = [
		m.uptime_unknown(),
		m.dashboard_online(),
		m.dashboard_offline(),
		m.uptime_mixed()
	];
	const colors = ['bg-base-content/15', 'bg-success', 'bg-error', 'mixed'];
	const count = $derived(history.samples.length);
	const range = $derived(count * history.interval);
	let index = $derived(count - 1);
	let hovered = $state<number>();
	const active = $derived(hovered ?? index);
	const time = $derived(
		new Intl.DateTimeFormat(getLocale(), {
			hour: '2-digit',
			minute: '2-digit',
			second: history.interval % 60 ? '2-digit' : undefined,
			weekday: range >= 86400 ? 'short' : undefined
		})
	);

	function describe(i: number) {
		return `${time.format((history.start + i * history.interval) * 1000)} · ${labels[history.samples[i]]}`;
	}
</script>

<div
	dir="ltr"
	class="col-span-full mt-2 flex items-center gap-2 font-mono text-[10px] md:gap-3 md:text-xs"
>
	<span class="opacity-65">{m.uptime_ago({ range: duration(range, 'narrow') })}</span>
	<div class="timeline" style:--count={count}>
		{#each history.samples as sample, i (i)}
			<span class={[colors[sample], i === active && 'current']}></span>
		{/each}
		<input
			type="range"
			min="0"
			max={count - 1}
			bind:value={index}
			aria-label={m.uptime_history({ name, range: duration(range) })}
			aria-valuetext={describe(index)}
			onpointermove={(event) => {
				if (event.pointerType !== 'mouse') return;
				const { left, width } = event.currentTarget.getBoundingClientRect();
				hovered = Math.max(
					0,
					Math.min(count - 1, Math.floor(((event.clientX - left) * count) / width))
				);
			}}
			onpointerleave={() => (hovered = undefined)}
			onkeydown={() => (hovered = undefined)}
		/>
		<span
			class="reading bg-neutral text-neutral-content rounded-field px-2 py-1 text-center text-xs"
			style:left="{(100 * (active + 0.5)) / count}%"
			style:translate="-{(100 * (active + 0.5)) / count}% 0"
		>
			{describe(active)}
		</span>
	</div>
	<span class="opacity-65">{m.uptime_now()}</span>
</div>

<style>
	.timeline {
		display: grid;
		grid-template-columns: repeat(var(--count), minmax(0, 1fr));
		gap: min(calc(33% / var(--count)), clamp(1px, 0.2vw, 3px));
		position: relative;
		flex: 1;
		height: 0.875rem;
	}
	.timeline > span:not(.reading) {
		border-radius: 2px;
	}
	.mixed {
		background: linear-gradient(to bottom, var(--color-success) 50%, var(--color-error) 50%);
	}
	input {
		position: absolute;
		inset: -5px 0;
		width: 100%;
		height: calc(100% + 10px);
		cursor: crosshair;
		opacity: 0;
	}
	.timeline:focus-within {
		outline: 1px solid var(--color-base-content);
		outline-offset: 2px;
	}
	.timeline:is(:hover, :focus-within, :active) .current {
		outline: 1px solid var(--color-base-content);
		transform: scaleY(1.25);
	}
	.reading {
		display: none;
		position: absolute;
		bottom: calc(100% + 0.5rem);
		z-index: 2;
		width: max-content;
		max-width: 100%;
		pointer-events: none;
	}
	.timeline:is(:hover, :focus-within, :active) .reading {
		display: block;
	}
</style>
