export const api = {
	async getCalls(paramsStr: string) {
		const res = await fetch(`/api/calls?${paramsStr}`);
		if (!res.ok) throw new Error('Failed to fetch calls');
		return res.json();
	},

	async getSystemConfig() {
		const res = await fetch('/api/config');
		if (!res.ok) throw new Error('Failed to load config');
		return res.json();
	},

	async deleteCall(id: number, deleteFile: boolean) {
		const res = await fetch(`/api/calls/${id}?delete_file=${deleteFile}`, { method: 'DELETE' });
		if (!res.ok) {
			const errorData = await res.json().catch(() => ({}));
			throw new Error(errorData.error || 'Delete failed');
		}
		return res.json();
	},

	async saveComment(id: number, comment: string) {
		const res = await fetch(`/api/calls/${id}/comment`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ comment })
		});
		if (!res.ok) throw new Error('Failed to save comment');
		return res.json();
	},

	async getReportStats(paramsStr: string, grouping: string) {
		const res = await fetch(`/api/reports/stats?${paramsStr}&grouping=${grouping}`);
		if (!res.ok) throw new Error('Failed to load analytics');
		return res.json();
	},

	async getSystemVersion() {
		const res = await fetch('/api/system/version');
		if (!res.ok) throw new Error('Failed to load version');
		return res.json();
	},

	async getDbStats(globalDateLimitStr: string) {
		const url = globalDateLimitStr 
			? `/api/system/db-stats?global_date_from=${encodeURIComponent(globalDateLimitStr)}`
			: '/api/system/db-stats';
		const res = await fetch(url);
		if (!res.ok) throw new Error('Failed to load DB stats');
		return res.json();
	}
};
