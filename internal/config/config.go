package config

import (
	"hse-project/pkg/pool"
	"hse-project/pkg/token"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	token.TokenCfg
	pool.PostgresCfg

	ServerPort string `env:"APP_PORT" env-default:"8000"`
}

func NewConfig() (*Config, error) {
	var cfg Config

	err := cleanenv.ReadEnv(&cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
