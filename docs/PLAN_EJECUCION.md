# PLAN_EJECUCION.md — apex-gym-erp

> **Regla para OpenCode:** Busca y lee únicamente el bloque `[FEAT-XX.Y]` solicitado. No avances a la siguiente feature sin validar todas sus pruebas y su Criterio de Aceptación (DoD).

---

# ÉPICA 0: CIMIENTOS, PLOMERÍA TRANSVERSAL Y ENTORNO LOCAL

### [FEAT-00.1] Estructura Monorepo, `Makefile`, Docker Compose y Proxy Local
**Descripción:** Define la estructura física del proyecto, las variantes de Docker Compose (desarrollo local vs. producción futura), los comandos estandarizados en `Makefile` y el enrutamiento base de Pingap en local.

- [ ] **[Infra & Config]**
  - [ ] Crear carpetas del monorepo (`/backend`, `/frontend`, `/sql`, `/deploy`) y `.env.example` (sin secretos reales).
  - [ ] Crear `Makefile` con comandos estándar (`make up`, `make down`, `make reset-db`, `make sqlc`, `make test`, `make test-race`, `make test-db`).
  - [ ] Configurar `docker-compose.yml` base con red privada y `TZ=America/Bogota` en todos los contenedores.
  - [ ] Configurar `docker-compose.dev.yml` (puerto `5432` expuesto para DBeaver, Go con *hot-reload* `air`, **Mailpit** local para emails y volumen `/uploads` local).
  - [ ] Dejar preparado `docker-compose.prod.yml` (puerto `5432` cerrado, Pingap único expuesto `80/443`, límites RAM/CPU, `restart: unless-stopped`).
- [ ] **[Proxy - Pingap]**
  - [ ] Crear `deploy/pingap/pingap.dev.toml` enrutando peticiones locales hacia `backend:8080` con timeouts base.
- [ ] **[Test & QA]**
  - [ ] Verificar con `make up` que los contenedores dev (Postgres, Mailpit, Pingap) arrancan sin errores de red ni zona horaria (`SELECT NOW()` muestra hora Colombia `UTC-5`).

### [FEAT-00.2] Plomería Base del Backend Go (`Chi`, `pgx`, `apperrors`, `slog` y Contexto SQL)
**Descripción:** Construye el núcleo transversal del backend antes de crear módulos de negocio, estandarizando respuestas JSON, validación, logs, apagado seguro y paso de usuario hacia Postgres.

- [ ] **[Backend - Monolito Modular Go]**
  - [ ] Inicializar `go.mod`, archivo `sqlc.yaml` y configuración de entorno (`internal/config`).
  - [ ] Configurar pool de PostgreSQL (`pgxpool`) y crear helper transaccional `WithTxAndAudit(ctx, userID)` que ejecute `SET LOCAL app.current_user_id` dentro de la transacción SQL.
  - [ ] Crear paquete `internal/platform/httputil`: estructura unificada de respuestas/errores JSON (`apperrors` para mapear `400`, `401`, `403`, `404`, `409`, `422`) e integrarlo con `go-playground/validator/v10`.
  - [ ] Configurar router **Chi** con middlewares base: `RequestID`, logger estructurado (`log/slog`), `Recoverer` y CORS estricto hacia origen local de Svelte.
  - [ ] Implementar `GET /api/v1/health` (ping real a Postgres) y manejo de señales `SIGINT`/`SIGTERM` para *Graceful Shutdown*.
- [ ] **[Test & QA]**
  - [ ] Ejecutar `curl -i http://localhost:.../api/v1/health` pasando por Pingap y validar `200 OK` + cabecera `X-Request-Id`.
  - [ ] Test unitario del helper `apperrors` verificando mapeo correcto de códigos HTTP.

### [FEAT-00.3] Cimientos Frontend Svelte 5, Design System UI y Routing SPA
**Descripción:** Inicializa Svelte 5 + Tailwind 4 con la configuración estática para evitar errores 404 al recargar rutas, crea el cliente HTTP global y los componentes base reutilizables.

- [ ] **[Frontend - Svelte 5]**
  - [ ] Configurar `@sveltejs/adapter-static` en `svelte.config.js` con **`fallback: 'index.html'`** para soportar rutas dinámicas tipo `/app/clientes/5` al recargar en Cloudflare Pages.
  - [ ] Crear `src/lib/api/client.ts` (wrapper centralizado de `fetch` con `credentials: 'include'`, manejo global de errores `401/403` y parseo del formato `apperrors` de Go).
  - [ ] Crear `src/lib/utils/formatters.ts`: formateador de enteros COP (`$ 120.000`), fechas en formato Colombia (`DD/MM/YYYY`) y estado de carga.
  - [ ] Crear `src/lib/state/toast.svelte.ts` y componentes UI base en `src/lib/components/ui/` (`Button`, `Input`, `Modal`, `DataTable`, `Badge`, `ToastContainer`).
  - [ ] Crear vista mínima de prueba consultando `/api/v1/health`.
