package config

import (
	"os"
	"strconv"
)

// Config contient la configuration de l'application
type Config struct {
	Port     int
	DBPath   string
	LogLevel string
}

// Load charge la configuration depuis les variables d'environnement
func Load() *Config {
	config := &Config{
		Port:     8080,
		DBPath:   "./data/goldorak.db",
		LogLevel: "info",
	}

	// Port du serveur
	if port := os.Getenv("GOLDORAK_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			config.Port = p
		}
	}

	// Chemin de la base de données
	if dbPath := os.Getenv("GOLDORAK_DB_PATH"); dbPath != "" {
		config.DBPath = dbPath
	}

	// Niveau de log
	if logLevel := os.Getenv("GOLDORAK_LOG_LEVEL"); logLevel != "" {
		config.LogLevel = logLevel
	}

	return config
}
