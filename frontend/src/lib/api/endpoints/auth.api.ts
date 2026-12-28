import { client } from '#lib/api/client';

export interface LoginRequest {
	email: string;
	password: string;
}

export interface UserDTO {
	id: number;
	email: string;
	rol_codigo: string;
	rol_nombre: string;
}

export interface PermissionDTO {
	codigo: string;
	modulo: string;
}

export interface LoginResponse {
	user: UserDTO;
	permissions: PermissionDTO[];
}

export const authApi = {
	login: async (credentials: LoginRequest): Promise<LoginResponse> => {
		return await client<LoginResponse>('/auth/login', {
			method: 'POST',
			body: JSON.stringify(credentials)
		});
	},

	logout: async (): Promise<void> => {
		await client('/auth/logout', {
			method: 'POST'
		});
	},

	getMe: async (): Promise<LoginResponse> => {
		return await client<LoginResponse>('/auth/me', {
			method: 'GET'
		});
	}
};
