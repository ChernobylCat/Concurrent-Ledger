package main

import (
	"log"
	"os"
	"path/filepath"

	"chrono-cluster/backend/internal/api"
	"chrono-cluster/backend/internal/db"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// 1. Initialize DB
	cwd, _ := os.Getwd()
	dbPath := filepath.Join(cwd, "backend", "db", "ledger.db")
	database, err := db.InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to init DB: %v", err)
	}
	defer database.Close()

	// 2. Run Schema Migrations
	schemaPath := filepath.Join(cwd, "backend", "db", "schema.sql")
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		log.Fatalf("Failed to read schema: %v", err)
	}
	if _, err := database.Writer.Exec(string(schema)); err != nil {
		log.Fatalf("Failed to apply schema: %v", err)
	}
	
	// Seed one account if empty for testing
    // Check if any accounts exist
    var count int
    database.Reader.QueryRow("SELECT COUNT(*) FROM accounts").Scan(&count)
    if count == 0 {
        // Seed 'Bank' account and 'User' account
        // Assuming we have a helper or just raw SQL
        log.Println("Seeding initial accounts...")
        _, err = database.Writer.Exec(`
            INSERT INTO accounts (id, name, balance) VALUES 
            ('bank-001', 'Central Bank', 10000000000), -- 10k USD
            ('user-001', 'Alice', 0),
            ('user-002', 'Bob', 0);
        `)
        if err != nil {
             log.Printf("Failed to seed: %v", err)
        }
    }

	// 3. Setup Server
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS()) // Enable CORS for Next.js

	server := api.NewServer(database)

	e.POST("/transfer", server.TransferFundsHandler)
	e.GET("/balance/:id", server.GetBalanceHandler)
	e.GET("/statement/:id", server.GetStatementHandler)

	// 4. Start
	log.Println("Starting Ledger Service on :8080")
	if err := e.Start(":8080"); err != nil {
		e.Logger.Fatal(err)
	}
}
