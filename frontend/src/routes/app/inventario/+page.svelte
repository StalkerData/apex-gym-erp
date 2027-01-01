<script lang="ts">
	import { onMount } from 'svelte';
	import {
		inventarioApi,
		type ActivoEquipoDTO,
		type CategoriaActivoDTO,
		type UbicacionGymDTO,
		type ActivoNovedadDTO,
		type ProductoDTO,
		type CategoriaProductoDTO,
		type InventarioMovimientoDTO
	} from '#lib/api/endpoints/inventario.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import { formatCOP } from '#lib/utils/formatters';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let activeTab = $state<'activos' | 'tienda'>('activos');

	// --- Activos State ---
	let activos = $state<ActivoEquipoDTO[]>([]);
	let categoriasActivos = $state<CategoriaActivoDTO[]>([]);
	let ubicaciones = $state<UbicacionGymDTO[]>([]);
	let loadingActivos = $state(true);
	let filterCategoriaID = $state<number | undefined>(undefined);
	let filterUbicacionID = $state<number | undefined>(undefined);

	let isActivoModalOpen = $state(false);
	let editingActivo = $state<ActivoEquipoDTO | null>(null);
	let formCodigo = $state('');
	let formNombre = $state('');
	let formDesc = $state('');
	let formCategoriaID = $state<number>(0);
	let formUbicacionID = $state<number>(0);
	let formCantidad = $state<number>(1);

	let isNovedadModalOpen = $state(false);
	let selectedActivoForNovedad = $state<ActivoEquipoDTO | null>(null);
	let novTipo = $state<'INGRESO_COMPRA' | 'MANTENIMIENTO' | 'SALIDA_DANO' | 'SALIDA_PERDIDA' | 'BAJA' | 'INVENTARIO_GENERAL'>('SALIDA_DANO');
	let novCantidad = $state<number>(1);
	let novObservacion = $state('');

	let isHistorialModalOpen = $state(false);
	let selectedActivoForHistorial = $state<ActivoEquipoDTO | null>(null);
	let historialNovedades = $state<ActivoNovedadDTO[]>([]);
	let loadingHistorial = $state(false);

	let isCatActivoModalOpen = $state(false);
	let newCatActivoNombre = $state('');
	let isUbiModalOpen = $state(false);
	let newUbiName = $state('');
	let newUbiDesc = $state('');

	// --- Tienda State ---
	let productos = $state<ProductoDTO[]>([]);
	let categoriasProductos = $state<CategoriaProductoDTO[]>([]);
	let loadingProductos = $state(true);
	let filterProdCatID = $state<number | undefined>(undefined);
	let filterBusqueda = $state('');
	let soloStockCritico = $state(false);

	let isProductoModalOpen = $state(false);
	let editingProducto = $state<ProductoDTO | null>(null);
	let prodSku = $state('');
	let prodNombre = $state('');
	let prodDesc = $state('');
	let prodCatID = $state<number>(0);
	let prodCosto = $state<number>(0);
	let prodPrecio = $state<number>(0);
	let prodStockActual = $state<number>(0);
	let prodStockMinimo = $state<number>(5);
	let prodActivo = $state(true);

	let isMovimientoModalOpen = $state(false);
	let selectedProductoForMovimiento = $state<ProductoDTO | null>(null);
	let movTipo = $state<'ENTRADA_COMPRA' | 'SALIDA_DANO' | 'SALIDA_PERDIDA_ROBO' | 'VENCIMIENTO' | 'AJUSTE' | 'REVERSO'>('SALIDA_PERDIDA_ROBO');
	let movCantidad = $state<number>(1);
	let movObservacion = $state('');

	let isProdMovHistorialModalOpen = $state(false);
	let selectedProductoForHistorial = $state<ProductoDTO | null>(null);
	let historialMovimientos = $state<InventarioMovimientoDTO[]>([]);
	let loadingProdHistorial = $state(false);

	let isCatProdModalOpen = $state(false);
	let newCatProdNombre = $state('');

	function isStockCritico(p: ProductoDTO): boolean {
		return p.stock_actual <= p.stock_minimo;
	}

	async function loadActivosData() {
		loadingActivos = true;
		try {
			const [cRes, uRes, aRes] = await Promise.all([
				inventarioApi.listCategoriasActivos(),
				inventarioApi.listUbicaciones(),
				inventarioApi.listActivos({
					categoria_id: filterCategoriaID,
					ubicacion_id: filterUbicacionID
				})
			]);
			categoriasActivos = cRes;
			ubicaciones = uRes;
			activos = aRes;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar activos');
		} finally {
			loadingActivos = false;
		}
	}

	async function loadTiendaData() {
		loadingProductos = true;
		try {
			const [cpRes, pRes] = await Promise.all([
				inventarioApi.listCategoriasProductos(),
				inventarioApi.listProductos({
					categoria_id: filterProdCatID,
					solo_stock_critico: soloStockCritico ? true : undefined,
					busqueda: filterBusqueda || undefined
				})
			]);
			categoriasProductos = cpRes;
			productos = pRes;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar tienda');
		} finally {
			loadingProductos = false;
		}
	}

	onMount(() => {
		loadActivosData();
		loadTiendaData();
	});

	$effect(() => {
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

	$effect(() => {
		if (activeTab === 'tienda') {
			inventarioApi.listProductos({
				categoria_id: filterProdCatID,
				solo_stock_critico: soloStockCritico ? true : undefined,
				busqueda: filterBusqueda || undefined
			}).then(res => {
				productos = res;
			}).catch(err => {
				toastState.error(err.message || 'Error filtrando productos');
			});
		}
	});

	// --- Activos Actions ---
	function openCreateActivo() {
		editingActivo = null;
		formCodigo = '';
		formNombre = '';
		formDesc = '';
		formCategoriaID = categoriasActivos[0]?.id ?? 0;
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
				toastState.success('Activo actualizado');
			} else {
				await inventarioApi.createActivo({
					categoria_activo_id: Number(formCategoriaID),
					ubicacion_id: Number(formUbicacionID),
					codigo_interno: formCodigo || undefined,
					nombre: formNombre,
					descripcion: formDesc || undefined,
					cantidad: Number(formCantidad)
				});
				toastState.success('Activo registrado');
			}
			isActivoModalOpen = false;
			await loadActivosData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al guardar activo');
		}
	}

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
			toastState.success('Novedad registrada exitosamente');
			isNovedadModalOpen = false;
			await loadActivosData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al registrar novedad');
		}
	}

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

	async function handleCreateCatActivo(e: Event) {
		e.preventDefault();
		try {
			await inventarioApi.createCategoriaActivo({ nombre: newCatActivoNombre });
			toastState.success('Categoría creada');
			newCatActivoNombre = '';
			isCatActivoModalOpen = false;
			categoriasActivos = await inventarioApi.listCategoriasActivos();
		} catch (err: any) {
			toastState.error(err.message || 'Error creando categoría');
		}
	}

	async function handleCreateUbicacion(e: Event) {
		e.preventDefault();
		try {
			await inventarioApi.createUbicacion({ nombre: newUbiName, descripcion: newUbiDesc });
			toastState.success('Ubicación creada');
			newUbiName = '';
			newUbiDesc = '';
			isUbiModalOpen = false;
			ubicaciones = await inventarioApi.listUbicaciones();
		} catch (err: any) {
			toastState.error(err.message || 'Error creando ubicación');
		}
	}

	// --- Tienda Actions ---
	function openCreateProducto() {
		editingProducto = null;
		prodSku = '';
		prodNombre = '';
		prodDesc = '';
		prodCatID = categoriasProductos[0]?.id ?? 0;
		prodCosto = 0;
		prodPrecio = 0;
		prodStockActual = 0;
		prodStockMinimo = 5;
		prodActivo = true;
		isProductoModalOpen = true;
	}

	function openEditProducto(p: ProductoDTO) {
		editingProducto = p;
		prodSku = p.sku ?? '';
		prodNombre = p.nombre;
		prodDesc = p.descripcion ?? '';
		prodCatID = p.categoria_id;
		prodCosto = p.costo_compra;
		prodPrecio = p.precio_venta;
		prodStockActual = p.stock_actual;
		prodStockMinimo = p.stock_minimo;
		prodActivo = p.activo;
		isProductoModalOpen = true;
	}

	async function handleSaveProducto(e: Event) {
		e.preventDefault();
		try {
			if (editingProducto) {
				await inventarioApi.updateProducto(editingProducto.id, {
					categoria_id: Number(prodCatID),
					sku: prodSku || undefined,
					nombre: prodNombre,
					descripcion: prodDesc || undefined,
					costo_compra: Number(prodCosto),
					precio_venta: Number(prodPrecio),
					stock_minimo: Number(prodStockMinimo),
					activo: prodActivo
				});
				toastState.success('Producto actualizado exitosamente');
			} else {
				await inventarioApi.createProducto({
					categoria_id: Number(prodCatID),
					sku: prodSku || undefined,
					nombre: prodNombre,
					descripcion: prodDesc || undefined,
					costo_compra: Number(prodCosto),
					precio_venta: Number(prodPrecio),
					stock_actual: Number(prodStockActual),
					stock_minimo: Number(prodStockMinimo),
					activo: prodActivo
				});
				toastState.success('Producto registrado exitosamente');
			}
			isProductoModalOpen = false;
			await loadTiendaData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al guardar producto');
		}
	}

	function openMovimientoModal(p: ProductoDTO) {
		selectedProductoForMovimiento = p;
		movTipo = 'SALIDA_PERDIDA_ROBO';
		movCantidad = 1;
		movObservacion = '';
		isMovimientoModalOpen = true;
	}

	async function handleSaveMovimiento(e: Event) {
		e.preventDefault();
		if (!selectedProductoForMovimiento) return;
		try {
			await inventarioApi.createInventarioMovimiento(selectedProductoForMovimiento.id, {
				tipo_movimiento: movTipo,
				cantidad: Number(movCantidad),
				observacion: movObservacion || undefined
			});
			toastState.success('Movimiento registrado y stock actualizado');
			isMovimientoModalOpen = false;
			await loadTiendaData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al registrar movimiento');
		}
	}

	async function openProdHistorialModal(p: ProductoDTO) {
		selectedProductoForHistorial = p;
		isProdMovHistorialModalOpen = true;
		loadingProdHistorial = true;
		try {
			historialMovimientos = await inventarioApi.listInventarioMovimientos(p.id);
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar historial de movimientos');
		} finally {
			loadingProdHistorial = false;
		}
	}

	async function handleCreateCatProducto(e: Event) {
		e.preventDefault();
		try {
			await inventarioApi.createCategoriaProducto({ nombre: newCatProdNombre });
			toastState.success('Categoría de producto creada');
			newCatProdNombre = '';
			isCatProdModalOpen = false;
			categoriasProductos = await inventarioApi.listCategoriasProductos();
		} catch (err: any) {
			toastState.error(err.message || 'Error creando categoría');
		}
	}
