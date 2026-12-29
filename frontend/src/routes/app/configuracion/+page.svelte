<script lang="ts">
	import { onMount } from 'svelte';
	import {
		configuracionApi,
		type NegocioDTO,
		type ParametroDTO
	} from '#lib/api/endpoints/configuracion.api';
	import { session } from '#lib/state/session.svelte';
	import { gymConfig } from '#lib/state/gymConfig.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';

	let activeTab = $state<'negocio' | 'parametros'>('negocio');

	let originalNegocio = $state<NegocioDTO | null>(null);

	let nombreComercial = $state('');
	let nit = $state('');
	let direccion = $state('');
	let telefono = $state('');
	let emailContacto = $state('');
	let textoHabeasData = $state('');
	let textoPieRecibo = $state('');
	let logoUrl = $state<string | undefined>('');

	let parametros = $state<ParametroDTO[]>([]);

	let anioVigencia = $state(2026);
	let smmlv = $state(1423500);
	let auxilioTransporte = $state(162000);
	let horasMaxSemanales = $state(48);
	let porcentajeSaludEmpleado = $state(4.0);
	let porcentajePensionEmpleado = $state(4.0);
	let porcentajeSaludEmpleador = $state(8.5);
	let porcentajePensionEmpleador = $state(12.0);
	let diasAlertaPorVencer = $state(5);
	let prefijoRecibos = $state('REC-');
	let valorInscripcionDefault = $state(50000);
	let parametroActivo = $state(true);

	async function loadConfig() {
		try {
			const [negocioRes, paramRes] = await Promise.all([
				configuracionApi.getNegocio(),
				configuracionApi.listParametros()
			]);
			originalNegocio = negocioRes;

			nombreComercial = negocioRes.nombre_comercial;
			nit = negocioRes.nit;
			direccion = negocioRes.direccion;
			telefono = negocioRes.telefono;
			emailContacto = negocioRes.email_contacto;
			textoHabeasData = negocioRes.texto_habeas_data;
			textoPieRecibo = negocioRes.texto_pie_recibo ?? '';
			logoUrl = negocioRes.logo_url;

			parametros = paramRes;
		} catch (err: any) {
			toastState.error(err.message || 'Error al cargar configuración');
		}
	}

	onMount(() => {
		if (session.rol === 'ADMIN') {
			loadConfig();
		}
	});

	function handleUndo() {
		if (!originalNegocio) return;
		nombreComercial = originalNegocio.nombre_comercial;
		nit = originalNegocio.nit;
		direccion = originalNegocio.direccion;
		telefono = originalNegocio.telefono;
		emailContacto = originalNegocio.email_contacto;
		textoHabeasData = originalNegocio.texto_habeas_data;
		textoPieRecibo = originalNegocio.texto_pie_recibo ?? '';
		logoUrl = originalNegocio.logo_url;
		toastState.info('Cambios deshechos');
	}

	async function handleSaveNegocio(e: Event) {
		e.preventDefault();
		try {
			await configuracionApi.updateNegocio({
				nombre_comercial: nombreComercial,
				nit,
				direccion,
				telefono,
				email_contacto: emailContacto,
				texto_habeas_data: textoHabeasData,
				texto_pie_recibo: textoPieRecibo
			});
			toastState.success('Identidad del negocio actualizada');
			await loadConfig();
			await gymConfig.hydrate();
		} catch (err: any) {
			toastState.error(err.message || 'Error al actualizar negocio');
		}
	}

	async function handleLogoChange(e: Event) {
		const target = e.target as HTMLInputElement;
		if (!target.files || target.files.length === 0) return;
		const file = target.files[0];

		try {
			const res = await configuracionApi.uploadLogo(file);
			logoUrl = res.logo_url;
			toastState.success('Logo actualizado correctamente');
			await loadConfig();
			await gymConfig.hydrate();
		} catch (err: any) {
			toastState.error(err.message || 'Error al subir logo');
		}
	}

	async function handleSaveParametro(e: Event) {
		e.preventDefault();
		try {
			await configuracionApi.upsertParametro({
				anio_vigencia: Number(anioVigencia),
				smmlv: Number(smmlv),
				auxilio_transporte: Number(auxilioTransporte),
				horas_max_semanales: Number(horasMaxSemanales),
				porcentaje_salud_empleado: Number(porcentajeSaludEmpleado),
				porcentaje_pension_empleado: Number(porcentajePensionEmpleado),
				porcentaje_salud_empleador: Number(porcentajeSaludEmpleador),
				porcentaje_pension_empleador: Number(porcentajePensionEmpleador),
				dias_alerta_por_vencer: Number(diasAlertaPorVencer),
				prefijo_recibos: prefijoRecibos,
				valor_inscripcion_default: Number(valorInscripcionDefault),
				activo: parametroActivo
			});
			toastState.success('Parámetros guardados exitosamente');
			loadConfig();
		} catch (err: any) {
			toastState.error(err.message || 'Error al guardar parámetros');
		}
	}
