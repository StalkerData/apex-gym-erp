-- =========================================================================
-- FUNCIONES Y PROCESOS ATÓMICOS (apex-gym-erp)
-- =========================================================================

-- 1. Función de calendario gregoriano real para vencimientos (dia_corte y bisiestos)
CREATE OR REPLACE FUNCTION calcular_fecha_vencimiento(fecha_inicio DATE, dia_corte INTEGER, meses INTEGER)
RETURNS DATE AS $$
DECLARE
    v_anio INT;
    v_mes INT;
    v_dia INT;
    v_target_anio INT;
    v_target_mes INT;
    v_last_day INT;
    v_effective_dia INT;
BEGIN
    v_anio := EXTRACT(YEAR FROM fecha_inicio);
    v_mes := EXTRACT(MONTH FROM fecha_inicio);
    v_dia := EXTRACT(DAY FROM fecha_inicio);

    -- Si la fecha de inicio es 28 o 29 de febrero, normalizar dia_corte a 28
    IF v_mes = 2 AND v_dia IN (28, 29) THEN
        v_effective_dia := 28;
    ELSE
        v_effective_dia := dia_corte;
    END IF;

    -- Calcular año y mes objetivo sumando 'meses'
    v_target_anio := v_anio + ((v_mes + meses - 1) / 12);
    v_target_mes := ((v_mes + meses - 1) % 12) + 1;

    -- Obtener el último día del mes objetivo
    v_last_day := EXTRACT(DAY FROM (MAKE_DATE(v_target_anio, v_target_mes, 1) + INTERVAL '1 month - 1 day'));

    -- min(dia_corte, ultimo_dia_del_mes_objetivo)
    v_dia := LEAST(v_effective_dia, v_last_day);

    RETURN MAKE_DATE(v_target_anio, v_target_mes, v_dia);
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- 2. Función generadora atómica de consecutivos de recibo (ej. REC-000001)
CREATE OR REPLACE FUNCTION generar_consecutivo_recibo()
RETURNS VARCHAR AS $$
DECLARE
    v_prefijo VARCHAR(20);
    v_ultimo_num INT;
    v_nuevo_num INT;
BEGIN
    SELECT prefijo_recibos INTO v_prefijo
    FROM parametros_sistema
    WHERE activo = true
    LIMIT 1;

    IF v_prefijo IS NULL THEN
        v_prefijo := 'REC-';
    END IF;

    SELECT COALESCE(MAX(CAST(SUBSTRING(numero_consecutivo FROM LENGTH(v_prefijo) + 1) AS INTEGER)), 0)
    INTO v_ultimo_num
    FROM pagos_recibos
    WHERE numero_consecutivo LIKE v_prefijo || '%';

    v_nuevo_num := v_ultimo_num + 1;

    RETURN v_prefijo || LPAD(v_nuevo_num::TEXT, 6, '0');
END;
$$ LANGUAGE plpgsql;

-- 3. Función auxiliar de cálculo preliminar de nómina y prima proporcional (normativa colombiana)
CREATE OR REPLACE FUNCTION calcular_nomina_preliminar(
    p_trabajador_id BIGINT,
    p_dias_trabajados INT,
    p_dias_ausencia_no_remunerada INT,
    p_tipo VARCHAR
)
RETURNS TABLE (
    salario_bruto BIGINT,
    auxilio_transporte BIGINT,
    valor_prima BIGINT,
    deduccion_salud BIGINT,
    deduccion_pension BIGINT,
    total_neto_pagar BIGINT
) AS $$
DECLARE
    v_tarifa_base BIGINT;
    v_tipo_vinculacion VARCHAR;
    v_modalidad VARCHAR;
    v_smmlv BIGINT;
    v_aux_transporte_legal BIGINT;
    v_dias_efectivos INT;
    v_salario_calculado BIGINT := 0;
    v_aux_transporte_calculado BIGINT := 0;
    v_prima_calculada BIGINT := 0;
    v_salud BIGINT := 0;
    v_pension BIGINT := 0;
    v_neto BIGINT := 0;
