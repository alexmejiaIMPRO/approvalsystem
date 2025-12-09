# 03 - Project Setup: Backend (Go + Gin)

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Prerequisites](#prerequisites)
3. [Project Initialization](#project-initialization)
4. [Directory Structure](#directory-structure)
5. [Configuration System](#configuration-system)
6. [Database Setup](#database-setup)
7. [Router and Server Setup](#router-and-server-setup)
8. [Basic Middleware Stack](#basic-middleware-stack)
9. [Error Handling System](#error-handling-system)
10. [Health Check Endpoint](#health-check-endpoint)
11. [Running the Server](#running-the-server)
12. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
13. [Testing the Setup](#testing-the-setup)

---

## Why This Matters (Senior Perspective)

### Project Structure is Technical Debt Prevention

How you organize your Go project in the first week affects development for the entire project lifecycle:

```
GOOD STRUCTURE BENEFITS:
├── Easy to navigate (new team members onboard faster)
├── Clear separation of concerns (testable code)
├── Consistent patterns (reduces cognitive load)
├── Scalable (can add features without restructuring)
└── Standard (matches community expectations)

BAD STRUCTURE CONSEQUENCES:
├── Circular dependencies (compile errors)
├── Giant files (hard to maintain)
├── Business logic in handlers (untestable)
├── Config scattered everywhere (environment bugs)
└── No error handling strategy (500 errors everywhere)
```

### The Standard Go Project Layout

We follow the community-accepted project layout with some adaptations:

```
cmd/         - Main applications (entry points)
internal/    - Private application code (not importable)
pkg/         - Public library code (importable)
```

The `internal/` directory is **special in Go** - packages inside cannot be imported by external projects. This enforces encapsulation.

---

## Prerequisites

### Required Software

```bash
# Check Go installation (requires Go 1.21+)
go version
# Expected output: go version go1.21.x linux/amd64

# Check if Go modules work
go env GOPATH
go env GO111MODULE
# Expected: GO111MODULE=on

# Install air for hot reloading (development)
go install github.com/cosmtrek/air@latest

# Verify air is installed
air -v
```

### Development Tools (Recommended)

```bash
# golangci-lint for code quality
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# swag for API documentation (optional)
go install github.com/swaggo/swag/cmd/swag@latest

# mockgen for test mocks (optional)
go install github.com/golang/mock/mockgen@latest
```

---

## Project Initialization

### Step 1: Create Project Directory

```bash
# Create and navigate to project directory
mkdir -p ~/projects/approval-system/backend
cd ~/projects/approval-system/backend

# Initialize Go module
# IMPORTANT: Use your actual module path (e.g., github.com/yourname/approval-system)
go mod init github.com/yourcompany/approval-system

# Verify go.mod was created
cat go.mod
```

### Step 2: Install Dependencies

```bash
# ============================================
# CORE DEPENDENCIES
# ============================================

# Gin - HTTP web framework
# WHY: Fast, lightweight, great middleware support
go get -u github.com/gin-gonic/gin

# GORM - ORM library
# WHY: Feature-rich, supports migrations, hooks
go get -u gorm.io/gorm

# SQLite driver for GORM
# WHY: Zero-config database for development
go get -u gorm.io/driver/sqlite

# GORM datatypes for JSON columns
# WHY: Native JSON type support
go get -u gorm.io/datatypes

# ============================================
# AUTHENTICATION DEPENDENCIES
# ============================================

# JWT library
# WHY: Most popular, well-maintained
go get -u github.com/golang-jwt/jwt/v5

# bcrypt for password hashing
# WHY: Industry standard, built into Go crypto
go get -u golang.org/x/crypto/bcrypt

# ============================================
# UTILITY DEPENDENCIES
# ============================================

# UUID generation
# WHY: For refresh token families, external IDs
go get -u github.com/google/uuid

# Environment variable loading
# WHY: Load .env files in development
go get -u github.com/joho/godotenv

# Validator for struct validation
# WHY: Gin uses this internally, we use it explicitly
go get -u github.com/go-playground/validator/v10

# CORS middleware
# WHY: Required for frontend on different port/domain
go get -u github.com/gin-contrib/cors

# Rate limiter
# WHY: Prevent abuse
go get -u github.com/ulule/limiter/v3

# Verify all dependencies
go mod tidy
cat go.mod
```

### Expected go.mod File

```go
// ============================================
// FILE: go.mod
// PURPOSE: Go module definition and dependencies
// ============================================

module github.com/yourcompany/approval-system

go 1.21

require (
    github.com/gin-contrib/cors v1.5.0
    github.com/gin-gonic/gin v1.9.1
    github.com/go-playground/validator/v10 v10.16.0
    github.com/golang-jwt/jwt/v5 v5.2.0
    github.com/google/uuid v1.5.0
    github.com/joho/godotenv v1.5.1
    github.com/ulule/limiter/v3 v3.11.2
    golang.org/x/crypto v0.17.0
    gorm.io/datatypes v1.2.0
    gorm.io/driver/sqlite v1.5.4
    gorm.io/gorm v1.25.5
)
```

---

## Directory Structure

### Create Directory Structure

```bash
# ============================================
# Create all directories
# ============================================

# Application entry point
mkdir -p cmd/server

# Internal packages (private)
mkdir -p internal/config
mkdir -p internal/database
mkdir -p internal/middleware
mkdir -p internal/models
mkdir -p internal/handlers
mkdir -p internal/services
mkdir -p internal/dto
mkdir -p internal/utils

# Public packages (if any)
mkdir -p pkg/errors

# Verify structure
find . -type d | head -20
```

### Final Directory Structure

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration loading
│   ├── database/
│   │   ├── database.go          # Database connection
│   │   ├── migrations.go        # Schema migrations
│   │   └── seeds.go             # Development seed data
│   ├── middleware/
│   │   ├── auth.go              # JWT authentication
│   │   ├── cors.go              # CORS configuration
│   │   ├── logger.go            # Request logging
│   │   ├── ratelimit.go         # Rate limiting
│   │   ├── recovery.go          # Panic recovery
│   │   └── tenant.go            # Multi-tenant scoping
│   ├── models/
│   │   ├── company.go           # Company model
│   │   ├── user.go              # User model
│   │   ├── role.go              # Role model
│   │   └── ...                  # Other models
│   ├── handlers/
│   │   ├── auth_handler.go      # Authentication endpoints
│   │   ├── user_handler.go      # User management
│   │   └── ...                  # Other handlers
│   ├── services/
│   │   ├── auth_service.go      # Authentication logic
│   │   ├── user_service.go      # User business logic
│   │   └── ...                  # Other services
│   ├── dto/
│   │   ├── requests.go          # Request DTOs
│   │   └── responses.go         # Response DTOs
│   └── utils/
│       ├── jwt.go               # JWT utilities
│       ├── hash.go              # Password hashing
│       └── validators.go        # Custom validators
├── pkg/
│   └── errors/
│       └── errors.go            # Custom error types
├── .env.example                 # Environment template
├── .env                         # Local environment (gitignored)
├── .air.toml                    # Air hot reload config
├── .gitignore
├── go.mod
├── go.sum
└── Makefile                     # Build commands
```

---

## Configuration System

### Environment Template

```bash
# ============================================
# FILE: .env.example
# PURPOSE: Template for environment variables
# USAGE: Copy to .env and fill in values
# ============================================

# Application
APP_NAME=approval-system
APP_ENV=development
APP_PORT=8080
APP_DEBUG=true

# Database
DB_PATH=./data/approval.db

# JWT Configuration
JWT_SECRET=your-super-secret-key-change-in-production
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

# CORS (comma-separated origins)
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:3001

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_DURATION=1m

# Logging
LOG_LEVEL=debug
LOG_FORMAT=console
```

### Configuration Loader

```go
// ============================================
// FILE: internal/config/config.go
// PURPOSE: Load and validate configuration from environment
// PATTERN: Singleton with explicit initialization
// ============================================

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
// USAGE: Injected into services that need config
// ============================================

// Config holds all application configuration
// INITIALIZATION: Call Load() once at startup
// ACCESS: Via Get() singleton or dependency injection
type Config struct {
    // Application settings
    App AppConfig

    // Database settings
    Database DatabaseConfig

    // JWT settings
    JWT JWTConfig

    // CORS settings
    CORS CORSConfig

    // Rate limiting settings
    RateLimit RateLimitConfig

    // Logging settings
    Log LogConfig
}

// AppConfig holds application-level settings
type AppConfig struct {
    Name  string // Application name (for logging, etc.)
    Env   string // development, staging, production
    Port  string // HTTP port to listen on
    Debug bool   // Enable debug mode
}

// DatabaseConfig holds database connection settings
type DatabaseConfig struct {
    Path string // SQLite database file path
}

// JWTConfig holds JWT authentication settings
type JWTConfig struct {
    Secret        string        // Secret key for signing tokens
    AccessExpiry  time.Duration // Access token expiration
    RefreshExpiry time.Duration // Refresh token expiration
}

// CORSConfig holds CORS settings
type CORSConfig struct {
    AllowedOrigins []string // Allowed origin domains
}

// RateLimitConfig holds rate limiting settings
type RateLimitConfig struct {
    Requests int           // Max requests per duration
    Duration time.Duration // Time window for rate limit
}

// LogConfig holds logging settings
type LogConfig struct {
    Level  string // debug, info, warn, error
    Format string // console, json
}

// ============================================
// SECTION: Singleton Instance
// PURPOSE: Global access to configuration
// NOTE: Initialize with Load() before using Get()
// ============================================

var cfg *Config

// Get returns the loaded configuration
// PANICS: If Load() was not called first
// USAGE: config.Get().App.Port
func Get() *Config {
    if cfg == nil {
        log.Fatal("Configuration not loaded. Call config.Load() first.")
    }
    return cfg
}

// ============================================
// SECTION: Configuration Loading
// PURPOSE: Load config from environment variables
// ============================================

// Load reads configuration from environment
// CALL: Once at application startup (main.go)
// SIDE EFFECT: Sets the singleton instance
func Load() *Config {
    // Load .env file if it exists (development)
    // PRODUCTION: Use actual environment variables
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using environment variables")
    }

    cfg = &Config{
        App: AppConfig{
            Name:  getEnv("APP_NAME", "approval-system"),
            Env:   getEnv("APP_ENV", "development"),
            Port:  getEnv("APP_PORT", "8080"),
            Debug: getEnvBool("APP_DEBUG", true),
        },
        Database: DatabaseConfig{
            Path: getEnv("DB_PATH", "./data/approval.db"),
        },
        JWT: JWTConfig{
            Secret:        getEnv("JWT_SECRET", "default-secret-change-me"),
            AccessExpiry:  getEnvDuration("JWT_ACCESS_EXPIRY", 15*time.Minute),
            RefreshExpiry: getEnvDuration("JWT_REFRESH_EXPIRY", 7*24*time.Hour),
        },
        CORS: CORSConfig{
            AllowedOrigins: getEnvSlice("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),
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

    // Validate critical configuration
    validateConfig(cfg)

    return cfg
}

// ============================================
// SECTION: Helper Functions
// PURPOSE: Type-safe environment variable reading
// ============================================

// getEnv reads a string environment variable with default
func getEnv(key, defaultValue string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultValue
}

// getEnvBool reads a boolean environment variable
func getEnvBool(key string, defaultValue bool) bool {
    if value, exists := os.LookupEnv(key); exists {
        parsed, err := strconv.ParseBool(value)
        if err != nil {
            log.Printf("Warning: invalid boolean for %s, using default", key)
            return defaultValue
        }
        return parsed
    }
    return defaultValue
}

// getEnvInt reads an integer environment variable
func getEnvInt(key string, defaultValue int) int {
    if value, exists := os.LookupEnv(key); exists {
        parsed, err := strconv.Atoi(value)
        if err != nil {
            log.Printf("Warning: invalid integer for %s, using default", key)
            return defaultValue
        }
        return parsed
    }
    return defaultValue
}

// getEnvDuration reads a duration environment variable
// FORMAT: "15m", "1h", "24h", "168h"
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
    if value, exists := os.LookupEnv(key); exists {
        parsed, err := time.ParseDuration(value)
        if err != nil {
            log.Printf("Warning: invalid duration for %s, using default", key)
            return defaultValue
        }
        return parsed
    }
    return defaultValue
}

// getEnvSlice reads a comma-separated string environment variable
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
    // Check for default JWT secret in production
    if cfg.App.Env == "production" && cfg.JWT.Secret == "default-secret-change-me" {
        log.Fatal("FATAL: JWT_SECRET must be changed in production!")
    }

    // Warn about debug mode in production
    if cfg.App.Env == "production" && cfg.App.Debug {
        log.Println("WARNING: Debug mode is enabled in production!")
    }

    // Validate JWT expiry settings
    if cfg.JWT.AccessExpiry >= cfg.JWT.RefreshExpiry {
        log.Fatal("FATAL: JWT_ACCESS_EXPIRY must be less than JWT_REFRESH_EXPIRY")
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
```

---

## Database Setup

### Database Connection

```go
// ============================================
// FILE: internal/database/database.go
// PURPOSE: Database connection and configuration
// PATTERN: Returns initialized *gorm.DB instance
// ============================================

package database

import (
    "log"
    "os"
    "path/filepath"
    "time"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"

    "github.com/yourcompany/approval-system/internal/config"
)

// ============================================
// SECTION: Database Connection
// PURPOSE: Initialize and configure GORM with SQLite
// ============================================

// Connect establishes database connection
// PARAMETERS:
//   - cfg: Application configuration
// RETURNS:
//   - *gorm.DB: Configured database instance
//   - error: Connection errors
// USAGE: Call once at application startup
func Connect(cfg *config.Config) (*gorm.DB, error) {
    // Ensure data directory exists
    // WHY: SQLite needs the directory to exist
    dbDir := filepath.Dir(cfg.Database.Path)
    if err := os.MkdirAll(dbDir, 0755); err != nil {
        return nil, err
    }

    // Configure GORM logger based on environment
    var gormLogger logger.Interface
    if cfg.IsDevelopment() {
        // Development: Show all SQL queries
        gormLogger = logger.Default.LogMode(logger.Info)
    } else {
        // Production: Only show errors
        gormLogger = logger.Default.LogMode(logger.Error)
    }

    // Open database connection
    // SQLite-specific: Use WAL mode for better concurrency
    dsn := cfg.Database.Path + "?_journal_mode=WAL&_foreign_keys=ON"

    db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
        Logger: gormLogger,

        // Disable default transaction for single operations
        // WHY: Improves performance when transaction isn't needed
        // NOTE: We'll use explicit transactions when needed
        SkipDefaultTransaction: true,

        // PrepareStmt caches prepared statements
        // WHY: Better performance for repeated queries
        PrepareStmt: true,
    })

    if err != nil {
        return nil, err
    }

    // Configure SQLite-specific settings
    if err := configureSQLite(db); err != nil {
        return nil, err
    }

    // Get underlying sql.DB for connection pool settings
    sqlDB, err := db.DB()
    if err != nil {
        return nil, err
    }

    // Connection pool settings for SQLite
    // NOTE: SQLite is single-writer, so we limit connections
    sqlDB.SetMaxOpenConns(1)  // SQLite only supports 1 writer
    sqlDB.SetMaxIdleConns(1)  // Keep 1 idle connection
    sqlDB.SetConnMaxLifetime(time.Hour) // Refresh connections hourly

    log.Printf("Database connected: %s", cfg.Database.Path)
    return db, nil
}

// configureSQLite sets SQLite-specific pragmas
// WHY: Optimize SQLite for our use case
func configureSQLite(db *gorm.DB) error {
    // Enable foreign key constraints
    // WHY: SQLite has them disabled by default
    if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
        return err
    }

    // Set busy timeout
    // WHY: Wait instead of immediate failure on lock
    if err := db.Exec("PRAGMA busy_timeout = 5000").Error; err != nil {
        return err
    }

    // Increase cache size (negative = KB)
    // WHY: Better performance for repeated queries
    if err := db.Exec("PRAGMA cache_size = -64000").Error; err != nil {
        return err
    }

    // Set synchronous mode
    // NORMAL: Good balance of safety and speed
    if err := db.Exec("PRAGMA synchronous = NORMAL").Error; err != nil {
        return err
    }

    // Enable memory-mapped I/O
    // WHY: Faster reads
    if err := db.Exec("PRAGMA mmap_size = 268435456").Error; err != nil {
        return err
    }

    return nil
}
```

### Database Migrations

```go
// ============================================
// FILE: internal/database/migrations.go
// PURPOSE: Database schema migrations
// STRATEGY: GORM AutoMigrate for development
// ============================================

package database

import (
    "log"

    "gorm.io/gorm"

    "github.com/yourcompany/approval-system/internal/models"
)

// ============================================
// SECTION: Migration Runner
// PURPOSE: Create/update database schema
// ============================================

// Migrate runs all database migrations
// PARAMETERS:
//   - db: GORM database instance
// RETURNS:
//   - error: Migration errors
// WHEN TO CALL: Application startup (development)
// PRODUCTION: Consider using versioned migration files instead
func Migrate(db *gorm.DB) error {
    log.Println("Running database migrations...")

    // AutoMigrate creates tables, adds missing columns
    // WARNING: Does NOT delete columns or change types
    // WARNING: Does NOT create complex indexes
    err := db.AutoMigrate(
        // Core entities (order matters for foreign keys)
        &models.Company{},
        &models.Role{},
        &models.Department{},
        &models.User{},

        // Form and workflow entities
        &models.FormTemplate{},
        &models.Workflow{},

        // Request entities
        &models.Request{},
        &models.Approval{},

        // Supporting entities
        &models.AuditLog{},
        &models.RefreshToken{},
        &models.Notification{},
    )

    if err != nil {
        log.Printf("Migration failed: %v", err)
        return err
    }

    // Create custom indexes not handled by GORM tags
    if err := createIndexes(db); err != nil {
        log.Printf("Index creation warning: %v", err)
        // Don't fail on index errors (might already exist)
    }

    log.Println("Migrations completed successfully")
    return nil
}

// createIndexes creates composite and custom indexes
func createIndexes(db *gorm.DB) error {
    indexes := []string{
        // User lookup by company and email (login query)
        `CREATE INDEX IF NOT EXISTS idx_users_company_email ON users(company_id, email)`,

        // Requests by company and status (dashboard query)
        `CREATE INDEX IF NOT EXISTS idx_requests_company_status ON requests(company_id, status)`,

        // Requests by requester and status (my requests query)
        `CREATE INDEX IF NOT EXISTS idx_requests_requester_status ON requests(requester_id, status)`,

        // Approvals by approver and status (pending approvals query)
        `CREATE INDEX IF NOT EXISTS idx_approvals_approver_status ON approvals(approver_id, status)`,

        // Audit logs by entity (history query)
        `CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs(entity_type, entity_id, created_at)`,
    }

    for _, idx := range indexes {
        if err := db.Exec(idx).Error; err != nil {
            log.Printf("Index warning: %v", err)
        }
    }

    return nil
}
```

---

## Router and Server Setup

### Main Application Entry Point

```go
// ============================================
// FILE: cmd/server/main.go
// PURPOSE: Application entry point
// RESPONSIBILITY: Initialize dependencies and start server
// ============================================

package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/yourcompany/approval-system/internal/config"
    "github.com/yourcompany/approval-system/internal/database"
    "github.com/yourcompany/approval-system/internal/handlers"
    "github.com/yourcompany/approval-system/internal/middleware"
    "github.com/yourcompany/approval-system/internal/services"

    "github.com/gin-gonic/gin"
)

// ============================================
// SECTION: Main Function
// PURPOSE: Wire up all dependencies and start server
// ============================================

func main() {
    // ============================================
    // STEP 1: Load Configuration
    // ============================================
    cfg := config.Load()
    log.Printf("Starting %s in %s mode on port %s",
        cfg.App.Name, cfg.App.Env, cfg.App.Port)

    // ============================================
    // STEP 2: Set Gin Mode
    // ============================================
    if cfg.IsProduction() {
        gin.SetMode(gin.ReleaseMode)
    }

    // ============================================
    // STEP 3: Connect to Database
    // ============================================
    db, err := database.Connect(cfg)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }

    // ============================================
    // STEP 4: Run Migrations
    // ============================================
    if err := database.Migrate(db); err != nil {
        log.Fatalf("Failed to run migrations: %v", err)
    }

    // ============================================
    // STEP 5: Seed Database (Development Only)
    // ============================================
    if cfg.IsDevelopment() {
        if err := database.Seed(db); err != nil {
            log.Printf("Seed warning: %v", err)
        }
    }

    // ============================================
    // STEP 6: Initialize Services
    // WHY: Services contain business logic
    // PATTERN: Dependency injection
    // ============================================
    authService := services.NewAuthService(db, cfg)
    userService := services.NewUserService(db)
    // ... more services

    // ============================================
    // STEP 7: Initialize Handlers
    // WHY: Handlers convert HTTP to service calls
    // ============================================
    authHandler := handlers.NewAuthHandler(authService)
    userHandler := handlers.NewUserHandler(userService)
    // ... more handlers

    // ============================================
    // STEP 8: Setup Router
    // ============================================
    router := setupRouter(cfg, authHandler, userHandler)

    // ============================================
    // STEP 9: Create HTTP Server
    // WHY: Custom server for graceful shutdown
    // ============================================
    server := &http.Server{
        Addr:         ":" + cfg.App.Port,
        Handler:      router,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // ============================================
    // STEP 10: Start Server with Graceful Shutdown
    // ============================================
    go func() {
        log.Printf("Server listening on http://localhost:%s", cfg.App.Port)
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Server failed: %v", err)
        }
    }()

    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    log.Println("Shutting down server...")

    // Give outstanding requests 30 seconds to complete
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := server.Shutdown(ctx); err != nil {
        log.Fatalf("Server forced to shutdown: %v", err)
    }

    log.Println("Server exited gracefully")
}

// ============================================
// SECTION: Router Setup
// PURPOSE: Configure all routes and middleware
// ============================================

func setupRouter(
    cfg *config.Config,
    authHandler *handlers.AuthHandler,
    userHandler *handlers.UserHandler,
) *gin.Engine {
    router := gin.New() // Don't use Default() - we'll add our own middleware

    // ============================================
    // GLOBAL MIDDLEWARE
    // ORDER MATTERS: Executed top to bottom
    // ============================================

    // 1. Recovery - Catch panics and return 500
    router.Use(middleware.Recovery())

    // 2. Logger - Log all requests
    router.Use(middleware.Logger())

    // 3. CORS - Handle cross-origin requests
    router.Use(middleware.CORS(cfg))

    // 4. Rate Limiter - Prevent abuse
    router.Use(middleware.RateLimit(cfg))

    // ============================================
    // HEALTH CHECK
    // PURPOSE: Load balancer and monitoring checks
    // NO AUTH: Must be accessible without authentication
    // ============================================
    router.GET("/health", handlers.HealthCheck)

    // ============================================
    // API VERSION 1
    // ============================================
    v1 := router.Group("/api/v1")
    {
        // ============================================
        // PUBLIC ROUTES (No Authentication)
        // ============================================
        auth := v1.Group("/auth")
        {
            auth.POST("/register", authHandler.Register)
            auth.POST("/login", authHandler.Login)
            auth.POST("/refresh", authHandler.RefreshToken)
        }

        // ============================================
        // PROTECTED ROUTES (Authentication Required)
        // ============================================
        protected := v1.Group("")
        protected.Use(middleware.Auth(cfg))
        protected.Use(middleware.TenantScope())
        {
            // Auth routes (authenticated)
            protected.POST("/auth/logout", authHandler.Logout)
            protected.GET("/auth/me", authHandler.Me)

            // User routes
            users := protected.Group("/users")
            users.Use(middleware.RequirePermission("users:read"))
            {
                users.GET("", userHandler.List)
                users.GET("/:id", userHandler.Get)
                users.POST("", middleware.RequirePermission("users:create"), userHandler.Create)
                users.PUT("/:id", middleware.RequirePermission("users:update"), userHandler.Update)
                users.DELETE("/:id", middleware.RequirePermission("users:delete"), userHandler.Delete)
            }

            // ... more route groups
        }
    }

    return router
}
```

---

## Basic Middleware Stack

### Recovery Middleware

```go
// ============================================
// FILE: internal/middleware/recovery.go
// PURPOSE: Catch panics and return proper error response
// ============================================

package middleware

import (
    "log"
    "net/http"
    "runtime/debug"

    "github.com/gin-gonic/gin"
)

// Recovery catches panics and converts them to 500 responses
// WHY: Prevents server crash on unexpected errors
// SECURITY: Never expose stack traces to clients in production
func Recovery() gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if err := recover(); err != nil {
                // Log full stack trace (server-side only)
                log.Printf("PANIC RECOVERED: %v\n%s", err, debug.Stack())

                // Return safe error to client
                c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
                    "error": "Internal server error",
                    "code":  "INTERNAL_ERROR",
                })
            }
        }()

        c.Next()
    }
}
```

### Logger Middleware

```go
// ============================================
// FILE: internal/middleware/logger.go
// PURPOSE: Log all HTTP requests with timing
// ============================================

package middleware

import (
    "log"
    "time"

    "github.com/gin-gonic/gin"
)

// Logger logs request details and duration
// FORMAT: METHOD PATH STATUS DURATION
// USAGE: All requests are logged for debugging and monitoring
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Start timer
        start := time.Now()

        // Process request
        c.Next()

        // Calculate duration
        duration := time.Since(start)

        // Log format: METHOD PATH STATUS DURATION
        log.Printf("%s %s %d %v",
            c.Request.Method,
            c.Request.URL.Path,
            c.Writer.Status(),
            duration,
        )
    }
}
```

### CORS Middleware

```go
// ============================================
// FILE: internal/middleware/cors.go
// PURPOSE: Handle Cross-Origin Resource Sharing
// ============================================

package middleware

import (
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"

    "github.com/yourcompany/approval-system/internal/config"
)

// CORS configures cross-origin request handling
// PARAMETERS:
//   - cfg: Application configuration with allowed origins
// FRONTEND INTEGRATION: Must match frontend URL
func CORS(cfg *config.Config) gin.HandlerFunc {
    return cors.New(cors.Config{
        // Allowed origins from config
        // DEVELOPMENT: http://localhost:3000
        // PRODUCTION: Your actual frontend domain
        AllowOrigins: cfg.CORS.AllowedOrigins,

        // Allowed HTTP methods
        AllowMethods: []string{
            "GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
        },

        // Allowed headers
        AllowHeaders: []string{
            "Accept",
            "Authorization",
            "Content-Type",
            "X-Requested-With",
        },

        // Headers exposed to client
        ExposeHeaders: []string{
            "Content-Length",
            "Content-Type",
        },

        // Allow credentials (cookies, auth headers)
        AllowCredentials: true,

        // Preflight cache duration
        MaxAge: 12 * 60 * 60, // 12 hours
    })
}
```

### Rate Limit Middleware

```go
// ============================================
// FILE: internal/middleware/ratelimit.go
// PURPOSE: Prevent API abuse
// ============================================

package middleware

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/ulule/limiter/v3"
    "github.com/ulule/limiter/v3/drivers/store/memory"

    "github.com/yourcompany/approval-system/internal/config"
)

