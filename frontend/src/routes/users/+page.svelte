<script lang="ts">
	import { goto } from '$app/navigation';
	import { asset, resolve } from '$app/paths';
	import { page } from '$app/state';
	import PageLoading from '$lib/components/PageLoading.svelte';
	import { m } from '$lib/paraglide/messages';
	import { pocketbase } from '$lib/stores/pocketbase';
	import type { Device } from '$lib/types/device';
	import type { Permission } from '$lib/types/permission';
	import type { User } from '$lib/types/user';
	import { onMount } from 'svelte';
	import toast from 'svelte-french-toast';

	let getUsersPromise = $state(getUsers());
	let getPermissionsPromise = $state(getPermissions());
	let getDevicesPromise = $state(getDevices());
	let deleteModal = $state([] as HTMLDialogElement[]);

	let users = $state([] as User[]);
	let permissions = $state([] as Permission[]);
	let devices = $state([] as Device[]);
	let newUser = $state({
		username: '',
		password: '',
		passwordConfirm: ''
	});

	$effect(() => {
		users.map((user) => {
			if (!permissions.find((perm) => perm.user === user.id)) {
				permissions = [...permissions, { user: user.id } as Permission];
			}
		});
	});

	onMount(() => {
		if (!$pocketbase.authStore.isSuperuser) {
			toast(m.toasts_no_permission({ url: page.url.pathname }), {
				icon: '⛔'
			});
			goto(resolve('/'));
			return;
		}
	});

	async function getUsers() {
		$pocketbase
			.collection('users')
			.getFullList(1000, { sort: 'username' })
			.then((data) => {
				users = data as User[];
			})
			.catch((err) => {
				toast.error(err.message);
			});
	}

	async function createUser() {
		await $pocketbase
			.collection('users')
			.create(newUser)
			.then((data) => {
				toast.success(m.toasts_user_created({ username: data.username }));
				newUser.username = '';
				newUser.password = '';
				newUser.passwordConfirm = '';
				reload();
			})
			.catch((err) => {
				toast.error(err.message);
			});
	}

	async function deleteUser(user: User) {
		let permission = permissions.find((perm) => perm.user === user.id);
		if (permission?.id !== undefined) {
			await $pocketbase
				.collection('permissions')
				.delete(permission.id)
				.then(() => {
					toast.success(m.toasts_permissions_deleted({ username: user.username }));
				})
				.catch((err) => {
					toast.error(err.message);
				});
		}

		await $pocketbase
			.collection('users')
			.delete(user.id)
			.then(async () => {
				toast.success(m.toasts_user_deleted({ username: user.username }));
				reload();
			})
			.catch((err) => {
				toast.error(err.message);
			});
	}

	async function getPermissions() {
		$pocketbase
			.collection('permissions')
			.getFullList(1000, { expand: 'user' })
			.then((data) => {
				permissions = data as Permission[];
			})
			.catch((err) => {
				toast.error(err.message);
			});
	}

	async function getDevices() {
		$pocketbase
			.collection('devices')
			.getFullList(1000, { sort: 'name' })
			.then((resp) => {
				devices = resp as Device[];
			})
			.catch((err) => {
				toast.error(err.message);
			});
	}

	async function save(user: User) {
		let permission = permissions.find((perm) => perm.user === user.id);
		if (permission?.id === undefined) {
			await $pocketbase
				.collection('permissions')
				.create(permission)
				.then((data) => {
					permission = data as Permission;
					// const i = permissions.findIndex((perm) => perm.user === user.id);
					// if (i > -1) {
					// 	permissions[i] = data as Permission;
					// }
					toast.success(m.toasts_permissions_created({ username: user.username }));
					reload();
				})
				.catch((err) => {
					toast.error(err.message);
					return;
				});
		} else {
			await $pocketbase
				.collection('permissions')
				.update(permission.id, permission)
				.then(() => {
					toast.success(m.toasts_permissions_updated({ username: user.username }));
					reload();
				})
				.catch((err) => {
					toast.error(err.message);
				});
		}
	}

	function reload() {
		getUsersPromise = getUsers();
		getPermissionsPromise = getPermissions();
		getDevicesPromise = getDevices();
	}

	function toggleAllPermissions(user: User, key: string) {
		const perm = permissions.find((perm) => perm.user === user.id);
		if (!perm) return;
		if (perm[key] === undefined) perm[key] = [];
		if (devices.length === perm[key].length) {
			// remove all perms
			perm[key] = [];
		} else {
			// grant all perms
			devices.forEach((dev) => {
				if (!perm[key].includes(dev.id)) {
					perm[key] = [...perm[key], dev.id];
				}
			});
		}
		devices = devices;
	}
</script>

