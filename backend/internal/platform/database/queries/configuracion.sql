-- name: GetConfiguracionNegocio :one
SELECT id, nombre_comercial, nit, direccion, telefono, email_contacto, logo_url, texto_habeas_data, texto_pie_recibo
FROM configuracion_negocio
WHERE id = 1;

-- name: UpdateConfiguracionNegocio :exec
UPDATE configuracion_negocio
SET nombre_comercial = $1,
    nit = $2,
    direccion = $3,
    telefono = $4,
    email_contacto = $5,
    texto_habeas_data = $6,
    texto_pie_recibo = $7
WHERE id = $1;

-- name: UpdateLogoURL :exec
UPDATE configuracion_negocio
SET logo_url = $1
WHERE id = 1;

-- name: ListParametrosSistema :many
SELECT id, anio_vigencia, smmlv, auxilio_transporte, horas_max_semanales, porcentaje_salud_empleado, porcentaje_pension_empleado, porcentaje_salud_empleador, porcentaje_pension_empleador, dias_alerta_por_vencer, prefijo_recibos, valor_inscripcion_default, activo
FROM parametros_sistema
ORDER BY anio_vigencia DESC;

-- name: GetParametroActivo :one
SELECT id, anio_vigencia, smmlv, auxilio_transporte, horas_max_semanales, porcentaje_salud_empleado, porcentaje_pension_empleado, porcentaje_salud_empleador, porcentaje_pension_empleador, dias_alerta_por_vencer, prefijo_recibos, valor_inscripcion_default, activo
FROM parametros_sistema
WHERE activo = true
LIMIT 1;

-- name: CreateParametroSistema :one
INSERT INTO parametros_sistema (
    anio_vigencia, smmlv, auxilio_transporte, horas_max_semanales,
    porcentaje_salud_empleado, porcentaje_pension_empleado,
    porcentaje_salud_empleador, porcentaje_pension_empleador,
    dias_alerta_por_vencer, prefijo_recibos, valor_inscripcion_default, activo
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, anio_vigencia, smmlv, auxilio_transporte, activo;

-- name: UpdateParametroSistema :exec
UPDATE parametros_sistema
SET smmlv = $2,
    auxilio_transporte = $3,
    horas_max_semanales = $4,
    porcentaje_salud_empleado = $5,
    porcentaje_pension_empleado = $6,
    porcentaje_salud_empleador = $7,
    porcentaje_pension_empleador = $8,
    dias_alerta_por_vencer = $9,
    prefijo_recibos = $10,
    valor_inscripcion_default = $11,
    activo = $12
WHERE id = $1;

-- name: DeactivateAllParametros :exec
UPDATE parametros_sistema
SET activo = false;
