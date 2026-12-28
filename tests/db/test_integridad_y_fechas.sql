-- =========================================================================
-- SUITE DE PRUEBAS DB: FECHAS, FUNCIONES Y VISTAS (apex-gym-erp)
-- =========================================================================

\echo '=== PRUEBA 1: calcular_fecha_vencimiento ==='

-- 28 Feb (ej: 28 Ene + 1 mes)
SELECT calcular_fecha_vencimiento('2026-01-28'::DATE, 28, 1) AS test_28_feb;

-- 29 Feb bisiesto (2024-01-31 + 1 mes)
SELECT calcular_fecha_vencimiento('2024-01-31'::DATE, 31, 1) AS test_29_feb_bisiesto;

-- 30 Ene -> Mar 30 (2026-01-30 + 2 meses)
SELECT calcular_fecha_vencimiento('2026-01-30'::DATE, 30, 2) AS test_30_ene_a_mar;

-- 31 Ene -> Feb 28/29 -> Mar 31 -> Abr 30
SELECT 
    calcular_fecha_vencimiento('2026-01-31'::DATE, 31, 1) AS mes_1_feb,
    calcular_fecha_vencimiento('2026-01-31'::DATE, 31, 2) AS mes_2_mar,
    calcular_fecha_vencimiento('2026-01-31'::DATE, 31, 3) AS mes_3_abr;


\echo '=== PRUEBA 2: Consultar las 7 vistas optimizadas (< 10 ms) ==='

EXPLAIN ANALYZE SELECT * FROM v_landing_activa;
SELECT COUNT(*) AS count_v_landing_activa FROM v_landing_activa;

EXPLAIN ANALYZE SELECT * FROM v_socios_suscripciones;
SELECT COUNT(*) AS count_v_socios_suscripciones FROM v_socios_suscripciones;

EXPLAIN ANALYZE SELECT * FROM v_caja_arqueo;
SELECT COUNT(*) AS count_v_caja_arqueo FROM v_caja_arqueo;

EXPLAIN ANALYZE SELECT * FROM v_balance_contable;
SELECT COUNT(*) AS count_v_balance_contable FROM v_balance_contable;

EXPLAIN ANALYZE SELECT * FROM v_tienda_stock_critico;
SELECT COUNT(*) AS count_v_tienda_stock_critico FROM v_tienda_stock_critico;

EXPLAIN ANALYZE SELECT * FROM v_nomina_resumen;
SELECT COUNT(*) AS count_v_nomina_resumen FROM v_nomina_resumen;

EXPLAIN ANALYZE SELECT * FROM v_activos_inventario_general;
SELECT COUNT(*) AS count_v_activos_inventario_general FROM v_activos_inventario_general;
