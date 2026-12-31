-- name: ListSuscripciones :many
SELECT s.id, s.cliente_id, s.plan_id, s.registrado_por_usuario_id, s.precio_acordado, s.monto_inscripcion, s.dia_corte, s.fecha_inicio, s.fecha_fin, s.sesiones_totales, s.sesiones_restantes, s.es_reingreso, s.estado, s.fecha_creacion,
       c.nombres AS cliente_nombres, c.apellidos AS cliente_apellidos, c.numero_documento AS cliente_documento,
       p.nombre AS plan_nombre, p.modalidad AS plan_modalidad
FROM suscripciones s
JOIN clientes c ON c.id = s.cliente_id
JOIN planes p ON p.id = s.plan_id
WHERE (sqlc.narg(estado)::VARCHAR IS NULL OR s.estado = sqlc.narg(estado)::VARCHAR)
  AND (sqlc.narg(cliente_id)::BIGINT IS NULL OR s.cliente_id = sqlc.narg(cliente_id)::BIGINT)
ORDER BY s.fecha_inicio DESC
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(desplazamiento);

-- name: GetSuscripcionByID :one
SELECT s.id, s.cliente_id, s.plan_id, s.registrado_por_usuario_id, s.precio_acordado, s.monto_inscripcion, s.dia_corte, s.fecha_inicio, s.fecha_fin, s.sesiones_totales, s.sesiones_restantes, s.es_reingreso, s.estado, s.fecha_creacion,
       c.nombres AS cliente_nombres, c.apellidos AS cliente_apellidos, c.numero_documento AS cliente_documento,
       p.nombre AS plan_nombre, p.modalidad AS plan_modalidad
FROM suscripciones s
JOIN clientes c ON c.id = s.cliente_id
JOIN planes p ON p.id = s.plan_id
WHERE s.id = $1;

-- name: GetActiveSuscripcionByClient :one
SELECT id, cliente_id, plan_id, estado, fecha_fin, dia_corte
FROM suscripciones
WHERE cliente_id = $1 AND estado IN ('ACTIVA', 'POR_VENCER')
ORDER BY fecha_fin DESC
LIMIT 1;

-- name: CreateSuscripcion :one
INSERT INTO suscripciones (
    cliente_id, plan_id, registrado_por_usuario_id, precio_acordado,
    monto_inscripcion, dia_corte, fecha_inicio, fecha_fin,
    sesiones_totales, sesiones_restantes, es_reingreso, estado
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, cliente_id, plan_id, registrado_por_usuario_id, precio_acordado, monto_inscripcion, dia_corte, fecha_inicio, fecha_fin, sesiones_totales, sesiones_restantes, es_reingreso, estado, fecha_creacion;

-- name: RenovarSuscripcion :one
UPDATE suscripciones
SET fecha_fin = $2,
    estado = 'ACTIVA',
    precio_acordado = $3
WHERE id = $1
RETURNING id, cliente_id, plan_id, registrado_por_usuario_id, precio_acordado, monto_inscripcion, dia_corte, fecha_inicio, fecha_fin, sesiones_totales, sesiones_restantes, es_reingreso, estado, fecha_creacion;

-- name: UpdateSuscripcionEstado :exec
UPDATE suscripciones
SET estado = $2
WHERE id = $1;

-- name: ListSuscripcionesByClient :many
SELECT s.id, s.cliente_id, s.plan_id, s.precio_acordado, s.monto_inscripcion, s.dia_corte, s.fecha_inicio, s.fecha_fin, s.estado, p.nombre AS plan_nombre
FROM suscripciones s
JOIN planes p ON p.id = s.plan_id
WHERE s.cliente_id = $1
ORDER BY s.fecha_inicio DESC;

-- name: CalcularFechaVencimiento :one
SELECT calcular_fecha_vencimiento($1::DATE, $2::INTEGER, $3::INTEGER)::DATE AS fecha_vencimiento;
