<script lang="ts">
	import { formatDate } from '$lib/formatDate';
	import type { Project } from '$lib/types/api';

	const { project }: { project: Project } = $props();
</script>

<article class="card">
	<div class="card-body">
		<div class="card-heading">
			<div class="card-title-wrapper">
				<a class="card-title" href={'projects/' + project.slug}>{project.title}</a>
			</div>
			{#if project.publishedAt}
				<time class="card-date" datetime={project.publishedAt}
					>{formatDate(project.publishedAt)}</time
				>
			{/if}
		</div>
		<p class="card-content">{project.description}</p>
	</div>
</article>

<style>
	.card {
		position: relative;
		display: flex;
		flex-direction: row;
		gap: 1rem;
		background-color: var(--white);

		border: 2px dashed var(--black);
		border-radius: var(--border-radius-md);
		padding: 2rem;
		transition: all 150ms ease-in-out;

		&:hover,
		&:focus-within {
			border: 2px solid var(--black);
			box-shadow: var(--box-shadow-lg);
			transform: translateX(10px) translateY(-10px);
		}
	}

	.card-body {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
		width: 100%;
	}

	.card-heading {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}

	.card-date {
		font-size: 0.9rem;
		font-style: italic;
	}

	.card-title {
		font-size: 2.5rem;
		font-weight: bold;
		text-decoration-style: dashed;
		color: var(--black);
		transition: color 150ms 300ms ease-in-out;

		/* stretch the hitbox */
		&::after {
			position: absolute;
			content: '';
			inset: 0;
			z-index: 1;
		}

		&:hover,
		&:focus,
		&:focus-visible {
			outline: none;
			box-shadow: none;
			background: linear-gradient(to bottom, var(--white) 0%, var(--white) 63%, #fdff32 63%);
		}
	}
</style>
