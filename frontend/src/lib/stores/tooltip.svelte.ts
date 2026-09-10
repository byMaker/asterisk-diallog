export const tooltipState = $state({
	show: false,
	text: '',
	position: 'bottom' as 'top' | 'bottom' | 'left' | 'right',
	targetRect: null as DOMRect | null
});
