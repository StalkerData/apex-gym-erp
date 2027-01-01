<script lang="ts">
	import { onMount } from 'svelte';
	import { inventarioApi, type ActivoEquipoDTO, type CategoriaActivoDTO, type UbicacionGymDTO, type ActivoNovedadDTO } from '#lib/api/endpoints/inventario.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let activeTab = $state<'activos' | 'tienda'>('activos');

	let activos = $state<ActivoEquipoDTO[]>([]);
	let categorias = $state<CategoriaActivoDTO[]>([]);
	let ubicaciones = $state<UbicacionGymDTO[]>([]);
	let loading = $state(true);

	// Filters
	let filterCategoriaID = $state<number | undefined>(undefined);
	let filterUbicacionID = $state<number | undefined>(undefined);

	// Activo Modal (Create/Edit)
	let isActivoModalOpen = $state(false);
	let editingActivo = $state<ActivoEquipoDTO | null>(null);
	let formCodigo = $state('');
	let formNombre = $state('');
	let formDesc = $state('');
	let formCategoriaID = $state<number>(0);
	let formUbicacionID = $state<number>(0);
	let formCantidad = $state<number>(1);

	// Novedad Modal
	let isNovedadModalOpen = $state(false);
	let selectedActivoForNovedad = $state<ActivoEquipoDTO | null>(null);
	let novTipo = $state<'INGRESO_COMPRA' | 'MANTENIMIENTO' | 'SALIDA_DANO' | 'SALIDA_PERDIDA' | 'BAJA' | 'INVENTARIO_GENERAL'>('SALIDA_DANO');
	let novCantidad = $state<number>(1);
	let novObservacion = $state('');

	// Historial Modal
	let isHistorialModalOpen = $state(false);
	let selectedActivoForHistorial = $state<ActivoEquipoDTO | null>(null);
	let historialNovedades = $state<ActivoNovedadDTO[]>([]);
	let loadingHistorial = $state(false);

	// Categoria / Ubicacion Quick Modals (ADMIN)
	let isCatModalOpen = $state(false);
	let newCatNombre = $state('');
	let isUbiModalOpen = $state(false);
	let newUbiNombre = $state('');
	let newUbiDesc = $state('');

	async function loadAll() {
		loading = true;
		try {
			const [cRes, uRes, aRes] = await Promise.all([
				inventarioApi.listCategoriasActivos(),
				inventarioApi.listUbicaciones(),
				inventarioApi.listActivos({
					categoria_id: filterCategoriaID,
					ubicacion_id: filterUbicacionID
				})
			]);
			categorias = cRes;
			ubicaciones = uRes;
			activos = aRes;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar inventario de activos');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadAll();
	});

	$effect(() => {
		// Reload when filters change
		if (activeTab === 'activos') {
			inventarioApi.listActivos({
				categoria_id: filterCategoriaID,
				ubicacion_id: filterUbicacionID
			}).then(res => {
				activos = res;
			}).catch(err => {
				toastState.error(err.message || 'Error filtrando activos');
			});
		}
	});

	// Activo Actions
	function openCreateActivo() {
		editingActivo = null;
		formCodigo = '';
		formNombre = '';
		formDesc = '';
		formCategoriaID = categorias[0]?.id ?? 0;
		formUbicacionID = ubicaciones[0]?.id ?? 0;
		formCantidad = 1;
		isActivoModalOpen = true;
	}

	function openEditActivo(a: ActivoEquipoDTO) {
		editingActivo = a;
		formCodigo = a.codigo_interno ?? '';
		formNombre = a.nombre;
		formDesc = a.descripcion ?? '';
		formCategoriaID = a.categoria_activo_id;
		formUbicacionID = a.ubicacion_id;
		formCantidad = a.cantidad;
		isActivoModalOpen = true;
	}

	async function handleSaveActivo(e: Event) {
		e.preventDefault();
		try {
			if (editingActivo) {
				await inventarioApi.updateActivo(editingActivo.id, {
					categoria_activo_id: Number(formCategoriaID),
					ubicacion_id: Number(formUbicacionID),
					codigo_interno: formCodigo || undefined,
					nombre: formNombre,
					descripcion: formDesc || undefined
				});
				toastState.success('Activo actualizado exitosamente');
			} else {
				await inventarioApi.createActivo({
					categoria_activo_id: Number(formCategoriaID),
					ubicacion_id: Number(formUbicacionID),
					codigo_interno: formCodigo || undefined,
					nombre: formNombre,
					descripcion: formDesc || undefined,
					cantidad: Number(formCantidad)
				});
				toastState.success('Activo registrado exitosamente');
			}
			isActivoModalOpen = false;
			await loadAll();
		} catch (err: any) {
			toastState.error(err.message || 'Error al guardar activo');
		}
	}

	// Novedad Actions
	function openNovedadModal(a: ActivoEquipoDTO) {
		selectedActivoForNovedad = a;
		novTipo = 'SALIDA_DANO';
		novCantidad = 1;
		novObservacion = '';
		isNovedadModalOpen = true;
	}

	async function handleSaveNovedad(e: Event) {
		e.preventDefault();
		if (!selectedActivoForNovedad) return;
		try {
			await inventarioApi.createActivoNovedad(selectedActivoForNovedad.id, {
				tipo_novedad: novTipo,
				cantidad_afectada: Number(novCantidad),
				observacion: novObservacion
			});
			toastState.success('Novedad registrada y stock actualizado');
			isNovedadModalOpen = false;
			await loadAll();
		} catch (err: any) {
			toastState.error(err.message || 'Error al registrar novedad');
		}
	}

	// Historial Actions
	async function openHistorialModal(a: ActivoEquipoDTO) {
		selectedActivoForHistorial = a;
		isHistorialModalOpen = true;
		loadingHistorial = true;
		try {
			historialNovedades = await inventarioApi.listActivoNovedades(a.id);
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar historial');
		} finally {
			loadingHistorial = false;
		}
	}

	// Quick Create Categoria / Ubicacion
	async function handleCreateCategoria(e: Event) {
		e.preventDefault();
		try {
			await inventarioApi.createCategoriaActivo({ nombre: newCatNombre });
			toastState.success('Categoría creada');
			newCatNombre = '';
			isCatModalOpen = false;
			categorias = await inventarioApi.listCategoriasActivos();
		} catch (err: any) {
			toastState.error(err.message || 'Error creando categoría');
		}
	}

	async function handleCreateUbicacion(e: Event) {
		e.preventDefault();
		try {
			await inventarioApi.createUbicacion({ nombre: newUbicacionName, descripcion: newUbiDesc });
			toastState.success('Ubicación creada');
			newUbicacionName = '';
			newUbiDesc = '';
			isUbiModalOpen = false;
			ubicaciones = await inventarioApi.listUbicaciones();
		} catch (err: any) {
			toastState.error(err.message || 'Error creando ubicación');
		}
	}

	let newUbicacionName = $state('');
