<script lang="ts">
	import { onMount } from 'svelte';
	import { catalogoApi, type DisciplinaDTO, type PlanDTO, type PlanPriceHistoryDTO } from '#lib/api/endpoints/catalogo.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import { formatCOP } from '#lib/utils/formatters';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let activeTab = $state<'disciplinas' | 'planes'>('disciplinas');

	let disciplinas = $state<DisciplinaDTO[]>([]);
	let planes = $state<PlanDTO[]>([]);
	let loading = $state(true);

	// Disciplinas Modal State
	let isDisciplinaModalOpen = $state(false);
	let editingDisciplina = $state<DisciplinaDTO | null>(null);
	let discNombre = $state('');
	let discDesc = $state('');
	let discHorario = $state('');
	let discActivo = $state(true);

	// Planes Modal State
	let isPlanModalOpen = $state(false);
	let editingPlan = $state<PlanDTO | null>(null);
	let planNombre = $state('');
	let planDesc = $state('');
	let planModalidad = $state<'PERIODO' | 'SESIONES' | 'PRUEBA'>('PERIODO');
	let planMeses = $state<number | undefined>(1);
	let planDias = $state<number | undefined>(undefined);
	let planSesiones = $state<number | undefined>(undefined);
	let planPrecio = $state<number>(0);
	let planAplicaInscripcion = $state(true);
	let planVisibleWeb = $state(true);
	let planActivo = $state(true);
	let planDisciplinasSelected = $state<{ disciplina_id: number; detalle_frecuencia: string }[]>([]);

	// Alzas Programadas Modal State
	let isAlzaModalOpen = $state(false);
	let selectedPlanForAlza = $state<PlanDTO | null>(null);
	let priceHistory = $state<PlanPriceHistoryDTO[]>([]);
	let nuevoPrecioAlza = $state<number>(0);
	let fechaAplicacionAlza = $state('');

	async function loadData() {
		loading = true;
		try {
			const [dRes, pRes] = await Promise.all([
				catalogoApi.listDisciplinas(),
				catalogoApi.listPlanes()
			]);
			disciplinas = dRes;
			planes = pRes;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar catálogo');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadData();
	});

	// Disciplina Actions
	function openCreateDisciplina() {
		editingDisciplina = null;
		discNombre = '';
		discDesc = '';
		discHorario = '';
		discActivo = true;
		isDisciplinaModalOpen = true;
	}

	function openEditDisciplina(d: DisciplinaDTO) {
		editingDisciplina = d;
		discNombre = d.nombre;
		discDesc = d.descripcion ?? '';
		discHorario = d.horario_general ?? '';
		discActivo = d.activo;
		isDisciplinaModalOpen = true;
	}

	async function handleSaveDisciplina(e: Event) {
		e.preventDefault();
		try {
			if (editingDisciplina) {
				await catalogoApi.updateDisciplina(editingDisciplina.id, {
					nombre: discNombre,
					descripcion: discDesc,
					horario_general: discHorario,
					activo: discActivo
				});
				toastState.success('Disciplina actualizada');
			} else {
				await catalogoApi.createDisciplina({
					nombre: discNombre,
					descripcion: discDesc,
					horario_general: discHorario,
					activo: discActivo
				});
				toastState.success('Disciplina creada');
			}
			isDisciplinaModalOpen = false;
			await loadData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al guardar disciplina');
		}
	}

	// Plan Actions
	function openCreatePlan() {
		editingPlan = null;
		planNombre = '';
		planDesc = '';
		planModalidad = 'PERIODO';
		planMeses = 1;
		planDias = undefined;
		planSesiones = undefined;
		planPrecio = 0;
		planAplicaInscripcion = true;
		planVisibleWeb = true;
		planActivo = true;
		planDisciplinasSelected = [];
		isPlanModalOpen = true;
	}

	function openEditPlan(p: PlanDTO) {
		editingPlan = p;
		planNombre = p.nombre;
		planDesc = p.descripcion ?? '';
		planModalidad = p.modalidad;
		planMeses = p.meses_duracion ?? undefined;
		planDias = p.dias_duracion ?? undefined;
		planSesiones = p.cantidad_sesiones ?? undefined;
		planPrecio = p.precio_actual;
		planAplicaInscripcion = p.aplica_inscripcion;
		planVisibleWeb = p.visible_en_web;
		planActivo = p.activo;
		planDisciplinasSelected = p.disciplinas ? p.disciplinas.map(d => ({ disciplina_id: d.disciplina_id, detalle_frecuencia: d.detalle_frecuencia })) : [];
		isPlanModalOpen = true;
	}

	function addDisciplinaToPlan() {
		if (disciplinas.length === 0) return;
		planDisciplinasSelected = [...planDisciplinasSelected, { disciplina_id: disciplinas[0].id, detalle_frecuencia: 'Ilimitado' }];
	}

	function removeDisciplinaFromPlan(index: number) {
		planDisciplinasSelected = planDisciplinasSelected.filter((_, i) => i !== index);
	}

	async function handleSavePlan(e: Event) {
		e.preventDefault();
		try {
			const payload = {
				nombre: planNombre,
				descripcion: planDesc,
				modalidad: planModalidad,
				meses_duracion: planModalidad === 'PERIODO' ? Number(planMeses) : null,
				dias_duracion: planModalidad === 'PRUEBA' ? Number(planDias) : null,
				cantidad_sesiones: planModalidad === 'SESIONES' ? Number(planSesiones) : null,
				precio_actual: Number(planPrecio),
				aplica_inscripcion: planModalidad === 'PRUEBA' ? false : planAplicaInscripcion,
				visible_en_web: planVisibleWeb,
				activo: planActivo,
				disciplinas: planDisciplinasSelected
			};

			if (editingPlan) {
				await catalogoApi.updatePlan(editingPlan.id, payload);
				toastState.success('Plan actualizado');
			} else {
				await catalogoApi.createPlan(payload);
				toastState.success('Plan creado');
			}
			isPlanModalOpen = false;
			await loadData();
		} catch (err: any) {
			toastState.error(err.message || 'Error al guardar plan');
		}
	}

	// Alzas Programadas Actions
	async function openAlzaModal(p: PlanDTO) {
		selectedPlanForAlza = p;
		nuevoPrecioAlza = p.precio_actual;
		fechaAplicacionAlza = '';
		try {
			priceHistory = await catalogoApi.listPriceHistory(p.id);
		} catch (err: any) {
			priceHistory = [];
		}
		isAlzaModalOpen = true;
	}

	async function handleScheduleAlza(e: Event) {
		e.preventDefault();
		if (!selectedPlanForAlza) return;
		try {
			await catalogoApi.schedulePriceHike(selectedPlanForAlza.id, Number(nuevoPrecioAlza), fechaAplicacionAlza);
			toastState.success('Alza de precio programada correctamente');
			priceHistory = await catalogoApi.listPriceHistory(selectedPlanForAlza.id);
		} catch (err: any) {
			toastState.error(err.message || 'Error al programar alza');
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-zinc-100 tracking-tight">Catálogo de Servicios y Planes</h1>
			<p class="text-sm text-zinc-400">Administra disciplinas, planes simples o combos y alzas de tarifas futuras.</p>
		</div>

		<div class="flex items-center gap-2 bg-zinc-900 border border-zinc-800 p-1 rounded-xl">
			<button
				onclick={() => (activeTab = 'disciplinas')}
				class="px-4 py-2 rounded-lg text-sm font-medium transition-colors {activeTab === 'disciplinas' ? 'bg-indigo-600 text-white' : 'text-zinc-400 hover:text-zinc-100'}"
			>
				Disciplinas ({disciplinas.length})
			</button>
			<button
				onclick={() => (activeTab = 'planes')}
				class="px-4 py-2 rounded-lg text-sm font-medium transition-colors {activeTab === 'planes' ? 'bg-indigo-600 text-white' : 'text-zinc-400 hover:text-zinc-100'}"
			>
				Planes y Combos ({planes.length})
			</button>
		</div>
	</div>

	{#if loading}
		<div class="flex justify-center items-center py-20 text-zinc-400">Cargando catálogo...</div>
	{:else}
		{#if activeTab === 'disciplinas'}
			<div class="space-y-4">
				<div class="flex justify-between items-center">
					<h2 class="text-lg font-semibold text-zinc-200">Disciplinas Activas</h2>
					{#if session.rol === 'ADMIN'}
						<Button onclick={openCreateDisciplina}>+ Nueva Disciplina</Button>
					{/if}
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each disciplinas as d (d.id)}
						<div class="bg-zinc-900/80 border border-zinc-800 rounded-xl p-5 space-y-3 flex flex-col justify-between">
							<div class="space-y-2">
								<div class="flex items-start justify-between gap-2">
									<h3 class="text-base font-semibold text-zinc-100">{d.nombre}</h3>
									<Badge variant={d.activo ? 'success' : 'neutral'}>
										{d.activo ? 'Activa' : 'Inactiva'}
									</Badge>
								</div>
								{#if d.descripcion}
									<p class="text-sm text-zinc-400">{d.descripcion}</p>
								{/if}
								{#if d.horario_general}
									<p class="text-xs text-indigo-400 font-medium">🕒 {d.horario_general}</p>
								{/if}
							</div>

							{#if session.rol === 'ADMIN'}
								<div class="pt-3 border-t border-zinc-800 flex justify-end">
									<Button size="sm" variant="secondary" onclick={() => openEditDisciplina(d)}>Editar</Button>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			</div>
		{:else}
			<div class="space-y-4">
				<div class="flex justify-between items-center">
					<h2 class="text-lg font-semibold text-zinc-200">Planes y Combos Multidisciplina</h2>
					{#if session.rol === 'ADMIN'}
						<Button onclick={openCreatePlan}>+ Nuevo Plan</Button>
					{/if}
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each planes as p (p.id)}
						<div class="bg-zinc-900/80 border border-zinc-800 rounded-xl p-5 space-y-4 flex flex-col justify-between">
							<div class="space-y-2">
								<div class="flex items-start justify-between gap-2">
									<h3 class="text-lg font-bold text-zinc-100">{p.nombre}</h3>
									<div class="flex gap-1">
										{#if p.visible_en_web}
											<Badge variant="success">Web</Badge>
										{/if}
										<Badge variant={p.activo ? 'success' : 'neutral'}>
											{p.activo ? 'Activo' : 'Inactivo'}
										</Badge>
									</div>
								</div>

								<div class="flex items-baseline gap-2">
									<span class="text-2xl font-extrabold text-indigo-400">{formatCOP(p.precio_actual)}</span>
									<span class="text-xs text-zinc-400 uppercase tracking-wider bg-zinc-800 px-2 py-0.5 rounded">{p.modalidad}</span>
								</div>

								{#if p.descripcion}
									<p class="text-sm text-zinc-400">{p.descripcion}</p>
								{/if}

								<div class="text-xs text-zinc-400 space-y-1 bg-zinc-950/50 p-3 rounded-lg border border-zinc-800/60">
									{#if p.modalidad === 'PERIODO'}
										<p>Duración: <strong class="text-zinc-200">{p.meses_duracion} mes(es)</strong></p>
									{:else if p.modalidad === 'SESIONES'}
										<p>Sesiones: <strong class="text-zinc-200">{p.cantidad_sesiones} sesiones</strong></p>
									{:else if p.modalidad === 'PRUEBA'}
										<p>Pase de Prueba: <strong class="text-zinc-200">{p.dias_duracion} días (Gratis)</strong></p>
									{/if}
									<p>Inscripción: <strong class="text-zinc-200">{p.aplica_inscripcion ? 'Aplica' : 'No aplica'}</strong></p>
								</div>

								{#if p.disciplinas && p.disciplinas.length > 0}
									<div class="space-y-1.5 pt-2">
										<p class="text-xs font-semibold text-zinc-400 uppercase tracking-wider">Disciplinas asociadas:</p>
										<div class="flex flex-wrap gap-1.5">
											{#each p.disciplinas as disc}
												<span class="text-xs bg-indigo-950/50 border border-indigo-800/50 text-indigo-300 px-2.5 py-1 rounded-md">
													{disc.disciplina_nombre ?? 'Disciplina'} ({disc.detalle_frecuencia})
												</span>
											{/each}
										</div>
									</div>
								{/if}
							</div>

							{#if session.rol === 'ADMIN'}
								<div class="pt-3 border-t border-zinc-800 flex justify-end gap-2">
									<Button size="sm" variant="secondary" onclick={() => openAlzaModal(p)}>Alzas Futuras</Button>
									<Button size="sm" variant="secondary" onclick={() => openEditPlan(p)}>Editar</Button>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			</div>
		{/if}
	{/if}

	<!-- Modal Disciplina -->
	<Modal isOpen={isDisciplinaModalOpen} title={editingDisciplina ? 'Editar Disciplina' : 'Nueva Disciplina'} onClose={() => (isDisciplinaModalOpen = false)}>
		<form onsubmit={handleSaveDisciplina} class="space-y-4">
			<Input label="Nombre de Disciplina" bind:value={discNombre} required />
			<div class="space-y-1.5">
				<label for="disc-desc" class="text-xs font-medium text-zinc-300">Descripción</label>
				<textarea id="disc-desc" bind:value={discDesc} rows="3" class="w-full bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500"></textarea>
			</div>
			<Input label="Horario General (ej. Lun-Vie 6am)" bind:value={discHorario} />
			<div class="flex items-center gap-2">
				<input type="checkbox" id="disc-activo" bind:checked={discActivo} class="rounded bg-zinc-950 border-zinc-800 text-indigo-600 focus:ring-indigo-500" />
				<label for="disc-activo" class="text-sm text-zinc-300">Disciplina Activa</label>
			</div>

			<div class="flex justify-end gap-3 pt-4 border-t border-zinc-800">
				<Button type="button" variant="secondary" onclick={() => (isDisciplinaModalOpen = false)}>Cancelar</Button>
				<Button type="submit">Guardar</Button>
			</div>
		</form>
	</Modal>

	<!-- Modal Plan -->
	<Modal isOpen={isPlanModalOpen} title={editingPlan ? 'Editar Plan o Combo' : 'Nuevo Plan o Combo'} onClose={() => (isPlanModalOpen = false)}>
		<form onsubmit={handleSavePlan} class="space-y-4">
			<Input label="Nombre del Plan" bind:value={planNombre} required />
			<div class="space-y-1.5">
				<label for="plan-desc" class="text-xs font-medium text-zinc-300">Descripción</label>
				<textarea id="plan-desc" bind:value={planDesc} rows="2" class="w-full bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500"></textarea>
			</div>

			<div class="grid grid-cols-2 gap-4">
				<div class="space-y-1.5">
					<label for="plan-mod" class="text-xs font-medium text-zinc-300">Modalidad</label>
					<select id="plan-mod" bind:value={planModalidad} class="w-full bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500">
						<option value="PERIODO">PERIODO (Mensualidad)</option>
						<option value="SESIONES">SESIONES (Bono)</option>
						<option value="PRUEBA">PRUEBA (Gratuita)</option>
					</select>
				</div>
				<Input label="Precio Actual (COP)" type="number" bind:value={planPrecio} required min="0" />
			</div>

			{#if planModalidad === 'PERIODO'}
				<Input label="Meses de Duración" type="number" bind:value={planMeses} required min="1" />
			{:else if planModalidad === 'SESIONES'}
				<Input label="Cantidad de Sesiones" type="number" bind:value={planSesiones} required min="1" />
			{:else if planModalidad === 'PRUEBA'}
				<Input label="Días de Duración" type="number" bind:value={planDias} required min="1" />
			{/if}

			<div class="flex flex-col gap-2 pt-2 border-t border-zinc-800">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-zinc-300 uppercase tracking-wider">Disciplinas Asociadas (Combos)</span>
					<Button type="button" size="sm" variant="secondary" onclick={addDisciplinaToPlan}>+ Agregar Disciplina</Button>
				</div>

				{#each planDisciplinasSelected as pd, index}
					<div class="flex items-center gap-2 bg-zinc-950 p-3 rounded-lg border border-zinc-800">
						<select bind:value={pd.disciplina_id} class="flex-1 bg-zinc-900 border border-zinc-800 rounded-lg px-2 py-1.5 text-xs text-zinc-100">
							{#each disciplinas as d}
								<option value={d.id}>{d.nombre}</option>
							{/each}
						</select>
						<input type="text" bind:value={pd.detalle_frecuencia} placeholder="Frecuencia (ej. 3 veces/sem)" class="flex-1 bg-zinc-900 border border-zinc-800 rounded-lg px-2 py-1.5 text-xs text-zinc-100" />
						<button type="button" onclick={() => removeDisciplinaFromPlan(index)} class="text-red-400 hover:text-red-300 text-xs px-2 py-1">✕</button>
					</div>
				{/each}
			</div>

			<div class="space-y-2 pt-2 border-t border-zinc-800">
				{#if planModalidad !== 'PRUEBA'}
					<div class="flex items-center gap-2">
						<input type="checkbox" id="plan-insc" bind:checked={planAplicaInscripcion} class="rounded bg-zinc-950 border-zinc-800 text-indigo-600 focus:ring-indigo-500" />
						<label for="plan-insc" class="text-sm text-zinc-300">Aplica cargo de inscripción inicial</label>
					</div>
				{/if}
				<div class="flex items-center gap-2">
					<input type="checkbox" id="plan-web" bind:checked={planVisibleWeb} class="rounded bg-zinc-950 border-zinc-800 text-indigo-600 focus:ring-indigo-500" />
					<label for="plan-web" class="text-sm text-zinc-300">Visible en Landing Pública (Web)</label>
				</div>
				<div class="flex items-center gap-2">
					<input type="checkbox" id="plan-act" bind:checked={planActivo} class="rounded bg-zinc-950 border-zinc-800 text-indigo-600 focus:ring-indigo-500" />
					<label for="plan-act" class="text-sm text-zinc-300">Plan Activo</label>
				</div>
			</div>

			<div class="flex justify-end gap-3 pt-4 border-t border-zinc-800">
				<Button type="button" variant="secondary" onclick={() => (isPlanModalOpen = false)}>Cancelar</Button>
				<Button type="submit">Guardar Plan</Button>
			</div>
		</form>
	</Modal>

	<!-- Modal Alzas Programadas -->
	<Modal isOpen={isAlzaModalOpen} title="Alzas de Precio Programadas" onClose={() => (isAlzaModalOpen = false)}>
		<div class="space-y-6">
			{#if selectedPlanForAlza}
				<div class="bg-zinc-950 p-4 rounded-xl border border-zinc-800 space-y-1">
					<p class="text-sm text-zinc-400">Plan seleccionado:</p>
					<h3 class="text-base font-bold text-zinc-100">{selectedPlanForAlza.nombre}</h3>
					<p class="text-xs text-indigo-400">Precio actual: {formatCOP(selectedPlanForAlza.precio_actual)}</p>
				</div>

				<form onsubmit={handleScheduleAlza} class="space-y-4 bg-zinc-950/60 p-4 rounded-xl border border-zinc-800">
					<h4 class="text-sm font-semibold text-zinc-200">Programar Nueva Alza</h4>
					<Input label="Nuevo Precio (COP)" type="number" bind:value={nuevoPrecioAlza} required min="0" />
					<Input label="Fecha de Aplicación (A futuro)" type="date" bind:value={fechaAplicacionAlza} required />
					<Button type="submit" class="w-full">Programar Alza Futura</Button>
				</form>

				<div class="space-y-3">
					<h4 class="text-sm font-semibold text-zinc-200">Historial de Tarifas Programadas</h4>
					{#if priceHistory.length === 0}
						<p class="text-xs text-zinc-500 italic">No hay alzas programadas para este plan.</p>
					{:else}
						<div class="space-y-2 max-h-48 overflow-y-auto">
							{#each priceHistory as hist}
								<div class="bg-zinc-950 p-3 rounded-lg border border-zinc-800 flex items-center justify-between text-xs">
									<div>
										<p class="text-zinc-200 font-semibold">{formatCOP(hist.precio_nuevo)}</p>
										<p class="text-zinc-400">Aplica desde: {hist.fecha_aplicacion}</p>
									</div>
									<Badge variant={hist.aplicado ? 'success' : 'neutral'}>
										{hist.aplicado ? 'Aplicado' : 'Pendiente'}
									</Badge>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			{/if}

			<div class="flex justify-end pt-2 border-t border-zinc-800">
				<Button variant="secondary" onclick={() => (isAlzaModalOpen = false)}>Cerrar</Button>
			</div>
		</div>
	</Modal>
</div>
