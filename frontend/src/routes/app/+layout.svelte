<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { session } from '#lib/state/session.svelte';
	import { gymConfig } from '#lib/state/gymConfig.svelte';
	import { authApi } from '#lib/api/endpoints/auth.api';
	import { toastState } from '#lib/state/toast.svelte';
	import Button from '#lib/components/ui/Button.svelte';

	let { children } = $props();

	$effect(() => {
		if (!session.loading && !session.isAuthenticated) {
			goto('/login');
		}
	});

	async function handleLogout() {
		try {
			await authApi.logout();
			session.clear();
			toastState.info('Sesión finalizada');
			goto('/login');
		} catch (err: any) {
			toastState.error(err.message || 'Error al cerrar sesión');
		}
	}

	const navItems = [
		{ label: 'Dashboard', href: '/app', roles: ['ADMIN', 'RECEPCION', 'ENTRENADOR', 'CONTADOR', 'SOCIO'] },
		{ label: 'Configuración Maestra', href: '/app/configuracion', roles: ['ADMIN'] },
		{ label: 'Gestión de Usuarios', href: '/app/usuarios', roles: ['ADMIN', 'RECEPCION'] },
		{ label: 'Visor de Auditoría', href: '/app/auditoria', roles: ['ADMIN'] },
		{ label: 'Socios & Clientes', href: '/app/clientes', roles: ['ADMIN', 'RECEPCION'] },
		{ label: 'Suscripciones', href: '/app/suscripciones', roles: ['ADMIN', 'RECEPCION'] },
		{ label: 'POS & Caja', href: '/app/pos', roles: ['ADMIN', 'RECEPCION'] },
		{ label: 'Inventario', href: '/app/inventario', roles: ['ADMIN', 'RECEPCION'] },
		{ label: 'Personal & Nómina', href: '/app/personal', roles: ['ADMIN'] },
		{ label: 'Contabilidad', href: '/app/contabilidad', roles: ['ADMIN', 'CONTADOR'] },
		{ label: 'Portal del Socio', href: '/app/portal', roles: ['SOCIO'] },
		{ label: 'Portal Entrenador', href: '/app/entrenador', roles: ['ENTRENADOR'] }
	];

	const visibleNav = $derived(
		navItems.filter((item) => session.rol && item.roles.includes(session.rol))
	);
</script>

{#if session.loading}
	<div class="min-h-screen bg-zinc-950 flex items-center justify-center text-zinc-400">
		Cargando sesión...
	</div>
{:else if session.isAuthenticated}
	<div class="min-h-screen bg-zinc-950 flex">
		<!-- Sidebar -->
		<aside class="w-64 bg-zinc-900 border-r border-zinc-800 flex flex-col">
			<div class="p-6 border-b border-zinc-800 flex flex-col gap-2">
				{#if gymConfig.negocio?.logo_url}
					<img src={gymConfig.negocio.logo_url} alt="Logo" class="h-10 w-auto object-contain" />
				{/if}
				<h2 class="text-lg font-bold text-white truncate">
					{gymConfig.negocio?.nombre_comercial ?? 'Apex Gym ERP'}
				</h2>
				<span class="text-xs text-indigo-400 uppercase font-mono tracking-wider">
					{session.user?.rol_nombre}
				</span>
			</div>

			<nav class="flex-1 p-4 flex flex-col gap-1 overflow-y-auto">
				{#each visibleNav as item}
					<a
						href={item.href}
						class="px-4 py-2.5 rounded-xl text-sm font-medium transition-colors {page.url.pathname ===
						item.href
							? 'bg-indigo-600 text-white'
							: 'text-zinc-400 hover:text-white hover:bg-zinc-800'}"
					>
						{item.label}
					</a>
				{/each}
			</nav>

			<div class="p-4 border-t border-zinc-800 flex flex-col gap-3">
				<div class="px-2">
					<p class="text-xs text-zinc-400 truncate">{session.user?.email}</p>
				</div>
				<Button onclick={handleLogout} variant="outline" size="sm" class="w-full">
					Cerrar Sesión
				</Button>
			</div>
		</aside>

		<!-- Main Content Area -->
		<div class="flex-1 flex flex-col">
			<main class="flex-1 p-8 overflow-y-auto">
				{@render children()}
			</main>
		</div>
	</div>
{/if}
