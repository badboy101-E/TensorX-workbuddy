package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort  string
	GinMode     string
	DBPath      string
	JWTSecret   string
	JWTExpire   int
	DefaultQuota int64
	QuotaPerUnit float64
	AllowOrigins []string
	ModelRatios      map[string]float64
	CompletionRatios map[string]float64
	MaxRetry         int
}

var Cfg *Config

func Init() {
	Cfg = &Config{}
	Cfg.ServerPort = getEnv("SERVER_PORT", "8080")
	Cfg.GinMode = getEnv("GIN_MODE", "debug")
	Cfg.DBPath = getEnv("DB_PATH", "./data/api-gateway.db")
	Cfg.JWTSecret = getEnv("JWT_SECRET", "your-secret-key-change-in-production")
	Cfg.JWTExpire = getEnvInt("JWT_EXPIRE", 24)
	Cfg.DefaultQuota = int64(getEnvInt64("DEFAULT_QUOTA", 100000))
	Cfg.QuotaPerUnit = getEnvFloat("QUOTA_PER_UNIT", 0.002)
	Cfg.AllowOrigins = []string{getEnv("ALLOW_ORIGINS", "*")}
	Cfg.ModelRatios = map[string]float64{
		"gpt-3.5-turbo": 0.0015,
		"gpt-4":           0.03,
		"gpt-4-turbo":    0.01,
		"claude-3-haiku": 0.00025,
		"claude-3-sonnet": 0.015,
		"claude-3-opus":   0.075,
		"doubao-lite":     0.0003,
		"doubao-pro":      0.001,
	}
	Cfg.CompletionRatios = map[string]float64{
		"gpt-3.5-turbo": 1.0,
		"gpt-4":           2.0,
		"gpt-4-turbo":    2.0,
		"claude-3-haiku": 1.0,
		"claude-3-sonnet": 1.0,
		"claude-3-opus":   1.0,
		"doubao-lite":     1.0,
		"doubao-pro":      1.0,
	}
	Cfg.MaxRetry = getEnvInt("MAX_RETRY", 2)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return defaultValue
}