BEGIN
    SELECT tarifa_base, tipo_vinculacion, modalidad_pago
    INTO v_tarifa_base, v_tipo_vinculacion, v_modalidad
    FROM trabajadores
    WHERE id = p_trabajador_id;

    SELECT smmlv, auxilio_transporte INTO v_smmlv, v_aux_transporte_legal
    FROM parametros_sistema
    WHERE activo = true
    LIMIT 1;

    v_dias_efectivos := GREATEST(0, p_dias_trabajados - p_dias_ausencia_no_remunerada);

    IF v_tipo_vinculacion = 'CONTRATO_LABORAL' THEN
        IF v_modalidad = 'FIJO_MENSUAL' THEN
            v_salario_calculado := ROUND(v_tarifa_base * (v_dias_efectivos::NUMERIC / 30.0));
            IF v_tarifa_base <= (2 * v_smmlv) THEN
                v_aux_transporte_calculado := ROUND(v_aux_transporte_legal * (v_dias_efectivos::NUMERIC / 30.0));
            END IF;

            IF p_tipo = 'PRIMA' THEN
                v_prima_calculada := ROUND((v_tarifa_base * v_dias_efectivos) / 360.0);
                v_salario_calculado := 0;
                v_aux_transporte_calculado := 0;
            END IF;

            v_salud := ROUND(v_salario_calculado * 0.04);
            v_pension := ROUND(v_salario_calculado * 0.04);
        ELSE
            v_salario_calculado := v_tarifa_base * v_dias_efectivos;
            v_salud := ROUND(v_salario_calculado * 0.04);
            v_pension := ROUND(v_salario_calculado * 0.04);
        END IF;
    ELSE
        v_salario_calculado := v_tarifa_base;
    END IF;

    v_neto := (v_salario_calculado + v_aux_transporte_calculado + v_prima_calculada) - (v_salud + v_pension);

    RETURN QUERY SELECT 
        v_salario_calculado,
        v_aux_transporte_calculado,
        v_prima_calculada,
        v_salud,
        v_pension,
        GREATEST(0, v_neto);
END;
$$ LANGUAGE plpgsql;

-- 4. Procedimiento/función atómica para procesos diarios (actualización suscripciones y alzas de precios)
CREATE OR REPLACE FUNCTION procesar_tareas_diarias()
RETURNS VOID AS $$
DECLARE
    v_dias_alerta INT;
BEGIN
    SELECT dias_alerta_por_vencer INTO v_dias_alerta
    FROM parametros_sistema
    WHERE activo = true
    LIMIT 1;

    IF v_dias_alerta IS NULL THEN
        v_dias_alerta := 5;
    END IF;

    -- Actualizar a POR_VENCER
    UPDATE suscripciones
    SET estado = 'POR_VENCER'
    WHERE estado = 'ACTIVA'
      AND fecha_fin IS NOT NULL
      AND fecha_fin BETWEEN CURRENT_DATE AND (CURRENT_DATE + v_dias_alerta);

    -- Actualizar a VENCIDA
    UPDATE suscripciones
    SET estado = 'VENCIDA'
    WHERE estado IN ('ACTIVA', 'POR_VENCER')
      AND fecha_fin IS NOT NULL
      AND fecha_fin < CURRENT_DATE;

    -- Aplicar alzas de precios pendientes
    UPDATE planes p
    SET precio_actual = hp.precio_nuevo
    FROM planes_historial_precios hp
    WHERE hp.plan_id = p.id
      AND hp.aplicado = false
      AND hp.fecha_aplicacion <= CURRENT_DATE;

    UPDATE planes_historial_precios
    SET aplicado = true
    WHERE aplicado = false
      AND fecha_aplicacion <= CURRENT_DATE;
END;
$$ LANGUAGE plpgsql;