{#await Promise.all([getUsersPromise, getPermissionsPromise, getDevicesPromise])}
	<PageLoading />
{:then}
	<header class="page-head">
		<h1 class="page-title">
			{m.users_page_title()} <span class="font-mono text-base opacity-60">[{users.length}]</span>
		</h1>
		{#if users.length}
			<button
				class="btn btn-primary btn-sm"
				onclick={() => document.getElementById('username')?.focus()}
			>
				{m.users_create_new_user()}
			</button>
		{/if}
	</header>
	{#each users as user, index (user.id)}
		<form
			onsubmit={(e) => {
				e.preventDefault();
				save(user);
			}}
		>
			<section class="form-section split">
				<h2 class="flex items-center gap-3 wrap-anywhere">
					<label tabindex="-1" class="avatar" for="avatar{index}">
						<div class="w-10 rounded-full" id="avatar{index}">
							<img
								src={asset(`/avatars/avatar${user.avatar}.svg`)}
								alt="{m.account_avatar_title()} {user.avatar}"
							/>
						</div>
					</label>
					{user.username}
				</h2>
				<div class="fields">
					{#each permissions.filter((perm) => perm.user === user.id) as permission (permission.id)}
						<div class="w-fit">
							<label class="label cursor-pointer gap-2 text-wrap">
								<input type="checkbox" bind:checked={permission.create} class="checkbox" />
								{m.users_allow_create_devices({ username: user.username })}
							</label>
						</div>
					{/each}
					<div class="collapse-arrow bg-base-200 collapse">
						<input type="checkbox" aria-label={m.users_device_permissions()} />
						<div class="collapse-title text-sm font-medium">{m.users_device_permissions()}</div>
						<div class="collapse-content">
							{#if devices.length === 0}
								<p>
									{m.home_no_devices()}
									<a href={resolve('/device/new')} class="link">{m.users_create_new_device()}</a>
								</p>
							{:else}
								<div
									class="grid grid-cols-4 justify-items-center gap-2 text-xs md:grid-cols-[2fr_repeat(4,1fr)]"
								>
									<div class="font-bold md:col-start-2">{m.users_read()}</div>
									<div class="font-bold">{m.users_update()}</div>
									<div class="font-bold">{m.users_delete()}</div>
									<div class="font-bold">{m.users_power()}</div>
									{#each devices as device (device.id)}
										<hr class="border-neutral col-span-full w-full border-b opacity-30" />
										{#each permissions.filter((perm) => perm.user === user.id) as permission (permission.id)}
											<div
												class="col-span-full flex flex-row flex-wrap gap-2 place-self-start break-all md:col-span-1"
											>
												<span class="font-bold">{device.name}</span>
												<span class="hidden font-mono opacity-70 md:block">{device.ip}</span>
											</div>
											<input
												type="checkbox"
												class="checkbox md:col-start-2"
												bind:group={permission.read}
												aria-label="{device.name}: {m.users_read()}"
												value={device.id}
											/>
											<input
												type="checkbox"
												class="checkbox"
												bind:group={permission.update}
												aria-label="{device.name}: {m.users_update()}"
												value={device.id}
											/>
											<input
												type="checkbox"
												class="checkbox"
												bind:group={permission.delete}
												aria-label="{device.name}: {m.users_delete()}"
												value={device.id}
											/>
											<input
												type="checkbox"
												class="checkbox"
												bind:group={permission.power}
												aria-label="{device.name}: {m.users_power()}"
												value={device.id}
											/>
										{/each}
									{/each}
									{#each Object.entries( { read: m.users_read(), update: m.users_update(), delete: m.users_delete(), power: m.users_power() } ) as [key, label] (key)}
										<button
											class={[
												'btn btn-sm btn-ghost h-auto min-h-8 max-w-full px-1 wrap-anywhere',
												key === 'read' && 'md:col-start-2'
											]}
											type="button"
											aria-label="{m.users_toggle()}: {label}"
											onclick={() => toggleAllPermissions(user, key)}
										>
											{m.users_toggle()}
										</button>
									{/each}
								</div>
							{/if}
						</div>
					</div>
					<div class="flex justify-between gap-3">
						<button
							class="btn btn-ghost text-error"
							type="button"
							onclick={() => deleteModal[index].showModal()}
						>
							{m.buttons_delete()}
						</button>
						<button class="btn btn-primary" type="submit">
							{m.buttons_save()}
						</button>
					</div>
				</div>
			</section>
		</form>
		<dialog class="modal" bind:this={deleteModal[index]}>
			<div class="modal-box">
				<h3 class="text-lg font-bold">{m.users_confirm_delete_title()}</h3>
				<p class="py-4">{m.users_confirm_delete_desc({ username: user.username })}</p>
				<div class="modal-action">
					<form method="dialog">
						<button class="btn">{m.buttons_cancel()}</button>
						<button class="btn btn-error" onclick={() => deleteUser(user)}>
							{m.buttons_delete()}
						</button>
					</form>
				</div>
			</div>
		</dialog>
	{/each}
	<section class="form-section split">
		<h2>{m.users_create_new_user()}</h2>
		<form
			onsubmit={(e) => {
				e.preventDefault();
				createUser();
			}}
		>
			<div class="grid max-w-md gap-4">
				<div class="w-full max-w-xs">
					<label class="label" for="username">
						<div>
							<span>{m.users_username()}</span>
							<span class="text-error">*</span>
						</div>
					</label>
					<input
						id="username"
						type="text"
						placeholder={m.users_username()}
						class="input w-full max-w-xs"
						required
						bind:value={newUser.username}
					/>
				</div>
				<div class="w-full max-w-xs">
					<label class="label" for="password">
						<div>
							<span>{m.users_password()}</span>
							<span class="text-error">*</span>
						</div>
					</label>
					<input
						id="password"
						type="password"
						placeholder={m.users_password()}
						class="input w-full max-w-xs"
						minlength="5"
						maxlength="72"
						required
						bind:value={newUser.password}
					/>
				</div>
				<div class="w-full max-w-xs">
					<label class="label" for="passwordConfirm">
						<div>
							<span>{m.users_password_confirm()}</span>
							<span class="text-error">*</span>
						</div>
					</label>
					<input
						id="passwordConfirm"
						type="password"
						placeholder={m.users_password_confirm()}
						class="input w-full max-w-xs"
						minlength="5"
						maxlength="72"
						required
						bind:value={newUser.passwordConfirm}
					/>
				</div>
			</div>
			<p class="my-3 text-xs opacity-70">* {m.users_required_field()}</p>
			<div>
				<button type="submit" class="btn btn-primary">
					{m.buttons_add()}
				</button>
			</div>
		</form>
	</section>
{/await}
