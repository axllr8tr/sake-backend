package sake_db

import (
	"context" // Background

	"github.com/axllr8tr/sake-backend/internal/cfg"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var MetaPool *pgxpool.Pool

func Initialize() error {
	err := MetaSetup()
	if err != nil {
		return err
	}

	err = MetaPool.Ping(context.Background())
	if err != nil {
		return err
	}
	return nil
}

func MetaSetup() error {
	metaPool, err := pgxpool.New(context.Background(), sake_cfg.DatabaseConfig.MetaConnect)
	MetaPool = metaPool // NOTE: Not good
	return err
}

func MetaQuery(query string, argv ...any) (pgx.Rows, error) {
	return MetaPool.Query(context.Background(), query, argv...)
}

func MetaQRow(query string, argv ...any) pgx.Row {
	return MetaPool.QueryRow(context.Background(), query, argv...)
}

func MetaExec(query string, argv ...any) (pgconn.CommandTag, error) {
	return MetaPool.Exec(context.Background(), query, argv...)
}
