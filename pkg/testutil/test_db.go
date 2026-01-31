package testutil

import (
	"fmt"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func SetupTestDB() (*gorm.DB, func(), error) {
	return SetupTestDBWithName("mbg-test")
}

// SetupTestDBWithName initializes a database with a specific name for isolation
func SetupTestDBWithName(name string) (*gorm.DB, func(), error) {
	var dialector gorm.Dialector
	
	dbDriver := os.Getenv("TEST_DB_DRIVER")
	if dbDriver == "" {
		dbDriver = "sqlite"
	}

	switch dbDriver {
	case "sqlite":
		dialector = sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", name))
	case "mysql":
		dsn := os.Getenv("TEST_DB_DSN")
		if dsn == "" {
			dsn = "root:@tcp(localhost:3306)/mbg_test?charset=utf8mb4&parseTime=True&loc=Local"
		}
		dialector = mysql.Open(dsn)
	case "postgres":
		dsn := os.Getenv("TEST_DB_DSN")
		if dsn == "" {
			dsn = "host=localhost port=5432 user=mbg_user password=mbg_pass dbname=mbg_test sslmode=disable"
		}
		dialector = postgres.Open(dsn)
	default:
		return nil, nil, fmt.Errorf("unsupported test database driver: %s", dbDriver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to test database: %w", err)
	}

	// Cleanup function to be called after tests
	cleanup := func() {
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.Close()
		}
	}

	return db, cleanup, nil
}

// MigrateSchemas runs AutoMigrate for the provided entities
func MigrateSchemas(db *gorm.DB, entities ...interface{}) error {
	return db.AutoMigrate(entities...)
}

// ClearTables truncates or deletes all data from specified tables
func ClearTables(db *gorm.DB, tables ...string) {
	for _, table := range tables {
		if strings.Contains(db.Dialector.Name(), "sqlite") {
			db.Exec(fmt.Sprintf("DELETE FROM %s", table))
		} else {
			db.Exec(fmt.Sprintf("TRUNCATE TABLE %s", table))
		}
	}
}
