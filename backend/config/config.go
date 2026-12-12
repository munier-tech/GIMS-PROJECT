package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AppEnv         string
	AppPort        string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBSSLMode      string
	JWTSecret      string
	JWTExpireHours int
	CORSOrigin     string
	UploadDir      string
	UploadMaxMB    int64
}

var requiredEnvVars = []string{
	"DB_HOST",
	"DB_PORT",
	"DB_USER",
	"DB_PASSWORD",
	"DB_NAME",
	"JWT_SECRET",
	"CORS_ORIGIN",
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		AppEnv:         getEnv("APP_ENV", "development"),
		AppPort:        getEnv("APP_PORT", "8000"),
		DBHost:         getEnv("DB_HOST", ""),
		DBPort:         getEnv("DB_PORT", ""),
		DBUser:         getEnv("DB_USER", ""),
		DBPassword:     getEnv("DB_PASSWORD", ""),
		DBName:         getEnv("DB_NAME", ""),
		DBSSLMode:      getEnv("DB_SSL_MODE", "disable"),
		JWTSecret:      getEnv("JWT_SECRET", ""),
		JWTExpireHours: getEnvAsInt("JWT_EXPIRE_HOURS", 24),
		CORSOrigin:     getEnv("CORS_ORIGIN", ""),
		UploadDir:      getEnv("UPLOAD_DIR", "uploads"),
		UploadMaxMB:    int64(getEnvAsInt("UPLOAD_MAX_MB", 10)),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	missing := []string{}
	for _, key := range requiredEnvVars {
		if os.Getenv(key) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %v", missing)
	}
	return nil
}

func (c *Config) GetDSN() string {
	return "host=" + quoteValue(c.DBHost) +
		" port=" + quoteValue(c.DBPort) +
		" user=" + quoteValue(c.DBUser) +
		" password=" + quoteValue(c.DBPassword) +
		" dbname=" + quoteValue(c.DBName) +
		" sslmode=" + quoteValue(c.DBSSLMode) +
		" TimeZone=UTC"
}

// quoteValue quotes a libpq keyword/value parameter value so that special
// characters (spaces, spaces, single quotes, etc.) are handled safely.
func quoteValue(value string) string {
	return "'" + escapeSingleQuotes(value) + "'"
}

func escapeSingleQuotes(value string) string {
	result := ""
	for _, ch := range value {
		if ch == '\'' {
			result += "''"
		} else {
			result += string(ch)
		}
	}
	return result
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
