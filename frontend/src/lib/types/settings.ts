import type { RecordModel } from 'pocketbase';

export type SettingsPublic = RecordModel & {
	collectionId: string;
	favicon: string;
	setup_completed: boolean;
	website_title: string;
	uptime_enabled: boolean;
	uptime_range: number;
	uptime_interval: number;
};

export type SettingsPrivate = RecordModel & {
	interval: string;
	lazy_ping: boolean;
	scan_range: string;
	track_ip_interval: string;
};
