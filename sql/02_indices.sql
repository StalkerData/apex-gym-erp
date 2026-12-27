-- =========================================================================
-- ÍNDICES DE RENDIMIENTO (apex-gym-erp)
-- =========================================================================

CREATE INDEX idx_clientes_documento ON clientes (tipo_documento, numero_documento);
CREATE INDEX idx_clientes_nombre ON clientes (apellidos, nombres);

CREATE INDEX idx_suscripciones_estado_fin ON suscripciones (estado, fecha_fin);
CREATE INDEX idx_suscripciones_cliente ON suscripciones (cliente_id, estado);

CREATE INDEX idx_pagos_fecha ON pagos_recibos (fecha_pago);
CREATE INDEX idx_pagos_caja_fecha ON pagos_recibos (caja_turno_id, fecha_pago);
CREATE INDEX idx_pagos_cliente ON pagos_recibos (cliente_id);

CREATE INDEX idx_movimientos_fecha ON movimientos_contables (fecha_movimiento);
CREATE INDEX idx_movimientos_categoria ON movimientos_contables (categoria_id);

CREATE INDEX idx_auditoria_tabla_registro ON auditoria_bitacora (tabla_afectada, registro_id);
CREATE INDEX idx_auditoria_usuario ON auditoria_bitacora (usuario_id);
CREATE INDEX idx_auditoria_fecha ON auditoria_bitacora (fecha_hora);
