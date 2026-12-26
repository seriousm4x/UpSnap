<script lang="ts">
	import { goto } from '$app/navigation';
	import { asset, resolve } from '$app/paths';
	import { page } from '$app/state';
	import { m } from '$lib/paraglide/messages';
	import { permission, pocketbase } from '$lib/stores/pocketbase';
	import Brand from './Brand.svelte';
	import { settingsPub } from '$lib/stores/settings';
	import { faCheck, faChevronDown } from '@fortawesome/free-solid-svg-icons';
	import { onMount } from 'svelte';
	import Fa from 'svelte-fa';
	import { themeChange } from 'theme-change';

	let availableThemes = [
		'console',
		'light',
		'dark',
		'cupcake',
		'bumblebee',
		'emerald',
		'corporate',
		'synthwave',
		'retro',
		'cyberpunk',
		'valentine',
		'halloween',
		'garden',
		'forest',
		'aqua',
		'lofi',
		'pastel',
		'fantasy',
		'wireframe',
		'black',
		'luxury',
		'dracula',
		'cmyk',
		'autumn',
		'business',
		'acid',
		'lemonade',
		'night',
		'coffee',
		'winter',
		'dim',
		'nord',
		'sunset',
		'caramellatte',
		'abyss',
		'silk'
	];
	let activeTheme = $state<string | null>('');
	let avatar = $state($pocketbase.authStore.record?.avatar);

	onMount(() => {
		themeChange(false);
		activeTheme = document.documentElement.getAttribute('data-theme');

		return $pocketbase.authStore.onChange(() => {
			avatar = $pocketbase.authStore.record?.avatar;
		});
	});

	async function logout() {
		await $pocketbase.collection('devices').unsubscribe('*');
		await $pocketbase.collection('ports').unsubscribe('*');
		await $pocketbase.collection('permissions').unsubscribe('*');
		$pocketbase.authStore.clear();
		goto(resolve('/login'), { invalidateAll: true });
	}
</script>

