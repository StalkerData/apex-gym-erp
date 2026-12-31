-- name: ListClients :many
SELECT id, usuario_id, tipo_documento, numero_documento, nombres, apellidos, telefono, email, fecha_nacimiento, foto_url, habeas_data_aceptado_en, ya_uso_prueba_gratis, activo, fecha_registro
FROM clientes
WHERE (sqlc.narg(activo)::BOOLEAN IS NULL OR activo = sqlc.narg(activo)::BOOLEAN)
  AND (sqlc.narg(busqueda)::TEXT IS NULL OR numero_documento ILIKE '%' || sqlc.narg(busqueda)::TEXT || '%' OR nombres ILIKE '%' || sqlc.narg(busqueda)::TEXT || '%' OR apellidos ILIKE '%' || sqlc.narg(busqueda)::TEXT || '%' OR email ILIKE '%' || sqlc.narg(busqueda)::TEXT || '%')
ORDER BY nombres, apellidos
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(desplazamiento);

-- name: GetClientByID :one
SELECT id, usuario_id, tipo_documento, numero_documento, nombres, apellidos, telefono, email, fecha_nacimiento, foto_url, habeas_data_aceptado_en, ya_uso_prueba_gratis, activo, fecha_registro
FROM clientes
WHERE id = $1;

-- name: GetClientByDocument :one
SELECT id, tipo_documento, numero_documento
FROM clientes
WHERE tipo_documento = $1 AND numero_documento = $2;

-- name: CreateClient :one
INSERT INTO clientes (
    usuario_id, tipo_documento, numero_documento, nombres, apellidos,
    telefono, email, fecha_nacimiento, habeas_data_aceptado_en, activo
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, usuario_id, tipo_documento, numero_documento, nombres, apellidos, telefono, email, fecha_nacimiento, foto_url, habeas_data_aceptado_en, ya_uso_prueba_gratis, activo, fecha_registro;

-- name: UpdateClient :exec
UPDATE clientes
SET tipo_documento = $2,
    numero_documento = $3,
    nombres = $4,
    apellidos = $5,
    telefono = $6,
    email = $7,
    fecha_nacimiento = $8,
    activo = $9
WHERE id = $1;

-- name: UpdateClientPhotoURL :exec
UPDATE clientes
SET foto_url = $2
WHERE id = $1;

-- name: ToggleClientActive :exec
UPDATE clientes
SET activo = $2
WHERE id = $1;
