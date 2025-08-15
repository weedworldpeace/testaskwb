package pg

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type PostgresConfig struct {
	Port     string `env:"POSTGRES_PORT"`
	Host     string `env:"POSTGRES_HOST"`
	User     string `env:"POSTGRES_USER"`
	Password string `env:"POSTGRES_PASSWORD"`
	DB       string `env:"POSTGRES_DB"`
}

type DB struct {
	Db *sqlx.DB
}

func New(cfg *PostgresConfig) *DB {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DB)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		panic(err)
	}

	if _, err = db.Conn(context.Background()); err != nil {
		panic(err)
	}

	return &DB{db}
}
