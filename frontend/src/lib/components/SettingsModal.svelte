<script module lang="ts">
	export type SearchPreset = {
		id: string;
		name: string;
		src: string;
		dst: string;
		srcDstOp?: 'and' | 'or';
		disposition: string;
		search: string;
	};
</script>
<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import Modal from './Modal.svelte';
	import Select from './Select.svelte';
	import { tooltip } from '$lib/actions/tooltip';
	import { browser } from '$app/environment';
	import { addToast } from '../stores/toast.svelte.ts';
	import ClearableInput from './ClearableInput.svelte';
	import { t, getLanguagePreference, setLanguagePreference, type PreferenceLocale } from '../stores/i18n.svelte.ts';
	import LicenseText from './LicenseText.svelte';
	import logo from '$lib/assets/logo.svg';
	import DateTimePicker from './DateTimePicker.svelte';
	import { onMount, untrack } from 'svelte';
	import { settings } from '../stores/settings.svelte.ts';
	import { api } from '$lib/api';

	let { isOpen = $bindable(false), dateFormat = $bindable(), convertTimezone = $bindable(true), showTechDetails = $bindable(false), onsave, onclose, presetTemplate = null, startTab = 'general' } = $props<{
		isOpen: boolean;
		dateFormat: string;
		convertTimezone: boolean;
		showTechDetails: boolean;
		onsave: () => void;
		onclose?: () => void;
		presetTemplate?: Partial<SearchPreset> | null;
		startTab?: 'general' | 'presets' | 'dbStats' | 'about' | 'aggregation';
	}>();

	let activeTab = $state<'general' | 'presets' | 'dbStats' | 'about' | 'aggregation'>('general');
	let isLicenseModalOpen = $state(false);
	let appVersion = $state('');
	let serverTimezone = $state('UTC');

	let dbStatsData = $state<any>(null);
	let dbStatsLoading = $state(false);

	onMount(() => {
		api.getSystemVersion()
			.then(data => {
				if (data.version) appVersion = `v${data.version}`;
				if (data.timezone) serverTimezone = data.timezone;
			})
			.catch(err => console.error('Failed to fetch version:', err));
	});

	let editingPreset = $state<SearchPreset | null>(null);
	let newPresetName = $state('');
	let newPresetSrc = $state('');
	let newPresetDst = $state('');
	let newPresetDisp = $state('');
	let newPresetSearch = $state('');
	let newPresetSrcDstOp = $state<'and'|'or'>('and');

	let presetError = $derived.by(() => {
		if (!editingPreset && settings.searchPresets.length >= 10) {
			return 'Maximum 10 presets limit reached';
		}
		const name = newPresetName.trim().toLowerCase();
		if (name) {
			const exists = settings.searchPresets.some(p => p.name.toLowerCase() === name && p.id !== editingPreset?.id);
			if (exists) return 'Preset with this name already exists';
		}
		return null;
	});

	$effect(() => {
		if (isOpen) {

			if (presetTemplate) {
				activeTab = 'presets';
				editingPreset = null;
				newPresetName = '';
				newPresetSrc = presetTemplate.src;
				newPresetDst = presetTemplate.dst;
				newPresetDisp = presetTemplate.disposition;
				newPresetSearch = presetTemplate.search;
				newPresetSrcDstOp = presetTemplate.srcDstOp || 'and';
			} else {
				activeTab = startTab;
				if (startTab === 'dbStats') {
					loadDBStats();
				}
			}
		} else {
			// reset forms when closed
			editingPreset = null;
			newPresetName = '';
			newPresetSrc = '';
			newPresetDst = '';
			newPresetDisp = '';
			newPresetSearch = '';
			newPresetSrcDstOp = 'and';
		}
	});

	function applyTheme(theme: string, event: MouseEvent) {
		if (settings.theme === theme) return;
		settings.theme = theme;
		
		const toggle = () => {
			if (theme === 'system') {
				localStorage.removeItem('theme');
				if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
					document.documentElement.classList.add('dark');
				} else {
					document.documentElement.classList.remove('dark');
				}
			} else {
				if (theme === 'dark') {
					document.documentElement.classList.add('dark');
				} else {
					document.documentElement.classList.remove('dark');
				}
			}
		};

		// @ts-ignore
		if (!document.startViewTransition || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			toggle();
			return;
		}

		document.documentElement.classList.add('theme-transitioning');
		// @ts-ignore
		const transition = document.startViewTransition(() => toggle());
		transition.finished.finally(() => {
			document.documentElement.classList.remove('theme-transitioning');
		});
	}

	let wasOpen = false;
	$effect(() => {
		if (wasOpen && !isOpen) {
			onsave();
		}
		wasOpen = isOpen;
	});

	async function loadDBStats(force = false) {
		if (dbStatsData && !force) return;
		dbStatsLoading = true;
		try {
			const globalLimit = (settings.globalDateLimitEnabled && settings.globalDateLimitDate) 
				? settings.globalDateLimitDate : '';
			dbStatsData = await api.getDbStats(globalLimit);
		} catch (e) {
			console.error("Failed to load db stats", e);
		} finally {
			dbStatsLoading = false;
		}
	}
	
	$effect(() => {
		if (activeTab === 'dbStats') {
			settings.globalDateLimitEnabled;
			settings.globalDateLimitDate;
			untrack(() => loadDBStats(true));
		}
	});
	
	function formatDuration(seconds: number) {
		if (!seconds) return '0';
		const years = Math.floor(seconds / (86400 * 365));
		const days = Math.floor((seconds % (86400 * 365)) / 86400);
		const hours = Math.floor((seconds % 86400) / 3600);
		
		let parts = [];
		if (years > 0) parts.push(`${years}${t('timeYear')}`);
		if (days > 0) parts.push(`${days}${t('timeDay')}`);
		if (hours > 0) parts.push(`${hours}${t('timeHour')}`);
		if (parts.length === 0) {
			const mins = Math.floor(seconds / 60);
			return mins > 0 ? `${mins}${t('timeMin')}` : `${seconds}${t('timeSec')}`;
		}
		return parts.join(' ');
	}
	
	function formatSimpleDate(d: string) {
		if (!d) return 'N/A';
		const date = new Date(d);
		if (isNaN(date.getTime())) return 'N/A';
		const day = date.getDate().toString().padStart(2, '0');
		const month = (date.getMonth() + 1).toString().padStart(2, '0');
		const year = date.getFullYear();
		if (dateFormat === 'DD.MM.YYYY') {
			return `${day}.${month}.${year}`;
		}
		return `${year}-${month}-${day}`;
	}

	function applyLanguage(lang: PreferenceLocale) {
		settings.languagePref = lang;
		setLanguagePreference(lang);
	}

	function addPreset() {
		if (!newPresetName.trim()) {
			addToast(t('presetReq'), 'error');
			return;
		}
		if (presetError) return;

		if (editingPreset) {
			const idx = settings.searchPresets.findIndex(p => p.id === editingPreset!.id);
			if (idx >= 0) {
				settings.searchPresets[idx] = {
					id: editingPreset.id,
					name: newPresetName.trim(),
					src: newPresetSrc,
					dst: newPresetDst,
					disposition: newPresetDisp,
					search: newPresetSearch,
					srcDstOp: newPresetSrcDstOp
				};
			}
			editingPreset = null;
			addToast(t('presetUpdated'), 'success');
		} else {
			settings.searchPresets = [...settings.searchPresets, {
				id: Math.random().toString(36).substring(2),
				name: newPresetName.trim(),
				src: newPresetSrc,
				dst: newPresetDst,
				disposition: newPresetDisp,
				search: newPresetSearch,
				srcDstOp: newPresetSrcDstOp
			}];
			addToast(t('presetCreated'), 'success');
		}
		newPresetName = '';
		newPresetSrc = '';
		newPresetDst = '';
		newPresetDisp = '';
		newPresetSearch = '';
	}

	function editPreset(p: SearchPreset) {
		editingPreset = p;
		newPresetName = p.name;
		newPresetSrc = p.src;
		newPresetDst = p.dst;
		newPresetDisp = p.disposition;
		newPresetSearch = p.search;
		newPresetSrcDstOp = p.srcDstOp || 'and';
	}

	function removePreset(id: string) {
		settings.searchPresets = settings.searchPresets.filter(p => p.id !== id);
	}
