<script lang="ts">
	import { goto } from '$app/navigation';
	import { asset, resolve } from '$app/paths';
	import { page } from '$app/state';
	import { PUBLIC_VERSION } from '$env/static/public';
	import PageLoading from '$lib/components/PageLoading.svelte';
	import SectionIndex from '$lib/components/SectionIndex.svelte';
	import { cronSyntax, nextCronDate, parseCron } from '$lib/helpers/cron';
	import { duration } from '$lib/helpers/uptime';
	import { m } from '$lib/paraglide/messages';
	import { backendUrl, pocketbase } from '$lib/stores/pocketbase';
	import { settingsPriv, settingsPub } from '$lib/stores/settings';
	import type { SettingsPrivate, SettingsPublic } from '$lib/types/settings';
	import { CronExpressionParser } from 'cron-parser';
	import { onMount } from 'svelte';
	import toast from 'svelte-french-toast';

	let settingsPubClone: SettingsPublic | undefined = $state();
	let settingsPrivClone: SettingsPrivate | undefined = $state();
	let faviconPreview: HTMLImageElement | undefined = $state();
	let faviconInputElement: HTMLInputElement | undefined = $state();
	const sections = {
		ping: m.settings_ping_interval_title(),
		uptime: m.settings_uptime(),
		tracking: m.settings_track_ip_title(),
		lazy: m.settings_lazy_ping_title(),
		title: m.settings_website_title_title(),
		icon: m.settings_icon_title()
	};

	const ranges = [900, 1800, 3600, 7200, 10800, 21600, 43200, 86400, 172800, 604800];
	function intervals(range: number) {
		return [
			10, 15, 30, 60, 120, 180, 300, 600, 900, 1800, 3600, 7200, 10800, 21600, 43200, 86400
		].filter((value) => range % value === 0 && range / value >= 2 && range / value <= 168);
	}

	function changeRange(value: number) {
		if (!settingsPubClone) return;
		const options = intervals(value);
		settingsPubClone.uptime_range = value;
		if (!options.includes(settingsPubClone.uptime_interval)) {
			settingsPubClone.uptime_interval = options.find((v) => value / v <= 60) ?? options[0];
		}
	}

	onMount(() => {
		if (!$pocketbase.authStore.isSuperuser) {
			toast(m.toasts_no_permission({ url: page.url.pathname }), {
				icon: '⛔'
			});
			goto(resolve('/'));
			return;
		}

		settingsPubClone = { ...$settingsPub };
		const unsubscribe = settingsPriv.subscribe((settings) => {
			if (settings) settingsPrivClone = { ...settings };
		});

		if (!$settingsPriv) {
			$pocketbase
				.collection('settings_private')
				.getFirstListItem('')
				.then((res) => {
					settingsPriv.set(res as SettingsPrivate);
				});
		}
		return unsubscribe;
	});

	function resetFavicon() {
		if (settingsPubClone) settingsPubClone.favicon = '';
		if (faviconInputElement) faviconInputElement.value = '';
		if (faviconPreview) faviconPreview.src = '/gopher.svg';
	}

	async function save() {
		if (
			settingsPubClone === undefined ||
			settingsPrivClone === undefined ||
			faviconInputElement === undefined
		)
			return;

		try {
			CronExpressionParser.parse(settingsPrivClone.interval);
		} catch {
			toast.error(m.settings_invalid_cron());
			throw new Error(`failed to parse cron: ` + settingsPrivClone.interval);
		}

		if (settingsPrivClone.interval === '' || !(await parseCron(settingsPrivClone.interval))) {
			toast.error(m.settings_invalid_cron());
			throw new Error('ping_interval not valid');
		}

		if (
			settingsPrivClone.track_ip_interval !== '' &&
			!(await parseCron(settingsPrivClone.track_ip_interval))
		) {
			toast.error(m.settings_invalid_cron());
			throw new Error('track_ip_interval not valid');
		}

		try {
			const saved = await $pocketbase
				.collection<SettingsPublic>('settings_public')
				.update(settingsPubClone.id, settingsPubClone);
			settingsPub.set(saved);
		} catch (err) {
			toast.error((err as Error).message);
			return;
		}

		if (faviconInputElement.files !== null && faviconInputElement.files?.length > 0) {
			let form = new FormData();
			form.append('favicon', faviconInputElement.files[0]);
			const res = await $pocketbase.collection('settings_public').update(settingsPubClone.id, form);
			settingsPub.set(res as SettingsPublic);
		}

		await $pocketbase
			.collection('settings_private')
			.update(settingsPrivClone.id, settingsPrivClone)
			.then((res) => {
				toast.success(m.toasts_settings_saved());
				settingsPriv.set(res as SettingsPrivate);
				goto(resolve('/'));
			})
			.catch((err) => {
				toast.error(err.message);
			});
	}
