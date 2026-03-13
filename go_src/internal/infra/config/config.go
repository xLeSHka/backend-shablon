package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	ServerPort int    `env:"SERVER_PORT" env-default:"8080"`
	ServerHost string `env:"SERVER_HOST" env-default:"localhost"`
	ServerUrl  string

	DbUrl string

	DbHost     string `env:"DB_HOST" env-default:"localhost"`
	DbPort     int    `env:"DB_PORT" env-default:"5432"`
	DbPassword string `env:"DB_PASSWORD" env-default:"postgres"`
	DbUser     string `env:"DB_USER" env-default:"postgres"`
	DbName     string `env:"DB_NAME" env-default:"antifraud"`

	AdminEmail    string `env:"ADMIN_EMAIL" env-default:"admin@tbank.ru"`
	AdminPassword string `env:"ADMIN_PASSWORD" env-default:"admiN1234!"`
	AdminFullname string `env:"ADMIN_FULLNAME" env-default:"admin"`

	RandomSecret string `env:"RANDOM_SECRET" env-default:"Jf/ZpZSxfMWnOexP48Mp1z200jd+8BVZ7ws6Uw5Jp/w="`

	Debug  bool `end:"DEBUG" env-default:"false"`
	IsTest bool `env:"IS_TEST" env-default:"false"`
}

func NewConfig() (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}
	cfg.DbUrl = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.DbUser, cfg.DbPassword, cfg.DbHost, cfg.DbPort, cfg.DbName)
	if cfg.RandomSecret == "" {
		return nil, errors.New("RANDOM_SECRET is REQUIRED not to be null")
	}
	cfg.ServerUrl = fmt.Sprintf("%s:%d", cfg.ServerHost, cfg.ServerPort)

	return &cfg, nil
}
