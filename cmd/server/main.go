package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	"hyve-apps/app"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var migrateFlag = flag.Bool("migrate", false, "Run database migrations")
	flag.Parse()

	if *migrateFlag {
		if err := runMigrations(); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		return
	}

	// Create and run the application
	ctx := context.Background()
	app := app.New(ctx)
	app.Build().Serve()
}

func runMigrations() error {
	// For migrations, we'll use environment variables or defaults
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "hyve_apps")
	dbUser := getEnv("DB_USER", "hyve_apps_user")
	dbPassword := getEnv("DB_PASSWORD", "hyve_apps_password")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		return fmt.Errorf("failed to create migration driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance("file:///Users/biancanicholson/Projects/products.api.go/app/drivers/db/migrations", "mysql", driver)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Migrations completed successfully")
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
