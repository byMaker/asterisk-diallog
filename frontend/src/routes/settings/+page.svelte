<script lang="ts">
	import { onMount } from 'svelte';
	import { browser } from '$app/environment';
	import { addToast } from '$lib/toast.svelte.js';
	import Select from '$lib/Select.svelte';

	let dateFormat = $state(browser ? (localStorage.getItem('dateFormat') || 'DD.MM.YYYY') : 'DD.MM.YYYY');
	let theme = $state(browser ? (localStorage.getItem('theme') || 'system') : 'system');
	let itemsPerPage = $state(browser ? (localStorage.getItem('itemsPerPage') || '100') : '100');

	onMount(() => {
		// LocalStorage is handled by initial state and effects
	});

	$effect(() => {
		localStorage.setItem('dateFormat', dateFormat);
	});

	$effect(() => {
		localStorage.setItem('itemsPerPage', itemsPerPage);
	});

	$effect(() => {
		if (theme === 'system') {
			localStorage.removeItem('theme');
			if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
				document.documentElement.classList.add('dark');
			} else {
				document.documentElement.classList.remove('dark');
			}
		} else {
			localStorage.theme = theme;
			if (theme === 'dark') {
				document.documentElement.classList.add('dark');
			} else {
				document.documentElement.classList.remove('dark');
			}
		}
	});

	function saveSettings() {
		addToast('Settings saved successfully', 'success');
	}
</script>

<div class="max-w-3xl mx-auto space-y-6">
	<header class="flex items-center justify-between border-b border-slate-200 dark:border-[#374151] pb-4">
		<div class="flex items-center gap-4">
			<a href="/" class="btn-ghost p-2">
				<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m12 19-7-7 7-7"/><path d="M19 12H5"/></svg>
			</a>
			<h1 class="text-2xl font-bold tracking-tight text-slate-900 dark:text-slate-100">Settings</h1>
		</div>
		<button class="btn-primary" onclick={saveSettings}>
			<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1-2-2h11l5 5v11a2 2 0 0 1-2 2z"/><polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/></svg>
			Save
		</button>
	</header>

	<div class="card p-6 overflow-visible">
		<div class="space-y-6 max-w-md">
			<div class="form-group relative">
				<Select 
					bind:value={theme}
					options={[
						{ value: 'light', label: 'Theme: Light' },
						{ value: 'dark', label: 'Theme: Dark' },
						{ value: 'system', label: 'Theme: System' }
					]}
				/>
			</div>

			<div class="form-group relative">
				<Select 
					bind:value={dateFormat}
					options={[
						{ value: 'DD.MM.YYYY', label: 'Date format: DD.MM.YYYY' },
						{ value: 'YYYY-MM-DD', label: 'Date format: YYYY-MM-DD' }
					]}
				/>
				<p class="mt-2 text-xs text-slate-500 dark:text-slate-400">This format will be applied to all tables and reports in the interface.</p>
			</div>

			<div class="form-group relative">
				<Select 
					bind:value={itemsPerPage}
					options={[
						{ value: '50', label: 'Items per page: 50' },
						{ value: '100', label: 'Items per page: 100' },
						{ value: '250', label: 'Items per page: 250' },
						{ value: '500', label: 'Items per page: 500' }
					]}
				/>
			</div>
		</div>
	</div>
</div>
