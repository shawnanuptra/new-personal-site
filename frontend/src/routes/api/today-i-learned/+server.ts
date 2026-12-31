import type { RequestHandler } from './$types';
import { SERVER_HOST } from '$env/static/private';

export const GET: RequestHandler = ({ url }) => {
	return fetch(`${SERVER_HOST}/today-i-learned${url.search}`);
};
