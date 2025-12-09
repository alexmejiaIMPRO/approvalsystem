# 05 - Multi-Tenancy Implementation

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Multi-Tenancy Strategy](#multi-tenancy-strategy)
3. [JWT Claims Structure](#jwt-claims-structure)
4. [Tenant Context Middleware](#tenant-context-middleware)
5. [GORM Scopes for Automatic Filtering](#gorm-scopes-for-automatic-filtering)
6. [Service Layer Integration](#service-layer-integration)
7. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
8. [Security Testing](#security-testing)
9. [Complete Data Flow](#complete-data-flow)

---

## Why This Matters (Senior Perspective)

### Multi-Tenancy is Non-Negotiable for B2B SaaS

Multi-tenancy determines whether your B2B SaaS can:
- Scale efficiently (one codebase, many customers)
- Maintain data privacy (no cross-tenant leaks)
- Pass security audits (SOC 2, GDPR compliance)
- Support enterprise customers (strict data isolation)

```
MULTI-TENANCY FAILURE MODES:
├── Data leak: Customer A sees Customer B's data
│   └── Result: Legal liability, lost trust, potential lawsuits
├── Missing filter: Query returns all tenants' data
│   └── Result: Performance issues, privacy violations
├── Bypass vulnerability: Attacker crafts request to access other tenant
│   └── Result: Complete security breach
└── Inconsistent enforcement: Some endpoints isolated, others not
    └── Result: Unpredictable security holes
```

### The Golden Rule

> **Every database query that touches tenant data MUST include company_id filter.**
>
> No exceptions. No shortcuts. Automate this wherever possible.

---

## Multi-Tenancy Strategy

### Row-Level Isolation Pattern

We use **row-level isolation** where all tenants share tables, but each row is tagged with `company_id`:

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         ROW-LEVEL ISOLATION                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  USERS TABLE:                                                                │
│  ┌────────┬────────────┬─────────────────┬───────────────────┐              │
│  │   id   │ company_id │     email       │       name        │              │
│  ├────────┼────────────┼─────────────────┼───────────────────┤              │
│  │   1    │     1      │ alice@acme.com  │ Alice (Acme)      │ ◄── Tenant 1│
│  │   2    │     1      │ bob@acme.com    │ Bob (Acme)        │ ◄── Tenant 1│
│  │   3    │     2      │ carol@xyz.com   │ Carol (XYZ Corp)  │ ◄── Tenant 2│
│  │   4    │     2      │ dave@xyz.com    │ Dave (XYZ Corp)   │ ◄── Tenant 2│
│  └────────┴────────────┴─────────────────┴───────────────────┘              │
│                                                                              │
│  QUERY FROM TENANT 1:                                                        │
│  SELECT * FROM users WHERE company_id = 1                                    │
│  RESULT: Only Alice and Bob                                                  │
│                                                                              │
│  QUERY FROM TENANT 2:                                                        │
│  SELECT * FROM users WHERE company_id = 2                                    │
│  RESULT: Only Carol and Dave                                                 │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Implementation Layers

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    MULTI-TENANCY ENFORCEMENT LAYERS                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  1. JWT Token (Authentication Layer)                                         │
│     └── Contains company_id claim, cryptographically signed                 │
│                                                                              │
│  2. Auth Middleware (Request Layer)                                          │
│     └── Extracts company_id from JWT, adds to context                       │
│                                                                              │
│  3. Tenant Middleware (Request Layer)                                        │
│     └── Adds company_id to request context for easy access                  │
│                                                                              │
│  4. Service Layer (Business Logic)                                           │
│     └── Extracts company_id from context, passes to repository              │
│                                                                              │
│  5. GORM Scopes (Data Layer)                                                 │
│     └── Automatically adds WHERE company_id = ? to queries                  │
│                                                                              │
│  6. Database Constraints (Data Layer)                                        │
│     └── Foreign keys and unique constraints include company_id              │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## JWT Claims Structure

### JWT Payload Design

```go
// ============================================
// FILE: internal/utils/jwt.go
// PURPOSE: JWT token generation and validation
// SECURITY: Contains tenant context in claims
// ============================================

package utils

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/yourcompany/approval-system/internal/config"
)

// ============================================
// SECTION: Custom Claims
// PURPOSE: Include tenant and user context in JWT
// ============================================

// CustomClaims extends standard JWT claims with our data
// SECURITY: These claims are signed and cannot be tampered with
type CustomClaims struct {
    // Standard JWT claims
    jwt.RegisteredClaims

    // User identification
    // PURPOSE: Identify the authenticated user
    UserID uint `json:"user_id"`

    // Tenant identification
    // CRITICAL: Used for data isolation
    // SOURCE: User's company_id from database
    CompanyID uint `json:"company_id"`

    // User's email (for display/logging)
    Email string `json:"email"`

    // User's role ID (for RBAC)
    RoleID uint `json:"role_id"`

    // User's permissions (for RBAC)
    // NOTE: Denormalized for performance
    // TRADEOFF: Token larger, but no DB lookup needed
    Permissions []string `json:"permissions"`
}

// ============================================
// SECTION: Token Generation
// ============================================

// TokenPair holds access and refresh tokens
type TokenPair struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
}

// GenerateTokenPair creates new access and refresh tokens
// PARAMETERS:
//   - userID: Database ID of the user
//   - companyID: User's company (tenant) ID
//   - email: User's email address
//   - roleID: User's role ID
//   - permissions: User's permission strings
// RETURNS:
//   - TokenPair: Access and refresh tokens
//   - error: Any generation errors
// USAGE: Called after successful login
func GenerateTokenPair(
    userID, companyID, roleID uint,
    email string,
    permissions []string,
) (*TokenPair, error) {
    cfg := config.Get()

    // Generate access token
    // EXPIRY: Short-lived (15 minutes default)
    // PURPOSE: Main authentication token
    accessToken, err := generateToken(
        userID, companyID, email, roleID, permissions,
        cfg.JWT.AccessExpiry,
        cfg.JWT.Secret,
    )
    if err != nil {
        return nil, err
    }

    // Generate refresh token
    // EXPIRY: Long-lived (7 days default)
    // PURPOSE: Obtain new access tokens without re-login
    // NOTE: Refresh tokens have minimal claims (just user ID)
    refreshToken, err := generateRefreshToken(userID, cfg.JWT.RefreshExpiry, cfg.JWT.Secret)
    if err != nil {
        return nil, err
    }

    return &TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
    }, nil
}

// generateToken creates a signed JWT with custom claims
func generateToken(
    userID, companyID uint,
    email string,
    roleID uint,
    permissions []string,
    expiry time.Duration,
    secret string,
) (string, error) {
    // Build claims
    claims := CustomClaims{
        RegisteredClaims: jwt.RegisteredClaims{
            // Unique token ID (for revocation tracking)
            ID: generateTokenID(),

            // Token subject (user identifier)
            Subject: fmt.Sprintf("%d", userID),

            // Issuer (your application)
            Issuer: "approval-system",

            // Issued at time
            IssuedAt: jwt.NewNumericDate(time.Now()),

            // Expiration time
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
        },
        UserID:      userID,
        CompanyID:   companyID,      // CRITICAL: Tenant identifier
        Email:       email,
        RoleID:      roleID,
        Permissions: permissions,
    }

    // Create token with claims
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    // Sign token with secret
    return token.SignedString([]byte(secret))
}

// generateRefreshToken creates a minimal refresh token
func generateRefreshToken(userID uint, expiry time.Duration, secret string) (string, error) {
    claims := jwt.RegisteredClaims{
        ID:        generateTokenID(),
        Subject:   fmt.Sprintf("%d", userID),
        Issuer:    "approval-system",
        IssuedAt:  jwt.NewNumericDate(time.Now()),
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

// ============================================
// SECTION: Token Validation
// ============================================

// ValidateAccessToken validates and parses an access token
// PARAMETERS:
//   - tokenString: The JWT string from Authorization header
// RETURNS:
//   - *CustomClaims: Parsed claims if valid
//   - error: Validation errors
// SECURITY: Verifies signature and expiration
func ValidateAccessToken(tokenString string) (*CustomClaims, error) {
    cfg := config.Get()

    // Parse token with claims
    token, err := jwt.ParseWithClaims(
        tokenString,
        &CustomClaims{},
        func(token *jwt.Token) (interface{}, error) {
            // Verify signing method
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, errors.New("invalid signing method")
            }
            return []byte(cfg.JWT.Secret), nil
        },
    )

    if err != nil {
        return nil, err
    }

    // Extract claims
    claims, ok := token.Claims.(*CustomClaims)
    if !ok || !token.Valid {
        return nil, errors.New("invalid token claims")
    }

    return claims, nil
}

// Helper function to generate unique token IDs
func generateTokenID() string {
    return uuid.New().String()
}
```

---

## Tenant Context Middleware

### Auth Middleware (Extract JWT)

```go
// ============================================
// FILE: internal/middleware/auth.go
// PURPOSE: Authenticate requests via JWT
// EXTRACTS: User and company context from token
// ============================================

package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/yourcompany/approval-system/internal/config"
    "github.com/yourcompany/approval-system/internal/utils"
)

// ============================================
// SECTION: Context Keys
// PURPOSE: Type-safe context key definitions
// ============================================

// Context keys for storing extracted values
const (
    // ContextKeyUserID stores the authenticated user's ID
    ContextKeyUserID = "user_id"

    // ContextKeyCompanyID stores the user's company (tenant) ID
    // CRITICAL: Used for all data isolation
    ContextKeyCompanyID = "company_id"

    // ContextKeyEmail stores the user's email
    ContextKeyEmail = "email"

    // ContextKeyRoleID stores the user's role ID
    ContextKeyRoleID = "role_id"

    // ContextKeyPermissions stores the user's permissions
    ContextKeyPermissions = "permissions"
)

// ============================================
// SECTION: Auth Middleware
// PURPOSE: Validate JWT and extract claims to context
// ============================================

// Auth returns middleware that validates JWT tokens
// FLOW:
//   1. Extract token from Authorization header
//   2. Validate token signature and expiration
//   3. Extract claims and add to Gin context
//   4. Call next handler
// RESPONSE ON FAILURE: 401 Unauthorized
func Auth(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        // ============================================
        // STEP 1: Extract token from header
        // FORMAT: Authorization: Bearer <token>
        // ============================================
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "error": "Authorization header required",
                "code":  "MISSING_AUTH_HEADER",
            })
            return
        }

        // Parse Bearer token
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || parts[0] != "Bearer" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid authorization header format",
                "code":  "INVALID_AUTH_FORMAT",
            })
            return
        }

        tokenString := parts[1]

        // ============================================
        // STEP 2: Validate token
        // CHECKS: Signature, expiration, claims
        // ============================================
        claims, err := utils.ValidateAccessToken(tokenString)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid or expired token",
                "code":  "INVALID_TOKEN",
            })
            return
        }

        // ============================================
        // STEP 3: Store claims in context
        // USAGE: Accessed by handlers and services
        // ============================================

        // User ID - identifies the authenticated user
        c.Set(ContextKeyUserID, claims.UserID)

        // Company ID - CRITICAL for tenant isolation
        // This value will be used in EVERY database query
        c.Set(ContextKeyCompanyID, claims.CompanyID)

        // Additional context
        c.Set(ContextKeyEmail, claims.Email)
        c.Set(ContextKeyRoleID, claims.RoleID)
        c.Set(ContextKeyPermissions, claims.Permissions)

        // ============================================
        // STEP 4: Continue to next handler
        // ============================================
        c.Next()
    }
}

// ============================================
// SECTION: Context Helper Functions
// PURPOSE: Type-safe context value extraction
// ============================================

// GetUserID extracts user ID from context
// USAGE: userID := middleware.GetUserID(c)
// RETURNS: 0 if not found (shouldn't happen after Auth middleware)
func GetUserID(c *gin.Context) uint {
    if userID, exists := c.Get(ContextKeyUserID); exists {
        return userID.(uint)
    }
    return 0
}

// GetCompanyID extracts company ID from context
// CRITICAL: Use this for all tenant-scoped queries
// USAGE: companyID := middleware.GetCompanyID(c)
func GetCompanyID(c *gin.Context) uint {
    if companyID, exists := c.Get(ContextKeyCompanyID); exists {
        return companyID.(uint)
    }
    return 0
}

// GetPermissions extracts permissions from context
// USAGE: permissions := middleware.GetPermissions(c)
func GetPermissions(c *gin.Context) []string {
    if permissions, exists := c.Get(ContextKeyPermissions); exists {
        return permissions.([]string)
    }
    return []string{}
}
```

### Tenant Scope Middleware

```go
// ============================================
// FILE: internal/middleware/tenant.go
// PURPOSE: Ensure tenant context is available
// ADDS: Tenant ID to standard Go context for services
// ============================================

package middleware

import (
    "context"
    "net/http"

    "github.com/gin-gonic/gin"
)

// TenantContextKey is the key for tenant ID in Go context
type tenantContextKey struct{}

// TenantScope ensures company_id is available in context
// PREREQUISITE: Must be called after Auth middleware
// PURPOSE: Makes tenant ID available to services via standard context
func TenantScope() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get company ID from Gin context (set by Auth middleware)
        companyID := GetCompanyID(c)
        if companyID == 0 {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "error": "Tenant context not found",
                "code":  "MISSING_TENANT",
            })
            return
        }

        // Add to standard Go context
        // WHY: Services use context.Context, not gin.Context
        ctx := context.WithValue(c.Request.Context(), tenantContextKey{}, companyID)
        c.Request = c.Request.WithContext(ctx)

        c.Next()
    }
}

// CompanyIDFromContext extracts company ID from standard context
// USAGE: companyID := middleware.CompanyIDFromContext(ctx)
// USED BY: Services, repositories
func CompanyIDFromContext(ctx context.Context) uint {
    if companyID, ok := ctx.Value(tenantContextKey{}).(uint); ok {
        return companyID
    }
    return 0
}

// UserIDContextKey for user ID in context
type userContextKey struct{}

// UserIDFromContext extracts user ID from standard context
func UserIDFromContext(ctx context.Context) uint {
    if userID, ok := ctx.Value(userContextKey{}).(uint); ok {
        return userID
    }
    return 0
}
```

---

## GORM Scopes for Automatic Filtering

### Database Scopes

```go
// ============================================
// FILE: internal/database/scopes.go
// PURPOSE: GORM scopes for automatic tenant filtering
// CRITICAL: These enforce data isolation at the query level
// ============================================

package database

import (
    "context"

    "gorm.io/gorm"
    "github.com/yourcompany/approval-system/internal/middleware"
)

// ============================================
// SECTION: Tenant Scoping
// PURPOSE: Automatically add company_id filter to queries
// ============================================

// ForCompany returns a scope that filters by company_id
// USAGE: db.Scopes(ForCompany(companyID)).Find(&users)
// PARAMETER:
//   - companyID: The tenant ID to filter by
// RETURNS: GORM scope function
func ForCompany(companyID uint) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Where("company_id = ?", companyID)
    }
}

// ForCompanyFromContext extracts company_id from context and creates scope
// USAGE: db.Scopes(ForCompanyFromContext(ctx)).Find(&users)
// CONVENIENCE: Combines context extraction and scope creation
func ForCompanyFromContext(ctx context.Context) func(db *gorm.DB) *gorm.DB {
    companyID := middleware.CompanyIDFromContext(ctx)
    return ForCompany(companyID)
}

// ============================================
// SECTION: Compound Scopes
// PURPOSE: Common query patterns
// ============================================

// ActiveForCompany filters by company and active status
// USAGE: For entities with is_active or status='active' fields
func ActiveForCompany(companyID uint) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Where("company_id = ? AND is_active = ?", companyID, true)
    }
}

// ByIDAndCompany finds entity by ID ensuring company ownership
// USAGE: db.Scopes(ByIDAndCompany(id, companyID)).First(&entity)
// SECURITY: Prevents accessing other company's resources by ID
func ByIDAndCompany(id, companyID uint) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Where("id = ? AND company_id = ?", id, companyID)
    }
}

// ============================================
// SECTION: Pagination Scope
// PURPOSE: Standard pagination for lists
// ============================================

// Paginate applies pagination to query
// PARAMETERS:
//   - page: Page number (1-based)
//   - perPage: Items per page
// USAGE: db.Scopes(Paginate(1, 20)).Find(&items)
func Paginate(page, perPage int) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        if page < 1 {
            page = 1
        }
        if perPage < 1 {
            perPage = 20
        }
        if perPage > 100 {
            perPage = 100 // Max limit to prevent abuse
        }

        offset := (page - 1) * perPage
        return db.Offset(offset).Limit(perPage)
    }
}

// ============================================
// SECTION: Ordering Scopes
// PURPOSE: Standard ordering options
// ============================================

// OrderByCreatedDesc orders by created_at descending (newest first)
func OrderByCreatedDesc() func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Order("created_at DESC")
    }
}

// OrderByCreatedAsc orders by created_at ascending (oldest first)
func OrderByCreatedAsc() func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Order("created_at ASC")
    }
}
```

---

## Service Layer Integration

### Example Service with Tenant Isolation

```go
// ============================================
// FILE: internal/services/user_service.go
// PURPOSE: User business logic with tenant isolation
// DEMONSTRATES: Proper multi-tenant service pattern
// ============================================

package services

import (
    "context"
    "errors"

    "gorm.io/gorm"
    "github.com/yourcompany/approval-system/internal/database"
    "github.com/yourcompany/approval-system/internal/middleware"
    "github.com/yourcompany/approval-system/internal/models"
    apperrors "github.com/yourcompany/approval-system/pkg/errors"
)

// UserService handles user-related business logic
type UserService struct {
    db *gorm.DB
}

// NewUserService creates a new UserService
func NewUserService(db *gorm.DB) *UserService {
    return &UserService{db: db}
}

// ============================================
// SECTION: List Users
// PURPOSE: Get all users for the current tenant
// ============================================

// ListParams holds pagination and filter options
type ListParams struct {
    Page    int
    PerPage int
    Search  string
}

// ListResult holds paginated results
type ListResult struct {
    Users      []models.User
    Total      int64
    Page       int
    PerPage    int
    TotalPages int
}

// List returns all users for the current tenant
// PARAMETERS:
//   - ctx: Context with tenant information
//   - params: Pagination and filter options
// RETURNS:
//   - ListResult: Paginated user list
//   - error: Any errors
// TENANT ISOLATION: Automatically filtered by company_id
func (s *UserService) List(ctx context.Context, params ListParams) (*ListResult, error) {
    // Extract company ID from context
    // CRITICAL: This ensures we only query this tenant's data
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    // Set defaults
    if params.Page < 1 {
        params.Page = 1
    }
    if params.PerPage < 1 {
        params.PerPage = 20
    }

    var users []models.User
    var total int64

    // Build base query with tenant scope
    // SECURITY: ForCompany scope ensures only this company's users
    query := s.db.Model(&models.User{}).
        Scopes(database.ForCompany(companyID))

    // Apply search filter if provided
    if params.Search != "" {
        query = query.Where(
            "name LIKE ? OR email LIKE ?",
            "%"+params.Search+"%",
            "%"+params.Search+"%",
        )
    }

    // Get total count (before pagination)
    if err := query.Count(&total).Error; err != nil {
        return nil, apperrors.Wrap(err, "failed to count users")
    }

    // Apply pagination and execute
    if err := query.
        Scopes(database.Paginate(params.Page, params.PerPage)).
        Preload("Role").
        Preload("Department").
        Order("created_at DESC").
        Find(&users).Error; err != nil {
        return nil, apperrors.Wrap(err, "failed to list users")
    }

    // Calculate total pages
    totalPages := int(total) / params.PerPage
    if int(total)%params.PerPage > 0 {
        totalPages++
    }

    return &ListResult{
        Users:      users,
        Total:      total,
        Page:       params.Page,
        PerPage:    params.PerPage,
        TotalPages: totalPages,
    }, nil
}

// ============================================
// SECTION: Get Single User
// PURPOSE: Get user by ID with tenant verification
// ============================================

// GetByID retrieves a user by ID
// PARAMETERS:
//   - ctx: Context with tenant information
//   - id: User ID to retrieve
// RETURNS:
//   - *models.User: The user if found
//   - error: ErrNotFound if not found or wrong tenant
// SECURITY: Verifies user belongs to current tenant
func (s *UserService) GetByID(ctx context.Context, id uint) (*models.User, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    var user models.User

    // Query with BOTH id AND company_id
    // SECURITY: Prevents accessing users from other companies
    err := s.db.
        Scopes(database.ByIDAndCompany(id, companyID)).
        Preload("Role").
        Preload("Department").
        First(&user).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            // Return NotFound whether user doesn't exist or belongs to another company
            // SECURITY: Don't reveal whether user exists in another company
            return nil, apperrors.ErrNotFound
        }
        return nil, apperrors.Wrap(err, "failed to get user")
    }

    return &user, nil
}

// ============================================
// SECTION: Create User
// PURPOSE: Create new user for current tenant
// ============================================

// CreateUserInput holds data for creating a user
type CreateUserInput struct {
    Email        string
    Name         string
    RoleID       uint
    DepartmentID *uint
    ManagerID    *uint
}

// Create creates a new user
// PARAMETERS:
//   - ctx: Context with tenant information
//   - input: User creation data
// RETURNS:
//   - *models.User: Created user
//   - error: Validation or creation errors
// TENANT: User is automatically assigned to current company
func (s *UserService) Create(ctx context.Context, input CreateUserInput) (*models.User, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    // Validate role belongs to this company
    // SECURITY: Prevent assigning roles from other companies
    var role models.Role
    err := s.db.
        Scopes(database.ByIDAndCompany(input.RoleID, companyID)).
        First(&role).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, apperrors.NewValidationError("role_id", "Invalid role")
        }
        return nil, err
    }

    // Check email uniqueness within company
    var existingCount int64
    s.db.Model(&models.User{}).
        Scopes(database.ForCompany(companyID)).
        Where("email = ?", input.Email).
        Count(&existingCount)

    if existingCount > 0 {
        return nil, apperrors.NewValidationError("email", "Email already exists")
    }

    // Create user with company_id from context
    // CRITICAL: company_id is set from context, NOT from input
    user := &models.User{
        CompanyID:    companyID,  // Set from authenticated context
        Email:        input.Email,
        Name:         input.Name,
        RoleID:       input.RoleID,
        DepartmentID: input.DepartmentID,
        ManagerID:    input.ManagerID,
        Status:       "active",
    }

    if err := s.db.Create(user).Error; err != nil {
        return nil, apperrors.Wrap(err, "failed to create user")
    }

    // Reload with relationships
    return s.GetByID(ctx, user.ID)
}

// ============================================
// SECTION: Update User
// PURPOSE: Update user with tenant verification
// ============================================

// UpdateUserInput holds data for updating a user
type UpdateUserInput struct {
    Name         *string
    RoleID       *uint
    DepartmentID *uint
    ManagerID    *uint
    Status       *string
}

// Update updates an existing user
// PARAMETERS:
//   - ctx: Context with tenant information
//   - id: User ID to update
//   - input: Update data
// SECURITY: Verifies user belongs to current tenant
func (s *UserService) Update(ctx context.Context, id uint, input UpdateUserInput) (*models.User, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    // Get existing user (with tenant check)
    user, err := s.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // Build updates
    updates := make(map[string]interface{})

    if input.Name != nil {
        updates["name"] = *input.Name
    }
    if input.RoleID != nil {
        // Validate role belongs to this company
        var role models.Role
        if err := s.db.Scopes(database.ByIDAndCompany(*input.RoleID, companyID)).First(&role).Error; err != nil {
            return nil, apperrors.NewValidationError("role_id", "Invalid role")
        }
        updates["role_id"] = *input.RoleID
    }
    if input.DepartmentID != nil {
        updates["department_id"] = *input.DepartmentID
    }
    if input.ManagerID != nil {
        updates["manager_id"] = *input.ManagerID
    }
    if input.Status != nil {
        updates["status"] = *input.Status
    }

    // Perform update
    if len(updates) > 0 {
        if err := s.db.Model(user).Updates(updates).Error; err != nil {
            return nil, apperrors.Wrap(err, "failed to update user")
        }
    }

    // Return updated user
    return s.GetByID(ctx, id)
}

// ============================================
// SECTION: Delete User
// PURPOSE: Soft delete user with tenant verification
// ============================================

// Delete soft-deletes a user
// SECURITY: Verifies user belongs to current tenant
func (s *UserService) Delete(ctx context.Context, id uint) error {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return apperrors.ErrUnauthorized
    }

    // Delete with company check
    // GORM will soft-delete (set deleted_at)
    result := s.db.
        Scopes(database.ByIDAndCompany(id, companyID)).
        Delete(&models.User{})

    if result.Error != nil {
        return apperrors.Wrap(result.Error, "failed to delete user")
    }

    if result.RowsAffected == 0 {
        return apperrors.ErrNotFound
    }

    return nil
}
```

---

## Common Mid-Level Mistakes

### Mistake 1: Forgetting to Check Company Ownership on Related Resources

```go
// ============================================
// WRONG: Not validating related resource ownership
// ============================================
func (s *Service) AssignRole(ctx context.Context, userID, roleID uint) error {
    companyID := middleware.CompanyIDFromContext(ctx)

    // Gets user correctly scoped
    user, err := s.userRepo.GetByID(ctx, userID)
    if err != nil {
        return err
    }

    // BUG: roleID could be from another company!
    return s.db.Model(user).Update("role_id", roleID).Error
}

// ============================================
// CORRECT: Validate all related resources
// ============================================
func (s *Service) AssignRole(ctx context.Context, userID, roleID uint) error {
    companyID := middleware.CompanyIDFromContext(ctx)

    // Get user with company check
    user, err := s.userRepo.GetByID(ctx, userID)
    if err != nil {
        return err
    }

    // ALSO check role belongs to same company
    var role models.Role
    err = s.db.Scopes(database.ByIDAndCompany(roleID, companyID)).First(&role).Error
    if err != nil {
        return apperrors.NewValidationError("role_id", "Invalid role for this company")
    }

    return s.db.Model(user).Update("role_id", roleID).Error
}
```

### Mistake 2: Using User-Provided Company ID

```go
// ============================================
// WRONG: Trusting company_id from request body
// ============================================
type CreateUserRequest struct {
    CompanyID uint   `json:"company_id"` // DANGER!
    Email     string `json:"email"`
    Name      string `json:"name"`
}

func (h *Handler) CreateUser(c *gin.Context) {
    var req CreateUserRequest
    c.ShouldBindJSON(&req)

    user := models.User{
        CompanyID: req.CompanyID, // SECURITY HOLE: User can set any company!
        Email:     req.Email,
    }
    h.db.Create(&user)
}

// ============================================
// CORRECT: Always use company_id from auth context
// ============================================
type CreateUserRequest struct {
    // NO company_id field - comes from auth context
    Email string `json:"email" binding:"required,email"`
    Name  string `json:"name" binding:"required"`
}

func (h *Handler) CreateUser(c *gin.Context) {
    var req CreateUserRequest
    c.ShouldBindJSON(&req)

    // Get company_id from authenticated context
    companyID := middleware.GetCompanyID(c)

    user := models.User{
        CompanyID: companyID, // SECURE: From JWT, not from user input
        Email:     req.Email,
    }
    h.db.Create(&user)
}
```

### Mistake 3: Missing Scope in One Query

```go
// ============================================
// WRONG: Forgot scope on one query in a chain
// ============================================
func (s *Service) GetDashboardStats(ctx context.Context) (*Stats, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    var userCount, requestCount, pendingCount int64

    // Correct: scoped
    s.db.Model(&models.User{}).Scopes(database.ForCompany(companyID)).Count(&userCount)

    // Correct: scoped
    s.db.Model(&models.Request{}).Scopes(database.ForCompany(companyID)).Count(&requestCount)

    // BUG: Missing scope! Returns ALL companies' pending approvals
    s.db.Model(&models.Approval{}).Where("status = ?", "pending").Count(&pendingCount)

    return &Stats{userCount, requestCount, pendingCount}, nil
}

// ============================================
// CORRECT: Scope on every query
// ============================================
func (s *Service) GetDashboardStats(ctx context.Context) (*Stats, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    var userCount, requestCount, pendingCount int64

    s.db.Model(&models.User{}).Scopes(database.ForCompany(companyID)).Count(&userCount)
    s.db.Model(&models.Request{}).Scopes(database.ForCompany(companyID)).Count(&requestCount)

    // FIXED: Added scope
    s.db.Model(&models.Approval{}).
        Scopes(database.ForCompany(companyID)).
        Where("status = ?", "pending").
        Count(&pendingCount)

    return &Stats{userCount, requestCount, pendingCount}, nil
}
```

---

## Security Testing

### Multi-Tenancy Security Tests

```go
// ============================================
// FILE: internal/services/user_service_test.go
// PURPOSE: Test multi-tenant isolation
// ============================================

package services_test

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

// TestMultiTenantIsolation_ListUsers verifies users can only see their company's users
func TestMultiTenantIsolation_ListUsers(t *testing.T) {
    // Setup: Create two companies with users
    company1 := createTestCompany(t, "Company A")
    company2 := createTestCompany(t, "Company B")

    user1 := createTestUser(t, company1.ID, "user1@a.com")
    user2 := createTestUser(t, company1.ID, "user2@a.com")
    user3 := createTestUser(t, company2.ID, "user3@b.com")

    // Test: Company 1 context should only see Company 1 users
    ctx1 := contextWithCompany(company1.ID)
    result, err := userService.List(ctx1, ListParams{Page: 1, PerPage: 100})

    require.NoError(t, err)
    assert.Len(t, result.Users, 2)
    assert.Equal(t, user1.ID, result.Users[0].ID)
    assert.Equal(t, user2.ID, result.Users[1].ID)

    // Test: Company 2 context should only see Company 2 users
    ctx2 := contextWithCompany(company2.ID)
    result, err = userService.List(ctx2, ListParams{Page: 1, PerPage: 100})

    require.NoError(t, err)
    assert.Len(t, result.Users, 1)
    assert.Equal(t, user3.ID, result.Users[0].ID)
}

// TestMultiTenantIsolation_GetByID verifies cross-tenant access is blocked
func TestMultiTenantIsolation_GetByID(t *testing.T) {
    company1 := createTestCompany(t, "Company A")
    company2 := createTestCompany(t, "Company B")

    user1 := createTestUser(t, company1.ID, "user1@a.com")

    // Test: Company 1 can access their own user
    ctx1 := contextWithCompany(company1.ID)
    user, err := userService.GetByID(ctx1, user1.ID)
    require.NoError(t, err)
    assert.Equal(t, user1.ID, user.ID)

    // Test: Company 2 cannot access Company 1's user
    ctx2 := contextWithCompany(company2.ID)
    _, err = userService.GetByID(ctx2, user1.ID)

    // Should return NotFound (not Forbidden - don't reveal existence)
    assert.ErrorIs(t, err, apperrors.ErrNotFound)
}

// TestMultiTenantIsolation_CreateUser verifies company_id comes from context
func TestMultiTenantIsolation_CreateUser(t *testing.T) {
    company1 := createTestCompany(t, "Company A")
    company2 := createTestCompany(t, "Company B")
    role := createTestRole(t, company1.ID, "Employee")

    // Create user in Company 1 context
    ctx1 := contextWithCompany(company1.ID)
    user, err := userService.Create(ctx1, CreateUserInput{
        Email:  "newuser@a.com",
        Name:   "New User",
        RoleID: role.ID,
    })

    require.NoError(t, err)
    // CRITICAL: User should be in Company 1, not any other
    assert.Equal(t, company1.ID, user.CompanyID)

    // Verify user is NOT visible to Company 2
    ctx2 := contextWithCompany(company2.ID)
    _, err = userService.GetByID(ctx2, user.ID)
    assert.ErrorIs(t, err, apperrors.ErrNotFound)
}

// TestMultiTenantIsolation_CrossCompanyRole verifies role validation
func TestMultiTenantIsolation_CrossCompanyRole(t *testing.T) {
    company1 := createTestCompany(t, "Company A")
    company2 := createTestCompany(t, "Company B")

    roleCompany2 := createTestRole(t, company2.ID, "Admin")

    // Try to create user in Company 1 with Company 2's role
    ctx1 := contextWithCompany(company1.ID)
    _, err := userService.Create(ctx1, CreateUserInput{
        Email:  "user@a.com",
        Name:   "User",
        RoleID: roleCompany2.ID, // Wrong company!
    })

    // Should fail validation
    assert.Error(t, err)
    var ve *apperrors.ValidationError
    assert.ErrorAs(t, err, &ve)
    assert.Contains(t, ve.Fields, "role_id")
}
```

---

## Complete Data Flow

### Request Lifecycle with Tenant Isolation

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    COMPLETE REQUEST DATA FLOW                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  1. CLIENT REQUEST                                                           │
│     POST /api/v1/users                                                       │
│     Authorization: Bearer eyJhbGc... (contains company_id: 123)             │
│     Body: {"email": "new@example.com", "name": "New User"}                  │
│                                                                              │
│                              ↓                                               │
│                                                                              │
│  2. AUTH MIDDLEWARE                                                          │
│     ┌─────────────────────────────────────────────────────┐                 │
│     │ 1. Extract token from Authorization header          │                 │
│     │ 2. Validate signature with JWT_SECRET               │                 │
│     │ 3. Check expiration                                 │                 │
│     │ 4. Extract claims:                                  │                 │
│     │    - user_id: 456                                   │                 │
│     │    - company_id: 123 ← CRITICAL                     │                 │
│     │    - permissions: ["users:create"]                  │                 │
│     │ 5. Store in gin.Context                             │                 │
│     └─────────────────────────────────────────────────────┘                 │
│                              ↓                                               │
│                                                                              │
│  3. TENANT MIDDLEWARE                                                        │
│     ┌─────────────────────────────────────────────────────┐                 │
│     │ 1. Get company_id from gin.Context                  │                 │
│     │ 2. Add to request's context.Context                 │                 │
│     │    (for services to access)                         │                 │
│     └─────────────────────────────────────────────────────┘                 │
│                              ↓                                               │
│                                                                              │
│  4. RBAC MIDDLEWARE                                                          │
│     ┌─────────────────────────────────────────────────────┐                 │
│     │ Check user has "users:create" permission            │                 │
│     │ (from JWT claims)                                   │                 │
│     └─────────────────────────────────────────────────────┘                 │
│                              ↓                                               │
│                                                                              │
│  5. HANDLER                                                                  │
│     ┌─────────────────────────────────────────────────────┐                 │
│     │ func (h *Handler) CreateUser(c *gin.Context) {      │                 │
│     │     ctx := c.Request.Context() // Has company_id    │                 │
│     │     user, err := h.service.Create(ctx, input)       │                 │
│     │ }                                                   │                 │
│     └─────────────────────────────────────────────────────┘                 │
│                              ↓                                               │
│                                                                              │
│  6. SERVICE                                                                  │
│     ┌─────────────────────────────────────────────────────┐                 │
│     │ func (s *Service) Create(ctx, input) (*User, error) │                 │
│     │ {                                                   │                 │
│     │     // Extract company_id from context              │                 │
│     │     companyID := middleware.CompanyIDFromContext(ctx)│                │
│     │                                                     │                 │
│     │     user := &User{                                  │                 │
│     │         CompanyID: companyID,  // FROM CONTEXT      │                 │
│     │         Email: input.Email,    // from request      │                 │
│     │     }                                               │                 │
│     │     s.db.Create(user)                               │                 │
│     │ }                                                   │                 │
│     └─────────────────────────────────────────────────────┘                 │
│                              ↓                                               │
│                                                                              │
│  7. DATABASE                                                                 │
│     ┌─────────────────────────────────────────────────────┐                 │
│     │ INSERT INTO users (company_id, email, name)         │                 │
│     │ VALUES (123, 'new@example.com', 'New User')         │                 │
│     │        ↑                                            │                 │
│     │        │                                            │                 │
│     │   company_id = 123 from JWT, NOT from request body  │                 │
│     └─────────────────────────────────────────────────────┘                 │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Next Steps

With multi-tenancy implemented, proceed to:

**[06-AUTHENTICATION-SYSTEM.md](./06-AUTHENTICATION-SYSTEM.md)** - Complete authentication implementation

This will cover:
1. User registration flow
2. Login endpoint
3. Token refresh mechanism
4. Password hashing
5. Session management
6. Logout and token invalidation