</script>

<div class="space-y-6">
	<!-- Header & Tabs -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-gray-900 tracking-tight">Módulo de Inventario</h1>
			<p class="text-sm text-gray-600">Control de equipos de entrenamiento, activos y tienda comercial.</p>
		</div>

		{#if session.rol === 'ADMIN'}
			<div class="flex items-center gap-2">
				<Button variant="outline" onclick={() => isCatModalOpen = true}>+ Nueva Categoría</Button>
				<Button variant="outline" onclick={() => isUbiModalOpen = true}>+ Nueva Ubicación</Button>
				<Button variant="primary" onclick={openCreateActivo}>+ Nuevo Activo</Button>
			</div>
		{/if}
	</div>

	<!-- Tabs Navigation -->
	<div class="border-b border-gray-200">
		<nav class="-mb-px flex space-x-8">
			<button
				type="button"
				class={`py-4 px-1 border-b-2 font-medium text-sm transition-colors ${activeTab === 'activos' ? 'border-indigo-600 text-indigo-600' : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'}`}
				onclick={() => activeTab = 'activos'}
			>
				Activos del Gym (Equipos & Máquinas)
			</button>
			<button
				type="button"
				class={`py-4 px-1 border-b-2 font-medium text-sm transition-colors ${activeTab === 'tienda' ? 'border-indigo-600 text-indigo-600' : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'}`}
				onclick={() => activeTab = 'tienda'}
			>
				Tienda Comercial (Próximamente)
			</button>
		</nav>
	</div>

	{#if activeTab === 'activos'}
		<!-- Filters Section -->
		<div class="bg-white p-4 rounded-xl shadow-xs border border-gray-200 flex flex-wrap items-center gap-4">
			<div class="w-full sm:w-64">
				<label for="filter-categoria" class="block text-xs font-medium text-gray-700 mb-1">Filtrar por Categoría</label>
				<select
					id="filter-categoria"
					bind:value={filterCategoriaID}
					class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				>
					<option value={undefined}>Todas las categorías</option>
					{#each categorias as c}
						<option value={c.id}>{c.nombre}</option>
					{/each}
				</select>
			</div>

			<div class="w-full sm:w-64">
				<label for="filter-ubicacion" class="block text-xs font-medium text-gray-700 mb-1">Filtrar por Ubicación</label>
				<select
					id="filter-ubicacion"
					bind:value={filterUbicacionID}
					class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				>
					<option value={undefined}>Todas las ubicaciones</option>
					{#each ubicaciones as u}
						<option value={u.id}>{u.nombre}</option>
					{/each}
				</select>
			</div>
		</div>

		<!-- Table of Assets -->
		<div class="bg-white rounded-xl shadow-xs border border-gray-200 overflow-hidden">
			{#if loading}
				<div class="p-8 text-center text-gray-500 text-sm">Cargando activos del gimnasio...</div>
			{:else if activos.length === 0}
				<div class="p-8 text-center text-gray-500 text-sm">No se encontraron activos registrados con los filtros seleccionados.</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="min-w-full divide-y divide-gray-200 text-left text-sm">
						<thead class="bg-gray-50 text-gray-700 font-semibold">
							<tr>
								<th class="py-3 px-4">Código Interno</th>
								<th class="py-3 px-4">Nombre / Descripción</th>
								<th class="py-3 px-4">Categoría</th>
								<th class="py-3 px-4">Ubicación Física</th>
								<th class="py-3 px-4 text-center">Cantidad Actual</th>
								<th class="py-3 px-4 text-right">Acciones</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-gray-200 bg-white">
							{#each activos as a}
								<tr class="hover:bg-gray-50 transition-colors">
									<td class="py-3 px-4 font-mono text-xs text-gray-600">{a.codigo_interno ?? 'S/C'}</td>
									<td class="py-3 px-4">
										<div class="font-medium text-gray-900">{a.nombre}</div>
										{#if a.descripcion}
											<div class="text-xs text-gray-500 truncate max-w-xs">{a.descripcion}</div>
										{/if}
									</td>
									<td class="py-3 px-4 text-gray-700">{a.categoria_nombre ?? '-'}</td>
									<td class="py-3 px-4 text-gray-700">{a.ubicacion_nombre ?? '-'}</td>
									<td class="py-3 px-4 text-center">
										<Badge variant={a.cantidad > 0 ? 'success' : 'danger'}>
											{a.cantidad} unidades
										</Badge>
									</td>
									<td class="py-3 px-4 text-right space-x-2">
										{#if session.rol === 'ADMIN' || session.rol === 'RECEPCION'}
											<button
												type="button"
												class="text-indigo-600 hover:text-indigo-900 font-medium text-xs bg-indigo-50 hover:bg-indigo-100 px-2.5 py-1.5 rounded-md transition-colors"
												onclick={() => openNovedadModal(a)}
											>
												Reportar Novedad
											</button>
										{/if}
										<button
											type="button"
											class="text-gray-700 hover:text-gray-900 font-medium text-xs bg-gray-100 hover:bg-gray-200 px-2.5 py-1.5 rounded-md transition-colors"
											onclick={() => openHistorialModal(a)}
										>
											Historial
										</button>
										{#if session.rol === 'ADMIN'}
											<button
												type="button"
												class="text-amber-600 hover:text-amber-900 font-medium text-xs bg-amber-50 hover:bg-amber-100 px-2.5 py-1.5 rounded-md transition-colors"
												onclick={() => openEditActivo(a)}
											>
												Editar
											</button>
										{/if}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</div>
	{:else}
		<!-- Tienda placeholder ([FEAT-04.2]) -->
		<div class="bg-white rounded-xl shadow-xs border border-gray-200 p-12 text-center space-y-4">
			<div class="text-4xl">🛍️</div>
			<h2 class="text-lg font-bold text-gray-900">Módulo de Inventario Comercial (Tienda)</h2>
			<p class="text-sm text-gray-600 max-w-md mx-auto">
				Este módulo está preparado para la siguiente iteración ([FEAT-04.2]). Administrará productos de mostrador (bebidas, suplementos y accesorios) con control de stock crítico y movimientos comerciales.
			</p>
		</div>
	{/if}
</div>

<!-- Modal Create / Edit Activo -->
<Modal isOpen={isActivoModalOpen} title={editingActivo ? 'Editar Activo / Equipo' : 'Registrar Nuevo Activo'} onClose={() => isActivoModalOpen = false}>
	<form onsubmit={handleSaveActivo} class="space-y-4">
		<div>
			<label for="activo-nombre" class="block text-xs font-medium text-gray-700 mb-1">Nombre del Activo *</label>
			<Input id="activo-nombre" bind:value={formNombre} required placeholder="Ej. Bicicleta Estática Pro" />
		</div>
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
			<div>
				<label for="activo-codigo" class="block text-xs font-medium text-gray-700 mb-1">Código Interno</label>
				<Input id="activo-codigo" bind:value={formCodigo} placeholder="Ej. BIC-001" />
			</div>
			{#if !editingActivo}
				<div>
					<label for="activo-cantidad" class="block text-xs font-medium text-gray-700 mb-1">Cantidad Inicial *</label>
					<Input id="activo-cantidad" type="number" min="0" bind:value={formCantidad} required />
				</div>
			{/if}
		</div>
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
			<div>
				<label for="activo-categoria" class="block text-xs font-medium text-gray-700 mb-1">Categoría *</label>
				<select
					id="activo-categoria"
					bind:value={formCategoriaID}
					class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
					required
				>
					<option value={0} disabled>Seleccione categoría</option>
					{#each categorias as c}
						<option value={c.id}>{c.nombre}</option>
					{/each}
				</select>
			</div>
			<div>
				<label for="activo-ubicacion" class="block text-xs font-medium text-gray-700 mb-1">Ubicación Física *</label>
				<select
					id="activo-ubicacion"
					bind:value={formUbicacionID}
					class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
					required
				>
					<option value={0} disabled>Seleccione ubicación</option>
					{#each ubicaciones as u}
						<option value={u.id}>{u.nombre}</option>
					{/each}
				</select>
			</div>
		</div>
		<div>
			<label for="activo-desc" class="block text-xs font-medium text-gray-700 mb-1">Descripción</label>
			<textarea
				id="activo-desc"
				bind:value={formDesc}
				rows="2"
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				placeholder="Detalles técnicos o marca..."
			></textarea>
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isActivoModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Guardar Activo</Button>
		</div>
	</form>
</Modal>

<!-- Modal Reportar Novedad -->
<Modal isOpen={isNovedadModalOpen} title={`Reportar Novedad: ${selectedActivoForNovedad?.nombre ?? ''}`} onClose={() => isNovedadModalOpen = false}>
	<form onsubmit={handleSaveNovedad} class="space-y-4">
		<div>
			<label for="novedad-tipo" class="block text-xs font-medium text-gray-700 mb-1">Tipo de Novedad *</label>
			<select
				id="novedad-tipo"
				bind:value={novTipo}
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				required
			>
				<option value="INGRESO_COMPRA">Ingreso por Compra (+)</option>
				<option value="SALIDA_DANO">Salida por Daño (-)</option>
				<option value="SALIDA_PERDIDA">Salida por Pérdida / Robo (-)</option>
				<option value="BAJA">Baja de Activo (-)</option>
				<option value="MANTENIMIENTO">Mantenimiento (-)</option>
				<option value="INVENTARIO_GENERAL">Conteo General (Establecer stock exacto)</option>
			</select>
		</div>
		<div>
			<label for="novedad-cantidad" class="block text-xs font-medium text-gray-700 mb-1">
				{novTipo === 'INVENTARIO_GENERAL' ? 'Nueva Cantidad Total Real *' : 'Cantidad Afectada *'}
			</label>
			<Input id="novedad-cantidad" type="number" min="0" bind:value={novCantidad} required />
			{#if selectedActivoForNovedad}
				<p class="text-xs text-gray-500 mt-1">Stock actual en sistema: <strong>{selectedActivoForNovedad.cantidad}</strong> unidades.</p>
			{/if}
		</div>
		<div>
			<label for="novedad-obs" class="block text-xs font-medium text-gray-700 mb-1">Observación / Justificación *</label>
			<textarea
				id="novedad-obs"
				bind:value={novObservacion}
				rows="3"
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				placeholder="Describa el motivo del registro..."
				required
			></textarea>
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isNovedadModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Registrar Novedad</Button>
		</div>
	</form>
</Modal>

<!-- Modal Historial de Novedades -->
<Modal isOpen={isHistorialModalOpen} title={`Historial de Novedades: ${selectedActivoForHistorial?.nombre ?? ''}`} onClose={() => isHistorialModalOpen = false}>
	<div class="space-y-4 max-h-96 overflow-y-auto">
		{#if loadingHistorial}
			<div class="py-6 text-center text-sm text-gray-500">Cargando historial de bitácora...</div>
		{:else if historialNovedades.length === 0}
			<div class="py-6 text-center text-sm text-gray-500">No hay novedades registradas para este activo.</div>
		{:else}
			<div class="space-y-3">
				{#each historialNovedades as nov}
					<div class="bg-gray-50 p-3 rounded-lg border border-gray-200 text-xs space-y-1">
						<div class="flex items-center justify-between font-semibold text-gray-900">
							<span class="px-2 py-0.5 rounded text-[10px] bg-indigo-100 text-indigo-800">{nov.tipo_novedad}</span>
							<span class="text-gray-500">{new Date(nov.fecha_novedad).toLocaleString()}</span>
						</div>
						<div class="text-gray-700">
							Cantidad afectada: <strong>{nov.cantidad_afectada}</strong> | Anterior: {nov.cantidad_anterior} ➔ Nueva: <strong>{nov.cantidad_nueva}</strong>
						</div>
						<div class="text-gray-600 italic">"{nov.observacion}"</div>
						<div class="text-[11px] text-gray-500 pt-1 border-t border-gray-200 flex justify-between">
							<span>Registrado por: {nov.usuario_email ?? 'Sistema'}</span>
							<span>Ubicación: {nov.ubicacion_nombre ?? '-'}</span>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</Modal>

<!-- Quick Modal Nueva Categoria -->
<Modal isOpen={isCatModalOpen} title="Crear Categoría de Activos" onClose={() => isCatModalOpen = false}>
	<form onsubmit={handleCreateCategoria} class="space-y-4">
		<div>
			<label for="cat-nombre" class="block text-xs font-medium text-gray-700 mb-1">Nombre de la Categoría *</label>
			<Input id="cat-nombre" bind:value={newCatNombre} required placeholder="Ej. Máquinas de Fuerza" />
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isCatModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Crear Categoría</Button>
		</div>
	</form>
</Modal>

<!-- Quick Modal Nueva Ubicacion -->
<Modal isOpen={isUbiModalOpen} title="Crear Ubicación Física" onClose={() => isUbiModalOpen = false}>
	<form onsubmit={handleCreateUbicacion} class="space-y-4">
		<div>
			<label for="ubi-nombre" class="block text-xs font-medium text-gray-700 mb-1">Nombre de la Ubicación *</label>
			<Input id="ubi-nombre" bind:value={newUbicacionName} required placeholder="Ej. Zona Cardio Piso 2" />
		</div>
		<div>
			<label for="ubi-desc" class="block text-xs font-medium text-gray-700 mb-1">Descripción</label>
			<textarea
				id="ubi-desc"
				bind:value={newUbiDesc}
				rows="2"
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				placeholder="Detalles de ubicación..."
			></textarea>
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isUbiModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Crear Ubicación</Button>
		</div>
	</form>
</Modal>
