<script lang="ts">
	import { onMount } from 'svelte';
	import { suscripcionesApi, type SuscripcionDTO } from '#lib/api/endpoints/suscripciones.api';
	import { clientesApi, type ClienteDTO } from '#lib/api/endpoints/clientes.api';
	import { catalogoApi, type PlanDTO } from '#lib/api/endpoints/catalogo.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import { formatCOP, formatFechaCO } from '#lib/utils/formatters';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let suscripciones = $state<SuscripcionDTO[]>([]);
	let clientes = $state<ClienteDTO[]>([]);
	let planes = $state<PlanDTO[]>([]);
	let loading = $state(true);
	let filtroEstado = $state<string>('TODAS');

	// Modal Asignacion / Reingreso
	let isCreateModalOpen = $state(false);
	let selectedClienteID = $state<number>(0);
	let selectedPlanID = $state<number>(0);
	let montoInscripcion = $state<number>(0);
	let fechaInicio = $state<string>(new Date().toISOString().split('T')[0]);

	let selectedPlan = $derived(planes.find(p => p.id === Number(selectedPlanID)));

	async function loadData() {
		loading = true;
		try {
			const [sRes, cRes, pRes] = await Promise.all([
				suscripcionesApi.listSuscripciones(filtroEstado),
				clientesApi.listClients(true),
				catalogoApi.listPlanes(true)
			]);
			suscripciones = sRes;
			clientes = cRes;
			planes = pRes;
			if (planes.length > 0 && selectedPlanID === 0) selectedPlanID = planes[0].id;
			if (clientes.length > 0 && selectedClienteID === 0) selectedClienteID = clientes[0].id;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar suscripciones');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadData();
	});

	function handleFilterChange(estado: string) {
		filtroEstado = estado;
		loadData();
	}

	function openCreateModal() {
		montoInscripcion = 50000;
		fechaInicio = new Date().toISOString().split('T')[0];
		isCreateModalOpen = true;
	}

	async function handleCreateSuscripcion(e: Event) {
		e.preventDefault();
		try {
			await suscripcionesApi.createSuscripcion({
				cliente_id: Number(selectedClienteID),
				plan_id: Number(selectedPlanID),
				monto_inscripcion: Number(montoInscripcion),
				fecha_inicio: fechaInicio
			});
			toastState.success('Suscripción asignada correctamente');
			isCreateModalOpen = false;
			await loadData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al asignar suscripción');
		}
	}

	async function handleRenovar(s: SuscripcionDTO) {
		try {
			await suscripcionesApi.renovarSuscripcion(s.id);
			toastState.success('Suscripción renovada exitosamente');
			await loadData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al renovar suscripción');
		}
	}

	async function handleUpdateEstado(s: SuscripcionDTO, nuevoEstado: string) {
		try {
			await suscripcionesApi.updateEstado(s.id, nuevoEstado);
			toastState.success(`Suscripción actualizada a ${nuevoEstado}`);
			await loadData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al actualizar estado');
		}
	}

	function getBadgeVariant(estado: string): 'success' | 'neutral' | 'danger' {
		switch (estado) {
			case 'ACTIVA': return 'success';
			case 'POR_VENCER': return 'neutral';
			case 'VENCIDA': return 'danger';
			case 'PAUSADA': return 'neutral';
			case 'CANCELADA': return 'danger';
			default: return 'neutral';
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-zinc-100 tracking-tight">Gestión de Suscripciones y Membresías</h1>
			<p class="text-sm text-zinc-400">Control de vigencias, renovaciones continuas y reingresos sin mora.</p>
		</div>

		{#if session.rol === 'ADMIN' || session.rol === 'RECEPCION'}
			<Button onclick={openCreateModal}>+ Asignar Membresía</Button>
		{/if}
	</div>

	<!-- Filtros rápidos por estado -->
	<div class="flex flex-wrap items-center gap-2 bg-zinc-900/80 border border-zinc-800 p-2 rounded-xl">
		{#each ['TODAS', 'ACTIVA', 'POR_VENCER', 'VENCIDA', 'PAUSADA', 'CANCELADA'] as est}
			<button
				onclick={() => handleFilterChange(est)}
				class="px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors {filtroEstado === est ? 'bg-indigo-600 text-white' : 'text-zinc-400 hover:text-zinc-100 bg-zinc-950/50'}"
			>
				{est}
			</button>
		{/each}
	</div>

	<!-- Tabla de Suscripciones -->
	{#if loading}
		<div class="flex justify-center items-center py-20 text-zinc-400">Cargando suscripciones...</div>
	{:else if suscripciones.length === 0}
		<div class="bg-zinc-900/40 border border-zinc-800 rounded-xl p-12 text-center text-zinc-400">
			No se encontraron suscripciones con el filtro seleccionado.
		</div>
	{:else}
		<div class="bg-zinc-900/80 border border-zinc-800 rounded-xl overflow-hidden shadow-xl">
			<div class="overflow-x-auto">
				<table class="w-full text-left text-sm text-zinc-300">
					<thead class="bg-zinc-950/80 text-xs uppercase text-zinc-400 border-b border-zinc-800">
						<tr>
							<th class="px-4 py-3">Socio</th>
							<th class="px-4 py-3">Plan / Modalidad</th>
							<th class="px-4 py-3">Tarifa / Inc.</th>
							<th class="px-4 py-3">Vigencia</th>
							<th class="px-4 py-3">Estado</th>
							<th class="px-4 py-3 text-right">Acciones</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-zinc-800/60">
						{#each suscripciones as s (s.id)}
							<tr class="hover:bg-zinc-800/40 transition-colors">
								<td class="px-4 py-3">
									<p class="font-semibold text-zinc-100">{s.cliente_nombres} {s.cliente_apellidos}</p>
									<p class="text-xs text-zinc-400">Doc: {s.cliente_documento}</p>
								</td>
								<td class="px-4 py-3">
									<p class="font-medium text-zinc-200">{s.plan_nombre}</p>
									<span class="text-xs bg-zinc-950 px-2 py-0.5 rounded text-indigo-400 border border-zinc-800">{s.plan_modalidad}</span>
									{#if s.es_reingreso}
										<span class="ml-1 text-xs bg-amber-950/40 text-amber-400 px-1.5 py-0.5 rounded border border-amber-800/50">Reingreso</span>
									{/if}
								</td>
								<td class="px-4 py-3">
									<p class="font-semibold text-indigo-400">{formatCOP(s.precio_acordado)}</p>
									{#if s.monto_inscripcion > 0}
										<p class="text-xs text-zinc-400">+ Inc: {formatCOP(s.monto_inscripcion)}</p>
									{/if}
								</td>
								<td class="px-4 py-3 text-xs">
									<p class="text-zinc-300">Inicio: {formatFechaCO(s.fecha_inicio)}</p>
									<p class="text-zinc-300 font-semibold">Vence: {s.fecha_fin ? formatFechaCO(s.fecha_fin) : 'Indefinido'}</p>
								</td>
								<td class="px-4 py-3">
									<Badge variant={getBadgeVariant(s.estado)}>
										{s.estado}
									</Badge>
								</td>
								<td class="px-4 py-3 text-right space-x-2">
									{#if session.rol === 'ADMIN' || session.rol === 'RECEPCION'}
										<Button size="sm" variant="secondary" onclick={() => handleRenovar(s)}>Renovar</Button>
										{#if s.estado === 'ACTIVA' || s.estado === 'POR_VENCER'}
											<Button size="sm" variant="secondary" onclick={() => handleUpdateEstado(s, 'PAUSADA')}>Pausar</Button>
										{:else if s.estado === 'PAUSADA'}
											<Button size="sm" variant="secondary" onclick={() => handleUpdateEstado(s, 'ACTIVA')}>Reanudar</Button>
										{/if}
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	{/if}

	<!-- Modal Asignar / Reingreso -->
	<Modal isOpen={isCreateModalOpen} title="Asignar Membresía o Reingreso" onClose={() => (isCreateModalOpen = false)}>
		<form onsubmit={handleCreateSuscripcion} class="space-y-4">
			<div class="space-y-1.5">
				<label for="sel-cliente" class="text-xs font-medium text-zinc-300">Socio / Cliente</label>
				<select id="sel-cliente" bind:value={selectedClienteID} class="w-full bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500" required>
					{#each clientes as c}
						<option value={c.id}>{c.nombres} {c.apellidos} ({c.numero_documento})</option>
					{/each}
				</select>
			</div>

			<div class="space-y-1.5">
				<label for="sel-plan" class="text-xs font-medium text-zinc-300">Plan de Servicio</label>
				<select id="sel-plan" bind:value={selectedPlanID} class="w-full bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500" required>
					{#each planes as p}
						<option value={p.id}>{p.nombre} — {formatCOP(p.precio_actual)} ({p.modalidad})</option>
					{/each}
				</select>
			</div>

			{#if selectedPlan}
				<div class="bg-zinc-950 p-3 rounded-xl border border-zinc-800 text-xs space-y-1">
					<p class="text-zinc-400">Tarifa Base del Plan: <strong class="text-indigo-400">{formatCOP(selectedPlan.precio_actual)}</strong></p>
					<p class="text-zinc-400">Modalidad: <strong class="text-zinc-200">{selectedPlan.modalidad}</strong></p>
				</div>
			{/if}

			<div class="grid grid-cols-2 gap-4">
				<Input label="Cargo de Inscripción (COP)" type="number" bind:value={montoInscripcion} min="0" required />
				<Input label="Fecha de Inicio" type="date" bind:value={fechaInicio} required />
			</div>

			<div class="flex justify-end gap-3 pt-4 border-t border-zinc-800">
				<Button type="button" variant="secondary" onclick={() => (isCreateModalOpen = false)}>Cancelar</Button>
				<Button type="submit">Asignar Membresía</Button>
			</div>
		</form>
	</Modal>
</div>
