package config

import (
	"time"

	"task-4.1-user-management/internal/logger"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Logger   logger.Config
	JWT      JWTConfig
	Admin    AdminConfig
}

type ServerConfig struct {
	Port         string        `env:"SERVER_PORT" default:"8080"`
	GRPCPort     string        `env:"GRPC_PORT" default:"9080"`
	ReadTimeout  time.Duration `env:"SERVER_READ_TIMEOUT" default:"10s"`
	WriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT" default:"10s"`
}

type DatabaseConfig struct {
	URI             string `env:"MONGO_URI" default:"mongodb://root:root@localhost:27017"`
	Name            string `env:"MONGO_DB_NAME" default:"user_management"`
	CollectionUsers string `env:"MONGO_COLLECTION_USERS" default:"users"`
	CollectionVotes string `env:"MONGO_COLLECTION_VOTES" default:"votes"`
}

type RedisConfig struct {
	Addr     string `env:"REDIS_ADDR" default:"localhost:6379"`
	Username string `env:"REDIS_USERNAME" default:"redis"`
	Password string `env:"REDIS_PASSWORD" default:"redis"`
	DB       int    `env:"REDIS_DB" default:"0"`
}

type JWTConfig struct {
	Secret string        `env:"JWT_SECRET" default:"your-256-bit-secret"`
	TTL    time.Duration `env:"JWT_TTL" default:"24h"`
}

type AdminConfig struct {
	Email     string `env:"ADMIN_EMAIL" default:"admin@example.com"`
	Password  string `env:"ADMIN_PASSWORD" default:"admin123456"`
	FirstName string `env:"ADMIN_FIRST_NAME" default:"Admin"`
	LastName  string `env:"ADMIN_LAST_NAME" default:"User"`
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

	if err := env.Parse(&cfg.Redis); err != nil {
		return nil, err
	}

	if err := env.Parse(&cfg.JWT); err != nil {
		return nil, err
	}

	if err := env.Parse(&cfg.Admin); err != nil {
		return nil, err
	}

	return cfg, nil
}