- [ ] **[Test & QA]**
  - [ ] Compilar el frontend estático (`pnpm run build`) comprobando cero errores de TypeScript/Svelte y conexión local exitosa con `/health`.

> **✅ Criterio de Aceptación (DoD - Épica 0):** Toda la plomería base corre 100% en local con un solo comando `make up`; Go, Postgres, Pingap y Svelte hablan bajo contratos estándar unificados.

---

# ÉPICA 1: CAPA DE DATOS, INTELIGENCIA SQL Y PRUEBAS DE BASE DE DATOS

### [FEAT-01.1] Esquema Base (33 Tablas), Índices y Semillas Separadas (`Prod` vs `Demo`)
**Descripción:** Carga el esquema con restricciones en Docker y separa estrictamente los datos obligatorios de arranque de los datos ficticios de prueba.

- [ ] **[DB]**
  - [ ] Colocar `01_schema.sql` (33 tablas y restricciones de integridad) en `/sql/` montado a `/docker-entrypoint-initdb.d/`.
  - [ ] Crear `02_indices.sql` (índices de búsqueda por nombre/documento, suscripciones por estado/fecha, pagos por caja/fecha, contabilidad y auditoría).
  - [ ] Crear `06_seed_prod.sql` (únicamente datos mínimos reales: 5 roles, catálogo de permisos, 1 usuario `ADMIN` raíz, métodos de pago [Efectivo, Bre-B, Nequi, Daviplata, Wompi], categorías contables, fila única `configuracion_negocio`, `parametros_sistema` 2026, secciones CMS base y plantillas de email).
  - [ ] Crear `07_seed_demo.sql` (solo para entorno dev: disciplinas MMA/BJJ/Zumba/Máquinas/Fisio, planes combinados, 10 socios ficticios, productos tienda, equipos, trabajadores de prueba).
- [ ] **[Backend - sqlc]**
  - [ ] Ejecutar `make sqlc` validando que `sqlc` reconoce las 33 tablas sin errores.
- [ ] **[Test & QA]**
  - [ ] Ejecutar `make reset-db` y validar inicialización limpia en `< 5s`.
  - [ ] Prueba SQL negativa: intentar insertar `id = 2` en `configuracion_negocio` ➔ debe fallar por `CHECK (id = 1)`.

### [FEAT-01.2] Funciones, Vistas y Procesos SQL
**Descripción:** Implementa las funciones de calendario gregoriano real, generación atómica de consecutivos, cálculos base de nómina/prima y las 7 vistas optimizadas para reportes.

- [ ] **[DB]**
  - [ ] Crear `03_funciones_procesos.sql`: función calendario `calcular_fecha_vencimiento` (Feb 28/29 ➔ `dia_corte = 28`, bisiestos y `min(dia_corte, fin_mes)`), generador atómico de consecutivos (`REC-`), cálculo preliminar nómina/prima y procesos atómicos diarios.
  - [ ] Crear `04_vistas.sql`: las 7 vistas (Landing pública, Socios/Suscripciones con días restantes, Arqueo de Caja, Balance Contable, Stock Crítico, Resumen Nómina, Inventario General Activos).
- [ ] **[Test & QA]**
  - [ ] Ejecutar script de pruebas SQL sobre `calcular_fecha_vencimiento`: validar 28 feb, 29 feb bisiesto, 30 ene ➔ feb ➔ mar 30, 31 ene ➔ feb ➔ mar 31 ➔ abr 30.
  - [ ] Consultar las 7 vistas contra `07_seed_demo.sql` verificando tiempos `< 10 ms`.

### [FEAT-01.3] Triggers de Integridad, Auditoría Context-Aware y Contabilidad Automática
**Descripción:** Implementa los triggers que blindan la bitácora, evitan borrados financieros, sincronizan contabilidad y protegen el pase de prueba gratuito único.

- [ ] **[DB]**
  - [ ] Crear `05_triggers.sql`:
    - Trigger genérico de auditoría leyendo `NULLIF(current_setting('app.current_user_id', true), '')::BIGINT` para guardar quién hizo el cambio en `JSONB` (soportando `NULL` cuando sea proceso automático).
    - Triggers de inmutabilidad (bloquear `UPDATE`/`DELETE` en `auditoria_bitacora`, `inventario_movimientos`, `activos_novedades`, y bloquear `DELETE` en finanzas).
    - Triggers de integración contable automática (Pago `APROBADO`/`ANULADO` y Nómina `PAGADA` ➔ `movimientos_contables`).
    - Triggers de normalización `dia_corte` (Feb 28/29 ➔ 28) y bloqueo de segunda prueba gratis por cliente.
