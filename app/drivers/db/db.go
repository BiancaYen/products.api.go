package db

import (
	"database/sql"
	"fmt"
	"time"

	"hyve-apps/app/config"
	sqlc "hyve-apps/app/drivers/db/gen"

	_ "github.com/go-sql-driver/mysql"
)

type Database interface {
	Close() error
	Ping() error
	Queries() *sqlc.Queries
}

type database struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func New(config *config.Values) (Database, error) {
	db, err := sql.Open("mysql", config.Database.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	queries := sqlc.New(db)

	return &database{
		db:      db,
		queries: queries,
	}, nil
}

func (d *database) Close() error {
	return d.db.Close()
}

func (d *database) Ping() error {
	return d.db.Ping()
}

func (d *database) Queries() *sqlc.Queries {
	return d.queries
}
