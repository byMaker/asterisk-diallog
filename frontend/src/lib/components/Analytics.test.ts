import { describe, it, expect, beforeEach, vi } from 'vitest';
import '@testing-library/jest-dom/vitest';
import { render, screen, waitFor } from '@testing-library/svelte';
import Analytics from './Analytics.svelte';
import { api } from '$lib/api';

vi.mock('$lib/api', () => ({
	api: {
		getReportStats: vi.fn().mockResolvedValue({
			timeline: [{ date: '2023-01-01', answered: 5 }],
			top_sources: [],
			top_destinations: [],
			disposition: { answered: 5, no_answer: 0, busy: 0, failed: 0 }
		})
	}
}));

describe('Analytics Component', () => {
	it('should render analytics charts', async () => {
		render(Analytics, { params: 'test' });

		await waitFor(() => {
			expect(screen.getByText('Call Volume & Success')).toBeInTheDocument();
			expect(screen.getByText('Average Call Duration (ACD)')).toBeInTheDocument();
			expect(screen.getByText('Peak Concurrent Calls')).toBeInTheDocument();
		});
	});
});
