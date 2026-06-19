package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	ServerName      string
	DBHost          string
	DBPort          string
	DBName          string
	DBUser          string
	DBPassword      string
	RedisHost       string
	RedisPort       string
	RedisPassword   string
	CacheTTLSeconds int
	CORSOrigin      string
	SecurityIngestKey string
}

func Load() *Config {
	ttl, _ := strconv.Atoi(getEnv("CACHE_TTL_SECONDS", "60"))
	return &Config{
		Port:            getEnv("PORT", "8080"),
		ServerName:      getEnv("SERVER_NAME", "WEB_SERVER_1"),
		DBHost:          getEnv("DB_HOST", "localhost"),
		DBPort:          getEnv("DB_PORT", "3306"),
		DBName:          getEnv("DB_NAME", "uas_arkam"),
		DBUser:          getEnv("DB_USER", "root"),
		DBPassword:      getEnv("DB_PASSWORD", ""),
		RedisHost:       getEnv("REDIS_HOST", "localhost"),
		RedisPort:       getEnv("REDIS_PORT", "6379"),
		RedisPassword:   getEnv("REDIS_PASSWORD", ""),
		CacheTTLSeconds: ttl,
		CORSOrigin:      getEnv("CORS_ORIGIN", "http://localhost:5173"),
		SecurityIngestKey: getEnv("SECURITY_INGEST_KEY", "dev-ingest-key-change-me"),
	}
}

func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
}

func (c *Config) RedisAddr() string {
	return c.RedisHost + ":" + c.RedisPort
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
