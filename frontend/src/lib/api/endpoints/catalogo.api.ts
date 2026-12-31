import { client } from '#lib/api/client';

export interface DisciplinaDTO {
	id: number;
	nombre: string;
	descripcion?: string;
	horario_general?: string;
	activo: boolean;
}

export interface PlanDisciplinaItem {
	disciplina_id: number;
	detalle_frecuencia: string;
	disciplina_nombre?: string;
}

export interface PlanDTO {
	id: number;
	nombre: string;
	descripcion?: string;
	modalidad: 'PERIODO' | 'SESIONES' | 'PRUEBA';
	meses_duracion?: number | null;
	dias_duracion?: number | null;
	cantidad_sesiones?: number | null;
	precio_actual: number;
	aplica_inscripcion: boolean;
	visible_en_web: boolean;
	activo: boolean;
	disciplinas?: PlanDisciplinaItem[];
}

export interface PlanPriceHistoryDTO {
	id: number;
	plan_id: number;
	programado_por_usuario_id: number;
	precio_nuevo: number;
	fecha_aplicacion: string;
	aplicado: boolean;
	fecha_creacion: string;
}

export const catalogoApi = {
	listDisciplinas: async (soloActivas = false): Promise<DisciplinaDTO[]> => {
		const query = soloActivas ? '?solo_activas=true' : '';
		return await client<DisciplinaDTO[]>(`/disciplinas${query}`);
	},

	createDisciplina: async (req: Partial<DisciplinaDTO>): Promise<DisciplinaDTO> => {
		return await client<DisciplinaDTO>('/disciplinas', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	updateDisciplina: async (id: number, req: Partial<DisciplinaDTO>): Promise<void> => {
		await client(`/disciplinas/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(req)
		});
	},

	listPlanes: async (soloActivos = false): Promise<PlanDTO[]> => {
		const query = soloActivos ? '?solo_activos=true' : '';
		return await client<PlanDTO[]>(`/planes${query}`);
	},

	createPlan: async (req: Partial<PlanDTO>): Promise<PlanDTO> => {
		return await client<PlanDTO>('/planes', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	updatePlan: async (id: number, req: Partial<PlanDTO>): Promise<void> => {
		await client(`/planes/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(req)
		});
	},

	listPriceHistory: async (planId: number): Promise<PlanPriceHistoryDTO[]> => {
		return await client<PlanPriceHistoryDTO[]>(`/planes/${planId}/precios-programados`);
	},

	schedulePriceHike: async (planId: number, precioNuevo: number, fechaAplicacion: string): Promise<PlanPriceHistoryDTO> => {
		return await client<PlanPriceHistoryDTO>(`/planes/${planId}/precios-programados`, {
			method: 'POST',
			body: JSON.stringify({
				precio_nuevo: precioNuevo,
				fecha_aplicacion: fechaAplicacion
			})
		});
	}
};
