<script lang="ts">
	import { onMount } from 'svelte';
	import { seguridadApi, type UserListDTO, type RoleDTO } from '#lib/api/endpoints/seguridad.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import DataTable from '#lib/components/ui/DataTable.svelte';

	let users = $state<UserListDTO[]>([]);
	let roles = $state<RoleDTO[]>([]);
	let search = $state('');
	let loading = $state(false);

	let isCreateOpen = $state(false);
	let newEmail = $state('');
	let newPassword = $state('');
	let newRolID = $state<number>(3); // Default Entrenador

	let isPasswordOpen = $state(false);
	let targetUser = $state<UserListDTO | null>(null);
	let updatedPassword = $state('');

	async function loadData() {
		loading = true;
		try {
			const [userRes, roleRes] = await Promise.all([
				seguridadApi.listUsers(search),
				seguridadApi.listRoles()
			]);
			users = userRes.data;
			roles = roleRes;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar usuarios');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadData();
	});

	const availableRoles = $derived(
		session.rol === 'RECEPCION'
			? roles.filter((r) => r.codigo === 'ENTRENADOR' || r.codigo === 'SOCIO')
			: roles
	);

	async function handleCreateUser(e: Event) {
		e.preventDefault();
		try {
			await seguridadApi.createUser({
				email: newEmail,
				password: newPassword,
				rol_id: Number(newRolID)
			});
			toastState.success('Usuario creado exitosamente');
			isCreateOpen = false;
			newEmail = '';
			newPassword = '';
			loadData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al crear usuario');
		}
	}

	async function handleToggleStatus(user: UserListDTO) {
		try {
			await seguridadApi.updateUser(user.id, { activo: !user.activo });
			toastState.success('Estado de usuario actualizado');
			loadData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al actualizar estado');
		}
	}

	async function handleUpdatePassword(e: Event) {
		e.preventDefault();
		if (!targetUser) return;
		try {
			await seguridadApi.updateUser(targetUser.id, { password: updatedPassword });
			toastState.success('Contraseña actualizada exitosamente');
			isPasswordOpen = false;
			updatedPassword = '';
			targetUser = null;
		} catch (err: any) {
			toastState.error(err.message || 'Error al actualizar contraseña');
		}
	}

	const columns = [
		{ header: 'ID', accessor: 'id' as keyof UserListDTO },
		{ header: 'Email', accessor: 'email' as keyof UserListDTO },
		{
			header: 'Rol',
			accessor: (u: UserListDTO) => u.rol_nombre
		},
		{
			header: 'Estado',
			accessor: (u: UserListDTO) => (u.activo ? 'Activo' : 'Inactivo')
		},
		{
			header: 'Último Login',
			accessor: (u: UserListDTO) => u.ultimo_login ? new Date(u.ultimo_login).toLocaleString() : 'Nunca'
		},
		{
			header: 'Acciones',
			accessor: (u: UserListDTO) => 'Acciones' // Custom render below or handled in row
		}
	];
</script>

<div class="flex flex-col gap-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-3xl font-bold text-white">Gestión de Usuarios</h1>
			<p class="text-sm text-zinc-400">Administración de cuentas y jerarquía de accesos</p>
		</div>
		<Button onclick={() => (isCreateOpen = true)} variant="primary">Nuevo Usuario</Button>
	</div>

	<div class="flex items-center gap-4 bg-zinc-900 border border-zinc-800 p-4 rounded-xl">
		<Input placeholder="Buscar por email..." bind:value={search} oninput={loadData} />
	</div>

	<div class="w-full overflow-x-auto rounded-xl border border-zinc-800 bg-zinc-900">
		<table class="w-full text-left text-sm text-zinc-300">
			<thead class="bg-zinc-950 text-xs uppercase text-zinc-400 border-b border-zinc-800">
				<tr>
					<th class="px-6 py-3">ID</th>
					<th class="px-6 py-3">Email</th>
					<th class="px-6 py-3">Rol</th>
					<th class="px-6 py-3">Estado</th>
					<th class="px-6 py-3">Último Login</th>
					<th class="px-6 py-3 text-right">Acciones</th>
				</tr>
			</thead>
			<tbody class="divide-y divide-zinc-800">
				{#each users as u}
					<tr class="hover:bg-zinc-800/50 transition-colors">
						<td class="px-6 py-4 font-mono text-xs">{u.id}</td>
						<td class="px-6 py-4 font-medium text-white">{u.email}</td>
						<td class="px-6 py-4">
							<Badge variant="info">{u.rol_nombre}</Badge>
						</td>
						<td class="px-6 py-4">
							<Badge variant={u.activo ? 'success' : 'danger'}>
								{u.activo ? 'Activo' : 'Inactivo'}
							</Badge>
						</td>
						<td class="px-6 py-4 text-xs text-zinc-400">
							{u.ultimo_login ? new Date(u.ultimo_login).toLocaleString() : 'Nunca'}
						</td>
						<td class="px-6 py-4 text-right flex items-center justify-end gap-2">
							<Button
								onclick={() => {
									targetUser = u;
									isPasswordOpen = true;
								}}
								variant="outline"
								size="sm"
							>
								Cambiar Clave
							</Button>
							<Button
								onclick={() => handleToggleStatus(u)}
								variant={u.activo ? 'danger' : 'primary'}
								size="sm"
							>
								{u.activo ? 'Desactivar' : 'Activar'}
							</Button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</div>

<!-- Modal Crear Usuario -->
<Modal isOpen={isCreateOpen} title="Registrar Nuevo Usuario" onClose={() => (isCreateOpen = false)}>
	<form onsubmit={handleCreateUser} class="flex flex-col gap-4">
		<Input type="email" label="Correo Electrónico" bind:value={newEmail} required />
		<Input type="password" label="Contraseña Temporal" bind:value={newPassword} required />
		<div class="flex flex-col gap-1.5">
			<label for="rol-select" class="text-xs font-medium text-zinc-300">Rol del Usuario</label>
			<select
				id="rol-select"
				bind:value={newRolID}
				class="w-full px-3 py-2 text-sm bg-zinc-900 border border-zinc-700 rounded-lg text-zinc-100 focus:outline-none focus:ring-2 focus:ring-indigo-500"
			>
				{#each availableRoles as r}
					<option value={r.id}>{r.nombre}</option>
				{/each}
			</select>
		</div>
		<div class="flex justify-end gap-3 mt-4">
			<Button type="button" onclick={() => (isCreateOpen = false)} variant="outline">Cancelar</Button>
			<Button type="submit" variant="primary">Crear Usuario</Button>
		</div>
	</form>
</Modal>

<!-- Modal Cambiar Contraseña -->
<Modal
	isOpen={isPasswordOpen}
	title="Cambiar Contraseña"
	onClose={() => (isPasswordOpen = false)}
>
	<form onsubmit={handleUpdatePassword} class="flex flex-col gap-4">
		<p class="text-sm text-zinc-400">
			Actualizando contraseña para: <span class="text-white font-medium">{targetUser?.email}</span>
		</p>
		<Input type="password" label="Nueva Contraseña" bind:value={updatedPassword} required />
		<div class="flex justify-end gap-3 mt-4">
			<Button type="button" onclick={() => (isPasswordOpen = false)} variant="outline">Cancelar</Button>
			<Button type="submit" variant="primary">Actualizar</Button>
		</div>
	</form>
</Modal>
