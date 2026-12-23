# ESTRUCTURA.md — Plano Maestro de Archivos (`apex-gym-erp`)

> **Instrucción para OpenCode:** Usa este plano como referencia exacta para ubicar archivos existentes o saber dónde crear archivos nuevos según la Épica actual. **No ejecutes `tree` ni escanees todo el repositorio.**

---

## 1. Raíz del Repositorio y Automatización

```text
apex-gym-erp/
├── .env                          # [Ignorado Git] Secretos locales de la app (Postgres, JWT, Wompi, SMTP)
├── .env.example                  # [Épica 0] Plantilla de variables requeridas (sin valores reales)
├── .gitignore                    # [Ya creado] Protege .env, *.key, binarios, node_modules, uploads, pgdata
├── AGENTS.md                     # [Ya creado] Reglas globales y comandos base
├── Makefile                      # [Épica 0] Comandos estándar (up, down, reset-db, sqlc, test-race, test-db)
├── lefthook.yml                  # [Épica 0] Git hooks locales (golangci-lint, pnpm check, gitleaks, actionlint)
├── docker-compose.yml            # [Épica 0] Red privada base, TZ=America/Bogota y PostgreSQL
├── docker-compose.dev.yml        # [Épica 0] Puerto 5432 expuesto, Go hot-reload (air), Mailpit, volúmenes dev
├── docker-compose.prod.yml       # [Épica 0 / Usado en Épica 7] Puerto 5432 cerrado, Pingap 80/443, límites RAM/CPU
├── README.md                     # [Épica 7] Documentación pública final de portafolio (crear al cierre)
│
├── .github/
│   └── workflows/
│       └── deploy.yml            # [Épica 7] CI/CD: tests Go -race, build Svelte a Cloudflare Pages y SSH a OCI
│
├── .opencode/
│   ├── opencode.json             # [Ya creado] Config de modelos (y MCPs cuando se activen)
│   ├── keys/                     # [Ignorado Git] Archivos *.key planos para OpenCode ({file:...})
│   └── skills/                   # [Ya creado] nueva-feature-go, ui-svelte5, pruebas-api-curl
│
└── docs/
    ├── ESPECIFICACION.md         # [Ya creado] Requerimientos, reglas de negocio, APIs y modelo DB
    ├── PLAN_EJECUCION.md         # [Ya creado] Checklist de 8 Épicas y 24 Features
    └── ESTRUCTURA.md             # [Este archivo] Plano objetivo de carpetas y archivos
```

---

## 2. Base de Datos (`sql/`), Infraestructura (`deploy/`) y Pruebas (`tests/`)

```text
sql/
├── AGENTS.md                     # [Ya creado] Reglas de PostgreSQL y compatibilidad sqlc
├── 01_schema.sql                 # [Épica 1] 33 tablas y restricciones (PK, FK, NOT NULL, CHECK, UNIQUE)
├── 02_indices.sql                # [Épica 1] Índices de rendimiento
├── 03_funciones_procesos.sql     # [Épica 1] Calendario dia_corte, consecutivos REC-, cálculo nómina/prima
├── 04_vistas.sql                 # [Épica 1] Las 7 vistas optimizadas para informes y Landing
├── 05_triggers.sql               # [Épica 1] Auditoría SET LOCAL, inmutabilidad, contabilidad automática
├── 06_seed_prod.sql              # [Épica 1] Semilla mínima de producción (roles, admin raíz, métodos, params)
└── 07_seed_demo.sql              # [Épica 1] Semilla ficticia de pruebas (solo montada en dev)

deploy/
├── pingap/
│   ├── pingap.dev.toml           # [Épica 0] Enrutamiento local HTTP hacia backend:8080
│   ├── pingap.prod.toml          # [Épica 7] SSL ACME/Origin CA, Rate Limiting anti-DDoS y headers seguridad
│   └── certs/                    # [Ignorado Git] Certificados Origin CA Cloudflare (si aplica en prod)
└── scripts/
    └── backup_oci.sh             # [Épica 7] Respaldo diario pg_dump + /uploads con rotación de 7 días

tests/
├── db/
│   └── test_integridad_y_fechas.sql  # [Épica 1] Pruebas SQL negativas, triggers y bisiestos Feb 28/29
├── curl/
│   └── smoke_y_rbac.sh           # [Épica 2-6] Pruebas HTTP de contrato, cookies HttpOnly, RBAC y IDOR
├── load/
│   └── stress_k6.js              # [Épica 7] Pruebas de carga, estrés y ráfagas anti-DDoS
└── security/
    └── owasp_checklist.md        # [Épica 7] Evidencias de Trivy/Scout, pprof y OWASP ZAP
```

---

## 3. Backend en Go (`backend/`)

