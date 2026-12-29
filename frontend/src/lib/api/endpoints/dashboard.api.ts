import { client } from '#lib/api/client';

export interface DashboardResponse {
	role: string;
	data: any;
}

export const dashboardApi = {
	getResumen: async (): Promise<DashboardResponse> => {
		return await client<DashboardResponse>('/dashboard/resumen');
	}
};