// RateLimit limits requests per IP address
// PARAMETERS:
//   - cfg: Configuration with rate limit settings
// RETURNS: 429 Too Many Requests when limit exceeded
func RateLimit(cfg *config.Config) gin.HandlerFunc {
    // Create rate limit store (in-memory)
    // PRODUCTION: Consider Redis for distributed rate limiting
    store := memory.NewStore()

    // Create rate limiter
    rate := limiter.Rate{
        Period: cfg.RateLimit.Duration,
        Limit:  int64(cfg.RateLimit.Requests),
    }
    rateLimiter := limiter.New(store, rate)

    return func(c *gin.Context) {
        // Get client IP
        ip := c.ClientIP()

        // Check rate limit
        context, err := rateLimiter.Get(c.Request.Context(), ip)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
                "error": "Rate limit error",
                "code":  "RATE_LIMIT_ERROR",
            })
            return
        }

        // Set rate limit headers
        c.Header("X-RateLimit-Limit", string(rune(context.Limit)))
        c.Header("X-RateLimit-Remaining", string(rune(context.Remaining)))

        // Check if limit exceeded
        if context.Reached {
            c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
                "error": "Too many requests",
                "code":  "RATE_LIMIT_EXCEEDED",
            })
            return
        }

        c.Next()
    }
}
```

---

## Error Handling System

### Custom Error Types

```go
// ============================================
// FILE: pkg/errors/errors.go
// PURPOSE: Application-specific error types
// PATTERN: Sentinel errors with context
// ============================================

