import { client } from '#lib/api/client';

export interface NegocioDTO {
	id: number;
	nombre_comercial: string;
	nit: string;
	direccion: string;
	telefono: string;
	email_contacto: string;
	logo_url?: string;
	texto_habeas_data: string;
	texto_pie_recibo?: string;
}

export interface ParametroDTO {
	id: number;
	anio_vigencia: number;
	smmlv: number;
	auxilio_transporte: number;
	horas_max_semanales: number;
	porcentaje_salud_empleado: number;
	porcentaje_pension_empleado: number;
	porcentaje_salud_empleador: number;
	porcentaje_pension_empleador: number;
	dias_alerta_por_vencer: number;
	prefijo_recibos: string;
	valor_inscripcion_default: number;
	activo: boolean;
}

export const configuracionApi = {
	getNegocio: async (): Promise<NegocioDTO> => {
		return await client<NegocioDTO>('/configuracion/negocio');
	},

	updateNegocio: async (req: Partial<NegocioDTO>): Promise<void> => {
		await client('/configuracion/negocio', {
			method: 'PUT',
			body: JSON.stringify(req)
		});
	},

	uploadLogo: async (file: File): Promise<{ logo_url: string }> => {
		const formData = new FormData();
		formData.append('logo', file);
		return await client<{ logo_url: string }>('/configuracion/negocio/logo', {
			method: 'POST',
			body: formData
		});
	},

	listParametros: async (): Promise<ParametroDTO[]> => {
		return await client<ParametroDTO[]>('/configuracion/parametros');
	},

	upsertParametro: async (req: Partial<ParametroDTO>): Promise<void> => {
		await client('/configuracion/parametros', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	}
};
