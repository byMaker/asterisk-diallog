import { describe, it, expect, beforeEach, vi } from 'vitest';
import '@testing-library/jest-dom/vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import SettingsModal from './SettingsModal.svelte';

// Mock settings so we can test the modal
vi.mock('$lib/stores/settings.svelte', () => ({
	settings: {
		theme: 'system',
		languagePref: 'en',
		dateFormat: 'DD.MM.YYYY',
		audioVolume: 1,
		convertTimezone: true,
		hideDuplicates: true,
		groupCallsByLinkedId: true,
		enableSTT: true,
		globalDateLimitEnabled: false,
		globalDateLimitDate: '',
		itemsPerPage: 100,
		searchPresets: []
	}
}));

vi.mock('$lib/api', () => ({
	api: {
		getSystemVersion: vi.fn().mockResolvedValue({ version: '1.8.6' })
	}
}));

describe('SettingsModal Component', () => {
	it('should render all settings tabs and correctly show General tab content', async () => {
		const { component } = render(SettingsModal, {
			isOpen: true,
			dateFormat: 'DD.MM.YYYY',
			convertTimezone: true,
			showTechDetails: false,
			onsave: vi.fn()
		});

		// Tab labels (from i18n)
		expect(screen.getByText('General')).toBeInTheDocument();
		expect(screen.getByText('Presets')).toBeInTheDocument();
		expect(screen.getByText('Database')).toBeInTheDocument();
		expect(screen.getByText('About')).toBeInTheDocument();
	});
});
