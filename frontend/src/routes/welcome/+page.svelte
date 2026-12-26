<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import Brand from '$lib/components/Brand.svelte';
	import { m } from '$lib/paraglide/messages';
	import { pocketbase } from '$lib/stores/pocketbase';
	import { settingsPub } from '$lib/stores/settings';
	import type { SettingsPublic } from '$lib/types/settings';

	let notReady = $state(false);

	async function checkAndContinue() {
		const data = await $pocketbase.collection('settings_public').getFirstListItem('');
		settingsPub.set(data as SettingsPublic);
		if (data.setup_completed) {
			goto(resolve('/login'));
		} else {
			notReady = true;
		}
	}
</script>

<main class="entry">
	{#if !$settingsPub?.setup_completed}
		<header class="page-head"><Brand /></header>
		<div class="fields pt-6 text-sm">
			<h1 class="page-title">{m.welcome_title()}</h1>
			<p>{m.welcome_desc()}</p>
			{#if notReady}
				<p class="text-error text-sm">{m.welcome_not_ready()}</p>
			{/if}
			<div class="mt-3 flex justify-end">
				<button class="btn btn-primary" onclick={checkAndContinue}>
					{m.welcome_btn_done()}
				</button>
			</div>
		</div>
	{/if}
</main>
