<script lang="ts">
	import { now, power, webLink } from '$lib/helpers/devices';
	import { m } from '$lib/paraglide/messages';
	import { permission, pocketbase } from '$lib/stores/pocketbase';
	import type { Device, Port } from '$lib/types/device';
	import { faRocket } from '@fortawesome/free-solid-svg-icons';
	import Fa from 'svelte-fa';
	import toast from 'svelte-french-toast';
	import type { Snippet } from 'svelte';

	let {
		device,
		compact,
		onlaunch,
		statusDetail,
		selecting
	}: {
		device: Device;
		compact: boolean;
		onlaunch: (port: Port) => void;
		statusDetail: Snippet;
		selecting: boolean;
	} = $props();
	let dialog: HTMLDialogElement;
	let requested = $state<'wake' | 'shutdown'>('wake');
	let started = $state(0);
	const online = $derived(device.status === 'online');
	const pending = $derived(!!started || device.status === 'pending');
	const canPower = $derived(
		$pocketbase.authStore.isSuperuser || $permission.power?.includes(device.id)
	);
	const disabled = $derived(
		selecting || pending || !device.status || !canPower || (online && !device.shutdown_cmd)
	);
	const label = $derived.by(() => {
		if (pending || !device.status) return m.device_card_nic_tooltip_pending();
		if (!canPower)
			return online
				? m.device_card_nic_tooltip_shutdown_no_permission()
				: m.device_card_nic_tooltip_power_no_permission();
		if (online && !device.shutdown_cmd) return m.device_card_nic_tooltip_shutdown_no_cmd();
		return online ? m.device_card_nic_tooltip_shutdown() : m.device_card_nic_tooltip_power();
	});
	const remaining = $derived.by(() => {
		if (!pending) return 0;
		const duration =
			started && requested === 'shutdown' ? device.shutdown_timeout : device.wake_timeout;
		return Math.max(
			0,
			Math.ceil(((started || Date.parse(device.updated)) - $now) / 1000) + (duration || 120)
		);
	});
	const ports = $derived([...(device.expand?.ports ?? [])].sort((a, b) => a.number - b.number));

	function ask() {
		requested = online ? 'shutdown' : 'wake';
		if (online ? device.shutdown_confirm : device.wake_confirm) dialog.showModal();
		else execute();
	}

	async function execute() {
		if (disabled || online !== (requested === 'shutdown')) return;
		started = Date.now();
		const href = requested === 'wake' && device.link_open ? webLink(device.link) : undefined;
		const tab =
			href && device.link_open === 'new_tab' ? window.open('about:blank', '_blank') : null;
		if (tab) tab.opener = null;
		try {
			const result = await power(requested, device.id);
			if (href && result.status === 'online' && webLink(result.link) === href) {
				if (tab) tab.location.replace(href);
				else if (result.link_open === 'same_tab') window.location.assign(href);
			} else tab?.close();
		} catch (err) {
			tab?.close();
			toast.error((err as Error).message);
		} finally {
			started = 0;
		}
	}
</script>

<div class="machine-network flex min-w-0 flex-col font-mono text-xs wrap-anywhere md:text-sm">
	<span dir="ltr" class={{ duplicate: device.ip === device.name && !compact }}>{device.ip}</span>
	{#if !compact}<span dir="ltr" class="text-[11px] uppercase opacity-60 md:text-xs">
			{device.mac}
		</span>{/if}
</div>
<div class="machine-status">
	<div
		class={[
			'badge badge-soft machine-state',
			pending || !device.status ? 'badge-warning' : online ? 'badge-success' : 'badge-error'
		]}
	>
		<span class={{ invisible: !online || pending }}>{m.dashboard_online()}</span>
		<span class={{ invisible: device.status !== 'offline' || pending }}>
			{m.dashboard_offline()}
		</span>
		<span class={{ invisible: !!device.status && !pending }}>
			{m.device_card_nic_tooltip_pending()}
		</span>
	</div>
	{@render statusDetail()}
</div>
<div class="machine-power tooltip tooltip-end" data-tip={label}>
	<button
		class={[
			'btn w-full px-1 text-xs',
			pending || !device.status
				? 'btn-warning btn-soft'
				: online
					? 'btn-outline hover:btn-error'
					: 'btn-primary btn-outline'
		]}
		aria-label="{label} · {device.name}"
		{disabled}
		onclick={ask}
	>
		{#if pending || !device.status}
			<span class="loading loading-spinner loading-xs"></span>
			{#if pending}
				<span class="font-mono tabular-nums">
					{String(Math.floor(remaining / 60)).padStart(2, '0')}:{String(remaining % 60).padStart(
						2,
						'0'
					)}
				</span>
			{/if}
		{:else}
			<span class="truncate">
				{online ? m.device_card_nic_tooltip_shutdown() : m.device_wake()}
			</span>
		{/if}
	</button>
</div>
{#if !compact && ports.length}
	<div class="rack-extra flex flex-wrap items-center gap-x-4 gap-y-1">
		{#each ports as port (port.id)}
			<span class="inline-flex min-w-0 items-center gap-1.5">
				<span
					class={['status status-sm', port.status ? 'status-success' : 'status-error']}
					role="img"
					aria-label={port.status ? m.dashboard_online() : m.dashboard_offline()}
				></span>
				{#if port.link}
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a class="link-hover wrap-anywhere" href={port.link} target="_blank" rel="noopener">
						{port.name} <span class="font-mono opacity-60">{port.number}</span>
					</a>
					{#if canPower && webLink(port.link) && !(online && port.status)}
						<button
							class="btn btn-xs btn-circle btn-ghost"
							disabled={selecting || pending || !device.status}
							onclick={() => onlaunch(port)}
							title={m.device_launch({ name: port.name })}
							aria-label={m.device_launch({ name: port.name })}
						>
							<Fa icon={faRocket} />
						</button>
					{/if}
				{:else}
					<span class="wrap-anywhere">
						{port.name} <span class="font-mono opacity-60">{port.number}</span>
					</span>
				{/if}
			</span>
		{/each}
	</div>
{/if}
<dialog class="modal" bind:this={dialog}>
	<div class="modal-box">
		<h3 class="text-lg font-bold">
			{requested === 'wake'
				? m.device_modal_confirm_wake_title({ device: device.name })
				: m.device_modal_confirm_shutdown_title({ device: device.name })}
		</h3>
		<p class="py-4">
			{requested === 'wake'
				? m.device_modal_confirm_wake_desc({ device: device.name })
				: m.device_modal_confirm_shutdown_desc({ device: device.name })}
		</p>
		<form method="dialog" class="modal-action">
			<button class="btn">{m.buttons_cancel()}</button>
			<button class={['btn', requested === 'wake' ? 'btn-success' : 'btn-error']} onclick={execute}>
				{m.buttons_confirm()}
			</button>
		</form>
	</div>
</dialog>
