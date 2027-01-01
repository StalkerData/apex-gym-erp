<script lang="ts">
	import { onMount } from 'svelte';
	import { cajasApi, type CajasTurnoDTO, type ArqueoResponseDTO } from '#lib/api/endpoints/cajas.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import { formatCOP } from '#lib/utils/formatters';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let cajaActual = $state<CajasTurnoDTO | null>(null);
	let loading = $state(true);

	// Apertura Form
	let baseInicial = $state<number>(50000);

	// Arqueo & Cierre Modal State
	let isArqueoCierreModalOpen = $state(false);
	let arqueoData = $state<ArqueoResponseDTO | null>(null);
	let loadingArqueo = $state(false);
	let efectivoContado = $state<number>(0);
	let observacionesCierre = $state('');

	let diferenciaCalculada = $derived(
		arqueoData ? efectivoContado - arqueoData.total_efectivo_esperado : 0
	);

	async function loadCaja() {
		loading = true;
		try {
			cajaActual = await cajasApi.getCajaActual();
		} catch (err: any) {
			toastState.error(err.message || 'Error al consultar estado de caja');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadCaja();
	});

	async function handleAbrirCaja(e: Event) {
		e.preventDefault();
		try {
			cajaActual = await cajasApi.abrirCaja(Number(baseInicial));
			toastState.success('Turno de caja abierto exitosamente');
		} catch (err: any) {
			toastState.error(err.message || 'Error al abrir caja');
		}
	}

	async function openArqueoCierreModal() {
		if (!cajaActual) return;
		isArqueoCierreModalOpen = true;
		loadingArqueo = true;
		try {
			arqueoData = await cajasApi.getArqueo(cajaActual.id);
			efectivoContado = arqueoData.total_efectivo_esperado; // prefill with expected
			observacionesCierre = '';
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar arqueo de caja');
		} finally {
			loadingArqueo = false;
		}
	}

	async function handleCerrarCaja(e: Event) {
		e.preventDefault();
		if (!cajaActual || !arqueoData) return;
		try {
			await cajasApi.cerrarCaja(cajaActual.id, {
				efectivo_contado_fisico: Number(efectivoContado),
				observaciones: observacionesCierre || undefined
			});
			toastState.success('Turno de caja cerrado exitosamente');
			isArqueoCierreModalOpen = false;
			await loadCaja();
		} catch (err: any) {
			toastState.error(err.message || 'Error al cerrar caja');
		}
	}