<div class="navbar mx-auto max-w-[1440px] px-2 max-md:min-h-12 max-md:py-1 md:px-6 xl:px-10">
	<div class="flex min-w-0 items-center justify-start">
		<div class="dropdown">
			<label
				tabindex="-1"
				class="btn btn-square btn-ghost {$settingsPub?.website_title ? 'lg:hidden' : 'md:hidden'}"
				for="mobile-menu"
			>
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-5 w-5"
					fill="none"
					viewBox="0 0 24 24"
					stroke="currentColor"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M4 6h16M4 12h8m-8 6h16"
					/>
				</svg>
			</label>
			<ul
				id="mobile-menu"
				tabindex="-1"
				class="menu dropdown-content rounded-box bg-base-200 z-1 mt-3 w-max gap-1 p-2 shadow-sm"
			>
				{#if $settingsPub?.website_title}
					<div class="menu-title">
						{$settingsPub?.website_title}
					</div>
				{/if}
				<li>
					<a
						href={resolve('/')}
						class={['px-4 py-2', { active: page.url.pathname === resolve('/') }]}
					>
						{m.home_page_title()}
					</a>
				</li>
				{#if $pocketbase.authStore.isSuperuser}
					<li>
						<a
							href={resolve('/users')}
							class={['px-4 py-2', { active: page.url.pathname.startsWith(resolve('/users')) }]}
						>
							{m.users_page_title()}
						</a>
					</li>
					<li>
						<a
							href={resolve('/settings/')}
							class={['px-4 py-2', { active: page.url.pathname.startsWith(resolve('/settings')) }]}
						>
							{m.settings_page_title()}
						</a>
					</li>
					<li>
						<a
							href={resolve('/logs/')}
							class={['px-4 py-2', { active: page.url.pathname.startsWith(resolve('/logs')) }]}
						>
							{m.logs_page_title()}
						</a>
					</li>
				{/if}
				<li>
					<details>
						<summary>{m.navbar_theme()}</summary>
						<ul>
							<div class="h-fit max-h-72 overflow-scroll">
								{#each availableThemes as theme (theme)}
									<li class="w-full">
										<button
											class="gap-3 px-2"
											data-set-theme={theme}
											onclick={() => (activeTheme = theme)}
											onkeydown={() => (activeTheme = theme)}
										>
											<div
												data-theme={theme}
												class="bg-base-100 grid shrink-0 grid-cols-2 gap-0.5 rounded-md p-1 shadow-sm"
											>
												<div class="bg-base-content size-1 rounded-full"></div>
												<div class="bg-primary size-1 rounded-full"></div>
												<div class="bg-secondary size-1 rounded-full"></div>
												<div class="bg-accent size-1 rounded-full"></div>
											</div>
											<div class="truncate">{theme}</div>
											<Fa icon={faCheck} class={activeTheme === theme ? 'visible' : 'invisible'} />
										</button>
									</li>
								{/each}
							</div>
						</ul>
					</details>
				</li>
			</ul>
		</div>
		<a class="flex max-w-56 min-w-0 items-center pe-2 md:pe-5" href={resolve('/')}>
			<Brand />
		</a>
	</div>
	<div class="hidden {$settingsPub?.website_title ? 'lg:flex' : 'md:flex'}">
		<ul class="menu menu-horizontal h-full flex-nowrap gap-1 ps-3">
			<li class="h-full">
				<a
					href={resolve('/')}
					class={['p-2', { 'menu-active': page.url.pathname === resolve('/') }]}
				>
					{m.home_page_title()}
				</a>
			</li>
			{#if $pocketbase.authStore.isSuperuser}
				<li class="h-full">
					<a
						href={resolve('/users')}
						class={['p-2', { 'menu-active': page.url.pathname.startsWith(resolve('/users')) }]}
					>
						{m.users_page_title()}
					</a>
				</li>
				<li class="h-full">
					<a
						href={resolve('/settings/')}
						class={['p-2', { 'menu-active': page.url.pathname.startsWith(resolve('/settings')) }]}
					>
						{m.settings_page_title()}
					</a>
				</li>
				<li class="h-full">
					<a
						href={resolve('/logs/')}
						class={['p-2', { 'menu-active': page.url.pathname.startsWith(resolve('/logs')) }]}
					>
						{m.logs_page_title()}
					</a>
				</li>
			{/if}
			<div class="dropdown dropdown-end">
				<button class="btn btn-ghost hover:bg-base-content/10 h-full border-0 p-2" tabindex="0">
					<span class="font-normal">{m.navbar_theme()}</span>
					<Fa icon={faChevronDown} />
				</button>
				<div class="dropdown-content bg-base-200 rounded-box z-1 mt-3 w-52 shadow-sm">
					<ul class="menu menu-horizontal h-fit max-h-96 overflow-y-auto">
						{#each availableThemes as theme (theme)}
							<li class="w-full">
								<button
									class="gap-3 px-2"
									data-set-theme={theme}
									onclick={() => (activeTheme = theme)}
									onkeydown={() => (activeTheme = theme)}
								>
									<div
										data-theme={theme}
										class="bg-base-100 grid shrink-0 grid-cols-2 gap-0.5 rounded-md p-1 shadow-sm"
									>
										<div class="bg-base-content size-1 rounded-full"></div>
										<div class="bg-primary size-1 rounded-full"></div>
										<div class="bg-secondary size-1 rounded-full"></div>
										<div class="bg-accent size-1 rounded-full"></div>
									</div>
									<div class="truncate">{theme}</div>
									<Fa icon={faCheck} class={activeTheme === theme ? 'visible' : 'invisible'} />
								</button>
							</li>
						{/each}
					</ul>
				</div>
			</div>
		</ul>
	</div>
	<div class="ms-auto shrink-0 justify-end">
		{#if $pocketbase.authStore?.record !== null}
			{#if $pocketbase.authStore.isSuperuser || $permission.create}
				<a class="btn btn-primary btn-sm me-3" href={resolve('/device/new')}>
					<span class="lg:hidden">{m.navbar_new()}</span><span class="max-lg:hidden">
						{m.device_page_title()}
					</span>
				</a>
			{/if}
			<div class="dropdown dropdown-end">
				<label tabindex="-1" class="avatar btn btn-circle btn-ghost" for="avatar">
					<div class="w-10 rounded-full max-md:w-8" id="avatar">
						<img
							src={asset(`/avatars/avatar${avatar}.svg`)}
							alt="{m.account_avatar_title()} {avatar}"
						/>
					</div>
				</label>
				<ul
					tabindex="-1"
					class="menu dropdown-content rounded-box bg-base-200 z-1 mt-3 w-52 p-2 shadow"
				>
					<li class="menu-title">
						{$pocketbase.authStore.isSuperuser
							? $pocketbase.authStore.record?.email
							: $pocketbase.authStore.record?.username}
					</li>
					<li>
						<a href={resolve('/account')}>{m.navbar_edit_account()}</a>
					</li>
					<li>
						<div onclick={async () => logout()} onkeydown={async () => logout()} role="none">
							{m.navbar_logout()}
						</div>
					</li>
				</ul>
			</div>
		{/if}
	</div>
</div>
