<script lang="ts">
	import { session } from '#lib/state/session.svelte';
</script>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-bold text-white">Dashboard Principal</h1>
		<p class="text-sm text-zinc-400">Bienvenido de nuevo, {session.user?.email}</p>
	</div>

	<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
		<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-2">
			<span class="text-xs text-zinc-400 uppercase font-mono">Rol Activo</span>
			<span class="text-xl font-bold text-indigo-400">{session.user?.rol_nombre}</span>
		</div>
		<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-2">
			<span class="text-xs text-zinc-400 uppercase font-mono">Estado Sistema</span>
			<span class="text-xl font-bold text-emerald-400">Operativo (Conectado)</span>
		</div>
		<div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 flex flex-col gap-2">
			<span class="text-xs text-zinc-400 uppercase font-mono">Permisos Asignados</span>
			<span class="text-xl font-bold text-white">{session.permissions.length} permisos</span>
		</div>
	</div>
</div>
