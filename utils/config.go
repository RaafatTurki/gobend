package utils

import (
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Target        string        `env:"TARGET" env-required:"true"`
	ShutdownGrace time.Duration `env:"SHUTDOWN_GRACE" env-required:"true"`

	HttpAddr          string        `env:"HTTP_ADDR" env-required:"true"`
	HttpReadTimeout   time.Duration `env:"HTTP_READ_TIMEOUT" env-required:"true"`
	HttpWriteTimeout  time.Duration `env:"HTTP_WRITE_TIMEOUT" env-required:"true"`
	HttpIdleTimeout   time.Duration `env:"HTTP_IDLE_TIMEOUT" env-required:"true"`
}

func Load() (Config, error) {
	if err := godotenv.Load(".env"); err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