- [ ] **[Test & QA]**
  - [ ] Suite automatizada `make test-db` probando: `SET LOCAL app.current_user_id = '1'` + `UPDATE` plan ➔ registra `usuario_id = 1` en auditoría; intento de `DELETE` en `pagos_recibos` ➔ falla; 2da prueba gratis al mismo cliente ➔ bloqueada; `stock_actual = -1` ➔ bloqueado.

> **✅ Criterio de Aceptación (DoD - Épica 1):** Script completo (`01` a `07`) carga limpio desde cero; el 100% de las pruebas de triggers, calendario e integridad en `make test-db` pasan.

---

# ÉPICA 2: SEGURIDAD, CONFIGURACIÓN MAESTRA Y TABLEROS DE INICIO

### [FEAT-02.1] Autenticación, Sesiones HTTP-Only y Middlewares RBAC
**Descripción:** Implementa el sistema de login/logout seguro con Argon2id y JWT en cookies HTTP-Only, junto con la protección de rutas por rol tanto en Go como en Svelte.

- [ ] **[DB]**
  - [ ] Crear `queries/seguridad.sql` para consultar usuario por email y cargar sus permisos por rol.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Platform (Auth):* Hashing/verificación `argon2id`, generación y validación de tokens JWT.
  - [ ] *Platform (Middleware):* `RequireAuth` (lee cookie, inyecta `userID` y `rol` en `context.Context`) y `RequireRole` / `RequirePermission`.
  - [ ] *Module (`seguridad`):* `POST /api/v1/auth/login` (emite cookie `HttpOnly`, `SameSite=Lax`), `POST /auth/logout` y `GET /auth/me`.
- [ ] **[Frontend - Svelte 5]**
  - [ ] *API & State:* `auth.api.ts` y `session.svelte.ts`.
  - [ ] *UI/Router:* Vista `/login` con validación y Layout protegido `/app` con Sidebar dinámico filtrado según el rol autenticado.
- [ ] **[Test & QA]**
  - [ ] Unit tests Go: hashing `argon2id` y rechazo de JWT adulterado o expirado.
  - [ ] `curl`: `POST /auth/login` guardando cookie (`-c cookies.txt`), verificar flag `HttpOnly` y recibir `401` al llamar `/auth/me` sin cookie.

### [FEAT-02.2] Jerarquía de Usuarios, Matriz de Permisos y Visor de Auditoría
**Descripción:** Permite crear y gestionar cuentas respetando estrictamente la jerarquía de roles, editar permisos y consultar la bitácora inmutable en JSON.

- [ ] **[DB]**
  - [ ] Ampliar `queries/seguridad.sql` con CRUD de `usuarios`, `roles_permisos` y consulta paginada/filtrada de `auditoria_bitacora`.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`seguridad`):* Endpoints `/usuarios` (validando en `service.go` que solo `ADMIN` crea `RECEPCION`/`CONTADOR`, y `ADMIN`/`RECEPCION` crean `ENTRENADOR`/`SOCIO`), `GET/PUT /roles` y `GET /auditoria` (solo `ADMIN`).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Pantalla de gestión de cuentas (ocultando/bloqueando roles no permitidos según el usuario logueado) y Visor de Auditoría con comparador visual de JSON (`antes` vs `después`).
- [ ] **[Test & QA]**
  - [ ] `curl`: verificar `403 Forbidden` si `RECEPCION` intenta crear otra `RECEPCION`, cambiar un rol superior o leer `/auditoria`.

### [FEAT-02.3] Configuración Maestra (`id=1`), Parámetros Anuales y Carga de Archivos
**Descripción:** Gestiona la tabla solitaria del gimnasio, los parámetros legales anuales y el almacenamiento local seguro de imágenes en el disco del VPS.

- [ ] **[DB]**
  - [ ] Crear `queries/configuracion.sql` para `configuracion_negocio` y `parametros_sistema`.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Platform (Storage):* Puerto `FileStorage` + adaptador local `/app/uploads` validando tamaño máximo y *magic bytes* reales (solo PNG/JPG/WEBP).
  - [ ] *Module (`configuracion`):* Endpoints `GET/PUT /configuracion/negocio`, `POST .../logo` y `GET/POST/PATCH /configuracion/parametros`.
