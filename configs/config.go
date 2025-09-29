package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Db *DbConfig
}

type DbConfig struct {
	Dsn string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("не загружен env файл")
	}

	return &Config{
		Db: &DbConfig{Dsn: os.Getenv("DSN")},
	}
}
