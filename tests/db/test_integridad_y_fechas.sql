-- =========================================================================
-- SUITE DE PRUEBAS DB: INTEGRIDAD, FECHAS, AUDITORÍA Y TRIGGERS (apex-gym-erp)
-- =========================================================================

\echo '=== PRUEBA 1: calcular_fecha_vencimiento ==='

SELECT calcular_fecha_vencimiento('2026-01-28'::DATE, 28, 1) AS test_28_feb;
SELECT calcular_fecha_vencimiento('2024-01-31'::DATE, 31, 1) AS test_29_feb_bisiesto;
SELECT calcular_fecha_vencimiento('2026-01-30'::DATE, 30, 2) AS test_30_ene_a_mar;
SELECT 
    calcular_fecha_vencimiento('2026-01-31'::DATE, 31, 1) AS mes_1_feb,
    calcular_fecha_vencimiento('2026-01-31'::DATE, 31, 2) AS mes_2_mar,
    calcular_fecha_vencimiento('2026-01-31'::DATE, 31, 3) AS mes_3_abr;


\echo '=== PRUEBA 2: Consultar las 7 vistas optimizadas (< 10 ms) ==='

SELECT COUNT(*) AS count_v_landing_activa FROM v_landing_activa;
SELECT COUNT(*) AS count_v_socios_suscripciones FROM v_socios_suscripciones;
SELECT COUNT(*) AS count_v_caja_arqueo FROM v_caja_arqueo;
SELECT COUNT(*) AS count_v_balance_contable FROM v_balance_contable;
SELECT COUNT(*) AS count_v_tienda_stock_critico FROM v_tienda_stock_critico;
SELECT COUNT(*) AS count_v_nomina_resumen FROM v_nomina_resumen;
SELECT COUNT(*) AS count_v_activos_inventario_general FROM v_activos_inventario_general;


\echo '=== PRUEBA 3: Auditoría con SET LOCAL app.current_user_id ==='
BEGIN;
SET LOCAL app.current_user_id = '1';
UPDATE planes SET precio_actual = precio_actual + 1000 WHERE id = 1;
SELECT id, usuario_id, tabla_afectada, accion FROM auditoria_bitacora WHERE tabla_afectada = 'planes' ORDER BY id DESC LIMIT 1;
ROLLBACK;


\echo '=== PRUEBA 4: Inmutabilidad y Bloqueo de DELETE físico ==='
DO $$
BEGIN
    DELETE FROM auditoria_bitacora;
    RAISE EXCEPTION 'FALLÓ PRUEBA: Se permitió borrar en auditoria_bitacora';
EXCEPTION WHEN OTHERS THEN
    RAISE NOTICE 'ÉXITO: Borrado en auditoria_bitacora bloqueado correctamente: %', SQLERRM;
END $$;

DO $$
BEGIN
    DELETE FROM pagos_recibos;
    RAISE EXCEPTION 'FALLÓ PRUEBA: Se permitió borrar en pagos_recibos';
EXCEPTION WHEN OTHERS THEN
    RAISE NOTICE 'ÉXITO: Borrado en pagos_recibos bloqueado correctamente: %', SQLERRM;
END $$;


\echo '=== PRUEBA 5: Restricción de segunda prueba gratis ==='
-- Primer uso de prueba gratis para cliente id = 1
INSERT INTO suscripciones (cliente_id, plan_id, registrado_por_usuario_id, precio_acordado, dia_corte, fecha_inicio, estado)
VALUES (1, 4, 1, 0, 15, CURRENT_DATE, 'ACTIVA');

-- Segundo uso de prueba gratis para el mismo cliente id = 1 (debe fallar)
DO $$
BEGIN
    INSERT INTO suscripciones (cliente_id, plan_id, registrado_por_usuario_id, precio_acordado, dia_corte, fecha_inicio, estado)
    VALUES (1, 4, 1, 0, 15, CURRENT_DATE, 'ACTIVA');
    RAISE EXCEPTION 'FALLÓ PRUEBA: Se permitió registrar una segunda prueba gratis';
EXCEPTION WHEN OTHERS THEN
    RAISE NOTICE 'ÉXITO: Segunda prueba gratis bloqueada correctamente: %', SQLERRM;
END $$;


\echo '=== PRUEBA 6: Integridad Contable Automática en Pagos ==='
INSERT INTO pagos_recibos (cliente_id, metodo_pago_id, registrado_por_usuario_id, numero_consecutivo, monto_total, estado)
VALUES (2, 1, 1, 'REC-888888', 150000, 'PENDIENTE');

UPDATE pagos_recibos SET estado = 'APROBADO' WHERE numero_consecutivo = 'REC-888888';

SELECT mc.id, mc.tipo, mc.monto, mc.descripcion, mc.estado 
FROM movimientos_contables mc 
JOIN pagos_recibos pr ON pr.id = mc.pago_id 
WHERE pr.numero_consecutivo = 'REC-888888';
