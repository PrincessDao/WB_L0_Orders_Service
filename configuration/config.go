package configuration

import "os"

type Config struct {
	HTTP     HTTPConfig
	NATS     NATSConfig
	Database DatabaseConfig
}

type HTTPConfig struct {
	Port string
}

type NATSConfig struct {
	URL       string
	ClusterID string
	ClientID  string
	Subject   string
}

type DatabaseConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
	SSLMode  string
}

func Load() *Config {
	return &Config{
		HTTP: HTTPConfig{
			Port: getEnvValue("HTTP_PORT", "8080"),
		},
		NATS: NATSConfig{
			URL:       getEnvValue("NATS_URL", "nats://nats-streaming:4222"),
			ClusterID: getEnvValue("NATS_CLUSTER_ID", "test-cluster"),
			ClientID:  getEnvValue("NATS_CLIENT_ID", "wb-l0-orders-service"),
			Subject:   getEnvValue("NATS_SUBJECT", "orders"),
		},
		Database: DatabaseConfig{
			User:     getEnvValue("DB_USER", "postgres"),
			Password: getEnvValue("DB_PASSWORD", "postgres"),
			Host:     getEnvValue("DB_HOST", "postgres"),
			Port:     getEnvValue("DB_PORT", "5432"),
			DBName:   getEnvValue("DB_NAME", "orders"),
			SSLMode:  getEnvValue("DB_SSLMODE", "disable"),
		},
	}
}

func getEnvValue(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}