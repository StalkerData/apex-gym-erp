-- name: GetAdminDashboardMetrics :one
SELECT 
    (SELECT COUNT(*) FROM clientes WHERE activo = true) AS total_socios_activos,
    (SELECT COUNT(*) FROM suscripciones WHERE estado IN ('ACTIVA', 'POR_VENCER')) AS total_suscripciones_activas,
    (SELECT COUNT(*) FROM suscripciones s JOIN parametros_sistema ps ON ps.activo = true WHERE s.estado = 'ACTIVA' AND s.fecha_fin IS NOT NULL AND s.fecha_fin BETWEEN CURRENT_DATE AND (CURRENT_DATE + ps.dias_alerta_por_vencer)) AS socios_por_vencer,
    (SELECT COUNT(*) FROM productos WHERE activo = true AND stock_actual <= stock_minimo) AS productos_stock_critico;

-- name: GetTodayCajaStatus :one
SELECT id, estado, base_inicial_efectivo, fecha_apertura
FROM cajas_turnos
WHERE estado = 'ABIERTA'
ORDER BY fecha_apertura DESC
LIMIT 1;

-- name: GetCurrentMonthBalance :one
SELECT 
    COALESCE(SUM(CASE WHEN tipo = 'INGRESO' THEN monto ELSE 0 END), 0)::BIGINT AS total_ingresos,
    COALESCE(SUM(CASE WHEN tipo = 'EGRESO' THEN monto ELSE 0 END), 0)::BIGINT AS total_egresos
FROM movimientos_contables
WHERE estado = 'ACTIVO'
  AND EXTRACT(YEAR FROM fecha_movimiento) = EXTRACT(YEAR FROM CURRENT_DATE)
  AND EXTRACT(MONTH FROM fecha_movimiento) = EXTRACT(MONTH FROM CURRENT_DATE);

-- name: GetContadorDashboardMetrics :one
SELECT 
    COALESCE(SUM(CASE WHEN tipo = 'INGRESO' THEN monto ELSE 0 END), 0)::BIGINT AS total_ingresos,
    COALESCE(SUM(CASE WHEN tipo = 'EGRESO' THEN monto ELSE 0 END), 0)::BIGINT AS total_egresos,
    (SELECT COALESCE(SUM(total_neto_pagar), 0)::BIGINT FROM nomina_liquidaciones WHERE estado = 'PENDIENTE') AS nomina_pendiente
FROM movimientos_contables
WHERE estado = 'ACTIVO'
  AND EXTRACT(YEAR FROM fecha_movimiento) = EXTRACT(YEAR FROM CURRENT_DATE)
  AND EXTRACT(MONTH FROM fecha_movimiento) = EXTRACT(MONTH FROM CURRENT_DATE);

-- name: GetEntrenadorDashboardMetrics :one
SELECT 
    t.id AS trabajador_id,
    t.nombres,
    t.apellidos,
    COALESCE(SUM(tt.horas_totales), 0)::FLOAT8 AS horas_mes,
    COALESCE((SELECT estado FROM nomina_liquidaciones nl WHERE nl.trabajador_id = t.id ORDER BY periodo_fin DESC LIMIT 1), 'PENDIENTE')::VARCHAR AS ultima_nomina_estado
FROM trabajadores t
LEFT JOIN trabajador_turnos tt ON tt.trabajador_id = t.id AND EXTRACT(YEAR FROM tt.fecha) = EXTRACT(YEAR FROM CURRENT_DATE) AND EXTRACT(MONTH FROM tt.fecha) = EXTRACT(MONTH FROM CURRENT_DATE)
WHERE t.usuario_id = $1
GROUP BY t.id, t.nombres, t.apellidos;

-- name: GetSocioDashboardMetrics :one
SELECT 
    c.id AS cliente_id,
    c.nombres,
    c.apellidos,
    s.id AS suscripcion_id,
    p.nombre AS plan_nombre,
    s.estado AS suscripcion_estado,
    s.fecha_inicio,
    s.fecha_fin,
    s.sesiones_restantes,
    (CASE WHEN s.fecha_fin IS NOT NULL THEN GREATEST(0, s.fecha_fin - CURRENT_DATE) ELSE NULL END)::INT4 AS dias_restantes
FROM clientes c
LEFT JOIN LATERAL (
    SELECT * FROM suscripciones sub 
    WHERE sub.cliente_id = c.id 
    ORDER BY 
        CASE sub.estado WHEN 'ACTIVA' THEN 1 WHEN 'POR_VENCER' THEN 2 ELSE 5 END,
        sub.fecha_fin DESC NULLS LAST
    LIMIT 1
) s ON true
LEFT JOIN planes p ON p.id = s.plan_id
WHERE c.usuario_id = $1;