package errors

import (
    "errors"
    "fmt"
)

// ============================================
// SECTION: Sentinel Errors
// PURPOSE: Standard errors to check with errors.Is()
// ============================================

var (
    // ErrNotFound indicates resource doesn't exist
    // HTTP: 404 Not Found
    ErrNotFound = errors.New("resource not found")

    // ErrUnauthorized indicates authentication failure
    // HTTP: 401 Unauthorized
    ErrUnauthorized = errors.New("unauthorized")

    // ErrForbidden indicates authorization failure
    // HTTP: 403 Forbidden
    ErrForbidden = errors.New("forbidden")

    // ErrBadRequest indicates invalid input
    // HTTP: 400 Bad Request
    ErrBadRequest = errors.New("bad request")

    // ErrConflict indicates resource already exists
    // HTTP: 409 Conflict
    ErrConflict = errors.New("resource already exists")

    // ErrInternal indicates unexpected server error
    // HTTP: 500 Internal Server Error
    ErrInternal = errors.New("internal server error")
)

// ============================================
// SECTION: Validation Error
// PURPOSE: Carry field-level validation errors
// ============================================

// ValidationError holds field-level validation errors
// USAGE: Return from services when validation fails
// HTTP: 400 Bad Request with details
type ValidationError struct {
    Fields map[string]string
}

