package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const (
	DBDir = ".tracky"
	DBName = "events.db"
)

func ConnectToDB() (*sql.DB, error) {
	homeDir, err := os.UserHomeDir()
    if err != nil {
        return nil, fmt.Errorf("error getting home directory: %w", err)
    }

    dbDir := filepath.Join(homeDir, DBDir)
    dbPath := filepath.Join(dbDir, DBName)

	// Create directory if doesn't exist
    if err := os.MkdirAll(dbDir, 0755); err != nil {
        return nil, fmt.Errorf("error creating tracky directory: %w", err)
    }

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	if err := initializeSchema(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("error initializing database schema: %w", err)
	}

	return db, nil
}

func initializeSchema(db *sql.DB) error {
	return CreateTables(db)
}
