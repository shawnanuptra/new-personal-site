<script lang="ts">
	import EntryCard from '$lib/shared/EntryCard.svelte';

	const { data } = $props();
	const { entries } = data;
</script>

<main>
	<header>
		<h1 class="title">Today I Learned</h1>
		<p class="subtitle">For things that I have learned (and wrote about :))</p>
	</header>

	<div class="entry-cards">
		{#each entries as entry (entry.slug)}
			<EntryCard {entry} />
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

	.entry-cards {
		display: flex;
		flex-direction: column;
		gap: 2rem;
	}
</style>
