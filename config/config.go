package config

import (
	"os"
)

type Config struct {
	Env           string
	Port          string
	DBHost        string
	DBPort        string
	DBName        string
	DBUser        string
	DBPassword    string
	RedisHost     string
	RedisPort     string
	RabbitMQURL   string
}

func LoadConfig() *Config {
	return &Config{
		Env:         getEnv("NODE_ENV", "development"),
		Port:        getEnv("PORT", "3002"),
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      getEnv("DB_PORT", "5432"),
		DBName:      getEnv("DB_NAME", "rescuemesh_skills"),
		DBUser:      getEnv("DB_USER", "postgres"),
		DBPassword:  getEnv("DB_PASSWORD", "postgres"),
		RedisHost:   getEnv("REDIS_HOST", "localhost"),
		RedisPort:   getEnv("REDIS_PORT", "6379"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://admin:admin@localhost:5672"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
