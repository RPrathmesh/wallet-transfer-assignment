package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"wallet-transfer-assignment/internal/models"

	"github.com/goccy/go-yaml"
	_ "github.com/lib/pq"
)

func LoadConfig(filename string) (*models.Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var cfg models.Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func NewPostgres(pgConfig *models.Config) *sql.DB {
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		pgConfig.PgConfig.DBUser, pgConfig.PgConfig.DBPassword, pgConfig.PgConfig.DBHost, pgConfig.PgConfig.DBPort, pgConfig.PgConfig.DBName,
	)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	return db
}