</script>

<div class="space-y-6">
	<!-- Header & Global Actions -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-gray-900 tracking-tight">Módulo de Inventario</h1>
			<p class="text-sm text-gray-600">Control de equipos de entrenamiento (Activos) y mostrador comercial (Tienda).</p>
		</div>

		{#if session.rol === 'ADMIN'}
			<div class="flex flex-wrap items-center gap-2">
				{#if activeTab === 'activos'}
					<Button variant="outline" onclick={() => isCatActivoModalOpen = true}>+ Categoría Activo</Button>
					<Button variant="outline" onclick={() => isUbiModalOpen = true}>+ Ubicación</Button>
					<Button variant="primary" onclick={openCreateActivo}>+ Nuevo Activo</Button>
				{:else}
					<Button variant="outline" onclick={() => isCatProdModalOpen = true}>+ Categoría Producto</Button>
					<Button variant="primary" onclick={openCreateProducto}>+ Nuevo Producto</Button>
				{/if}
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
				Tienda / Productos Comercial
			</button>
		</nav>
	</div>

	{#if activeTab === 'activos'}
		<!-- Activos Filters -->
		<div class="bg-white p-4 rounded-xl shadow-xs border border-gray-200 flex flex-wrap items-center gap-4">
			<div class="w-full sm:w-64">
				<label for="filter-cat-activo" class="block text-xs font-medium text-gray-700 mb-1">Filtrar por Categoría</label>
				<select
					id="filter-cat-activo"
					bind:value={filterCategoriaID}
					class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				>
					<option value={undefined}>Todas las categorías</option>
					{#each categoriasActivos as c}
						<option value={c.id}>{c.nombre}</option>
					{/each}
				</select>
			</div>

			<div class="w-full sm:w-64">
				<label for="filter-ubi-gym" class="block text-xs font-medium text-gray-700 mb-1">Filtrar por Ubicación</label>
				<select
					id="filter-ubi-gym"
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

		<!-- Activos Table -->
		<div class="bg-white rounded-xl shadow-xs border border-gray-200 overflow-hidden">
			{#if loadingActivos}
				<div class="p-8 text-center text-gray-500 text-sm">Cargando activos del gimnasio...</div>
			{:else if activos.length === 0}
				<div class="p-8 text-center text-gray-500 text-sm">No se encontraron activos registrados.</div>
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
		<!-- Tienda / Productos Filters -->
		<div class="bg-white p-4 rounded-xl shadow-xs border border-gray-200 flex flex-wrap items-center justify-between gap-4">
			<div class="flex flex-wrap items-center gap-4 flex-1">
				<div class="w-full sm:w-64">
					<label for="filter-busqueda-prod" class="block text-xs font-medium text-gray-700 mb-1">Buscar por Nombre o SKU</label>
					<Input id="filter-busqueda-prod" bind:value={filterBusqueda} placeholder="Ej. Creatina, BEB-01..." />
				</div>
				<div class="w-full sm:w-60">
					<label for="filter-cat-prod" class="block text-xs font-medium text-gray-700 mb-1">Categoría de Producto</label>
					<select
						id="filter-cat-prod"
						bind:value={filterProdCatID}
						class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
					>
						<option value={undefined}>Todas las categorías</option>
						{#each categoriasProductos as cp}
							<option value={cp.id}>{cp.nombre}</option>
						{/each}
					</select>
				</div>
			</div>

			<div class="flex items-center pt-5">
				<label class="flex items-center gap-2 cursor-pointer text-sm font-medium text-gray-700">
					<input type="checkbox" bind:checked={soloStockCritico} class="rounded text-indigo-600 focus:ring-indigo-500 h-4 w-4" />
					<span>Solo Stock Crítico ⚠️</span>
				</label>
			</div>
		</div>

		<!-- Tienda / Productos Table -->
		<div class="bg-white rounded-xl shadow-xs border border-gray-200 overflow-hidden">
			{#if loadingProductos}
				<div class="p-8 text-center text-gray-500 text-sm">Cargando productos de tienda...</div>
			{:else if productos.length === 0}
				<div class="p-8 text-center text-gray-500 text-sm">No se encontraron productos registrados.</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="min-w-full divide-y divide-gray-200 text-left text-sm">
						<thead class="bg-gray-50 text-gray-700 font-semibold">
							<tr>
								<th class="py-3 px-4">SKU</th>
								<th class="py-3 px-4">Nombre / Descripción</th>
								<th class="py-3 px-4">Categoría</th>
								<th class="py-3 px-4 text-right">Costo Compra</th>
								<th class="py-3 px-4 text-right">Precio Venta</th>
								<th class="py-3 px-4 text-center">Stock Actual</th>
								<th class="py-3 px-4 text-right">Acciones</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-gray-200 bg-white">
							{#each productos as p}
								<tr class={`hover:bg-gray-50 transition-colors ${isStockCritico(p) ? 'bg-red-50/40' : ''}`}>
									<td class="py-3 px-4 font-mono text-xs text-gray-600">{p.sku ?? 'S/SKU'}</td>
									<td class="py-3 px-4">
										<div class="font-medium text-gray-900">{p.nombre}</div>
										{#if p.descripcion}
											<div class="text-xs text-gray-500 truncate max-w-xs">{p.descripcion}</div>
										{/if}
									</td>
									<td class="py-3 px-4 text-gray-700">{p.categoria_nombre ?? '-'}</td>
									<td class="py-3 px-4 text-right font-mono text-gray-600">{formatCOP(p.costo_compra)}</td>
									<td class="py-3 px-4 text-right font-mono font-semibold text-gray-900">{formatCOP(p.precio_venta)}</td>
									<td class="py-3 px-4 text-center">
										<div class="flex flex-col items-center gap-1">
											<Badge variant={isStockCritico(p) ? 'danger' : 'success'}>
												{p.stock_actual} unid.
											</Badge>
											<span class="text-[10px] text-gray-500">Mín: {p.stock_minimo}</span>
										</div>
									</td>
									<td class="py-3 px-4 text-right space-x-2">
										{#if session.rol === 'ADMIN' || session.rol === 'RECEPCION'}
											<button
												type="button"
												class="text-indigo-600 hover:text-indigo-900 font-medium text-xs bg-indigo-50 hover:bg-indigo-100 px-2.5 py-1.5 rounded-md transition-colors"
												onclick={() => openMovimientoModal(p)}
											>
												Registrar Movimiento
											</button>
										{/if}
										<button
											type="button"
											class="text-gray-700 hover:text-gray-900 font-medium text-xs bg-gray-100 hover:bg-gray-200 px-2.5 py-1.5 rounded-md transition-colors"
											onclick={() => openProdHistorialModal(p)}
										>
											Historial
										</button>
										{#if session.rol === 'ADMIN'}
											<button
												type="button"
												class="text-amber-600 hover:text-amber-900 font-medium text-xs bg-amber-50 hover:bg-amber-100 px-2.5 py-1.5 rounded-md transition-colors"
												onclick={() => openEditProducto(p)}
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
	{/if}
</div>

<!-- ================= Modals Activos ================= -->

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
					{#each categoriasActivos as c}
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
				placeholder="Detalles técnicos..."
			></textarea>
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isActivoModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Guardar Activo</Button>
		</div>
	</form>
</Modal>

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
				placeholder="Describa el motivo..."
				required
			></textarea>
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isNovedadModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Registrar Novedad</Button>
		</div>
	</form>
</Modal>

<Modal isOpen={isHistorialModalOpen} title={`Historial de Novedades: ${selectedActivoForHistorial?.nombre ?? ''}`} onClose={() => isHistorialModalOpen = false}>
	<div class="space-y-4 max-h-96 overflow-y-auto">
		{#if loadingHistorial}
			<div class="py-6 text-center text-sm text-gray-500">Cargando historial...</div>
		{:else if historialNovedades.length === 0}
			<div class="py-6 text-center text-sm text-gray-500">No hay novedades registradas.</div>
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
							<span>Usuario: {nov.usuario_email ?? 'Sistema'}</span>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</Modal>

<Modal isOpen={isCatActivoModalOpen} title="Crear Categoría de Activos" onClose={() => isCatActivoModalOpen = false}>
	<form onsubmit={handleCreateCatActivo} class="space-y-4">
		<div>
			<label for="cat-act-nombre" class="block text-xs font-medium text-gray-700 mb-1">Nombre de la Categoría *</label>
			<Input id="cat-act-nombre" bind:value={newCatActivoNombre} required placeholder="Ej. Máquinas de Fuerza" />
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isCatActivoModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Crear Categoría</Button>
		</div>
	</form>
</Modal>

<Modal isOpen={isUbiModalOpen} title="Crear Ubicación Física" onClose={() => isUbiModalOpen = false}>
	<form onsubmit={handleCreateUbicacion} class="space-y-4">
		<div>
			<label for="ubi-gym-nombre" class="block text-xs font-medium text-gray-700 mb-1">Nombre de la Ubicación *</label>
			<Input id="ubi-gym-nombre" bind:value={newUbiName} required placeholder="Ej. Zona Cardio Piso 2" />
		</div>
		<div>
			<label for="ubi-gym-desc" class="block text-xs font-medium text-gray-700 mb-1">Descripción</label>
			<textarea
				id="ubi-gym-desc"
				bind:value={newUbiDesc}
				rows="2"
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				placeholder="Detalles..."
			></textarea>
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isUbiModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Crear Ubicación</Button>
		</div>
	</form>
</Modal>

<!-- ================= Modals Tienda / Productos ================= -->

<Modal isOpen={isProductoModalOpen} title={editingProducto ? 'Editar Producto Comercial' : 'Registrar Nuevo Producto'} onClose={() => isProductoModalOpen = false}>
	<form onsubmit={handleSaveProducto} class="space-y-4">
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
			<div>
				<label for="prod-sku" class="block text-xs font-medium text-gray-700 mb-1">SKU</label>
				<Input id="prod-sku" bind:value={prodSku} placeholder="Ej. CRE-300G" />
			</div>
			<div>
				<label for="prod-nombre" class="block text-xs font-medium text-gray-700 mb-1">Nombre del Producto *</label>
				<Input id="prod-nombre" bind:value={prodNombre} required placeholder="Ej. Creatina Monohidratada 300g" />
			</div>
		</div>

		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
			<div>
				<label for="prod-categoria" class="block text-xs font-medium text-gray-700 mb-1">Categoría de Producto *</label>
				<select
					id="prod-categoria"
					bind:value={prodCatID}
					class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
					required
				>
					<option value={0} disabled>Seleccione categoría</option>
					{#each categoriasProductos as cp}
						<option value={cp.id}>{cp.nombre}</option>
					{/each}
				</select>
			</div>
			{#if !editingProducto}
				<div>
					<label for="prod-stock-inicial" class="block text-xs font-medium text-gray-700 mb-1">Stock Inicial *</label>
					<Input id="prod-stock-inicial" type="number" min="0" bind:value={prodStockActual} required />
				</div>
			{:else}
				<div>
					<label for="prod-stock-min" class="block text-xs font-medium text-gray-700 mb-1">Stock Mínimo Alerta *</label>
					<Input id="prod-stock-min" type="number" min="0" bind:value={prodStockMinimo} required />
				</div>
			{/if}
		</div>

		<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
			<div>
				<label for="prod-costo" class="block text-xs font-medium text-gray-700 mb-1">Costo Compra (COP) *</label>
				<Input id="prod-costo" type="number" min="0" bind:value={prodCosto} required />
			</div>
			<div>
				<label for="prod-precio" class="block text-xs font-medium text-gray-700 mb-1">Precio Venta (COP) *</label>
				<Input id="prod-precio" type="number" min="0" bind:value={prodPrecio} required />
			</div>
			{#if !editingProducto}
				<div>
					<label for="prod-stock-min-new" class="block text-xs font-medium text-gray-700 mb-1">Stock Mínimo Alerta *</label>
					<Input id="prod-stock-min-new" type="number" min="0" bind:value={prodStockMinimo} required />
				</div>
			{/if}
		</div>

		<div>
			<label for="prod-desc" class="block text-xs font-medium text-gray-700 mb-1">Descripción</label>
			<textarea
				id="prod-desc"
				bind:value={prodDesc}
				rows="2"
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				placeholder="Sabor, tamaño, porciones..."
			></textarea>
		</div>

		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isProductoModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Guardar Producto</Button>
		</div>
	</form>
</Modal>

<Modal isOpen={isMovimientoModalOpen} title={`Registrar Movimiento: ${selectedProductoForMovimiento?.nombre ?? ''}`} onClose={() => isMovimientoModalOpen = false}>
	<form onsubmit={handleSaveMovimiento} class="space-y-4">
		<div>
			<label for="mov-tipo" class="block text-xs font-medium text-gray-700 mb-1">Tipo de Movimiento *</label>
			<select
				id="mov-tipo"
				bind:value={movTipo}
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				required
			>
				<option value="ENTRADA_COMPRA">Entrada por Compra / Reabastecimiento (+)</option>
				<option value="SALIDA_DANO">Salida por Daño (-)</option>
				<option value="SALIDA_PERDIDA_ROBO">Salida por Robo / Merma (-)</option>
				<option value="VENCIMIENTO">Salida por Vencimiento (-)</option>
				<option value="AJUSTE">Ajuste de Inventario (-)</option>
				<option value="REVERSO">Reverso / Corrección (+)</option>
			</select>
		</div>
		<div>
			<label for="mov-cantidad" class="block text-xs font-medium text-gray-700 mb-1">Cantidad *</label>
			<Input id="mov-cantidad" type="number" min="1" bind:value={movCantidad} required />
			{#if selectedProductoForMovimiento}
				<p class="text-xs text-gray-500 mt-1">Stock actual en tienda: <strong>{selectedProductoForMovimiento.stock_actual}</strong> unidades.</p>
			{/if}
		</div>
		<div>
			<label for="mov-obs" class="block text-xs font-medium text-gray-700 mb-1">Observación</label>
			<textarea
				id="mov-obs"
				bind:value={movObservacion}
				rows="3"
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				placeholder="Motivo del movimiento..."
			></textarea>
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isMovimientoModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Registrar Movimiento</Button>
		</div>
	</form>
</Modal>

<Modal isOpen={isProdMovHistorialModalOpen} title={`Historial de Movimientos: ${selectedProductoForHistorial?.nombre ?? ''}`} onClose={() => isProdMovHistorialModalOpen = false}>
	<div class="space-y-4 max-h-96 overflow-y-auto">
		{#if loadingProdHistorial}
			<div class="py-6 text-center text-sm text-gray-500">Cargando movimientos...</div>
		{:else if historialMovimientos.length === 0}
			<div class="py-6 text-center text-sm text-gray-500">No hay movimientos registrados para este producto.</div>
		{:else}
			<div class="space-y-3">
				{#each historialMovimientos as mov}
					<div class="bg-gray-50 p-3 rounded-lg border border-gray-200 text-xs space-y-1">
						<div class="flex items-center justify-between font-semibold text-gray-900">
							<span class="px-2 py-0.5 rounded text-[10px] bg-indigo-100 text-indigo-800">{mov.tipo_movimiento}</span>
							<span class="text-gray-500">{new Date(mov.fecha).toLocaleString()}</span>
						</div>
						<div class="text-gray-700">
							Cantidad: <strong>{mov.cantidad}</strong> | Stock anterior: {mov.stock_anterior} ➔ Nuevo stock: <strong>{mov.stock_nuevo}</strong>
						</div>
						{#if mov.observacion}
							<div class="text-gray-600 italic">"{mov.observacion}"</div>
						{/if}
						<div class="text-[11px] text-gray-500 pt-1 border-t border-gray-200 flex justify-between">
							<span>Usuario: {mov.usuario_email ?? 'Sistema'}</span>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</Modal>

<Modal isOpen={isCatProdModalOpen} title="Crear Categoría de Productos (Tienda)" onClose={() => isCatProdModalOpen = false}>
	<form onsubmit={handleCreateCatProducto} class="space-y-4">
		<div>
			<label for="cat-prod-nombre" class="block text-xs font-medium text-gray-700 mb-1">Nombre de la Categoría *</label>
			<Input id="cat-prod-nombre" bind:value={newCatProdNombre} required placeholder="Ej. Bebidas & Hidratación" />
		</div>
		<div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isCatProdModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit">Crear Categoría</Button>
		</div>
	</form>
</Modal>
