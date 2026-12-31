import type { ApiResponse, BlogsResponse, EntriesResponse, ProjectsResponse } from '$lib/types/api';
import type { PageServerLoad } from './$types';
import { error as errorRedirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ fetch }) => {
	const [projectsResponse, blogsResponse, entriesResponse] = await Promise.all([
		fetch('/api/projects'),
		fetch('/api/blogs'),
		fetch('/api/today-i-learned'),
	]);

	const [projectsJson, blogsJson, entriesJson] = await Promise.all([
		projectsResponse.json(),
		blogsResponse.json(),
		entriesResponse.json(),
	]);

	const { data: projectsData, error: projectsErr }: ApiResponse<ProjectsResponse> = projectsJson;
	const { data: blogsData, error: blogsErr }: ApiResponse<BlogsResponse> = blogsJson;
	const { data: entriesData, error: entriesErr }: ApiResponse<EntriesResponse> = entriesJson;

	if (!projectsErr && !blogsErr && !entriesErr) {
		const { projects } = projectsData;
		const { blogs } = blogsData;
		const { entries } = entriesData;

		return {
			projects,
			blogs,
			entries,
		};
	}

	// redirect if api call is error
	errorRedirect(500, { message: projectsErr + '\n' + blogsErr + '\n' + entriesErr });
};
