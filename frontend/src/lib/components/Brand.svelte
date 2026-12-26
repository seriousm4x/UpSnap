<script lang="ts">
	import { asset } from '$app/paths';
	import { settingsPub } from '$lib/stores/settings';
	import { backendUrl } from '$lib/stores/pocketbase';
</script>

<span class="inline-flex min-w-0 items-center gap-2.5 text-lg font-bold tracking-tight">
	{#if $settingsPub?.id && $settingsPub.favicon}
		<img
			class="size-8 object-contain"
			src={`${backendUrl}api/files/settings_public/${$settingsPub.id}/${$settingsPub.favicon}`}
			alt=""
		/>
	{:else}
		<img class="size-9 shrink-0 md:size-11" src={asset('/gopher.svg')} alt="" />
	{/if}
	<span class="truncate">{$settingsPub?.website_title || 'UpSnap'}</span>
</span>
