package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// ============================================
// SECTION: Configuration Struct
// PURPOSE: Type-safe configuration with defaults
// ============================================

type Config struct {
	App AppConfig

	Database DatabaseConfig

	JWT JWTConfig

	CORS CORSConfig

	RateLimit RateLimitConfig

	Log LogConfig
}

type AppConfig struct {
	Name  string
	Env   string
	Port  string
	Debug bool
}

type DatabaseConfig struct {
	Path string
}

type JWTConfig struct {
	Secret        string
	AccesExpiry   time.Duration
	RefreshExpiry time.Duration
}

type CORSConfig struct {
	AllowedOrgins []string
}

type RateLimitConfig struct {
	Requests int
	Duration time.Duration
}

type LogConfig struct {
	Level  string
	Format string
}

// ============================================
// SECTION: Singleton Instance
// PURPOSE: Global access to configuration
// ============================================

var cfg *Config

func Get() *Config {
	if cfg == nil {
		log.Fatal("Configuration not loaded. Call config.Load() first")
	}
	return cfg
}

// ============================================
// SECTION: Configuration Loading
// PURPOSE: Load config from environment variables
// ============================================

func Load() *Config {

	//Load .env file if exists (Development)
	//Production: Use actual enviroment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg = &Config{
		App: AppConfig{
			Name:  getEnv("APP_NAME", "apperoval-system"),
			Env:   getEnv("APP_ENV", "development"),
			Port:  getEnv("APP_PORT", "8080"),
			Debug: getEnvBool("APP_DEBUG", true),
		},
		Database: DatabaseConfig{
			Path: getEnv("DB_PATH", "data/approval.db"),
		},
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", "defaultsecret"),
			AccesExpiry:   getEnvDuration("JWT_ACCESS_EXPIRY", 7*24*time.Hour),
			RefreshExpiry: getEnvDuration("JWT_REFRESH_EXPIRY", 30*24*time.Hour),
		},
		CORS: CORSConfig{
			AllowedOrgins: getEnvSlice("CORS_ALLOWED_ORIGINS", []string{"https://localhost:3000"}),
		},
		RateLimit: RateLimitConfig{
			Requests: getEnvInt("RATE_LIMIT_REQUESTS", 100),
			Duration: getEnvDuration("RATE_LIMIT_DURATION", time.Minute),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "debug"),
			Format: getEnv("LOG_FORMAT", "console"),
		},
	}

	validateConfig(cfg)
	return cfg
}

// getEnv reads a strung enviroment variable with default
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// getEnvbool reads a boolean enviorment variable
func getEnvBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			log.Printf("Warning Invalid boolean for %s, using default", key)
			return defaultValue
		}
		return parsed
	}
	return defaultValue
}

// getEnvInt reads an integer enviroment variable
func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			log.Printf("Warning: Invalid integer for %s, using default", key)
			return defaultValue
		}
		return parsed
	}
	return defaultValue
}

// getEnvDurtion reads a duration enviroment variable
// Format: 15min, 1h 24h 168h
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		parsed, err := time.ParseDuration(value)
		if err != nil {
			log.Printf("Warning:Invalid duration for %s, using default", key)
			return defaultValue
		}
		return parsed
	}
	return defaultValue
}

// getEnvSlice reads a Comma-separated string enviroment variable
func getEnvSlice(key string, defaultValue []string) []string {
	if value, exists := os.LookupEnv(key); exists {
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		return result
	}
	return defaultValue
}

// ============================================
// SECTION: Validation
// PURPOSE: Fail fast on invalid configuration
// ============================================

func validateConfig(cfg *Config) {
	//Check for defut JWT secret in production
	if cfg.App.Env == "production" && cfg.JWT.Secret == "defaultsecret" {
		log.Fatal("JWT_SECRET must be set in production environment")
	}

	//warn about debug mode in productuion
	if cfg.App.Env == "production" && cfg.App.Debug {
		log.Println("Warning: APP_DEBUG is true in production")
	}

	//Validate JWT expiry times
	if cfg.JWT.AccesExpiry >= cfg.JWT.RefreshExpiry {
		log.Fatal("JWT_ACCESS_EXPIRY must be less than JWT_REFRESH_EXPIRY")
	}

}

// ============================================
// SECTION: Environment Helpers
// PURPOSE: Convenience methods for common checks
// ============================================

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}
