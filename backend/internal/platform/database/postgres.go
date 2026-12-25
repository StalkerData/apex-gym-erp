package database

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMaxConns          = 20
	defaultMinConns          = 2
	defaultMaxConnLifetime   = 1 * time.Hour
	defaultMaxConnIdleTime   = 30 * time.Minute
	defaultHealthCheckPeriod = 1 * time.Minute
	connectTimeout           = 5 * time.Second
)

// NewPool inicializa y verifica el pool de conexiones pgxpool hacia PostgreSQL.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("error parseando configuración de PostgreSQL: %w", err)
	}

	poolCfg.MaxConns = defaultMaxConns
	poolCfg.MinConns = defaultMinConns
	poolCfg.MaxConnLifetime = defaultMaxConnLifetime
	poolCfg.MaxConnIdleTime = defaultMaxConnIdleTime
	poolCfg.HealthCheckPeriod = defaultHealthCheckPeriod

	// Garantiza zona horaria Colombia en cada conexión nueva del pool.
	poolCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, execErr := conn.Exec(ctx, "SET TIME ZONE 'America/Bogota'")
		return execErr
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("error creando pool de PostgreSQL: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("error conectando a PostgreSQL: %w", err)
	}

	return pool, nil
}

// WithTxAndAudit ejecuta fn dentro de una transacción PostgreSQL estableciendo
// SET LOCAL app.current_user_id para que los triggers de auditoría registren al usuario.
func WithTxAndAudit(ctx context.Context, pool *pgxpool.Pool, userID int64, fn func(tx pgx.Tx) error) error {
	if pool == nil {
		return errors.New("pool de base de datos no inicializado")
	}

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("error iniciando transacción: %w", err)
	}

	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			_ = rbErr
		}
	}()

	// set_config(..., true) es equivalente a SET LOCAL y soporta parámetros seguros $1.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.current_user_id', $1, true)", strconv.FormatInt(userID, 10)); err != nil {
		return fmt.Errorf("error estableciendo app.current_user_id: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("error confirmando transacción: %w", err)
	}

	return nil
}
