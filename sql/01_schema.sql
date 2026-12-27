-- =========================================================================
-- ESQUEMA DDL DE PRODUCCIÓN (TABLAS Y RESTRICCIONES DE INTEGRIDAD)
-- Motor: PostgreSQL | Total: 33 Tablas | Moneda: Enteros COP (BIGINT)
-- Nota: Sin vistas, funciones, procedimientos ni triggers.
-- =========================================================================

-- -------------------------------------------------------------------------
-- MÓDULO 10: Configuración General y CMS Landing
-- -------------------------------------------------------------------------

CREATE TABLE configuracion_negocio (
    id BIGINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    nombre_comercial VARCHAR(150) NOT NULL,
    nit VARCHAR(30) NOT NULL,
    direccion VARCHAR(200) NOT NULL,
    telefono VARCHAR(30) NOT NULL,
    email_contacto VARCHAR(150) NOT NULL,
    logo_url TEXT,
    texto_habeas_data TEXT NOT NULL,
    texto_pie_recibo TEXT
);

CREATE TABLE parametros_sistema (
    id BIGSERIAL PRIMARY KEY,
    anio_vigencia INTEGER NOT NULL UNIQUE CHECK (anio_vigencia >= 2024),
    smmlv BIGINT NOT NULL CHECK (smmlv > 0),
    auxilio_transporte BIGINT NOT NULL CHECK (auxilio_transporte >= 0),
    horas_max_semanales INTEGER NOT NULL CHECK (horas_max_semanales > 0 AND horas_max_semanales <= 168),
    porcentaje_salud_empleado NUMERIC(5,2) NOT NULL CHECK (porcentaje_salud_empleado BETWEEN 0 AND 100),
    porcentaje_pension_empleado NUMERIC(5,2) NOT NULL CHECK (porcentaje_pension_empleado BETWEEN 0 AND 100),
    porcentaje_salud_empleador NUMERIC(5,2) NOT NULL CHECK (porcentaje_salud_empleador BETWEEN 0 AND 100),
    porcentaje_pension_empleador NUMERIC(5,2) NOT NULL CHECK (porcentaje_pension_empleador BETWEEN 0 AND 100),
    dias_alerta_por_vencer INTEGER NOT NULL DEFAULT 5 CHECK (dias_alerta_por_vencer >= 0),
    prefijo_recibos VARCHAR(20) NOT NULL DEFAULT 'REC-',
    valor_inscripcion_default BIGINT NOT NULL DEFAULT 0 CHECK (valor_inscripcion_default >= 0),
    activo BOOLEAN NOT NULL DEFAULT true
);

-- Garantiza que solo exista un registro de parámetros activo al mismo tiempo
CREATE UNIQUE INDEX uq_parametros_sistema_activo
    ON parametros_sistema (activo)
    WHERE activo = true;

