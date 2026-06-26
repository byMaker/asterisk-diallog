<script lang="ts">
	import Modal from './Modal.svelte';
	import Select from './Select.svelte';
	import { browser } from '$app/environment';
	import { addToast } from './toast.svelte.ts';

	let { isOpen = $bindable(false), dateFormat = $bindable() } = $props<{
		isOpen: boolean;
		dateFormat: string;
	}>();


	let localDateFormat = $state(dateFormat);
	let localTheme = $state(browser ? (localStorage.getItem('theme') || 'system') : 'system');


	$effect(() => {
		if (isOpen) {
			localDateFormat = dateFormat;
			localTheme = browser ? (localStorage.getItem('theme') || 'system') : 'system';
		}
	});

	function applyTheme(theme: string, event: MouseEvent) {
		if (localTheme === theme) return;
		localTheme = theme;
		
		const toggle = () => {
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

	function save() {
		dateFormat = localDateFormat;
		
		localStorage.setItem('dateFormat', dateFormat);
		
		addToast('Settings saved successfully', 'success');
		isOpen = false;
	}
</script>

<Modal bind:isOpen title="Settings" overflowVisible={true}>
	<div class="flex items-start gap-4 mb-6">
		<div class="w-12 h-12 rounded-full bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0 shadow-inner">
			<svg class="w-6 h-6 text-slate-600 dark:text-slate-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
		</div>
		<div class="flex-1 min-w-0 pt-1">
			<p class="text-slate-700 dark:text-slate-200 font-medium mb-1">
				Application Preferences
			</p>
			<p class="text-sm text-slate-500 dark:text-slate-400">
				Customize your dashboard appearance and data presentation.
			</p>
		</div>
	</div>

	<div class="space-y-5">
		<!-- Appearance Group -->
		<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
			<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-3 flex items-center gap-2">
				Appearance
			</h4>
			<div class="flex items-center gap-2 bg-white dark:bg-[#18181b] p-1 rounded-lg border border-slate-200 dark:border-[#374151]">
				<button 
					class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-md text-xs font-semibold transition-all ${localTheme === 'light' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
					onclick={(e) => applyTheme('light', e)}
				>
					<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z"></path></svg>
					Light
				</button>
				<button 
					class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-md text-xs font-semibold transition-all ${localTheme === 'system' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
					onclick={(e) => applyTheme('system', e)}
				>
					<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.75 17L9 20l-1 1h8l-1-1-.75-3M3 13h18M5 17h14a2 2 0 002-2V5a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z"></path></svg>
					System
				</button>
				<button 
					class={`flex-1 flex flex-col items-center justify-center gap-1.5 py-2 px-2 rounded-md text-xs font-semibold transition-all ${localTheme === 'dark' ? 'bg-slate-100 dark:bg-[#27272a] text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}`}
					onclick={(e) => applyTheme('dark', e)}
				>
					<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20.354 15.354A9 9 0 018.646 3.646 9.003 9.003 0 0012 21a9.003 9.003 0 008.354-5.646z"></path></svg>
					Dark
				</button>
			</div>
		</div>

		<!-- Display Group -->
		<div class="bg-slate-50 dark:bg-[#1f1f22] border border-slate-200 dark:border-[#27272a] rounded-xl p-4 shadow-[inset_0_1px_2px_rgba(0,0,0,0.05)]">
			<h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-4 flex items-center gap-2">
				Data Display
			</h4>
			<div class="space-y-4">
				<div class="form-group relative">
					<!-- svelte-ignore a11y_label_has_associated_control -->
					<label class="block text-xs font-medium text-slate-500 dark:text-slate-400 mb-1.5">Date Format</label>
					<Select 
						bind:value={localDateFormat}
						options={[
							{ value: 'DD.MM.YYYY', label: 'DD.MM.YYYY (31.12.2025)' },
							{ value: 'YYYY-MM-DD', label: 'YYYY-MM-DD (2025-12-31)' }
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
