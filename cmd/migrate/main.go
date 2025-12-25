package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/sonsonha/e-commerce-api-go/internal/config"
	"github.com/sonsonha/e-commerce-api-go/internal/database"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Read migration file
	migrationFile := "internal/database/migrations.sql"
	if len(os.Args) > 1 {
		migrationFile = os.Args[1]
	}

	sql, err := os.ReadFile(migrationFile)
	if err != nil {
		log.Fatalf("Failed to read migration file: %v", err)
	}

	// Split SQL statements
	// PostgreSQL doesn't support multiple statements in one query
	// Need to split by semicolon
	statements := strings.Split(string(sql), ";")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Execute each statement
	for i, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		// Skip comments
		if strings.HasPrefix(stmt, "--") {
			continue
		}

		// Execute statement
		_, err := database.DB.Exec(ctx, stmt)
		if err != nil {
			log.Fatalf("Failed to execute statement %d: %v\nStatement: %s", i+1, err, stmt)
		}

		fmt.Printf("Executed statement %d\n", i+1)
	}

	fmt.Println("Migration completed successfully!")
}
