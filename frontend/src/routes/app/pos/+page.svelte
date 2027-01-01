<script lang="ts">
	import { onMount } from 'svelte';
	import { cajasApi, type CajasTurnoDTO, type ArqueoResponseDTO } from '#lib/api/endpoints/cajas.api';
	import { pagosApi, type MetodoPagoDTO, type PagoReciboDTO, type CobroItemRequestDTO } from '#lib/api/endpoints/pagos.api';
	import { inventarioApi, type ProductoDTO } from '#lib/api/endpoints/inventario.api';
	import { clientesApi, type ClienteDTO } from '#lib/api/endpoints/clientes.api';
	import { catalogoApi, type PlanDTO } from '#lib/api/endpoints/catalogo.api';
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

	// POS Mostrador State
	let metodosPago = $state<MetodoPagoDTO[]>([]);
	let productos = $state<ProductoDTO[]>([]);
	let clientes = $state<ClienteDTO[]>([]);
	let planes = $state<PlanDTO[]>([]);

	let selectedClienteID = $state<number | null>(null);
	let selectedMetodoPagoID = $state<number>(1);
	let referenciaTransaccion = $state('');

	// Cart items
	let cartItems = $state<Array<{
		tipoItem: 'SUSCRIPCION' | 'INSCRIPCION' | 'PRODUCTO';
		itemID: number;
		nombre: string;
		cantidad: number;
		precioUnitario: number;
	}>>([]);

	let busquedaProducto = $state('');
	let busquedaCliente = $state('');

	let montoTotalCart = $derived(cartItems.reduce((acc, item) => acc + (item.cantidad * item.precioUnitario), 0));

	// Selected payment method details
	let selectedMetodo = $derived(metodosPago.find(m => m.id === selectedMetodoPagoID));
	let requiereRef = $derived(selectedMetodo?.requiere_referencia || ['BREB', 'NEQUI', 'DAVIPLANTA', 'BANCOLOMBIA'].includes(selectedMetodo?.codigo || ''));

	// Success Receipt Modal
	let isSuccessModalOpen = $state(false);
	let reciboGenerado = $state<PagoReciboDTO | null>(null);

	// Anular Modal State
	let isAnularModalOpen = $state(false);
	let reciboToAnularID = $state<number | null>(null);
	let motivoAnulacion = $state('');

	// Recientes recibos del turno
	let historialRecibos = $state<PagoReciboDTO[]>([]);

	async function loadCaja() {
		loading = true;
		try {
			cajaActual = await cajasApi.getCajaActual();
			if (cajaActual) {
				await loadPOSData();
			}
		} catch (err: any) {
			toastState.error(err.message || 'Error al consultar estado de caja');
		} finally {
			loading = false;
		}
	}

	async function loadPOSData() {
		try {
			const [metodosRes, prodRes, cliRes, planRes] = await Promise.all([
				pagosApi.listMetodosPago(),
				inventarioApi.listProductos(),
				clientesApi.listClients(true),
				catalogoApi.listPlanes(true)
			]);
			metodosPago = metodosRes;
			if (metodosPago.length > 0) selectedMetodoPagoID = metodosPago[0].id;
			productos = prodRes;
			clientes = cliRes;
			planes = planRes;
		} catch (err: any) {
			toastState.error('Error al cargar datos del POS');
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
			await loadPOSData();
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
			efectivoContado = arqueoData.total_efectivo_esperado;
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

	function addProductoToCart(p: ProductoDTO) {
		const existing = cartItems.find(i => i.tipoItem === 'PRODUCTO' && i.itemID === p.id);
		if (existing) {
			if (existing.cantidad + 1 > p.stock_actual) {
				toastState.error(`Stock insuficiente. Stock disponible: ${p.stock_actual}`);
				return;
			}
			existing.cantidad += 1;
		} else {
			if (p.stock_actual < 1) {
				toastState.error('Producto sin stock disponible');
				return;
			}
			cartItems.push({
				tipoItem: 'PRODUCTO',
				itemID: p.id,
				nombre: p.nombre,
				cantidad: 1,
				precioUnitario: p.precio_venta
			});
		}
	}

	function addPlanToCart(plan: PlanDTO) {
		if (!selectedClienteID) {
			toastState.error('Debe seleccionar un socio antes de agregar una suscripción o plan');
			return;
		}
		// Check if already in cart
		const existing = cartItems.find(i => i.tipoItem === 'SUSCRIPCION' && i.itemID === plan.id);
		if (existing) {
			existing.cantidad += 1;
		} else {
			cartItems.push({
				tipoItem: 'SUSCRIPCION',
				itemID: plan.id,
				nombre: `Suscripción: ${plan.nombre}`,
				cantidad: 1,
				precioUnitario: plan.precio_actual
			});
		}
	}

	function removeItem(index: number) {
		cartItems.splice(index, 1);
	}

	async function procesarCobro(e: Event) {
		e.preventDefault();
		if (cartItems.length === 0) {
			toastState.error('El carrito de cobro está vacío');
			return;
		}
		if (requiereRef && (!referenciaTransaccion || referenciaTransaccion.trim() === '')) {
			toastState.error(`El método de pago ${selectedMetodo?.nombre} exige número de referencia`);
			return;
		}

		try {
			const reqPayload = {
				cliente_id: selectedClienteID || undefined,
				metodo_pago_id: selectedMetodoPagoID,
				referencia_transaccion: referenciaTransaccion ? referenciaTransaccion.trim() : undefined,
				items: cartItems.map(i => ({
					tipo_item: i.tipoItem,
					item_id: i.itemID,
					cantidad: i.cantidad,
					precio_unitario: i.precioUnitario
				}))
			};

			const res = await pagosApi.cobroMostrador(reqPayload);
			reciboGenerado = res;
			historialRecibos = [res, ...historialRecibos];
			toastState.success(`¡Cobro exitoso! Recibo ${res.numero_consecutivo} generado`);
			
			// Reset cart
			cartItems = [];
			referenciaTransaccion = '';
			selectedClienteID = null;

			isSuccessModalOpen = true;
			// Refresh products stock
			const prodRes = await inventarioApi.listProductos();
			productos = prodRes;
		} catch (err: any) {
			toastState.error(err.message || 'Error al procesar cobro en mostrador');
		}
	}

	function abrirModalAnular(id: number) {
		reciboToAnularID = id;
		motivoAnulacion = '';
		isAnularModalOpen = true;
	}

	async function confirmarAnulacion(e: Event) {
		e.preventDefault();
		if (!reciboToAnularID || !motivoAnulacion) return;
		try {
			await pagosApi.anularRecibo(reciboToAnularID, motivoAnulacion);
			toastState.success('Recibo anulado exitosamente y stock revertido');
			isAnularModalOpen = false;
			// Update local list
			historialRecibos = historialRecibos.map(r => r.id === reciboToAnularID ? { ...r, estado: 'ANULADO', motivo_anulacion: motivoAnulacion } : r);
		} catch (err: any) {
			toastState.error(err.message || 'Error al anular recibo');
		}
	}
</script>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-gray-900 tracking-tight">Mostrador POS & Caja</h1>
			<p class="text-sm text-gray-600">Venta rápida de productos de tienda y cobro/renovación de suscripciones en mostrador.</p>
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
		<!-- Box is open: Banner & POS interface -->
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

		<!-- POS Grid Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
			<!-- Left: Selector de Catálogo (Productos & Planes) -->
			<div class="lg:col-span-7 space-y-6">
				<!-- Cliente Selector -->
				<div class="bg-white p-5 rounded-xl shadow-xs border border-gray-200 space-y-3">
					<label for="socio-select" class="block text-xs font-bold uppercase tracking-wider text-gray-700">1. Socio / Cliente (Opcional para Tienda, Requerido para Suscripción)</label>
					<select
						id="socio-select"
						bind:value={selectedClienteID}
						class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
					>
						<option value={null}>-- Cliente General / Mostrador Anónimo --</option>
						{#each clientes as c}
							<option value={c.id}>{c.nombres} {c.apellidos} ({c.numero_documento})</option>
						{/each}
					</select>
				</div>

				<!-- Productos Tienda -->
				<div class="bg-white p-5 rounded-xl shadow-xs border border-gray-200 space-y-4">
					<div class="flex items-center justify-between">
						<h3 class="text-xs font-bold uppercase tracking-wider text-gray-700">2. Productos de Tienda (Clic para Agregar)</h3>
						<input
							type="text"
							bind:value={busquedaProducto}
							placeholder="Buscar producto..."
							class="text-xs rounded-lg border-gray-300 border px-2.5 py-1.5 focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
						/>
					</div>

					<div class="grid grid-cols-2 sm:grid-cols-3 gap-3 max-h-64 overflow-y-auto pr-1">
						{#each productos.filter(p => p.activo && (busquedaProducto === '' || p.nombre.toLowerCase().includes(busquedaProducto.toLowerCase()))) as p}
							<button
								type="button"
								onclick={() => addProductoToCart(p)}
								class="p-3 bg-gray-50 hover:bg-indigo-50 border border-gray-200 hover:border-indigo-300 rounded-xl text-left transition flex flex-col justify-between gap-2 group cursor-pointer"
							>
								<div>
									<div class="text-xs font-bold text-gray-900 group-hover:text-indigo-900 truncate">{p.nombre}</div>
									<div class="text-[11px] font-mono text-indigo-700 font-bold mt-0.5">{formatCOP(p.precio_venta)}</div>
								</div>
								<div class="flex items-center justify-between text-[10px] text-gray-500">
									<span>Stock: <strong class={p.stock_actual <= p.stock_minimo ? 'text-red-600' : 'text-gray-700'}>{p.stock_actual}</strong></span>
									<span class="text-indigo-600 font-medium">+ Agregar</span>
								</div>
							</button>
						{/each}
					</div>
				</div>

				<!-- Planes / Suscripciones -->
				<div class="bg-white p-5 rounded-xl shadow-xs border border-gray-200 space-y-4">
					<h3 class="text-xs font-bold uppercase tracking-wider text-gray-700">3. Planes y Suscripciones (Requiere Socio Seleccionado)</h3>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 max-h-48 overflow-y-auto pr-1">
						{#each planes.filter(pl => pl.activo) as pl}
							<button
								type="button"
								onclick={() => addPlanToCart(pl)}
								class="p-3 bg-gray-50 hover:bg-emerald-50 border border-gray-200 hover:border-emerald-300 rounded-xl text-left transition flex items-center justify-between group cursor-pointer"
							>
								<div>
									<div class="text-xs font-bold text-gray-900 group-hover:text-emerald-900">{pl.nombre}</div>
									<div class="text-[10px] text-gray-500 capitalize">{pl.modalidad}</div>
								</div>
								<div class="text-right">
									<div class="text-xs font-bold font-mono text-emerald-800">{formatCOP(pl.precio_actual)}</div>
									<span class="text-[10px] text-emerald-600 font-medium">+ Seleccionar</span>
								</div>
							</button>
						{/each}
					</div>
				</div>
			</div>

			<!-- Right: Resumen del Carrito & Pago -->
			<div class="lg:col-span-5 space-y-6">
				<div class="bg-white p-6 rounded-xl shadow-xs border border-gray-200 space-y-6 sticky top-6">
					<h3 class="text-sm font-bold uppercase tracking-wider text-gray-900 pb-2 border-b border-gray-100">Resumen de Cobro Mostrador</h3>

					<!-- Cart Items List -->
					{#if cartItems.length === 0}
						<div class="text-center py-8 text-xs text-gray-400 italic bg-gray-50 rounded-xl border border-dashed border-gray-200">
							Carrito vacío. Haga clic en productos o planes para agregarlos al cobro.
						</div>
					{:else}
						<div class="space-y-2 max-h-56 overflow-y-auto pr-1">
							{#each cartItems as item, idx}
								<div class="p-2.5 bg-gray-50 rounded-lg border border-gray-200 text-xs flex items-center justify-between gap-2">
									<div class="truncate">
										<div class="font-bold text-gray-900 truncate">{item.nombre}</div>
										<div class="text-[10px] text-gray-500 font-mono">{formatCOP(item.precioUnitario)} c/u</div>
									</div>
									<div class="flex items-center gap-3 shrink-0">
										<div class="font-mono font-bold">x{item.cantidad}</div>
										<div class="font-mono font-bold text-indigo-700">{formatCOP(item.cantidad * item.precioUnitario)}</div>
										<button type="button" onclick={() => removeItem(idx)} class="text-red-500 hover:text-red-700 font-bold px-1">×</button>
									</div>
								</div>
							{/each}
						</div>

						<!-- Total Bar -->
						<div class="bg-indigo-900 text-white p-4 rounded-xl flex items-center justify-between">
							<span class="text-xs uppercase font-medium tracking-wider">Total a Cobrar</span>
							<span class="text-xl font-bold font-mono">{formatCOP(montoTotalCart)}</span>
						</div>
					{/if}

					<!-- Metodo de Pago Form -->
					<form onsubmit={procesarCobro} class="space-y-4 pt-2 border-t border-gray-100">
						<div>
							<label for="metodo-select" class="block text-xs font-medium text-gray-700 mb-1">Método de Pago *</label>
							<select
								id="metodo-select"
								bind:value={selectedMetodoPagoID}
								class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
							>
								{#each metodosPago as m}
									<option value={m.id}>{m.nombre} {m.requiere_referencia ? '(Requiere Ref)' : ''}</option>
								{/each}
							</select>
						</div>

						{#if requiereRef}
							<div>
								<label for="ref-input" class="block text-xs font-medium text-indigo-700 mb-1">Número de Referencia Comprobante *</label>
								<Input id="ref-input" type="text" bind:value={referenciaTransaccion} required placeholder="Ej. TR-98234719" />
								<p class="text-[10px] text-gray-500 mt-1">Obligatorio para transferencias Bre-B, Nequi, Daviplata o Bancolombia.</p>
							</div>
						{/if}

						<Button variant="primary" type="submit" class="w-full" disabled={cartItems.length === 0}>
							⚡ Confirmar y Procesar Cobro
						</Button>
					</form>
				</div>

				<!-- Historial Rápido del Turno -->
				<div class="bg-white p-6 rounded-xl shadow-xs border border-gray-200 space-y-4">
					<h3 class="text-xs font-bold uppercase tracking-wider text-gray-700">Historial Rápido del Turno</h3>
					{#if historialRecibos.length === 0}
						<div class="text-xs text-gray-400 italic">No hay ventas registradas en este turno todavía.</div>
					{:else}
						<div class="space-y-2 max-h-48 overflow-y-auto">
							{#each historialRecibos as rec}
								<div class="p-2.5 bg-gray-50 rounded-lg border border-gray-200 text-xs flex items-center justify-between gap-2">
									<div>
										<div class="font-bold text-gray-900">{rec.numero_consecutivo} — <span class="font-mono text-indigo-700">{formatCOP(rec.monto_total)}</span></div>
										<div class="text-[10px] text-gray-500">{rec.metodo_pago_nombre} | {rec.estado}</div>
									</div>
									<div class="flex items-center gap-1.5">
										<a
											href={pagosApi.getReciboPDFUrl(rec.id)}
											target="_blank"
											class="px-2 py-1 bg-indigo-100 text-indigo-800 rounded font-medium text-[10px] hover:bg-indigo-200 transition"
										>
											📄 PDF
										</a>
										{#if session.rol === 'ADMIN' && rec.estado !== 'ANULADO'}
											<button
												type="button"
												onclick={() => abrirModalAnular(rec.id)}
												class="px-2 py-1 bg-red-100 text-red-800 rounded font-medium text-[10px] hover:bg-red-200 transition"
											>
												Anular
											</button>
										{/if}
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			</div>
		</div>
	{/if}
</div>

<!-- Modal Arqueo & Cierre de Caja -->
<Modal isOpen={isArqueoCierreModalOpen} title="Arqueo y Cierre de Turno de Caja" onClose={() => isArqueoCierreModalOpen = false}>
	<div class="space-y-6 max-h-[80vh] overflow-y-auto pr-1">
		{#if loadingArqueo}
			<div class="py-8 text-center text-sm text-gray-500">Calculando arqueo financiero...</div>
		{:else if arqueoData}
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

			<form onsubmit={handleCerrarCaja} class="space-y-4 pt-2 border-t border-gray-200">
				<div>
					<label for="efectivo-contado" class="block text-xs font-medium text-gray-700 mb-1">Efectivo Contado Físico en Caja (COP) *</label>
					<Input id="efectivo-contado" type="number" min="0" bind:value={efectivoContado} required />
				</div>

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
					</div>
					<div class="text-base font-bold font-mono">
						{diferenciaCalculada > 0 ? `+${formatCOP(diferenciaCalculada)}` : formatCOP(diferenciaCalculada)}
					</div>
				</div>

				<div>
					<label for="cierre-obs" class="block text-xs font-medium text-gray-700 mb-1">Observaciones / Justificación</label>
					<textarea
						id="cierre-obs"
						bind:value={observacionesCierre}
						rows="2"
						class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
						placeholder="Notas sobre sobrantes o faltantes..."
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

<!-- Success Modal & PDF Download Option -->
<Modal isOpen={isSuccessModalOpen} title="¡Cobro Exitoso!" onClose={() => isSuccessModalOpen = false}>
	{#if reciboGenerado}
		<div class="space-y-6 text-center py-4">
			<div class="text-5xl">✅</div>
			<div class="space-y-1">
				<div class="text-xs text-gray-500 uppercase font-medium">Recibo Generado</div>
				<div class="text-2xl font-bold font-mono text-indigo-900">{reciboGenerado.numero_consecutivo}</div>
				<div class="text-sm font-bold text-gray-800 mt-2">Total Pagado: {formatCOP(reciboGenerado.monto_total)}</div>
			</div>

			<div class="flex flex-col sm:flex-row items-center justify-center gap-3 pt-4 border-t border-gray-100">
				<a
					href={pagosApi.getReciboPDFUrl(reciboGenerado.id)}
					target="_blank"
					class="w-full sm:w-auto px-5 py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white font-medium rounded-xl text-sm transition flex items-center justify-center gap-2 shadow-sm"
				>
					📄 Descargar Recibo PDF
				</a>
				<Button variant="outline" class="w-full sm:w-auto" onclick={() => isSuccessModalOpen = false}>Nueva Venta</Button>
			</div>
		</div>
	{/if}
</Modal>

<!-- Anular Recibo Modal -->
<Modal isOpen={isAnularModalOpen} title="Anular Recibo de Pago" onClose={() => isAnularModalOpen = false}>
	<form onsubmit={confirmarAnulacion} class="space-y-4">
		<div class="text-xs text-red-600 font-medium">
			Advertencia: La anulación es una operación crítica que revierte el stock de los productos vendidos y cancela la suscripción vinculada.
		</div>
		<div>
			<label for="motivo-anulacion" class="block text-xs font-medium text-gray-700 mb-1">Motivo Obligatorio de Anulación *</label>
			<textarea
				id="motivo-anulacion"
				bind:value={motivoAnulacion}
				rows="3"
				required
				minlength="3"
				class="w-full rounded-lg border-gray-300 border px-3 py-2 text-sm bg-white focus:ring-2 focus:ring-indigo-500 focus:outline-hidden"
				placeholder="Describa la razón de la anulación..."
			></textarea>
		</div>
		<div class="flex justify-end gap-3 pt-3 border-t border-gray-100">
			<Button variant="outline" type="button" onclick={() => isAnularModalOpen = false}>Cancelar</Button>
			<Button variant="primary" type="submit" class="bg-red-600 hover:bg-red-700 text-white">Confirmar Anulación</Button>
		</div>
	</form>
</Modal>
