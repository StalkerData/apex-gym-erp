<script lang="ts">
	interface Props {
		variant?: 'success' | 'warning' | 'danger' | 'info' | 'neutral';
		children?: import('svelte').Snippet;
		class?: string;
	}

	let { variant = 'neutral', children, class: className = '' }: Props = $props();

	const variantClasses = {
		success: 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20',
		warning: 'bg-amber-500/10 text-amber-400 border border-amber-500/20',
		danger: 'bg-red-500/10 text-red-400 border border-red-500/20',
		info: 'bg-sky-500/10 text-sky-400 border border-sky-500/20',
		neutral: 'bg-zinc-800 text-zinc-300 border border-zinc-700'
	};
</script>

<span
	class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium {variantClasses[variant]} {className}"
>
	{#if children}
		{@render children()}
	{/if}
</span>
