import { get, readable } from 'svelte/store';
import { pocketbase } from '$lib/stores/pocketbase';
import type { Device } from '$lib/types/device';

export const icons = ['🖥️', '💻', '🗄️', '💾', '🍓', '🎮', '📺', '📡', '🖨️', '🏠', '☁️', '⚡'];

export const now = readable(Date.now(), (set) => {
	set(Date.now());
	const interval = setInterval(() => set(Date.now()), 1000);
	return () => clearInterval(interval);
});

export function power(
	action: 'wake' | 'shutdown' | 'sleep' | 'reboot' | 'wakegroup' | 'shutdowngroup',
	id: string
) {
	return get(pocketbase).send<Device>(`/api/upsnap/${action}/${encodeURIComponent(id)}`, {
		method: 'GET',
		cache: 'no-store'
	});
}

export function webLink(link: string) {
	try {
		const url = new URL(link);
		if (url.protocol === 'http:' || url.protocol === 'https:') return url.href;
	} catch {
		// Native application shortcuts are not web launch targets.
	}
}