- [ ] **[Frontend - Svelte 5]**
  - [ ] *State & UI:* `gymConfig.svelte.ts` + pantalla de Configuración Maestra (datos del gym y logo) y pestaña de Parámetros Anuales (SMMLV, auxilio, porcentajes, días alerta, valor inscripción).
- [ ] **[Test & QA]**
  - [ ] Verificar en auditoría el registro de cambios en `parametros_sistema`.
  - [ ] `curl`: intentar subir un archivo `.sh` o `.html` renombrado a `.jpg` en `/logo` ➔ debe devolver `400 Bad Request`.

### [FEAT-02.4] Tableros de Inicio (Dashboards KPI por Rol)
**Descripción:** Provee la pantalla inicial de aterrizaje dentro de `/app` personalizada con métricas clave y accesos rápidos según el rol que inicia sesión.

- [ ] **[DB]**
  - [ ] Crear `queries/dashboard.sql` consultando métricas resumidas del día (estado caja actual, socios activos/por vencer, productos con stock bajo).
- [ ] **[Backend - Monolito Modular]**
  - [ ] Implementar endpoint `GET /api/v1/dashboard/resumen` devolviendo datos filtrados según el rol del JWT (`ADMIN`/`RECEPCION`, `CONTADOR`, `ENTRENADOR`, `SOCIO`).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Pantalla `/app` (Home) con tarjetas KPI limpias (formato COP) y atajos rápidos según perfil.
- [ ] **[Test & QA]**
  - [ ] Verificar vía `curl` y navegador que cada uno de los 5 roles visualiza únicamente sus indicadores permitidos sin fuga de datos financieros al `ENTRENADOR` o `SOCIO`.

> **✅ Criterio de Aceptación (DoD - Épica 2):** Login dual/roles operativos en local, auditoría registrando el `usuario_id` real vía `SET LOCAL`, parámetros 100% editables sin código y Dashboards iniciales funcionando.

---

# ÉPICA 3: CATÁLOGO DE SERVICIOS, SOCIOS Y SUSCRIPCIONES

### [FEAT-03.1] Disciplinas, Planes Combinados y Alzas Programadas
**Descripción:** Administra áreas del gimnasio, arma planes simples o híbridos (múltiples disciplinas con detalle informativo de frecuencia) y programa aumentos futuros sin afectar el historial.

- [ ] **[DB]**
  - [ ] Crear `queries/catalogo.sql` para `disciplinas`, `planes`, `plan_disciplinas` y `planes_historial_precios`.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`catalogo`):* Endpoints `/disciplinas`, `/planes` (validando reglas de `PERIODO`, `SESIONES`, `PRUEBA`) y `/planes/{id}/precios-programados`.
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Gestión de disciplinas, constructor visual de planes/combos y modal de programación de alzas futuras.
- [ ] **[Test & QA]**
  - [ ] Tests unitarios/integración validando inmutabilidad de precios históricos y validación de modalidades (`PRUEBA` solo con precio `0`).

### [FEAT-03.2] Gestión de Socios y Cumplimiento Ley 1581 (Habeas Data)
**Descripción:** Registra socios presencialmente validando cédula única, aceptación obligatoria de tratamiento de datos, subida de foto y borrado lógico.

- [ ] **[DB]**
  - [ ] Crear `queries/clientes.sql` con búsqueda por cédula/nombre y filtros activos.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`clientes`):* CRUD `/clientes` exigiendo `habeas_data_aceptado_en`, validación de unicidad, subida de foto (`/foto`) con `FileStorage` y *Soft Delete*.
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Directorio y buscador instantáneo de socios, formulario con checkbox obligatorio de Ley 1581, captura/subida de foto y ficha de historial.
- [ ] **[Test & QA]**
  - [ ] `curl`: validar error `422` sin `habeas_data`, `409 Conflict` con cédula duplicada, y persistencia de la foto tras reiniciar contenedores.

### [FEAT-03.3] Suscripciones, Regla Febrero (`dia_corte`), Reingresos y Cron Diario
**Descripción:** Conecta socios con planes cobrando inscripción opcional + mes por adelantado, aplica el algoritmo de corte real para febrero/bisiestos, soporta reingresos sin mora y automatiza vencimientos diarios.

- [ ] **[DB]**
  - [ ] Crear `queries/suscripciones.sql` integrando `calcular_fecha_vencimiento` y vistas de estado.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`suscripciones`):* Asignación inicial, `POST .../renovar`, lógica de **reingreso** (sin deuda retroactiva ni doble prueba gratis).
  - [ ] *Platform (Scheduler):* Integrar **`robfig/cron/v3`** ejecutando cada medianoche (`00:01 America/Bogota`) la actualización automática de estados (`POR_VENCER`, `VENCIDA`) y la aplicación de alzas programadas (`00:05`).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Panel de suscripciones, alertas de vencimiento, botones de asignar, renovar y reingreso.
