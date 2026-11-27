package config

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func ConnectDB() (*sql.DB, error) {
	if err := loadDotEnv(); err != nil {
		return nil, err
	}

	host := envOrDefault("DB_HOST", "localhost")
	port := envOrDefault("DB_PORT", "3306")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")

	if user == "" {
		return nil, errors.New("variabel DB_USER wajib diisi")
	}
	if name == "" {
		return nil, errors.New("variabel DB_NAME wajib diisi")
	}

	driverConfig := mysql.NewConfig()
	driverConfig.User = user
	driverConfig.Passwd = password
	driverConfig.Net = "tcp"
	driverConfig.Addr = net.JoinHostPort(host, port)
	driverConfig.DBName = name
	driverConfig.ParseTime = true
	driverConfig.Params = map[string]string{"charset": "utf8mb4"}

	db, err := sql.Open("mysql", driverConfig.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("membuka koneksi MySQL: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("memeriksa koneksi MySQL: %w", err)
	}

	return db, nil
}

func loadDotEnv() error {
	for _, path := range []string{
		".env",
		filepath.Join("backend", ".env"),
		filepath.Join("..", ".env"),
	} {
		_, err := os.Stat(path)
		if err == nil {
			if err := godotenv.Load(path); err != nil {
				return fmt.Errorf("memuat konfigurasi %s: %w", path, err)
			}
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("memeriksa konfigurasi %s: %w", path, err)
		}
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
