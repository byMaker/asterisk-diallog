import { t } from '$lib/stores/i18n.svelte';

export function parseDateTime(dateString: string, dateFormat: string, convertTimezone: boolean) {
	let ds = dateString;
	if (!ds) return { date: '', time: '' };
	
	if (!convertTimezone) {
		const plusIdx = ds.indexOf('+');
		const zIdx = ds.indexOf('Z');
		if (plusIdx !== -1) {
			ds = ds.substring(0, plusIdx);
		} else if (zIdx !== -1) {
			ds = ds.substring(0, zIdx);
		}
	}
	
	const d = new Date(ds);
	if (isNaN(d.getTime())) return { date: '', time: '' };

	const pad = (n: number) => n.toString().padStart(2, '0');
	const year = d.getFullYear();
	
	const hours = pad(d.getHours());
	const minutes = pad(d.getMinutes());
	const seconds = pad(d.getSeconds());
	
	let datePart = '';
	if (dateFormat === 'DD.MM.YYYY') {
		datePart = `${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${year}`;
	} else if (dateFormat === 'DD.MM.YY') {
		datePart = `${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${year.toString().slice(2)}`;
	} else if (dateFormat === 'MM/DD/YYYY') {
		datePart = `${pad(d.getMonth() + 1)}/${pad(d.getDate())}/${year}`;
	} else {
		datePart = `${year}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
	}
	
	return { date: datePart, time: `${hours}:${minutes}:${seconds}` };
}

export function formatDateTime(ds: string, dateFormat: string, convertTimezone: boolean) {
	return parseDateTime(ds, dateFormat, convertTimezone);
}

export function formatTime(seconds: number) {
	if (seconds == null || isNaN(seconds)) return '-';
	if (seconds === 0) return `0${t('timeSec')}`;
	const h = Math.floor(seconds / 3600);
	const m = Math.floor((seconds % 3600) / 60);
	const s = seconds % 60;
	
	let res = [];
	if (h > 0) res.push(`${h}${t('timeHour')}`);
	if (m > 0 || h > 0) res.push(`${m}${t('timeMin')}`);
	res.push(`${s}${t('timeSec')}`);
	return res.join(' ');
}

export function formatChannel(channel: string) {
	if (!channel) return '-';
	const parts = channel.split('-');
	return parts[0];
}

export function formatCallerId(clid: string, src: string) {
	if (!clid) return '';
	let match = clid.match(/^"(.*?)"/);
	if (match && match[1] && match[1] !== src) {
		return match[1];
	}
	return '';
}
