-- name: ListMetodosPagoActivos :many
SELECT id, codigo, nombre, requiere_referencia, es_online, activo
FROM metodos_pago
WHERE activo = true
ORDER BY nombre;

-- name: GenerarConsecutivoRecibo :one
SELECT generar_consecutivo_recibo() AS consecutivo;

-- name: CreatePagoRecibo :one
INSERT INTO pagos_recibos (
    cliente_id,
    caja_turno_id,
    metodo_pago_id,
    registrado_por_usuario_id,
    numero_consecutivo,
    referencia_transaccion,
    monto_total,
    estado,
    fecha_pago
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, 'APROBADO', NOW()
) RETURNING id, cliente_id, caja_turno_id, metodo_pago_id, registrado_por_usuario_id, anulado_por_usuario_id, numero_consecutivo, referencia_transaccion, wompi_payload, monto_total, estado, motivo_anulacion, fecha_pago, fecha_anulacion;

-- name: CreatePagoDetalle :one
INSERT INTO pago_detalles (
    pago_id,
    suscripcion_id,
    producto_id,
    tipo_item,
    descripcion_historica,
    cantidad,
    precio_unitario,
    subtotal
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING id, pago_id, suscripcion_id, producto_id, tipo_item, descripcion_historica, cantidad, precio_unitario, subtotal;

-- name: GetPagoReciboByID :one
SELECT 
    r.id, r.cliente_id, r.caja_turno_id, r.metodo_pago_id, r.registrado_por_usuario_id, r.anulado_por_usuario_id,
    r.numero_consecutivo, r.referencia_transaccion, r.wompi_payload, r.monto_total, r.estado, r.motivo_anulacion, r.fecha_pago, r.fecha_anulacion,
    c.nombres AS cliente_nombres, c.apellidos AS cliente_apellidos, c.numero_documento AS cliente_documento, c.telefono AS cliente_telefono,
    mp.nombre AS metodo_pago_nombre, mp.codigo AS metodo_pago_codigo, mp.requiere_referencia,
    u.email AS registrado_por_email,
    au.email AS anulado_por_email
FROM pagos_recibos r
LEFT JOIN clientes c ON c.id = r.cliente_id
JOIN metodos_pago mp ON mp.id = r.metodo_pago_id
JOIN usuarios u ON u.id = r.registrado_por_usuario_id
LEFT JOIN usuarios au ON au.id = r.anulado_por_usuario_id
WHERE r.id = $1;

-- name: ListPagoDetallesByReciboID :many
SELECT id, pago_id, suscripcion_id, producto_id, tipo_item, descripcion_historica, cantidad, precio_unitario, subtotal
FROM pago_detalles
WHERE pago_id = $1;

-- name: ListPagosRecibos :many
SELECT 
    r.id, r.cliente_id, r.caja_turno_id, r.metodo_pago_id, r.registrado_por_usuario_id, r.anulado_por_usuario_id,
    r.numero_consecutivo, r.referencia_transaccion, r.monto_total, r.estado, r.motivo_anulacion, r.fecha_pago, r.fecha_anulacion,
    c.nombres AS cliente_nombres, c.apellidos AS cliente_apellidos,
    mp.nombre AS metodo_pago_nombre,
    u.email AS registrado_por_email
FROM pagos_recibos r
LEFT JOIN clientes c ON c.id = r.cliente_id
JOIN metodos_pago mp ON mp.id = r.metodo_pago_id
JOIN usuarios u ON u.id = r.registrado_por_usuario_id
WHERE (sqlc.narg(caja_turno_id)::BIGINT IS NULL OR r.caja_turno_id = sqlc.narg(caja_turno_id)::BIGINT)
  AND (sqlc.narg(estado)::TEXT IS NULL OR r.estado = sqlc.narg(estado)::TEXT)
ORDER BY r.fecha_pago DESC
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(desplazamiento);

-- name: AnularPagoRecibo :exec
UPDATE pagos_recibos
SET estado = 'ANULADO',
    motivo_anulacion = $2,
    anulado_por_usuario_id = $3,
    fecha_anulacion = NOW()
WHERE id = $1;
