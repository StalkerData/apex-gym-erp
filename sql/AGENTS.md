# sql/AGENTS.md — Reglas de Base de Datos (PostgreSQL)

Directrices técnicas exclusivas para los scripts SQL en `sql/` (`apex-gym-erp`). Se complementa con el `AGENTS.md` raíz.

---

## 1. Estructura y Orden Estricto de Carga (`/docker-entrypoint-initdb.d/`)
Los archivos se ejecutan en estricto orden alfabético al inicializar el volumen de Docker (sin `goose` ni migradores externos):
- `01_schema.sql`: Únicamente las 33 tablas y sus restricciones (`PRIMARY KEY`, `REFERENCES`, `NOT NULL`, `UNIQUE`, `CHECK`, `DEFAULT`, `ON DELETE`). Prohibido incluir vistas, funciones, triggers o datos aquí.
- `02_indices.sql`: Índices no únicos de rendimiento (`CREATE INDEX`).
- `03_funciones_procesos.sql`: Funciones puras de cálculo y procedimientos atómicos.
- `04_vistas.sql`: Las 7 vistas optimizadas de consulta e informes.
- `05_triggers.sql`: Triggers de auditoría, inmutabilidad, integración contable y reglas de suscripción.
- `06_seed_prod.sql`: Datos mínimos obligatorios para producción (roles, permisos, admin raíz, métodos de pago, categorías contables, `configuracion_negocio` `id=1`, `parametros_sistema` actual, CMS base y plantillas email).
- `07_seed_demo.sql`: Datos ficticios de prueba (disciplinas, planes, socios, tienda, activos, trabajadores). **Uso exclusivo en `docker-compose.dev.yml`; prohibido montarlo en producción.**

---

## 2. Reglas de Modelado y Compatibilidad con `sqlc`
1. **Tipos compatibles con `sqlc` y Go:** Usa tipos estándar de Postgres (`BIGSERIAL`, `BIGINT`, `INTEGER`, `NUMERIC(5,2)`, `VARCHAR`, `TEXT`, `BOOLEAN`, `DATE`, `TIME`, `TIMESTAMPTZ`, `JSONB`).
2. **Dinero y Fechas:** Todo monto monetario en pesos COP enteros usa **`BIGINT`** (prohibido `FLOAT`, `REAL` o `MONEY`). Tiempos con `TIMESTAMPTZ` asumiendo zona `America/Bogota`.
3. **Orden topológico e Integridad:** Mantén las tablas en orden topológico (padres antes que hijos). Usa `ON DELETE RESTRICT` para proteger clientes, planes, pagos, nómina, inventario y contabilidad; reserva `ON DELETE CASCADE` únicamente para tablas puente/dependientes (`roles_permisos`, `plan_disciplinas`, `landing_galeria`).
4. **Tabla Maestra Única:** `configuracion_negocio` debe restringirse a una sola fila (`id BIGINT PRIMARY KEY DEFAULT 1 CHECK (id = 1)`).
5. **Activos Desacoplados:** `activos_equipos` jamás se vincula a `disciplinas`; depende de `categorias_activos` y `ubicaciones_gym`, y almacena únicamente `cantidad` actual (el historial va a `activos_novedades`).

---

## 3. Reglas Críticas de Funciones, Triggers y Seeds
1. **Auditoría Context-Aware (`SET LOCAL`):** El trigger de `auditoria_bitacora` debe leer el usuario con `NULLIF(current_setting('app.current_user_id', true), '')::BIGINT`. El segundo argumento `true` es **obligatorio** para retornar `NULL` (y no fallar) cuando el cambio provenga de procesos automáticos o seeds.
2. **Inmutabilidad Blindada:**
   - Bloquear `UPDATE` y `DELETE` mediante trigger (`RAISE EXCEPTION`) sobre `auditoria_bitacora`, `inventario_movimientos` y `activos_novedades`.
   - Bloquear `DELETE` físico sobre `pagos_recibos`, `movimientos_contables` y `nomina_liquidaciones`.
3. **Calendario Real (`dia_corte`):** La función de cálculo de vencimientos debe normalizar inscripciones del 28 o 29 de febrero a `dia_corte = 28`, y calcular siempre el límite del mes destino sin desbordarse al mes siguiente (`31 Ene` → `28/29 Feb` → `31 Mar`).
4. **Seeds Seguros:** Usa `ON CONFLICT DO NOTHING` en `06_` y `07_`. Si insertas IDs explícitos en tablas `BIGSERIAL`, actualiza obligatoriamente su secuencia con `SELECT setval(pg_get_serial_sequence(...))` al final del seed.

---

## 4. Verificación Obligatoria (Antes de cerrar Feature DB)
1. Ejecutar `make reset-db`: los 7 scripts deben cargar limpios desde cero sin errores ni advertencias.
2. Ejecutar `make sqlc`: confirmar que `sqlc` compila el esquema hacia Go sin errores.
3. Ejecutar `make test-db`: validar restricciones negativas, fechas de febrero/bisiestos, inmutabilidad y auditoría con `SET LOCAL`.
