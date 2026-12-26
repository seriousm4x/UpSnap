<script lang="ts">
	let { url, children } = $props();
</script>

{#key url}
	{@render children()}
{/key}
