# backend/AGENTS.md — Reglas de Desarrollo en Go

Directrices técnicas exclusivas para el backend en Go (`apex-gym-erp`). Se complementa con el `AGENTS.md` raíz.

---

## 1. Arquitectura Interna: Monolito Modular + Puertos en Bordes
- **Estructura obligatoria:**
  - `cmd/api/main.go`: Arranque, carga de `.env`, cableado de dependencias, router Chi y *Graceful Shutdown* (`SIGINT`/`SIGTERM`).
  - `internal/config/`: Lectura y validación de variables de entorno.
  - `internal/platform/`: Infraestructura y fronteras externas (**Hexagonal Ligero**):
    - `database/`: Pool `pgxpool`, archivos `.sql` en `queries/`, código generado en `sqlc/` y helper `WithTxAndAudit(ctx, userID)`.
    - `httputil/`: Envoltorio JSON estándar, `apperrors` (`400/401/403/404/409/422`) y helper `validator/v10`.
    - `auth/`, `middleware/`, `storage/` (disco local + *magic bytes*), `payments/` (`WompiAdapter`), `mailer/` (`go-mail`), `pdf/` (`maroto/v2`), `scheduler/` (`robfig/cron/v3`).
  - `internal/modules/<modulo>/`: 11 dominios aislados (`seguridad`, `catalogo`, `clientes`, `suscripciones`, `pagos`, `personal`, `inventario`, `contabilidad`, `informes`, `configuracion`, `notificaciones`).
- **Archivos dentro de cada módulo:** Mantener únicamente `handler.go` (HTTP/DTO), `service.go` (lógica de negocio pura y transacciones) y `dto.go` (requests/responses con tags `json` y `validate`), más `*_test.go`.

---

## 2. Librerías Aprobadas (Prohibido sustituirlas)
- **HTTP:** `github.com/go-chi/chi/v5` (prohibido Gin, Echo o Fiber).
- **DB:** `github.com/jackc/pgx/v5` + `sqlc` (prohibido GORM, SQLx o concatenar SQL con `fmt.Sprintf`).
- **Validación:** `github.com/go-playground/validator/v10`.
- **Seguridad:** `golang.org/x/crypto/argon2` (`argon2id`) + `github.com/golang-jwt/jwt/v5`.
- **PDF / CSV / Email / Cron:** `github.com/johnfercher/maroto/v2`, `encoding/csv` (con BOM UTF-8 `\xEF\xBB\xBF`), `github.com/wneessen/go-mail`, `github.com/robfig/cron/v3`.
- **Logs:** `log/slog` (estándar).

---

## 3. Reglas de Oro en Go
1. **No edites `sqlc/` a mano:** Todo cambio de consulta se escribe en `internal/platform/database/queries/*.sql` y se compila ejecutando `make sqlc`.
2. **Idiomático (Cero sobre-ingeniería):** Sigue *"acepta interfaces, devuelve structs"*. No crees interfaces ni mappers repetitivos para CRUDs simples; usa interfaces únicamente para adaptadores en `platform/` (pagos, correo, PDF, disco) o mockear dependencias en tests de `service.go`.
3. **Contexto obligatorio y Auditoría SQL:** Pasa `ctx context.Context` en todas las funciones de `service` y repositorio. Toda transacción que modifique datos críticos debe usar `WithTxAndAudit(ctx, userID)` ejecutando `SET LOCAL app.current_user_id = '<id>'` para alimentar los triggers de `auditoria_bitacora`.
4. **Control de errores y concurrencia:** Usa errores tipados de `apperrors` (nunca devuelvas stack traces ni errores crudos de Postgres al cliente). En ventas POS y actualización de stock/cajas usa transacciones explícitas (`SELECT ... FOR UPDATE` en SQL).
5. **Manejo de Fechas y Dinero:** Dinero siempre en `int64` (pesos COP enteros, nunca `float64`). Fechas en `time.Location` `America/Bogota`; la lógica de vencimiento de suscripciones delega o replica exactamente la regla de `dia_corte` (Feb 28/29 → `28`, con ajuste a fin de mes sin desbordar a marzo).
6. **Seguridad en Endpoints:**
   - Autenticación vía Cookies `HttpOnly` + `SameSite=Lax`.
   - `CONTADOR` bloqueado ante cualquier escritura; `ENTRENADOR` y `SOCIO` filtrados estrictamente por el `userID` extraído del JWT (nunca confiar en IDs del body/URL sin validar pertenencia para evitar IDOR/BOLA).
   - En `/webhooks/wompi` validar obligatoriamente la firma SHA-256 antes de abrir transacción DB.

---

## 4. Testing y Verificación Obligatoria
- **Tests unitarios (*Table-Driven Tests*):** Obligatorios en `service_test.go` para reglas críticas (`dia_corte`, cálculo de nómina/prima Colombia, validación de jerarquía de roles, firmas Wompi).
- **Tests de concurrencia:** Toda prueba sobre inventario/POS/caja debe ejecutarse y pasar con `go test -race ./...`.
- **Checklist antes de terminar una Feature:**
  1. `make sqlc` sin errores.
  2. `go test -race ./...` pasando al 100%.
  3. `golangci-lint run` con 0 advertencias.
