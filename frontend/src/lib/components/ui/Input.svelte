<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';

	interface Props extends HTMLInputAttributes {
		label?: string;
		error?: string;
		value?: string | number;
	}

	let {
		label,
		error,
		value = $bindable(''),
		class: className = '',
		id,
		...rest
	}: Props = $props();

	const inputId = $derived(id || `input-${Math.random().toString(36).substring(2, 9)}`);
</script>

<div class="flex flex-col gap-1.5 w-full">
	{#if label}
		<label for={inputId} class="text-xs font-medium text-zinc-300">
			{label}
		</label>
	{/if}
	<input
		id={inputId}
		bind:value
		class="w-full px-3 py-2 text-sm bg-zinc-900 border border-zinc-700 rounded-lg text-zinc-100 placeholder-zinc-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent disabled:opacity-50 {error ? 'border-red-500 focus:ring-red-500' : ''} {className}"
		{...rest}
	/>
	{#if error}
		<span class="text-xs text-red-400">{error}</span>
	{/if}
</div>