- [ ] **[Test & QA]**
  - [ ] **Tests unitarios exhaustivos (`go test`):** Probar `dia_corte` en 28 feb, 29 feb bisiesto, 30 ene ➔ feb ➔ mar 30, 31 ene ➔ feb ➔ mar 31 ➔ abr 30, reingreso tras 2 meses vencido y bloqueo de 2da prueba gratis.

> **✅ Criterio de Aceptación (DoD - Épica 3):** Lógica de fechas calendario y reingresos probada al 100% con tests unitarios; job diario verificado en local cambiando estados y precios programados.

---

# ÉPICA 4: INVENTARIO, CAJA/POS Y PORTAL DEL SOCIO (WOMPI)

### [FEAT-04.1] Inventario de Activos Fijos del Gym y Bitácora de Novedades
**Descripción:** Controla máquinas e implementos por categoría y ubicación física (independientes de disciplinas), manteniendo la cantidad actual limpia y trazando pérdidas, daños o conteos generales en su bitácora.

- [ ] **[DB]**
  - [ ] Crear `queries/activos.sql` para `categorias_activos`, `ubicaciones_gym`, `activos_equipos` y `activos_novedades`.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`inventario`):* Endpoints de categorías, ubicaciones, CRUD básico de activos y registro transaccional atómico de novedades (actualizando `cantidad` y guardando `cantidad_anterior`/`cantidad_nueva`).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Vista de Inventario General de Activos (filtrable por ubicación/categoría) y modal de registro de novedades (compra, mantenimiento, daño, pérdida, inventario general).
- [ ] **[Test & QA]**
  - [ ] `curl`: registrar pérdida de 1 equipo sobre 5 ➔ verificar que `activos_equipos.cantidad = 4` y que `activos_novedades` no permite `UPDATE`/`DELETE`.

### [FEAT-04.2] Inventario Comercial de Tienda (Productos y Movimientos)
**Descripción:** Administra el catálogo vendible en mostrador (bebidas, suplementos, implementos, *Gis*) con costo, precio, stock mínimo y registro de compras, daños o robos.

- [ ] **[DB]**
  - [ ] Crear `queries/productos.sql` para `categorias_productos`, `productos` e `inventario_movimientos`.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`inventario`):* CRUD categorías/productos, filtro de stock crítico y registro de movimientos (`ENTRADA_COMPRA`, `SALIDA_DANO`, `SALIDA_PERDIDA_ROBO`, `VENCIMIENTO`, `AJUSTE`).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Catálogo de tienda con indicadores de stock bajo y modal de entrada de mercancía / reporte de merma o robo.
- [ ] **[Test & QA]**
  - [ ] `curl`: registrar robo de 2 productos y verificar descuento exacto de `stock_actual` sin generar ingreso de caja.

### [FEAT-04.3] Control de Caja Diaria (Apertura, Arqueo y Cierre)
**Descripción:** Exige apertura de turno con base en efectivo y calcula el arqueo diario detallando efectivo esperado y cada transferencia Bre-B/Nequi por número de referencia.

- [ ] **[DB]**
  - [ ] Crear `queries/cajas.sql` apoyado en la vista de Arqueo de Caja.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`pagos`):* `GET /cajas/actual`, `POST /cajas/apertura` (bloqueando 2 cajas abiertas simultáneas por el mismo turno/mostrador), `GET /cajas/{id}/arqueo` y `POST /cajas/{id}/cierre`.
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Pantalla de Apertura de Caja y pantalla de Arqueo/Cierre mostrando listado exacto de referencias de transferencia para conciliar contra el celular del dueño.
- [ ] **[Test & QA]**
  - [ ] `curl`: intentar abrir segunda caja estando una abierta (`409 Conflict`); verificar cálculo exacto de diferencia (sobrante/faltante) en enteros COP.

### [FEAT-04.4] Venta Rápida (POS Mostrador), Pagos Bre-B/Efectivo y PDF Opcional
**Descripción:** Permite cobrar suscripciones y productos en mostrador en un solo paso sin carrito e-commerce, descontando stock concurrentemente, generando recibo PDF solo bajo demanda y permitiendo anulaciones auditadas.

