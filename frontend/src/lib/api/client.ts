export class ApiError extends Error {
	code: string;
	status: number;
	details?: unknown;
	requestId?: string;

	constructor(code: string, message: string, status: number, details?: unknown, requestId?: string) {
		super(message);
		this.name = 'ApiError';
		this.code = code;
		this.status = status;
		this.details = details;
		this.requestId = requestId;
	}
}

export async function client<T = unknown>(
	endpoint: string,
	options: RequestInit = {}
): Promise<T> {
	const url = endpoint.startsWith('http')
		? endpoint
		: `/api/v1${endpoint.startsWith('/') ? endpoint : `/${endpoint}`}`;

	const headers = new Headers(options.headers || {});
	if (!headers.has('Content-Type') && !(options.body instanceof FormData)) {
		headers.set('Content-Type', 'application/json');
	}

	const config: RequestInit = {
		...options,
		headers,
		credentials: 'include'
	};

	let res: Response;
	try {
		res = await fetch(url, config);
	} catch (err) {
		throw new ApiError(
			'NETWORK_ERROR',
			err instanceof Error ? err.message : 'Error de red al conectar con el servidor',
			0
		);
	}

	let json: any;
	const text = await res.text();
	try {
		json = text ? JSON.parse(text) : {};
	} catch {
		json = { ok: false, error: { code: 'INVALID_JSON', message: text || res.statusText } };
	}

	if (!res.ok || json.ok === false) {
		const errObj = json.error || {
			code: res.status === 401 ? 'UNAUTHORIZED' : res.status === 403 ? 'FORBIDDEN' : 'API_ERROR',
			message: json.message || res.statusText || 'Error desconocido'
		};

		throw new ApiError(
			errObj.code || 'API_ERROR',
			errObj.message || 'Error en la petición',
			res.status,
			errObj.details,
			json.request_id
		);
	}

	return json.data as T;
}
