<script lang="ts">
	import { onMount } from 'svelte';
	import { dashboardApi, type DashboardResponse } from '#lib/api/endpoints/dashboard.api';
	import { session } from '#lib/state/session.svelte';
	import { formatCOP } from '#lib/utils/formatters';
	import { toastState } from '#lib/state/toast.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let dashboardData = $state<DashboardResponse | null>(null);
	let loading = $state(true);

	async function loadDashboard() {
		loading = true;
		try {
			const res = await dashboardApi.getResumen();
			dashboardData = res;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar resumen del dashboard');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadDashboard();
	});

	const role = $derived(dashboardData?.role ?? session.rol);
	const data = $derived(dashboardData?.data);
</script>

<div class="flex flex-col gap-8">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-bold text-white">Tablero de Control</h1>
		<p class="text-sm text-zinc-400">
			Bienvenido, <span class="text-white font-medium">{session.user?.email}</span> ({session.user
				?.rol_nombre})
		</p>
	</div>

	{#if loading}
		<div class="p-8 text-center text-zinc-500">Cargando métricas...</div>
	{:else if role === 'ADMIN' || role === 'RECEPCION'}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
			<!-- Caja -->
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<div class="flex items-center justify-between">
					<span class="text-xs text-zinc-400 uppercase font-mono">Caja de Hoy</span>
					<Badge variant={data?.caja_abierta ? 'success' : 'warning'}>
						{data?.caja_abierta ? 'Abierta' : 'Cerrada'}
					</Badge>
				</div>
				<span class="text-2xl font-bold text-white">
					{formatCOP(data?.base_inicial_efectivo ?? 0)}
				</span>
				<span class="text-xs text-zinc-500">Base inicial en efectivo</span>
			</div>

			<!-- Socios Activos -->
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Socios Activos / Por Vencer</span>
				<div class="flex items-baseline gap-2">
					<span class="text-2xl font-bold text-indigo-400">{data?.total_socios_activos ?? 0}</span>
					<span class="text-sm text-amber-400">({data?.socios_por_vencer ?? 0} por vencer)</span>
				</div>
				<span class="text-xs text-zinc-500">Membresías vigentes</span>
			</div>

			<!-- Stock Crítico -->
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Stock Crítico Tienda</span>
				<span class="text-2xl font-bold text-red-400">{data?.productos_stock_critico ?? 0}</span>
				<span class="text-xs text-zinc-500">Productos con stock bajo mínimo</span>
			</div>

			<!-- Balance Mes -->
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Utilidad Neta (Mes)</span>
				<span class="text-2xl font-bold text-emerald-400">
					{formatCOP(data?.utilidad_neta_mes ?? 0)}
				</span>
				<span class="text-xs text-zinc-500">Ingresos vs Egresos del mes</span>
			</div>
		</div>

		<!-- Atajos rápidos -->
		<div class="flex flex-col gap-4 bg-zinc-900 border border-zinc-800 p-6 rounded-2xl">
			<h3 class="text-lg font-semibold text-white">Atajos Rápidos Operativos</h3>
			<div class="flex flex-wrap gap-3">
				<a
					href="/app/clientes"
					class="px-4 py-2 text-sm font-medium border border-zinc-700 rounded-lg text-zinc-200 hover:bg-zinc-800 transition-colors"
					>Gestionar Socios</a
				>
				<a
					href="/app/suscripciones"
					class="px-4 py-2 text-sm font-medium border border-zinc-700 rounded-lg text-zinc-200 hover:bg-zinc-800 transition-colors"
					>Renovar Suscripción</a
				>
				<a
					href="/app/pos"
					class="px-4 py-2 text-sm font-medium bg-indigo-600 text-white rounded-lg hover:bg-indigo-700 transition-colors"
					>Mostrador POS</a
				>
				<a
					href="/app/inventario"
					class="px-4 py-2 text-sm font-medium border border-zinc-700 rounded-lg text-zinc-200 hover:bg-zinc-800 transition-colors"
					>Ver Inventario</a
				>
			</div>
		</div>
	{:else if role === 'CONTADOR'}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Ingresos del Mes</span>
				<span class="text-2xl font-bold text-emerald-400"
					>{formatCOP(data?.total_ingresos_mes ?? 0)}</span
				>
			</div>
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Egresos del Mes</span>
				<span class="text-2xl font-bold text-red-400">{formatCOP(data?.total_egresos_mes ?? 0)}</span>
			</div>
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Utilidad Neta</span>
				<span class="text-2xl font-bold text-indigo-400">{formatCOP(data?.utilidad_neta_mes ?? 0)}</span>
			</div>
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Nómina Pendiente</span>
				<span class="text-2xl font-bold text-amber-400">{formatCOP(data?.nomina_pendiente ?? 0)}</span>
			</div>
		</div>
	{:else if role === 'ENTRENADOR'}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6 max-w-2xl">
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Horas Trabajadas (Mes)</span>
				<span class="text-3xl font-bold text-indigo-400">{data?.horas_mes ?? 0} hrs</span>
			</div>
			<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-3">
				<span class="text-xs text-zinc-400 uppercase font-mono">Estado de Honorarios</span>
				<Badge variant={data?.ultima_nomina_estado === 'PAGADO' ? 'success' : 'warning'}>
					{data?.ultima_nomina_estado ?? 'PENDIENTE'}
				</Badge>
			</div>
		</div>
	{:else if role === 'SOCIO'}
		<div class="flex flex-col gap-6 max-w-xl bg-zinc-900 border border-zinc-800 p-8 rounded-2xl">
			<div class="flex items-center justify-between">
				<h3 class="text-xl font-bold text-white">Mi Membresía</h3>
				<Badge variant={data?.suscripcion_estado === 'ACTIVA' ? 'success' : 'danger'}>
					{data?.suscripcion_estado ?? 'SIN SUSCRIPCIÓN'}
				</Badge>
			</div>

			<div class="flex flex-col gap-2 text-sm text-zinc-300">
				<p>Plan actual: <span class="text-white font-semibold">{data?.plan_nombre ?? 'Ninguno'}</span></p>
				<p>Fecha de vencimiento: <span class="text-white font-semibold">{data?.fecha_fin ?? 'N/A'}</span></p>
				<p>Días restantes: <span class="text-indigo-400 font-bold">{data?.dias_restantes ?? 0} días</span></p>
			</div>

			<a
				href="/app/portal"
				class="inline-flex items-center justify-center px-4 py-2 text-sm font-medium bg-indigo-600 text-white rounded-lg hover:bg-indigo-700 transition-colors"
				>Ir al Portal del Socio</a
			>
		</div>
	{/if}
</div>
