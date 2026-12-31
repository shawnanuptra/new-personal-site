import type { ApiResponse, EntriesResponse } from '$lib/types/api';
import type { PageServerLoad } from './$types';
import { error as errorRedirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ fetch }) => {
	const response = await fetch('/api/today-i-learned?count=99');

	const entriesJson = await response.json();

	const { data, error }: ApiResponse<EntriesResponse> = entriesJson;

	if (!error) {
		const { entries } = data;

		return {
			entries,
		};
	}

	// redirect if api call is error
	errorRedirect(500, { message: error });
};
