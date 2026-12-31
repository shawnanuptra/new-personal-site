import type { ApiResponse, ProjectsResponse } from '$lib/types/api';
import type { PageServerLoad } from './$types';
import { error as errorRedirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ fetch }) => {
	const response = await fetch('/api/projects?count=99');

	const projectsJson = await response.json();

	const { data, error }: ApiResponse<ProjectsResponse> = projectsJson;

	if (!error) {
		const { projects } = data;

		return {
			projects
		};
	}

	// redirect if api call is error
	errorRedirect(500, { message: error });
};
