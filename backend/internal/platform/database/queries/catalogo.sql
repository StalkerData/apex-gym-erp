-- name: ListDisciplinas :many
SELECT id, nombre, descripcion, horario_general, activo
FROM disciplinas
WHERE (sqlc.narg(activo)::BOOLEAN IS NULL OR activo = sqlc.narg(activo)::BOOLEAN)
ORDER BY nombre;

-- name: GetDisciplinaByID :one
SELECT id, nombre, descripcion, horario_general, activo
FROM disciplinas
WHERE id = $1;

-- name: CreateDisciplina :one
INSERT INTO disciplinas (nombre, descripcion, horario_general, activo)
VALUES ($1, $2, $3, $4)
RETURNING id, nombre, descripcion, horario_general, activo;

-- name: UpdateDisciplina :exec
UPDATE disciplinas
SET nombre = $2,
    descripcion = $3,
    horario_general = $4,
    activo = $5
WHERE id = $1;

-- name: ListPlanes :many
SELECT id, nombre, descripcion, modalidad, meses_duracion, dias_duracion, cantidad_sesiones, precio_actual, aplica_inscripcion, visible_en_web, activo
FROM planes
WHERE (sqlc.narg(activo)::BOOLEAN IS NULL OR activo = sqlc.narg(activo)::BOOLEAN)
ORDER BY nombre;

-- name: GetPlanByID :one
SELECT id, nombre, descripcion, modalidad, meses_duracion, dias_duracion, cantidad_sesiones, precio_actual, aplica_inscripcion, visible_en_web, activo
FROM planes
WHERE id = $1;

-- name: CreatePlan :one
INSERT INTO planes (
    nombre, descripcion, modalidad, meses_duracion, dias_duracion,
    cantidad_sesiones, precio_actual, aplica_inscripcion, visible_en_web, activo
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, nombre, descripcion, modalidad, meses_duracion, dias_duracion, cantidad_sesiones, precio_actual, aplica_inscripcion, visible_en_web, activo;

-- name: UpdatePlan :exec
UPDATE planes
SET nombre = $2,
    descripcion = $3,
    modalidad = $4,
    meses_duracion = $5,
    dias_duracion = $6,
    cantidad_sesiones = $7,
    precio_actual = $8,
    aplica_inscripcion = $9,
    visible_en_web = $10,
    activo = $11
WHERE id = $1;

-- name: ListPlanDisciplinas :many
SELECT pd.id, pd.plan_id, pd.disciplina_id, pd.detalle_frecuencia, d.nombre AS disciplina_nombre
FROM plan_disciplinas pd
JOIN disciplinas d ON d.id = pd.disciplina_id
WHERE pd.plan_id = $1;

-- name: InsertPlanDisciplina :exec
INSERT INTO plan_disciplinas (plan_id, disciplina_id, detalle_frecuencia)
VALUES ($1, $2, $3)
ON CONFLICT (plan_id, disciplina_id) DO UPDATE SET detalle_frecuencia = EXCLUDED.detalle_frecuencia;

-- name: DeletePlanDisciplinas :exec
DELETE FROM plan_disciplinas WHERE plan_id = $1;

-- name: CreatePlanPriceHistory :one
INSERT INTO planes_historial_precios (plan_id, programado_por_usuario_id, precio_nuevo, fecha_aplicacion, aplicado)
VALUES ($1, $2, $3, $4, false)
RETURNING id, plan_id, programado_por_usuario_id, precio_nuevo, fecha_aplicacion, aplicado, fecha_creacion;

-- name: ListPlanPriceHistory :many
SELECT id, plan_id, programado_por_usuario_id, precio_nuevo, fecha_aplicacion, aplicado, fecha_creacion
FROM planes_historial_precios
WHERE plan_id = $1
ORDER BY fecha_aplicacion DESC;
