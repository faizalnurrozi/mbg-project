package main

import (
	"fmt"
	"os"

	"github.com/faizalnurrozi/mbg-project/internal/config"
	"github.com/faizalnurrozi/mbg-project/pkg/database"
	"github.com/faizalnurrozi/mbg-project/pkg/migration"
	
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: migrate [up|down|status]")
		os.Exit(1)
	}

	command := os.Args[1]

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	db, err := database.New(&cfg.Database)
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// migrationPath is relative to the binary location or project root
	// Since we are running from project root, migrations/mysql/ or migrations/postgres/
	driver := cfg.Database.Driver
	migrator := migration.NewMigrator(db.SQLDB, driver)

	switch command {
	case "up":
		if err := migrator.Up(); err != nil {
			fmt.Printf("Migration failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Migrations completed successfully")
	case "down":
		if err := migrator.Down(); err != nil {
			fmt.Printf("Rollback failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Rollback completed successfully")
	case "status":
		fmt.Println("Status check not fully implemented in CLI yet")
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}
