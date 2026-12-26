<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import Brand from '$lib/components/Brand.svelte';
	import { toggleVisibility } from '$lib/helpers/forms';
	import { m } from '$lib/paraglide/messages';
	import { pocketbase } from '$lib/stores/pocketbase';
	import { faEye, faQuestionCircle } from '@fortawesome/free-solid-svg-icons';
	import type { AuthProviderInfo } from 'pocketbase';
	import { onMount } from 'svelte';
	import Fa from 'svelte-fa';
	import toast from 'svelte-french-toast';

	let inputPassword: HTMLInputElement;
	let form = {
		email: '',
		password: ''
	};

	onMount(() => {
		if ($pocketbase.authStore.isValid) {
			goto(resolve('/'));
		}
	});

	function tryAdminThenUser() {
		$pocketbase
			.collection('_superusers')
			.authWithPassword(form.email, form.password)
			.then(() => {
				goto(resolve('/'));
			})
			.catch(() => {
				$pocketbase
					.collection('users')
					.authWithPassword(form.email, form.password)
					.then(() => {
						goto(resolve('/'));
					})
					.catch((err) => {
						toast.error(err.message);
					});
			});
	}

	function loginWithProvider(provider: AuthProviderInfo) {
		$pocketbase
			.collection('users')
			.authWithOAuth2({ provider: provider.name })
			.then(() => {
				goto(resolve('/'));
			})
			.catch((err) => {
				console.log(err);
				toast.error(err.message);
			});
	}
</script>

<main class="entry">
	<header class="page-head">
		<Brand />
		<h1 class="console-label">{m.login_welcome()}</h1>
	</header>
	<form
		class="grid w-full gap-2 pt-6 text-sm"
		onsubmit={(e) => {
			e.preventDefault();
			tryAdminThenUser();
		}}
	>
		<label class="label" for="email">
			<span>{m.login_email_label()}</span>
		</label>
		<input
			id="email"
			type="text"
			autocomplete="username"
			class="input w-full"
			required
			bind:value={form.email}
		/>
		<label class="label mt-3" for="password">
			<span>{m.login_password_label()}</span>
		</label>
		<div class="relative">
			<input
				id="password"
				type="password"
				autocomplete="current-password"
				class="input w-full pe-12"
				maxlength="72"
				required
				bind:value={form.password}
				bind:this={inputPassword}
			/>
			<button
				type="button"
				class="btn btn-square btn-ghost absolute inset-e-0 top-0 z-10"
				aria-label={m.password_visibility()}
				onclick={() => toggleVisibility(inputPassword)}
			>
				<Fa icon={faEye} />
			</button>
		</div>
		<div class="mt-4 flex gap-3">
			<div class="dropdown">
				<button type="button" class="btn btn-ghost">{m.login_btn_more()}</button>
				<ul
					id="other-providers"
					tabindex="-1"
					class="menu dropdown-content rounded-box bg-base-200 z-1 w-56 p-2 shadow-sm"
				>
					<li class="menu-title flex flex-row items-center gap-2">
						{m.login_menu_title_auth_providers()}
						<a href="https://github.com/seriousm4x/UpSnap/wiki/Auth-providers" target="_blank">
							<Fa icon={faQuestionCircle} />
						</a>
					</li>
					{#await $pocketbase.collection('users').listAuthMethods() then authMethods}
						{#if authMethods.oauth2.enabled && authMethods.oauth2.providers.length > 0}
							{#each authMethods.oauth2.providers as provider (provider)}
								<li>
									<button type="button" onclick={() => loginWithProvider(provider)}>
										{provider.displayName}
									</button>
								</li>
							{/each}
						{/if}
					{/await}
				</ul>
			</div>
			<button class="btn btn-primary ms-auto" type="submit">
				{m.login_btn_login()}
			</button>
		</div>
	</form>
</main>
