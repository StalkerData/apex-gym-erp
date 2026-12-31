import { client } from '#lib/api/client';

export interface ClienteDTO {
	id: number;
	usuario_id?: number;
	tipo_documento: 'CC' | 'TI' | 'CE' | 'PASAPORTE' | 'PPT';
	numero_documento: string;
	nombres: string;
	apellidos: string;
	telefono: string;
	email: string;
	fecha_nacimiento?: string;
	foto_url?: string;
	habeas_data_aceptado_en: string;
	ya_uso_prueba_gratis: boolean;
	activo: boolean;
	fecha_registro: string;
}

export const clientesApi = {
	listClients: async (activo?: boolean, busqueda?: string): Promise<ClienteDTO[]> => {
		const params = new URLSearchParams();
		if (activo !== undefined) params.set('activo', String(activo));
		if (busqueda) params.set('busqueda', busqueda);
		const query = params.toString() ? `?${params.toString()}` : '';
		return await client<ClienteDTO[]>(`/clientes${query}`);
	},

	getClientByID: async (id: number): Promise<ClienteDTO> => {
		return await client<ClienteDTO>(`/clientes/${id}`);
	},

	createClient: async (req: Partial<ClienteDTO> & { habeas_data_aceptado: boolean; habeas_data_aceptado_en?: string }): Promise<ClienteDTO> => {
		return await client<ClienteDTO>('/clientes', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	updateClient: async (id: number, req: Partial<ClienteDTO>): Promise<void> => {
		await client(`/clientes/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(req)
		});
	},

	toggleClientStatus: async (id: number, activo: boolean): Promise<void> => {
		await client(`/clientes/${id}/estado`, {
			method: 'PATCH',
			body: JSON.stringify({ activo })
		});
	},

	uploadPhoto: async (id: number, file: File): Promise<{ foto_url: string }> => {
		const formData = new FormData();
		formData.append('foto', file);
		return await client<{ foto_url: string }>(`/clientes/${id}/foto`, {
			method: 'POST',
			body: formData
		});
	}
};
