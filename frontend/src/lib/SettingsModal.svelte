<script lang="ts">
	import Modal from './Modal.svelte';
	import Select from './Select.svelte';
	import { browser } from '$app/environment';
	import { addToast } from './toast.svelte.ts';

	let { isOpen = $bindable(false), dateFormat = $bindable(), itemsPerPage = $bindable() } = $props<{
		isOpen: boolean;
		dateFormat: string;
		itemsPerPage: number;
	}>();


	let localDateFormat = $state(dateFormat);
	let localItemsPerPage = $state(itemsPerPage.toString());
	let localTheme = $state(browser ? (localStorage.getItem('theme') || 'system') : 'system');


	$effect(() => {
		if (isOpen) {
			localDateFormat = dateFormat;
			localItemsPerPage = itemsPerPage.toString();
			localTheme = browser ? (localStorage.getItem('theme') || 'system') : 'system';
		}
	});

	function save() {

		dateFormat = localDateFormat;
		itemsPerPage = parseInt(localItemsPerPage);
		
		localStorage.setItem('dateFormat', dateFormat);
		localStorage.setItem('itemsPerPage', localItemsPerPage);
		

		if (localTheme === 'system') {
			localStorage.removeItem('theme');
			if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
				document.documentElement.classList.add('dark');
			} else {
				document.documentElement.classList.remove('dark');
			}
		} else {
			localStorage.theme = localTheme;
			if (localTheme === 'dark') {
				document.documentElement.classList.add('dark');
			} else {
				document.documentElement.classList.remove('dark');
			}
		}
		
		addToast('Settings saved successfully', 'success');
		isOpen = false;
	}
</script>

<Modal bind:isOpen title="Settings" overflowVisible={true}>
	<div class="space-y-8">
		<!-- Appearance Group -->
		<div>
			<h4 class="text-sm font-semibold text-slate-800 dark:text-slate-200 border-b border-slate-200 dark:border-slate-700 pb-2 mb-4">Appearance</h4>
			<div class="space-y-4">
				<div class="form-group relative">
					<!-- svelte-ignore a11y_label_has_associated_control -->
					<label class="block text-xs font-semibold text-slate-500 uppercase tracking-wide mb-1.5">Theme</label>
					<Select 
						bind:value={localTheme}
						options={[
							{ value: 'light', label: 'Light' },
							{ value: 'dark', label: 'Dark' },
							{ value: 'system', label: 'System (Auto)' }
						]}
					/>
				</div>
			</div>
		</div>

		<!-- Display Group -->
		<div>
			<h4 class="text-sm font-semibold text-slate-800 dark:text-slate-200 border-b border-slate-200 dark:border-slate-700 pb-2 mb-4">Data Display</h4>
			<div class="space-y-4">
				<div class="form-group relative">
					<!-- svelte-ignore a11y_label_has_associated_control -->
					<label class="block text-xs font-semibold text-slate-500 uppercase tracking-wide mb-1.5">Date Format</label>
					<Select 
						bind:value={localDateFormat}
						options={[
							{ value: 'DD.MM.YYYY', label: 'DD.MM.YYYY (31.12.2025)' },
							{ value: 'YYYY-MM-DD', label: 'YYYY-MM-DD (2025-12-31)' }
						]}
					/>
				</div>

				<div class="form-group relative">
					<!-- svelte-ignore a11y_label_has_associated_control -->
					<label class="block text-xs font-semibold text-slate-500 uppercase tracking-wide mb-1.5">Items Per Page</label>
					<Select 
						bind:value={localItemsPerPage}
						options={[
							{ value: '50', label: '50 records' },
							{ value: '100', label: '100 records' },
							{ value: '250', label: '250 records' },
							{ value: '500', label: '500 records' }
						]}
					/>
				</div>
			</div>
		</div>

		<!-- Action Buttons -->
		<div class="flex justify-end gap-3 pt-4 border-t border-slate-200 dark:border-slate-700">
			<button class="btn-ghost" onclick={() => isOpen = false}>Cancel</button>
			<button class="btn-primary" onclick={save}>Save Changes</button>
		</div>
	</div>
</Modal>
