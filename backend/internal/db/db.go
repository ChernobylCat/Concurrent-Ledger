package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	Writer *sql.DB
	Reader *sql.DB
}

func InitDB(dbPath string) (*DB, error) {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	// Writer connection: WAL mode, Single Writer
	// _txlock=immediate ensures transactions start with BEGIN IMMEDIATE to avoid busy loops
	writerDSN := fmt.Sprintf("file:%s?_journal=WAL&_synchronous=NORMAL&_busy_timeout=5000&_txlock=immediate", dbPath)
	writer, err := sql.Open("sqlite3", writerDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open writer db: %w", err)
	}

	// Critical: Serialize writes
	writer.SetMaxOpenConns(1)

	if err := writer.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping writer db: %w", err)
	}

	// Reader connection: WAL mode, Multiple Readers
	readerDSN := fmt.Sprintf("file:%s?_journal=WAL&_synchronous=NORMAL&_busy_timeout=5000", dbPath)
	reader, err := sql.Open("sqlite3", readerDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open reader db: %w", err)
	}

	reader.SetMaxOpenConns(10) // Allow concurrency for reads

	if err := reader.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping reader db: %w", err)
	}

	return &DB{
		Writer: writer,
		Reader: reader,
	}, nil
}

func (db *DB) Close() {
	db.Writer.Close()
	db.Reader.Close()
}