CREATE TABLE landing_secciones (
    id BIGSERIAL PRIMARY KEY,
    codigo_seccion VARCHAR(50) NOT NULL UNIQUE,
    titulo VARCHAR(200) NOT NULL,
    subtitulo VARCHAR(255),
    contenido TEXT,
    imagen_fondo_url TEXT,
    color_fondo VARCHAR(30),
    orden INTEGER NOT NULL DEFAULT 0 CHECK (orden >= 0),
    visible BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE landing_galeria (
    id BIGSERIAL PRIMARY KEY,
    seccion_id BIGINT NOT NULL REFERENCES landing_secciones(id) ON DELETE CASCADE,
    titulo VARCHAR(150),
    descripcion TEXT,
    imagen_url TEXT NOT NULL,
    orden INTEGER NOT NULL DEFAULT 0 CHECK (orden >= 0),
    visible BOOLEAN NOT NULL DEFAULT true,
    fecha_subida TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- -------------------------------------------------------------------------
-- MÓDULO 1: Seguridad, Acceso y Auditoría
-- -------------------------------------------------------------------------

CREATE TABLE roles (
    id BIGSERIAL PRIMARY KEY,
    codigo VARCHAR(30) NOT NULL UNIQUE,
    nombre VARCHAR(80) NOT NULL,
    descripcion TEXT
);

CREATE TABLE permisos (
    id BIGSERIAL PRIMARY KEY,
    codigo VARCHAR(80) NOT NULL UNIQUE,
    modulo VARCHAR(50) NOT NULL,
    descripcion TEXT
);

CREATE TABLE roles_permisos (
    id BIGSERIAL PRIMARY KEY,
    rol_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permiso_id BIGINT NOT NULL REFERENCES permisos(id) ON DELETE CASCADE,
    CONSTRAINT uq_rol_permiso UNIQUE (rol_id, permiso_id)
);

CREATE TABLE usuarios (
    id BIGSERIAL PRIMARY KEY,
    rol_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    creado_por_usuario_id BIGINT REFERENCES usuarios(id) ON DELETE RESTRICT,
    email VARCHAR(150) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    activo BOOLEAN NOT NULL DEFAULT true,
    ultimo_login TIMESTAMPTZ,
    fecha_creacion TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE auditoria_bitacora (
    id BIGSERIAL PRIMARY KEY,
    usuario_id BIGINT REFERENCES usuarios(id) ON DELETE RESTRICT,
    tabla_afectada VARCHAR(80) NOT NULL,
    registro_id BIGINT NOT NULL,
    accion VARCHAR(30) NOT NULL CHECK (accion IN ('INSERT', 'UPDATE', 'DELETE', 'ANULACION', 'APROBACION', 'SISTEMA')),
    datos_anteriores JSONB,
    datos_nuevos JSONB,
    fecha_hora TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- -------------------------------------------------------------------------
-- MÓDULO 2: Catálogo y Servicios
-- -------------------------------------------------------------------------

CREATE TABLE disciplinas (
    id BIGSERIAL PRIMARY KEY,
    nombre VARCHAR(100) NOT NULL UNIQUE,
    descripcion TEXT,
    horario_general TEXT,
    activo BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE planes (
    id BIGSERIAL PRIMARY KEY,
    nombre VARCHAR(120) NOT NULL UNIQUE,
    descripcion TEXT,
    modalidad VARCHAR(30) NOT NULL CHECK (modalidad IN ('PERIODO', 'SESIONES', 'PRUEBA')),
    meses_duracion INTEGER CHECK (meses_duracion IS NULL OR meses_duracion > 0),
    dias_duracion INTEGER CHECK (dias_duracion IS NULL OR dias_duracion > 0),
    cantidad_sesiones INTEGER CHECK (cantidad_sesiones IS NULL OR cantidad_sesiones > 0),
    precio_actual BIGINT NOT NULL CHECK (precio_actual >= 0),
    aplica_inscripcion BOOLEAN NOT NULL DEFAULT true,
    visible_en_web BOOLEAN NOT NULL DEFAULT true,
    activo BOOLEAN NOT NULL DEFAULT true,
    CONSTRAINT chk_plan_modalidad_campos CHECK (
        (modalidad = 'PERIODO' AND meses_duracion IS NOT NULL) OR
        (modalidad = 'SESIONES' AND cantidad_sesiones IS NOT NULL) OR
        (modalidad = 'PRUEBA' AND dias_duracion IS NOT NULL AND precio_actual = 0 AND aplica_inscripcion = false)
    )
);

CREATE TABLE plan_disciplinas (
    id BIGSERIAL PRIMARY KEY,
    plan_id BIGINT NOT NULL REFERENCES planes(id) ON DELETE CASCADE,
    disciplina_id BIGINT NOT NULL REFERENCES disciplinas(id) ON DELETE RESTRICT,
    detalle_frecuencia VARCHAR(100) NOT NULL DEFAULT 'Ilimitado',
    CONSTRAINT uq_plan_disciplina UNIQUE (plan_id, disciplina_id)
);

CREATE TABLE planes_historial_precios (
    id BIGSERIAL PRIMARY KEY,
    plan_id BIGINT NOT NULL REFERENCES planes(id) ON DELETE RESTRICT,
    programado_por_usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    precio_nuevo BIGINT NOT NULL CHECK (precio_nuevo >= 0),
    fecha_aplicacion DATE NOT NULL,
    aplicado BOOLEAN NOT NULL DEFAULT false,
    fecha_creacion TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- -------------------------------------------------------------------------
-- MÓDULO 3: Gestión de Clientes (Socios)
-- -------------------------------------------------------------------------

CREATE TABLE clientes (
    id BIGSERIAL PRIMARY KEY,
    usuario_id BIGINT UNIQUE REFERENCES usuarios(id) ON DELETE RESTRICT,
    tipo_documento VARCHAR(20) NOT NULL CHECK (tipo_documento IN ('CC', 'TI', 'CE', 'PASAPORTE', 'PPT')),
    numero_documento VARCHAR(30) NOT NULL,
    nombres VARCHAR(100) NOT NULL,
    apellidos VARCHAR(100) NOT NULL,
    telefono VARCHAR(30) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE,
    fecha_nacimiento DATE CHECK (fecha_nacimiento IS NULL OR fecha_nacimiento < CURRENT_DATE),
    foto_url TEXT,
    habeas_data_aceptado_en TIMESTAMPTZ NOT NULL,
    ya_uso_prueba_gratis BOOLEAN NOT NULL DEFAULT false,
    activo BOOLEAN NOT NULL DEFAULT true,
    fecha_registro TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_cliente_documento UNIQUE (tipo_documento, numero_documento)
);

-- -------------------------------------------------------------------------
-- MÓDULO 4: Suscripciones (Membresías)
-- -------------------------------------------------------------------------

CREATE TABLE suscripciones (
    id BIGSERIAL PRIMARY KEY,
    cliente_id BIGINT NOT NULL REFERENCES clientes(id) ON DELETE RESTRICT,
    plan_id BIGINT NOT NULL REFERENCES planes(id) ON DELETE RESTRICT,
    registrado_por_usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    precio_acordado BIGINT NOT NULL CHECK (precio_acordado >= 0),
    monto_inscripcion BIGINT NOT NULL DEFAULT 0 CHECK (monto_inscripcion >= 0),
    dia_corte INTEGER NOT NULL CHECK (dia_corte BETWEEN 1 AND 31),
    fecha_inicio DATE NOT NULL,
    fecha_fin DATE CHECK (fecha_fin IS NULL OR fecha_fin >= fecha_inicio),
    sesiones_totales INTEGER CHECK (sesiones_totales IS NULL OR sesiones_totales > 0),
    sesiones_restantes INTEGER CHECK (sesiones_restantes IS NULL OR sesiones_restantes >= 0),
    es_reingreso BOOLEAN NOT NULL DEFAULT false,
    estado VARCHAR(30) NOT NULL DEFAULT 'PENDIENTE_PAGO' CHECK (
        estado IN ('PENDIENTE_PAGO', 'ACTIVA', 'POR_VENCER', 'VENCIDA', 'PAUSADA', 'CANCELADA')
    ),
    fecha_creacion TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- -------------------------------------------------------------------------
-- MÓDULO 5 (Parte 1): Métodos de Pago y Cajas
-- -------------------------------------------------------------------------

CREATE TABLE metodos_pago (
    id BIGSERIAL PRIMARY KEY,
    codigo VARCHAR(40) NOT NULL UNIQUE,
    nombre VARCHAR(80) NOT NULL,
    requiere_referencia BOOLEAN NOT NULL DEFAULT false,
    es_online BOOLEAN NOT NULL DEFAULT false,
    activo BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE cajas_turnos (
    id BIGSERIAL PRIMARY KEY,
    usuario_apertura_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    usuario_cierre_id BIGINT REFERENCES usuarios(id) ON DELETE RESTRICT,
    fecha_apertura TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    fecha_cierre TIMESTAMPTZ CHECK (fecha_cierre IS NULL OR fecha_cierre >= fecha_apertura),
    base_inicial_efectivo BIGINT NOT NULL CHECK (base_inicial_efectivo >= 0),
    total_efectivo_esperado BIGINT CHECK (total_efectivo_esperado IS NULL OR total_efectivo_esperado >= 0),
    total_transferencias_esperado BIGINT CHECK (total_transferencias_esperado IS NULL OR total_transferencias_esperado >= 0),
    efectivo_contado_fisico BIGINT CHECK (efectivo_contado_fisico IS NULL OR efectivo_contado_fisico >= 0),
    diferencia BIGINT,
    observaciones TEXT,
    estado VARCHAR(30) NOT NULL DEFAULT 'ABIERTA' CHECK (estado IN ('ABIERTA', 'CERRADA', 'CONCILIADA')),
    CONSTRAINT chk_caja_cierre_completo CHECK (
        estado = 'ABIERTA' OR (
            usuario_cierre_id IS NOT NULL AND
            fecha_cierre IS NOT NULL AND
            efectivo_contado_fisico IS NOT NULL
        )
    )
);

-- -------------------------------------------------------------------------
-- MÓDULO 7: Inventario (Frente 1: Activos/Equipos | Frente 2: Tienda)
-- -------------------------------------------------------------------------

CREATE TABLE categorias_activos (
    id BIGSERIAL PRIMARY KEY,
    nombre VARCHAR(100) NOT NULL UNIQUE,
    activo BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE ubicaciones_gym (
    id BIGSERIAL PRIMARY KEY,
    nombre VARCHAR(100) NOT NULL UNIQUE,
    descripcion TEXT,
    activo BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE activos_equipos (
    id BIGSERIAL PRIMARY KEY,
    categoria_activo_id BIGINT NOT NULL REFERENCES categorias_activos(id) ON DELETE RESTRICT,
    ubicacion_id BIGINT NOT NULL REFERENCES ubicaciones_gym(id) ON DELETE RESTRICT,
    codigo_interno VARCHAR(50) UNIQUE,
    nombre VARCHAR(120) NOT NULL,
    descripcion TEXT,
    cantidad INTEGER NOT NULL DEFAULT 0 CHECK (cantidad >= 0),
    fecha_registro DATE NOT NULL DEFAULT CURRENT_DATE
);

CREATE TABLE activos_novedades (
    id BIGSERIAL PRIMARY KEY,
    activo_id BIGINT NOT NULL REFERENCES activos_equipos(id) ON DELETE RESTRICT,
    ubicacion_id BIGINT NOT NULL REFERENCES ubicaciones_gym(id) ON DELETE RESTRICT,
    usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    tipo_novedad VARCHAR(40) NOT NULL CHECK (
        tipo_novedad IN ('INGRESO_COMPRA', 'MANTENIMIENTO', 'SALIDA_DANO', 'SALIDA_PERDIDA', 'BAJA', 'INVENTARIO_GENERAL')
    ),
    cantidad_afectada INTEGER NOT NULL CHECK (cantidad_afectada >= 0),
    cantidad_anterior INTEGER NOT NULL CHECK (cantidad_anterior >= 0),
    cantidad_nueva INTEGER NOT NULL CHECK (cantidad_nueva >= 0),
    observacion TEXT NOT NULL,
    fecha_novedad TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE categorias_productos (
    id BIGSERIAL PRIMARY KEY,
    nombre VARCHAR(100) NOT NULL UNIQUE,
    activo BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE productos (
    id BIGSERIAL PRIMARY KEY,
    categoria_id BIGINT NOT NULL REFERENCES categorias_productos(id) ON DELETE RESTRICT,
    sku VARCHAR(50) UNIQUE,
    nombre VARCHAR(120) NOT NULL UNIQUE,
    descripcion TEXT,
    costo_compra BIGINT NOT NULL CHECK (costo_compra >= 0),
    precio_venta BIGINT NOT NULL CHECK (precio_venta >= 0),
    stock_actual INTEGER NOT NULL DEFAULT 0 CHECK (stock_actual >= 0),
    stock_minimo INTEGER NOT NULL DEFAULT 0 CHECK (stock_minimo >= 0),
    activo BOOLEAN NOT NULL DEFAULT true
);

-- -------------------------------------------------------------------------
-- MÓDULO 5 (Parte 2) y Movimientos de Tienda
-- -------------------------------------------------------------------------

CREATE TABLE pagos_recibos (
    id BIGSERIAL PRIMARY KEY,
    cliente_id BIGINT REFERENCES clientes(id) ON DELETE RESTRICT,
    caja_turno_id BIGINT REFERENCES cajas_turnos(id) ON DELETE RESTRICT,
    metodo_pago_id BIGINT NOT NULL REFERENCES metodos_pago(id) ON DELETE RESTRICT,
    registrado_por_usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    anulado_por_usuario_id BIGINT REFERENCES usuarios(id) ON DELETE RESTRICT,
    numero_consecutivo VARCHAR(40) NOT NULL UNIQUE,
    referencia_transaccion VARCHAR(120),
    wompi_payload JSONB,
    monto_total BIGINT NOT NULL CHECK (monto_total >= 0),
    estado VARCHAR(30) NOT NULL DEFAULT 'PENDIENTE' CHECK (
        estado IN ('PENDIENTE', 'APROBADO', 'RECHAZADO', 'ANULADO')
    ),
    motivo_anulacion TEXT,
    fecha_pago TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    fecha_anulacion TIMESTAMPTZ,
    CONSTRAINT chk_anulacion_completa CHECK (
        estado <> 'ANULADO' OR (
            motivo_anulacion IS NOT NULL AND
            anulado_por_usuario_id IS NOT NULL AND
            fecha_anulacion IS NOT NULL
        )
    )
);

-- Idempotencia a nivel DB para webhooks online de Wompi (sin caja presencial)
CREATE UNIQUE INDEX uq_pagos_online_referencia
    ON pagos_recibos (referencia_transaccion)
    WHERE caja_turno_id IS NULL AND referencia_transaccion IS NOT NULL;

CREATE TABLE pago_detalles (
    id BIGSERIAL PRIMARY KEY,
    pago_id BIGINT NOT NULL REFERENCES pagos_recibos(id) ON DELETE RESTRICT,
    suscripcion_id BIGINT REFERENCES suscripciones(id) ON DELETE RESTRICT,
    producto_id BIGINT REFERENCES productos(id) ON DELETE RESTRICT,
    tipo_item VARCHAR(30) NOT NULL CHECK (tipo_item IN ('SUSCRIPCION', 'INSCRIPCION', 'PRODUCTO')),
    descripcion_historica VARCHAR(200) NOT NULL,
    cantidad INTEGER NOT NULL CHECK (cantidad > 0),
    precio_unitario BIGINT NOT NULL CHECK (precio_unitario >= 0),
    subtotal BIGINT NOT NULL CHECK (subtotal >= 0),
    CONSTRAINT chk_detalle_subtotal CHECK (subtotal = cantidad * precio_unitario),
    CONSTRAINT chk_detalle_origen CHECK (
        (tipo_item IN ('SUSCRIPCION', 'INSCRIPCION') AND suscripcion_id IS NOT NULL AND producto_id IS NULL) OR
        (tipo_item = 'PRODUCTO' AND producto_id IS NOT NULL AND suscripcion_id IS NULL)
    )
);

CREATE TABLE inventario_movimientos (
    id BIGSERIAL PRIMARY KEY,
    producto_id BIGINT NOT NULL REFERENCES productos(id) ON DELETE RESTRICT,
    pago_id BIGINT REFERENCES pagos_recibos(id) ON DELETE RESTRICT,
    usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    tipo_movimiento VARCHAR(30) NOT NULL CHECK (
        tipo_movimiento IN ('ENTRADA_COMPRA', 'SALIDA_VENTA', 'SALIDA_DANO', 'SALIDA_PERDIDA_ROBO', 'VENCIMIENTO', 'AJUSTE', 'REVERSO')
    ),
    cantidad INTEGER NOT NULL CHECK (cantidad > 0),
    stock_anterior INTEGER NOT NULL CHECK (stock_anterior >= 0),
    stock_nuevo INTEGER NOT NULL CHECK (stock_nuevo >= 0),
    observacion TEXT,
    fecha TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- -------------------------------------------------------------------------
-- MÓDULO 6: Personal, Turnos y Nómina
-- -------------------------------------------------------------------------

CREATE TABLE trabajadores (
    id BIGSERIAL PRIMARY KEY,
    usuario_id BIGINT UNIQUE REFERENCES usuarios(id) ON DELETE RESTRICT,
    tarifa_aprobada_por_usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    tipo_documento VARCHAR(20) NOT NULL CHECK (tipo_documento IN ('CC', 'TI', 'CE', 'PASAPORTE', 'PPT')),
    numero_documento VARCHAR(30) NOT NULL,
    nombres VARCHAR(100) NOT NULL,
    apellidos VARCHAR(100) NOT NULL,
    telefono VARCHAR(30) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE,
    cargo_especialidad VARCHAR(100) NOT NULL,
    tipo_vinculacion VARCHAR(40) NOT NULL CHECK (tipo_vinculacion IN ('CONTRATO_LABORAL', 'PRESTACION_SERVICIOS')),
    modalidad_pago VARCHAR(40) NOT NULL CHECK (modalidad_pago IN ('FIJO_MENSUAL', 'POR_TURNO', 'POR_HORA')),
    tarifa_base BIGINT NOT NULL CHECK (tarifa_base >= 0),
    fecha_ingreso DATE NOT NULL,
    activo BOOLEAN NOT NULL DEFAULT true,
    CONSTRAINT uq_trabajador_documento UNIQUE (tipo_documento, numero_documento)
);

CREATE TABLE trabajador_turnos (
    id BIGSERIAL PRIMARY KEY,
    trabajador_id BIGINT NOT NULL REFERENCES trabajadores(id) ON DELETE RESTRICT,
    disciplina_id BIGINT REFERENCES disciplinas(id) ON DELETE RESTRICT,
    registrado_por_usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    fecha DATE NOT NULL,
    hora_inicio TIME NOT NULL,
    hora_fin TIME NOT NULL,
    horas_totales NUMERIC(5,2) NOT NULL CHECK (horas_totales >= 0 AND horas_totales <= 24),
    tipo_novedad VARCHAR(40) NOT NULL CHECK (
        tipo_novedad IN ('TURNO_TRABAJADO', 'AUSENCIA_NO_REMUNERADA', 'INCAPACIDAD', 'LICENCIA_REMUNERADA')
    ),
    observaciones TEXT
);

CREATE TABLE nomina_liquidaciones (
    id BIGSERIAL PRIMARY KEY,
    trabajador_id BIGINT NOT NULL REFERENCES trabajadores(id) ON DELETE RESTRICT,
    metodo_pago_id BIGINT REFERENCES metodos_pago(id) ON DELETE RESTRICT,
    autorizado_por_usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    periodo_inicio DATE NOT NULL,
    periodo_fin DATE NOT NULL CHECK (periodo_fin >= periodo_inicio),
    tipo_liquidacion VARCHAR(30) NOT NULL CHECK (tipo_liquidacion IN ('NOMINA', 'PRIMA', 'CESANTIAS', 'HONORARIOS')),
    dias_trabajados INTEGER NOT NULL DEFAULT 0 CHECK (dias_trabajados >= 0),
    total_horas NUMERIC(6,2) NOT NULL DEFAULT 0 CHECK (total_horas >= 0),
    salario_bruto BIGINT NOT NULL DEFAULT 0 CHECK (salario_bruto >= 0),
    auxilio_transporte BIGINT NOT NULL DEFAULT 0 CHECK (auxilio_transporte >= 0),
    valor_prima BIGINT NOT NULL DEFAULT 0 CHECK (valor_prima >= 0),
    deduccion_salud BIGINT NOT NULL DEFAULT 0 CHECK (deduccion_salud >= 0),
    deduccion_pension BIGINT NOT NULL DEFAULT 0 CHECK (deduccion_pension >= 0),
    otras_deducciones BIGINT NOT NULL DEFAULT 0 CHECK (otras_deducciones >= 0),
    total_neto_pagar BIGINT NOT NULL CHECK (total_neto_pagar >= 0),
    estado VARCHAR(30) NOT NULL DEFAULT 'PENDIENTE' CHECK (estado IN ('PENDIENTE', 'PAGADO')),
    fecha_pago DATE,
    referencia_pago VARCHAR(100),
    CONSTRAINT chk_nomina_pagada CHECK (
        estado <> 'PAGADO' OR (fecha_pago IS NOT NULL AND metodo_pago_id IS NOT NULL)
    )
);

-- -------------------------------------------------------------------------
-- MÓDULO 8: Contabilidad
-- -------------------------------------------------------------------------

CREATE TABLE categorias_contables (
    id BIGSERIAL PRIMARY KEY,
    tipo VARCHAR(20) NOT NULL CHECK (tipo IN ('INGRESO', 'EGRESO')),
    nombre VARCHAR(100) NOT NULL,
    activo BOOLEAN NOT NULL DEFAULT true,
    CONSTRAINT uq_categoria_contable UNIQUE (tipo, nombre)
);

CREATE TABLE movimientos_contables (
    id BIGSERIAL PRIMARY KEY,
    categoria_id BIGINT NOT NULL REFERENCES categorias_contables(id) ON DELETE RESTRICT,
    pago_id BIGINT UNIQUE REFERENCES pagos_recibos(id) ON DELETE RESTRICT,
    nomina_id BIGINT UNIQUE REFERENCES nomina_liquidaciones(id) ON DELETE RESTRICT,
    registrado_por_usuario_id BIGINT NOT NULL REFERENCES usuarios(id) ON DELETE RESTRICT,
    tipo VARCHAR(20) NOT NULL CHECK (tipo IN ('INGRESO', 'EGRESO')),
    monto BIGINT NOT NULL CHECK (monto >= 0),
    descripcion TEXT NOT NULL,
    comprobante_externo VARCHAR(100),
    estado VARCHAR(30) NOT NULL DEFAULT 'ACTIVO' CHECK (estado IN ('ACTIVO', 'ANULADO')),
    fecha_movimiento TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_origen_contable_unico CHECK (NOT (pago_id IS NOT NULL AND nomina_id IS NOT NULL))
);

-- -------------------------------------------------------------------------
-- MÓDULO 11: Notificaciones (Email)
-- -------------------------------------------------------------------------

CREATE TABLE plantillas_email (
    id BIGSERIAL PRIMARY KEY,
    codigo VARCHAR(50) NOT NULL UNIQUE,
    asunto VARCHAR(200) NOT NULL,
    cuerpo_html TEXT NOT NULL,
    activo BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE notificaciones_historial (
    id BIGSERIAL PRIMARY KEY,
    cliente_id BIGINT NOT NULL REFERENCES clientes(id) ON DELETE RESTRICT,
    suscripcion_id BIGINT REFERENCES suscripciones(id) ON DELETE RESTRICT,
    plantilla_id BIGINT NOT NULL REFERENCES plantillas_email(id) ON DELETE RESTRICT,
    email_destino VARCHAR(150) NOT NULL,
    tipo VARCHAR(30) NOT NULL CHECK (tipo IN ('POR_VENCER', 'VENCIDA', 'PROMOCION')),
    estado_envio VARCHAR(30) NOT NULL CHECK (estado_envio IN ('ENVIADO', 'FALLIDO')),
    detalle_error TEXT,
    fecha_envio TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
