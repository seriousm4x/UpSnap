<script lang="ts">
	import { getLocale } from '$lib/paraglide/runtime';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { nextRun } from '$lib/helpers/cron';
	import { m } from '$lib/paraglide/messages';
	import { dateFnsLocale } from '$lib/stores/locale';
	import { permission, pocketbase } from '$lib/stores/pocketbase';
	import { power, now } from '$lib/helpers/devices';
	import type { Device, Port, PowerTimer } from '$lib/types/device';
	import {
		faBed,
		faLock,
		faPen,
		faClock,
		faStar,
		faRotateLeft
	} from '@fortawesome/free-solid-svg-icons';
	import { formatDate, formatDistance, parseISO } from 'date-fns';
	import Fa from 'svelte-fa';
	import toast from 'svelte-french-toast';
	import DeviceCardNic from './DeviceCardNic.svelte';
	import UptimeHistory from './UptimeHistory.svelte';
	import { settingsPub } from '$lib/stores/settings';

	let {
		device,
		compact,
		favorite,
		onfavorite,
		timer,
		ontimer,
		onlaunch,
		selecting,
		saving,
		selected,
		onselect
	}: {
		device: Device;
		compact: boolean;
		favorite: boolean;
		onfavorite: () => void;
		timer?: PowerTimer;
		ontimer: () => void;
		onlaunch: (port: Port) => void;
		selecting: boolean;
		saving: boolean;
		selected: boolean;
		onselect: () => void;
	} = $props();
	let modalReboot: HTMLDialogElement;
	let scheduleDialog = $state<HTMLDialogElement>();
	const minute = $derived(Math.floor($now / 60000));
	const schedules = $derived(
		[
			{
				enabled: device.wake_cron_enabled,
				expression: device.wake_cron,
				label: m.device_wake(),
				wake: true
			},
			{
				enabled: device.shutdown_cron_enabled,
				expression: device.shutdown_cron,
				label: m.device_shutdown(),
				wake: false
			}
		]
			.filter((item) => item.enabled)
			.map((item) => {
				const date = nextRun(
					item.expression,
					item.expression.trim().split(/\s+/).length === 6 ? $now : minute * 60000
				);
				return {
					label: item.label,
					wake: item.wake,
					time: date ? formatDate(date, 'HH:mm') : '—',
					full: date
						? formatDate(date, 'PPpp', { locale: $dateFnsLocale })
						: m.settings_invalid_cron()
				};
			})
	);
	let moreButtons = $derived([
		{
			text: m.device_timer(),
			icon: faClock,
			onClick: ontimer,
			requires: $pocketbase.authStore.isSuperuser
		},
		{
			text: m.device_card_btn_more_sleep(),
			icon: faBed,
			onClick: () => sleep(),
			requires:
				($pocketbase.authStore.isSuperuser || $permission.power?.includes(device.id)) &&
				device.sol_enabled,
			disabled: device.status !== 'online'
		},
		{
			text: m.device_card_btn_more_reboot(),
			icon: faRotateLeft,
			onClick: () => askRebootConfirmation(),
			requires:
				($pocketbase.authStore.isSuperuser || $permission.power?.includes(device.id)) &&
				device.shutdown_cmd !== '',
			disabled: device.status !== 'online'
		},
		{
			text: m.device_card_btn_more_edit(),
			icon: faPen,
			onClick: () => goto(resolve(`/device?id=${device.id}`)),
			requires: $pocketbase.authStore.isSuperuser || $permission.update?.includes(device.id)
		}
	]);

	function sleep() {
		power('sleep', device.id).catch((err) => {
			toast.error(err.message);
		});
	}

	function reboot() {
		power('reboot', device.id).catch((err) => {
			toast.error(err.message);
		});
	}

	function askRebootConfirmation() {
		if (device.shutdown_confirm) {
			modalReboot.showModal();
		} else {
			reboot();
		}
	}
</script>

