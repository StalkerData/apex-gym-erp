import { authApi, type UserDTO, type PermissionDTO } from '#lib/api/endpoints/auth.api';

class SessionState {
	user = $state<UserDTO | null>(null);
	permissions = $state<PermissionDTO[]>([]);
	loading = $state<boolean>(true);

	isAuthenticated = $derived(this.user !== null);
	rol = $derived(this.user?.rol_codigo ?? null);

	async hydrate() {
		this.loading = true;
		try {
			const res = await authApi.getMe();
			this.user = res.user;
			this.permissions = res.permissions;
		} catch {
			this.user = null;
			this.permissions = [];
		} finally {
			this.loading = false;
		}
	}

	setUser(user: UserDTO, permissions: PermissionDTO[]) {
		this.user = user;
		this.permissions = permissions;
	}

	clear() {
		this.user = null;
		this.permissions = [];
	}

	hasPermission(codigo: string): boolean {
		return this.permissions.some((p) => p.codigo === codigo);
	}
}

export const session = new SessionState();
