<script lang="ts">
	import { client } from '#lib/api/client';
	import { formatCOP } from '#lib/utils/formatters';
	import { toastState } from '#lib/state/toast.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let healthStatus = $state<{ status: string; database: string } | null>(null);
	let loading = $state<boolean>(false);
	let errorMessage = $state<string | null>(null);

	async function checkHealth() {
		loading = true;
		errorMessage = null;
		try {
			const data = await client<{ status: string; database: string }>('/health');
			healthStatus = data;
			toastState.success('Salud del sistema verificada correctamente');
		} catch (err: any) {
			errorMessage = err.message || 'Error al conectar con la API';
			toastState.error(errorMessage || 'Error desconocido');
		} finally {
			loading = false;
		}
	}
</script>

<div class="flex-1 flex items-center justify-center p-6">
	<div
		class="max-w-md w-full bg-zinc-900 border border-zinc-800 rounded-2xl p-8 shadow-xl flex flex-col gap-6"
	>
		<div class="flex flex-col gap-2">
			<h1 class="text-2xl font-bold text-white">Apex Gym ERP</h1>
			<p class="text-sm text-zinc-400">Cimientos Frontend Svelte 5 + Tailwind 4</p>
		</div>

		<div class="flex flex-col gap-3 p-4 bg-zinc-950 rounded-xl border border-zinc-800">
			<div class="flex items-center justify-between">
				<span class="text-sm text-zinc-400">Formato COP (150.000):</span>
				<span class="text-sm font-semibold text-emerald-400">{formatCOP(150000)}</span>
			</div>
			<div class="flex items-center justify-between">
				<span class="text-sm text-zinc-400">Estado Base de Datos:</span>
				{#if healthStatus}
					<Badge variant={healthStatus.database === 'ok' ? 'success' : 'danger'}>
						{healthStatus.database}
					</Badge>
				{:else}
					<Badge variant="neutral">Sin verificar</Badge>
				{/if}
			</div>
			{#if healthStatus}
				<div class="flex items-center justify-between">
					<span class="text-sm text-zinc-400">API Status:</span>
					<span class="text-xs text-zinc-300 font-mono">{healthStatus.status}</span>
				</div>
			{/if}
			{#if errorMessage}
				<p class="text-xs text-red-400 mt-1">{errorMessage}</p>
			{/if}
		</div>

		<Button onclick={checkHealth} disabled={loading} variant="primary" size="md">
			{loading ? 'Verificando...' : 'Consultar Health Check (/api/v1/health)'}
		</Button>
	</div>
</div>