</script>

<div class="flex flex-col gap-6">
	<div>
		<h1 class="text-3xl font-bold text-white">Configuración Maestra</h1>
		<p class="text-sm text-zinc-400">Identidad del gimnasio y parámetros anuales de ley y operación</p>
	</div>

	{#if session.rol !== 'ADMIN'}
		<div class="p-6 bg-red-950/30 border border-red-900/50 rounded-2xl text-red-400">
			Acceso denegado. Solo el rol Administrador puede acceder a la configuración maestra.
		</div>
	{:else}
		<!-- Tabs -->
		<div class="flex border-b border-zinc-800 gap-6">
			<button
				onclick={() => (activeTab = 'negocio')}
				class="pb-3 text-sm font-medium border-b-2 transition-colors cursor-pointer {activeTab ===
				'negocio'
					? 'border-indigo-500 text-white'
					: 'border-transparent text-zinc-400 hover:text-white'}"
			>
				1. Identidad del Negocio
			</button>
			<button
				onclick={() => (activeTab = 'parametros')}
				class="pb-3 text-sm font-medium border-b-2 transition-colors cursor-pointer {activeTab ===
				'parametros'
					? 'border-indigo-500 text-white'
					: 'border-transparent text-zinc-400 hover:text-white'}"
			>
				2. Parámetros Anuales / Operación
			</button>
		</div>

		{#if activeTab === 'negocio'}
			<div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
				<form
					onsubmit={handleSaveNegocio}
					class="lg:col-span-2 flex flex-col gap-4 bg-zinc-900 border border-zinc-800 p-6 rounded-2xl"
				>
					<h3 class="text-lg font-semibold text-white mb-2">Datos Generales</h3>
					<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
						<Input label="Nombre Comercial" bind:value={nombreComercial} required />
						<Input label="NIT" bind:value={nit} required />
					</div>
					<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
						<Input label="Teléfono" bind:value={telefono} required />
						<Input type="email" label="Correo Electrónico" bind:value={emailContacto} required />
					</div>
					<Input label="Dirección Física" bind:value={direccion} required />
					<div class="flex flex-col gap-1.5">
						<label for="habeas-data" class="text-xs font-medium text-zinc-300"
							>Texto Habeas Data (Ley 1581)</label
						>
						<textarea
							id="habeas-data"
							bind:value={textoHabeasData}
							rows="3"
							class="w-full px-3 py-2 text-sm bg-zinc-950 border border-zinc-700 rounded-lg text-zinc-100 focus:outline-none focus:ring-2 focus:ring-indigo-500"
							required
						></textarea>
					</div>
					<div class="flex flex-col gap-1.5">
						<label for="pie-recibo" class="text-xs font-medium text-zinc-300"
							>Texto Pie de Recibo</label
						>
						<textarea
							id="pie-recibo"
							bind:value={textoPieRecibo}
							rows="2"
							class="w-full px-3 py-2 text-sm bg-zinc-950 border border-zinc-700 rounded-lg text-zinc-100 focus:outline-none focus:ring-2 focus:ring-indigo-500"
						></textarea>
					</div>
					<div class="flex justify-end gap-3 mt-4">
						<Button type="button" onclick={handleUndo} variant="outline">Deshacer Cambios</Button>
						<Button type="submit" variant="primary">Guardar Cambios</Button>
					</div>
				</form>

				<div
					class="flex flex-col gap-4 bg-zinc-900 border border-zinc-800 p-6 rounded-2xl items-center text-center"
				>
					<h3 class="text-lg font-semibold text-white">Logo Institucional</h3>
					<div
						class="w-32 h-32 bg-zinc-950 border border-zinc-800 rounded-2xl flex items-center justify-center overflow-hidden p-2"
					>
						{#if logoUrl}
							<img src={logoUrl} alt="Logo" class="max-h-full max-w-full object-contain" />
						{:else}
							<span class="text-xs text-zinc-500">Sin logo</span>
						{/if}
					</div>
					<p class="text-xs text-zinc-400">Sube una imagen PNG, JPG o WEBP (Máx. 2 MB)</p>
					<label
						class="cursor-pointer bg-zinc-800 hover:bg-zinc-700 text-zinc-200 text-sm font-medium px-4 py-2 rounded-lg transition-colors"
					>
						Seleccionar Archivo
						<input
							type="file"
							accept="image/png, image/jpeg, image/webp"
							onchange={handleLogoChange}
							class="hidden"
						/>
					</label>
				</div>
			</div>
		{:else}
			<div class="flex flex-col gap-8">
				<!-- Formulario nuevo parámetro -->
				<form
					onsubmit={handleSaveParametro}
					class="bg-zinc-900 border border-zinc-800 p-6 rounded-2xl flex flex-col gap-4"
				>
					<h3 class="text-lg font-semibold text-white">Gestionar / Crear Parámetros Anuales</h3>
					<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
						<Input type="number" label="Año Vigencia" bind:value={anioVigencia} required />
						<Input type="number" label="SMMLV (COP)" bind:value={smmlv} required />
						<Input type="number" label="Auxilio Transporte (COP)" bind:value={auxilioTransporte} required />
					</div>
					<div class="grid grid-cols-1 md:grid-cols-4 gap-4">
						<Input type="number" label="Horas Máx Semanales" bind:value={horasMaxSemanales} required />
						<Input
							type="number"
							step="0.01"
							label="% Salud Empleado"
							bind:value={porcentajeSaludEmpleado}
							required
						/>
						<Input
							type="number"
							step="0.01"
							label="% Pensión Empleado"
							bind:value={porcentajePensionEmpleado}
							required
						/>
						<Input
							type="number"
							step="0.01"
							label="% Salud Empleador"
							bind:value={porcentajeSaludEmpleador}
							required
						/>
					</div>
					<div class="grid grid-cols-1 md:grid-cols-4 gap-4">
						<Input
							type="number"
							step="0.01"
							label="% Pensión Empleador"
							bind:value={porcentajePensionEmpleador}
							required
						/>
						<Input type="number" label="Días Alerta Vencimiento" bind:value={diasAlertaPorVencer} required />
						<Input label="Prefijo Recibos" bind:value={prefijoRecibos} required />
						<Input
							type="number"
							label="Inscripción Default (COP)"
							bind:value={valorInscripcionDefault}
							required
						/>
					</div>
					<div class="flex items-center gap-2 mt-2">
						<input
							type="checkbox"
							id="param-activo"
							bind:checked={parametroActivo}
							class="rounded border-zinc-700 bg-zinc-950 text-indigo-600 focus:ring-indigo-500"
						/>
						<label for="param-activo" class="text-sm font-medium text-zinc-300"
							>Establecer como Vigente Activo</label
						>
					</div>
					<div class="flex justify-end mt-4">
						<Button type="submit" variant="primary">Guardar Parámetros</Button>
					</div>
				</form>

				<!-- Tabla Historial -->
				<div class="w-full overflow-x-auto rounded-xl border border-zinc-800 bg-zinc-900">
					<table class="w-full text-left text-sm text-zinc-300">
						<thead class="bg-zinc-950 text-xs uppercase text-zinc-400 border-b border-zinc-800">
							<tr>
								<th class="px-6 py-3">Año</th>
								<th class="px-6 py-3">SMMLV</th>
								<th class="px-6 py-3">Aux. Transporte</th>
								<th class="px-6 py-3">Inscripción Default</th>
								<th class="px-6 py-3">Prefijo</th>
								<th class="px-6 py-3">Estado</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-zinc-800">
							{#each parametros as p}
								<tr class="hover:bg-zinc-800/50 transition-colors">
									<td class="px-6 py-4 font-bold text-white">{p.anio_vigencia}</td>
									<td class="px-6 py-4 font-mono">$ {p.smmlv.toLocaleString('es-CO')}</td>
									<td class="px-6 py-4 font-mono">$ {p.auxilio_transporte.toLocaleString('es-CO')}</td>
									<td class="px-6 py-4 font-mono"
										>$ {p.valor_inscripcion_default.toLocaleString('es-CO')}</td
									>
									<td class="px-6 py-4 font-mono">{p.prefijo_recibos}</td>
									<td class="px-6 py-4">
										<Badge variant={p.activo ? 'success' : 'neutral'}>
											{p.activo ? 'Vigente' : 'Histórico'}
										</Badge>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</div>
		{/if}
	{/if}
</div>
