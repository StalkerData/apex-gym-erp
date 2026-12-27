<script lang="ts">
	import '../app.css';
	import ToastContainer from '#lib/components/ui/ToastContainer.svelte';
	import favicon from '#lib/assets/favicon.svg';

	let { children } = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="min-h-screen bg-zinc-950 text-zinc-100 flex flex-col font-sans">
	<main class="flex-1 flex flex-col">
		{@render children()}
	</main>
	<ToastContainer />
</div>