- [ ] **[DB]**
  - [ ] Crear `queries/pagos.sql` con bloqueo por fila (`SELECT ... FOR UPDATE`) en `productos` para compras concurrentes.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Platform (PDF):* Crear puerto `ReceiptGenerator` y adaptador con **`maroto` v2** (Go puro, layout limpio, enteros COP).
  - [ ] *Module (`pagos`):* `POST /pagos` atómico (valida caja abierta, exige referencia en Bre-B/Nequi/Daviplata, descuenta stock, activa suscripción), `GET /pagos/{id}/pdf` bajo demanda y `POST /pagos/{id}/anular` (solo `ADMIN`).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Pantalla ágil **Mostrador POS** (selección rápida de productos y/o suscripción, total en vivo, método de pago y botón opcional *"Descargar PDF"*).
- [ ] **[Test & QA]**
  - [ ] **Test de Concurrencia (`go test -race`):** 20 goroutines intentando comprar al tiempo el último producto (`stock_actual = 1`) ➔ exactamente 1 éxito, 19 `409 Conflict`, stock final = `0`.
  - [ ] `curl`: cobro sin caja abierta (`409`), Bre-B sin referencia (`422`), anulación por `RECEPCION` (`403`), descarga PDF (`Content-Type: application/pdf`).

### [FEAT-04.5] Portal del Socio y Pagos Online con Wompi Sandbox (Webhook + Túnel + SSE)
**Descripción:** Habilita el autogestor del `SOCIO` para revisar su plan/compras, cambiar de plan y pagar online con Wompi Sandbox recibiendo confirmación en tiempo real por SSE.

- [ ] **[Backend - Monolito Modular]**
  - [ ] *Platform (Payments):* Puerto `PaymentGateway` + `WompiAdapter` (cálculo de firma de integridad y validación SHA-256 de eventos).
  - [ ] *Module (`pagos` & `suscripciones`):* Rutas `/mi-portal/*` aisladas por JWT del socio, `POST /webhooks/wompi` idempotente y stream **SSE** `GET /pagos/{id}/eventos`.
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Módulo `portal-socio` (vigencia, historial de compras y PDFs, cambio de plan y checkout Wompi escuchando SSE para actualizar estado al instante).
- [ ] **[Test & QA]**
  - [ ] Crear script local simulador de Webhook Wompi firmado con SHA-256 y enviar el mismo evento 3 veces seguidas ➔ verificar idempotencia total (1 recibo, 1 extensión).
  - [ ] Levantar túnel temporal local (`cloudflared tunnel` / `ngrok`) para probar un pago real end-to-end contra la nube de **Wompi Sandbox** llegando a nuestro `localhost`.
  - [ ] `curl`: probar webhook con firma falsa (`401/403`) y prueba IDOR entre `SOCIO A` y recibo de `SOCIO B` (`403/404`).

> **✅ Criterio de Aceptación (DoD - Épica 4):** Concurrencia de inventario probada con `-race`, PDF bajo demanda funcionando, Arqueo cuadrado al peso COP y Wompi Sandbox validado vía túnel real contra local.

---

# ÉPICA 5: EQUIPO HUMANO, NÓMINA COLOMBIA, CONTABILIDAD E INFORMES

### [FEAT-05.1] Gestión de Personal, Tarifas y Control de Turnos / Ausencias
**Descripción:** Administra el directorio unificado de trabajadores (con vínculo opcional a login), asegura que solo el `ADMIN` fije tarifas y registra turnos trabajados o ausencias no remuneradas.

- [ ] **[DB]**
  - [ ] Crear `queries/personal.sql` para `trabajadores` y `trabajador_turnos`.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`personal`):* CRUD `/trabajadores` (aprobación de tarifa exclusiva `ADMIN`) y endpoints `/turnos` (turnos trabajados y ausencias que afectan prima).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Directorio de trabajadores (vinculación laboral `CONTRATO_LABORAL` vs `PRESTACION_SERVICIOS`) y registro/calendario de turnos y novedades.
- [ ] **[Test & QA]**
  - [ ] `curl`: verificar `403` si `RECEPCION` o `ENTRENADOR` intenta modificar una tarifa salarial.

### [FEAT-05.2] Motor de Nómina / Prima (Ley Colombia) y Portal del Entrenador
**Descripción:** Calcula liquidaciones y prima proporcional leyendo exclusivamente parámetros anuales de DB, registra pagos generando egreso contable automático y expone la vista aislada al trabajador.

- [ ] **[DB]**
  - [ ] Ampliar `queries/personal.sql` para `nomina_liquidaciones` y vista Resumen Nómina.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`personal`):* Motor de cálculo Colombia (`POST /nomina/previsualizar`, `POST /nomina`) parametrizado desde `parametros_sistema`, `POST /nomina/{id}/pagar` y ruta aislada `GET /mi-nomina/resumen` (`ENTRENADOR`).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Pantalla de previsualización y pago de nómina (con comprobante y trazabilidad) y panel aislado del `ENTRENADOR` (sus horas, acumulado mensual y estado `PENDIENTE`/`PAGADO`).
