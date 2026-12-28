-- =========================================================================
-- TRIGGERS DE AUDITORÍA, INMUTABILIDAD Y REGLAS DE NEGOCIO (apex-gym-erp)
-- =========================================================================

-- 1. Función genérica de Auditoría Context-Aware
CREATE OR REPLACE FUNCTION fn_audit_trigger()
RETURNS TRIGGER AS $$
DECLARE
    v_usuario_id BIGINT;
    v_accion VARCHAR(30);
    v_datos_anteriores JSONB := NULL;
    v_datos_nuevos JSONB := NULL;
    v_registro_id BIGINT;
BEGIN
    -- Leer usuario actual con SET LOCAL app.current_user_id (el segundo argumento 'true' es obligatorio para retornar NULL si no está definido)
    v_usuario_id := NULLIF(current_setting('app.current_user_id', true), '')::BIGINT;

    IF (TG_OP = 'INSERT') THEN
        v_accion := 'INSERT';
        v_datos_nuevos := to_jsonb(NEW);
        v_registro_id := NEW.id;
    ELSIF (TG_OP = 'UPDATE') THEN
        v_accion := 'UPDATE';
        v_datos_anteriores := to_jsonb(OLD);
        v_datos_nuevos := to_jsonb(NEW);
        v_registro_id := NEW.id;
    ELSIF (TG_OP = 'DELETE') THEN
        v_accion := 'DELETE';
        v_datos_anteriores := to_jsonb(OLD);
        v_registro_id := OLD.id;
    END IF;

    INSERT INTO auditoria_bitacora (
        usuario_id,
        tabla_afectada,
        registro_id,
        accion,
        datos_anteriores,
        datos_nuevos
    ) VALUES (
        v_usuario_id,
        TG_TABLE_NAME,
        v_registro_id,
        v_accion,
        v_datos_anteriores,
        v_datos_nuevos
    );

    IF (TG_OP = 'DELETE') THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 2. Función de Inmutabilidad (Bloqueo UPDATE y DELETE)
CREATE OR REPLACE FUNCTION fn_bloquear_modificacion()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Operación no permitida: la tabla % es inmutable (invalida UPDATE y DELETE)', TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

-- 3. Función de Bloqueo de Borrado Físico (DELETE)
CREATE OR REPLACE FUNCTION fn_bloquear_delete_fisico()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Operación no permitida: el borrado físico (DELETE) está prohibido en la tabla financiera/contable %', TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

-- 4. Función de Integración Contable Automática (Pagos)
CREATE OR REPLACE FUNCTION fn_integracion_contable_pagos()
RETURNS TRIGGER AS $$
DECLARE
    v_categoria_id BIGINT;
    v_usuario_id BIGINT;
BEGIN
    v_usuario_id := COALESCE(NULLIF(current_setting('app.current_user_id', true), '')::BIGINT, NEW.registrado_por_usuario_id);

    IF NEW.estado = 'APROBADO' AND (TG_OP = 'INSERT' OR OLD.estado <> 'APROBADO') THEN
        SELECT id INTO v_categoria_id FROM categorias_contables WHERE tipo = 'INGRESO' ORDER BY id LIMIT 1;
        IF v_categoria_id IS NOT NULL THEN
            INSERT INTO movimientos_contables (
                categoria_id,
                pago_id,
                registrado_por_usuario_id,
                tipo,
                monto,
                descripcion,
                comprobante_externo,
                estado
            ) VALUES (
                v_categoria_id,
                NEW.id,
                v_usuario_id,
                'INGRESO',
                NEW.monto_total,
                'Recibo de pago aprobado: ' || NEW.numero_consecutivo,
                NEW.referencia_transaccion,
                'ACTIVO'
            )
            ON CONFLICT (pago_id) DO NOTHING;
        END IF;
    END IF;

    IF NEW.estado = 'ANULADO' AND OLD.estado <> 'ANULADO' THEN
        UPDATE movimientos_contables
        SET estado = 'ANULADO'
        WHERE pago_id = NEW.id;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 5. Función de Integración Contable Automática (Nómina)
CREATE OR REPLACE FUNCTION fn_integracion_contable_nomina()
RETURNS TRIGGER AS $$
DECLARE
    v_categoria_id BIGINT;
    v_usuario_id BIGINT;
BEGIN
    v_usuario_id := COALESCE(NULLIF(current_setting('app.current_user_id', true), '')::BIGINT, NEW.autorizado_por_usuario_id);

    IF NEW.estado = 'PAGADO' AND (TG_OP = 'INSERT' OR OLD.estado <> 'PAGADO') THEN
        SELECT id INTO v_categoria_id FROM categorias_contables WHERE tipo = 'EGRESO' AND nombre ILIKE '%nómina%' ORDER BY id LIMIT 1;
        IF v_categoria_id IS NULL THEN
            SELECT id INTO v_categoria_id FROM categorias_contables WHERE tipo = 'EGRESO' ORDER BY id LIMIT 1;
        END IF;

        IF v_categoria_id IS NOT NULL THEN
            INSERT INTO movimientos_contables (
                categoria_id,
                nomina_id,
                registrado_por_usuario_id,
                tipo,
                monto,
                descripcion,
                comprobante_externo,
                estado
            ) VALUES (
                v_categoria_id,
                NEW.id,
                v_usuario_id,
                'EGRESO',
                NEW.total_neto_pagar,
                'Liquidación de nómina / pago id: ' || NEW.id,
                NEW.referencia_pago,
                'ACTIVO'
            )
            ON CONFLICT (nomina_id) DO NOTHING;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 6. Función de Validación de Suscripciones (dia_corte y prueba gratis única)