</script>

<Modal bind:isOpen title={t('settings')} maxWidth="max-w-4xl">
	<div class="flex items-start gap-4 mb-4">
		<div class="w-12 h-12 rounded-full bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0 shadow-inner">
			<Icon name="icon_22" class="w-6 h-6 text-slate-600 dark:text-slate-400" />
		</div>
		<div class="flex-1 min-w-0 pt-1">
			<p class="text-slate-700 dark:text-slate-200 font-medium mb-1">
				{t('preferences')}
			</p>
			<p class="text-sm text-slate-500 dark:text-slate-400">
				{t('settingsDesc')}
			</p>
		</div>
	</div>

	<!-- Tabs -->
	<div class="flex overflow-x-auto whitespace-nowrap border-b border-slate-200 dark:border-slate-700 mb-5" style="scrollbar-width: none; -ms-overflow-style: none;">
		<style>
			.flex::-webkit-scrollbar { display: none; }
		</style>
		<button 
			class="px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 {activeTab === 'general' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}"
			onclick={() => activeTab = 'general'}
		>
			{t('general')}
		</button>
		<button 
			class="px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 {activeTab === 'presets' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}"
			onclick={() => activeTab = 'presets'}
		>
			{t('presets')}
		</button>
		<button 
			class="px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 {activeTab === 'dbStats' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}"
			onclick={() => { activeTab = 'dbStats'; loadDBStats(); }}
		>
			{t('dbStats')}
		</button>
		<button 
			class="px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 {activeTab === 'aggregation' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}"
			onclick={() => activeTab = 'aggregation'}
		>
			{t('callAggregationTab')}
		</button>
		<button 
			class="px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 {activeTab === 'about' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}"
			onclick={() => activeTab = 'about'}
		>
			{t('aboutApp')}
		</button>
	</div>

	<div class="space-y-5 lg:min-h-[400px]">
		{#if activeTab === 'general'}
			<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
				<!-- Column 1: Language and Theme -->
				<div class="space-y-5">
			<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
				<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-3 flex items-center gap-2">
					{t('language')}
				</h4>
				<div class="flex items-center gap-2 bg-white dark:bg-[#18181b] p-1 rounded-xl border border-slate-200 dark:border-[#374151] mb-5">
					<button 
						class="flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all {settings.languagePref === 'system' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}"
						onclick={() => applyLanguage('system')}
					>
						<Icon name="icon_55" class="w-5 h-5" />
						{t('systemDefault')}
					</button>
					<button 
						class="flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all {settings.languagePref === 'en' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}"
						onclick={() => applyLanguage('en')}
					>
						<span class="text-[20px] leading-5">🇬🇧</span>
						{t('english')}
					</button>
					<button 
						class="flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all {settings.languagePref === 'ru' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}"
						onclick={() => applyLanguage('ru')}
					>
						<span class="text-[20px] leading-5">🇷🇺</span>
						{t('russian')}
					</button>
				</div>

				<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-3 flex items-center gap-2">
					{t('theme')}
				</h4>
				<div class="flex items-center gap-2 bg-white dark:bg-[#18181b] p-1 rounded-xl border border-slate-200 dark:border-[#374151]">
					<button 
						class="flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all {settings.theme === 'system' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}"
						onclick={(e) => applyTheme('system', e)}
					>
						<Icon name="icon_56" class="w-5 h-5" />
						{t('system')}
					</button>
					<button 
						class="flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all {settings.theme === 'light' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}"
						onclick={(e) => applyTheme('light', e)}
					>
						<Icon name="icon_57" class="w-5 h-5" />
						{t('light')}
					</button>
					<button 
						class="flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all {settings.theme === 'dark' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}"
						onclick={(e) => applyTheme('dark', e)}
					>
						<Icon name="icon_58" class="w-5 h-5" />
						{t('dark')}
					</button>
				</div>
			</div>
		</div>
				
				<!-- Column 2: Display Options -->
				<div class="space-y-5">
					<!-- Display Group -->
			<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
				<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-4 flex items-center gap-2">
					{t('displayOptions')}
				</h4>
				<div class="space-y-4">
					<div class="flex items-start justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
						<div>
							<label for="convert-timezone" class="text-xs font-semibold text-slate-800 dark:text-slate-200">
								{t('convertTimezone')}
							</label>
							<p class="text-[10px] text-slate-500 mt-0.5">{@html t('convertTzDesc')}</p>
							<div class="mt-2 flex flex-col gap-1.5 bg-slate-50 dark:bg-slate-800/30 p-2 rounded-lg border border-slate-200 dark:border-slate-700/50">
								<div class="flex items-center justify-between text-[10px]">
									<span class="text-slate-500 dark:text-slate-400">{t('serverTimezone')}:</span>
									<span class="font-mono font-medium text-slate-700 dark:text-slate-300 bg-white dark:bg-[#09090b] px-1.5 py-0.5 rounded border border-slate-200 dark:border-slate-700 shadow-sm">{serverTimezone}</span>
								</div>
								<div class="flex items-center justify-between text-[10px]">
									<span class="text-slate-500 dark:text-slate-400">{t('localTimezone')}:</span>
									<span class="font-mono font-medium text-teal-600 dark:text-teal-400 bg-white dark:bg-[#09090b] px-1.5 py-0.5 rounded border border-slate-200 dark:border-slate-700 shadow-sm">{Intl.DateTimeFormat().resolvedOptions().timeZone}</span>
								</div>
							</div>
						</div>
						<label class="relative inline-flex items-center cursor-pointer ml-3 mt-0.5">
							<input type="checkbox" id="convert-timezone" class="sr-only peer" bind:checked={convertTimezone}>
							<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-teal-500 dark:peer-focus:ring-teal-800 rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all dark:border-slate-600 peer-checked:bg-teal-500"></div>
						</label>
					</div>

					<div class="pb-4 border-b border-slate-100 dark:border-slate-800">
						<label for="date-format-select" class="block text-xs font-semibold text-slate-800 dark:text-slate-200 mb-2">{t('dateFormat')}</label>
						<div class="w-full">
							<Select 
								title={t('dateFormat')}
								bind:value={dateFormat}
								options={[
									{ value: 'DD.MM.YYYY', label: 'DD.MM.YYYY (31.12.2025)' },
									{ value: 'YYYY-MM-DD', label: 'YYYY-MM-DD (2025-12-31)' }
								]}
							/>
						</div>
					</div>

					<div class="flex items-center justify-between pt-2">
						<div>
							<label for="show-tech-details" class="text-xs font-semibold text-slate-800 dark:text-slate-200">{t('showTechDetails')}</label>
							<p class="text-[10px] text-slate-500 mt-0.5">{t('showTechDetailsDesc')}</p>
						</div>
						<label class="relative inline-flex items-center cursor-pointer ml-3">
							<input type="checkbox" id="show-tech-details" class="sr-only peer" bind:checked={showTechDetails}>
							<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-teal-500 dark:peer-focus:ring-teal-800 rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all dark:border-slate-600 peer-checked:bg-teal-500"></div>
						</label>
					</div>

					<div class="pt-2 border-t border-slate-100 dark:border-slate-800 mt-2">
						<div class="flex items-center justify-between">
							<div>
								<label for="enable-stt" class="text-xs font-semibold text-slate-800 dark:text-slate-200">Отображать STT (Транскрипт)</label>
								<p class="text-[10px] text-slate-500 mt-0.5">Показывать текст распознанного звонка, если он есть в БД</p>
							</div>
							<label class="relative inline-flex items-center cursor-pointer ml-3">
								<input type="checkbox" id="enable-stt" class="sr-only peer" bind:checked={settings.enableSTT}>
								<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-teal-500 dark:peer-focus:ring-teal-800 rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all dark:border-slate-600 peer-checked:bg-teal-500"></div>
							</label>
						</div>
						
						{#if settings.enableSTT}
							<div class="mt-3">
								<label for="stt-column-name" class="block text-xs font-semibold text-slate-800 dark:text-slate-200 mb-2">Название колонки в БД</label>
								<ClearableInput id="stt-column-name" class="form-input w-full" bind:value={settings.sttColumnName} placeholder="transcript" />
							</div>
						{/if}
					</div>



				</div>
			</div>
		</div>
	</div>
		{:else if activeTab === 'presets'}
			<!-- Presets Group -->
			<div class="grid grid-cols-1 lg:grid-cols-2 gap-6 items-start">
				<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] relative">
					<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-3 shrink-0">{editingPreset ? t('editPreset') : t('createPreset')}</h4>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-3 shrink-0">
						<div class="col-span-1 sm:col-span-2">
							<ClearableInput placeholder={t('presetName')} bind:value={newPresetName} class="form-input w-full" />
						</div>
						<div class="col-span-1 sm:col-span-2 flex items-center gap-1.5">
							<ClearableInput class="form-input flex-1 min-w-0" bind:value={newPresetSrc} placeholder={t('source')} />
								<button type="button" class="px-2 py-1 text-[10px] sm:text-xs font-bold rounded-md bg-slate-100 text-slate-500 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:hover:bg-slate-700 transition-colors w-10 sm:w-11 shrink-0 text-center" onclick={() => newPresetSrcDstOp = newPresetSrcDstOp === 'and' ? 'or' : 'and'} aria-label={t('toggleLogic')} use:tooltip={{ text: t('toggleLogic'), position: 'top' }}>
									{newPresetSrcDstOp === 'and' ? t('opAnd') : t('opOr')}
								</button>
							<ClearableInput class="form-input flex-1 min-w-0" bind:value={newPresetDst} placeholder={t('destination')} />
						</div>
						<Select 
							title={t('colStatus')}
							bind:value={newPresetDisp} 
							options={[
								{ value: '', label: t('allStatuses') },
								{ value: 'ANSWERED', label: t('answered') },
								{ value: 'NO ANSWER', label: t('noAnswer') },
								{ value: 'BUSY', label: t('busy') },
								{ value: 'FAILED', label: t('failed') }
							]} 
						/>
						<ClearableInput placeholder={t('additionalDetails')} bind:value={newPresetSearch} class="form-input w-full" />
					</div>
					<div class="flex items-center justify-between mt-1 shrink-0">
						<div class="text-xs">
							{#if presetError}
								<span class="text-red-500 font-medium">{presetError}</span>
							{/if}
						</div>
						<div class="flex gap-2">
							{#if editingPreset}
								<button class="btn-ghost py-1.5 px-3 text-xs" onclick={() => {
									editingPreset = null;
									newPresetName = '';
									newPresetSrc = '';
									newPresetDst = '';
									newPresetDisp = '';
									newPresetSearch = '';
								}}>{t('cancelEdit')}</button>
							{/if}
							<button class="btn-secondary py-1.5 px-3 text-xs disabled:opacity-50 disabled:cursor-not-allowed" 
								onclick={addPreset} 
								disabled={!!presetError || !newPresetName.trim()}>
								{editingPreset ? t('updatePreset') : t('createPreset')}
							</button>
						</div>
					</div>
				</div>

				<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] max-h-[360px] flex flex-col">
					<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-3 shrink-0">{t('savedPresets')}</h4>
					<div class="flex-1 overflow-y-auto pr-1">
						{#if settings.searchPresets.length === 0}
							<p class="text-sm text-slate-500 italic text-center py-4">{t('noPresetsSaved')}</p>
						{:else}
							<div class="space-y-2 pb-8">
								{#each settings.searchPresets as preset (preset.id)}
								<div class="flex items-center justify-between p-3 bg-white dark:bg-[#18181b] border border-slate-200 dark:border-[#374151] rounded-lg shadow-sm">
									<div class="min-w-0 pr-3">
										<div class="font-semibold text-sm text-slate-800 dark:text-slate-200 truncate">{preset.name}</div>
										<div class="text-[11px] text-slate-500 truncate mt-0.5 flex gap-2">
											{#if preset.src}<span>Src: {preset.src}</span>{/if}
											{#if preset.dst}<span>Dst: {preset.dst}</span>{/if}
											{#if preset.disposition}<span>Status: {preset.disposition}</span>{/if}
											{#if preset.search}<span>Search: {preset.search}</span>{/if}
										</div>
									</div>
									<div class="flex shrink-0 gap-1">
											<button class="p-1.5 text-slate-400 hover:text-teal-600 hover:bg-slate-100 dark:hover:bg-slate-800 rounded transition-colors" onclick={() => editPreset(preset)} aria-label={t('edit')} use:tooltip={{ text: t('edit'), position: 'top' }}>
												<Icon name="icon_59" class="w-4 h-4" />
											</button>
											<button class="p-1.5 text-slate-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/30 rounded transition-colors" onclick={() => removePreset(preset.id)} aria-label={t('delete')} use:tooltip={{ text: t('delete'), position: 'top' }}>
												<Icon name="icon_60" class="w-4 h-4" />
											</button>
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			</div>
		</div>
		{:else if activeTab === 'dbStats'}
			<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
				<div class="space-y-5">
					<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
						<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-4 flex items-center gap-2">
							{t('dbStats')}
							{#if dbStatsLoading}
								<Icon name="icon_61" class="animate-spin h-3.5 w-3.5 text-teal-500" />
							{/if}
						</h4>
						
						{#if !dbStatsData && dbStatsLoading}
							<div class="flex items-center justify-center h-24">
								<div class="animate-spin rounded-full h-6 w-6 border-b-2 border-teal-500"></div>
							</div>
						{:else if dbStatsData}
							<div class="space-y-3">
								<div class="flex justify-between items-center text-sm py-1 border-b border-slate-100 dark:border-[#374151]/50">
									<span class="text-slate-500 dark:text-slate-400">{t('totalRecords')}:</span>
									<span class="font-semibold text-slate-800 dark:text-slate-200">{new Intl.NumberFormat().format(dbStatsData.total_records || 0)}</span>
								</div>
								<div class="flex justify-between items-center text-sm py-1 border-b border-slate-100 dark:border-[#374151]/50">
									<span class="text-slate-500 dark:text-slate-400">{t('totalCalls')}:</span>
									<span class="font-semibold text-slate-800 dark:text-slate-200">{new Intl.NumberFormat().format(dbStatsData.total_calls || 0)}</span>
								</div>
								<div class="flex justify-between items-center text-sm py-1 border-b border-slate-100 dark:border-[#374151]/50">
									<span class="text-slate-500 dark:text-slate-400">{t('audioRecords')}:</span>
									<span class="font-semibold text-slate-800 dark:text-slate-200">{new Intl.NumberFormat().format(dbStatsData.audio_records || 0)}</span>
								</div>
								<div class="flex justify-between items-center text-sm py-1 border-b border-slate-100 dark:border-[#374151]/50">
									<div class="flex flex-col">
										<span class="text-slate-500 dark:text-slate-400">{t('totalTalkTimeStats')}:</span>
										<span class="text-[10px] text-slate-400 dark:text-slate-500 max-w-[200px] leading-tight mt-0.5">{t('totalTalkTimeDesc')}</span>
									</div>
									<span class="font-semibold text-slate-800 dark:text-slate-200">{formatDuration(dbStatsData.total_talk_time)}</span>
								</div>
								<div class="flex justify-between items-center text-sm py-1 border-b border-slate-100 dark:border-[#374151]/50">
									<span class="text-slate-500 dark:text-slate-400">{t('firstCallDate')}:</span>
									<span class="font-semibold text-slate-800 dark:text-slate-200">{formatSimpleDate(dbStatsData.first_record)}</span>
								</div>
								<div class="flex justify-between items-center text-sm py-1">
									<span class="text-slate-500 dark:text-slate-400">{t('lastCallDate')}:</span>
									<span class="font-semibold text-slate-800 dark:text-slate-200">{formatSimpleDate(dbStatsData.last_record)}</span>
								</div>
							</div>
						{:else}
							<div class="text-sm text-slate-500 text-center py-4">{t('failedToLoadStats')}</div>
						{/if}
					</div>
				</div>
				
				<div class="space-y-5">
					<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
						<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-4 flex items-center gap-2">
							{t('globalDateLimitTitle')}
						</h4>
						
						<div class="space-y-4">
							<div class="flex items-center justify-between pt-1 border-b border-slate-100 dark:border-slate-800 pb-3">
								<div class="pr-3">
									<label for="global-limit" class="text-xs font-semibold text-slate-800 dark:text-slate-200">{t('globalDateLimitTitle')}</label>
									<p class="text-[10px] text-slate-500 mt-0.5">{t('globalDateLimitDesc')}</p>
								</div>
								<label class="relative inline-flex items-center cursor-pointer ml-3 shrink-0">
									<input type="checkbox" id="global-limit" class="sr-only peer" bind:checked={settings.globalDateLimitEnabled} onchange={(e) => {
										if (e.currentTarget.checked && !settings.globalDateLimitDate) {
											settings.globalDateLimitDate = `${new Date().getFullYear()}-01-01`;
										}
									}}>
									<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-teal-500 dark:peer-focus:ring-teal-800 rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all dark:border-slate-600 peer-checked:bg-teal-500"></div>
								</label>
							</div>
							
							<div class="pt-1">
								<!-- svelte-ignore a11y_label_has_associated_control -->
								<label class="block text-xs font-semibold text-slate-800 dark:text-slate-200 mb-2">{t('fromDate')}</label>
								<DateTimePicker class="form-input text-slate-500 w-full pl-3 pr-10" bind:value={settings.globalDateLimitDate} placeholder={t('fromDate')} {dateFormat} disabled={!settings.globalDateLimitEnabled} />
								
								{#if settings.globalDateLimitEnabled && !settings.globalDateLimitDate}
									<p class="text-xs text-amber-500 mt-1.5 flex items-center gap-1">
										<Icon name="icon_62" class="w-3.5 h-3.5" />
										{t('errSelectDate')}
									</p>
								{/if}

								{#if settings.globalDateLimitEnabled && settings.globalDateLimitDate && dbStatsData?.filtered_records !== undefined}
									<p class="text-xs text-slate-500 mt-2.5">
										{t('filteredRecordsWillShow')} <span class="font-semibold text-slate-700 dark:text-slate-300">{new Intl.NumberFormat().format(dbStatsData.filtered_records)}</span>
									</p>
								{/if}
							</div>
						</div>
					</div>
				</div>
			</div>
		{:else if activeTab === 'aggregation'}
			<div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
				<!-- Card 1: Aggregation -->
				<div class="space-y-5">
					<div class="border rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] transition-colors {settings.groupCallsByLinkedId ? 'bg-indigo-50/50 dark:bg-indigo-900/10 border-indigo-200 dark:border-indigo-500/30' : 'bg-slate-50 dark:bg-[#1f1f22] border-slate-200 dark:border-[#27272a]'}">
						<h4 class="text-xs font-semibold uppercase tracking-wide mb-4 transition-colors {settings.groupCallsByLinkedId ? 'text-indigo-600 dark:text-indigo-400' : 'text-slate-500'}">
							{t('callAggregationTab')}
						</h4>
						<div class="space-y-4">
							<div class="flex items-start justify-between">
								<div class="pr-6">
									<div class="flex items-center gap-2 mb-1">
										<label for="group-linked-calls" class="text-xs font-semibold text-slate-800 dark:text-slate-200 block">
											{t('groupLinkedCalls')}
										</label>
									</div>
									<p class="text-[10px] text-slate-500 dark:text-slate-400 leading-relaxed">
										{t('groupLinkedCallsDesc')}
									</p>
								</div>
								<label class="relative inline-flex items-center cursor-pointer ml-3 shrink-0 mt-0.5">
									<input type="checkbox" id="group-linked-calls" class="sr-only peer" bind:checked={settings.groupCallsByLinkedId}>
									<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-indigo-500 dark:peer-focus:ring-indigo-800 rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all dark:border-slate-600 peer-checked:bg-indigo-500"></div>
								</label>
							</div>
						</div>
					</div>
				</div>

				<!-- Card 2: Duplicates -->
				<div class="space-y-5">
					<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
						<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-4">
							{t('hideDuplicates')}
						</h4>
						<div class="space-y-4">
							<div class="flex items-start justify-between">
								<div class="pr-6">
									<label for="hide-duplicates-agg" class="text-xs font-semibold text-slate-800 dark:text-slate-200 block mb-1">
										{t('hideDuplicates')}
									</label>
									<p class="text-[10px] text-slate-500 dark:text-slate-400 leading-relaxed">
										{t('hideDupDesc')}
									</p>
								</div>
								<label class="relative inline-flex items-center cursor-pointer ml-3 shrink-0 mt-0.5">
									<input type="checkbox" id="hide-duplicates-agg" class="sr-only peer" bind:checked={settings.hideDuplicates}>
									<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-teal-500 dark:peer-focus:ring-teal-800 rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all dark:border-slate-600 peer-checked:bg-teal-500"></div>
								</label>
							</div>
						</div>
					</div>
				</div>
			</div>
		{:else if activeTab === 'about'}
			<div class="max-w-2xl mx-auto space-y-6">
				<div class="flex flex-col items-center justify-center text-center space-y-2">
					<img src={logo} alt="Asterisk DialLog Logo" class="h-12 sm:h-14 w-auto drop-shadow-sm" />
					<div>
						<p class="text-sm text-slate-500 dark:text-slate-400 mt-2 font-medium">Modern Asterisk CDR Viewer</p>
						<p class="text-xs text-slate-400 dark:text-slate-500 font-mono mt-1">{appVersion}</p>
					</div>
				</div>

				<p class="text-sm text-slate-600 dark:text-slate-400 text-center px-4 leading-relaxed">
					{t('aboutReimagining')}
				</p>

				<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-5 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)] text-sm text-slate-600 dark:text-slate-300 leading-relaxed italic border-l-4 border-l-teal-500">
					"{t('aboutIdeaText')}"
				</div>

				<div class="flex flex-col sm:flex-row flex-wrap items-center gap-3 justify-center pt-2">
					<a href="https://github.com/byMaker/asterisk-diallog" target="_blank" rel="noopener noreferrer" class="btn-primary py-2 px-4 flex items-center gap-2 w-full sm:w-auto justify-center">
						<Icon name="icon_63" class="w-5 h-5" />
						{t('githubRepo')}
					</a>
					<a href="https://github.com/prog-it/Asterisk-CDR-Viewer-Mod" target="_blank" rel="noopener noreferrer" class="btn-secondary py-2 px-4 flex items-center gap-2 w-full sm:w-auto justify-center">
						<Icon name="icon_63" class="w-5 h-5" />
						{t('originalRepo')}
					</a>
					<button type="button" class="btn-ghost py-2 px-4 flex items-center gap-2 w-full sm:w-auto justify-center" onclick={() => isLicenseModalOpen = true}>
						<Icon name="icon_64" class="w-5 h-5 text-slate-400" />
						{t('viewLicense')}
					</button>
				</div>
			</div>
		{/if}
	</div>
</Modal>

{#if isLicenseModalOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="fixed inset-0 z-[9999] flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm">
		<div class="absolute inset-0" onclick={() => isLicenseModalOpen = false}></div>
		<div class="relative w-full max-w-3xl bg-white dark:bg-[#1f2937] border border-slate-200 dark:border-[#374151] rounded-xl shadow-2xl flex flex-col max-h-[85vh]">
			<div class="flex justify-between items-center p-4 border-b border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-[#18202f] rounded-t-xl shrink-0">
				<h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">{t('licenseTitle')}</h3>
				<button type="button" aria-label={t('close')} onclick={() => isLicenseModalOpen = false} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1.5 rounded-lg transition-colors hover:bg-slate-200 dark:hover:bg-slate-700">
					<Icon name="icon_38" class="w-5 h-5" />
				</button>
			</div>
			<div class="p-4 overflow-y-auto bg-white dark:bg-[#1f2937] rounded-b-xl">
				<LicenseText />
			</div>
		</div>
	</div>
{/if}
