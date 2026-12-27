-- =========================================================================
-- SEMILLA DEMO / DESARROLLO (apex-gym-erp)
-- =========================================================================

INSERT INTO disciplinas (id, nombre, descripcion, horario_general, activo) VALUES
(1, 'MMA', 'Artes Marciales Mixtas', 'Lunes a Viernes 7:00 PM', true),
(2, 'BJJ', 'Jiu-Jitsu Brasileño', 'Lunes, Miércoles, Viernes 8:00 PM', true),
(3, 'Kickboxing', 'Striking y combate de pie', 'Martes y Jueves 7:00 PM', true),
(4, 'Zumba', 'Entrenamiento rítmico cardiovascular', 'Lunes a Jueves 6:00 PM', true),
(5, 'Máquinas', 'Musculación y halterofilia', 'Lunes a Sábado 6:00 AM - 10:00 PM', true),
(6, 'Fisioterapia', 'Rehabilitación y recuperación deportiva', 'Lunes a Viernes 8:00 AM - 5:00 PM', true)
ON CONFLICT (nombre) DO NOTHING;

INSERT INTO planes (id, nombre, descripcion, modalidad, meses_duracion, dias_duracion, cantidad_sesiones, precio_actual, aplica_inscripcion, visible_en_web, activo) VALUES
(1, 'Plan Total MMA & BJJ', 'Acceso ilimitado a disciplinas de combate', 'PERIODO', 1, NULL, NULL, 180000, true, true, true),
(2, 'Plan Musculación & Zumba', 'Acceso a sala de máquinas y clases grupales', 'PERIODO', 1, NULL, NULL, 120000, true, true, true),
(3, 'Bono 10 Sesiones', 'Paquete de 10 sesiones libres', 'SESIONES', NULL, NULL, 10, 150000, false, true, true),
(4, 'Pase de Prueba Gratuito', 'Un día de prueba gratis', 'PRUEBA', NULL, 1, NULL, 0, false, false, true)
ON CONFLICT (nombre) DO NOTHING;

INSERT INTO plan_disciplinas (id, plan_id, disciplina_id, detalle_frecuencia) VALUES
(1, 1, 1, 'Ilimitado'),
(2, 1, 2, 'Ilimitado'),
(3, 2, 4, 'Ilimitado'),
(4, 2, 5, 'Ilimitado')
ON CONFLICT (plan_id, disciplina_id) DO NOTHING;

INSERT INTO clientes (id, usuario_id, tipo_documento, numero_documento, nombres, apellidos, telefono, email, fecha_nacimiento, habeas_data_aceptado_en, ya_uso_prueba_gratis, activo) VALUES
(1, NULL, 'CC', '1012345678', 'Carlos', 'Pérez Gómez', '+57 310 1112233', 'carlos.perez@example.com', '1992-05-14', NOW(), false, true),
(2, NULL, 'CC', '1023456789', 'María', 'Rodríguez López', '+57 320 2223344', 'maria.rodriguez@example.com', '1995-08-22', NOW(), false, true),
(3, NULL, 'CC', '1034567890', 'Andrés', 'González Silva', '+57 315 3334455', 'andres.gonzalez@example.com', '1990-11-03', NOW(), true, true),
(4, NULL, 'CC', '1045678901', 'Laura', 'Martínez Ruiz', '+57 311 4445566', 'laura.martinez@example.com', '1998-02-19', NOW(), false, true),
(5, NULL, 'CC', '1056789012', 'David', 'Ramírez Castro', '+57 318 5556677', 'david.ramirez@example.com', '1988-12-30', NOW(), false, true)
ON CONFLICT (email) DO NOTHING;

INSERT INTO categorias_productos (id, nombre, activo) VALUES
(1, 'Accesorios y Protección', true),
(2, 'Indumentaria', true),
(3, 'Bebidas e Hidratación', true)
ON CONFLICT (nombre) DO NOTHING;