CREATE OR REPLACE FUNCTION fn_validar_suscripcion()
RETURNS TRIGGER AS $$
DECLARE
    v_mes INT;
    v_dia INT;
    v_modalidad VARCHAR;
    v_ya_uso BOOLEAN;
BEGIN
    v_mes := EXTRACT(MONTH FROM NEW.fecha_inicio);
    v_dia := EXTRACT(DAY FROM NEW.fecha_inicio);

    IF v_mes = 2 AND v_dia IN (28, 29) THEN
        NEW.dia_corte := 28;
    END IF;

    SELECT modalidad INTO v_modalidad FROM planes WHERE id = NEW.plan_id;

    IF v_modalidad = 'PRUEBA' THEN
        SELECT ya_uso_prueba_gratis INTO v_ya_uso FROM clientes WHERE id = NEW.cliente_id;
        IF v_ya_uso = true THEN
            RAISE EXCEPTION 'El socio con ID % ya hizo uso de su clase/prueba gratuita y no puede registrar otra.', NEW.cliente_id;
        ELSE
            UPDATE clientes SET ya_uso_prueba_gratis = true WHERE id = NEW.cliente_id;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


-- =========================================================================
-- CREACIÓN DE TRIGGERS
-- =========================================================================

-- Triggers de Auditoría
CREATE TRIGGER trg_audit_planes AFTER INSERT OR UPDATE OR DELETE ON planes FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();
CREATE TRIGGER trg_audit_planes_historial_precios AFTER INSERT OR UPDATE OR DELETE ON planes_historial_precios FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();
CREATE TRIGGER trg_audit_pagos_recibos AFTER INSERT OR UPDATE OR DELETE ON pagos_recibos FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();
CREATE TRIGGER trg_audit_activos_equipos AFTER INSERT OR UPDATE OR DELETE ON activos_equipos FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();
CREATE TRIGGER trg_audit_productos AFTER INSERT OR UPDATE OR DELETE ON productos FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();
CREATE TRIGGER trg_audit_trabajadores AFTER INSERT OR UPDATE OR DELETE ON trabajadores FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();
CREATE TRIGGER trg_audit_nomina_liquidaciones AFTER INSERT OR UPDATE OR DELETE ON nomina_liquidaciones FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();
CREATE TRIGGER trg_audit_parametros_sistema AFTER INSERT OR UPDATE OR DELETE ON parametros_sistema FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();
CREATE TRIGGER trg_audit_configuracion_negocio AFTER INSERT OR UPDATE OR DELETE ON configuracion_negocio FOR EACH ROW EXECUTE FUNCTION fn_audit_trigger();

-- Triggers de Inmutabilidad
CREATE TRIGGER trg_immutability_auditoria BEFORE UPDATE OR DELETE ON auditoria_bitacora FOR EACH ROW EXECUTE FUNCTION fn_bloquear_modificacion();
CREATE TRIGGER trg_immutability_inventario_mov BEFORE UPDATE OR DELETE ON inventario_movimientos FOR EACH ROW EXECUTE FUNCTION fn_bloquear_modificacion();
CREATE TRIGGER trg_immutability_activos_nov BEFORE UPDATE OR DELETE ON activos_novedades FOR EACH ROW EXECUTE FUNCTION fn_bloquear_modificacion();

-- Triggers de Bloqueo de Borrado Físico (DELETE)
CREATE TRIGGER trg_no_delete_pagos BEFORE DELETE ON pagos_recibos FOR EACH ROW EXECUTE FUNCTION fn_bloquear_delete_fisico();
CREATE TRIGGER trg_no_delete_mov_contables BEFORE DELETE ON movimientos_contables FOR EACH ROW EXECUTE FUNCTION fn_bloquear_delete_fisico();
CREATE TRIGGER trg_no_delete_nomina BEFORE DELETE ON nomina_liquidaciones FOR EACH ROW EXECUTE FUNCTION fn_bloquear_delete_fisico();

-- Triggers de Integración Contable
CREATE TRIGGER trg_contabilidad_pagos AFTER INSERT OR UPDATE ON pagos_recibos FOR EACH ROW EXECUTE FUNCTION fn_integracion_contable_pagos();
CREATE TRIGGER trg_contabilidad_nomina AFTER INSERT OR UPDATE ON nomina_liquidaciones FOR EACH ROW EXECUTE FUNCTION fn_integracion_contable_nomina();

-- Trigger de Validación de Suscripciones
CREATE TRIGGER trg_validar_suscripcion BEFORE INSERT OR UPDATE ON suscripciones FOR EACH ROW EXECUTE FUNCTION fn_validar_suscripcion();