- [ ] **[Test & QA]**
  - [ ] **Tests unitarios Go:** Probar trabajador con 1 SMMLV vs 3 SMMLV (auxilio transporte), ausencia no remunerada reduciendo la Prima proporcionalmente, y contratista `PRESTACION_SERVICIOS` con `$0` de prima y deducciones.
  - [ ] `curl`: `ENTRENADOR` intentando consultar liquidaciones de otro trabajador (`403`).

### [FEAT-05.3] Libro Contable e Informes Exportables (PDF / CSV)
**Descripción:** Expone el libro diario alimentado automáticamente por Pagos y Nómina, permite egresos manuales y genera reportes filtrables descargables en PDF y CSV compatible con Excel.

- [ ] **[DB]**
  - [ ] Crear `queries/contabilidad.sql` y `queries/informes.sql` sobre las vistas de balance, socios, inventario y nómina.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`contabilidad`):* CRUD categorías dinámicas, libro diario, registro/anulación de egresos manuales y balance neto en enteros COP.
  - [ ] *Module (`informes`):* `GET /informes/{tipo}` con exportadores a JSON, PDF (`maroto`) y CSV (`encoding/csv` con **BOM UTF-8**).
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Libro diario contable, balance visual (también accesible solo lectura para `CONTADOR`) y Centro de Informes con filtros y botones de descarga.
- [ ] **[Test & QA]**
  - [ ] `curl`: validar que `CONTADOR` recibe `403` en todo `POST/PATCH/DELETE` y descargar CSV verificando correcta codificación UTF-8 de tildes.

> **✅ Criterio de Aceptación (DoD - Épica 5):** Nómina parametrizada validada con tests unitarios de ley colombiana; balance contable 100% cuadrado con Pagos y Nómina.

---

# ÉPICA 6: VITRINA PÚBLICA VIVA (CMS) Y NOTIFICACIONES EMAIL

### [FEAT-06.1] Portal Público Dinámico y Editor Visual CMS (Sin Código)
**Descripción:** Construye la Landing Page pública 100% alimentada por base de datos y el editor administrativo para cambiar textos, fondos y carrusel de fotos sin tocar código.

- [ ] **[DB]**
  - [ ] Crear `queries/cms.sql` consultando `landing_secciones`, `landing_galeria`, `configuracion_negocio` y planes visibles.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Module (`configuracion`):* Endpoints `/cms/secciones`, subida de fondos y `POST/PATCH/DELETE /cms/galeria` en disco local + `GET /api/v1/public/landing`.
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views (Bloque 1):* Landing `/` 100% dinámica (Hero, tren/carrusel de fotos, disciplinas, planes `visible_en_web`, botón Login).
  - [ ] *UI/Views (Bloque 2):* Editor CMS visual para `ADMIN` (editar textos, colores/fondos, subir/reordenar/eliminar fotos).
- [ ] **[Test & QA]**
  - [ ] Prueba E2E local: cambiar texto y subir foto de competencia desde panel Admin ➔ recargar `/` y confirmar reflejo inmediato.

### [FEAT-06.2] Automatización de Notificaciones y Campañas por Email
**Descripción:** Envía alertas automáticas diarias por vencimiento/por vencer evitando duplicados y permite lanzar campañas promocionales con plantillas editables desde DB.

- [ ] **[DB]**
  - [ ] Crear `queries/notificaciones.sql` para `plantillas_email` y `notificaciones_historial`.
- [ ] **[Backend - Monolito Modular]**
  - [ ] *Platform (Mailer):* Puerto `EmailSender` + adaptador **`go-mail`** (conectado a Mailpit en dev y SMTP/Resend en prod).
  - [ ] *Module (`notificaciones`):* Cron diario 8:00 AM (`robfig/cron/v3`, `America/Bogota`) para avisos sin repetir envíos ya registrados, CRUD de plantillas y `POST /notificaciones/campanas`.
- [ ] **[Frontend - Svelte 5]**
  - [ ] *UI/Views:* Editor de plantillas HTML, visor de historial de envíos y lanzador de campañas promocionales.
- [ ] **[Test & QA]**
  - [ ] Correr job diario dos veces seguidas contra **Mailpit** local ➔ confirmar recepción en 1ra corrida y `0` correos duplicados en la 2da corrida.

> **✅ Criterio de Aceptación (DoD - Épica 6):** El software está 100% funcional en entorno local; cero textos o fotos quemados en Landing; correos verificados en Mailpit.

---

# ÉPICA 7: HARDENING, ESTRÉS, FUGAS, OWASP Y DESPLIEGUE A PRODUCCIÓN

