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
