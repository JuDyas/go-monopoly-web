package database

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectPool(
	ctx context.Context,
	minConns int, maxConns int,
	host, port, user, password, dbName string, logger *slog.Logger,
) (*pgxpool.Pool, error) {
	logger.Info("connecting to database",
		slog.String("host", host),
		slog.String("port", port),
		slog.String("db_name", dbName),
		slog.String("user", user),
		slog.Int("min_conns", minConns),
		slog.Int("max_conns", maxConns),
	)
	conString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, password, host, port, dbName,
	)
	config, err := pgxpool.ParseConfig(conString)
	if err != nil {
		return nil, err
	}

	config.MaxConns = int32(maxConns)
	config.MinConns = int32(minConns)

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}