### [FEAT-07.1] Pruebas de Estrés, Fugas de Memoria y Mitigación Anti-DDoS
**Descripción:** Somete el sistema completo a carga pesada sostenida, perfilado de memoria/goroutines y simulación de ataques de inundación antes de publicarlo en internet.

- [ ] **[Proxy - Pingap]**
  - [ ] Configurar `deploy/pingap/pingap.prod.toml` con *Rate Limiting* en memoria para `/auth/login` y general `/api/v1/*`, `max_body_size` y timeouts anti-Slowloris.
- [ ] **[Backend - Go]**
  - [ ] Habilitar `net/http/pprof` únicamente en perfil de prueba interna para inspección.
- [ ] **[Test & QA (Estrés, Memoria & DDoS)]**
  - [ ] **Estrés (`k6` / `oha`):** Crear script de carga contra `/public/landing`, búsquedas y transacciones POS (100–500 req/s) verificando P95 `< 150 ms` y `0%` errores.
  - [ ] **Fugas de Memoria (`pprof`):** Ejecutar carga continua de 20–30 minutos (incluyendo generación repetida de PDFs y SSE); inspeccionar heap y goroutines con `go tool pprof` y `docker stats` confirmando memoria plana en Pingap y regreso a línea base en Go.
  - [ ] **DDoS / Flood:** Lanzar ráfaga agresiva con `oha`/`k6` comprobando que **Pingap** rechaza con `429 Too Many Requests` antes de afectar a Go o Postgres.

### [FEAT-07.2] Auditoría OWASP Top 10 API y Endurecimiento por Contenedor
**Descripción:** Asegura cada imagen Docker con privilegios mínimos, escanea vulnerabilidades conocidas y ejecuta pruebas de penetración OWASP.

- [ ] **[Infra & Seguridad por Contenedor]**
  - [ ] *Contenedor Pingap:* Usuario no-root, puertos expuestos únicamente `80/443`, cabeceras `HSTS`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY` y ocultar versión.
  - [ ] *Contenedor Go:* Dockerfile multi-stage hacia imagen mínima (`distroless`/`alpine`), usuario no-root, `cap_drop: ALL`, `read_only: true` (excepto `/app/uploads`) y `pprof` deshabilitado en producción.
  - [ ] *Contenedor PostgreSQL:* Puerto `5432` cerrado hacia el exterior, credenciales fuertes en `.env`.
  - [ ] *Escaneo CVE:* Ejecutar `trivy image` (o `docker scout cves`) sobre los 3 contenedores confirmando **0 CVEs Críticos/Altos**.
- [ ] **[Test & QA (OWASP Top 10)]**
  - [ ] Ejecutar **OWASP ZAP** y pruebas manuales con `curl`: BOLA/IDOR entre socios, payloads SQLi contra `sqlc`, XSS en CMS/nombres, subida maliciosa de archivos y verificación de CORS estricto.

### [FEAT-07.3] Despliegue Real a Producción (OCI + Cloudflare Pages + CI/CD + Backups)
**Descripción:** Puesta en marcha definitiva del sistema completo, auditado y sin páginas rotas en Oracle Cloud, Cloudflare Pages y GitHub Actions.

- [ ] **[Infra & DevOps]**
  - [ ] Aprovisionar instancia Ubuntu ARM en **Oracle Cloud (OCI)** abriendo únicamente puertos `80` y `443` en Security Lists y firewall.
  - [ ] Configurar DNS en Cloudflare (`tudominio.com` ➔ Cloudflare Pages; `api.tudominio.com` ➔ IP VPS OCI) y SSL real en Pingap (ACME Let's Encrypt u Origin CA Cloudflare).
  - [ ] Configurar `.github/workflows/deploy.yml`: correr tests Go (`-race`), desplegar estático Svelte a **Cloudflare Pages** con URL de producción, y desplegar por SSH (`docker-compose.prod.yml`) en OCI.
  - [ ] Configurar `cron` en host OCI para backup diario comprimido (`pg_dump` + `/uploads`) con rotación de los últimos 7 días.
- [ ] **[Test & QA (Producción)]**
  - [ ] *Smoke Test* E2E sobre dominio real HTTPS: validar candado SSL verde, `nmap` externo mostrando solo `80/443`, Landing dinámica, Login de los 5 roles, POS, descarga PDF y Wompi Sandbox.

> **✅ Criterio de Aceptación Final del Proyecto:** Sistema íntegro y verificado en producción; 0 CVEs críticos en contenedores; 0 fugas de memoria; protección `429` anti-DDoS activa y 0 vulnerabilidades OWASP críticas.

