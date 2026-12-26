import { getLocale } from '$lib/paraglide/runtime';

export function duration(seconds: number, unitDisplay: 'long' | 'narrow' = 'long') {
	const [size, unit] =
		seconds % 86400 === 0
			? [86400, 'day']
			: seconds % 3600 === 0
				? [3600, 'hour']
				: seconds % 60 === 0
					? [60, 'minute']
					: [1, 'second'];
	return new Intl.NumberFormat(getLocale(), { style: 'unit', unit, unitDisplay }).format(
		seconds / size
	);
}
