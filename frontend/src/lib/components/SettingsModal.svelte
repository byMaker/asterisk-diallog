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
	import Modal from './Modal.svelte';
	import Select from './Select.svelte';
	import Tooltip from './Tooltip.svelte';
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
		startTab?: 'general' | 'presets' | 'dbStats' | 'about';
	}>();

	let activeTab = $state<'general' | 'presets' | 'dbStats' | 'about'>('general');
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

		const x = event.clientX;
		const y = event.clientY;
		const endRadius = Math.hypot(
			Math.max(x, innerWidth - x),
			Math.max(y, innerHeight - y)
		);

		// @ts-ignore
		const transition = document.startViewTransition(() => toggle());

		transition.ready.then(() => {
			const clipPath = [
				`circle(0px at ${x}px ${y}px)`,
				`circle(${endRadius}px at ${x}px ${y}px)`
			];
			
			document.documentElement.animate(
				{ clipPath },
				{
					duration: 500,
					easing: 'ease-in-out',
					pseudoElement: '::view-transition-new(root)'
				}
			);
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
			<svg class="w-6 h-6 text-slate-600 dark:text-slate-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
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
			class={`px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 ${activeTab === 'general' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}`}
			onclick={() => activeTab = 'general'}
		>
			{t('general')}
		</button>
		<button 
			class={`px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 ${activeTab === 'presets' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}`}
			onclick={() => activeTab = 'presets'}
		>
			{t('presets')}
		</button>
		<button 
			class={`px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 ${activeTab === 'dbStats' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}`}
			onclick={() => { activeTab = 'dbStats'; loadDBStats(); }}
		>
			{t('dbStats')}
		</button>
		<button 
			class={`px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 ${activeTab === 'aggregation' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}`}
			onclick={() => activeTab = 'aggregation'}
		>
			{t('callAggregationTab')}
		</button>
		<button 
			class={`px-4 py-2 text-sm font-medium border-b-2 transition-colors shrink-0 ${activeTab === 'about' ? 'border-teal-500 text-teal-600 dark:text-teal-400' : 'border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-300'}`}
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
						class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all ${settings.languagePref === 'system' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
						onclick={() => applyLanguage('system')}
					>
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
						{t('systemDefault')}
					</button>
					<button 
						class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all ${settings.languagePref === 'en' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
						onclick={() => applyLanguage('en')}
					>
						<span class="text-[20px] leading-5">🇬🇧</span>
						{t('english')}
					</button>
					<button 
						class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all ${settings.languagePref === 'ru' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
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
						class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all ${settings.theme === 'system' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
						onclick={(e) => applyTheme('system', e)}
					>
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.75 17L9 20l-1 1h8l-1-1-.75-3M3 13h18M5 17h14a2 2 0 002-2V5a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z"></path></svg>
						{t('system')}
					</button>
					<button 
						class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all ${settings.theme === 'light' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
						onclick={(e) => applyTheme('light', e)}
					>
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z"></path></svg>
						{t('light')}
					</button>
					<button 
						class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-lg text-xs font-semibold transition-all ${settings.theme === 'dark' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
						onclick={(e) => applyTheme('dark', e)}
					>
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20.354 15.354A9 9 0 018.646 3.646 9.003 9.003 0 0012 21a9.003 9.003 0 008.354-5.646z"></path></svg>
						{t('dark')}
					</button>
				</div>
			</div>

			<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
				<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-3 flex items-center gap-2">
					{t('dateFormat')}
				</h4>
				<div class="form-group relative">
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

					<div class="flex items-center justify-between pt-2 border-b border-slate-100 dark:border-slate-800 pb-3">
						<div>
							<label for="show-tech-details" class="text-xs font-semibold text-slate-800 dark:text-slate-200">{t('showTechnicalDetails')}</label>
							<p class="text-[10px] text-slate-500 mt-0.5">{t('showTechDesc')}</p>
						</div>
						<label class="relative inline-flex items-center cursor-pointer ml-3">
							<input type="checkbox" id="show-tech-details" class="sr-only peer" bind:checked={showTechDetails}>
							<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-teal-500 dark:peer-focus:ring-teal-800 rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all dark:border-slate-600 peer-checked:bg-teal-500"></div>
						</label>
					</div>
					<div class="flex items-center justify-between pt-1">
						<div>
							<label for="hide-duplicates" class="text-xs font-semibold text-slate-800 dark:text-slate-200">{t('hideDuplicates')}</label>
							<p class="text-[10px] text-slate-500 mt-0.5">{t('hideDupDesc')}</p>
						</div>
						<label class="relative inline-flex items-center cursor-pointer ml-3">
							<input type="checkbox" id="hide-duplicates" class="sr-only peer" bind:checked={settings.hideDuplicates}>
							<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-teal-500 dark:peer-focus:ring-teal-800 rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all dark:border-slate-600 peer-checked:bg-teal-500"></div>
						</label>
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
							<Tooltip text={t('toggleLogic')}>
								<button type="button" class="px-2 py-1 text-[10px] sm:text-xs font-bold rounded-md bg-slate-100 text-slate-500 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:hover:bg-slate-700 transition-colors w-10 sm:w-11 shrink-0 text-center" onclick={() => newPresetSrcDstOp = newPresetSrcDstOp === 'and' ? 'or' : 'and'} aria-label={t('toggleLogic')}>
									{newPresetSrcDstOp === 'and' ? t('opAnd') : t('opOr')}
								</button>
							</Tooltip>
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
										<Tooltip text={t('edit')}>
											<button class="p-1.5 text-slate-400 hover:text-teal-600 hover:bg-slate-100 dark:hover:bg-slate-800 rounded transition-colors" onclick={() => editPreset(preset)} aria-label={t('edit')}>
												<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"></path></svg>
											</button>
										</Tooltip>
										<Tooltip text={t('delete')}>
											<button class="p-1.5 text-slate-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/30 rounded transition-colors" onclick={() => removePreset(preset.id)} aria-label={t('delete')}>
												<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"></path></svg>
											</button>
										</Tooltip>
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
								<svg class="animate-spin h-3.5 w-3.5 text-teal-500" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
									<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
									<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
								</svg>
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
									<span class="text-slate-500 dark:text-slate-400">{t('audioRecords')}:</span>
									<span class="font-semibold text-slate-800 dark:text-slate-200">{new Intl.NumberFormat().format(dbStatsData.audio_records || 0)}</span>
								</div>
								<div class="flex justify-between items-center text-sm py-1 border-b border-slate-100 dark:border-[#374151]/50">
									<span class="text-slate-500 dark:text-slate-400">{t('totalTalkTimeStats')}:</span>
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
										<svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>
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
			<div class="space-y-6">
				<!-- Queue Spam Settings -->
				<div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl overflow-hidden">
					<div class="p-4 bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-700">
						<div class="flex items-center gap-2">
							<svg class="w-5 h-5 text-teal-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"></path></svg>
							<h3 class="font-semibold text-slate-900 dark:text-white">{t('callAggregationTab')}</h3>
						</div>
					</div>
					<div class="p-5 space-y-2">
						<label class="flex items-start p-4 border border-slate-200 dark:border-slate-700 rounded-xl cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors group">
							<div class="flex-1 pr-6">
								<div class="font-medium text-slate-900 dark:text-white">{t('groupLinkedCalls')}</div>
								<div class="text-sm text-slate-500 mt-1">{t('groupLinkedCallsDesc')}</div>
							</div>
							<div class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors mt-1 focus-within:ring-2 focus-within:ring-teal-500 focus-within:ring-offset-2 dark:focus-within:ring-offset-slate-900" class:bg-teal-500={settings.groupCallsByLinkedId} class:bg-slate-200={!settings.groupCallsByLinkedId} class:dark:bg-slate-700={!settings.groupCallsByLinkedId}>
								<input type="checkbox" bind:checked={settings.groupCallsByLinkedId} class="peer sr-only" />
								<span class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform peer-checked:translate-x-6 peer-checked:bg-white" class:translate-x-1={!settings.groupCallsByLinkedId}></span>
							</div>
						</label>
						<label class="flex items-start p-4 border border-slate-200 dark:border-slate-700 rounded-xl cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors group">
							<div class="flex-1 pr-6">
								<div class="font-medium text-slate-900 dark:text-white">{t('hideQueueSpam')}</div>
								<div class="text-sm text-slate-500 mt-1">{t('hideQueueSpamDesc')}</div>
							</div>
							<div class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors mt-1 focus-within:ring-2 focus-within:ring-teal-500 focus-within:ring-offset-2 dark:focus-within:ring-offset-slate-900" class:bg-teal-500={settings.hideQueueSpam} class:bg-slate-200={!settings.hideQueueSpam} class:dark:bg-slate-700={!settings.hideQueueSpam}>
								<input type="checkbox" bind:checked={settings.hideQueueSpam} class="peer sr-only" />
								<span class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform peer-checked:translate-x-6 peer-checked:bg-white" class:translate-x-1={!settings.hideQueueSpam}></span>
							</div>
						</label>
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
						<svg class="w-5 h-5" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true"><path fill-rule="evenodd" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z" clip-rule="evenodd" /></svg>
						{t('githubRepo')}
					</a>
					<a href="https://github.com/prog-it/Asterisk-CDR-Viewer-Mod" target="_blank" rel="noopener noreferrer" class="btn-secondary py-2 px-4 flex items-center gap-2 w-full sm:w-auto justify-center">
						<svg class="w-5 h-5" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true"><path fill-rule="evenodd" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z" clip-rule="evenodd" /></svg>
						{t('originalRepo')}
					</a>
					<button type="button" class="btn-ghost py-2 px-4 flex items-center gap-2 w-full sm:w-auto justify-center" onclick={() => isLicenseModalOpen = true}>
						<svg class="w-5 h-5 text-slate-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path></svg>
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
					<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
				</button>
			</div>
			<div class="p-4 overflow-y-auto bg-white dark:bg-[#1f2937] rounded-b-xl">
				<LicenseText />
			</div>
		</div>
	</div>
{/if}
