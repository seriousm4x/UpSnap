<script lang="ts">
	import { browser } from '$app/environment';
	import { resolve } from '$app/paths';
	import DeviceCard from '$lib/components/DeviceCard.svelte';
	import BulkActions from '$lib/components/BulkActions.svelte';
	import PageLoading from '$lib/components/PageLoading.svelte';
	import TimerDialog from '$lib/components/TimerDialog.svelte';
	import ServiceDialog from '$lib/components/ServiceDialog.svelte';
	import { power } from '$lib/helpers/devices';
	import { m } from '$lib/paraglide/messages';
	import { localeStore } from '$lib/stores/locale';
	import { permission, pocketbase } from '$lib/stores/pocketbase';
	import { settingsPub } from '$lib/stores/settings';
	import type { Device, Group, PowerTimer } from '$lib/types/device';
	import {
		faArrowDown,
		faArrowDownWideShort,
		faArrowUp,
		faChevronDown,
		faList,
		faMagnifyingGlass,
		faXmark,
		faCheckDouble,
		faStar,
		faWarning
	} from '@fortawesome/free-solid-svg-icons';
	import { onMount, tick } from 'svelte';
	import Fa from 'svelte-fa';
	import toast from 'svelte-french-toast';

	let loading = $state(true);
	let devices: Device[] = $state([]);
	let orderBy: 'name' | 'ip' = $state('name');
	let orderDirection: 'asc' | 'desc' = $state('asc');
	let orderMenu: HTMLDetailsElement | undefined = $state();
	let collapsed = $state<string[]>([]);
	let orderByGroups = $state(true);
	let searchQuery = $state('');
	let searching = $state(false);
	let searchButton: HTMLButtonElement | undefined = $state();
	let searchInput: HTMLInputElement | undefined = $state();
	let modalShutdownGroup: HTMLDialogElement | undefined = $state();
	let pendingShutdownGroup: Group | null = $state(null);
	let filter = $state<'all' | 'online' | 'offline' | 'pending' | 'favorites'>('all');
	let compact = $state(false);
	const showHistory = $derived(!compact && $settingsPub?.uptime_enabled);
	let favorites = $state<string[]>([]);
	let selecting = $state(false);
	let selected = $state<string[]>([]);
	let saving = $state(false);
	let timers = $state<PowerTimer[]>([]);
	let timerDialog = $state<TimerDialog>();
	let serviceDialog: ServiceDialog;
	const favoriteKey = `favorites:${$pocketbase.authStore.record?.id}`;
	const admin = $derived($pocketbase.authStore.isSuperuser);
	const query = $derived(searchQuery.trim().toLowerCase());
	const matching = $derived(
		devices.filter((d) =>
			[
				d.ip,
				d.mac,
				d.wake_macs ?? '',
				d.name,
				d.description,
				...(d.expand?.groups ?? []).map((g) => g.name),
				...(d.expand?.ports ?? []).map((p) => `${p.name} ${p.number}`)
			].some((value) => value.toLowerCase().includes(query))
		)
	);
	const filters = $derived([
		{ key: 'all', label: m.dashboard_all(), devices: matching },
		{
			key: 'online',
			label: m.dashboard_online(),
			devices: matching.filter((d) => d.status === 'online')
		},
		{
			key: 'offline',
			label: m.dashboard_offline(),
			devices: matching.filter((d) => d.status === 'offline')
		},
		{
			key: 'pending',
			label: m.device_card_nic_tooltip_pending(),
			devices: matching.filter((d) => d.status === 'pending' || !d.status)
		},
		{
			key: 'favorites',
			label: m.dashboard_favorites(),
			devices: matching.filter((d) => favorites.includes(d.id))
		}
	] as const);
	const filteredDevices = $derived(
		[...(filters.find((f) => f.key === filter)?.devices ?? [])].sort(
			(a, b) =>
				(orderDirection === 'asc' ? 1 : -1) *
				a[orderBy].localeCompare(b[orderBy], $localeStore, { numeric: true })
		)
	);
	const devicesWithoutGroups = $derived(filteredDevices.filter((d) => !d.expand?.groups?.length));
	const chosen = $derived(filteredDevices.filter((d) => selected.includes(d.id)));
	const devicesWithGroup = $derived.by(() => {
		const byGroup: Record<string, { group: Group; devices: Device[] }> = {};
		for (const device of filteredDevices) {
			for (const group of device.expand?.groups ?? []) {
				(byGroup[group.id] ??= { group, devices: [] }).devices.push(device);
			}
		}
		return Object.values(byGroup).sort((a, b) =>
			a.group.name.localeCompare(b.group.name, $localeStore, { numeric: true })
		);
	});

	const isMac = browser && /Mac|iPhone|iPad/.test(navigator.userAgent);
	const onlineCount = $derived(devices.filter((d) => d.status === 'online').length);

	if (browser) {
		const storedOrderBy = localStorage.getItem('orderBy');
		if (storedOrderBy === 'name' || storedOrderBy === 'ip') {
			orderBy = storedOrderBy;
		}
		const storedDirection = localStorage.getItem('orderDirection');
		if (storedDirection === 'asc' || storedDirection === 'desc') orderDirection = storedDirection;
		orderByGroups = localStorage.getItem('orderByGroups') !== 'false';
		compact = localStorage.getItem('compact') === 'true';
		favorites = localStorage.getItem(favoriteKey)?.split(',').filter(Boolean) ?? [];
	}

	$effect(() => {
		if (browser) {
			localStorage.setItem('orderBy', orderBy);
			localStorage.setItem('orderDirection', orderDirection);
		}
	});
	$effect(() => {
		if (browser) {
			localStorage.setItem('orderByGroups', String(orderByGroups));
		}
	});
	function setFavorites(ids: string[], add: boolean) {
		favorites = add
			? [...new Set([...favorites, ...ids])]
			: favorites.filter((id) => !ids.includes(id));
		localStorage.setItem(favoriteKey, favorites.join(','));
	}

	function toggleSelection() {
		selected = [];
		selecting = !selecting;
	}

	let request = 0;
	function getAllDevices() {
		const current = ++request;
		$pocketbase
			.collection('devices')
			.getFullList(-1, {
				sort: 'name',
				expand: 'ports,groups',
				query: showHistory ? { uptime: '1' } : {}
			})
			.then((resp) => {
				if (current === request) devices = resp as Device[];
			})
			.catch((err) => {
				if (!err.isAbort) toast.error(err.message);
			})
			.finally(() => {
				if (current === request) loading = false;
			});
	}

	let timerRequest = 0;
	function getTimers() {
		const current = ++timerRequest;
		$pocketbase
			.collection<PowerTimer>('power_timers')
			.getFullList()
			.then((list) => {
				if (current === timerRequest) timers = list;
			})
			.catch((err) => toast.error(err.message));
	}

	async function openSearch() {
		searching = true;
		await tick();
		searchInput?.focus();
		searchInput?.select();
	}

	async function closeSearch() {
		searchQuery = '';
		searching = false;
		await tick();
		searchButton?.focus({ preventScroll: true });
	}

	function handleShortcut(event: KeyboardEvent) {
		if (!searchButton || document.querySelector('dialog[open]')) return;
		if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
			event.preventDefault();
			openSearch();
		} else if (searching && event.key === 'Escape' && !event.isComposing) {
			event.preventDefault();
			closeSearch();
		}
	}

	function wakeGroup(group: string) {
		power('wakegroup', group).catch((err) => {
			toast.error(err.message);
		});
	}

	function askShutdownGroupConfirmation(group: Group) {
		pendingShutdownGroup = group;
		modalShutdownGroup?.showModal();
	}

	function executeShutdownGroup() {
		if (pendingShutdownGroup) {
			power('shutdowngroup', pendingShutdownGroup.id).catch((err) => {
				toast.error(err.message);
			});
		}
	}

	$effect(() => {
		getAllDevices();
		if (!showHistory) return;
		let cancelled = false;
		const refreshHistory = async () => {
			if (document.hidden || !devices.length) return;
			const current = request;
			try {
				const records = await $pocketbase.collection<Device>('devices').getFullList({
					fields: 'id,uptime',
					query: { uptime: '1' },
					requestKey: 'uptime'
				});
				if (current !== request || cancelled) return;
				const history = new Map(records.map((d) => [d.id, d.uptime]));
				for (const device of devices) device.uptime = history.get(device.id);
			} catch {
				if (current === request && !cancelled) {
					for (const device of devices) device.uptime = undefined;
				}
			}
		};
		const historyInterval = window.setInterval(
			refreshHistory,
			Math.min(30000, $settingsPub.uptime_interval * 500)
		);
		document.addEventListener('visibilitychange', refreshHistory);
		return () => {
			cancelled = true;
			window.clearInterval(historyInterval);
			document.removeEventListener('visibilitychange', refreshHistory);
		};
	});

	onMount(() => {
		let refresh: number;
		const subscriptions = ['devices', 'ports', 'permissions', 'device_groups'].map((collection) =>
			$pocketbase.collection(collection).subscribe('*', () => {
				clearTimeout(refresh);
				refresh = window.setTimeout(getAllDevices, 80);
			})
		);
		if (admin) {
			getTimers();
			subscriptions.push($pocketbase.collection('power_timers').subscribe('*', getTimers));
		}
		return () => {
			clearTimeout(refresh);
			for (const sub of subscriptions) sub.then((unsubscribe) => unsubscribe()).catch(() => {});
		};
	});
