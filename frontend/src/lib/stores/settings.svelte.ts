import { browser } from '$app/environment';
import type { PreferenceLocale } from './i18n.svelte';

class SettingsStore {
	#theme = $state(browser ? (localStorage.getItem('theme') || 'system') : 'system');
	get theme() { return this.#theme; }
	set theme(v) { this.#theme = v; if (browser) localStorage.setItem('theme', v); }

	#languagePref = $state<PreferenceLocale>(browser ? ((localStorage.getItem('languagePref') as PreferenceLocale) || 'system') : 'system');
	get languagePref() { return this.#languagePref; }
	set languagePref(v: PreferenceLocale) { this.#languagePref = v; if (browser) localStorage.setItem('languagePref', v); }

	#dateFormat = $state(browser ? (localStorage.getItem('dateFormat') || 'DD.MM.YYYY') : 'DD.MM.YYYY');
	get dateFormat() { return this.#dateFormat; }
	set dateFormat(v) { this.#dateFormat = v; if (browser) localStorage.setItem('dateFormat', v); }

	#convertTimezone = $state(browser ? (localStorage.getItem('convertTimezone') !== 'false') : true);
	get convertTimezone() { return this.#convertTimezone; }
	set convertTimezone(v: boolean) { this.#convertTimezone = v; if (browser) localStorage.setItem('convertTimezone', v ? 'true' : 'false'); }

	#showTechDetails = $state(browser ? (localStorage.getItem('showTechDetails') === 'true') : false);
	get showTechDetails() { return this.#showTechDetails; }
	set showTechDetails(v: boolean) { this.#showTechDetails = v; if (browser) localStorage.setItem('showTechDetails', v ? 'true' : 'false'); }

	#activeTab = $state(browser ? (localStorage.getItem('activeTab') || 'records') : 'records');
	get activeTab() { return this.#activeTab; }
	set activeTab(v) { this.#activeTab = v; if (browser) localStorage.setItem('activeTab', v); }

	#audioVolume = $state(browser ? parseFloat(localStorage.getItem('audioVolume') || '1') : 1);
	get audioVolume() { return this.#audioVolume; }
	set audioVolume(v: number) { this.#audioVolume = v; if (browser) localStorage.setItem('audioVolume', v.toString()); }

	#hideDuplicates = $state(browser ? (localStorage.getItem('hideDuplicates') !== 'false') : true);
	get hideDuplicates() { return this.#hideDuplicates; }
	set hideDuplicates(v: boolean) { this.#hideDuplicates = v; if (browser) localStorage.setItem('hideDuplicates', v ? 'true' : 'false'); }

	#globalDateLimitEnabled = $state(browser ? (localStorage.getItem('globalDateLimitEnabled') === 'true') : false);
	get globalDateLimitEnabled() { return this.#globalDateLimitEnabled; }
	set globalDateLimitEnabled(v: boolean) { this.#globalDateLimitEnabled = v; if (browser) localStorage.setItem('globalDateLimitEnabled', v ? 'true' : 'false'); }

	#globalDateLimitDate = $state(browser ? (localStorage.getItem('globalDateLimitDate') || '') : '');
	get globalDateLimitDate() { return this.#globalDateLimitDate; }
	set globalDateLimitDate(v: string) { this.#globalDateLimitDate = v; if (browser) localStorage.setItem('globalDateLimitDate', v); }

	#analyticsLayoutMode = $state<'grid'|'column'>(browser ? ((localStorage.getItem('analytics_layoutMode') as 'grid'|'column') || 'grid') : 'grid');
	get analyticsLayoutMode() { return this.#analyticsLayoutMode; }
	set analyticsLayoutMode(v: 'grid'|'column') { this.#analyticsLayoutMode = v; if (browser) localStorage.setItem('analytics_layoutMode', v); }

	#analyticsGrouping = $state(browser ? (localStorage.getItem('analytics_grouping') || '') : '');
	get analyticsGrouping() { return this.#analyticsGrouping; }
	set analyticsGrouping(v: string) { this.#analyticsGrouping = v; if (browser) localStorage.setItem('analytics_grouping', v); }

	#itemsPerPage = $state(browser ? parseInt(localStorage.getItem('itemsPerPage') || '100', 10) : 100);
	get itemsPerPage() { return this.#itemsPerPage; }
	set itemsPerPage(v: number) { this.#itemsPerPage = v; if (browser) localStorage.setItem('itemsPerPage', v.toString()); }

	#searchPresets = $state<any[]>(browser ? JSON.parse(localStorage.getItem('searchPresets') || '[]') : []);
	get searchPresets() { return this.#searchPresets; }
	set searchPresets(v: any[]) { this.#searchPresets = v; if (browser) localStorage.setItem('searchPresets', JSON.stringify(v)); }

	#groupCallsByLinkedId = $state(browser ? (localStorage.getItem('groupCallsByLinkedId') !== 'false') : true);
	get groupCallsByLinkedId() { return this.#groupCallsByLinkedId; }
	set groupCallsByLinkedId(v: boolean) { this.#groupCallsByLinkedId = v; if (browser) localStorage.setItem('groupCallsByLinkedId', v ? 'true' : 'false'); }

	#enableSTT = $state(browser ? (localStorage.getItem('enableSTT') === 'true') : false);
	get enableSTT() { return this.#enableSTT; }
	set enableSTT(v: boolean) { this.#enableSTT = v; if (browser) localStorage.setItem('enableSTT', v ? 'true' : 'false'); }

	#sttColumnName = $state(browser ? (localStorage.getItem('sttColumnName') || 'transcript') : 'transcript');
	get sttColumnName() { return this.#sttColumnName; }
	set sttColumnName(v: string) { this.#sttColumnName = v; if (browser) localStorage.setItem('sttColumnName', v); }

}

export const settings = new SettingsStore();
