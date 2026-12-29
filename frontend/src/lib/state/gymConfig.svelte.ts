import { configuracionApi, type NegocioDTO } from '#lib/api/endpoints/configuracion.api';

class GymConfigState {
	negocio = $state<NegocioDTO | null>(null);
	loading = $state<boolean>(true);

	async hydrate() {
		this.loading = true;
		try {
			const res = await configuracionApi.getNegocio();
			this.negocio = res;
		} catch {
			this.negocio = null;
		} finally {
			this.loading = false;
		}
	}

	setNegocio(negocio: NegocioDTO) {
		this.negocio = negocio;
	}
}

export const gymConfig = new GymConfigState();