```text
backend/
├── AGENTS.md                     # [Ya creado] Reglas de Go, Monolito Modular y librerías aprobadas
├── go.mod / go.sum               # [Épica 0] Dependencias Go (chi, pgx, validator, maroto v2, go-mail, cron)
├── sqlc.yaml                     # [Épica 0] Configuración de generación SQL -> Go
├── .air.toml                     # [Épica 0] Hot-reload para entorno dev
├── .golangci.yml                 # [Épica 0] Reglas del linter Go
├── Dockerfile                    # [Épica 7] Build multi-stage mínimo (no-root, distroless/alpine)
├── Dockerfile.dev                # [Épica 0] Contenedor Go de desarrollo con air
│
├── cmd/api/
│   └── main.go                   # [Épica 0+] Arranque, cableado manual DI, rutas /api/v1 y Graceful Shutdown
│
└── internal/
    ├── config/
    │   └── config.go             # [Épica 0] Carga de variables de entorno (.env)
    │
    ├── platform/                 # Infraestructura y Puertos/Adaptadores (Hexagonal ligero)
    │   ├── database/
    │   │   ├── postgres.go       # [Épica 0] Pool pgx v5 + helper WithTxAndAudit(ctx, userID)
    │   │   ├── queries/          # [Épicas 2-6] Consultas .sql puras por dominio (entrada de sqlc)
    │   │   │   ├── seguridad.sql
    │   │   │   ├── configuracion.sql
    │   │   │   ├── cms.sql
    │   │   │   ├── catalogo.sql
    │   │   │   ├── clientes.sql
    │   │   │   ├── suscripciones.sql
    │   │   │   ├── activos.sql
    │   │   │   ├── productos.sql
    │   │   │   ├── cajas.sql
    │   │   │   ├── pagos.sql
    │   │   │   ├── personal.sql
    │   │   │   ├── contabilidad.sql
    │   │   │   ├── informes.sql
    │   │   │   ├── dashboard.sql
    │   │   │   └── notificaciones.sql
    │   │   └── sqlc/             # [Autogenerado] Código Go generado por `make sqlc` (NO editar)
    │   ├── httputil/
    │   │   ├── response.go       # [Épica 0] Envoltorio JSON estándar
    │   │   ├── errors.go         # [Épica 0] apperrors (400, 401, 403, 404, 409, 422)
    │   │   └── validator.go      # [Épica 0] Wrapper validator/v10
    │   ├── auth/
    │   │   ├── jwt.go            # [Épica 2] Generación/validación JWT
    │   │   └── password.go       # [Épica 2] Hashing y comparación argon2id
    │   ├── middleware/
    │   │   ├── logging.go        # [Épica 0] RequestID + slog + Recoverer
    │   │   ├── cors.go           # [Épica 0] CORS estricto hacia frontend
    │   │   └── auth.go           # [Épica 2] RequireAuth y RequireRole / permisos RBAC
    │   ├── storage/
    │   │   └── local.go          # [Épica 2] Puerto FileStorage + Disco local VPS + magic bytes
    │   ├── pdf/
    │   │   └── maroto.go         # [Épica 4] Puerto ReceiptGenerator + maroto v2
    │   ├── payments/
    │   │   └── wompi.go          # [Épica 4] Puerto PaymentGateway + WompiAdapter (SHA-256)
    │   ├── mailer/
    │   │   └── smtp.go           # [Épica 6] Puerto EmailSender + go-mail (Mailpit dev / SMTP prod)
    │   └── scheduler/
    │       └── cron.go           # [Épica 3/6] robfig/cron/v3 (America/Bogota)
    │
    └── modules/                  # 11 Módulos aislados (cada uno: handler.go, service.go, dto.go, *_test.go)
        ├── seguridad/            # [Épica 2] Login, usuarios jerárquicos, roles/permisos, visor auditoría
        ├── configuracion/        # [Épica 2/6] Tabla maestra id=1, parámetros anuales y CMS Landing
        ├── catalogo/             # [Épica 3] Disciplinas, planes combinados y alzas programadas
        ├── clientes/             # [Épica 3] Socios, documento único, Habeas Data, foto
        ├── suscripciones/        # [Épica 3/4] dia_corte Feb 28/29, reingresos, Portal del Socio
        ├── inventario/           # [Épica 4] Activos/novedades y Productos tienda/movimientos
        ├── pagos/                # [Épica 4] Cajas/arqueo, POS mostrador, Bre-B, PDF bajo demanda, Wompi/SSE
        ├── personal/             # [Épica 5] Trabajadores, turnos/ausencias, nómina/prima Colombia, Portal Entrenador
        ├── contabilidad/         # [Épica 5] Libro diario, gastos manuales y balance
        ├── informes/             # [Épica 2/5] Dashboard KPIs (/dashboard/resumen) + reportes PDF/CSV BOM UTF-8
        └── notificaciones/       # [Épica 6] Alertas automáticas Email y campañas promocionales
```

