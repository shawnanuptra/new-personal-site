<script lang="ts">
	import BlogCard from '$lib/shared/BlogCard.svelte';

	const { data } = $props();
	const { blogs } = data;
</script>

<main>
	<header>
		<h1 class="title">Blogs</h1>
		<p class="subtitle">
			Personal experiences, learnings, and thoughts. Come build a parasocial relationship with
			me!
		</p>
	</header>

	<div class="blog-cards">
		{#each blogs as blog (blog.slug)}
			<BlogCard {blog} />
		{/each}
	</div>
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		flex-shrink: 1;

		margin: 0 auto;

		max-width: var(--max-width-xlg);
		width: 100%;

		padding: 2rem;
		border: 3px solid var(--black);
		box-shadow: var(--box-shadow);
		border-radius: var(--border-radius-md);
		background-color: var(--white);
		gap: 1.5rem;
	}

	.title {
		font-size: 3rem;
	}

	.subtitle {
		font-size: 1.25rem;
	}

	header {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}

	.blog-cards {
		display: flex;
		flex-direction: column;
		gap: 2rem;
	}
</style>