INSERT INTO productos (id, categoria_id, sku, nombre, descripcion, costo_compra, precio_venta, stock_actual, stock_minimo, activo) VALUES
(1, 1, 'PROD-001', 'Protector Bucal Profesional', 'Protector termolabeable para combate', 15000, 35000, 25, 5, true),
(2, 1, 'PROD-002', 'Guantes de MMA 4oz', 'Guantes de cuero sintético para sparring', 45000, 95000, 12, 3, true),
(3, 2, 'PROD-003', 'Camiseta Oficial Apex', 'Camiseta algodón dry-fit', 20000, 50000, 30, 8, true),
(4, 3, 'PROD-004', 'Bebida Hidratante 500ml', 'Electrolitos y sales minerales', 3000, 6000, 50, 15, true)
ON CONFLICT (nombre) DO NOTHING;

INSERT INTO categorias_activos (id, nombre, activo) VALUES
(1, 'Equipos de Combate', true),
(2, 'Maquinaria Cardiovascular', true),
(3, 'Pesas y Musculación', true)
ON CONFLICT (nombre) DO NOTHING;

INSERT INTO ubicaciones_gym (id, nombre, descripcion, activo) VALUES
(1, 'Zona de Combate', 'Área de tatami y ring principal', true),
(2, 'Sala de Máquinas', 'Planta baja musculación y cardio', true),
(3, 'Consultorio Fisioterapia', 'Segundo piso área médica', true)
ON CONFLICT (nombre) DO NOTHING;

INSERT INTO activos_equipos (id, categoria_activo_id, ubicacion_id, codigo_interno, nombre, descripcion, cantidad, fecha_registro) VALUES
(1, 1, 1, 'EQ-001', 'Ring de Combate 6x6m', 'Ring profesional con lona de alta resistencia', 1, CURRENT_DATE),
(2, 1, 1, 'EQ-002', 'Tatami Profesional EVA', 'Pisos encajables alta densidad (100m2)', 100, CURRENT_DATE),
(3, 2, 2, 'EQ-003', 'Caminadora Eléctrica Pro', 'Caminadora comercial de alto tráfico', 6, CURRENT_DATE),
(4, 3, 2, 'EQ-004', 'Set Mancuernas Hexagonales', 'De 5lb hasta 50lb con rack', 1, CURRENT_DATE)
ON CONFLICT (codigo_interno) DO NOTHING;

INSERT INTO trabajadores (id, usuario_id, tarifa_aprobada_por_usuario_id, tipo_documento, numero_documento, nombres, apellidos, telefono, email, cargo_especialidad, tipo_vinculacion, modalidad_pago, tarifa_base, fecha_ingreso, activo) VALUES
(1, NULL, 1, 'CC', '79123456', 'Roberto', 'Sánchez', '+57 310 9998877', 'roberto.sanchez@apexgym.co', 'Head Coach MMA', 'CONTRATO_LABORAL', 'FIJO_MENSUAL', 2500000, '2025-01-15', true),
(2, NULL, 1, 'CC', '52345678', 'Ana', 'Giraldo', '+57 312 8887766', 'ana.giraldo@apexgym.co', 'Recepcionista Principal', 'CONTRATO_LABORAL', 'FIJO_MENSUAL', 1500000, '2025-02-01', true)
ON CONFLICT (email) DO NOTHING;

-- Sincronizar secuencias demo
SELECT setval(pg_get_serial_sequence('disciplinas', 'id'), coalesce(max(id), 1)) FROM disciplinas;
SELECT setval(pg_get_serial_sequence('planes', 'id'), coalesce(max(id), 1)) FROM planes;
SELECT setval(pg_get_serial_sequence('plan_disciplinas', 'id'), coalesce(max(id), 1)) FROM plan_disciplinas;
SELECT setval(pg_get_serial_sequence('clientes', 'id'), coalesce(max(id), 1)) FROM clientes;
SELECT setval(pg_get_serial_sequence('categorias_productos', 'id'), coalesce(max(id), 1)) FROM categorias_productos;
SELECT setval(pg_get_serial_sequence('productos', 'id'), coalesce(max(id), 1)) FROM productos;
SELECT setval(pg_get_serial_sequence('categorias_activos', 'id'), coalesce(max(id), 1)) FROM categorias_activos;
SELECT setval(pg_get_serial_sequence('ubicaciones_gym', 'id'), coalesce(max(id), 1)) FROM ubicaciones_gym;
SELECT setval(pg_get_serial_sequence('activos_equipos', 'id'), coalesce(max(id), 1)) FROM activos_equipos;
SELECT setval(pg_get_serial_sequence('trabajadores', 'id'), coalesce(max(id), 1)) FROM trabajadores;
