<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import DeviceForm from '$lib/components/DeviceForm.svelte';
	import NetworkScan from '$lib/components/NetworkScan.svelte';
	import { m } from '$lib/paraglide/messages';
	import { permission, pocketbase } from '$lib/stores/pocketbase';
	import type { Device, Group, Port } from '$lib/types/device';
	import toast from 'svelte-french-toast';

	let device = $state({
		name: '',
		ip: '',
		mac: '',
		netmask: '',
		description: '',
		status: '',
		ports: [] as string[],
		link_open: '',
		ping_cmd: '',
		wake_cron: '',
		wake_cron_enabled: false,
		wake_cmd: '',
		wake_confirm: false,
		wake_timeout: 0,
		shutdown_cron: '',
		shutdown_cron_enabled: false,
		shutdown_cmd: '',
		shutdown_confirm: false,
		shutdown_timeout: 0,
		password: '',
		groups: [] as string[],
		expand: {
			ports: [] as Port[],
			groups: [] as Group[]
		},
		created_by: '',
		sol_enabled: false,
		sol_auth: false,
		sol_user: '',
		sol_password: '',
		sol_port: 0
	} as Device);
	let activeTab = $state('manual');

	$effect(() => {
		if (Object.hasOwn($permission, 'create')) {
			if (!$pocketbase.authStore.isSuperuser && !$permission.create) {
				toast(m.toasts_no_permission({ url: page.url.pathname }), {
					icon: '⛔'
				});
				goto(resolve('/'));
			}
		}
	});

	const tabs = { manual: m.device_tabs_0(), scan: m.device_tabs_1() };
</script>

<header class="page-head">
	<h1 class="page-title">{m.device_page_title()}</h1>
	<div class="join">
		{#each Object.entries(tabs) as [key, label] (key)}
			<button
				class={['btn btn-sm join-item', activeTab === key && 'btn-primary btn-soft']}
				aria-pressed={activeTab === key}
				onclick={() => (activeTab = key)}
			>
				{label}
			</button>
		{/each}
	</div>
</header>

{#if activeTab === 'manual'}
	<DeviceForm bind:device />
{:else}
	<NetworkScan />
{/if}
