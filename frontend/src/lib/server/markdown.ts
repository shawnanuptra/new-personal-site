import { Marked } from 'marked';
import markedShiki from 'marked-shiki';
import { codeToHtml } from 'shiki';

let isInitialized = false;
const marked = new Marked();

// ref: https://shiki.style/guide/best-performance#cache-the-highlighter-instance
const initializeMarked = async () => {
	if (isInitialized) {
		return;
	}

	marked.use(
		markedShiki({
			async highlight(code, lang) {
				return await codeToHtml(code, { lang, theme: 'github-light' });
			},
		}),
	);

	isInitialized = true;
};

export const getMarked = async () => {
	await initializeMarked();
	return marked;
};
