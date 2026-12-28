-- =========================================================================
-- SEMILLA DE PRODUCCIÓN (apex-gym-erp)
-- =========================================================================

INSERT INTO roles (id, codigo, nombre, descripcion) VALUES
(1, 'ADMIN', 'Administrador', 'Control total del sistema'),
(2, 'RECEPCION', 'Recepción', 'Gestión de socios, ventas POS y suscripciones'),
(3, 'ENTRENADOR', 'Entrenador', 'Asistencia, turnos y portal de entrenador'),
(4, 'CONTADOR', 'Contador', 'Consulta de libros contables, finanzas e informes (solo lectura)'),
(5, 'SOCIO', 'Socio', 'Portal del socio y autogestión')
ON CONFLICT (codigo) DO NOTHING;

INSERT INTO permisos (id, codigo, modulo, descripcion) VALUES
(1, 'usuarios:read', 'seguridad', 'Ver usuarios'),
(2, 'usuarios:write', 'seguridad', 'Crear y editar usuarios'),
(3, 'auditoria:read', 'seguridad', 'Consultar visor de auditoría'),
(4, 'configuracion:write', 'configuracion', 'Modificar configuración maestra y parámetros'),
(5, 'clientes:read', 'clientes', 'Ver fichas de socios'),
(6, 'clientes:write', 'clientes', 'Crear y editar socios'),
(7, 'suscripciones:write', 'suscripciones', 'Gestionar suscripciones y renovaciones'),
(8, 'pos:write', 'pagos', 'Realizar cobros y arqueos de caja'),
(9, 'inventario:write', 'inventario', 'Gestionar inventario y stock'),
(10, 'personal:write', 'personal', 'Gestionar trabajadores y nómina'),
(11, 'contabilidad:read', 'contabilidad', 'Consultar balance y libros contables')
ON CONFLICT (codigo) DO NOTHING;

INSERT INTO roles_permisos (rol_id, permiso_id)
SELECT 1, id FROM permisos
ON CONFLICT (rol_id, permiso_id) DO NOTHING;

INSERT INTO usuarios (id, rol_id, creado_por_usuario_id, email, password_hash, activo) VALUES
(1, 1, NULL, 'admin@apexgym.co', '$argon2id$v=19$m=65536,t=3,p=4$o7W5iiJcf46uyTUZplc8YA$5ukVlqf/rHkOPZyqc/uYiaXiJGikRNyIlJ1LqCKPXBA', true)
ON CONFLICT (email) DO NOTHING;

INSERT INTO metodos_pago (id, codigo, nombre, requiere_referencia, es_online, activo) VALUES
(1, 'CASH', 'Efectivo', false, false, true),
(2, 'BRE_B', 'Bre-B', true, true, true),
(3, 'NEQUI', 'Nequi', true, true, true),
(4, 'DAVIPLATA', 'Daviplata', true, true, true),
(5, 'BANCOLOMBIA', 'Bancolombia', true, true, true),
(6, 'GATEWAY_WOMPI', 'Wompi (Pasarela)', true, true, true)
ON CONFLICT (codigo) DO NOTHING;

INSERT INTO categorias_contables (id, tipo, nombre, activo) VALUES
(1, 'INGRESO', 'Suscripciones y Membresías', true),
(2, 'INGRESO', 'Ventas de Tienda POS', true),
(3, 'EGRESO', 'Nómina y Honorarios', true),
(4, 'EGRESO', 'Gastos Operativos y Servicios', true)
ON CONFLICT (tipo, nombre) DO NOTHING;

INSERT INTO configuracion_negocio (id, nombre_comercial, nit, direccion, telefono, email_contacto, logo_url, texto_habeas_data, texto_pie_recibo) VALUES
(1, 'Apex Gym & Combat Club', '900123456-1', 'Calle 100 # 15-20, Bogotá', '+57 300 1234567', 'contacto@apexgym.co', NULL, 'Autorizo el tratamiento de datos personales conforme a la Ley 1581 de 2012 y políticas de Apex Gym.', 'Conserve este recibo para cualquier reclamación. ¡Entrena al máximo nivel!')
ON CONFLICT (id) DO NOTHING;

INSERT INTO parametros_sistema (id, anio_vigencia, smmlv, auxilio_transporte, horas_max_semanales, porcentaje_salud_empleado, porcentaje_pension_empleado, porcentaje_salud_empleador, porcentaje_pension_empleador, dias_alerta_por_vencer, prefijo_recibos, valor_inscripcion_default, activo) VALUES
(1, 2026, 1423500, 162000, 48, 4.00, 4.00, 8.50, 12.00, 5, 'REC-', 50000, true)
ON CONFLICT (anio_vigencia) DO NOTHING;

INSERT INTO landing_secciones (id, codigo_seccion, titulo, subtitulo, contenido, imagen_fondo_url, color_fondo, orden, visible) VALUES
(1, 'hero', 'Entrena al Máximo Nivel', 'Centro deportivo multidisciplinario y academia de combate', 'Construye disciplina, fuerza y técnica con instructores de élite.', NULL, '#09090b', 1, true),
(2, 'disciplinas', 'Nuestras Disciplinas', 'Descubre todas las opciones que tenemos para ti', 'MMA, BJJ, Kickboxing, Zumba, Máquinas y Fisioterapia.', NULL, '#18181b', 2, true),
(3, 'planes', 'Planes y Membresías', 'Elige el plan que mejor se adapte a tus objetivos', 'Tarifas transparentes y sin cláusulas ocultas.', NULL, '#09090b', 3, true)
ON CONFLICT (codigo_seccion) DO NOTHING;

INSERT INTO plantillas_email (id, codigo, asunto, cuerpo_html, activo) VALUES
(1, 'SUSCRIPCION_VENCIDA', 'Tu membresía en Apex Gym ha vencido', '<p>Hola {nombres}, tu membresía ha vencido. Renueva ahora para continuar entrenando al máximo nivel.</p>', true),
(2, 'SUSCRIPCION_POR_VENCER', 'Tu membresía está próxima a vencer', '<p>Hola {nombres}, tu membresía vence el {fecha_fin}. ¡No olvides renovar a tiempo!</p>', true)
ON CONFLICT (codigo) DO NOTHING;

-- Sincronizar secuencias
SELECT setval(pg_get_serial_sequence('roles', 'id'), coalesce(max(id), 1)) FROM roles;
SELECT setval(pg_get_serial_sequence('permisos', 'id'), coalesce(max(id), 1)) FROM permisos;
SELECT setval(pg_get_serial_sequence('roles_permisos', 'id'), coalesce(max(id), 1)) FROM roles_permisos;
SELECT setval(pg_get_serial_sequence('usuarios', 'id'), coalesce(max(id), 1)) FROM usuarios;
SELECT setval(pg_get_serial_sequence('metodos_pago', 'id'), coalesce(max(id), 1)) FROM metodos_pago;
SELECT setval(pg_get_serial_sequence('categorias_contables', 'id'), coalesce(max(id), 1)) FROM categorias_contables;
SELECT setval(pg_get_serial_sequence('parametros_sistema', 'id'), coalesce(max(id), 1)) FROM parametros_sistema;
SELECT setval(pg_get_serial_sequence('landing_secciones', 'id'), coalesce(max(id), 1)) FROM landing_secciones;
SELECT setval(pg_get_serial_sequence('plantillas_email', 'id'), coalesce(max(id), 1)) FROM plantillas_email;