</script>

<svelte:document
	onkeydown={(event) => {
		if (event.key === 'Escape' && orderMenu?.open) {
			orderMenu.open = false;
			orderMenu.querySelector('summary')?.focus();
			return;
		}
		handleShortcut(event);
	}}
	onfocusin={(event) => {
		if (orderMenu?.open && !orderMenu.contains(event.target as Node)) orderMenu.open = false;
	}}
	onpointerdown={(event) => {
		if (orderMenu?.open && !orderMenu.contains(event.target as Node)) orderMenu.open = false;
	}}
/>

{#snippet cards(list: Device[])}
	<div class={['rack', compact && 'dense', showHistory && 'with-history']}>
		<div class="rack-heading console-label" aria-hidden="true">
			<span>{m.console_device()}</span>
			<span class="network-heading">{m.console_network()}</span>
			<span>{m.console_status()}</span>
			{#if showHistory}
				<span class="history-heading">{m.settings_uptime()}</span>
			{/if}
			<span class="actions-heading text-end">{m.console_actions()}</span>
			<span class="power-heading text-center">{m.console_power()}</span>
		</div>
		{#each list as device (device.id)}
			<DeviceCard
				{device}
				{compact}
				favorite={favorites.includes(device.id)}
				onfavorite={() => setFavorites([device.id], !favorites.includes(device.id))}
				timer={timers.find((t) => t.device === device.id)}
				ontimer={() => timerDialog?.show(device)}
				onlaunch={(port) => serviceDialog.show(device, port)}
				{selecting}
				{saving}
				selected={selected.includes(device.id)}
				onselect={() => {
					if (!saving)
						selected = selected.includes(device.id)
							? selected.filter((id) => id !== device.id)
							: [...selected, device.id];
				}}
			/>
		{/each}
	</div>
{/snippet}

{#if admin}
	<TimerDialog bind:this={timerDialog} {timers} onchanged={getTimers} />
{/if}
<ServiceDialog bind:this={serviceDialog} {devices} />

{#if loading}
	<PageLoading />
{:else if devices.length > 0}
	<div class="mb-6 hidden items-center justify-between gap-6 md:flex">
		<h1 class="page-title">{m.console_title()}</h1>
		<div>
			<div class="console-label">{m.dashboard_online()}</div>
			<div class="font-mono text-lg tabular-nums">
				<span class="text-success">{onlineCount}</span><span class="opacity-60">
					/ {devices.length}
				</span>
			</div>
		</div>
	</div>
	<div
		class="border-base-content/10 relative mb-2 flex flex-wrap items-center justify-between gap-1 border-b pb-2 md:mb-5 md:gap-2 md:pb-3"
	>
		<div class="flex min-w-0 flex-1 items-center gap-1 md:relative lg:flex-wrap">
			<button
				class={[
					'btn btn-ghost btn-square tooltip tooltip-start focus-visible:tooltip-open',
					searching && 'invisible'
				]}
				bind:this={searchButton}
				aria-label={m.home_search_placeholder()}
				aria-keyshortcuts="Control+k Meta+k"
				aria-expanded={searching}
				data-tip="{m.home_search_placeholder()} ({isMac ? '⌘' : 'Ctrl+'}K)"
				onclick={openSearch}
			>
				<Fa icon={faMagnifyingGlass} />
			</button>
			{#if searching}
				<div
					class="input absolute inset-s-0 top-0 z-10 w-full max-w-md gap-2 pe-1 max-md:max-w-none"
					onfocusout={(event) => {
						if (!query && !event.currentTarget.contains(event.relatedTarget as Node | null)) {
							searching = false;
							searchQuery = '';
						}
					}}
				>
					<Fa icon={faMagnifyingGlass} class="opacity-60" />
					{#if filter !== 'all'}
						<button
							class="btn btn-xs rounded-full"
							onclick={() => {
								filter = 'all';
								searchInput?.focus();
							}}
						>
							{filters.find((item) => item.key === filter)?.label}
							<Fa icon={faXmark} />
						</button>
					{/if}
					<input
						type="search"
						class="min-w-0 grow [&::-webkit-search-cancel-button]:hidden"
						aria-label={m.home_search_placeholder()}
						placeholder={m.home_search_placeholder()}
						bind:value={searchQuery}
						bind:this={searchInput}
					/>
					<span class="text-xs tabular-nums opacity-60">
						{filteredDevices.length}/{devices.length}
					</span>
					<button
						class="btn btn-ghost btn-circle btn-sm"
						aria-label={m.buttons_cancel()}
						onclick={closeSearch}
					>
						<Fa icon={faXmark} />
					</button>
				</div>
			{/if}
			<select
				class={[
					'select select-sm select-ghost max-w-44 min-w-0 truncate lg:hidden',
					searching && 'invisible'
				]}
				aria-label={m.logs_filters()}
				bind:value={filter}
			>
				{#each filters as item (item.key)}
					<option value={item.key}>{item.label} ({item.devices.length})</option>
				{/each}
			</select>
			{@render statusFilters()}
		</div>
		<div
			class={['ms-auto flex flex-wrap justify-end gap-1 md:gap-2', searching && 'max-md:invisible']}
		>
			{#if admin}
				<button
					class={[
						'btn tooltip focus-visible:tooltip-open max-md:btn-square max-md:btn-ghost',
						selecting && 'btn-active'
					]}
					data-tip={selecting ? m.buttons_cancel() : m.bulk_actions()}
					disabled={saving}
					aria-pressed={selecting}
					onclick={toggleSelection}
				>
					<Fa icon={selecting ? faXmark : faCheckDouble} class="md:hidden" /><span
						class="max-md:sr-only"
					>
						{selecting ? m.buttons_cancel() : m.dashboard_select()}
					</span>
				</button>
			{/if}
			<button
				class={[
					'btn btn-square tooltip tooltip-end focus-visible:tooltip-open max-md:btn-ghost',
					compact && 'btn-active'
				]}
				aria-pressed={compact}
				aria-label={m.dashboard_compact()}
				data-tip={compact ? m.dashboard_cards() : m.dashboard_compact()}
				onclick={() => {
					compact = !compact;
					localStorage.setItem('compact', String(compact));
				}}
			>
				<Fa icon={faList} />
			</button>
			<details class="dropdown dropdown-end" bind:this={orderMenu}>
				<summary
					class="btn btn-square tooltip tooltip-end focus-visible:tooltip-open max-md:btn-ghost"
					aria-label={m.home_order_tooltip()}
					data-tip={m.home_order_tooltip()}
				>
					<Fa icon={faArrowDownWideShort} size="lg" />
				</summary>
				<div
					class="dropdown-content bg-base-200 border-base-300 rounded-box z-10 mt-2 w-56 border p-3 shadow-lg"
				>
					<label
						class="hover:bg-base-300 rounded-field flex cursor-pointer items-center justify-between gap-3 px-3 py-2"
					>
						{m.home_order_groups()}
						<input type="checkbox" class="checkbox checkbox-sm" bind:checked={orderByGroups} />
					</label>
					<div
						class="join rounded-field mt-2 flex w-full border border-[color:var(--line)]"
						role="group"
						aria-label={m.home_order_tooltip()}
					>
						<button
							type="button"
							class={[
								'btn btn-sm join-item min-w-0 flex-1 border-0 shadow-none',
								orderBy === 'name'
									? 'btn-primary'
									: 'btn-ghost hover:bg-primary hover:text-primary-content'
							]}
							aria-pressed={orderBy === 'name'}
							onclick={() => (orderBy = 'name')}
						>
							{m.home_order_name()}
						</button>
						<button
							type="button"
							class={[
								'btn btn-sm join-item min-w-0 flex-1 border-0 shadow-none',
								orderBy === 'ip'
									? 'btn-primary'
									: 'btn-ghost hover:bg-primary hover:text-primary-content'
							]}
							aria-pressed={orderBy === 'ip'}
							onclick={() => (orderBy = 'ip')}
						>
							{m.home_order_ip()}
						</button>
						<button
							type="button"
							class="btn btn-sm btn-square btn-ghost join-item tooltip tooltip-end focus-visible:tooltip-open hover:bg-primary hover:text-primary-content border-0 shadow-none"
							aria-label="{m.home_order_direction()}: {orderDirection === 'asc'
								? m.home_order_ascending()
								: m.home_order_descending()}"
							data-tip={orderDirection === 'asc'
								? m.home_order_descending()
								: m.home_order_ascending()}
							onclick={() => (orderDirection = orderDirection === 'asc' ? 'desc' : 'asc')}
						>
							<Fa icon={orderDirection === 'asc' ? faArrowUp : faArrowDown} />
						</button>
					</div>
				</div>
			</details>
		</div>
	</div>
	{#snippet statusFilters()}
		{#each filters as item (item.key)}
			<button
				class={[
					'btn btn-sm max-lg:hidden',
					searching && 'invisible',
					filter === item.key ? 'btn-primary btn-soft' : 'btn-ghost'
				]}
				aria-pressed={filter === item.key}
				onclick={() => (filter = item.key)}
			>
				{#if item.key === 'favorites'}<Fa icon={faStar} class="text-warning" />
				{:else if item.key !== 'all'}<span
						class={[
							'status',
							item.key === 'online'
								? 'status-success'
								: item.key === 'offline'
									? 'status-error'
									: 'status-warning'
						]}
					></span>{/if}
				<span class={item.key === 'favorites' ? 'max-sm:sr-only' : ''}>{item.label}</span><span
					class="tabular-nums opacity-70"
					style:min-width="{String(devices.length).length}ch"
				>
					{item.devices.length}
				</span>
			</button>
		{/each}
	{/snippet}
	{#if selecting && admin}
		<fieldset
			disabled={saving}
			class="bg-base-200 rounded-box mb-4 flex flex-wrap items-center gap-3 p-3"
		>
			<label class="label">
				<input
					class="checkbox checkbox-sm"
					type="checkbox"
					checked={chosen.length > 0 && chosen.length === filteredDevices.length}
					indeterminate={chosen.length > 0 && chosen.length < filteredDevices.length}
					disabled={!filteredDevices.length}
					onchange={(e) =>
						(selected = e.currentTarget.checked ? filteredDevices.map((d) => d.id) : [])}
				/>{m.dashboard_select_all()}
			</label>
			<BulkActions
				{chosen}
				{favorites}
				{setFavorites}
				bind:saving
				onfinish={(failed) => {
					selected = failed;
					selecting = failed.length > 0;
					getAllDevices();
				}}
			/>
		</fieldset>
	{/if}
	{#if !filteredDevices.length}
		<div class="flex flex-col items-center gap-3 py-12">
			{m.dashboard_no_matches()}
			<button
				class="btn btn-sm"
				onclick={() => {
					filter = 'all';
					searchQuery = '';
				}}
			>
				{m.buttons_reset()}
			</button>
		</div>
	{:else if orderByGroups}
		<div class="space-y-3 md:space-y-6">
			{#if devicesWithoutGroups.length > 0}
				{@render cards(devicesWithoutGroups)}
			{/if}
			{#each devicesWithGroup as { group, devices: groupDevices } (group.id)}
				{const folded = $derived(
					collapsed.includes(group.id) && !query && !selecting && filter === 'all'
				)}
				<div>
					<div class="mb-1.5 flex flex-wrap items-center gap-1.5 md:mb-2 md:gap-3">
						<h2 class="me-auto min-w-0 text-sm font-semibold md:text-base">
							{#if !query && filter === 'all' && !selecting}
								<button
									class="flex cursor-pointer items-center gap-2 wrap-anywhere"
									aria-expanded={!folded}
									onclick={() =>
										(collapsed = folded
											? collapsed.filter((id) => id !== group.id)
											: [...collapsed, group.id])}
								>
									<Fa icon={faChevronDown} size="xs" class={folded ? '-rotate-90' : ''} />
									{group.name}<span class="font-mono text-xs opacity-60">
										[{groupDevices.length}]
									</span>
								</button>
							{:else}
								{group.name}
								<span class="font-mono text-xs opacity-60">[{groupDevices.length}]</span>
							{/if}
						</h2>
						{#if !query && filter === 'all' && !selecting && (admin || groupDevices.every( (d) => $permission.power?.includes(d.id) ))}
							<button
								class="btn btn-sm btn-ghost text-success max-md:px-2"
								aria-label={m.home_wake_group()}
								onclick={() => wakeGroup(group.id)}
							>
								<span class="md:hidden">{m.device_wake()}</span><span class="max-md:hidden">
									{m.home_wake_group()}
								</span>
							</button>
							<button
								class="btn btn-sm btn-ghost text-error max-md:px-2"
								aria-label={m.home_shutdown_group()}
								onclick={() => askShutdownGroupConfirmation(group)}
							>
								<span class="md:hidden">{m.device_shutdown()}</span><span class="max-md:hidden">
									{m.home_shutdown_group()}
								</span>
							</button>
						{/if}
					</div>
					{#if !folded}{@render cards(groupDevices)}{/if}
				</div>
			{/each}
		</div>
	{:else}
		{@render cards(filteredDevices)}
	{/if}
{:else}
	<div class="flex justify-center">
		<div role="alert" class="alert alert-horizontal w-fit">
			<Fa icon={faWarning} size="lg" />
			{#if $pocketbase.authStore.isSuperuser || $permission.create}
				<div>
					<h3 class="font-bold">{m.home_no_devices()}</h3>
					<div class="text-xs">{m.home_add_first_device()}</div>
				</div>
				<a href={resolve('/device/new')} class="btn btn-sm">
					{m.home_add_first_device()}
				</a>
			{:else}
				<span>
					{m.home_grant_permissions()}
				</span>
			{/if}
		</div>
	</div>
{/if}

<dialog class="modal" bind:this={modalShutdownGroup}>
	<div class="modal-box">
		<h3 class="text-lg font-bold">
			{m.home_modal_confirm_shutdown_group_title({ group: pendingShutdownGroup?.name ?? '' })}
		</h3>
		<p class="py-4">
			{m.home_modal_confirm_shutdown_group_desc({ group: pendingShutdownGroup?.name ?? '' })}
		</p>
		<div class="modal-action">
			<form method="dialog">
				<button class="btn">{m.buttons_cancel()}</button>
				<button class="btn btn-error" onclick={executeShutdownGroup}>{m.buttons_confirm()}</button>
			</form>
		</div>
	</div>
</dialog>
