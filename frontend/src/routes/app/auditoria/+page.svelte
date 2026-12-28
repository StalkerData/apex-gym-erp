<script lang="ts">
	import { onMount } from 'svelte';
	import { seguridadApi, type AuditLogDTO } from '#lib/api/endpoints/seguridad.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let logs = $state<AuditLogDTO[]>([]);
	let loading = $state(false);
	let filterTabla = $state('');

	let isDetailOpen = $state(false);
	let selectedLog = $state<AuditLogDTO | null>(null);

	async function loadLogs() {
		loading = true;
		try {
			const res = await seguridadApi.listAuditLogs(filterTabla);
			logs = res.data;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar registros de auditoría');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		if (session.rol === 'ADMIN') {
			loadLogs();
		}
	});
</script>

<div class="flex flex-col gap-6">
	<div>
		<h1 class="text-3xl font-bold text-white">Visor de Auditoría</h1>
		<p class="text-sm text-zinc-400">Bitácora inmutable de operaciones críticas en el sistema</p>
	</div>

	{#if session.rol !== 'ADMIN'}
		<div class="p-6 bg-red-950/30 border border-red-900/50 rounded-2xl text-red-400">
			Acceso denegado. Solo el rol Administrador puede consultar la auditoría.
		</div>
	{:else}
		<div class="flex items-center gap-4 bg-zinc-900 border border-zinc-800 p-4 rounded-xl">
			<Input placeholder="Filtrar por tabla (ej. planes, pagos_recibos)..." bind:value={filterTabla} />
			<Button onclick={loadLogs} variant="primary">Filtrar</Button>
		</div>

		<div class="w-full overflow-x-auto rounded-xl border border-zinc-800 bg-zinc-900">
			<table class="w-full text-left text-sm text-zinc-300">
				<thead class="bg-zinc-950 text-xs uppercase text-zinc-400 border-b border-zinc-800">
					<tr>
						<th class="px-6 py-3">ID</th>
						<th class="px-6 py-3">Fecha / Hora</th>
						<th class="px-6 py-3">Usuario</th>
						<th class="px-6 py-3">Tabla</th>
						<th class="px-6 py-3">Registro ID</th>
						<th class="px-6 py-3">Acción</th>
						<th class="px-6 py-3 text-right">Detalle JSON</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-zinc-800">
					{#each logs as log}
						<tr class="hover:bg-zinc-800/50 transition-colors">
							<td class="px-6 py-4 font-mono text-xs">{log.id}</td>
							<td class="px-6 py-4 text-xs text-zinc-400">
								{new Date(log.fecha_hora).toLocaleString()}
							</td>
							<td class="px-6 py-4 font-medium text-white">{log.usuario_email ?? 'Sistema'}</td>
							<td class="px-6 py-4 font-mono text-xs text-indigo-400">{log.tabla_afectada}</td>
							<td class="px-6 py-4 font-mono text-xs">{log.registro_id}</td>
							<td class="px-6 py-4">
								<Badge
									variant={log.accion === 'INSERT'
										? 'success'
										: log.accion === 'UPDATE'
											? 'warning'
											: 'danger'}
								>
									{log.accion}
								</Badge>
							</td>
							<td class="px-6 py-4 text-right">
								<Button
									onclick={() => {
										selectedLog = log;
										isDetailOpen = true;
									}}
									variant="outline"
									size="sm"
								>
									Ver Cambios
								</Button>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>

<!-- Modal Detalle Comparador JSON -->
<Modal
	isOpen={isDetailOpen}
	title="Detalle de Auditoría (Antes vs Después)"
	onClose={() => (isDetailOpen = false)}
>
	{#if selectedLog}
		<div class="flex flex-col gap-4 text-xs font-mono">
			<div>
				<p class="text-zinc-400 mb-1">Datos Anteriores (antes):</p>
				<pre class="bg-zinc-950 p-3 rounded-lg border border-zinc-800 overflow-x-auto text-amber-400">
					{selectedLog.datos_anteriores ? JSON.stringify(selectedLog.datos_anteriores, null, 2) : 'N/A (Inserción)'}
				</pre>
			</div>
			<div>
				<p class="text-zinc-400 mb-1">Datos Nuevos (después):</p>
				<pre class="bg-zinc-950 p-3 rounded-lg border border-zinc-800 overflow-x-auto text-emerald-400">
					{selectedLog.datos_nuevos ? JSON.stringify(selectedLog.datos_nuevos, null, 2) : 'N/A (Eliminación)'}
				</pre>
			</div>
		</div>
	{/if}
</Modal>
