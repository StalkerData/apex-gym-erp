import { client } from '#lib/api/client';

export interface CajasTurnoDTO {
	id: number;
	usuario_apertura_id: number;
	usuario_cierre_id?: number;
	fecha_apertura: string;
	fecha_cierre?: string;
	base_inicial_efectivo: number;
	total_efectivo_esperado?: number;
	total_transferencias_esperado?: number;
	efectivo_contado_fisico?: number;
	diferencia?: number;
	observaciones?: string;
	estado: 'ABIERTA' | 'CERRADA' | 'CONCILIADA';
}

export interface TransferenciaItemDTO {
	id: number;
	monto_total: number;
	referencia_transaccion?: string;
	fecha_pago: string;
	metodo_pago_nombre: string;
	cajero_email: string;
}

export interface ArqueoResponseDTO {
	caja_turno_id: number;
	fecha_apertura: string;
	fecha_cierre?: string;
	caja_estado: string;
	base_inicial_efectivo: number;
	total_efectivo_recaudado: number;
	total_transferencias_recaudado: number;
	total_recaudado_turno: number;
	total_efectivo_esperado: number;
	transferencias_detalle: TransferenciaItemDTO[];
}

export const cajasApi = {
	getCajaActual: async (): Promise<CajasTurnoDTO | null> => {
		try {
			return await client<CajasTurnoDTO>('/cajas/actual');
		} catch (err: any) {
			if (err.status === 404) return null;
			throw err;
		}
	},

	abrirCaja: async (baseInicialEfectivo: number): Promise<CajasTurnoDTO> => {
		return await client<CajasTurnoDTO>('/cajas/apertura', {
			method: 'POST',
			body: JSON.stringify({ base_inicial_efectivo: baseInicialEfectivo })
		});
	},

	getArqueo: async (cajaId: number): Promise<ArqueoResponseDTO> => {
		return await client<ArqueoResponseDTO>(`/cajas/${cajaId}/arqueo`);
	},

	cerrarCaja: async (
		cajaId: number,
		req: { efectivo_contado_fisico: number; observaciones?: string }
	): Promise<CajasTurnoDTO> => {
		return await client<CajasTurnoDTO>(`/cajas/${cajaId}/cierre`, {
			method: 'POST',
			body: JSON.stringify(req)
		});
	}
};
