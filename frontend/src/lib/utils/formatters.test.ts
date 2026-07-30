import { describe, it, expect } from 'vitest';
import { parseDateTime } from './formatters.js';
import { formatChannel } from './channel.js';
import { formatCallerId } from './callerId.js';

describe('Formatters', () => {
	describe('parseDateTime', () => {
		const testDate = '2026-07-30T15:30:45Z';

		it('should format correctly for DD.MM.YYYY', () => {
			// convertTimezone = true (local time, depends on where tests run, so let's use convertTimezone = false for predictable test)
			const res = parseDateTime(testDate, 'DD.MM.YYYY', false);
			expect(res.date).toBe('30.07.2026');
			expect(res.time).toBe('15:30:45');
		});

		it('should format correctly for YYYY-MM-DD', () => {
			const res = parseDateTime(testDate, 'YYYY-MM-DD', false);
			expect(res.date).toBe('2026-07-30');
		});

		it('should handle empty input', () => {
			const res = parseDateTime('', 'DD.MM.YYYY', false);
			expect(res.date).toBe('');
			expect(res.time).toBe('');
		});
	});

	describe('formatChannel', () => {
		it('should strip everything after a dash', () => {
			expect(formatChannel('SIP/100-00000abc')).toBe('SIP/100');
		});
		it('should return dash if empty', () => {
			expect(formatChannel('')).toBe('-');
		});
	});

	describe('formatCallerId', () => {
		it('should extract name if different from src', () => {
			expect(formatCallerId('"John Doe" <100>', '100')).toBe('John Doe');
		});
		it('should return empty if name is same as src', () => {
			expect(formatCallerId('"100" <100>', '100')).toBe('');
		});
		it('should return empty if no quotes', () => {
			expect(formatCallerId('100', '100')).toBe('');
		});
	});
});
