package config

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DbConnect() (*pgxpool.Pool, error) {
	urlString := "postgres://razhar:12345@localhost:5432/raz_db"

	return pgxpool.New(context.Background(), urlString)
}