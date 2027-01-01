import { client } from '#lib/api/client';

export interface CategoriaActivoDTO {
	id: number;
	nombre: string;
	activo: boolean;
}

export interface UbicacionGymDTO {
	id: number;
	nombre: string;
	descripcion?: string;
	activo: boolean;
}

export interface ActivoEquipoDTO {
	id: number;
	categoria_activo_id: number;
	ubicacion_id: number;
	codigo_interno?: string;
	nombre: string;
	descripcion?: string;
	cantidad: number;
	fecha_registro: string;
	categoria_nombre?: string;
	ubicacion_nombre?: string;
}

export interface ActivoNovedadDTO {
	id: number;
	activo_id: number;
	ubicacion_id: number;
	usuario_id: number;
	tipo_novedad: 'INGRESO_COMPRA' | 'MANTENIMIENTO' | 'SALIDA_DANO' | 'SALIDA_PERDIDA' | 'BAJA' | 'INVENTARIO_GENERAL';
	cantidad_afectada: number;
	cantidad_anterior: number;
	cantidad_nueva: number;
	observacion: string;
	fecha_novedad: string;
	usuario_email?: string;
	ubicacion_nombre?: string;
}

export const inventarioApi = {
	listCategoriasActivos: async (soloActivas = false): Promise<CategoriaActivoDTO[]> => {
		const q = soloActivas ? '?solo_activas=true' : '';
		return await client<CategoriaActivoDTO[]>(`/inventario/categorias-activos${q}`);
	},

	createCategoriaActivo: async (req: { nombre: string; activo?: boolean }): Promise<CategoriaActivoDTO> => {
		return await client<CategoriaActivoDTO>('/inventario/categorias-activos', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	listUbicaciones: async (soloActivas = false): Promise<UbicacionGymDTO[]> => {
		const q = soloActivas ? '?solo_activas=true' : '';
		return await client<UbicacionGymDTO[]>(`/inventario/ubicaciones${q}`);
	},

	createUbicacion: async (req: { nombre: string; descripcion?: string; activo?: boolean }): Promise<UbicacionGymDTO> => {
		return await client<UbicacionGymDTO>('/inventario/ubicaciones', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	listActivos: async (params?: { categoria_id?: number; ubicacion_id?: number }): Promise<ActivoEquipoDTO[]> => {
		const searchParams = new URLSearchParams();
		if (params?.categoria_id) searchParams.set('categoria_id', params.categoria_id.toString());
		if (params?.ubicacion_id) searchParams.set('ubicacion_id', params.ubicacion_id.toString());
		const q = searchParams.toString() ? `?${searchParams.toString()}` : '';
		return await client<ActivoEquipoDTO[]>(`/inventario/activos${q}`);
	},

	getActivoByID: async (id: number): Promise<ActivoEquipoDTO> => {
		return await client<ActivoEquipoDTO>(`/inventario/activos/${id}`);
	},

	createActivo: async (req: {
		categoria_activo_id: number;
		ubicacion_id: number;
		codigo_interno?: string;
		nombre: string;
		descripcion?: string;
		cantidad: number;
	}): Promise<ActivoEquipoDTO> => {
		return await client<ActivoEquipoDTO>('/inventario/activos', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	updateActivo: async (
		id: number,
		req: {
			categoria_activo_id: number;
			ubicacion_id: number;
			codigo_interno?: string;
			nombre: string;
			descripcion?: string;
		}
	): Promise<void> => {
		await client(`/inventario/activos/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(req)
		});
	},

	listActivoNovedades: async (activoId: number, params?: { limite?: number; desplazamiento?: number }): Promise<ActivoNovedadDTO[]> => {
		const searchParams = new URLSearchParams();
		if (params?.limite) searchParams.set('limite', params.limite.toString());
		if (params?.desplazamiento) searchParams.set('desplazamiento', params.desplazamiento.toString());
		const q = searchParams.toString() ? `?${searchParams.toString()}` : '';
		return await client<ActivoNovedadDTO[]>(`/inventario/activos/${activoId}/novedades${q}`);
	},

	createActivoNovedad: async (
		activoId: number,
		req: {
			tipo_novedad: string;
			cantidad_afectada: number;
			observacion: string;
		}
	): Promise<ActivoNovedadDTO> => {
		return await client<ActivoNovedadDTO>(`/inventario/activos/${activoId}/novedades`, {
			method: 'POST',
			body: JSON.stringify(req)
		});
	}
};
