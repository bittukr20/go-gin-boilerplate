package config

import (
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

// ServerConfig -- Holds port to run
type ServerConfig struct {
	PORT              string `env:"PORT,required"`
	DB_LOG_LEVEL      string `env:"DB_LOG_LEVEL,required"`
	DB_HOST           string `env:"DB_HOST,required"`
	DB_PORT           string `env:"DB_PORT,required"`
	DB_NAME           string `env:"DB_NAME,required"`
	DB_USER           string `env:"DB_USER,required"`
	DB_PASSWORD       string `env:"DB_PASSWORD,required"`
	DB_MIN_CONNECTION int    `env:"DB_MIN_CONNECTION,required"`
	DB_MAX_CONNECTION int    `env:"DB_MAX_CONNECTION,required"`
	// SHUTDOWN_TIMEOUT_IN_MS is how long in-flight requests get to finish after SIGTERM or SIGINT
	SHUTDOWN_TIMEOUT_IN_MS int `env:"SHUTDOWN_TIMEOUT_IN_MS" envDefault:"10000"`
	// LOG_REQUEST_BODY_IN_RESPONSE adds the (redacted) request body to the response log line
	LOG_REQUEST_BODY_IN_RESPONSE bool `env:"LOG_REQUEST_BODY_IN_RESPONSE" envDefault:"false"`
}

var config ServerConfig

// LoadConfig reads the environment variables into the config. A .env file is optional:
// in production the variables come from the environment, so a missing file is not an error.
func LoadConfig() {
	_ = godotenv.Load()

	if err := env.Parse(&config); err != nil {
		log.Fatalf("unable to parse environment variables: %v", err)
	}
}

// GetConfig -- Send the entire configuration data
func GetConfig() ServerConfig {
	return config
}
