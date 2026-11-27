// Command migrate runs database migrations from the ./migrations folder using golang-migrate.
//
//	go run ./cmd/migrate up                       apply all pending migrations
//	go run ./cmd/migrate down                     roll back the last migration
//	go run ./cmd/migrate version                  print the current version
//	go run ./cmd/migrate create <name>            create a new timestamped up/down file pair
//	go run ./cmd/migrate -env tests/.test.env up  use another env file (the E2E test database)
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

const migrationsDirectory = "migrations"

func main() {
	envFile := flag.String("env", ".env", "env file with the DB_* settings")
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		log.Fatal("usage: migrate [-env file] up | down | version | create <name>")
	}

	// Overload, so the file wins over variables already set in the shell
	if err := godotenv.Overload(*envFile); err != nil {
		log.Fatalf("cannot load %s: %v", *envFile, err)
	}

	if args[0] == "create" {
		createMigrationFiles(args)
		return
	}
	runMigration(args[0])
}

func buildDatabaseURL() string {
	databaseURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")),
		Host:     fmt.Sprintf("%s:%s", os.Getenv("DB_HOST"), os.Getenv("DB_PORT")),
		Path:     os.Getenv("DB_NAME"),
		RawQuery: "sslmode=disable",
	}
	return databaseURL.String()
}

func runMigration(command string) {
	m, err := migrate.New("file://"+migrationsDirectory, buildDatabaseURL())
	if err != nil {
		log.Fatalf("cannot start migrate: %v", err)
	}
	defer m.Close()

	switch command {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	case "version":
		printVersion(m)
		return
	default:
		log.Fatalf("unknown command %q", command)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		fmt.Println("no change: already on the latest migration")
		return
	}
	if err != nil {
		log.Fatalf("migrate %s failed: %v", command, err)
	}
	fmt.Printf("migrate %s done\n", command)
	printVersion(m)
}

func printVersion(m *migrate.Migrate) {
	version, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		fmt.Println("version: none (no migration applied)")
		return
	}
	if err != nil {
		log.Fatalf("cannot read version: %v", err)
	}
	fmt.Printf("version: %d dirty: %t\n", version, dirty)
}

func createMigrationFiles(args []string) {
	if len(args) < 2 {
		log.Fatal("usage: migrate create <name>")
	}
	timestamp := time.Now().UTC().Format("20060102150405")
	for _, direction := range []string{"up", "down"} {
		fileName := fmt.Sprintf("%s_%s.%s.sql", timestamp, args[1], direction)
		filePath := filepath.Join(migrationsDirectory, fileName)
		if err := os.WriteFile(filePath, []byte(""), 0o644); err != nil {
			log.Fatalf("cannot create %s: %v", filePath, err)
		}
		fmt.Println("created", filePath)
	}
}
