import { browser } from '$app/environment';
import { addToast } from './toast.svelte.js';
import { t } from './i18n.svelte.js';
import { settings } from './settings.svelte.ts';
import type { CallRecord, CallSummary, SearchPreset } from '$lib/types';
import { api } from '$lib/api';

export class CallsStore {
	calls = $state<CallRecord[]>([]);
	loading = $state(true);
	error = $state<string | null>(null);
	
	activeAudioCall = $state<CallRecord | null>(null);
	globalAudioPlaying = $state(false);
	isAudioModalOpen = $state(false);
	showTranscript = $state(false);
	autoPlay = $state(false);
	
	sortBy = $state(browser ? localStorage.getItem('sortBy') || 'calldate' : 'calldate');
	sortDir = $state<'asc'|'desc'>(browser ? (localStorage.getItem('sortDir') as 'asc'|'desc') || 'desc' : 'desc');
	
	currentPage = $state(browser ? parseInt(localStorage.getItem('currentPage') || '1', 10) : 1);
	totalCalls = $state(0);
	
	callSummary = $state<CallSummary | null>(null);
	
	// Filter states
	filterSrc = $state(browser ? localStorage.getItem('filterSrc') || '' : '');
	filterDst = $state(browser ? localStorage.getItem('filterDst') || '' : '');
	filterSrcDstOp = $state<'and'|'or'>(browser ? (localStorage.getItem('filterSrcDstOp') as 'and'|'or') || 'and' : 'and');
	filterStatus = $state(browser ? localStorage.getItem('filterStatus') || '' : '');
	filterDateFrom = $state(browser ? localStorage.getItem('filterDateFrom') || '' : '');
	filterDateTo = $state(browser ? localStorage.getItem('filterDateTo') || '' : '');
	filterSearch = $state(browser ? localStorage.getItem('filterSearch') || '' : '');

	appliedFilters = $state({
		src: '',
		dst: '',
		status: '',
		dateFrom: '',
		dateTo: '',
		search: ''
	});

	// Presets
	activePresetId = $state<string | null>(null);

	// Snapshot of params used in the last loadCalls()
	appliedParamsStr = $state<string>('');
	hasActiveFilters = $state<boolean>(false);
	
	// Derived state
	get totalSummaryCalls() {
		return this.callSummary 
			? this.callSummary.answered_count + (this.callSummary.auto_answer_count || 0) + this.callSummary.no_answer_count + this.callSummary.busy_count + this.callSummary.failed_count 
			: 0;
	}

	get asrPercentage() {
		return this.totalSummaryCalls > 0 && this.callSummary 
			? Math.round((this.callSummary.answered_count / this.totalSummaryCalls) * 100) 
			: 0;
	}

	get acdSeconds() {
		return this.callSummary && this.callSummary.answered_count > 0 
			? Math.round(this.callSummary.total_talk_time / this.callSummary.answered_count) 
			: 0;
	}
	
	constructor() {
	}

	loadPresets() {
		// Presets are now loaded inside settings store automatically
	}

	buildParams(): string {
		const params = new URLSearchParams();
		if (this.filterSrc) params.append('src', this.filterSrc);
		if (this.filterDst) params.append('dst', this.filterDst);
		if (this.filterSrc && this.filterDst) params.append('src_dst_op', this.filterSrcDstOp);
		if (this.filterStatus) params.append('disposition', this.filterStatus);
		if (this.filterDateFrom) params.append('date_from', this.filterDateFrom);
		if (this.filterDateTo) params.append('date_to', this.filterDateTo);
		if (this.filterSearch) params.append('search', this.filterSearch);
		
		if (settings.hideDuplicates) params.append('hide_duplicates', 'true');
		if (settings.groupCallsByLinkedId) params.append('group_by_linkedid', 'true');
		
		if (settings.globalDateLimitEnabled && settings.globalDateLimitDate) {
			params.append('global_date_from', settings.globalDateLimitDate);
		}
		
		if (settings.convertTimezone) {
			params.append('tz', Intl.DateTimeFormat().resolvedOptions().timeZone);
		}
		
		if (settings.enableSTT) {
			params.append('stt_enabled', 'true');
			if (settings.sttColumnName) {
				params.append('stt_column', settings.sttColumnName);
			}
		}
		
		params.append('limit', settings.itemsPerPage.toString());
		params.append('page', this.currentPage.toString());
		params.append('sort_by', this.sortBy);
		params.append('sort_dir', this.sortDir);
		return params.toString();
	}
	
