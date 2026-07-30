import { describe, it, expect, beforeEach, vi } from 'vitest';
import { CallsStore } from './calls.svelte.js';
import type { CallSummary } from '$lib/types';
import { api } from '$lib/api';

vi.mock('$lib/api', () => ({
	api: {
		getCalls: vi.fn().mockResolvedValue({
			data: [{ id: 1 }],
			total: 1,
			summary: {}
		})
	}
}));

describe('CallsStore', () => {
	let store: CallsStore;

	beforeEach(() => {
		vi.clearAllMocks();
		store = new CallsStore();
	});

	it('should calculate totalSummaryCalls correctly', () => {
		expect(store.totalSummaryCalls).toBe(0);

		store.callSummary = {
			answered_count: 5,
			no_answer_count: 2,
			busy_count: 1,
			failed_count: 2,
			total_duration: 1000,
			total_talk_time: 500,
			avg_talk_time: 100,
			avg_duration: 200,
			total_calls: 10
		} as CallSummary;

		expect(store.totalSummaryCalls).toBe(10);
	});

	it('should calculate asrPercentage correctly', () => {
		expect(store.asrPercentage).toBe(0);

		store.callSummary = {
			answered_count: 5,
			no_answer_count: 5,
			busy_count: 0,
			failed_count: 0,
			total_duration: 0,
			total_talk_time: 0,
			avg_talk_time: 0,
			avg_duration: 0,
			total_calls: 10
		} as CallSummary;

		// 5 answered out of 10 total = 50%
		expect(store.asrPercentage).toBe(50);
	});

	it('should calculate acdSeconds correctly', () => {
		expect(store.acdSeconds).toBe(0);

		store.callSummary = {
			answered_count: 5,
			no_answer_count: 0,
			busy_count: 0,
			failed_count: 0,
			total_duration: 1000,
			total_talk_time: 500,
			avg_talk_time: 0,
			avg_duration: 0,
			total_calls: 5
		} as CallSummary;

		// 500 total talk time / 5 answered = 100 seconds
		expect(store.acdSeconds).toBe(100);
	});

	describe('loadCalls', () => {
		it('should load calls and update store state correctly', async () => {
			await store.loadCalls();
			
			expect(store.calls).toHaveLength(1);
			expect(store.calls[0].id).toBe(1);
			expect(store.totalCalls).toBe(1);
			expect(store.callSummary).not.toBeNull();
			expect(store.loading).toBe(false);
			expect(store.error).toBeNull();
		});

		it('should reset currentPage to 1 if no calls returned and currentPage > 1', async () => {
			store.currentPage = 2;
			// next call returns empty
			vi.mocked(api.getCalls).mockResolvedValueOnce({
				data: [],
				total: 0,
				summary: null
			});

			await store.loadCalls();

			expect(store.currentPage).toBe(1);
			// We called getCalls twice (once for page 2 which was empty, once for page 1)
			expect(api.getCalls).toHaveBeenCalledTimes(2);
		});
	});
	describe('Pagination', () => {
		it('should go to next page if not at end', () => {
			store.totalCalls = 1000;
			store.currentPage = 1;
			store.nextPage();
			expect(store.currentPage).toBe(2);
			expect(api.getCalls).toHaveBeenCalled();
		});

		it('should go to prev page if > 1', () => {
			store.currentPage = 2;
			store.prevPage();
			expect(store.currentPage).toBe(1);
			expect(api.getCalls).toHaveBeenCalled();
		});
	});

	describe('Sorting', () => {
		it('should handle sorting on same column (toggles dir)', () => {
			store.sortBy = 'calldate';
			store.sortDir = 'desc';
			
			store.handleSort('calldate');
			
			expect(store.sortDir).toBe('asc');
			expect(store.currentPage).toBe(1);
			expect(api.getCalls).toHaveBeenCalled();
		});

		it('should handle sorting on different column (resets dir)', () => {
			store.sortBy = 'calldate';
			
			store.handleSort('src');
			
			expect(store.sortBy).toBe('src');
			expect(store.sortDir).toBe('desc');
			expect(store.currentPage).toBe(1);
			expect(api.getCalls).toHaveBeenCalled();
		});
	});

	describe('Presets', () => {
		it('should apply preset and reset page', async () => {
			store.currentPage = 2;
			// Mock the settings module to return our preset
			const { settings } = await import('./settings.svelte.js');
			settings.searchPresets = [{
				id: 'test-preset',
				name: 'Test',
				src: '100',
				dst: '',
				srcDstOp: 'and',
				disposition: 'ANSWERED',
				search: 'keyword',
				createdAt: new Date().toISOString()
			}];

			store.applyPreset(settings.searchPresets[0]);

			expect(store.filterSrc).toBe('100');
			expect(store.filterDst).toBe('');
			expect(store.filterStatus).toBe('ANSWERED');
			expect(store.filterSearch).toBe('keyword');
			expect(store.activePresetId).toBe('test-preset');
			expect(store.currentPage).toBe(1);
			expect(api.getCalls).toHaveBeenCalled();
		});
	});
});