---

## 4. Frontend en Svelte 5 y Tailwind 4 (`frontend/`)

```text
frontend/
├── AGENTS.md                     # [Ya creado] Reglas de Svelte 5 Runes, Tailwind 4, pnpm y SPA estática
├── package.json                  # [Épica 0] Gestionado exclusivamente con pnpm
├── pnpm-lock.yaml                # [Épica 0] Lockfile de pnpm
├── svelte.config.js              # [Épica 0] @sveltejs/adapter-static con fallback: 'index.html'
├── vite.config.ts                # [Épica 0] Vite + plugin Tailwind CSS 4
├── tsconfig.json                 # [Épica 0]
│
└── src/
    ├── app.html                  # [Épica 0]
    ├── app.css                   # [Épica 0] @import "tailwindcss"; y @theme de Tailwind v4
    │
    ├── lib/
    │   ├── api/
    │   │   ├── client.ts         # [Épica 0] Único fetch wrapper (credentials: 'include', manejo 401/403)
    │   │   └── endpoints/        # [Épicas 2-6] auth.api.ts, configuracion.api.ts, catalogo.api.ts,
    │   │                         # clientes.api.ts, suscripciones.api.ts, inventario.api.ts,
    │   │                         # pagos.api.ts, personal.api.ts, contabilidad.api.ts,
    │   │                         # informes.api.ts, cms.api.ts, notificaciones.api.ts
    │   ├── state/
    │   │   ├── toast.svelte.ts       # [Épica 0] Alertas globales con Runes
    │   │   ├── session.svelte.ts     # [Épica 2] Usuario autenticado, rol y permisos
    │   │   └── gymConfig.svelte.ts   # [Épica 2] Identidad pública del gym (nombre, logo)
    │   ├── utils/
    │   │   └── formatters.ts     # [Épica 0] formatCOP ($ 120.000) y formatFechaCO (DD/MM/YYYY)
    │   ├── components/
    │   │   ├── ui/               # [Épica 0] Button, Input, Modal, DataTable, Badge, ToastContainer
    │   │   └── layout/           # [Épica 2/6] AppSidebar, AppHeader, PublicNavbar
    │   └── modules/              # [Épicas 2-6] Vistas modulares espejo del backend:
    │       ├── seguridad/        # Gestión cuentas y visor auditoría
    │       ├── configuracion/    # Tabla maestra y parámetros anuales
    │       ├── catalogo/         # Disciplinas, planes/combos y alzas
    │       ├── clientes/         # Ficha socios y Ley 1581
    │       ├── suscripciones/    # Vigencias, renovaciones y reingresos
    │       ├── portal-socio/     # Autogestión SOCIO, compras, cambio plan y Wompi + SSE
    │       ├── pos-caja/         # Apertura, POS rápido sin carrito y Cierre/Arqueo
    │       ├── inventario/       # Pestañas Activos/Novedades y Tienda/Movimientos
    │       ├── personal-nomina/  # Trabajadores, turnos, liquidador Colombia y vista Entrenador
    │       ├── contabilidad/     # Libro diario y balance
    │       ├── informes/         # Reportes y descargas PDF/CSV
    │       ├── cms-landing/      # Editor visual Landing (textos, fondos y galería fotos)
    │       ├── landing/          # Componentes públicos (Hero, tren de fotos, vitrina planes)
    │       └── notificaciones/   # Plantillas HTML y campañas Email
    │
    └── routes/                   # Enrutamiento SPA estático
        ├── +layout.ts            # [Épica 0] export const ssr = false;
        ├── +layout.svelte        # [Épica 0] Carga inicial de gymConfig, sesión y ToastContainer
        ├── +page.svelte          # [Épica 6] Bloque 1: Landing Page Pública 100% dinámica
        ├── login/+page.svelte    # [Épica 2] Login dual
        └── app/
            ├── +layout.svelte    # [Épica 2] Guardia de sesión y Sidebar por rol
            ├── +page.svelte      # [Épica 2] Dashboard KPI inicial según rol
            ├── usuarios/+page.svelte
            ├── auditoria/+page.svelte
            ├── catalogo/+page.svelte
            ├── clientes/+page.svelte
            ├── suscripciones/+page.svelte
            ├── mi-portal/+page.svelte
            ├── pos/+page.svelte
            ├── inventario/+page.svelte
            ├── personal/+page.svelte
            ├── mi-nomina/+page.svelte
            ├── contabilidad/+page.svelte
            ├── informes/+page.svelte
            ├── configuracion/+page.svelte
            ├── cms/+page.svelte
            └── notificaciones/+page.svelte
```
