package main

import (
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/meis1kqt/auth/internal/config"
	"github.com/meis1kqt/auth/internal/storage/postgres"
)

const (
	envLocal = "local"
	envDev = "dev"
	envProd = "prod"
)

func main() {

	cfg := config.MustLoad()

    dsn := fmt.Sprintf(
        "postgres://%s:%s@%s:%s/%s?sslmode=disable",

        cfg.DataBase.User,
        cfg.DataBase.Password,
        cfg.DataBase.Host,
        cfg.DataBase.Port,
        cfg.DataBase.DBName,
    )


    db , err := sql.Open("postgres", dsn)

    if err != nil {
        log.Fatalf("cannot open db: %v", err)
    }

    err = db.Ping()

    if err != nil {
        log.Fatalf("cannot connect to db: %v", err)
    }


    storage := postgres.New(db)

}

func setupLogger(env string) *slog.Logger {
    var logger *slog.Logger

    switch env {
    case envLocal:
        logger = slog.New(
            slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
        )
    case envDev:
        logger = slog.New(
            slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
        )
    case envProd:
        logger = slog.New(
            slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
        )
    }

    return logger
}