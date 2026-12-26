<script lang="ts">
	import { goto } from '$app/navigation';
	import { asset, resolve } from '$app/paths';
	import { page } from '$app/state';
	import Navbar from '$lib/components/Navbar.svelte';
	import PageLoading from '$lib/components/PageLoading.svelte';
	import Transition from '$lib/components/Transition.svelte';
	import { m } from '$lib/paraglide/messages.js';
	import { localeStore } from '$lib/stores/locale';
	import { backendUrl, permission, pocketbase } from '$lib/stores/pocketbase';
	import { settingsPriv, settingsPub } from '$lib/stores/settings';
	import type { Permission } from '$lib/types/permission';
	import type { SettingsPrivate, SettingsPublic } from '$lib/types/settings';
	import { ClientResponseError } from 'pocketbase';
	import { onMount } from 'svelte';
	import toast, { Toaster, type ToastOptions } from 'svelte-french-toast';
	import '../app.css';

	let { children } = $props();
	let authIsValid = $state(false);
	let ready = $state(false);
	let startupError = $state<string>();

	const toastOptions: ToastOptions = {
		duration: 5000
	};

	// list of RTL languages, more can be added if needed
	const RTL_LANGS = ['ar-SA'];

	function setHTMLdir(lang: string) {
		if (RTL_LANGS.includes(lang)) {
			document.documentElement.setAttribute('dir', 'rtl');
		} else {
			document.documentElement.setAttribute('dir', 'ltr');
		}
	}

	$effect(() => {
		document.documentElement.lang = $localeStore;
		setHTMLdir($localeStore);
	});

	$effect(() => {
		if (!authIsValid || !$settingsPub?.id) return;
		const subscription = $pocketbase
			.collection<SettingsPublic>('settings_public')
			.subscribe($settingsPub.id, (event) => {
				if (event.action === 'update') settingsPub.set(event.record);
			});
		return () => {
			subscription.then((stop) => stop()).catch(() => {});
		};
	});

	onMount(() => {
		const unsubscribe = $pocketbase.authStore.onChange(() => {
			authIsValid = $pocketbase.authStore.isValid;

			// load user permissions
			if ($pocketbase.authStore.record?.collectionName === 'users') {
				$pocketbase
					.collection('permissions')
					.getFirstListItem(`user.id = '${$pocketbase.authStore.record.id}'`)
					.then((data) => {
						permission.set(data as Permission);
					})
					.catch(() => {
						return;
					});

				$pocketbase.collection('permissions').subscribe('*', (event) => {
					permission.set(event.record as Permission);
					toast.success(m.toasts_permissions_updated_personal());
				});
			}
		});

		initialize();
		return unsubscribe;
	});

	async function refreshSession() {
		if (!$pocketbase.authStore.isValid) return;

		const collection = $pocketbase.authStore.isSuperuser ? '_superusers' : 'users';
		try {
			await $pocketbase.collection(collection).authRefresh();
		} catch (err) {
			// Keep the saved session so a temporary outage can be retried.
			if (!(err instanceof ClientResponseError && [401, 403].includes(err.status))) throw err;
			$pocketbase.authStore.clear();
		}
	}

	async function initialize() {
		startupError = undefined;
		try {
			if (!$settingsPub) {
				const res = await $pocketbase.collection('settings_public').getFirstListItem('');
				settingsPub.set(res as SettingsPublic);
			}

			if (!$settingsPub.setup_completed) {
				$pocketbase.authStore.clear();
				if (page.route.id !== '/welcome') await goto(resolve('/welcome'));
			} else {
				await refreshSession();
				if (!$pocketbase.authStore.isValid) {
					if ($pocketbase.authStore.token) $pocketbase.authStore.clear();
					if (page.route.id !== '/login') await goto(resolve('/login'), { replaceState: true });
				} else if ($pocketbase.authStore.isSuperuser && !$settingsPriv) {
					const res = await $pocketbase.collection('settings_private').getFirstListItem('');
					settingsPriv.set(res as SettingsPrivate);
				}
			}
			ready = true;
		} catch (err) {
			startupError = err instanceof Error ? err.message : String(err);
		}
	}

	function login() {
		$pocketbase.authStore.clear();
		initialize();
	}
</script>

<svelte:head>
	<link
		rel="manifest"
		href={backendUrl + 'api/upsnap/manifest.webmanifest'}
		crossorigin="use-credentials"
	/>
	<link
		rel="shortcut icon"
		href={$settingsPub?.id && $settingsPub?.favicon
			? `${backendUrl}api/files/settings_public/${$settingsPub?.id}/${$settingsPub?.favicon}`
			: asset('/gopher.svg')}
	/>
	{#if $settingsPub === undefined}
		<title>UpSnap</title>
	{:else}
		<title>{$settingsPub.website_title === '' ? 'UpSnap' : $settingsPub.website_title}</title>
	{/if}
</svelte:head>

{#if ready && authIsValid && !page.url.pathname.startsWith(resolve('/welcome'))}
	<header class="workspace bg-base-200 border-base-content/10 border-b">
		<Navbar />
	</header>
{/if}

<Toaster position="bottom-center" {toastOptions} />

<Transition url={page.url}>
	<div class="workspace mx-auto mb-4 max-w-[1440px] px-2 py-2 md:px-6 md:py-6 xl:px-10">
		{#if ready}
			{@render children()}
		{:else if startupError !== undefined}
			<div role="alert" class="alert alert-error mx-auto max-w-lg">
				<span>{startupError}</span>
				<div class="flex gap-2">
					<button class="btn btn-sm" onclick={initialize}>{m.logs_refresh()}</button>
					{#if $pocketbase.authStore.token}
						<button class="btn btn-sm" onclick={login}>{m.login_btn_login()}</button>
					{/if}
				</div>
			</div>
		{:else}
			<PageLoading />
		{/if}
	</div>
</Transition>