func (e *ValidationError) Error() string {
    return "validation failed"
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
    return &ValidationError{
        Fields: map[string]string{field: message},
    }
}

// AddField adds a field error to validation error
func (e *ValidationError) AddField(field, message string) {
    e.Fields[field] = message
}

// ============================================
// SECTION: Wrapped Errors
// PURPOSE: Add context to errors
// ============================================

// Wrap adds context to an error
// USAGE: return errors.Wrap(err, "failed to create user")
func Wrap(err error, message string) error {
    if err == nil {
        return nil
    }
    return fmt.Errorf("%s: %w", message, err)
}

// Is checks if error matches target
// USAGE: if errors.Is(err, errors.ErrNotFound)
func Is(err, target error) bool {
    return errors.Is(err, target)
}

// As finds first error in chain matching target
// USAGE: var ve *ValidationError; if errors.As(err, &ve)
func As(err error, target interface{}) bool {
    return errors.As(err, target)
}
```

### Error Handler Utility

```go
// ============================================
// FILE: internal/handlers/errors.go
// PURPOSE: Convert service errors to HTTP responses
// ============================================

package handlers

import (
    "log"
    "net/http"

    "github.com/gin-gonic/gin"

    apperrors "github.com/yourcompany/approval-system/pkg/errors"
)

