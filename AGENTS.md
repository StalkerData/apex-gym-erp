# AGENTS.md — apex-gym-erp

Sistema ERP operativo y landing CMS dinámica para centros deportivos multidisciplinarios y academias de combate (Colombia).
**Desarrollo 100% en local hasta completar y auditar la Épica 7.** Prohibido desplegar a nube pública antes de tiempo.

---

## 1. Stack Tecnológico Fijo (Prohibido cambiar o agregar dependencias no aprobadas)
- **Backend:** Go (Monolito Modular en `internal/modules/` + Puertos/Adaptadores solo en `internal/platform/`). Router **Chi**, driver **pgx v5**, queries tipadas **sqlc**, validación **validator/v10**, PDF **maroto v2**, email **go-mail**, cron **robfig/cron/v3**.
- **Frontend:** **Svelte 5** (únicamente *Runes*: `$state`, `$derived`, `$props`) + **Tailwind CSS 4** + `@sveltejs/adapter-static` (`fallback: 'index.html'`).
- **Base de Datos:** **PostgreSQL** en Docker inicializado vía `/docker-entrypoint-initdb.d/` (`sql/`). **Sin `goose`**, **sin Redis** y **sin buckets externos (S3/R2)**.
- **Proxy Inverso:** **Pingap** (Rust). Único servicio con puertos `80/443` en producción.
- **Entornos:** `docker-compose.yml` (base) + `docker-compose.dev.yml` (local + Mailpit) + `docker-compose.prod.yml` (OCI).

---

## 2. Mapa Corto del Repositorio
- `backend/` → API REST en Go (`/cmd/api`, `/internal/platform`, `/internal/modules`). Leer `backend/AGENTS.md` al trabajar aquí.
- `frontend/` → Web pública y ERP en Svelte 5 (`/src/lib/api`, `/src/lib/state`, `/src/lib/modules`, `/src/routes`). Leer `frontend/AGENTS.md` al trabajar aquí.
- `sql/` → Esquema, índices, funciones, vistas, triggers y semillas (`01_` a `07_`). Leer `sql/AGENTS.md` al trabajar aquí.
- `deploy/` → Configuraciones de Pingap (`pingap.dev.toml`, `pingap.prod.toml`) y scripts de backup.
- `tests/` → Suites SQL, scripts `curl`, carga `k6`/`oha` y pruebas OWASP.
- `docs/` → Plan (`PLAN_EJECUCION.md`), especificaciones (`ESPECIFICACION.md`) y árbol de archivos (`ESTRUCTURA.md`).
- `.opencode/skills/` → Manuales paso a paso cargables bajo demanda.

---

## 3. Comandos Estándar (Usa siempre el `Makefile`)
- Levantar entorno dev: `make up` | Apagar: `make down` | Reiniciar DB limpia: `make reset-db`
- Regenerar código Go desde SQL: `make sqlc`
- Pruebas Go (con detector de concurrencia): `make test-race` | Pruebas SQL: `make test-db`
- Linters obligatorios antes de commit: `make lint` (corre dentro de Docker) y `pnpm --dir frontend check`

---

## 4. Reglas Innegociables (Guardrails)
1. **Zero Hardcoding:** Precios, parámetros legales de Colombia (SMMLV, auxilio, porcentajes, horas max), días de alerta, textos CMS y plantillas email viven en PostgreSQL; secretos y llaves en `.env`.
2. **Moneda y Fechas (Colombia):**
   - Dinero estrictamente en **pesos COP enteros** (`BIGINT` en SQL, `int64` en Go). Cero decimales/centavos en plata.
   - Zona horaria obligatoria **`America/Bogota` (`UTC-5`)**.
   - Prohibido sumar `+30 días` fijos en mensualidades: usar calendario real con `dia_corte` (inscritos el 28 o 29 de febrero fijan `dia_corte = 28`).
3. **Auditoría e Integridad:** Prohibido el borrado físico (`DELETE`) en clientes o tablas financieras. Toda transacción de escritura en Go debe ejecutar `SET LOCAL app.current_user_id` para que los triggers registren al usuario real.
4. **Seguridad:** Sesiones JWT en cookies `HttpOnly` + `SameSite=Lax`, contraseñas con `argon2id`, validación de *magic bytes* en imágenes subidas a disco local y verificación SHA-256 + idempotencia en webhooks Wompi.
5. **Idioma y Contratos:** Tablas SQL, endpoints (`/api/v1/...`) y campos JSON en **español** consistente con el esquema; paquetes/archivos técnicos de Go en estructura estándar (`handler.go`, `service.go`, `dto.go`).
6. **Lo que NO existe en este proyecto (No inventar):** Sin carnets ni escáneres QR de asistencia, sin bots de WhatsApp, sin inscripción online anónima desde la Landing, sin carrito e-commerce en POS y sin generación automática de PDF en cada compra pequeña (PDF solo bajo demanda).
7. **Commits:** Mensajes siempre en **español** siguiendo Conventional Commits (ej. `feat:`, `fix:`, `docs:`, `chore:`, `test:`).
8. **Entorno Docker puro para Go**: Prohibido ejecutar comandos go, sqlc o golangci-lint directo en el host; usa siempre el Makefile que los corre dentro del contenedor.

---

## 5. Flujo de Trabajo del Agente (SDD Incremental)
1. **No escanees ni ejecutes `tree` en la raíz:** Para saber qué archivos existen o dónde crear uno nuevo, consulta primero `docs/ESTRUCTURA.md` (o el `AGENTS.md` de la carpeta donde trabajes).
2. **Lee solo lo necesario:** No escanees todo el proyecto ni leas archivos completos si puedes consultar símbolos puntuales.
3. **Una Feature a la vez:** Consulta en `docs/PLAN_EJECUCION.md` **únicamente** la `[FEAT-XX.Y]` asignada en el prompt actual.
4. **Regla de Calidad:** Cada Feature terminada debe compilar (`make sqlc` / `pnpm run check`), pasar pruebas unitarias/concurrencia (`make test-race`) y verificarse con `curl` o pruebas definidas en el DoD antes de avanzar.
