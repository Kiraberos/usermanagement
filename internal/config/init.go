package config

import (
	"task-4.1-user-management/internal/logger"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Logger   logger.Config
}

type ServerConfig struct {
	Port         string        `env:"SERVER_PORT" default:"8080"`
	ReadTimeout  time.Duration `env:"SERVER_READ_TIMEOUT" default:"10s"`
	WriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT" default:"10s"`
}

type DatabaseConfig struct {
	URI             string `env:"MONGO_URI" default:"mongodb://root:root@localhost:27017"`
	Name            string `env:"MONGO_DB_NAME" default:"user_management"`
	CollectionUsers string `env:"MONGO_COLLECTION_USERS" default:"users"`
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}

	if err := env.Parse(&cfg.Server); err != nil {
		return nil, err
	}

	if err := env.Parse(&cfg.Database); err != nil {
		return nil, err
	}

	return cfg, nil
}