// ============================================
// SECTION: Error Response Handler
// PURPOSE: Map internal errors to HTTP responses
// ============================================

// HandleError converts service errors to appropriate HTTP responses
// SECURITY: Never expose internal error details to client
// LOGGING: Full error logged server-side
func HandleError(c *gin.Context, err error) {
    // Log full error for debugging
    log.Printf("Error: %v", err)

    // Check for validation errors
    var validationErr *apperrors.ValidationError
    if apperrors.As(err, &validationErr) {
        c.JSON(http.StatusBadRequest, gin.H{
            "error":   "Validation failed",
            "code":    "VALIDATION_ERROR",
            "details": validationErr.Fields,
        })
        return
    }

    // Map sentinel errors to HTTP status codes
    switch {
    case apperrors.Is(err, apperrors.ErrNotFound):
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Resource not found",
            "code":  "NOT_FOUND",
        })

    case apperrors.Is(err, apperrors.ErrUnauthorized):
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Authentication required",
            "code":  "UNAUTHORIZED",
        })

    case apperrors.Is(err, apperrors.ErrForbidden):
        c.JSON(http.StatusForbidden, gin.H{
            "error": "Access denied",
            "code":  "FORBIDDEN",
        })

    case apperrors.Is(err, apperrors.ErrBadRequest):
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid request",
            "code":  "BAD_REQUEST",
        })

    case apperrors.Is(err, apperrors.ErrConflict):
        c.JSON(http.StatusConflict, gin.H{
            "error": "Resource already exists",
            "code":  "CONFLICT",
        })

    default:
        // Unknown error - log and return generic message
        log.Printf("Unhandled error: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "An unexpected error occurred",
            "code":  "INTERNAL_ERROR",
        })
    }
}

