<script lang="ts">
	import { onMount } from 'svelte';
	import { clientesApi, type ClienteDTO } from '#lib/api/endpoints/clientes.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let clientes = $state<ClienteDTO[]>([]);
	let loading = $state(true);
	let filtroBusqueda = $state('');
	let filtroActivo = $state<string>('todos');

	// Modal Client State
	let isClientModalOpen = $state(false);
	let editingClient = $state<ClienteDTO | null>(null);
	let tipoDoc = $state<'CC' | 'TI' | 'CE' | 'PASAPORTE' | 'PPT'>('CC');
	let numDoc = $state('');
	let nombres = $state('');
	let apellidos = $state('');
	let telefono = $state('');
	let email = $state('');
	let fechaNac = $state('');
	let habeasDataAceptado = $state(false);

	// Modal Photo State
	let isPhotoModalOpen = $state(false);
	let selectedClientForPhoto = $state<ClienteDTO | null>(null);
	let photoFile = $state<File | null>(null);
	let photoPreview = $state<string | null>(null);

	// Modal Detail / Ficha State
	let isDetailModalOpen = $state(false);
	let viewingClient = $state<ClienteDTO | null>(null);

	async function loadClients() {
		loading = true;
		try {
			let actParam: boolean | undefined = undefined;
			if (filtroActivo === 'activos') actParam = true;
			if (filtroActivo === 'inactivos') actParam = false;

			clientes = await clientesApi.listClients(actParam, filtroBusqueda);
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar socios');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadClients();
	});

	function handleSearchInput() {
		loadClients();
	}

	function openCreateClient() {
		editingClient = null;
		tipoDoc = 'CC';
		numDoc = '';
		nombres = '';
		apellidos = '';
		telefono = '';
		email = '';
		fechaNac = '';
		habeasDataAceptado = false;
		isClientModalOpen = true;
	}

	function openEditClient(c: ClienteDTO) {
		editingClient = c;
		tipoDoc = c.tipo_documento;
		numDoc = c.numero_documento;
		nombres = c.nombres;
		apellidos = c.apellidos;
		telefono = c.telefono;
		email = c.email;
		fechaNac = c.fecha_nacimiento ?? '';
		habeasDataAceptado = true;
		isClientModalOpen = true;
	}

	function openDetail(c: ClienteDTO) {
		viewingClient = c;
		isDetailModalOpen = true;
	}

	function openPhotoModal(c: ClienteDTO) {
		selectedClientForPhoto = c;
		photoFile = null;
		photoPreview = c.foto_url ?? null;
		isPhotoModalOpen = true;
	}

	function handleFileChange(e: Event) {
		const target = e.target as HTMLInputElement;
		if (!target.files || target.files.length === 0) return;
		photoFile = target.files[0];
		photoPreview = URL.createObjectURL(photoFile);
	}

	async function handleUploadPhoto(e: Event) {
		e.preventDefault();
		if (!selectedClientForPhoto || !photoFile) return;
		try {
			await clientesApi.uploadPhoto(selectedClientForPhoto.id, photoFile);
			toastState.success('Foto de perfil actualizada');
			isPhotoModalOpen = false;
			await loadClients();
		} catch (err: any) {
			toastState.error(err.message || 'Error al subir foto');
		}
	}

	async function handleSaveClient(e: Event) {
		e.preventDefault();
		try {
			const payload = {
				tipo_documento: tipoDoc,
				numero_documento: numDoc,
				nombres,
				apellidos,
				telefono,
				email,
				fecha_nacimiento: fechaNac || undefined,
				habeas_data_aceptado: habeasDataAceptado,
				habeas_data_aceptado_en: new Date().toISOString()
			};

			if (editingClient) {
				await clientesApi.updateClient(editingClient.id, payload);
				toastState.success('Socio actualizado correctamente');
			} else {
				await clientesApi.createClient(payload);
				toastState.success('Socio registrado exitosamente');
			}
			isClientModalOpen = false;
			await loadClients();
		} catch (err: any) {
			toastState.error(err.message || 'Error al guardar socio');
		}
	}

	async function handleToggleStatus(c: ClienteDTO) {
		try {
			const nuevoEstado = !c.activo;
			await clientesApi.toggleClientStatus(c.id, nuevoEstado);
			toastState.success(nuevoEstado ? 'Socio activado' : 'Socio desactivado (Soft Delete)');
			await loadClients();
		} catch (err: any) {
			toastState.error(err.message || 'Error al cambiar estado del socio');
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-zinc-100 tracking-tight">Gestión de Socios y Habeas Data</h1>
			<p class="text-sm text-zinc-400">Directorio de miembros, cumplimiento Ley 1581, fichas y estado operativo.</p>
		</div>

		{#if session.rol === 'ADMIN' || session.rol === 'RECEPCION'}
			<Button onclick={openCreateClient}>+ Nuevo Socio</Button>
		{/if}
	</div>

	<!-- Filtros y Buscador -->
	<div class="flex flex-col sm:flex-row items-center gap-4 bg-zinc-900/80 border border-zinc-800 p-4 rounded-xl">
		<div class="w-full sm:flex-1">
			<input
				type="text"
				bind:value={filtroBusqueda}
				oninput={handleSearchInput}
				placeholder="Buscar por cédula, nombres, apellidos o email..."
				class="w-full bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500"
			/>
		</div>
		<div class="flex items-center gap-2 w-full sm:w-auto">
			<select
				bind:value={filtroActivo}
				onchange={loadClients}
				class="bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500 w-full sm:w-auto"
			>
				<option value="todos">Todos los estados</option>
				<option value="activos">Solo Activos</option>
				<option value="inactivos">Solo Inactivos</option>
			</select>
		</div>
	</div>

	<!-- Tabla de Socios -->
	{#if loading}
		<div class="flex justify-center items-center py-20 text-zinc-400">Cargando socios...</div>
	{:else if clientes.length === 0}
		<div class="bg-zinc-900/40 border border-zinc-800 rounded-xl p-12 text-center text-zinc-400">
			No se encontraron socios registrados con los filtros actuales.
		</div>
	{:else}
		<div class="bg-zinc-900/80 border border-zinc-800 rounded-xl overflow-hidden shadow-xl">
			<div class="overflow-x-auto">
				<table class="w-full text-left text-sm text-zinc-300">
					<thead class="bg-zinc-950/80 text-xs uppercase text-zinc-400 border-b border-zinc-800">
						<tr>
							<th class="px-4 py-3">Socio</th>
							<th class="px-4 py-3">Documento</th>
							<th class="px-4 py-3">Contacto</th>
							<th class="px-4 py-3">Habeas Data</th>
							<th class="px-4 py-3">Estado</th>
							<th class="px-4 py-3 text-right">Acciones</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-zinc-800/60">
						{#each clientes as c (c.id)}
							<tr class="hover:bg-zinc-800/40 transition-colors">
								<td class="px-4 py-3 flex items-center gap-3">
									<div class="w-10 h-10 rounded-full bg-zinc-800 border border-zinc-700 overflow-hidden flex items-center justify-center shrink-0">
										{#if c.foto_url}
											<img src={c.foto_url} alt={c.nombres} class="w-full h-full object-cover" />
										{:else}
											<span class="text-xs font-bold text-zinc-400">{c.nombres.charAt(0)}{c.apellidos.charAt(0)}</span>
										{/if}
									</div>
									<div>
										<p class="font-semibold text-zinc-100">{c.nombres} {c.apellidos}</p>
										<p class="text-xs text-zinc-400">{c.email}</p>
									</div>
								</td>
								<td class="px-4 py-3">
									<span class="text-xs font-medium text-zinc-300 bg-zinc-950 px-2 py-1 rounded border border-zinc-800">{c.tipo_documento}: {c.numero_documento}</span>
								</td>
								<td class="px-4 py-3">
									<p class="text-xs text-zinc-300">{c.telefono}</p>
								</td>
								<td class="px-4 py-3">
									<span class="text-xs text-emerald-400 bg-emerald-950/40 border border-emerald-800/50 px-2 py-0.5 rounded">Aceptado</span>
								</td>
								<td class="px-4 py-3">
									<Badge variant={c.activo ? 'success' : 'neutral'}>
										{c.activo ? 'Activo' : 'Inactivo'}
									</Badge>
								</td>
								<td class="px-4 py-3 text-right space-x-2">
									<Button size="sm" variant="secondary" onclick={() => openDetail(c)}>Ficha</Button>
									{#if session.rol === 'ADMIN' || session.rol === 'RECEPCION'}
										<Button size="sm" variant="secondary" onclick={() => openPhotoModal(c)}>Foto</Button>
										<Button size="sm" variant="secondary" onclick={() => openEditClient(c)}>Editar</Button>
										<Button size="sm" variant={c.activo ? 'danger' : 'secondary'} onclick={() => handleToggleStatus(c)}>
											{c.activo ? 'Desactivar' : 'Activar'}
										</Button>
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	{/if}

	<!-- Modal Registrar / Editar Socio -->
	<Modal isOpen={isClientModalOpen} title={editingClient ? 'Editar Socio' : 'Registrar Nuevo Socio (Ley 1581)'} onClose={() => (isClientModalOpen = false)}>
		<form onsubmit={handleSaveClient} class="space-y-4">
			<div class="grid grid-cols-2 gap-4">
				<div class="space-y-1.5">
					<label for="tipo-doc" class="text-xs font-medium text-zinc-300">Tipo de Documento</label>
					<select id="tipo-doc" bind:value={tipoDoc} class="w-full bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500">
						<option value="CC">Cédula de Ciudadanía (CC)</option>
						<option value="TI">Tarjeta de Identidad (TI)</option>
						<option value="CE">Cédula de Extranjería (CE)</option>
						<option value="PASAPORTE">Pasaporte</option>
						<option value="PPT">Permiso Protec. Temporal (PPT)</option>
					</select>
				</div>
				<Input label="Número de Documento" bind:value={numDoc} required />
			</div>

			<div class="grid grid-cols-2 gap-4">
				<Input label="Nombres" bind:value={nombres} required />
				<Input label="Apellidos" bind:value={apellidos} required />
			</div>

			<div class="grid grid-cols-2 gap-4">
				<Input label="Teléfono / Celular" bind:value={telefono} required />
				<Input label="Correo Electrónico" type="email" bind:value={email} required />
			</div>

			<Input label="Fecha de Nacimiento" type="date" bind:value={fechaNac} />

			<div class="bg-zinc-950 p-4 rounded-xl border border-zinc-800 space-y-3">
				<p class="text-xs text-zinc-400">
					De conformidad con la Ley 1581 de 2012 y el Decreto 1377 de 2013, se informa al titular que sus datos serán tratados para fines operativos, de seguridad y gestión del centro deportivo.
				</p>
				<div class="flex items-start gap-2.5">
					<input type="checkbox" id="habeas-data" bind:checked={habeasDataAceptado} class="mt-1 rounded bg-zinc-900 border-zinc-700 text-indigo-600 focus:ring-indigo-500" required />
					<label for="habeas-data" class="text-xs font-semibold text-zinc-200">
						Acepto expresamente la Política de Tratamiento de Datos Personales (Ley 1581 de 2012) *
					</label>
				</div>
			</div>

			<div class="flex justify-end gap-3 pt-4 border-t border-zinc-800">
				<Button type="button" variant="secondary" onclick={() => (isClientModalOpen = false)}>Cancelar</Button>
				<Button type="submit" disabled={!habeasDataAceptado}>Guardar Socio</Button>
			</div>
		</form>
	</Modal>

	<!-- Modal Subir Foto -->
	<Modal isOpen={isPhotoModalOpen} title="Actualizar Foto de Perfil" onClose={() => (isPhotoModalOpen = false)}>
		<form onsubmit={handleUploadPhoto} class="space-y-4">
			<div class="flex flex-col items-center justify-center gap-4">
				<div class="w-28 h-28 rounded-full bg-zinc-950 border-2 border-zinc-800 overflow-hidden flex items-center justify-center shadow-lg">
					{#if photoPreview}
						<img src={photoPreview} alt="Previsualización" class="w-full h-full object-cover" />
					{:else}
						<span class="text-xs text-zinc-500">Sin foto</span>
					{/if}
				</div>

				<input type="file" accept="image/png, image/jpeg, image/webp" onchange={handleFileChange} class="text-xs text-zinc-400 file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:text-xs file:font-semibold file:bg-indigo-600 file:text-white hover:file:bg-indigo-500 cursor-pointer" />
			</div>

			<div class="flex justify-end gap-3 pt-4 border-t border-zinc-800">
				<Button type="button" variant="secondary" onclick={() => (isPhotoModalOpen = false)}>Cancelar</Button>
				<Button type="submit" disabled={!photoFile}>Subir Foto</Button>
			</div>
		</form>
	</Modal>

	<!-- Modal Ficha de Socio -->
	<Modal isOpen={isDetailModalOpen} title="Ficha del Socio" onClose={() => (isDetailModalOpen = false)}>
		{#if viewingClient}
			<div class="space-y-4 text-sm text-zinc-300">
				<div class="flex items-center gap-4 bg-zinc-950 p-4 rounded-xl border border-zinc-800">
					<div class="w-16 h-16 rounded-full bg-zinc-900 border border-zinc-800 overflow-hidden flex items-center justify-center shrink-0">
						{#if viewingClient.foto_url}
							<img src={viewingClient.foto_url} alt={viewingClient.nombres} class="w-full h-full object-cover" />
						{:else}
							<span class="text-sm font-bold text-zinc-400">{viewingClient.nombres.charAt(0)}{viewingClient.apellidos.charAt(0)}</span>
						{/if}
					</div>
					<div>
						<h3 class="text-lg font-bold text-zinc-100">{viewingClient.nombres} {viewingClient.apellidos}</h3>
						<p class="text-xs text-indigo-400">{viewingClient.tipo_documento}: {viewingClient.numero_documento}</p>
					</div>
				</div>

				<div class="grid grid-cols-2 gap-3 bg-zinc-950/60 p-4 rounded-xl border border-zinc-800 text-xs">
					<div>
						<span class="text-zinc-500">Teléfono:</span>
						<p class="font-medium text-zinc-200">{viewingClient.telefono}</p>
					</div>
					<div>
						<span class="text-zinc-500">Email:</span>
						<p class="font-medium text-zinc-200">{viewingClient.email}</p>
					</div>
					<div>
						<span class="text-zinc-500">Habeas Data Aceptado En:</span>
						<p class="font-medium text-zinc-200">{new Date(viewingClient.habeas_data_aceptado_en).toLocaleString()}</p>
					</div>
					<div>
						<span class="text-zinc-500">Fecha de Registro:</span>
						<p class="font-medium text-zinc-200">{new Date(viewingClient.fecha_registro).toLocaleDateString()}</p>
					</div>
				</div>
			</div>
		{/if}
		<div class="flex justify-end pt-4 border-t border-zinc-800">
			<Button variant="secondary" onclick={() => (isDetailModalOpen = false)}>Cerrar</Button>
		</div>
	</Modal>
</div>
