# ESPECIFICACION.md — apex-gym-erp

Especificación técnica, funcional, de reglas de negocio, API REST y capa de datos para el ERP operativo y Landing CMS dinámica de centros deportivos multidisciplinarios y academias de combate (Colombia).

---

## 1. Arquitectura y Stack Tecnológico

### 1.1 Topología de Despliegue: Semi-Modular (Online / Web-First)
- **Capa 1 (Frontend Estático):** Svelte 5 (Runes) + Tailwind CSS 4 compilado con `@sveltejs/adapter-static` (`fallback: 'index.html'`) y desplegado en **Cloudflare Pages** (únicamente en Épica 7).
- **Capa 2 (VPS en Docker Compose):**
  - **Proxy Inverso / Gateway:** **Pingap** (Rust / motor Pingora). Único servicio expuesto a internet (`80/443`). Provee terminación SSL (ACME Let's Encrypt u Origin CA Cloudflare), cabeceras de seguridad y *Rate Limiting* en memoria.
  - **Backend API:** **Go (Golang)** binario nativo compilado. Puerto interno `:8080` (0 ms de latencia frente a Postgres).
  - **Persistencia:** **PostgreSQL** en red privada Docker (puerto `5432` cerrado en producción), inicializado vía `/docker-entrypoint-initdb.d/`, más almacenamiento de archivos en volumen local del VPS (`/app/uploads`).

### 1.2 Arquitectura Interna del Software
- **Backend (Monolito Modular + Hexagonal Ligero en fronteras externas):**
  - Módulos aislados por dominio bajo `backend/internal/modules/<modulo>/` (`handler.go`, `service.go`, `dto.go`).
  - Infraestructura y Puertos/Adaptadores bajo `backend/internal/platform/`:
    - `database` (`pgx/v5` + `sqlc` + helper `WithTxAndAudit` usando `SET LOCAL app.current_user_id`).
    - `auth` (JWT en Cookies `HttpOnly`/`Secure`/`SameSite=Lax` + `argon2id`).
    - `payments` (`PaymentGateway` ➔ `WompiAdapter`).
    - `mailer` (`EmailSender` ➔ `go-mail` hacia Mailpit en dev / SMTP o Resend en prod).
    - `pdf` (`ReceiptGenerator` ➔ `maroto v2`).
    - `storage` (`FileStorage` ➔ disco local VPS con validación de *magic bytes*).
    - `scheduler` (`robfig/cron/v3` en zona horaria `America/Bogota`).
- **Frontend (Modular por Features en Svelte 5):**
  - `src/lib/api/` (cliente `fetch` centralizado con manejo global de 401/403).
  - `src/lib/state/` (estado reactivo con Runes `.svelte.ts`: sesión, config global, toasts).
  - `src/lib/components/ui/` (Design System compartido) y `src/lib/utils/` (formateadores COP/fechas).
  - `src/lib/modules/` (espejo de los módulos del backend) y `src/routes/` (guardias por rol).

### 1.3 Exclusiones Intencionales
- Sin `goose` (esquema nativo en `/sql/`), sin Redis, sin buckets externos (S3/R2/Drive), sin microservicios, sin backend Node/V8, sin carnets/escáneres QR de asistencia, sin bots de WhatsApp y sin auto-registro público anónimo en Landing.

---

## 2. Bloques, Módulos y Roles

### 2.1 Bloques Funcionales
- **Bloque 1 — Portal Público (Landing Page):** Vitrina informativa 100% dinámica (textos, fondos, carrusel de fotos, disciplinas y planes `visible_en_web = true`) + botón de Login. Sin inscripción ni checkout anónimo.
- **Bloque 2 — Sistema Interno (ERP) + Portal del Socio:**
  1. `seguridad`: Autenticación, cuentas, RBAC, jerarquía de creación y visor de auditoría.
  2. `catalogo`: Disciplinas, planes simples/combinados, modalidades y alzas programadas.
  3. `clientes`: Socios, documento único, Ley 1581 (Habeas Data), foto y *Soft Delete*.
  4. `suscripciones`: Puente cliente-plan, `dia_corte`, reingresos y Portal del Socio (`SOCIO`).
  5. `pagos`: POS mostrador (sin carrito), Bre-B/Nequi/Efectivo, Caja/Arqueo, PDF opcional y Wompi Sandbox (Webhooks + SSE).
  6. `personal`: Directorio unificado de trabajadores, turnos/ausencias, nómina/prima Colombia y Portal Entrenador (`ENTRENADOR`).
  7. `inventario`: Activos fijos (desacoplados por categoría/ubicación + novedades) y Tienda comercial (productos + movimientos).
  8. `contabilidad`: Ingresos/egresos automáticos, gastos manuales y balance neto.
  9. `informes`: Consultas solo lectura sobre vistas y exportación JSON/PDF/CSV (BOM UTF-8).
  10. `configuracion`: Tabla maestra única (`id = 1`), parámetros anuales de ley y CMS Landing sin código.
  11. `notificaciones`: Envío automático diario (`POR_VENCER`/`VENCIDA`) y campañas promocionales solo por Email.

### 2.2 Roles y Jerarquía Estricta
- **5 Roles:** `ADMIN`, `RECEPCION`, `ENTRENADOR`, `CONTADOR`, `SOCIO`.
- **Jerarquía de creación y permisos:**
  - Solo `ADMIN` crea cuentas `RECEPCION` y `CONTADOR`, aprueba/modifica tarifas de trabajadores, anula recibos, edita CMS/Parámetros y consulta `auditoria_bitacora`.
  - `ADMIN` y `RECEPCION` crean cuentas `ENTRENADOR` y `SOCIO`.
  - `ENTRENADOR` solo visualiza sus turnos, horas acumuladas y trazabilidad de su pago (`PENDIENTE`/`PAGADO`).
  - `CONTADOR` tiene acceso estricto de **solo lectura** a pagos, nómina, contabilidad e informes (`403` en todo `POST/PATCH/PUT/DELETE`).
  - `SOCIO` visualiza su vigencia, historial de compras/recibos PDF, puede cambiar de plan y pagar renovaciones vía Wompi Sandbox.

---

## 3. Requerimientos Funcionales y No Funcionales

### 3.1 Requerimientos Funcionales (RF)
- **RF-01:** Portal público dinámico gobernado por BD/CMS sin auto-inscripción anónima.
- **RF-02:** Autenticación JWT en cookies `HttpOnly`, aislamiento por 5 roles y jerarquía de creación.
- **RF-03:** Bitácora de auditoría inmutable (`JSONB` antes/después) consultable por `ADMIN`.
- **RF-04:** Disciplinas y planes combinados bajo 3 modalidades (`PERIODO`, `SESIONES`, `PRUEBA` única por documento).
- **RF-05:** Programación de alzas futuras de tarifa con inmutabilidad histórica.
- **RF-06:** Registro presencial de socios con cédula única, foto local, Habeas Data obligatorio (Ley 1581) y *Soft Delete*.
- **RF-07:** Suscripciones con inscripción opcional + primer periodo adelantado, aritmética de calendario real (`dia_corte`) y reingresos sin mora retroactiva.
- **RF-08:** Portal del Socio (vigencia, historial, PDFs, cambio de plan y pago Wompi).
- **RF-09:** Apertura obligatoria de caja, venta rápida POS (sin carrito), efectivo y Bre-B/Nequi/Daviplata con referencia obligatoria, y recibo PDF bajo demanda.
- **RF-10:** Webhooks Wompi con firma SHA-256, idempotencia, confirmación SSE en vivo y anulación auditada por `ADMIN`.
- **RF-11:** Arqueo y cierre de caja diario detallando efectivo esperado, listado de referencias de transferencias y diferencia física.
- **RF-12:** Contabilidad operativa automática (ingresos desde Pagos, egresos desde Nómina) + gastos manuales.
- **RF-13:** Personal, turnos/ausencias, nómina y prima colombiana parametrizada + vista del entrenador.
- **RF-14:** Inventario separado en Activos Fijos (solo cantidad actual + novedades) y Productos de Tienda (stock mínimo + movimientos por venta/compra/daño/robo).
- **RF-15:** Informes filtrables de solo lectura exportables a PDF y CSV.
- **RF-16:** Tabla maestra única, parámetros legales anuales y editor CMS visual de la Landing.
- **RF-17:** Notificaciones automatizadas por Email (alertas diarias y campañas) evitando duplicados en historial.

### 3.2 Requerimientos No Funcionales (RNF)
- **RNF-01 (Rendimiento):** Binarios nativos Go + Pingap (< 100 MB RAM conjunta en reposo), latencia P95 < 150 ms, 0 ms internos Go-Postgres.
- **RNF-02 (Edge):** Frontend estático Svelte 5 servido desde Cloudflare Pages CDN en producción.
- **RNF-03 (Seguridad Red):** TLS/HTTPS en Pingap (único expuesto 80/443); Postgres (`5432`) cerrado al público.
- **RNF-04 (Criptografía):** Cookies `HttpOnly`/`Secure`/`SameSite=Lax`, `argon2id`, firma SHA-256 en Wompi, *Rate Limiting* anti-DDoS en Pingap.
- **RNF-05 (Concurrencia ACID):** Bloqueo por fila (`SELECT ... FOR UPDATE`) impidiendo `stock_actual < 0`.
- **RNF-06 (Idempotencia e Inmutabilidad):** Índice único parcial para webhooks Wompi; bloqueo contra `UPDATE`/`DELETE` en bitácoras y finanzas.
- **RNF-07 (Zero Hardcoding):** Parámetros y textos en BD; secretos en `.env`.
- **RNF-08 (Mantenibilidad):** Monolito Modular + `sqlc` tipado en compilación.
- **RNF-09 (Localización Colombia):** Montos enteros en COP (`BIGINT`/`int64`, cero decimales) y zona horaria `America/Bogota` (`UTC-5`) en todos los contenedores.
- **RNF-10 (Paridad y CI/CD):** Docker Compose (`dev` vs `prod`), inicialización nativa `/docker-entrypoint-initdb.d/` y GitHub Actions.
- **RNF-11 (Usabilidad):** Responsivo en Landing/Portal Socio y ágil en teclado/ratón para Mostrador POS.

---

## 4. Reglas de Negocio Críticas

1. **Regla Exacta del `dia_corte` (Cero Bug de Febrero):**
   - Si el socio inicia el **28 o 29 de febrero**, `dia_corte = 28` (vence todos los 28 de los meses posteriores).
   - Para cualquier otro mes, `dia_corte` = día del mes de inicio (`1..31`).
   - Cada vencimiento mensual se calcula como: `min(dia_corte, ultimo_dia_del_mes_objetivo)` respetando meses de 28, 29, 30 y 31 días y años bisiestos.
   - Renovación continua: si está `ACTIVA`, suma desde el día siguiente al vencimiento actual; si está `VENCIDA`, inicia desde hoy.
2. **Inscripción, Reingreso y Frecuencia:**
   - Nuevo socio paga `inscripción opcional (parametrizada) + 1.er periodo por adelantado`.
   - Reingreso tras vencimiento prolongado: **no** se cobra mora ni meses pasados; conserva ficha histórica y arranca periodo limpio (sin repetir pase de prueba gratis).
   - Frecuencia de disciplinas (ej. "3 veces/semana") es estrictamente informativa (sin conteo diario de asistencia).
3. **Inmutabilidad Histórica y Alzas Programadas:**
   - `planes_historial_precios` programa `precio_nuevo` + `fecha_aplicacion`. Al cumplirse la fecha, solo afecta ventas nuevas o renovaciones futuras de ese plan; nunca altera recibos pasados ni periodos en curso pagados.
4. **POS, Bre-B, PDF Opcional y Anulaciones:**
   - Sin caja abierta no hay cobros presenciales. Transferencias (`BRE_B`, `NEQUI`, `DAVIPLATA`, `BANCOLOMBIA`) exigen `referencia_transaccion`.
   - El PDF del recibo (`maroto`) se genera bajo demanda (`GET /pagos/{id}/pdf`), nunca automáticamente en ventas menores.
   - Solo `ADMIN` anula recibos (revirtiendo stock, suscripción y movimiento contable).
5. **Nómina y Prima Colombia (Parametrizada en `parametros_sistema`):**
   - `CONTRATO_LABORAL`: Respeta tope semanal legal (ej. 42h), suma Auxilio de Transporte si devenga `<= 2 SMMLV`, calcula **Prima de Servicios** (15 días/semestre sobre salario + auxilio + variables salariales, reducida proporcionalmente por ausencias no remuneradas en `trabajador_turnos`), cesantías/vacaciones y deducciones Salud/Pensión.
   - `PRESTACION_SERVICIOS`: Liquidación directa (`horas/turnos * tarifa aprobada por ADMIN`), sin prima ni prestaciones.
6. **Inventario Separado:**
   - `activos_equipos` está desacoplado de `disciplinas` (usa `categorias_activos` + `ubicaciones_gym`) y solo guarda la `cantidad` actual; compras, daños, pérdidas o conteos generales quedan en `activos_novedades`.
   - `productos` (tienda) controla stock comercial; daños, vencimientos o robos se registran en `inventario_movimientos` sin crear ingreso de caja.

---

## 5. Contrato de API REST (`/api/v1`)

- **Público y Salud:** `GET /health`, `GET /public/landing`, `GET /uploads/*`.
- **Seguridad y Auditoría:** `POST /auth/login`, `POST /auth/logout`, `GET /auth/me`, `GET|POST /usuarios`, `PATCH /usuarios/{id}`, `GET /roles`, `PUT /roles/{id}/permisos`, `GET /auditoria`.
- **Configuración y CMS:** `GET|PUT /configuracion/negocio`, `POST /configuracion/negocio/logo`, `GET|POST|PATCH /configuracion/parametros`, `GET|PATCH /cms/secciones`, `POST /cms/secciones/{id}/fondo`, `POST|PATCH|DELETE /cms/galeria`.
- **Dashboard:** `GET /dashboard/resumen`.
- **Catálogo:** `GET|POST /disciplinas`, `PATCH /disciplinas/{id}`, `GET|POST /planes`, `PATCH /planes/{id}`, `GET|POST /planes/{id}/precios-programados`.
- **Clientes:** `GET|POST /clientes`, `GET|PATCH /clientes/{id}`, `POST /clientes/{id}/foto`.
- **Suscripciones y Portal Socio:** `GET|POST /suscripciones`, `POST /suscripciones/{id}/renovar`, `PATCH /suscripciones/{id}/estado`, `GET /mi-portal/suscripcion`, `GET /mi-portal/compras`, `GET /mi-portal/recibos/{id}/pdf`, `POST /mi-portal/checkout-wompi`.
- **Pagos, Caja y Wompi:** `GET /metodos-pago`, `GET /cajas/actual`, `POST /cajas/apertura`, `GET /cajas/{id}/arqueo`, `POST /cajas/{id}/cierre`, `GET|POST /pagos`, `GET /pagos/{id}`, `GET /pagos/{id}/pdf`, `POST /pagos/{id}/anular`, `POST /webhooks/wompi`, `GET /pagos/{id}/eventos` (SSE).
- **Personal y Nómina:** `GET|POST /trabajadores`, `PATCH /trabajadores/{id}`, `GET|POST /turnos`, `PATCH /turnos/{id}`, `GET|POST /nomina`, `POST /nomina/previsualizar`, `POST /nomina/{id}/pagar`, `GET /mi-nomina/resumen`.
- **Inventario:** `GET|POST /inventario/categorias-activos`, `GET|POST /inventario/ubicaciones`, `GET|POST /inventario/activos`, `PATCH /inventario/activos/{id}`, `GET|POST /inventario/activos/{id}/novedades`, `GET|POST /inventario/categorias-productos`, `GET|POST /inventario/productos`, `PATCH /inventario/productos/{id}`, `GET|POST /inventario/productos/{id}/movimientos`.
- **Contabilidad e Informes:** `GET|POST /contabilidad/categorias`, `GET|POST /contabilidad/movimientos`, `POST /contabilidad/movimientos/{id}/anular`, `GET /contabilidad/balance`, `GET /informes/{tipo}` (`?formato=json|pdf|csv`).
- **Notificaciones:** `GET|PATCH /notificaciones/plantillas`, `GET /notificaciones/historial`, `POST /notificaciones/campanas`.

---

## 6. Capa de Datos (PostgreSQL)

- **33 Tablas (`sql/01_schema.sql`):**
  - *Configuración/CMS:* `configuracion_negocio` (`id=1`), `parametros_sistema`, `landing_secciones`, `landing_galeria`.
  - *Seguridad/Auditoría:* `roles`, `permisos`, `roles_permisos`, `usuarios`, `auditoria_bitacora`.
  - *Catálogo/Clientes/Suscripciones:* `disciplinas`, `planes`, `plan_disciplinas`, `planes_historial_precios`, `clientes`, `suscripciones`.
  - *Pagos/Caja:* `metodos_pago`, `cajas_turnos`, `pagos_recibos`, `pago_detalles`.
  - *Inventario:* `categorias_activos`, `ubicaciones_gym`, `activos_equipos`, `activos_novedades`, `categorias_productos`, `productos`, `inventario_movimientos`.
  - *Personal/Contabilidad/Notificaciones:* `trabajadores`, `trabajador_turnos`, `nomina_liquidaciones`, `categorias_contables`, `movimientos_contables`, `plantillas_email`, `notificaciones_historial`.
- **Objetos Inteligentes (`sql/02_` a `07_`):**
  - **7 Vistas (`04_vistas.sql`):** Landing dinámica, Estado actual socios/suscripciones, Arqueo de caja, Balance contable, Stock crítico/margen, Resumen laboral/nómina, Inventario general de activos.
  - **Funciones y Procesos (`03_funciones_procesos.sql`):** Cálculo de fecha calendario `dia_corte`, generador atómico de consecutivos (`REC-`), cálculo preliminar nómina/prima, actualización diaria de estados y alzas.
  - **Triggers (`05_triggers.sql`):** Auditoría `JSONB` leyendo `current_setting('app.current_user_id', true)`, inmutabilidad anti-borrado de bitácoras/finanzas, integración contable automática desde Pagos/Nómina, normalización `dia_corte` (Feb 28/29 ➔ 28) y prueba gratis única.
  - **Seeds Separados:** `06_seed_prod.sql` (mínimos reales) y `07_seed_demo.sql` (datos de demostración en local).
