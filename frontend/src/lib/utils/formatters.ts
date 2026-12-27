export function formatCOP(monto: number): string {
	if (isNaN(monto)) return '$ 0 COP';
	const enteros = Math.round(monto);
	const formateado = enteros.toLocaleString('es-CO');
	return `$ ${formateado} COP`;
}

export function formatFechaCO(fecha: string | Date): string {
	if (!fecha) return '';
	const dateObj = typeof fecha === 'string' ? new Date(fecha) : fecha;
	if (isNaN(dateObj.getTime())) return '';
	return new Intl.DateTimeFormat('es-CO', {
		timeZone: 'America/Bogota',
		day: '2-digit',
		month: '2-digit',
		year: 'numeric'
	}).format(dateObj);
}

export function formatHoraCO(fecha: string | Date): string {
	if (!fecha) return '';
	const dateObj = typeof fecha === 'string' ? new Date(fecha) : fecha;
	if (isNaN(dateObj.getTime())) return '';
	return new Intl.DateTimeFormat('es-CO', {
		timeZone: 'America/Bogota',
		hour: '2-digit',
		minute: '2-digit',
		second: '2-digit',
		hour12: false
	}).format(dateObj);
}
