package cache

import (
	"fmt"

	"github.com/go-redis/redis/v8"
)

type Cache struct {
	Rd *redis.Client
}

type CacheConfig struct {
	RedisHost string `env:"REDIS_HOST"`
	RedisPort string `env:"REDIS_PORT"`
}

func New(cfg *CacheConfig) *Cache {
	return &Cache{redis.NewClient(&redis.Options{Addr: fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)})}
}
