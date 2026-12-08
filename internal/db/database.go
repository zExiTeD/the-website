package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitConnection(connection_string string) *pgxpool.Pool {
	pool, err := pgxpool.New(
		context.Background(), connection_string
	)

	if err != nil {
	}

	return pool
}
