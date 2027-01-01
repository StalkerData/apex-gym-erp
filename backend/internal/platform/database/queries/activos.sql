-- name: ListCategoriasActivos :many
SELECT id, nombre, activo
FROM categorias_activos
WHERE (sqlc.narg(activo)::BOOLEAN IS NULL OR activo = sqlc.narg(activo)::BOOLEAN)
ORDER BY nombre;

-- name: GetCategoriaActivoByID :one
SELECT id, nombre, activo
FROM categorias_activos
WHERE id = $1;

-- name: CreateCategoriaActivo :one
INSERT INTO categorias_activos (nombre, activo)
VALUES ($1, $2)
RETURNING id, nombre, activo;

-- name: UpdateCategoriaActivo :exec
UPDATE categorias_activos
SET nombre = $2,
    activo = $3
WHERE id = $1;

-- name: ListUbicacionesGym :many
SELECT id, nombre, descripcion, activo
FROM ubicaciones_gym
WHERE (sqlc.narg(activo)::BOOLEAN IS NULL OR activo = sqlc.narg(activo)::BOOLEAN)
ORDER BY nombre;

-- name: GetUbicacionGymByID :one
SELECT id, nombre, descripcion, activo
FROM ubicaciones_gym
WHERE id = $1;

-- name: CreateUbicacionGym :one
INSERT INTO ubicaciones_gym (nombre, descripcion, activo)
VALUES ($1, $2, $3)
RETURNING id, nombre, descripcion, activo;

-- name: UpdateUbicacionGym :exec
UPDATE ubicaciones_gym
SET nombre = $2,
    descripcion = $3,
    activo = $4
WHERE id = $1;

-- name: ListActivosEquipos :many
SELECT ae.id, ae.categoria_activo_id, ae.ubicacion_id, ae.codigo_interno, ae.nombre, ae.descripcion, ae.cantidad, ae.fecha_registro,
       ca.nombre AS categoria_nombre, ug.nombre AS ubicacion_nombre
FROM activos_equipos ae
JOIN categorias_activos ca ON ca.id = ae.categoria_activo_id
JOIN ubicaciones_gym ug ON ug.id = ae.ubicacion_id
WHERE (sqlc.narg(categoria_activo_id)::BIGINT IS NULL OR ae.categoria_activo_id = sqlc.narg(categoria_activo_id)::BIGINT)
  AND (sqlc.narg(ubicacion_id)::BIGINT IS NULL OR ae.ubicacion_id = sqlc.narg(ubicacion_id)::BIGINT)
ORDER BY ae.nombre;

-- name: GetActivoByID :one
SELECT ae.id, ae.categoria_activo_id, ae.ubicacion_id, ae.codigo_interno, ae.nombre, ae.descripcion, ae.cantidad, ae.fecha_registro,
       ca.nombre AS categoria_nombre, ug.nombre AS ubicacion_nombre
FROM activos_equipos ae
JOIN categorias_activos ca ON ca.id = ae.categoria_activo_id
JOIN ubicaciones_gym ug ON ug.id = ae.ubicacion_id
WHERE ae.id = $1;

-- name: CreateActivoEquipo :one
INSERT INTO activos_equipos (categoria_activo_id, ubicacion_id, codigo_interno, nombre, descripcion, cantidad)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, categoria_activo_id, ubicacion_id, codigo_interno, nombre, descripcion, cantidad, fecha_registro;

-- name: UpdateActivoEquipo :exec
UPDATE activos_equipos
SET categoria_activo_id = $2,
    ubicacion_id = $3,
    codigo_interno = $4,
    nombre = $5,
    descripcion = $6
WHERE id = $1;

-- name: UpdateActivoCantidad :exec
UPDATE activos_equipos
SET cantidad = $2
WHERE id = $1;

-- name: CreateActivoNovedad :one
INSERT INTO activos_novedades (activo_id, ubicacion_id, usuario_id, tipo_novedad, cantidad_afectada, cantidad_anterior, cantidad_nueva, observacion)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, activo_id, ubicacion_id, usuario_id, tipo_novedad, cantidad_afectada, cantidad_anterior, cantidad_nueva, observacion, fecha_novedad;

-- name: ListActivosNovedadesByActivo :many
SELECT an.id, an.activo_id, an.ubicacion_id, an.usuario_id, an.tipo_novedad, an.cantidad_afectada, an.cantidad_anterior, an.cantidad_nueva, an.observacion, an.fecha_novedad,
       u.email AS usuario_email, ug.nombre AS ubicacion_nombre
FROM activos_novedades an
JOIN usuarios u ON u.id = an.usuario_id
JOIN ubicaciones_gym ug ON ug.id = an.ubicacion_id
WHERE an.activo_id = $1
ORDER BY an.fecha_novedad DESC
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(desplazamiento);