	loadCalls = async () => {
		this.loading = true;
		this.error = null;
		try {
			if (browser) {
				localStorage.setItem('filterSrc', this.filterSrc);
				localStorage.setItem('filterDst', this.filterDst);
				localStorage.setItem('filterSrcDstOp', this.filterSrcDstOp);
				localStorage.setItem('filterStatus', this.filterStatus);
				localStorage.setItem('filterDateFrom', this.filterDateFrom);
				localStorage.setItem('filterDateTo', this.filterDateTo);
				localStorage.setItem('filterSearch', this.filterSearch);
				localStorage.setItem('currentPage', this.currentPage.toString());
			}

			const paramsStr = this.buildParams();
			this.appliedParamsStr = paramsStr;
			this.hasActiveFilters = !!(this.filterSrc || this.filterDst || this.filterStatus || this.filterDateFrom || this.filterDateTo || this.filterSearch);

			this.appliedFilters = {
				src: this.filterSrc,
				dst: this.filterDst,
				status: this.filterStatus,
				dateFrom: this.filterDateFrom,
				dateTo: this.filterDateTo,
				search: this.filterSearch
			};

			// Check if active preset still matches current filters
			if (this.activePresetId) {
				const activePreset = settings.searchPresets.find((p: SearchPreset) => p.id === this.activePresetId);
				if (activePreset) {
					const matches = (
						this.filterSrc === activePreset.src &&
						this.filterDst === activePreset.dst &&
						this.filterSrcDstOp === (activePreset.srcDstOp === 'or' ? 'or' : 'and') &&
						this.filterStatus === activePreset.disposition &&
						this.filterSearch === activePreset.search
					);
					if (!matches) {
						this.activePresetId = null;
					}
				} else {
					this.activePresetId = null;
				}
			}
			
			const data = await api.getCalls(paramsStr);
			
			this.calls = data.data || [];
			this.totalCalls = data.total || 0;
			this.callSummary = data.summary || null;
			
			if (this.calls.length === 0 && this.currentPage > 1) {
				this.currentPage = 1;
				this.loadCalls();
			}
		} catch (err: any) {
			console.error(err);
			this.error = err.message;
		} finally {
			this.loading = false;
		}
	}

	handlePlayAudio = async (call: CallRecord, withTranscript: boolean = false) => {
		if (this.activeAudioCall?.id === call.id) {
			if (withTranscript) {
				if (this.showTranscript) {
					this.activeAudioCall = null;
					this.showTranscript = false;
					this.globalAudioPlaying = false;
				} else {
					this.showTranscript = true;
				}
			} else {
				this.globalAudioPlaying = !this.globalAudioPlaying;
			}
			return;
		}

		this.showTranscript = withTranscript;
		this.activeAudioCall = call;
		this.autoPlay = !withTranscript;
		this.globalAudioPlaying = !withTranscript;
	}

	handleSort = (column: string) => {
		if (this.sortBy === column) {
			this.sortDir = this.sortDir === 'asc' ? 'desc' : 'asc';
		} else {
			this.sortBy = column;
			this.sortDir = 'desc';
		}
		
		if (browser) {
			localStorage.setItem('sortBy', this.sortBy);
			localStorage.setItem('sortDir', this.sortDir);
		}
		
		this.currentPage = 1;
		this.loadCalls();
	}
	
	applyPreset = (p: SearchPreset) => {
		this.filterSrc = p.src;
		this.filterDst = p.dst;
		this.filterSrcDstOp = (p.srcDstOp === 'or' ? 'or' : 'and');
		this.filterStatus = p.disposition;
		this.filterSearch = p.search;
		this.activePresetId = p.id;
		this.currentPage = 1;
		this.loadCalls();
	}

	prevPage = () => {
		if (this.currentPage > 1) {
			this.currentPage -= 1;
			this.loadCalls();
		}
	}

	nextPage = () => {
		if (this.currentPage * settings.itemsPerPage < this.totalCalls) {
			this.currentPage += 1;
			this.loadCalls();
		}
	};
}

export const store = new CallsStore();
