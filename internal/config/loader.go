package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Server struct {
	Host string
	Port string
}

type Database struct {
	Host     string
	Port     string
	Username string
	Password string
	DBName   string
}

type Redis struct {
	Address  string
	Password string
}

type Config struct {
	Server   Server
	Database Database
	Redis    Redis
}

func GetConfig() *Config {
	// Memuat file .env
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("error when loading env: %s", err.Error())
	}

	// Mengembalikan instance Config dengan nilai yang diambil dari variabel lingkungan
	return &Config{
		Server: Server{
			Host: os.Getenv("SERVER_HOST"),
			Port: os.Getenv("SERVER_PORT"),
		},
		Database: Database{
			Host:     os.Getenv("DATABASE_HOST"),
			Port:     os.Getenv("DATABASE_PORT"),
			Username: os.Getenv("DATABASE_USERNAME"),
			Password: os.Getenv("DATABASE_PASSWORD"),
			DBName:   os.Getenv("DATABASE_NAME"),
		},
		Redis: Redis{
			Address:  os.Getenv("REDIS_ADDRESS"),
			Password: os.Getenv("REDIS_PASSWORD"),
		},
	}
}
