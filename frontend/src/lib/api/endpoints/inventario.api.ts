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

export interface CategoriaProductoDTO {
	id: number;
	nombre: string;
	activo: boolean;
}

export interface ProductoDTO {
	id: number;
	categoria_id: number;
	sku?: string;
	nombre: string;
	descripcion?: string;
	costo_compra: number;
	precio_venta: number;
	stock_actual: number;
	stock_minimo: number;
	activo: boolean;
	categoria_nombre?: string;
}

export interface InventarioMovimientoDTO {
	id: number;
	producto_id: number;
	pago_id?: number;
	usuario_id: number;
	tipo_movimiento: 'ENTRADA_COMPRA' | 'SALIDA_VENTA' | 'SALIDA_DANO' | 'SALIDA_PERDIDA_ROBO' | 'VENCIMIENTO' | 'AJUSTE' | 'REVERSO';
	cantidad: number;
	stock_anterior: number;
	stock_nuevo: number;
	observacion?: string;
	fecha: string;
	usuario_email?: string;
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
	},

	// --- TIENDA ---
	listCategoriasProductos: async (soloActivas = false): Promise<CategoriaProductoDTO[]> => {
		const q = soloActivas ? '?solo_activas=true' : '';
		return await client<CategoriaProductoDTO[]>(`/inventario/categorias-productos${q}`);
	},

	createCategoriaProducto: async (req: { nombre: string; activo?: boolean }): Promise<CategoriaProductoDTO> => {
		return await client<CategoriaProductoDTO>('/inventario/categorias-productos', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	listProductos: async (params?: { categoria_id?: number; solo_stock_critico?: boolean; busqueda?: string }): Promise<ProductoDTO[]> => {
		const searchParams = new URLSearchParams();
		if (params?.categoria_id) searchParams.set('categoria_id', params.categoria_id.toString());
		if (params?.solo_stock_critico) searchParams.set('solo_stock_critico', 'true');
		if (params?.busqueda) searchParams.set('busqueda', params.busqueda);
		const q = searchParams.toString() ? `?${searchParams.toString()}` : '';
		return await client<ProductoDTO[]>(`/inventario/productos${q}`);
	},

	getProductoByID: async (id: number): Promise<ProductoDTO> => {
		return await client<ProductoDTO>(`/inventario/productos/${id}`);
	},

	createProducto: async (req: {
		categoria_id: number;
		sku?: string;
		nombre: string;
		descripcion?: string;
		costo_compra: number;
		precio_venta: number;
		stock_actual: number;
		stock_minimo: number;
		activo?: boolean;
	}): Promise<ProductoDTO> => {
		return await client<ProductoDTO>('/inventario/productos', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	updateProducto: async (
		id: number,
		req: {
			categoria_id: number;
			sku?: string;
			nombre: string;
			descripcion?: string;
			costo_compra: number;
			precio_venta: number;
			stock_minimo: number;
			activo?: boolean;
		}
	): Promise<void> => {
		await client(`/inventario/productos/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(req)
		});
	},

	listInventarioMovimientos: async (productoId: number, params?: { limite?: number; desplazamiento?: number }): Promise<InventarioMovimientoDTO[]> => {
		const searchParams = new URLSearchParams();
		if (params?.limite) searchParams.set('limite', params.limite.toString());
		if (params?.desplazamiento) searchParams.set('desplazamiento', params.desplazamiento.toString());
		const q = searchParams.toString() ? `?${searchParams.toString()}` : '';
		return await client<InventarioMovimientoDTO[]>(`/inventario/productos/${productoId}/movimientos${q}`);
	},

	createInventarioMovimiento: async (
		productoId: number,
		req: {
			tipo_movimiento: string;
			cantidad: number;
			observacion?: string;
		}
	): Promise<InventarioMovimientoDTO> => {
		return await client<InventarioMovimientoDTO>(`/inventario/productos/${productoId}/movimientos`, {
			method: 'POST',
			body: JSON.stringify(req)
		});
	}
};
