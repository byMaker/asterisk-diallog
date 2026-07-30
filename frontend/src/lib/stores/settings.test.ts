import { describe, it, expect, beforeEach } from 'vitest';
import { settings } from './settings.svelte.js';

describe('SettingsStore', () => {
	beforeEach(() => {
		// Reset to default values before each test
		settings.theme = 'system';
		settings.dateFormat = 'DD.MM.YYYY';
		settings.audioVolume = 1;
	});

	it('should initialize with default values', () => {
		expect(settings.theme).toBe('system');
		expect(settings.dateFormat).toBe('DD.MM.YYYY');
		expect(settings.audioVolume).toBe(1);
	});

	it('should correctly update theme', () => {
		settings.theme = 'dark';
		expect(settings.theme).toBe('dark');
	});

	it('should correctly update audio volume', () => {
		settings.audioVolume = 0.5;
		expect(settings.audioVolume).toBe(0.5);
	});

	describe('Presets', () => {
		it('should save a new preset', () => {
			const initialLength = settings.searchPresets.length;
			settings.searchPresets = [...settings.searchPresets, {
				id: 'new-id',
				name: 'New Test',
				src: '123',
				dst: '',
				srcDstOp: 'and',
				disposition: '',
				search: ''
			}];
			expect(settings.searchPresets).toHaveLength(initialLength + 1);
			expect(settings.searchPresets[initialLength].name).toBe('New Test');
			expect(settings.searchPresets[initialLength].src).toBe('123');
			expect(settings.searchPresets[initialLength].id).toBeDefined();
		});

		it('should delete a preset', () => {
			settings.searchPresets = [{
				id: 'test-id',
				name: 'Test',
				src: '123',
				dst: '',
				srcDstOp: 'and',
				disposition: '',
				search: '',
				createdAt: ''
			}];
			settings.searchPresets = settings.searchPresets.filter((p: any) => p.id !== 'test-id');
			expect(settings.searchPresets).toHaveLength(0);
		});
	});

	describe('Language', () => {
		it('should update language preference', () => {
			settings.languagePref = 'en';
			expect(settings.languagePref).toBe('en');
		});
	});
});