// ============================================
// SECTION: Success Response Helpers
// PURPOSE: Consistent success response format
// ============================================

// RespondOK sends a 200 response with data
func RespondOK(c *gin.Context, data interface{}) {
    c.JSON(http.StatusOK, gin.H{
        "data": data,
    })
}

// RespondCreated sends a 201 response with data
func RespondCreated(c *gin.Context, data interface{}) {
    c.JSON(http.StatusCreated, gin.H{
        "data":    data,
        "message": "Resource created successfully",
    })
}

// RespondNoContent sends a 204 response
func RespondNoContent(c *gin.Context) {
    c.Status(http.StatusNoContent)
}

// RespondList sends a paginated list response
func RespondList(c *gin.Context, data interface{}, pagination Pagination) {
    c.JSON(http.StatusOK, gin.H{
        "data":       data,
        "pagination": pagination,
    })
}

// Pagination holds pagination metadata
type Pagination struct {
    Page       int   `json:"page"`
    PerPage    int   `json:"per_page"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
}
```

---

## Health Check Endpoint

```go
// ============================================
// FILE: internal/handlers/health.go
// PURPOSE: Health check endpoint for monitoring
// ============================================

package handlers

import (
    "net/http"
    "runtime"
    "time"

    "github.com/gin-gonic/gin"
)

// ============================================
// SECTION: Health Check Handler
// PURPOSE: Provide system status for load balancers and monitoring
// ============================================

var startTime = time.Now()

// HealthCheck returns server health status
// ENDPOINT: GET /health
// AUTH: None (must be accessible by load balancers)
// RESPONSE: 200 OK with status details
func HealthCheck(c *gin.Context) {
    // Calculate uptime
    uptime := time.Since(startTime)

    // Get memory stats
    var mem runtime.MemStats
    runtime.ReadMemStats(&mem)

    c.JSON(http.StatusOK, gin.H{
        "status": "healthy",
        "time":   time.Now().UTC().Format(time.RFC3339),
        "uptime": uptime.String(),
        "system": gin.H{
            "goroutines":  runtime.NumGoroutine(),
            "memory_mb":   mem.Alloc / 1024 / 1024,
            "go_version":  runtime.Version(),
        },
    })
}
```

---

## Running the Server

### Makefile for Common Commands

```makefile
# ============================================
# FILE: Makefile
# PURPOSE: Common development commands
# ============================================

.PHONY: dev build run test lint clean

# Default target
all: build

# Development with hot reload
# REQUIRES: air installed (go install github.com/cosmtrek/air@latest)
dev:
	@echo "Starting development server with hot reload..."
	air

# Build production binary
build:
	@echo "Building production binary..."
	go build -o bin/server ./cmd/server

# Run without hot reload
run:
	@echo "Running server..."
	go run ./cmd/server

# Run all tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Lint code
lint:
	@echo "Running linter..."
	golangci-lint run

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Create .env from example
setup:
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo ".env file created. Please update with your settings."; \
	else \
		echo ".env file already exists."; \
	fi

# Database operations
db-migrate:
	@echo "Running migrations..."
	go run ./cmd/server migrate

db-seed:
	@echo "Seeding database..."
	go run ./cmd/server seed

db-reset:
	@echo "Resetting database..."
	rm -f ./data/approval.db
	go run ./cmd/server migrate
	go run ./cmd/server seed
```

### Air Configuration for Hot Reload

```toml
# ============================================
# FILE: .air.toml
# PURPOSE: Hot reload configuration for development
# ============================================

root = "."
testdata_dir = "testdata"
tmp_dir = "tmp"

[build]
  # Build command
  cmd = "go build -o ./tmp/main ./cmd/server"

  # Binary to run
  bin = "./tmp/main"

  # Watch these extensions
  include_ext = ["go", "tpl", "tmpl", "html"]

  # Exclude directories
  exclude_dir = ["assets", "tmp", "vendor", "testdata", "node_modules"]

  # Exclude files
  exclude_file = []

  # Exclude regex patterns
  exclude_regex = ["_test.go"]

  # Delay before restarting (milliseconds)
  delay = 1000

[log]
  # Show build time
  time = true

[color]
  # Color output
  main = "cyan"
  watcher = "magenta"
  build = "yellow"
  runner = "green"

[misc]
  # Clean on exit
  clean_on_exit = true
```

### .gitignore

```gitignore
# ============================================
# FILE: .gitignore
# PURPOSE: Git ignore rules
# ============================================

# Binaries
bin/
tmp/
*.exe

# Environment files (contain secrets)
.env
.env.local
.env.*.local

# Database files
*.db
*.sqlite
data/

# Test coverage
coverage.out
coverage.html

# IDE
.idea/
.vscode/
*.swp
*.swo

# OS files
.DS_Store
Thumbs.db

# Logs
*.log

# Air hot reload
tmp/
```

---

## Common Mid-Level Mistakes

### Mistake 1: Not Using Dependency Injection

```go
// ============================================
// WRONG: Creating dependencies inside handler
// ============================================
func CreateUser(c *gin.Context) {
    // BAD: Creates new service every request
    // BAD: Creates new DB connection every request
    db := database.Connect()
    service := services.NewUserService(db)
    user, err := service.Create(...)
}

// ============================================
// CORRECT: Inject dependencies
// ============================================

// Handler struct holds dependencies
type UserHandler struct {
    userService *services.UserService
}

// Constructor receives dependencies
func NewUserHandler(userService *services.UserService) *UserHandler {
    return &UserHandler{userService: userService}
}

// Method uses injected service
func (h *UserHandler) CreateUser(c *gin.Context) {
    user, err := h.userService.Create(...)
}
```

### Mistake 2: Ignoring Graceful Shutdown

```go
// ============================================
// WRONG: Simple server start (loses in-flight requests)
// ============================================
func main() {
    router := setupRouter()
    router.Run(":8080") // No graceful shutdown!
}

// ============================================
// CORRECT: Graceful shutdown (see main.go above)
// ============================================
// Create server, start in goroutine, wait for signal,
// shutdown with timeout
```

### Mistake 3: Hardcoding Configuration

```go
// ============================================
// WRONG: Hardcoded values
// ============================================
jwtSecret := "my-secret-key"
dbPath := "./data/app.db"
port := "8080"

// ============================================
// CORRECT: Use configuration system
// ============================================
cfg := config.Get()
jwtSecret := cfg.JWT.Secret
dbPath := cfg.Database.Path
port := cfg.App.Port
```

---

## Testing the Setup

### Manual Testing with curl

```bash
# ============================================
# Test health check endpoint
# ============================================
curl http://localhost:8080/health

# Expected response:
# {
#   "status": "healthy",
#   "time": "2024-01-15T10:30:00Z",
#   "uptime": "5m30s",
#   "system": {
#     "goroutines": 5,
#     "memory_mb": 12,
#     "go_version": "go1.21.5"
#   }
# }

# ============================================
# Test CORS preflight
# ============================================
curl -X OPTIONS http://localhost:8080/api/v1/users \
  -H "Origin: http://localhost:3000" \
  -H "Access-Control-Request-Method: GET" \
  -v

# Should return CORS headers

# ============================================
# Test rate limiting (send many requests quickly)
# ============================================
for i in {1..150}; do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/health
done

# After limit exceeded, should see 429 responses

# ============================================
# Test 404 handling
# ============================================
curl http://localhost:8080/api/v1/nonexistent

# Expected: 404 Not Found
```

### Verify Database Created

```bash
# Check database file exists
ls -la ./data/

# Check tables were created (requires sqlite3)
sqlite3 ./data/approval.db ".tables"

# Expected output: companies, users, roles, etc.
```

---

## Next Steps

With the backend foundation set up, proceed to:

**[04-PROJECT-SETUP-FRONTEND.md](./04-PROJECT-SETUP-FRONTEND.md)** - Setting up the Next.js frontend

This will cover:
1. Next.js 14 project initialization
2. TypeScript configuration
3. Tailwind CSS setup
4. shadcn/ui components
5. API client configuration
6. Authentication context
7. Basic layout structure
