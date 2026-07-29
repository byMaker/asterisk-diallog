<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import flatpickr from 'flatpickr';
	import { t } from '$lib/stores/i18n.svelte';
	import 'flatpickr/dist/flatpickr.min.css';
	import { Russian } from 'flatpickr/dist/l10n/ru.js';
	import type { Instance } from 'flatpickr/dist/types/instance';
	import { getLanguagePreference } from '$lib/stores/i18n.svelte';

	let { value = $bindable(''), placeholder = '', class: className = '', dateFormat = 'YYYY-MM-DD', disabled = false } = $props<{
		value?: string;
		placeholder?: string;
		class?: string;
		dateFormat?: string;
		disabled?: boolean;
	}>();

	let inputElement: HTMLInputElement;
	let fp: Instance | undefined;
	
	let altFormat = $derived(dateFormat === 'DD.MM.YYYY' ? 'd.m.Y, H:i:S' : 'Y-m-d, H:i:S');

	onMount(() => {
		const langPref = getLanguagePreference();
		const isRu = langPref === 'ru' || (langPref === 'system' && navigator.language.startsWith('ru'));
		
		const options: any = {
			enableTime: true,
			enableSeconds: true,
			time_24hr: true,
			dateFormat: "Y-m-d\\TH:i:S",
			altInput: true,
			altFormat: altFormat,
			defaultDate: value,
			disableMobile: true,
			onChange: (selectedDates: any, dateStr: string) => {
				value = dateStr;
			}
		};
		if (isRu) {
			options.locale = Russian;
		}

		fp = flatpickr(inputElement, options) as Instance;
	});

	$effect(() => {
		if (fp && value !== inputElement.value) {
			fp.setDate(value, false);
		}
	});

	$effect(() => {
		if (fp) {
			if (fp.altInput) {
				fp.altInput.placeholder = placeholder;
				const currentClasses = fp.altInput.className.split(' ');
				const preserveClasses = currentClasses.filter(c => c.startsWith('flatpickr-') || c === 'active');
				fp.altInput.className = `${className} pr-8 disabled:opacity-50 disabled:cursor-not-allowed ${preserveClasses.join(' ')}`;
			}
			if (fp.mobileInput) {
				fp.mobileInput.placeholder = placeholder;
				const currentClasses = fp.mobileInput.className.split(' ');
				const preserveClasses = currentClasses.filter(c => c.startsWith('flatpickr-') || c === 'active');
				fp.mobileInput.className = `${className} pr-8 disabled:opacity-50 disabled:cursor-not-allowed ${preserveClasses.join(' ')}`;
			}
		}
	});

	$effect(() => {
		if (fp && fp.config.altFormat !== altFormat) {
			fp.set('altFormat', altFormat);
		}
	});

	$effect(() => {
		if (fp) {
			if (fp.altInput) {
				fp.altInput.disabled = disabled;
				if (disabled) {
					fp.altInput.classList.add('opacity-50', 'cursor-not-allowed');
				} else {
					fp.altInput.classList.remove('opacity-50', 'cursor-not-allowed');
				}
			}
			if (fp.mobileInput) {
				fp.mobileInput.disabled = disabled;
				if (disabled) {
					fp.mobileInput.classList.add('opacity-50', 'cursor-not-allowed');
				} else {
					fp.mobileInput.classList.remove('opacity-50', 'cursor-not-allowed');
				}
			}
		}
	});

	onDestroy(() => {
		if (fp) fp.destroy();
	});
</script>

<div class="relative w-full group">
	<input
		bind:this={inputElement}
		type="text"
		class="{className} pr-8 disabled:opacity-50 disabled:cursor-not-allowed"
		{placeholder}
		{disabled}
	/>
	{#if value}
		<button type="button" tabindex="-1" aria-label={t('clear')} class="absolute right-2 top-1/2 -translate-y-1/2 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 text-slate-400 hover:text-slate-600 dark:text-slate-500 dark:hover:text-slate-300 transition-opacity p-1 z-10" onclick={(e) => { e.preventDefault(); e.stopPropagation(); value = ''; if(fp) fp.clear(); }}>
			<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>
		</button>
	{/if}
	<svg class="h-4 w-4 text-slate-400 dark:text-slate-500 absolute right-3 top-1/2 -translate-y-1/2 pointer-events-none transition-opacity {value ? 'group-hover:opacity-0' : ''}" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
		<rect x="3" y="4" width="18" height="18" rx="2" ry="2" />
		<line x1="16" y1="2" x2="16" y2="6" />
		<line x1="8" y1="2" x2="8" y2="6" />
		<line x1="3" y1="10" x2="21" y2="10" />
	</svg>
</div>

<style>
	:global(input.flatpickr-mobile::-webkit-calendar-picker-indicator),
	:global(input[type="datetime-local"]::-webkit-calendar-picker-indicator),
	:global(input[type="date"]::-webkit-calendar-picker-indicator) {
		display: none !important;
		-webkit-appearance: none !important;
		opacity: 0 !important;
		width: 0 !important;
		padding: 0 !important;
		margin: 0 !important;
	}
	:global(.flatpickr-calendar) {
		font-family: inherit;
		box-shadow: 0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1);
		border: 1px solid #e2e8f0;
		border-radius: 0.75rem;
	}
	:global(.dark .flatpickr-calendar) {
		background: #1f2937;
		border-color: #374151;
		box-shadow: 0 10px 15px -3px rgb(0 0 0 / 0.5);
	}
	:global(.flatpickr-day.selected) {
		background-color: #0f172a !important;
		border-color: #0f172a !important;
	}
	:global(.dark .flatpickr-day.selected) {
		background-color: #f8fafc !important;
		border-color: #f8fafc !important;
		color: #0f172a !important;
	}
	:global(.flatpickr-day:hover) {
		background-color: #f1f5f9;
	}
	:global(.dark .flatpickr-day:hover) {
		background-color: #374151;
	}
	:global(.dark .flatpickr-months .flatpickr-month),
	:global(.dark .flatpickr-months .flatpickr-prev-month),
	:global(.dark .flatpickr-months .flatpickr-next-month),
	:global(.dark .flatpickr-weekday),
	:global(.dark .flatpickr-day) {
		color: #f3f4f6;
		fill: #f3f4f6;
	}
	:global(.dark .flatpickr-time input),
	:global(.dark .flatpickr-time .flatpickr-am-pm) {
		color: #f3f4f6;
	}
	:global(.dark .flatpickr-time input:hover),
	:global(.dark .flatpickr-time .flatpickr-am-pm:hover) {
		background-color: #374151;
	}
</style>