</script>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-gray-900 tracking-tight">POS & Control de Caja Diaria</h1>
			<p class="text-sm text-gray-600">Gestión de turnos de caja, apertura, arqueo y conciliación de transferencias.</p>
		</div>
	</div>

	{#if loading}
		<div class="bg-white p-12 text-center rounded-xl shadow-xs border border-gray-200 text-gray-500">
			Cargando estado del turno de caja...
		</div>
	{:else if !cajaActual}
		<!-- No open box: Opening form -->
		<div class="max-w-md mx-auto bg-white p-8 rounded-2xl shadow-sm border border-gray-200 space-y-6">
			<div class="text-center space-y-2">
				<div class="text-3xl">🪙</div>
				<h2 class="text-lg font-bold text-gray-900">Apertura de Turno de Caja</h2>
				<p class="text-xs text-gray-500">Para iniciar operaciones de venta o cobro, es obligatorio registrar la base inicial en efectivo en la caja.</p>
			</div>

			<form onsubmit={handleAbrirCaja} class="space-y-4">
				<div>
					<label for="base-inicial" class="block text-xs font-medium text-gray-700 mb-1">Base Inicial en Efectivo (COP) *</label>
					<Input id="base-inicial" type="number" min="0" bind:value={baseInicial} required placeholder="Ej. 100000" />
					<p class="text-[11px] text-gray-500 mt-1">Monto en billetes y monedas físicos al abrir el turno.</p>
				</div>
				<Button variant="primary" type="submit" class="w-full">Abrir Turno de Caja</Button>
			</form>
		</div>
	{:else}
		<!-- Box is open: Banner & POS placeholder container -->
		<div class="bg-emerald-50 border border-emerald-200 p-6 rounded-2xl flex flex-col sm:flex-row items-center justify-between gap-4">
			<div class="space-y-1">
				<div class="flex items-center gap-2">
					<Badge variant="success">TURNO ABIERTO</Badge>
					<span class="text-xs text-emerald-800 font-mono">ID Turno: #{cajaActual.id}</span>
				</div>
				<p class="text-sm font-medium text-emerald-900">
					Aperturado el {new Date(cajaActual.fecha_apertura).toLocaleString()} con una base inicial de <strong class="font-mono">{formatCOP(cajaActual.base_inicial_efectivo)}</strong>.
				</p>
			</div>

			<div class="flex items-center gap-3">
				<Button variant="primary" onclick={openArqueoCierreModal}>
					📊 Arqueo y Cierre de Caja
				</Button>
			</div>
		</div>

		<!-- POS / Sales counter placeholder container prepared for [FEAT-04.4] -->
		<div class="bg-white p-8 rounded-xl shadow-xs border border-gray-200 text-center space-y-4">
			<div class="text-4xl">⚡</div>
			<h2 class="text-lg font-bold text-gray-900">Mostrador de Venta Rápida (POS)</h2>
			<p class="text-sm text-gray-600 max-w-md mx-auto">
				La caja se encuentra abierta y lista. El mostrador rápido de cobro de suscripciones y productos de tienda quedará habilitado en la siguiente iteración ([FEAT-04.4]).
			</p>
		</div>
	{/if}
</div>

<!-- Modal Arqueo & Cierre de Caja -->
<Modal isOpen={isArqueoCierreModalOpen} title="Arqueo y Cierre de Turno de Caja" onClose={() => isArqueoCierreModalOpen = false}>
	<div class="space-y-6 max-h-[80vh] overflow-y-auto pr-1">
		{#if loadingArqueo}
			<div class="py-8 text-center text-sm text-gray-500">Calculando arqueo financiero...</div>
		{:else if arqueoData}
			<!-- Resumen Financiero -->
			<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
				<div class="bg-gray-50 p-3 rounded-xl border border-gray-200">
					<div class="text-[11px] text-gray-500 uppercase font-medium">Base Inicial</div>
					<div class="text-sm font-bold font-mono text-gray-900 mt-1">{formatCOP(arqueoData.base_inicial_efectivo)}</div>
				</div>
				<div class="bg-gray-50 p-3 rounded-xl border border-gray-200">
					<div class="text-[11px] text-gray-500 uppercase font-medium">Efectivo Recaudado</div>
					<div class="text-sm font-bold font-mono text-emerald-700 mt-1">{formatCOP(arqueoData.total_efectivo_recaudado)}</div>
				</div>
				<div class="bg-gray-50 p-3 rounded-xl border border-gray-200">
					<div class="text-[11px] text-gray-500 uppercase font-medium">Transferencias</div>
					<div class="text-sm font-bold font-mono text-indigo-700 mt-1">{formatCOP(arqueoData.total_transferencias_recaudado)}</div>
				</div>
				<div class="bg-indigo-50 p-3 rounded-xl border border-indigo-200">
					<div class="text-[11px] text-indigo-800 uppercase font-medium">Efectivo Esperado</div>
					<div class="text-sm font-bold font-mono text-indigo-900 mt-1">{formatCOP(arqueoData.total_efectivo_esperado)}</div>
				</div>
			</div>

			<!-- Desglose de Transferencias (Bre-B / Nequi / etc.) con Referencia -->
			<div class="space-y-2">
				<h3 class="text-xs font-bold uppercase tracking-wider text-gray-700">Desglose de Transferencias Registradas</h3>
				{#if arqueoData.transferencias_detalle.length === 0}
					<div class="text-xs text-gray-500 italic p-3 bg-gray-50 rounded-lg">No hay transferencias o pagos online registrados en este turno.</div>
				{:else}
					<div class="space-y-2 max-h-48 overflow-y-auto">
						{#each arqueoData.transferencias_detalle as tr}
							<div class="bg-gray-50 p-2.5 rounded-lg border border-gray-200 text-xs flex items-center justify-between gap-2">
								<div>
									<div class="font-medium text-gray-900">{tr.metodo_pago_nombre} — <span class="font-mono text-indigo-700 font-bold">Ref: {tr.referencia_transaccion ?? 'SIN REF'}</span></div>
									<div class="text-[10px] text-gray-500">{new Date(tr.fecha_pago).toLocaleString()} | Cajero: {tr.cajero_email}</div>
								</div>
								<div class="font-mono font-bold text-gray-900">{formatCOP(tr.monto_total)}</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Formulario Cierre & Cuadre -->
			<form onsubmit={handleCerrarCaja} class="space-y-4 pt-2 border-t border-gray-200">
				<div>
					<label for="efectivo-contado" class="block text-xs font-medium text-gray-700 mb-1">Efectivo Contado Físico en Caja (COP) *</label>
					<Input id="efectivo-contado" type="number" min="0" bind:value={efectivoContado} required />
					<p class="text-[11px] text-gray-500 mt-1">Cuente billetes y monedas físicos y digite el total.</p>
				</div>

				<!-- Live Difference Box -->
				<div class={`p-4 rounded-xl border text-sm flex items-center justify-between ${diferenciaCalculada === 0 ? 'bg-emerald-50 border-emerald-200 text-emerald-900' : diferenciaCalculada > 0 ? 'bg-blue-50 border-blue-200 text-blue-900' : 'bg-red-50 border-red-200 text-red-900'}`}>
					<div>
						<div class="font-bold">
							{#if diferenciaCalculada === 0}
								¡Cuadre Exacto! (Sin diferencia)
							{:else if diferenciaCalculada > 0}
								Sobrante en Caja (Exceso)
							{:else}
								Faltante en Caja (Déficit)
							{/if}
						</div>
						<div class="text-xs opacity-80">Efectivo contado vs. Esperado</div>
					</div>
					<div class="text-base font-bold font-mono">
						{diferenciaCalculada > 0 ? `+${formatCOP(diferenciaCalculada)}` : formatCOP(diferenciaCalculada)}
					</div>
				</div>

				<div>
					<label for="cierre-obs" class="block text-xs font-medium text-gray-700 mb-1">Observaciones / Justificación de Diferencia</label>
					<textarea
						id="cierre-obs"
						bind:value={observacionesCierre}
						rows="2"
						class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
						placeholder="Notas sobre sobrantes o faltantes si aplica..."
					></textarea>
				</div>

				<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
					<Button variant="outline" type="button" onclick={() => isArqueoCierreModalOpen = false}>Cancelar</Button>
					<Button variant="primary" type="submit">Confirmar Cierre de Turno</Button>
				</div>
			</form>
		{/if}
	</div>
</Modal>
