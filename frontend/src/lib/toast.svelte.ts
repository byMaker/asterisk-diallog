export interface Toast {
	id: number;
	type: 'success' | 'error' | 'info';
	message: string;
}

let toasts = $state<Toast[]>([]);
let nextId = 0;

export function addToast(message: string, type: 'success' | 'error' | 'info' = 'info') {
	const id = nextId++;
	toasts.push({ id, type, message });
	setTimeout(() => {
		toasts = toasts.filter(t => t.id !== id);
	}, 3000);
}

export function getToasts() {
	return toasts;
}

export function removeToast(id: number) {
	toasts = toasts.filter(t => t.id !== id);
}
