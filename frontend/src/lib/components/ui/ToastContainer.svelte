<script lang="ts">
	import { toastState } from '#lib/state/toast.svelte';

	const typeClasses = {
		success: 'bg-emerald-900/90 border-emerald-700 text-emerald-100',
		error: 'bg-red-900/90 border-red-700 text-red-100',
		warning: 'bg-amber-900/90 border-amber-700 text-amber-100',
		info: 'bg-zinc-900/90 border-zinc-700 text-zinc-100'
	};
</script>

<div class="fixed bottom-4 right-4 z-50 flex flex-col gap-2 max-w-sm w-full pointer-events-none">
	{#each toastState.toasts as toast (toast.id)}
		<div
			class="pointer-events-auto flex items-center justify-between p-4 rounded-xl border shadow-xl backdrop-blur-md transition-all duration-300 animate-in fade-in slide-in-from-bottom-2 {typeClasses[
				toast.type as keyof typeof typeClasses
			]}"
			role="alert"
		>
			<p class="text-sm font-medium">{toast.message}</p>
			<button
				onclick={() => toastState.remove(toast.id)}
				class="ml-3 text-zinc-400 hover:text-white p-1 rounded-lg hover:bg-white/10 transition-colors cursor-pointer"
				aria-label="Cerrar notificación"
			>
				✕
			</button>
		</div>
	{/each}
</div>
