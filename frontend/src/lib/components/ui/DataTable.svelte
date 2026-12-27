<script lang="ts">
	interface Column<T> {
		header: string;
		accessor: keyof T | ((item: T) => any);
		class?: string;
	}

	interface Props<T> {
		data: T[];
		columns: Column<T>[];
		emptyMessage?: string;
	}

	let { data, columns, emptyMessage = 'No hay registros disponibles' }: Props<any> = $props();
</script>

<div class="w-full overflow-x-auto rounded-xl border border-zinc-800 bg-zinc-900">
	<table class="w-full text-left text-sm text-zinc-300">
		<thead class="bg-zinc-950 text-xs uppercase text-zinc-400 border-b border-zinc-800">
			<tr>
				{#each columns as col}
					<th scope="col" class="px-6 py-3 font-semibold {col.class || ''}">{col.header}</th>
				{/each}
			</tr>
		</thead>
		<tbody class="divide-y divide-zinc-800">
			{#if data.length === 0}
				<tr>
					<td colspan={columns.length} class="px-6 py-8 text-center text-zinc-500">
						{emptyMessage}
					</td>
				</tr>
			{:else}
				{#each data as row}
					<tr class="hover:bg-zinc-800/50 transition-colors">
						{#each columns as col}
							<td class="px-6 py-4 whitespace-nowrap {col.class || ''}">
								{typeof col.accessor === 'function' ? col.accessor(row) : row[col.accessor]}
							</td>
						{/each}
					</tr>
				{/each}
			{/if}
		</tbody>
	</table>
</div>
