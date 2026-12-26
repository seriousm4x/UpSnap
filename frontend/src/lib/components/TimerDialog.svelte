<script lang="ts">
	import { getLocale } from '$lib/paraglide/runtime';
	import { m } from '$lib/paraglide/messages';
	import { pocketbase } from '$lib/stores/pocketbase';
	import type { Device, PowerTimer } from '$lib/types/device';
	import toast from 'svelte-french-toast';

	let { timers, onchanged }: { timers: PowerTimer[]; onchanged: () => void } = $props();
	let dialog: HTMLDialogElement;
	let device = $state<Device>();
	let action = $state<PowerTimer['action']>('wake');
	let minutes = $state(30);
	let saving = $state(false);
	const timer = $derived(timers.find((t) => t.device === device?.id));

	export function show(target: Device) {
		device = target;
		action = target.status === 'online' && target.shutdown_cmd ? 'shutdown' : 'wake';
		minutes = 30;
		dialog.showModal();
	}

	async function save(cancelId?: string) {
		if (!device || saving) return;
		saving = true;
		const collection = $pocketbase.collection('power_timers');
		try {
			if (cancelId) await collection.delete(cancelId);
			else
				await collection.create({
					device: device.id,
					action,
					due: new Date(Date.now() + minutes * 60000).toISOString()
				});
			dialog.close();
		} catch (err) {
			toast.error((err as Error).message);
		} finally {
			onchanged();
			saving = false;
		}
	}
</script>

<dialog bind:this={dialog} class="modal" aria-label={m.device_timer()}>
	<div class="modal-box">
		<h2 class="text-lg font-bold">{m.device_timer()} · {device?.name}</h2>
		{#if timer}
			<p class="mt-4">
				{m.device_timer_due({
					action: timer.action === 'wake' ? m.device_wake() : m.device_shutdown(),
					time: new Date(timer.due).toLocaleString(getLocale())
				})}
			</p>
			<div class="modal-action">
				<button class="btn" onclick={() => dialog.close()}>{m.buttons_cancel()}</button>
				<button class="btn btn-error" disabled={saving} onclick={() => timer && save(timer.id)}>
					{m.device_timer_cancel()}
				</button>
			</div>
		{:else}
			<form
				onsubmit={(e) => {
					e.preventDefault();
					save();
				}}
			>
				<div class="join my-4">
					<input
						type="radio"
						class="btn join-item"
						value="wake"
						aria-label={m.device_wake()}
						bind:group={action}
					/>
					<input
						type="radio"
						class="btn join-item"
						value="shutdown"
						disabled={!device?.shutdown_cmd}
						aria-label={m.device_shutdown()}
						bind:group={action}
					/>
				</div>
				<label class="fieldset">
					{m.device_timer_delay()}
					<input
						class="input w-full"
						type="number"
						min="1"
						max="43200"
						required
						bind:value={minutes}
					/>
				</label>
				<div class="my-3 flex gap-2">
					{#each [15, 30, 60, 120] as delay (delay)}
						<button
							type="button"
							class={['btn btn-sm', minutes === delay && 'btn-active']}
							onclick={() => (minutes = delay)}
						>
							{delay}
						</button>
					{/each}
				</div>
				<p class="text-sm opacity-75">{m.device_timer_hint()}</p>
				<div class="modal-action">
					<button type="button" class="btn" onclick={() => dialog.close()}>
						{m.buttons_cancel()}
					</button>
					<button
						class={['btn', action === 'wake' ? 'btn-success' : 'btn-error']}
						disabled={saving}
					>
						{m.buttons_confirm()} · {action === 'wake' ? m.device_wake() : m.device_shutdown()}
					</button>
				</div>
			</form>
		{/if}
	</div>
</dialog>
