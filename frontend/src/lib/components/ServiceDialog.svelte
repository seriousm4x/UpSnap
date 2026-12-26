<script lang="ts">
	import { power, webLink } from '$lib/helpers/devices';
	import { m } from '$lib/paraglide/messages';
	import type { Device, Port } from '$lib/types/device';
	import { onDestroy } from 'svelte';

	let { devices }: { devices: Device[] } = $props();
	let dialog: HTMLDialogElement;
	let target = $state<{ id: string; port: Port }>();
	let waiting = $state(false);
	let error = $state('');
	let timeout: number;
	let attempt = 0;
	const device = $derived(devices.find((d) => d.id === target?.id));
	const port = $derived(device?.expand?.ports?.find((p) => p.id === target?.port.id));

	export function show(host: Device, service: Port) {
		target = { id: host.id, port: service };
		error = '';
		dialog.showModal();
	}
	function stop() {
		attempt++;
		clearTimeout(timeout);
		waiting = false;
	}
	onDestroy(stop);

	async function launch() {
		if (!device || waiting) return;
		const current = ++attempt;
		waiting = true;
		error = '';
		timeout = window.setTimeout(
			() => {
				stop();
				error = m.device_timeout();
			},
			((device.wake_timeout || 120) + 60) * 1000
		);
		if (device.status === 'offline') {
			try {
				await power('wake', device.id);
			} catch (err) {
				if (current !== attempt) return;
				stop();
				error = (err as Error).message;
			}
		}
	}

	$effect(() => {
		if (waiting && device?.status === 'online' && port?.status && port.link === target?.port.link) {
			const href = webLink(port.link);
			if (href) window.location.assign(href);
		}
	});
</script>

<dialog
	bind:this={dialog}
	class="modal"
	onclose={stop}
	aria-label={m.device_open({ name: target?.port.name ?? '' })}
>
	<div class="modal-box">
		<h2 class="text-lg font-bold">{device?.name} · {target?.port.name}</h2>
		<p class="my-3 text-sm break-all opacity-70">{target?.port.link}</p>
		{#if waiting && target}
			<progress class="progress progress-primary"></progress>
			<p role="status">{m.device_waiting({ name: target.port.name, port: target.port.number })}</p>
		{:else if error}
			<p class="text-error" role="alert">{error}</p>
		{/if}
		<div class="modal-action">
			<button class="btn" onclick={() => dialog.close()}>
				{waiting ? m.device_stop_waiting() : m.buttons_cancel()}
			</button>
			{#if !waiting && port && port.link === target?.port.link}
				<button
					class="btn btn-primary"
					disabled={!device?.status || device.status === 'pending'}
					onclick={launch}
				>
					{device?.status === 'offline'
						? m.device_launch({ name: port.name })
						: m.device_open({ name: port.name })}
				</button>
			{/if}
		</div>
	</div>
</dialog>
