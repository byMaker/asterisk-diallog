import { addToast } from './stores/toast.svelte.js';
import { t } from './stores/i18n.svelte.js';

export const BASE_URL = '';

export class ApiError extends Error {
	constructor(message: string) {
		super(message);
		this.name = 'ApiError';
	}
}

async function handleResponse(res: Response) {
	if (!res.ok) {
		let msg = `HTTP error: ${res.status}`;
		try {
			const data = await res.json();
			msg = data.error || data.warning_code || msg;
		} catch (e) {
			// ignore json parse errors for non-json responses
		}
		
		const translatedMsg = (t as any)(msg) || msg;
		addToast(translatedMsg, 'error');
		throw new ApiError(translatedMsg);
	}
	return res.json();
}

export const api = {
	async getCalls(paramsStr: string) {
		const res = await fetch(`${BASE_URL}/api/calls?${paramsStr}`);
		return handleResponse(res);
	},

	async getCallLegs(linkedid: string, sttEnabled: boolean = false) {
		const query = sttEnabled ? '?stt_enabled=true' : '';
		const res = await fetch(`${BASE_URL}/api/calls/legs/${encodeURIComponent(linkedid)}${query}`);
		return handleResponse(res);
	},

	async getSystemConfig() {
		const res = await fetch(`${BASE_URL}/api/config`);
		return handleResponse(res);
	},

	async deleteCall(id: number, deleteFile: boolean) {
		const res = await fetch(`${BASE_URL}/api/calls/${id}?delete_file=${deleteFile}`, { method: 'DELETE' });
		return handleResponse(res);
	},

	async saveComment(id: number, comment: string) {
		const res = await fetch(`${BASE_URL}/api/calls/${id}/comment`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ comment })
		});
		return handleResponse(res);
	},

	async getReportStats(paramsStr: string, grouping: string) {
		const res = await fetch(`${BASE_URL}/api/reports/stats?${paramsStr}&grouping=${grouping}`);
		return handleResponse(res);
	},

	async getSystemVersion() {
		const res = await fetch(`${BASE_URL}/api/system/version`);
		return handleResponse(res);
	},

	async getDbStats(globalDateLimitStr: string) {
		const url = globalDateLimitStr 
			? `${BASE_URL}/api/system/db-stats?global_date_from=${encodeURIComponent(globalDateLimitStr)}`
			: `${BASE_URL}/api/system/db-stats`;
		const res = await fetch(url);
		return handleResponse(res);
	}
};
