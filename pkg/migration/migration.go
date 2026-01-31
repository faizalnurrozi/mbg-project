package migration

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/faizalnurrozi/mbg-project/internal/config"
)

// Migration represents a database migration
type Migration struct {
	Version     int
	Description string
	SQL         string
}

// Migrator handles database migrations
type Migrator struct {
	db         *sql.DB
	driver     string
	migrations []Migration
}

// NewMigrator creates a new migrator
func NewMigrator(db *sql.DB, driver string) *Migrator {
	return &Migrator{
		db:         db,
		driver:     driver,
		migrations: []Migration{},
	}
}

// LoadFromFS loads migrations from embedded filesystem
func (m *Migrator) LoadFromFS(fs embed.FS, dir string) error {
	entries, err := fs.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read migration directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		content, err := fs.ReadFile(dir + "/" + entry.Name())
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", entry.Name(), err)
		}

		// Parse migration version from filename (e.g., 001_create_users.sql)
		var version int
		var description string
		_, err = fmt.Sscanf(entry.Name(), "%d_%s", &version, &description)
		if err != nil {
			return fmt.Errorf("invalid migration filename format: %s", entry.Name())
		}

		description = strings.TrimSuffix(description, ".sql")

		m.migrations = append(m.migrations, Migration{
			Version:     version,
			Description: description,
			SQL:         string(content),
		})
	}

	// Sort migrations by version
	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].Version < m.migrations[j].Version
	})

	return nil
}

// Up runs all pending migrations
func (m *Migrator) Up() error {
	// Create migrations table if it doesn't exist
	if err := m.createMigrationsTable(); err != nil {
		return err
	}

	// Get current version
	currentVersion, err := m.getCurrentVersion()
	if err != nil {
		return err
	}

	// Run pending migrations
	for _, migration := range m.migrations {
		if migration.Version <= currentVersion {
			continue
		}

		fmt.Printf("Running migration %d: %s\n", migration.Version, migration.Description)

		// Begin transaction
		tx, err := m.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		// Execute migration
		if _, err := tx.Exec(migration.SQL); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d failed: %w", migration.Version, err)
		}

		// Record migration
		if err := m.recordMigration(tx, migration); err != nil {
			tx.Rollback()
			return err
		}

		// Commit transaction
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %d: %w", migration.Version, err)
		}

		fmt.Printf("Migration %d completed\n", migration.Version)
	}

	return nil
}

// Down rolls back the last migration
func (m *Migrator) Down() error {
	currentVersion, err := m.getCurrentVersion()
	if err != nil {
		return err
	}

	if currentVersion == 0 {
		return errors.New("no migrations to rollback")
	}

	// Remove migration record
	_, err = m.db.Exec("DELETE FROM schema_migrations WHERE version = ?", currentVersion)
	if err != nil {
		return fmt.Errorf("failed to remove migration record: %w", err)
	}

	fmt.Printf("Rolled back migration %d\n", currentVersion)
	return nil
}

// createMigrationsTable creates the schema_migrations table
func (m *Migrator) createMigrationsTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INT PRIMARY KEY,
			description VARCHAR(255) NOT NULL,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`

	if m.driver == "postgres" {
		query = `
			CREATE TABLE IF NOT EXISTS schema_migrations (
				version INT PRIMARY KEY,
				description VARCHAR(255) NOT NULL,
				applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			)
		`
	}

	_, err := m.db.Exec(query)
	return err
}

// getCurrentVersion gets the current migration version
func (m *Migrator) getCurrentVersion() (int, error) {
	var version int
	err := m.db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("failed to get current version: %w", err)
	}
	return version, nil
}

// recordMigration records a migration in the database
func (m *Migrator) recordMigration(tx *sql.Tx, migration Migration) error {
	_, err := tx.Exec(
		"INSERT INTO schema_migrations (version, description) VALUES (?, ?)",
		migration.Version,
		migration.Description,
	)
	if err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}
	return nil
}

// Status shows migration status
func (m *Migrator) Status() error {
	currentVersion, err := m.getCurrentVersion()
	if err != nil {
		return err
	}

	fmt.Printf("Current version: %d\n", currentVersion)
	fmt.Println("\nMigrations:")
	
	for _, migration := range m.migrations {
		status := "pending"
		if migration.Version <= currentVersion {
			status = "applied"
		}
		fmt.Printf("  [%s] %d: %s\n", status, migration.Version, migration.Description)
	}

	return nil
}

// NewMigratorFromConfig creates a migrator from config
func NewMigratorFromConfig(cfg *config.DatabaseConfig) (*Migrator, error) {
	var db *sql.DB
	var err error

	switch cfg.Driver {
	case "mysql":
		db, err = sql.Open("mysql", cfg.GetDSN())
	case "postgres":
		db, err = sql.Open("postgres", cfg.GetDSN())
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return NewMigrator(db, cfg.Driver), nil
}
