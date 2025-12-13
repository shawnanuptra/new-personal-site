import type { ApiResponse, BlogsResponse } from '$lib/types/api';
import type { PageServerLoad } from './$types';
import { error as errorRedirect } from '@sveltejs/kit'

export const load: PageServerLoad = async ({ fetch }) => {
	const response = await fetch('/api/blogs?count=99');

	const blogsJson = await response.json();

	const { data, error }: ApiResponse<BlogsResponse> = blogsJson;

	if (!error) {
		const { blogs } = data;

		return {
			blogs
		};
	}

	// redirect if api call is error
	errorRedirect(500, { message: error })
}