<article class={['rack-unit', selecting && selected && 'is-selected']}>
	<div class="machine flex min-w-0 items-center gap-1 md:gap-2">
		{#if selecting}
			<input
				type="checkbox"
				class="checkbox checkbox-primary"
				checked={selected}
				disabled={saving}
				aria-label={device.name}
				onchange={onselect}
			/>
		{/if}
		{#if device.icon}
			<span class="text-base md:text-xl" aria-hidden="true">{device.icon}</span>
		{/if}
		<div class="min-w-0">
			{#if device.link !== ''}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={device.link} target="_blank" class="min-w-0 wrap-anywhere">
					<h3 class="link font-semibold underline-offset-4">{device.name}</h3>
				</a>
			{:else}
				<h3 class="font-semibold wrap-anywhere">{device.name}</h3>
			{/if}
			{#if device.description && !compact}
				<p class="text-xs wrap-anywhere opacity-65">{device.description}</p>
			{/if}
		</div>
		<button
			class={[
				'btn btn-sm btn-square btn-ghost shrink-0',
				favorite ? 'text-warning' : 'opacity-40 hover:opacity-100'
			]}
			aria-pressed={favorite}
			aria-label={m.dashboard_favorite({ name: device.name })}
			onclick={onfavorite}
		>
			<Fa icon={faStar} />
		</button>
		{#if schedules.length}
			<button
				class="btn btn-ghost btn-sm md:tooltip md:tooltip-start md:focus-visible:tooltip-open text-base-content/75 shrink-0 px-1 font-mono font-normal"
				aria-label="{m.console_schedules()}: {device.name}"
				aria-haspopup="dialog"
				data-tip={schedules.map((s) => `${s.label}: ${s.full}`).join(' · ')}
				onclick={() => scheduleDialog?.showModal()}
			>
				<span class="flex items-center gap-1 whitespace-nowrap xl:gap-3" aria-hidden="true">
					{#each schedules as schedule (schedule.wake)}
						<span class="flex items-center gap-1">
							<svg
								class="size-4"
								viewBox="0 0 20 20"
								fill="none"
								stroke="currentColor"
								stroke-width="1.7"
								stroke-linecap="round"
								stroke-linejoin="round"
							>
								<path d="M17 8a7.5 7.5 0 1 0-5.5 9.3M10 5.5V10l2 1.5" />
								<path d={schedule.wake ? 'M16 18v-7m-3 3 3-3 3 3' : 'M16 11v7m-3-3 3 3 3-3'} />
							</svg>
							<span class="hidden xl:inline">{schedule.time}</span>
						</span>
					{/each}
				</span>
			</button>
		{/if}
		{#if !compact && device.password}
			<span class="tooltip text-xs opacity-70" data-tip={m.device_card_tooltip_wake_password()}>
				<Fa icon={faLock} /><span class="sr-only">{m.device_card_tooltip_wake_password()}</span>
			</span>
		{/if}
	</div>
	<DeviceCardNic {device} {compact} {onlaunch} {selecting} {statusDetail} />
	{#snippet statusDetail()}
		{#if timer}
			<button
				class="btn btn-xs btn-soft btn-primary max-w-full min-w-0 px-1"
				title="{m.device_timer()}: {new Date(timer.due).toLocaleString(getLocale())}"
				onclick={ontimer}
			>
				<Fa icon={faClock} /><span class="truncate">
					{m.device_timer_due({
						action: timer.action === 'wake' ? m.device_wake() : m.device_shutdown(),
						time: new Date(timer.due).toLocaleTimeString(getLocale(), {
							hour: '2-digit',
							minute: '2-digit'
						})
					})}
				</span>
			</button>
		{:else}
			<span
				class="tooltip max-md:tooltip-end max-w-full min-w-0 text-xs opacity-65 before:max-w-[min(16rem,60vw)]"
				data-tip="{m.device_card_tooltip_last_status_change()}: {device.updated}"
			>
				<span class="block truncate">
					{formatDistance(parseISO(device.updated), $now, {
						includeSeconds: true,
						addSuffix: true,
						locale: $dateFnsLocale
					})}
				</span>
			</span>
		{/if}
	{/snippet}
	<div class="machine-tools flex justify-end md:gap-1">
		{#if !selecting}
			{#each moreButtons as btn, i (i)}
				{#if btn.requires}
					<div class="tooltip tooltip-end" data-tip={btn.text}>
						<button
							class="btn btn-sm btn-square btn-ghost text-base-content/75"
							disabled={btn.disabled}
							aria-label={btn.text}
							onclick={btn.onClick}
						>
							<Fa icon={btn.icon} />
						</button>
					</div>
				{/if}
			{/each}
		{/if}
	</div>
	{#if !compact && $settingsPub?.uptime_enabled && device.uptime}
		{#key device.uptime.samples.length}
			<UptimeHistory history={device.uptime} name={device.name} />
		{/key}
	{/if}
</article>

{#if schedules.length}
	<dialog
		class="modal"
		bind:this={scheduleDialog}
		aria-label="{m.console_schedules()}: {device.name}"
	>
		<div class="modal-box max-w-md">
			<h3 class="console-label">{m.console_schedules()}</h3>
			<p class="mb-4 text-lg font-semibold wrap-anywhere">{device.name}</p>
			<dl>
				{#each schedules as schedule (schedule.wake)}
					<div
						class="border-base-content/15 flex flex-wrap justify-between gap-2 border-t py-3 text-sm"
					>
						<dt>{schedule.label}</dt>
						<dd class="font-mono">{schedule.full}</dd>
					</div>
				{/each}
			</dl>
			<form method="dialog" class="modal-action">
				<button class="btn btn-sm">{m.buttons_close()}</button>
			</form>
		</div>
		<form method="dialog" class="modal-backdrop"><button>{m.buttons_close()}</button></form>
	</dialog>
{/if}

<dialog class="modal" bind:this={modalReboot}>
	<div class="modal-box">
		<h3 class="text-lg font-bold">
			{m.device_reboot_confirm({ device: device.name })}
		</h3>
		<div class="modal-action">
			<form method="dialog">
				<button class="btn">{m.buttons_cancel()}</button>
				<button class="btn btn-success" onclick={reboot}>{m.buttons_confirm()}</button>
			</form>
		</div>
	</div>
</dialog>
