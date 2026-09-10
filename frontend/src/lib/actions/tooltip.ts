import { tooltipState } from '$lib/stores/tooltip.svelte';

let hideTimeout: ReturnType<typeof setTimeout> | null = null;
let autoHideTimeout: ReturnType<typeof setTimeout> | null = null;

export function tooltip(node: HTMLElement, options: string | { text: string; position?: 'top' | 'bottom' | 'left' | 'right' }) {
	function handleMouseEnter() {
		if (hideTimeout) clearTimeout(hideTimeout);
		if (autoHideTimeout) clearTimeout(autoHideTimeout);

		const text = typeof options === 'string' ? options : options.text;
		const position = typeof options === 'string' ? 'bottom' : (options.position || 'bottom');
		
		tooltipState.text = text;
		tooltipState.position = position;
		tooltipState.targetRect = node.getBoundingClientRect();
		tooltipState.show = true;

		autoHideTimeout = setTimeout(() => {
			tooltipState.show = false;
		}, 1000);
	}

	function handleMouseLeave() {
		if (autoHideTimeout) clearTimeout(autoHideTimeout);
		hideTimeout = setTimeout(() => {
			tooltipState.show = false;
		}, 100);
	}

	node.addEventListener('mouseenter', handleMouseEnter);
	node.addEventListener('mouseleave', handleMouseLeave);

	return {
		update(newOptions: string | { text: string; position?: 'top' | 'bottom' | 'left' | 'right' }) {
			options = newOptions;
		},
		destroy() {
			node.removeEventListener('mouseenter', handleMouseEnter);
			node.removeEventListener('mouseleave', handleMouseLeave);
		}
	};
}