</script>

{#if settingsPubClone === undefined || settingsPrivClone === undefined}
	<PageLoading />
{:else}
	<header class="page-head"><h1 class="page-title">{m.settings_page_title()}</h1></header>
	<div class="editor">
		<SectionIndex title={m.settings_page_title()} {sections} />
		<form
			onsubmit={(e) => {
				e.preventDefault();
				save();
			}}
			class="min-w-0"
		>
			<section class="form-section">
				<h2 id="ping" tabindex="-1">{sections.ping}</h2>
				<div class="fields">
					<p class="mt-2">
						<!-- eslint-disable svelte/no-at-html-tags -->
						{@html m.settings_ping_interval_desc1()}
					</p>
					<p>
						<!-- Usage of  @html is not a nice way to do this, but it's safe in this case. If someones finds
						a good solution to avoid @html but still be able to use multiple links in a single sentence,
						please create a pr/issue. -->
						<!-- eslint-disable svelte/no-at-html-tags -->
						{@html m.settings_ping_interval_desc2()}
					</p>
					<div class="mt-2 w-full">
						<input
							type="text"
							placeholder="*/5 * * * * *"
							class="input"
							bind:value={settingsPrivClone.interval}
							aria-label={m.settings_ping_interval_title()}
						/>
					</div>
					<p class="fieldset-label">
						{#await parseCron(settingsPrivClone.interval)}
							<span class="loading loading-spinner loading-xs"></span>
						{:then valid}
							{valid ? nextCronDate(settingsPrivClone.interval) : m.settings_invalid_cron()}
						{/await}
					</p>
					<details>
						<summary class="cursor-pointer text-sm">{m.cron_syntax()}</summary>
						<pre
							dir="ltr"
							class="bg-base-200 text-base-content/80 mt-2 w-fit max-w-full overflow-x-auto rounded p-2"><code
								>{cronSyntax()}</code
							></pre>
					</details>
				</div>
			</section>
			<section class="form-section">
				<h2 id="uptime" tabindex="-1">{sections.uptime}</h2>
				<div class="fields">
					<label class="mt-2 flex items-center gap-3">
						<input
							type="checkbox"
							class="toggle toggle-primary"
							bind:checked={settingsPubClone.uptime_enabled}
						/>
						{m.settings_uptime_enable()}
					</label>
					<p class="mt-2">{m.settings_uptime_desc()}</p>
					<fieldset
						disabled={!settingsPubClone.uptime_enabled}
						class="mt-4 grid min-w-0 gap-3 sm:grid-cols-2"
					>
						<label class="grid gap-1 text-sm">
							{m.settings_uptime_range()}
							<select
								class="select w-full"
								bind:value={() => settingsPubClone?.uptime_range ?? 3600, changeRange}
							>
								{#each ranges as range (range)}
									<option value={range}>{duration(range)}</option>
								{/each}
							</select>
						</label>
						<label class="grid gap-1 text-sm">
							{m.settings_uptime_interval()}
							<select class="select w-full" bind:value={settingsPubClone.uptime_interval}>
								{#each intervals(settingsPubClone.uptime_range) as interval (interval)}
									<option value={interval}>{duration(interval)}</option>
								{/each}
							</select>
						</label>
					</fieldset>
					{#if settingsPubClone.uptime_enabled}
						<p class="mt-2 text-sm opacity-70">
							{m.settings_uptime_segments({
								count: settingsPubClone.uptime_range / settingsPubClone.uptime_interval
							})}
						</p>
					{/if}
				</div>
			</section>
			<section class="form-section">
				<h2 id="tracking" tabindex="-1">{sections.tracking}</h2>
				<div class="fields">
					<p class="mt-2">
						{m.settings_track_ip_desc()}
					</p>
					<div class="mt-2 w-full">
						<input
							type="text"
							placeholder="0 */30 * * * *"
							class="input"
							bind:value={settingsPrivClone.track_ip_interval}
							aria-label={m.settings_track_ip_title()}
						/>
					</div>
					{#if settingsPrivClone.track_ip_interval}
						<p class="fieldset-label">
							{#await parseCron(settingsPrivClone.track_ip_interval)}
								<span class="loading loading-spinner loading-xs"></span>
							{:then valid}
								{valid
									? nextCronDate(settingsPrivClone.track_ip_interval)
									: m.settings_invalid_cron()}
							{/await}
						</p>
					{/if}
				</div>
			</section>
			<section class="form-section">
				<h2 id="lazy" tabindex="-1">{sections.lazy}</h2>
				<div class="fields">
					<p class="mt-2">
						{m.settings_lazy_ping_desc()}
					</p>
					<div class="w-fit">
						<label class="label cursor-pointer gap-2">
							<input
								type="checkbox"
								class="toggle toggle-primary"
								bind:checked={settingsPrivClone.lazy_ping}
							/>
							<span>{m.settings_lazy_ping_enable()}</span>
						</label>
					</div>
				</div>
			</section>
			<section class="form-section">
				<h2 id="title" tabindex="-1">{sections.title}</h2>
				<div class="fields">
					<p class="my-2">{m.settings_website_title_desc()}</p>
					<div class="w-full">
						<input
							type="text"
							placeholder="UpSnap"
							class="input"
							bind:value={settingsPubClone.website_title}
							aria-label={m.settings_website_title_title()}
						/>
					</div>
				</div>
			</section>
			<section class="form-section">
				<h2 id="icon" tabindex="-1">{sections.icon}</h2>
				<div class="fields">
					<p class="my-2">
						{m.settings_icon_desc()}
						<code>.ico .png .svg .gif .jpg .jpeg</code>
					</p>
					<div>
						<img
							class="size-16 object-contain"
							src={$settingsPub.favicon !== ''
								? `${backendUrl}api/files/settings_public/${$settingsPub.id}/${$settingsPub.favicon}`
								: asset('/gopher.svg')}
							alt={m.settings_icon_title()}
							bind:this={faviconPreview}
						/>
					</div>
					<div class="flex w-full max-w-md flex-wrap gap-2">
						<input
							type="file"
							aria-label={m.settings_icon_title()}
							class="file-input"
							accept=".ico,.png,.svg,.gif,.jpg,.jpeg"
							bind:this={faviconInputElement}
						/>
						<button class="btn btn-ghost" type="button" onclick={() => resetFavicon()}>
							{m.buttons_reset()}
						</button>
					</div>
				</div>
			</section>
			<div class="save-bar">
				<button class="btn btn-primary" type="submit">{m.buttons_save()}</button>
			</div>
		</form>
	</div>
	<div class="mt-4 font-mono text-xs opacity-70">
		{#if PUBLIC_VERSION === ''}
			{m.settings_upsnap_version()}: —
		{:else}
			{m.settings_upsnap_version()}:
			<a href="https://github.com/seriousm4x/UpSnap/releases/tag/{PUBLIC_VERSION}" class="link">
				{PUBLIC_VERSION}
			</a>
		{/if}
	</div>
{/if}
