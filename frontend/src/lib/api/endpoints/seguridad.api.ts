import { client } from '#lib/api/client';

export interface UserListDTO {
	id: number;
	rol_id: number;
	email: string;
	activo: boolean;
	ultimo_login?: string;
	fecha_creacion: string;
	rol_codigo: string;
	rol_nombre: string;
}

export interface PaginatedUsersResponse {
	data: UserListDTO[];
	total: number;
}

export interface CreateUserRequest {
	rol_id: number;
	email: string;
	password: string;
	activo?: boolean;
}

export interface UpdateUserRequest {
	activo?: boolean;
	password?: string;
}

export interface RoleDTO {
	id: number;
	codigo: string;
	nombre: string;
	descripcion?: string;
	permissions?: PermissionDTO[];
}

export interface PermissionDTO {
	id: number;
	codigo: string;
	modulo: string;
	descripcion?: string;
}

export interface AuditLogDTO {
	id: number;
	usuario_id?: number;
	usuario_email?: string;
	tabla_afectada: string;
	registro_id: number;
	accion: string;
	datos_anteriores?: any;
	datos_nuevos?: any;
	fecha_hora: string;
}

export interface PaginatedAuditResponse {
	data: AuditLogDTO[];
	total: number;
}

export const seguridadApi = {
	listUsers: async (search = '', rolId = 0, activo?: boolean): Promise<PaginatedUsersResponse> => {
		const params = new URLSearchParams();
		if (search) params.set('search', search);
		if (rolId) params.set('rol_id', rolId.toString());
		if (activo !== undefined) params.set('activo', activo.toString());
		return await client<PaginatedUsersResponse>(`/usuarios?${params.toString()}`);
	},

	createUser: async (req: CreateUserRequest): Promise<UserListDTO> => {
		return await client<UserListDTO>('/usuarios', {
			method: 'POST',
			body: JSON.stringify(req)
		});
	},

	updateUser: async (id: number, req: UpdateUserRequest): Promise<void> => {
		await client(`/usuarios/${id}`, {
			method: 'PATCH',
			body: JSON.stringify(req)
		});
	},

	listRoles: async (): Promise<RoleDTO[]> => {
		return await client<RoleDTO[]>('/roles');
	},

	updateRolePermissions: async (rolId: number, permisoIds: number[]): Promise<void> => {
		await client(`/roles/${rolId}/permisos`, {
			method: 'PUT',
			body: JSON.stringify({ permiso_ids: permisoIds })
		});
	},

	listAuditLogs: async (
		tabla = '',
		usuarioId = 0,
		fechaInicio = '',
		fechaFin = ''
	): Promise<PaginatedAuditResponse> => {
		const params = new URLSearchParams();
		if (tabla) params.set('tabla', tabla);
		if (usuarioId) params.set('usuario_id', usuarioId.toString());
		if (fechaInicio) params.set('fecha_inicio', fechaInicio);
		if (fechaFin) params.set('fecha_fin', fechaFin);
		return await client<PaginatedAuditResponse>(`/auditoria?${params.toString()}`);
	}
};
