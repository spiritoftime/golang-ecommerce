package main

import (
	"context"
	"golang-prod-api/internal/env"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {

	ctx := context.Background()
	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=127.0.0.1 port=5433 user=postgres password=postgres dbname=ecom sslmode=disable"),
		},
	}

	// logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	// structured logging - use slog -> allows for level etc filter
	slog.SetDefault(logger)
	// database
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)
	logger.Info("connected to database", "dsn", cfg.db.dsn)
	api := application{
		config: cfg,
		db:     conn,
	}

	if err := api.run(api.mount()); err != nil {
		slog.Error("server failed to start", "error", err)
		// log.Printf("server has failed to start, err: %s", err)
		os.Exit(1)
	}
}
