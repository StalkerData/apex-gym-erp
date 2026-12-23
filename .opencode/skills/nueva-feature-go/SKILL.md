---
name: nueva-feature-go
description: Flujo paso a paso para implementar un endpoint o módulo del backend Go usando sqlc, pgx, Chi, transacciones con SET LOCAL para auditoría y pruebas -race. Úsalo al construir features backend en apex-gym-erp.
compatibility: opencode
---

## Procedimiento Obligatorio (Backend Go)

1. **Leer alcance:** Consulta únicamente la `[FEAT-XX.Y]` asignada en `docs/PLAN_EJECUCION.md` y su sección en `docs/ESPECIFICACION.md`.
2. **Queries SQL (`sqlc`):**
   - Escribe las consultas en `backend/internal/platform/database/queries/<modulo>.sql`.
   - Usa enteros `BIGINT` para dinero COP y `SELECT ... FOR UPDATE` cuando afectes stock de productos o arqueos de caja.
   - Ejecuta `make sqlc` desde la raíz. **Nunca edites manualmente los archivos en `sqlc/`.**
3. **Capa de Módulo (`backend/internal/modules/<modulo>/`):**
   - `dto.go`: Define structs Request/Response con tags `json` y `validate`.
   - `service.go`: Implementa la lógica de negocio pura. Envuelve toda escritura en `WithTxAndAudit(ctx, userID)` para inyectar `SET LOCAL app.current_user_id`. Devuelve errores tipados de `apperrors`.
   - `handler.go`: Decodifica JSON, valida con `validator/v10`, extrae `userID` y `rol` del contexto JWT (nunca confíes en IDs ajenos sin validar pertenencia) y responde usando `httputil`.
4. **Rutas y Seguridad (`cmd/api/main.go`):**
   - Registra los endpoints bajo `/api/v1/...` aplicando middlewares `RequireAuth` y `RequireRole` / permisos según `docs/ESPECIFICACION.md`.
5. **Pruebas y Verificación:**
   - Escribe *table-driven tests* en `service_test.go` para reglas críticas (fechas `dia_corte`, nómina/prima, firmas Wompi, concurrencia).
   - Ejecuta en orden:
     ```bash
     make sqlc
     go test -race ./...
     golangci-lint run
     ```
   - Corrige cualquier advertencia o carrera antes de marcar la tarea como completada.
