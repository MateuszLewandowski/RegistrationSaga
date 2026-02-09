package config

import (
	"log"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Debug   bool   `env:"DEBUG" envDefault:"false"`
	Port    int    `env:"SERVER_PORT" envDefault:"8080"`
	Address string `env:"SERVER_ADDRESS" envDefault:"0.0.0.0:8080"`
	Timeout int    `env:"CONTEXT_TIMEOUT" envDefault:"3"`
	Env     string `env:"ENV" envDefault:"LOCAL"`

	DbHost    string `env:"DATABASE_HOST,required"`
	DbPort    int    `env:"DATABASE_PORT" envDefault:"3306"`
	DbUser    string `env:"DATABASE_USER,required"`
	DbPass    string `env:"DATABASE_PASS,required"`
	DbName    string `env:"DATABASE_NAME,required"`
	DBSslMode string `env:"DATABASE_SSL_MODE,required"`

	RabbitHost string `env:"RABBITMQ_HOST" envDefault:"rabbitmq"`
	RabbitPort int    `env:"RABBITMQ_PORT" envDefault:"5672"`
	RabbitUser string `env:"RABBITMQ_USER" envDefault:"guest"`
	RabbitPass string `env:"RABBITMQ_PASS" envDefault:"guest"`

	SmtpHost string `env:"SMTP_HOST,required"`
	SmtpPort int    `env:"SMTP_PORT"`
	SmtpUser string `env:"SMTP_USER,required"`
	SmtpPass string `env:"SMTP_PASS,required"`
}

func Load() Config {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	return cfg
}
