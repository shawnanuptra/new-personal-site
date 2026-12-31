import type { ApiResponse, EntryResponse } from '$lib/types/api';
import type { PageServerLoad } from './$types';
import { error as errorRedirect } from '@sveltejs/kit';
import { getMarked } from '$lib/server/markdown';

export const load: PageServerLoad = async ({ fetch, params }) => {
	const marked = await getMarked();

	const entryResponse = await fetch('/api/today-i-learned/' + params.entry);
	const entryJson = await entryResponse.json();

	const { data, error: entryErr }: ApiResponse<EntryResponse> = entryJson;

	if (entryErr) {
		errorRedirect(500, { message: entryErr });
	}

	const { entry } = data;

	entry.markdownContent = await marked.parse(entry.markdownContent);

	return {
		entry,
	};
};
