package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	dir, err := os.Getwd()
	if err != nil {
		log.Println("could not get working dir:", err)
		return
	}

	for {
		path := filepath.Join(dir, ".env")
		if _, err := os.Stat(path); err == nil {
			if err := godotenv.Load(path); err != nil {
				log.Println("failed to load", path, err)
			}
			return
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			log.Println("No .env file found, relying on system environment variables")
			return
		}
		dir = parent
	}
}