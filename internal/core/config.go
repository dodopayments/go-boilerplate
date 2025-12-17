package core

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DodoPaymentsAPIKey      string
	DodoPaymentsWebhookKey  string
	DodoPaymentsReturnURL   string
	DodoPaymentsEnvironment string
	Port                    string
	DodoPaymentsCustomerID  string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	config := &Config{
		DodoPaymentsAPIKey:      os.Getenv("DODO_PAYMENTS_API_KEY"),
		DodoPaymentsWebhookKey:  os.Getenv("DODO_PAYMENTS_WEBHOOK_KEY"),
		DodoPaymentsReturnURL:   getEnvOrDefault("DODO_PAYMENTS_RETURN_URL", "http://localhost:8080"),
		DodoPaymentsEnvironment: getEnvOrDefault("DODO_PAYMENTS_ENVIRONMENT", "test_mode"),
		Port:                    getEnvOrDefault("PORT", "8000"),
		DodoPaymentsCustomerID:  os.Getenv("DODO_PAYMENTS_CUSTOMER_ID"),
	}

	if config.DodoPaymentsAPIKey == "" {
		return nil, fmt.Errorf("DODO_PAYMENTS_API_KEY is required")
	}

	if config.DodoPaymentsWebhookKey == "" {
		return nil, fmt.Errorf("DODO_PAYMENTS_WEBHOOK_KEY is required")
	}

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
