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
});
