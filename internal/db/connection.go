package db

import (
	"context"
	"fmt"
	"time"
	"user-management-api/internal/config"
	"user-management-api/internal/db/sqlc"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *sqlc.Queries

func InitDB() error {
	connStr := config.LoadConfig().DNS()
	conf, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return err
	}
	conf.MaxConns = 10
	conf.MinConns = 5
	conf.MaxConnLifetime = 30 * time.Minute
	conf.MaxConnIdleTime = 5 * time.Minute
	conf.HealthCheckPeriod = 1 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	DBpool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %v", err)
	}
	DB = sqlc.New(DBpool)
	if err = DBpool.Ping(ctx); err != nil {
		return fmt.Errorf("unable to ping database: %v", err)
	}

	return nil
}
