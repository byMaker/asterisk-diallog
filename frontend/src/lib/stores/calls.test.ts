import { describe, it, expect, beforeEach } from 'vitest';
import { CallsStore } from './calls.svelte.js';
import type { CallSummary } from '$lib/types';

describe('CallsStore', () => {
	let store: CallsStore;

	beforeEach(() => {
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
});
