package main

import (
	"errors"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/Sabbir185/crawling/config"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatalf("Usage: %s <up | down>", os.Args[0])
	}

	cnf := config.LoadConfig()
	m, err := migrate.New("file://"+cnf.DB.MigrationsPath, cnf.DB.MigrationUrl())
	if err != nil {
		log.Fatalf("Migration setup failed: %v", err)
	}
	defer m.Close()

	switch os.Args[1] {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	default:
		log.Fatalf("Unknown command %q, use up or down", os.Args[1])
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("Migration %s failed: %v", os.Args[1], err)
	}
	log.Printf("Migration %s completed", os.Args[1])
}
