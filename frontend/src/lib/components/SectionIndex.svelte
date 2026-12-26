<script lang="ts">
	import { m } from '$lib/paraglide/messages';

	let { title, sections }: { title: string; sections: Record<string, string> } = $props();

	function jumpTo(id: string) {
		const heading = document.getElementById(id);
		heading?.focus({ preventScroll: true });
		heading?.scrollIntoView({ block: 'start' });
	}
</script>

<nav class="section-index" aria-label={title}>
	<select
		class="select select-sm w-full md:hidden"
		aria-label={m.device_jump()}
		onchange={(event) => {
			jumpTo(event.currentTarget.value);
			event.currentTarget.value = '';
		}}
	>
		<option value="" disabled selected>{m.device_jump()}</option>
		{#each Object.entries(sections) as [id, label] (id)}
			<option value={id}>{label}</option>
		{/each}
	</select>
	{#each Object.entries(sections) as [id, label] (id)}
		<button class="max-md:hidden" type="button" onclick={() => jumpTo(id)}>{label}</button>
	{/each}
</nav>
