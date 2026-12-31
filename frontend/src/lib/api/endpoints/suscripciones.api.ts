import { client } from '#lib/api/client';

export interface SuscripcionDTO {
	id: number;
	cliente_id: number;
	plan_id: number;
	registrado_por_usuario_id: number;
	precio_acordado: number;
	monto_inscripcion: number;
	dia_corte: number;
	fecha_inicio: string;
	fecha_fin?: string;
	sesiones_totales?: number;
	sesiones_restantes?: number;
	es_reingreso: boolean;
	estado: 'PENDIENTE_PAGO' | 'ACTIVA' | 'POR_VENCER' | 'VENCIDA' | 'PAUSADA' | 'CANCELADA';
	fecha_creacion: string;
	cliente_nombres?: string;
	cliente_apellidos?: string;
	cliente_documento?: string;
	plan_nombre?: string;
	plan_modalidad?: string;
}

export const suscripcionesApi = {
	listSuscripciones: async (estado?: string, clienteId?: number): Promise<SuscripcionDTO[]> => {
		const params = new URLSearchParams();
		if (estado && estado !== 'TODAS') params.set('estado', estado);
		if (clienteId) params.set('cliente_id', String(clienteId));
		const query = params.toString() ? `?${params.toString()}` : '';
		return await client<SuscripcionDTO[]>(`/suscripciones${query}`);
	},

	getSuscripcionByID: async (id: number): Promise<SuscripcionDTO> => {
		return await client<SuscripcionDTO>(`/suscripciones/${id}`);
	},

	createSuscripcion: async (req: { cliente_id: number; plan_id: number; monto_inscripcion?: number; fecha_inicio: string }): Promise<SuscripcionDTO> => {
		return await client<SuscripcionDTO>('/suscripciones', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	renovarSuscripcion: async (id: number, planId?: number): Promise<SuscripcionDTO> => {
		return await client<SuscripcionDTO>(`/suscripciones/${id}/renovar`, {
			method: 'POST',
			body: JSON.stringify({ plan_id: planId })
		});
	},

	updateEstado: async (id: number, estado: string): Promise<void> => {
		await client(`/suscripciones/${id}/estado`, {
			method: 'PATCH',
			body: JSON.stringify({ estado })
		});
	}
};
