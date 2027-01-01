import { client } from '#lib/api/client';

export interface MetodoPagoDTO {
	id: number;
	codigo: string;
	nombre: string;
	requiere_referencia: boolean;
	es_online: boolean;
	activo: boolean;
}

export interface CobroItemRequestDTO {
	tipo_item: 'SUSCRIPCION' | 'INSCRIPCION' | 'PRODUCTO';
	item_id: number;
	cantidad: number;
	precio_unitario?: number;
}

export interface CobroMostradorRequestDTO {
	cliente_id?: number;
	metodo_pago_id: number;
	referencia_transaccion?: string;
	items: CobroItemRequestDTO[];
}

export interface PagoDetalleDTO {
	id: number;
	pago_id: number;
	suscripcion_id?: number;
	producto_id?: number;
	tipo_item: string;
	descripcion_historica: string;
	cantidad: number;
	precio_unitario: number;
	subtotal: number;
}

export interface PagoReciboDTO {
	id: number;
	cliente_id?: number;
	caja_turno_id?: number;
	metodo_pago_id: number;
	registrado_por_usuario_id: number;
	anulado_por_usuario_id?: number;
	numero_consecutivo: string;
	referencia_transaccion?: string;
	monto_total: number;
	estado: 'PENDIENTE' | 'APROBADO' | 'RECHAZADO' | 'ANULADO';
	motivo_anulacion?: string;
	fecha_pago: string;
	fecha_anulacion?: string;
	cliente_nombres?: string;
	cliente_apellidos?: string;
	cliente_documento?: string;
	metodo_pago_nombre: string;
	registrado_por_email: string;
	anulado_por_email?: string;
	detalles: PagoDetalleDTO[];
}

export const pagosApi = {
	listMetodosPago: async (): Promise<MetodoPagoDTO[]> => {
		return await client<MetodoPagoDTO[]>('/metodos-pago');
	},

	cobroMostrador: async (req: CobroMostradorRequestDTO): Promise<PagoReciboDTO> => {
		return await client<PagoReciboDTO>('/pagos', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	getRecibo: async (id: number): Promise<PagoReciboDTO> => {
		return await client<PagoReciboDTO>(`/pagos/${id}`);
	},

	getReciboPDFUrl: (id: number): string => {
		return `/api/v1/pagos/${id}/pdf`;
	},

	anularRecibo: async (id: number, motivo: string): Promise<void> => {
		await client(`/pagos/${id}/anular`, {
			method: 'POST',
			body: JSON.stringify({ motivo_anulacion: motivo })
		});
	}
};
