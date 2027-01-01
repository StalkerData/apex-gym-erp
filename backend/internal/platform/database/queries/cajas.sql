-- name: GetCajaAbierta :one
SELECT id, usuario_apertura_id, usuario_cierre_id, fecha_apertura, fecha_cierre, base_inicial_efectivo, total_efectivo_esperado, total_transferencias_esperado, efectivo_contado_fisico, diferencia, observaciones, estado
FROM cajas_turnos
WHERE estado = 'ABIERTA'
LIMIT 1;

-- name: GetCajaTurnoByID :one
SELECT id, usuario_apertura_id, usuario_cierre_id, fecha_apertura, fecha_cierre, base_inicial_efectivo, total_efectivo_esperado, total_transferencias_esperado, efectivo_contado_fisico, diferencia, observaciones, estado
FROM cajas_turnos
WHERE id = $1;

-- name: CreateCajaApertura :one
INSERT INTO cajas_turnos (usuario_apertura_id, base_inicial_efectivo, fecha_apertura, estado)
VALUES ($1, $2, NOW(), 'ABIERTA')
RETURNING id, usuario_apertura_id, usuario_cierre_id, fecha_apertura, fecha_cierre, base_inicial_efectivo, total_efectivo_esperado, total_transferencias_esperado, efectivo_contado_fisico, diferencia, observaciones, estado;

-- name: GetCajaArqueoByID :one
SELECT 
    ct.id AS caja_turno_id,
    ct.fecha_apertura,
    ct.fecha_cierre,
    ct.estado AS caja_estado,
    ct.base_inicial_efectivo,
    COALESCE(SUM(CASE WHEN mp.es_online = false THEN r.monto_total ELSE 0 END), 0)::BIGINT AS total_efectivo_recaudado,
    COALESCE(SUM(CASE WHEN mp.es_online = true OR mp.codigo <> 'CASH' THEN r.monto_total ELSE 0 END), 0)::BIGINT AS total_transferencias_recaudado,
    COALESCE(SUM(r.monto_total), 0)::BIGINT AS total_recaudado_turno
FROM cajas_turnos ct
LEFT JOIN pagos_recibos r ON r.caja_turno_id = ct.id AND r.estado = 'APROBADO'
LEFT JOIN metodos_pago mp ON mp.id = r.metodo_pago_id
WHERE ct.id = $1
GROUP BY ct.id, ct.fecha_apertura, ct.fecha_cierre, ct.estado, ct.base_inicial_efectivo;

-- name: ListTransferenciasCaja :many
SELECT r.id, r.monto_total, r.referencia_transaccion, r.fecha_pago, mp.nombre AS metodo_pago_nombre, u.email AS cajero_email
FROM pagos_recibos r
JOIN metodos_pago mp ON mp.id = r.metodo_pago_id
JOIN usuarios u ON u.id = r.registrado_por_usuario_id
WHERE r.caja_turno_id = $1 AND r.estado = 'APROBADO'
ORDER BY r.fecha_pago DESC;

-- name: CerrarCajaTurno :exec
UPDATE cajas_turnos
SET usuario_cierre_id = $2,
    fecha_cierre = NOW(),
    total_efectivo_esperado = $3,
    total_transferencias_esperado = $4,
    efectivo_contado_fisico = $5,
    diferencia = $6,
    observaciones = $7,
    estado = 'CERRADA'
WHERE id = $1;

-- name: ListCajasTurnos :many
SELECT id, usuario_apertura_id, usuario_cierre_id, fecha_apertura, fecha_cierre, base_inicial_efectivo, total_efectivo_esperado, total_transferencias_esperado, efectivo_contado_fisico, diferencia, observaciones, estado
FROM cajas_turnos
ORDER BY fecha_apertura DESC
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(desplazamiento);
