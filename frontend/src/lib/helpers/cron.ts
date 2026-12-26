import { m } from '$lib/paraglide/messages';
import { dateFnsLocale } from '$lib/stores/locale';
import { backendUrl } from '$lib/stores/pocketbase';
import { CronExpressionParser } from 'cron-parser';
import { formatDate, type Locale } from 'date-fns';
import { get } from 'svelte/store';

export function cronSyntax() {
	return `* * * * * *
| | | | | |
| | | | | ${m.cron_weekday()} (0–6)
| | | | ${m.cron_month()} (1–12)
| | | ${m.cron_day()} (1–31)
| | ${m.cron_hour()} (0–23)
| ${m.cron_minute()} (0–59)
${m.cron_second()} (0–59)`;
}

export function nextRun(expression: string, currentDate = Date.now()) {
	try {
		return CronExpressionParser.parse(expression, { currentDate }).next().toDate();
	} catch {
		return undefined;
	}
}

export function nextCronDate(expression: string) {
	const date = nextRun(expression);
	return date
		? formatDate(date, 'PPpp', { locale: get(dateFnsLocale) as unknown as Locale })
		: m.settings_invalid_cron();
}

export function parseCron(expression: string): Promise<boolean> {
	return fetch(backendUrl + 'api/upsnap/validate-cron', {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json'
		},
		body: JSON.stringify({
			cron: expression
		})
	})
		.then((response) => {
			return response.ok;
		})
		.catch(() => {
			return false;
		});
}
