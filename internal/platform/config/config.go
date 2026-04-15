package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUrl string
	Port  string
	Env   string
}

func Load() Config {

	env := os.Getenv("ENV")
	if env == "" {
		env = "dev"
	}

	if env != "prod" {
		file := ".env." + env

		if err := godotenv.Load(file); err != nil {
			log.Printf("could not load %s, using system env\n", file)
		}
	}

	cfg := Config{
		DBUrl: os.Getenv("DB_URL"),
		Port:  getEnv("PORT", "8080"),
		Env:   env,
	}

	if cfg.DBUrl == "" {
		log.Fatal("DB_URL is required")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}