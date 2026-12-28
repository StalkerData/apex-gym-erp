-- name: GetUserByEmail :one
SELECT 
    u.id,
    u.rol_id,
    u.email,
    u.password_hash,
    u.activo,
    r.codigo AS rol_codigo,
    r.nombre AS rol_nombre
FROM usuarios u
JOIN roles r ON r.id = u.rol_id
WHERE u.email = $1 AND u.activo = true;

-- name: GetUserByID :one
SELECT 
    u.id,
    u.rol_id,
    u.email,
    u.password_hash,
    u.activo,
    u.fecha_creacion,
    r.codigo AS rol_codigo,
    r.nombre AS rol_nombre
FROM usuarios u
JOIN roles r ON r.id = u.rol_id
WHERE u.id = $1 AND u.activo = true;

-- name: GetPermissionsByRolID :many
SELECT p.codigo, p.modulo
FROM permisos p
JOIN roles_permisos rp ON rp.permiso_id = p.id
WHERE rp.rol_id = $1;

-- name: UpdateUserLastLogin :exec
UPDATE usuarios
SET ultimo_login = NOW()
WHERE id = $1;

-- name: ListUsers :many
SELECT 
    u.id,
    u.rol_id,
    u.email,
    u.activo,
    u.ultimo_login,
    u.fecha_creacion,
    r.codigo AS rol_codigo,
    r.nombre AS rol_nombre
FROM usuarios u
JOIN roles r ON r.id = u.rol_id
WHERE (sqlc.narg(search)::VARCHAR IS NULL OR sqlc.narg(search)::VARCHAR = '' OR u.email ILIKE '%' || sqlc.narg(search)::VARCHAR || '%')
  AND (sqlc.narg(rol_id)::BIGINT IS NULL OR sqlc.narg(rol_id)::BIGINT = 0 OR u.rol_id = sqlc.narg(rol_id)::BIGINT)
  AND (sqlc.narg(activo)::BOOLEAN IS NULL OR u.activo = sqlc.narg(activo)::BOOLEAN)
ORDER BY u.id DESC
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*)
FROM usuarios u
WHERE (sqlc.narg(search)::VARCHAR IS NULL OR sqlc.narg(search)::VARCHAR = '' OR u.email ILIKE '%' || sqlc.narg(search)::VARCHAR || '%')
  AND (sqlc.narg(rol_id)::BIGINT IS NULL OR sqlc.narg(rol_id)::BIGINT = 0 OR u.rol_id = sqlc.narg(rol_id)::BIGINT)
  AND (sqlc.narg(activo)::BOOLEAN IS NULL OR u.activo = sqlc.narg(activo)::BOOLEAN);

-- name: CreateUser :one
INSERT INTO usuarios (rol_id, creado_por_usuario_id, email, password_hash, activo)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, rol_id, email, activo, fecha_creacion;

-- name: UpdateUserStatus :exec
UPDATE usuarios
SET activo = $2
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE usuarios
SET password_hash = $2
WHERE id = $1;

-- name: ListRoles :many
SELECT id, codigo, nombre, descripcion
FROM roles
ORDER BY id;

-- name: GetRolePermissions :many
SELECT p.id, p.codigo, p.modulo, p.descripcion
FROM permisos p
JOIN roles_permisos rp ON rp.permiso_id = p.id
WHERE rp.rol_id = $1;

-- name: ListAllPermissions :many
SELECT id, codigo, modulo, descripcion
FROM permisos
ORDER BY modulo, codigo;

-- name: DeleteRolePermissions :exec
DELETE FROM roles_permisos WHERE rol_id = $1;

-- name: InsertRolePermission :exec
INSERT INTO roles_permisos (rol_id, permiso_id) VALUES ($1, $2);

-- name: ListAuditLogs :many
SELECT 
    ab.id,
    ab.usuario_id,
    u.email AS usuario_email,
    ab.tabla_afectada,
    ab.registro_id,
    ab.accion,
    ab.datos_anteriores,
    ab.datos_nuevos,
    ab.fecha_hora
FROM auditoria_bitacora ab
LEFT JOIN usuarios u ON u.id = ab.usuario_id
WHERE (sqlc.narg(tabla_afectada)::VARCHAR IS NULL OR sqlc.narg(tabla_afectada)::VARCHAR = '' OR ab.tabla_afectada = sqlc.narg(tabla_afectada)::VARCHAR)
  AND (sqlc.narg(usuario_id)::BIGINT IS NULL OR sqlc.narg(usuario_id)::BIGINT = 0 OR ab.usuario_id = sqlc.narg(usuario_id)::BIGINT)
  AND (sqlc.narg(fecha_inicio)::TIMESTAMPTZ IS NULL OR ab.fecha_hora >= sqlc.narg(fecha_inicio)::TIMESTAMPTZ)
  AND (sqlc.narg(fecha_fin)::TIMESTAMPTZ IS NULL OR ab.fecha_hora <= sqlc.narg(fecha_fin)::TIMESTAMPTZ)
ORDER BY ab.id DESC
LIMIT $1 OFFSET $2;

-- name: CountAuditLogs :one
SELECT COUNT(*)
FROM auditoria_bitacora ab
WHERE (sqlc.narg(tabla_afectada)::VARCHAR IS NULL OR sqlc.narg(tabla_afectada)::VARCHAR = '' OR ab.tabla_afectada = sqlc.narg(tabla_afectada)::VARCHAR)
  AND (sqlc.narg(usuario_id)::BIGINT IS NULL OR sqlc.narg(usuario_id)::BIGINT = 0 OR ab.usuario_id = sqlc.narg(usuario_id)::BIGINT)
  AND (sqlc.narg(fecha_inicio)::TIMESTAMPTZ IS NULL OR ab.fecha_hora >= sqlc.narg(fecha_inicio)::TIMESTAMPTZ)
  AND (sqlc.narg(fecha_fin)::TIMESTAMPTZ IS NULL OR ab.fecha_hora <= sqlc.narg(fecha_fin)::TIMESTAMPTZ);
