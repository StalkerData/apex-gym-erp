-- name: ListCategoriasProductos :many
SELECT id, nombre, activo
FROM categorias_productos
WHERE (sqlc.narg(activo)::BOOLEAN IS NULL OR activo = sqlc.narg(activo)::BOOLEAN)
ORDER BY nombre;

-- name: GetCategoriaProductoByID :one
SELECT id, nombre, activo
FROM categorias_productos
WHERE id = $1;

-- name: CreateCategoriaProducto :one
INSERT INTO categorias_productos (nombre, activo)
VALUES ($1, $2)
RETURNING id, nombre, activo;

-- name: ListProductos :many
SELECT p.id, p.categoria_id, p.sku, p.nombre, p.descripcion, p.costo_compra, p.precio_venta, p.stock_actual, p.stock_minimo, p.activo,
       cp.nombre AS categoria_nombre
FROM productos p
JOIN categorias_productos cp ON cp.id = p.categoria_id
WHERE (sqlc.narg(categoria_id)::BIGINT IS NULL OR p.categoria_id = sqlc.narg(categoria_id)::BIGINT)
  AND (sqlc.narg(activo)::BOOLEAN IS NULL OR p.activo = sqlc.narg(activo)::BOOLEAN)
  AND (sqlc.narg(solo_stock_critico)::BOOLEAN IS NULL OR (sqlc.narg(solo_stock_critico)::BOOLEAN = true AND p.stock_actual <= p.stock_minimo))
  AND (sqlc.narg(busqueda)::TEXT IS NULL OR p.nombre ILIKE '%' || sqlc.narg(busqueda)::TEXT || '%' OR p.sku ILIKE '%' || sqlc.narg(busqueda)::TEXT || '%')
ORDER BY p.nombre
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(desplazamiento);

-- name: GetProductoByID :one
SELECT p.id, p.categoria_id, p.sku, p.nombre, p.descripcion, p.costo_compra, p.precio_venta, p.stock_actual, p.stock_minimo, p.activo,
       cp.nombre AS categoria_nombre
FROM productos p
JOIN categorias_productos cp ON cp.id = p.categoria_id
WHERE p.id = $1;

-- name: CreateProducto :one
INSERT INTO productos (categoria_id, sku, nombre, descripcion, costo_compra, precio_venta, stock_actual, stock_minimo, activo)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, categoria_id, sku, nombre, descripcion, costo_compra, precio_venta, stock_actual, stock_minimo, activo;

-- name: UpdateProducto :exec
UPDATE productos
SET categoria_id = $2,
    sku = $3,
    nombre = $4,
    descripcion = $5,
    costo_compra = $6,
    precio_venta = $7,
    stock_minimo = $8,
    activo = $9
WHERE id = $1;

-- name: UpdateProductoStock :exec
UPDATE productos
SET stock_actual = $2
WHERE id = $1;

-- name: CreateInventarioMovimiento :one
INSERT INTO inventario_movimientos (producto_id, pago_id, usuario_id, tipo_movimiento, cantidad, stock_anterior, stock_nuevo, observacion)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, producto_id, pago_id, usuario_id, tipo_movimiento, cantidad, stock_anterior, stock_nuevo, observacion, fecha;

-- name: ListInventarioMovimientosByProducto :many
SELECT im.id, im.producto_id, im.pago_id, im.usuario_id, im.tipo_movimiento, im.cantidad, im.stock_anterior, im.stock_nuevo, im.observacion, im.fecha,
       u.email AS usuario_email
FROM inventario_movimientos im
JOIN usuarios u ON u.id = im.usuario_id
WHERE im.producto_id = $1
ORDER BY im.fecha DESC
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(desplazamiento);

-- name: GetProductoForUpdate :one
SELECT id, categoria_id, sku, nombre, descripcion, costo_compra, precio_venta, stock_actual, stock_minimo, activo
FROM productos
WHERE id = $1
FOR UPDATE;
