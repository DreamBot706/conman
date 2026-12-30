package config

import (
	"os"
	"log"

	"github.com/joho/godotenv"
)

type Config struct {
	SocketPath string
}

func Load() Config {
	if err := godotenv.Load(); err != nil { log.Fatalf(".env could not be read: %v", err) }
	
	return Config{
		SocketPath: os.Getenv("CONMAN_SOCKET"),
	}
}