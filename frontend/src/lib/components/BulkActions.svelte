<script lang="ts">
	import { power } from '$lib/helpers/devices';
	import { m } from '$lib/paraglide/messages';
	import { pocketbase } from '$lib/stores/pocketbase';
	import type { Device, Group } from '$lib/types/device';
	import { onMount } from 'svelte';
	import toast from 'svelte-french-toast';

	let {
		chosen,
		favorites,
		setFavorites,
		saving = $bindable(),
		onfinish
	}: {
		chosen: Device[];
		favorites: string[];
		setFavorites: (ids: string[], add: boolean) => void;
		saving: boolean;
		onfinish: (failed: string[]) => void;
	} = $props();

	const actions = {
		wake: m.device_wake(),
		shutdown: m.device_shutdown(),
		reboot: m.device_card_btn_more_reboot(),
		sleep: m.device_card_btn_more_sleep(),
		add: m.bulk_add(),
		remove: m.bulk_remove(),
		favorite: m.bulk_favorite(),
		unfavorite: m.bulk_unfavorite()
	};
	type Action = keyof typeof actions;
	let action = $state<Action>('add');
	let groups = $state<Group[]>([]);
	let groupId = $state('');
	let dialog: HTMLDialogElement;
	let review = $state<Device[]>([]);
	const grouping = $derived(action === 'add' || action === 'remove');
	const eligible = $derived(
		chosen.filter((d) => {
			switch (action) {
				case 'wake':
					return d.status === 'offline';
				case 'sleep':
					return d.status === 'online' && d.sol_enabled;
				case 'reboot':
				case 'shutdown':
					return d.status === 'online' && !!d.shutdown_cmd;
				case 'add':
					return groupId && !d.groups.includes(groupId);
				case 'remove':
					return groupId && d.groups.includes(groupId);
				case 'favorite':
					return !favorites.includes(d.id);
				case 'unfavorite':
					return favorites.includes(d.id);
			}
		})
	);

	onMount(() => {
		$pocketbase
			.collection<Group>('device_groups')
			.getFullList({ sort: 'name' })
			.then((list) => (groups = list))
			.catch((err) => toast.error(err.message));
	});

	function apply() {
		if (saving || !eligible.length) return;
		if (grouping || action === 'favorite' || action === 'unfavorite') {
			run(eligible);
		} else {
			review = [...eligible];
			dialog.showModal();
		}
	}

	async function run(batch: Device[]) {
		if (saving || !batch.length) return;
		dialog.close();
		if (
			batch.some(
				(d) =>
					!eligible.some(
						(current) => current.id === d.id && current.name === d.name && current.ip === d.ip
					)
			)
		) {
			toast.error(m.bulk_changed());
			return;
		}
		saving = true;
		const operation = action;
		const group = groupId;
		const ids = batch.map((d) => d.id);
		try {
			let failed: string[] = [];
			if (operation === 'favorite' || operation === 'unfavorite') {
				setFavorites(ids, operation === 'favorite');
			} else {
				const results = await Promise.allSettled(
					ids.map(async (id) => {
						if (operation === 'add' || operation === 'remove') {
							await $pocketbase
								.collection('devices')
								.update(id, { [operation === 'add' ? 'groups+' : 'groups-']: group });
						} else {
							await power(operation, id);
						}
					})
				);
				failed = ids.filter((_, i) => results[i].status === 'rejected');
				const failure = results.find((r) => r.status === 'rejected');
				if (failure)
					toast.error(m.bulk_error({ count: failed.length, message: failure.reason.message }));
			}
			if (ids.length > failed.length)
				toast.success(
					m.bulk_complete({ action: actions[operation], count: ids.length - failed.length })
				);
			onfinish(failed);
		} catch (err) {
			toast.error((err as Error).message);
		} finally {
			saving = false;
		}
	}
</script>

<span class="badge tabular-nums">{m.bulk_selected({ count: chosen.length })}</span>
<select class="select w-auto max-w-full" aria-label={m.bulk_actions()} bind:value={action}>
	{#each Object.entries(actions) as [key, label] (key)}
		<option value={key}>{label}</option>
	{/each}
</select>
{#if grouping}
	<select class="select w-auto max-w-full" aria-label={m.device_groups()} bind:value={groupId}>
		<option value="" disabled>{m.device_groups()}</option>
		{#each groups as group (group.id)}<option value={group.id}>{group.name}</option>{/each}
	</select>
{/if}
{#if (!grouping || groupId) && chosen.length > eligible.length}
	<span class="text-sm opacity-75">{m.bulk_skip({ count: chosen.length - eligible.length })}</span>
{/if}
<button class="btn btn-primary ms-auto" disabled={saving || !eligible.length} onclick={apply}>
	{#if saving}<span class="loading loading-spinner loading-sm"></span>{/if}
	{m.bulk_apply({ count: eligible.length })}
</button>

<dialog class="modal" bind:this={dialog} aria-label={actions[action]}>
	<div class="modal-box">
		<h2 class="text-lg font-bold">
			{actions[action]} · {m.bulk_selected({ count: review.length })}
		</h2>
		<ul class="divide-base-300 mt-3 max-h-64 divide-y overflow-auto">
			{#each review as device (device.id)}
				<li class="flex flex-wrap justify-between gap-2 py-2 wrap-anywhere">
					{device.name}<span class="font-mono text-sm opacity-70">{device.ip}</span>
				</li>
			{/each}
		</ul>
		<div class="modal-action">
			<button class="btn" onclick={() => dialog.close()}>{m.buttons_cancel()}</button>
			<button
				class={['btn', action === 'wake' ? 'btn-success' : 'btn-error']}
				onclick={() => run(review)}
			>
				{m.buttons_confirm()}
			</button>
		</div>
	</div>
</dialog>
