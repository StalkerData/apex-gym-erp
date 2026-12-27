<script lang="ts">
	interface Props {
		isOpen: boolean;
		title?: string;
		onClose: () => void;
		children?: import('svelte').Snippet;
		footer?: import('svelte').Snippet;
	}

	let { isOpen, title, onClose, children, footer }: Props = $props();
</script>

{#if isOpen}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-xs p-4">
		<div
			class="relative w-full max-w-lg bg-zinc-900 border border-zinc-800 rounded-xl shadow-2xl overflow-hidden flex flex-col max-h-[90vh]"
			role="dialog"
			aria-modal="true"
		>
			{#if title}
				<div class="flex items-center justify-between px-6 py-4 border-b border-zinc-800">
					<h3 class="text-lg font-semibold text-zinc-100">{title}</h3>
					<button
						onclick={onClose}
						class="text-zinc-400 hover:text-zinc-100 transition-colors p-1 rounded-lg hover:bg-zinc-800 cursor-pointer"
						aria-label="Cerrar modal"
					>
						✕
					</button>
				</div>
			{/if}

			<div class="p-6 overflow-y-auto flex-1 text-zinc-300">
				{#if children}
					{@render children()}
				{/if}
			</div>

			{#if footer}
				<div class="flex items-center justify-end gap-3 px-6 py-4 border-t border-zinc-800 bg-zinc-950/50">
					{@render footer()}
				</div>
			{/if}
		</div>
	</div>
{/if}
