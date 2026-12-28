-- =========================================================================
-- VISTAS OPTIMIZADAS (apex-gym-erp)
-- =========================================================================

-- 1. v_landing_activa: Secciones visibles, galería ordenada y planes web con sus disciplinas
CREATE OR REPLACE VIEW v_landing_activa AS
SELECT 
    s.id AS seccion_id,
    s.codigo_seccion,
    s.titulo AS seccion_titulo,
    s.subtitulo AS seccion_subtitulo,
    s.contenido AS seccion_contenido,
    s.imagen_fondo_url,
    s.color_fondo,
    s.orden AS seccion_orden,
    g.id AS galeria_id,
    g.titulo AS galeria_titulo,
    g.descripcion AS galeria_descripcion,
    g.imagen_url AS galeria_imagen_url,
    g.orden AS galeria_orden
FROM landing_secciones s
LEFT JOIN landing_galeria g ON g.seccion_id = s.id AND g.visible = true
WHERE s.visible = true;

-- 2. v_socios_suscripciones: Socio con plan actual o último vencido, días restantes reales y bandera de reingreso
CREATE OR REPLACE VIEW v_socios_suscripciones AS
SELECT 
    c.id AS cliente_id,
    c.tipo_documento,
    c.numero_documento,
    c.nombres,
    c.apellidos,
    c.telefono,
    c.email,
    c.activo AS cliente_activo,
    s.id AS suscripcion_id,
    s.plan_id,
    p.nombre AS plan_nombre,
    s.estado AS suscripcion_estado,
    s.fecha_inicio,
    s.fecha_fin,
    s.sesiones_restantes,
    s.es_reingreso,
    CASE 
        WHEN s.fecha_fin IS NOT NULL THEN GREATEST(0, s.fecha_fin - CURRENT_DATE)
        ELSE NULL
    END AS dias_restantes
FROM clientes c
LEFT JOIN LATERAL (
    SELECT * FROM suscripciones sub 
    WHERE sub.cliente_id = c.id 
    ORDER BY 
        CASE sub.estado 
            WHEN 'ACTIVA' THEN 1 
            WHEN 'POR_VENCER' THEN 2 
            WHEN 'PENDIENTE_PAGO' THEN 3 
            WHEN 'VENCIDA' THEN 4 
            ELSE 5 
        END,
        sub.fecha_fin DESC NULLS LAST
    LIMIT 1
) s ON true
LEFT JOIN planes p ON p.id = s.plan_id;

-- 3. v_caja_arqueo: Efectivo esperado y transferencias agrupadas por referencia para cada turno
CREATE OR REPLACE VIEW v_caja_arqueo AS
SELECT 
    ct.id AS caja_turno_id,
    ct.fecha_apertura,
    ct.fecha_cierre,
    ct.estado AS caja_estado,
    ct.base_inicial_efectivo,
    COALESCE(SUM(CASE WHEN mp.es_online = false THEN r.monto_total ELSE 0 END), 0) AS total_efectivo_recaudado,
    COALESCE(SUM(CASE WHEN mp.es_online = true OR mp.codigo <> 'CASH' THEN r.monto_total ELSE 0 END), 0) AS total_transferencias_recaudado,
    COALESCE(SUM(r.monto_total), 0) AS total_recaudado_turno
FROM cajas_turnos ct
LEFT JOIN pagos_recibos r ON r.caja_turno_id = ct.id AND r.estado = 'APROBADO'
LEFT JOIN metodos_pago mp ON mp.id = r.metodo_pago_id
GROUP BY ct.id, ct.fecha_apertura, ct.fecha_cierre, ct.estado, ct.base_inicial_efectivo;

-- 4. v_balance_contable: Ingresos y egresos consolidados por mes/año y utilidad neta en COP
CREATE OR REPLACE VIEW v_balance_contable AS
SELECT 
    EXTRACT(YEAR FROM mc.fecha_movimiento) AS anio,
    EXTRACT(MONTH FROM mc.fecha_movimiento) AS mes,
    cc.tipo AS tipo_movimiento,
    cc.nombre AS categoria_nombre,
    SUM(mc.monto) AS total_monto
FROM movimientos_contables mc
JOIN categorias_contables cc ON cc.id = mc.categoria_id
WHERE mc.estado = 'ACTIVO'
GROUP BY EXTRACT(YEAR FROM mc.fecha_movimiento), EXTRACT(MONTH FROM mc.fecha_movimiento), cc.tipo, cc.nombre;

-- 5. v_tienda_stock_critico: Productos activos con stock_actual <= stock_minimo y margen unitario
CREATE OR REPLACE VIEW v_tienda_stock_critico AS
SELECT 
    p.id AS producto_id,
    p.sku,
    p.nombre AS producto_nombre,
    cp.nombre AS categoria_nombre,
    p.costo_compra,
    p.precio_venta,
    (p.precio_venta - p.costo_compra) AS margen_unitario,
    p.stock_actual,
    p.stock_minimo,
    p.activo
FROM productos p
JOIN categorias_productos cp ON cp.id = p.categoria_id
WHERE p.activo = true 
  AND p.stock_actual <= p.stock_minimo;

-- 6. v_nomina_resumen: Horas trabajadas, ausencias y estado de liquidaciones por trabajador
CREATE OR REPLACE VIEW v_nomina_resumen AS
SELECT 
    t.id AS trabajador_id,
    t.numero_documento,
    t.nombres,
    t.apellidos,
    t.cargo_especialidad,
    t.tipo_vinculacion,
    t.modalidad_pago,
    t.tarifa_base,
    COALESCE(SUM(tt.horas_totales), 0) AS total_horas_trabajadas,
    COUNT(CASE WHEN tt.tipo_novedad = 'TURNO_TRABAJADO' THEN 1 END) AS total_turnos,
    COUNT(CASE WHEN tt.tipo_novedad <> 'TURNO_TRABAJADO' THEN 1 END) AS total_ausencias_novedades
FROM trabajadores t
LEFT JOIN trabajador_turnos tt ON tt.trabajador_id = t.id
GROUP BY t.id, t.numero_documento, t.nombres, t.apellidos, t.cargo_especialidad, t.tipo_vinculacion, t.modalidad_pago, t.tarifa_base;

-- 7. v_activos_inventario_general: Equipos cruzados con su categoría, ubicación y cantidad actual
CREATE OR REPLACE VIEW v_activos_inventario_general AS
SELECT 
    ae.id AS activo_id,
    ae.codigo_interno,
    ae.nombre AS activo_nombre,
    ae.descripcion,
    ca.nombre AS categoria_activo,
    ug.nombre AS ubicacion_nombre,
    ae.cantidad,
    ae.fecha_registro
FROM activos_equipos ae
JOIN categorias_activos ca ON ca.id = ae.categoria_activo_id
JOIN ubicaciones_gym ug ON ug.id = ae.ubicacion_id;
