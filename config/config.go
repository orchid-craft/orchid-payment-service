package config

import (
	"path/filepath"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

func GetLocalConfig() *LocalConfig {

	// Load .env file for local development (project root, with fallback for package-relative runs)
	if err := godotenv.Load(".env"); err != nil {
		_ = godotenv.Load(filepath.Join("..", "..", ".env"))
	}

	var localConfig LocalConfig
	if err := env.Parse(&localConfig); err != nil {
		panic(err)
	}
	return &localConfig
}
