<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import PageLoading from '$lib/components/PageLoading.svelte';
	import { m } from '$lib/paraglide/messages';
	import { localeStore } from '$lib/stores/locale';
	import { backendUrl, pocketbase } from '$lib/stores/pocketbase';
	import { settingsPriv } from '$lib/stores/settings';
	import type { Device } from '$lib/types/device';
	import type { ScanResponse, ScannedDevice } from '$lib/types/scan';
	import type { SettingsPrivate } from '$lib/types/settings';
	import {
		faArrowDown,
		faArrowUp,
		faChevronLeft,
		faChevronRight
	} from '@fortawesome/free-solid-svg-icons';
	import { onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import Fa from 'svelte-fa';
	import toast from 'svelte-french-toast';

	let scanRange = $state('');
	let scanRunning = $state(false);
	let scanResponse = $state<ScanResponse>({
		netmask: '',
		devices: []
	});
	let addAllCheckbox = $state(true);
	let replaceNetmaskCheckbox = $state(false);
	let replaceNetmask = $state('');

	let loading = $state(true);
	const columns = {
		name: m.device_general_name(),
		ip: m.device_network_scan_ip(),
		mac: m.device_network_scan_mac(),
		mac_vendor: m.device_network_scan_mac_vendor()
	};
	type Column = keyof typeof columns;
	const columnKeys = Object.keys(columns) as Column[];
	let sort = $state<Column>('ip');
	let descending = $state(false);
	let currentPage = $state(1);
	const perPage = 20;
	const totalPages = $derived(Math.ceil(scanResponse.devices.length / perPage));
	const sorted = $derived.by(() => {
		const collator = new Intl.Collator($localeStore, { numeric: true, sensitivity: 'base' });
		return [...scanResponse.devices].sort(
			(a, b) => collator.compare(a[sort], b[sort]) * (descending ? -1 : 1)
		);
	});
	const visible = $derived(sorted.slice((currentPage - 1) * perPage, currentPage * perPage));
	const added = new SvelteSet<string>();
	const pending = new SvelteSet<string>();
	const remaining = $derived(
		scanResponse.devices.filter(
			(device) => !added.has(device.ip) && (addAllCheckbox || device.name !== 'Unknown')
		)
	);

	function toggleSort(column: Column) {
		descending = column === sort && !descending;
		sort = column;
		currentPage = 1;
	}

	onMount(() => {
		if (!$settingsPriv) {
			$pocketbase
				.collection('settings_private')
				.getFirstListItem('')
				.then((res) => {
					const settings = res as SettingsPrivate;
					settingsPriv.set(settings);
					scanRange = settings.scan_range;
				})
				.catch((err) => {
					toast.error(err.message);
				});
		} else {
			scanRange = $settingsPriv.scan_range;
		}
		loading = false;
	});

	function saveSettings() {
		$pocketbase
			.collection('settings_private')
			.update($settingsPriv.id, {
				scan_range: scanRange
			})
			.then((res) => {
				settingsPriv.set(res as SettingsPrivate);
				toast.success(m.device_network_scan_range_saved());
			})
			.catch((err) => {
				toast.error(err.message);
			});
	}

	function scan() {
		scanRunning = true;
		fetch(`${backendUrl}api/upsnap/scan`, {
			headers: {
				Authorization: $pocketbase.authStore.token
			}
		})
			.then(async (resp) => {
				if (resp.ok) {
					return resp.json();
				} else {
					return Promise.reject(await resp.json());
				}
			})
			.then((data) => {
				currentPage = 1;
				added.clear();
				scanResponse = { ...data, devices: data.devices ?? [] };
			})
			.catch((err) => {
				toast.error(typeof err?.message === 'string' ? err.message : String(err));
			})
			.finally(() => (scanRunning = false));
	}

	async function createDevice(device: ScannedDevice): Promise<Device> {
		if (replaceNetmaskCheckbox) {
			device.netmask = replaceNetmask;
		} else {
			device.netmask = scanResponse.netmask;
		}
		return $pocketbase.collection('devices').create(device);
	}

	async function addSingle(device: ScannedDevice) {
		pending.add(device.ip);
		try {
			await createDevice(device);
			added.add(device.ip);
			toast.success(m.toasts_device_created({ device: device.name }));
		} catch (err) {
			toast.error(err instanceof Error ? err.message : String(err));
		} finally {
			pending.delete(device.ip);
		}
	}

	async function addAll() {
		const devices = remaining;
		for (const device of devices) pending.add(device.ip);
		const results = await Promise.allSettled(devices.map(createDevice));
		let count = 0;
		results.forEach((result, i) => {
			const ip = devices[i].ip;
			pending.delete(ip);
			if (result.status === 'fulfilled') {
				added.add(ip);
				count++;
			} else {
				toast.error(result.reason.message);
			}
		});
		if (count) toast.success(m.toasts_devices_created_multiple({ count }));
		if (count === devices.length) goto(resolve('/'));
	}
</script>

{#if !loading}
	<section class="form-section split">
		<h2>{m.device_tabs_1()}</h2>
		<div class="min-w-0">
			<p class="my-2">
				{m.device_network_scan_desc()}
			</p>
			<div class="flex flex-row flex-wrap items-end gap-4">
				{#if $settingsPriv}
					<form
						onsubmit={(e) => {
							e.preventDefault();
							saveSettings();
						}}
					>
						<fieldset class="fieldset p-0">
							<label class="field">
								<span>{m.device_network_scan_ip_range()}</span>
								<div class="join w-full max-w-xs">
									<input
										id="scan-range"
										class="input join-item w-full"
										type="text"
										placeholder="192.168.1.0/24"
										bind:value={scanRange}
									/>
									<button class="btn btn-neutral join-item" type="submit">
										{m.buttons_save()}
									</button>
								</div>
							</label>
						</fieldset>
					</form>
				{/if}
				<div>
					<div>
						{#if $settingsPriv && !$settingsPriv.scan_range}
							<p class="text-sm opacity-75">
								{m.device_network_scan_no_range()}
							</p>
						{:else if $settingsPriv && scanRange !== $settingsPriv.scan_range}
							<p class="text-warning text-sm">
								{m.device_network_scan_unsaved_changes()}
							</p>
						{:else if scanRunning}
							<button class="btn no-animation">
								<span class="loading loading-spinner"></span>
								{m.device_network_scan_running()}
							</button>
						{:else}
							<button class="btn btn-primary" disabled={pending.size > 0} onclick={() => scan()}>
								{m.device_network_scan()}
							</button>
						{/if}
					</div>
				</div>
			</div>
		</div>
	</section>
	{#if scanResponse.devices.length}
		<section class="log-list border-base-content/15 border-b">
			<table class="w-full text-start text-sm max-md:block" aria-label={m.device_tabs_1()}>
				<thead class="console-label bg-base-200 border-base-300 border-b max-md:hidden">
					<tr>
						{#each columnKeys as column (column)}
							<th
								scope="col"
								aria-sort={sort === column ? (descending ? 'descending' : 'ascending') : 'none'}
							>
								<button
									class="hover:bg-base-300 flex w-full cursor-pointer items-center gap-1 p-3 text-start"
									onclick={() => toggleSort(column)}
								>
									{columns[column].replace(/\s*[:：]$/, '')}
									{#if sort === column}<Fa icon={descending ? faArrowDown : faArrowUp} />{/if}
								</button>
							</th>
						{/each}
						<th scope="col"><span class="sr-only">{m.buttons_add()}</span></th>
					</tr>
				</thead>
				<tbody class="divide-base-300 divide-y font-mono max-md:block">
					{#each visible as device (device.ip)}
						<tr
							class="hover:bg-base-200 max-md:grid max-md:grid-cols-[minmax(0,1fr)_auto] max-md:gap-x-3 max-md:gap-y-1 max-md:p-4"
						>
							<td class="wrap-anywhere md:p-3">{device.name}</td>
							<td class="whitespace-nowrap md:p-3"><bdi dir="ltr">{device.ip}</bdi></td>
							<td class="text-xs whitespace-nowrap opacity-70 md:p-3">
								<bdi dir="ltr">{device.mac}</bdi>
							</td>
							<td class="text-xs wrap-anywhere opacity-70 md:p-3">{device.mac_vendor}</td>
							<td
								class="col-start-2 row-span-4 row-start-1 self-center text-end font-sans md:w-px md:p-3"
							>
								<button
									class="btn btn-sm btn-success"
									disabled={scanRunning || added.has(device.ip) || pending.has(device.ip)}
									aria-label="{m.buttons_add()}: {device.name} ({device.ip})"
									onclick={() => addSingle(device)}
								>
									{m.buttons_add()}
								</button>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
			{#if totalPages > 1}
				<footer class="border-base-300 flex items-center justify-between border-t p-3 text-sm">
					<span class="text-base-content/60">
						{currentPage} / {totalPages} ({scanResponse.devices.length})
					</span>
					<div class="join">
						<button
							class="btn btn-sm join-item"
							disabled={currentPage === 1}
							aria-label={m.logs_previous()}
							onclick={() => currentPage--}
						>
							<Fa icon={faChevronLeft} />
						</button>
						<button
							class="btn btn-sm join-item"
							disabled={currentPage === totalPages}
							aria-label={m.logs_next()}
							onclick={() => currentPage++}
						>
							<Fa icon={faChevronRight} />
						</button>
					</div>
				</footer>
			{/if}
		</section>
		<section class="form-section split">
			<h2>{m.device_network_scan_add_all()}</h2>
			<div class="flex max-w-fit flex-col gap-2">
				<label class="label cursor-pointer">
					<input type="checkbox" class="checkbox" bind:checked={replaceNetmaskCheckbox} />
					<span class="ms-2 text-wrap wrap-break-word">
						{m.device_network_scan_replace_netmask()}
					</span>
				</label>
				{#if replaceNetmaskCheckbox}
					<label class="label cursor-pointer" for="replaceNetmaskInput">
						<span class="ms-2">{m.device_network_scan_new_netmask()}</span>
					</label>
					<input
						id="replaceNetmaskInput"
						class="input"
						type="text"
						placeholder="255.255.255.0"
						bind:value={replaceNetmask}
					/>
				{/if}
				{#if scanResponse.devices.find((dev) => dev.name === 'Unknown')}
					<label class="label cursor-pointer">
						<input type="checkbox" class="checkbox" bind:checked={addAllCheckbox} />
						<span class="ms-2 text-wrap wrap-break-word">
							{m.device_network_scan_include_unknown()}
						</span>
					</label>
				{/if}
				<button
					class="btn btn-success"
					onclick={() => addAll()}
					disabled={scanRunning || pending.size > 0 || !remaining.length}
				>
					{m.device_network_scan_add_all()} ({remaining.length})
				</button>
			</div>
		</section>
	{/if}
{:else}
	<PageLoading />
{/if}
