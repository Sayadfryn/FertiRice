package database

import (
	"database/sql"
	"fmt"
	"time"
	_"github.com/go-sql-driver/mysql"
)

type ConnectionConfig struct {
	Driver          string
	Host            string
	Port            string
	User            string
	Password        string
	Database        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func CreateConnectionConfig(host, port, user, password, database string) ConnectionConfig {
	return ConnectionConfig{
		Driver:          "mysql",
		Host:            host,
		Port:            port,
		User:            user,
		Password:        password,
		Database:        database,
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	}
}

func BuildDSN(config ConnectionConfig) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
	)
}

func Connect(config ConnectionConfig) (*sql.DB, error) {
	dsn := BuildDSN(config)

	db, err := sql.Open(config.Driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	configurePool(db, config)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func configurePool(db *sql.DB, config ConnectionConfig) {
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
}

func TestConnection(db *sql.DB) error {
	if err := db.Ping(); err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	return nil
}

func CloseConnection(db *sql.DB) error {
	if db != nil {
		return db.Close()
	}
	return nil
}