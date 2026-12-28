<script lang="ts">
	import { goto } from '$app/navigation';
	import { authApi } from '#lib/api/endpoints/auth.api';
	import { session } from '#lib/state/session.svelte';
	import { toastState } from '#lib/state/toast.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';

	let email = $state('');
	let password = $state('');
	let loading = $state(false);
	let error = $state<string | null>(null);

	async function handleLogin(e: Event) {
		e.preventDefault();
		loading = true;
		error = null;

		try {
			const res = await authApi.login({ email, password });
			session.setUser(res.user, res.permissions);
			toastState.success('¡Bienvenido a Apex Gym ERP!');
			goto('/app');
		} catch (err: any) {
			error = err.message || 'Credenciales inválidas';
			toastState.error(error || 'Credenciales inválidas');
		} finally {
			loading = false;
		}
	}
</script>

<div class="min-h-screen bg-zinc-950 flex items-center justify-center p-4">
	<div
		class="max-w-md w-full bg-zinc-900 border border-zinc-800 rounded-2xl p-8 shadow-2xl flex flex-col gap-6"
	>
		<div class="flex flex-col items-center gap-2 text-center">
			<h1 class="text-2xl font-bold text-white">Apex Gym ERP</h1>
			<p class="text-sm text-zinc-400">Inicia sesión para acceder al sistema</p>
		</div>

		<form onsubmit={handleLogin} class="flex flex-col gap-4">
			<Input
				type="email"
				label="Correo electrónico"
				placeholder="admin@apexgym.co"
				bind:value={email}
				required
			/>

			<Input
				type="password"
				label="Contraseña"
				placeholder="••••••••"
				bind:value={password}
				required
			/>

			{#if error}
				<p class="text-xs text-red-400 bg-red-950/50 border border-red-900/50 p-3 rounded-lg">
					{error}
				</p>
			{/if}

			<Button type="submit" disabled={loading} variant="primary" size="lg" class="w-full mt-2">
				{loading ? 'Iniciando sesión...' : 'Ingresar'}
			</Button>
		</form>
	</div>
</div>
