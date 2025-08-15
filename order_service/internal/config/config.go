package config

import (
	"testask/internal/transport"
	"testask/pkg/data/cache"
	"testask/pkg/data/pg"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	pg.PostgresConfig
	transport.ServerConfig
	cache.CacheConfig
}

func New() Config {
	cfg := Config{}

	err := cleanenv.ReadEnv(&cfg)
	if err != nil {
		panic("failed to load config")
	}

	return cfg
}
