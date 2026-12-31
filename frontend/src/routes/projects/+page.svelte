<script lang="ts">
	import ProjectCard from '$lib/shared/ProjectCard.svelte';

	const { data } = $props();
	const { projects } = data;
</script>

<main>
	<header>
		<h1 class="title">Projects</h1>
		<p class="subtitle">Some things I have built and tinkered with :3</p>
	</header>

	<div class="project-cards">
		{#each projects as project (project.slug)}
			<ProjectCard {project} />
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

	.project-cards {
		display: flex;
		flex-direction: column;
		gap: 2rem;
	}

	@media (max-width: 800px) {
		.project-cards {
			grid-template-columns: 1fr;
		}
	}
</style>
