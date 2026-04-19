package config

import (
	"fmt"
	"os"
)

// Config holds process-wide settings loaded from the environment.
type Config struct {
	MySQLDSN        string
	MySQLMigrateDir string
}

// Load reads configuration from environment variables. MySQL DSN is built from
// MYSQL_USER, MYSQL_PASSWORD, MYSQL_HOST, MYSQL_PORT, MYSQL_DATABASE.
func Load() *Config {
	host := getenvDefault("MYSQL_HOST", "localhost")
	port := getenvDefault("MYSQL_PORT", "3306")
	user := os.Getenv("MYSQL_USER")
	pass := os.Getenv("MYSQL_PASSWORD")
	dbname := os.Getenv("MYSQL_DATABASE")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=UTC&multiStatements=true",
		user, pass, host, port, dbname)

	dir := getenvDefault("GOOSE_MIGRATION_DIR", "db/migrations")
	return &Config{
		MySQLDSN:        dsn,
		MySQLMigrateDir: dir,
	}
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
