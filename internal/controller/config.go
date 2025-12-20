package controller

import (
	"os"
)

type Config struct {
	PodSelector    string
	CronExpression string
	Namespace      string
}

func NewConfig() *Config {
	return &Config{
		PodSelector:    getEnv("POD_SELECTOR", "restart=tf2"),
		CronExpression: getEnv("CRON_EXPRESSION", "0 4 * * *"), // Every day at 04:00
		Namespace:      getEnv("NAMESPACE", "default"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
