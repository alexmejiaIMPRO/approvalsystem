# 06 - Authentication System

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Authentication Flow Overview](#authentication-flow-overview)
3. [Password Hashing](#password-hashing)
4. [Company Registration](#company-registration)
5. [User Login](#user-login)
6. [Token Refresh](#token-refresh)
7. [Logout and Token Invalidation](#logout-and-token-invalidation)
8. [Auth Service Implementation](#auth-service-implementation)
9. [Auth Handler Implementation](#auth-handler-implementation)
10. [Frontend Integration](#frontend-integration)
11. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
12. [Security Checklist](#security-checklist)
13. [Testing Authentication](#testing-authentication)

---

## Why This Matters (Senior Perspective)

### Authentication is Your First Line of Defense

Authentication isn't just about logging users in—it's about:

```
AUTHENTICATION RESPONSIBILITIES:
├── Identity verification (who is this user?)
├── Tenant identification (which company?)
├── Session management (how long valid?)
├── Security boundary (prevent unauthorized access)
└── Audit foundation (who did what?)
```

### JWT Strategy Rationale

We use JWT (JSON Web Tokens) with a **dual-token strategy**:

```
TOKEN STRATEGY:
├── Access Token (short-lived: 15 minutes)
│   ├── Contains full claims (user, company, permissions)
│   ├── Used for API authentication
│   ├── NOT stored server-side (stateless)
│   └── Short expiry limits damage if stolen
│
└── Refresh Token (long-lived: 7 days)
    ├── Minimal claims (just user ID)
    ├── Stored in database (can be revoked)
    ├── Used only to get new access tokens
    └── Rotated on each use (one-time use)
```

---

## Authentication Flow Overview

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API
    participant DB as Database

    Note over C,DB: Registration Flow
    C->>A: POST /auth/register (company + admin)
    A->>A: Validate input
    A->>A: Hash password
    A->>DB: Create company
    A->>DB: Create admin role
    A->>DB: Create admin user
    A->>A: Generate tokens
    A->>DB: Store refresh token
    A-->>C: {user, access_token, refresh_token}

    Note over C,DB: Login Flow
    C->>A: POST /auth/login (email, password)
    A->>DB: Find user by email + company
    A->>A: Verify password hash
    A->>A: Generate tokens
    A->>DB: Store refresh token
    A-->>C: {user, access_token, refresh_token}

    Note over C,DB: API Request Flow
    C->>A: GET /users (Authorization: Bearer access_token)
    A->>A: Validate token
    A->>A: Extract claims (user_id, company_id)
    A->>DB: Query with company_id filter
    A-->>C: {users: [...]}

    Note over C,DB: Token Refresh Flow
    C->>A: POST /auth/refresh (refresh_token)
    A->>DB: Find & validate refresh token
    A->>A: Generate new token pair
    A->>DB: Invalidate old, store new refresh token
    A-->>C: {access_token, refresh_token}

    Note over C,DB: Logout Flow
    C->>A: POST /auth/logout
    A->>DB: Revoke refresh token
    A-->>C: {message: "logged out"}
```

---

## Password Hashing

```go
// ============================================
// FILE: internal/utils/hash.go
// PURPOSE: Secure password hashing with bcrypt
// SECURITY: Never store plaintext passwords
// ============================================

package utils

import (
    "golang.org/x/crypto/bcrypt"
)

// ============================================
// SECTION: Password Hashing
// ALGORITHM: bcrypt (adaptive hash function)
// COST: 12 (2^12 iterations, ~250ms per hash)
// ============================================

// DefaultBcryptCost is the work factor for bcrypt
// TRADEOFF: Higher = more secure but slower
// RECOMMENDATION: 12 for production (adjust based on hardware)
const DefaultBcryptCost = 12

// HashPassword creates a bcrypt hash of the password
// PARAMETERS:
//   - password: Plaintext password from user
// RETURNS:
//   - string: Bcrypt hash to store in database
//   - error: Hashing errors
// SECURITY: Never log or expose the plaintext password
func HashPassword(password string) (string, error) {
    // bcrypt automatically generates and embeds salt
    // The hash includes: algorithm, cost, salt, and hash
    bytes, err := bcrypt.GenerateFromPassword(
        []byte(password),
        DefaultBcryptCost,
    )
    if err != nil {
        return "", err
    }
    return string(bytes), nil
}

// CheckPassword compares plaintext password with hash
// PARAMETERS:
//   - password: Plaintext password from login attempt
//   - hash: Bcrypt hash from database
// RETURNS:
//   - bool: true if password matches
// TIMING: Constant time comparison prevents timing attacks
func CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword(
        []byte(hash),
        []byte(password),
    )
    return err == nil
}

// ============================================
// SECTION: Password Validation
// PURPOSE: Enforce password requirements
// ============================================

// PasswordRequirements defines minimum password standards
type PasswordRequirements struct {
    MinLength      int
    RequireUpper   bool
    RequireLower   bool
    RequireNumber  bool
    RequireSpecial bool
}

// DefaultPasswordRequirements for production use
var DefaultPasswordRequirements = PasswordRequirements{
    MinLength:      8,
    RequireUpper:   true,
    RequireLower:   true,
    RequireNumber:  true,
    RequireSpecial: false, // Optional for better UX
}

// ValidatePassword checks if password meets requirements
// RETURNS: List of validation errors (empty if valid)
func ValidatePassword(password string, req PasswordRequirements) []string {
    var errors []string

    if len(password) < req.MinLength {
        errors = append(errors, fmt.Sprintf(
            "Password must be at least %d characters", req.MinLength))
    }

    if req.RequireUpper && !containsUpper(password) {
        errors = append(errors, "Password must contain uppercase letter")
    }

    if req.RequireLower && !containsLower(password) {
        errors = append(errors, "Password must contain lowercase letter")
    }

    if req.RequireNumber && !containsNumber(password) {
        errors = append(errors, "Password must contain a number")
    }

    if req.RequireSpecial && !containsSpecial(password) {
        errors = append(errors, "Password must contain special character")
    }

    return errors
}

// Helper functions for password validation
func containsUpper(s string) bool {
    for _, r := range s {
        if r >= 'A' && r <= 'Z' {
            return true
        }
    }
    return false
}

func containsLower(s string) bool {
    for _, r := range s {
        if r >= 'a' && r <= 'z' {
            return true
        }
    }
    return false
}

func containsNumber(s string) bool {
    for _, r := range s {
        if r >= '0' && r <= '9' {
            return true
        }
    }
    return false
}

func containsSpecial(s string) bool {
    special := "!@#$%^&*()_+-=[]{}|;':\",./<>?"
    for _, r := range s {
        if strings.ContainsRune(special, r) {
            return true
        }
    }
    return false
}
```

---

## Company Registration

```go
// ============================================
// FILE: internal/services/auth_service.go (partial)
// SECTION: Company Registration
// PURPOSE: Create new company with admin user
// ============================================

// RegisterInput holds company registration data
// VALIDATION: All fields required
type RegisterInput struct {
    // Company information
    CompanyName string `json:"company_name" binding:"required,min=2,max=100"`
    CompanySlug string `json:"company_slug" binding:"required,min=2,max=50,alphanum"`

    // Admin user information
    AdminEmail    string `json:"admin_email" binding:"required,email"`
    AdminPassword string `json:"admin_password" binding:"required,min=8"`
    AdminName     string `json:"admin_name" binding:"required,min=2,max=100"`
}

// RegisterResult contains registration output
type RegisterResult struct {
    User         *models.User
    AccessToken  string
    RefreshToken string
}

// Register creates a new company with admin user
// TRANSACTION: All operations in single transaction
// CREATES: Company, Admin Role, Admin User, Tokens
// RETURNS: User data and authentication tokens
func (s *AuthService) Register(ctx context.Context, input RegisterInput) (*RegisterResult, error) {
    // ============================================
    // STEP 1: Validate password requirements
    // ============================================
    if errors := utils.ValidatePassword(input.AdminPassword, utils.DefaultPasswordRequirements); len(errors) > 0 {
        ve := &apperrors.ValidationError{Fields: make(map[string]string)}
        ve.Fields["admin_password"] = strings.Join(errors, "; ")
        return nil, ve
    }

    // ============================================
    // STEP 2: Check company slug uniqueness
    // WHY: Slug used for URLs, must be globally unique
    // ============================================
    var existingCompany models.Company
    err := s.db.Where("slug = ?", input.CompanySlug).First(&existingCompany).Error
    if err == nil {
        return nil, apperrors.NewValidationError("company_slug", "Company slug already taken")
    }
    if !errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, apperrors.Wrap(err, "failed to check company slug")
    }

    // ============================================
    // STEP 3: Hash password
    // SECURITY: Never store plaintext
    // ============================================
    passwordHash, err := utils.HashPassword(input.AdminPassword)
    if err != nil {
        return nil, apperrors.Wrap(err, "failed to hash password")
    }

    // ============================================
    // STEP 4: Create all entities in transaction
    // WHY: All-or-nothing, maintain data consistency
    // ============================================
    var user *models.User
    var company *models.Company

    err = s.db.Transaction(func(tx *gorm.DB) error {
        // Create company
        company = &models.Company{
            Name: input.CompanyName,
            Slug: strings.ToLower(input.CompanySlug),
            Plan: "trial",
            Settings: datatypes.JSON([]byte(`{
                "timezone": "UTC",
                "date_format": "YYYY-MM-DD"
            }`)),
        }
        if err := tx.Create(company).Error; err != nil {
            return err
        }

        // Create default admin role with all permissions
        adminRole := &models.Role{
            CompanyID:    company.ID,
            Name:         "Administrator",
            Description:  "Full system access",
            Permissions:  datatypes.JSON([]byte(`["*"]`)), // All permissions
            IsSystemRole: true, // Cannot be deleted
        }
        if err := tx.Create(adminRole).Error; err != nil {
            return err
        }

        // Create employee role (default for new users)
        employeeRole := &models.Role{
            CompanyID:   company.ID,
            Name:        "Employee",
            Description: "Standard employee access",
            Permissions: datatypes.JSON([]byte(`[
                "requests:read",
                "requests:create",
                "workflows:read"
            ]`)),
        }
        if err := tx.Create(employeeRole).Error; err != nil {
            return err
        }

        // Create admin user
        now := time.Now()
        user = &models.User{
            CompanyID:       company.ID,
            RoleID:          adminRole.ID,
            Email:           strings.ToLower(input.AdminEmail),
            PasswordHash:    passwordHash,
            Name:            input.AdminName,
            Status:          "active",
            EmailVerifiedAt: &now, // Admin is pre-verified
        }
        if err := tx.Create(user).Error; err != nil {
            return err
        }

        return nil
    })

    if err != nil {
        return nil, apperrors.Wrap(err, "failed to create company")
    }

    // ============================================
    // STEP 5: Generate tokens
    // ============================================
    permissions := []string{"*"} // Admin has all permissions
    tokens, err := utils.GenerateTokenPair(
        user.ID,
        company.ID,
        user.RoleID,
        user.Email,
        permissions,
    )
    if err != nil {
        return nil, apperrors.Wrap(err, "failed to generate tokens")
    }

    // ============================================
    // STEP 6: Store refresh token
    // WHY: Enable token refresh and revocation
    // ============================================
    if err := s.storeRefreshToken(user.ID, tokens.RefreshToken); err != nil {
        return nil, apperrors.Wrap(err, "failed to store refresh token")
    }

    // Load role for response
    s.db.Preload("Role").First(user, user.ID)

    return &RegisterResult{
        User:         user,
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
    }, nil
}
```

---

## User Login

```go
// ============================================
// FILE: internal/services/auth_service.go (partial)
// SECTION: User Login
// PURPOSE: Authenticate user and issue tokens
// ============================================

// LoginInput holds login credentials
type LoginInput struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

// LoginResult contains login output
type LoginResult struct {
    User         *models.User
    AccessToken  string
    RefreshToken string
}

// Login authenticates a user and returns tokens
// FLOW:
//   1. Find user by email
//   2. Verify password
//   3. Check user status
//   4. Generate tokens
//   5. Store refresh token
// SECURITY: Same error message for user not found and wrong password
func (s *AuthService) Login(ctx context.Context, input LoginInput) (*LoginResult, error) {
    // ============================================
    // STEP 1: Find user by email
    // NOTE: Email is unique per company, but we find globally
    // TODO: If you want company-specific login, add company slug
    // ============================================
    var user models.User
    err := s.db.
        Preload("Role").
        Preload("Company").
        Where("email = ?", strings.ToLower(input.Email)).
        First(&user).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            // SECURITY: Generic message prevents user enumeration
            return nil, apperrors.ErrUnauthorized
        }
        return nil, apperrors.Wrap(err, "failed to find user")
    }

    // ============================================
    // STEP 2: Verify password
    // SECURITY: Constant-time comparison
    // ============================================
    if !utils.CheckPassword(input.Password, user.PasswordHash) {
        // SECURITY: Same error as user not found
        return nil, apperrors.ErrUnauthorized
    }

    // ============================================
    // STEP 3: Check user status
    // BLOCKED: Inactive users cannot login
    // ============================================
    if user.Status != "active" {
        return nil, apperrors.NewValidationError("email", "Account is not active")
    }

    // ============================================
    // STEP 4: Get user permissions from role
    // ============================================
    var permissions []string
    if err := user.Role.Permissions.Unmarshal(&permissions); err != nil {
        permissions = []string{}
    }

    // ============================================
    // STEP 5: Generate tokens
    // ============================================
    tokens, err := utils.GenerateTokenPair(
        user.ID,
        user.CompanyID,
        user.RoleID,
        user.Email,
        permissions,
    )
    if err != nil {
        return nil, apperrors.Wrap(err, "failed to generate tokens")
    }

    // ============================================
    // STEP 6: Store refresh token
    // ============================================
    if err := s.storeRefreshToken(user.ID, tokens.RefreshToken); err != nil {
        return nil, apperrors.Wrap(err, "failed to store refresh token")
    }

    // ============================================
    // STEP 7: Update last login time
    // ============================================
    now := time.Now()
    s.db.Model(&user).Update("last_login_at", now)

    return &LoginResult{
        User:         &user,
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
    }, nil
}

// storeRefreshToken saves a refresh token to database
// WHY: Enables revocation and one-time use
func (s *AuthService) storeRefreshToken(userID uint, token string) error {
    // Hash the token for storage
    // SECURITY: Don't store plaintext tokens
    tokenHash := utils.HashToken(token)

    // Generate family ID for rotation tracking
    familyID := uuid.New().String()

    refreshToken := &models.RefreshToken{
        UserID:    userID,
        TokenHash: tokenHash,
        FamilyID:  familyID,
        ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshExpiry),
    }

    return s.db.Create(refreshToken).Error
}
```

---

## Token Refresh

```go
// ============================================
// FILE: internal/services/auth_service.go (partial)
// SECTION: Token Refresh
// PURPOSE: Issue new access token using refresh token
// ============================================

// RefreshInput holds refresh request data
type RefreshInput struct {
    RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshResult contains new tokens
type RefreshResult struct {
    AccessToken  string
    RefreshToken string
}

// Refresh validates refresh token and issues new token pair
// SECURITY FEATURES:
//   - One-time use (token rotated)
//   - Token family tracking (detect reuse attacks)
//   - Expiration check
//   - Revocation check
func (s *AuthService) Refresh(ctx context.Context, input RefreshInput) (*RefreshResult, error) {
    // ============================================
    // STEP 1: Parse the refresh token
    // WHY: Extract user ID to find token in database
    // ============================================
    claims, err := utils.ValidateRefreshToken(input.RefreshToken)
    if err != nil {
        return nil, apperrors.ErrUnauthorized
    }

    userID, _ := strconv.ParseUint(claims.Subject, 10, 64)

    // ============================================
    // STEP 2: Find token in database
    // ============================================
    tokenHash := utils.HashToken(input.RefreshToken)

    var storedToken models.RefreshToken
    err = s.db.Where("token_hash = ?", tokenHash).First(&storedToken).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            // Token not found - might be reuse attack or already rotated
            // SECURITY: Revoke all tokens for this user's family
            s.revokeTokenFamily(storedToken.FamilyID)
            return nil, apperrors.ErrUnauthorized
        }
        return nil, apperrors.Wrap(err, "failed to find refresh token")
    }

    // ============================================
    // STEP 3: Validate token state
    // ============================================
    // Check if revoked
    if storedToken.RevokedAt != nil {
        // SECURITY: Token reuse detected - revoke entire family
        s.revokeTokenFamily(storedToken.FamilyID)
        return nil, apperrors.ErrUnauthorized
    }

    // Check if expired
    if time.Now().After(storedToken.ExpiresAt) {
        return nil, apperrors.ErrUnauthorized
    }

    // ============================================
    // STEP 4: Get user with role
    // ============================================
    var user models.User
    err = s.db.Preload("Role").First(&user, uint(userID)).Error
    if err != nil {
        return nil, apperrors.ErrUnauthorized
    }

    // Check user is still active
    if user.Status != "active" {
        return nil, apperrors.ErrUnauthorized
    }

    // ============================================
    // STEP 5: Generate new token pair
    // ============================================
    var permissions []string
    user.Role.Permissions.Unmarshal(&permissions)

    tokens, err := utils.GenerateTokenPair(
        user.ID,
        user.CompanyID,
        user.RoleID,
        user.Email,
        permissions,
    )
    if err != nil {
        return nil, apperrors.Wrap(err, "failed to generate tokens")
    }

    // ============================================
    // STEP 6: Rotate refresh token
    // SECURITY: Old token marked as used, new token issued
    // ============================================
    err = s.db.Transaction(func(tx *gorm.DB) error {
        // Mark old token as revoked
        now := time.Now()
        if err := tx.Model(&storedToken).Update("revoked_at", now).Error; err != nil {
            return err
        }

        // Create new token with same family
        newToken := &models.RefreshToken{
            UserID:    user.ID,
            TokenHash: utils.HashToken(tokens.RefreshToken),
            FamilyID:  storedToken.FamilyID, // Same family
            ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshExpiry),
        }
        return tx.Create(newToken).Error
    })

    if err != nil {
        return nil, apperrors.Wrap(err, "failed to rotate refresh token")
    }

    return &RefreshResult{
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
    }, nil
}

// revokeTokenFamily revokes all tokens in a family
// WHEN: Token reuse detected (potential attack)
// WHY: If attacker has old token, revoke all tokens
func (s *AuthService) revokeTokenFamily(familyID string) {
    now := time.Now()
    s.db.Model(&models.RefreshToken{}).
        Where("family_id = ? AND revoked_at IS NULL", familyID).
        Update("revoked_at", now)
}
```

---

## Logout and Token Invalidation

```go
// ============================================
// FILE: internal/services/auth_service.go (partial)
// SECTION: Logout
// PURPOSE: Revoke user's refresh token
// ============================================

// Logout revokes the user's current refresh token
// PARAMETERS:
//   - ctx: Context with user information
// EFFECT: Refresh token cannot be used anymore
// NOTE: Access token remains valid until expiry
func (s *AuthService) Logout(ctx context.Context) error {
    userID := middleware.UserIDFromContext(ctx)
    if userID == 0 {
        return apperrors.ErrUnauthorized
    }

    // Revoke all refresh tokens for this user
    // ALTERNATIVE: Could revoke only current session
    now := time.Now()
    err := s.db.Model(&models.RefreshToken{}).
        Where("user_id = ? AND revoked_at IS NULL", userID).
        Update("revoked_at", now).Error

    if err != nil {
        return apperrors.Wrap(err, "failed to revoke tokens")
    }

    return nil
}

// LogoutAll revokes all sessions for a user
// WHEN: Password change, security concern
// EFFECT: All refresh tokens invalidated
func (s *AuthService) LogoutAll(ctx context.Context, userID uint) error {
    now := time.Now()
    return s.db.Model(&models.RefreshToken{}).
        Where("user_id = ? AND revoked_at IS NULL", userID).
        Update("revoked_at", now).Error
}
```

---

## Auth Service Implementation

### Complete Auth Service

```go
// ============================================
// FILE: internal/services/auth_service.go
// PURPOSE: Complete authentication service
// ============================================

package services

import (
    "context"
    "errors"
    "strings"
    "time"

    "github.com/google/uuid"
    "gorm.io/datatypes"
    "gorm.io/gorm"

    "github.com/yourcompany/approval-system/internal/config"
    "github.com/yourcompany/approval-system/internal/middleware"
    "github.com/yourcompany/approval-system/internal/models"
    "github.com/yourcompany/approval-system/internal/utils"
    apperrors "github.com/yourcompany/approval-system/pkg/errors"
)

// AuthService handles authentication operations
type AuthService struct {
    db  *gorm.DB
    cfg *config.Config
}

// NewAuthService creates a new AuthService
func NewAuthService(db *gorm.DB, cfg *config.Config) *AuthService {
    return &AuthService{
        db:  db,
        cfg: cfg,
    }
}

// [Register, Login, Refresh, Logout methods as shown above]

// ============================================
// SECTION: Get Current User
// PURPOSE: Return authenticated user's data
// ============================================

// Me returns the current authenticated user
// USAGE: For /auth/me endpoint
func (s *AuthService) Me(ctx context.Context) (*models.User, error) {
    userID := middleware.UserIDFromContext(ctx)
    if userID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    var user models.User
    err := s.db.
        Preload("Role").
        Preload("Department").
        Preload("Company").
        First(&user, userID).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, apperrors.ErrNotFound
        }
        return nil, apperrors.Wrap(err, "failed to get user")
    }

    return &user, nil
}

// ============================================
// SECTION: Password Change
// PURPOSE: Allow user to change their password
// ============================================

// ChangePasswordInput holds password change data
type ChangePasswordInput struct {
    CurrentPassword string `json:"current_password" binding:"required"`
    NewPassword     string `json:"new_password" binding:"required,min=8"`
}

// ChangePassword changes user's password
// SECURITY: Requires current password verification
// EFFECT: All refresh tokens are revoked
func (s *AuthService) ChangePassword(ctx context.Context, input ChangePasswordInput) error {
    userID := middleware.UserIDFromContext(ctx)
    if userID == 0 {
        return apperrors.ErrUnauthorized
    }

    // Get user
    var user models.User
    if err := s.db.First(&user, userID).Error; err != nil {
        return apperrors.ErrNotFound
    }

    // Verify current password
    if !utils.CheckPassword(input.CurrentPassword, user.PasswordHash) {
        return apperrors.NewValidationError("current_password", "Current password is incorrect")
    }

    // Validate new password
    if errors := utils.ValidatePassword(input.NewPassword, utils.DefaultPasswordRequirements); len(errors) > 0 {
        ve := &apperrors.ValidationError{Fields: make(map[string]string)}
        ve.Fields["new_password"] = strings.Join(errors, "; ")
        return ve
    }

    // Hash new password
    passwordHash, err := utils.HashPassword(input.NewPassword)
    if err != nil {
        return apperrors.Wrap(err, "failed to hash password")
    }

    // Update password and revoke all tokens
    err = s.db.Transaction(func(tx *gorm.DB) error {
        // Update password
        if err := tx.Model(&user).Update("password_hash", passwordHash).Error; err != nil {
            return err
        }

        // Revoke all refresh tokens (force re-login on all devices)
        now := time.Now()
        return tx.Model(&models.RefreshToken{}).
            Where("user_id = ? AND revoked_at IS NULL", userID).
            Update("revoked_at", now).Error
    })

    return err
}
```

---

## Auth Handler Implementation

```go
// ============================================
// FILE: internal/handlers/auth_handler.go
// PURPOSE: HTTP handlers for authentication endpoints
// ============================================

package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/yourcompany/approval-system/internal/services"
)

// AuthHandler handles authentication HTTP requests
type AuthHandler struct {
    authService *services.AuthService
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
    return &AuthHandler{authService: authService}
}

// ============================================
// SECTION: Register Handler
// ENDPOINT: POST /api/v1/auth/register
// AUTH: None (public)
// ============================================

// Register handles company registration
// REQUEST: RegisterInput (company_name, company_slug, admin_*)
// RESPONSE: User data + tokens
func (h *AuthHandler) Register(c *gin.Context) {
    var input services.RegisterInput
    if err := c.ShouldBindJSON(&input); err != nil {
        HandleBindingError(c, err)
        return
    }

    result, err := h.authService.Register(c.Request.Context(), input)
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "data": gin.H{
            "user":          result.User,
            "access_token":  result.AccessToken,
            "refresh_token": result.RefreshToken,
        },
        "message": "Company registered successfully",
    })
}

// ============================================
// SECTION: Login Handler
// ENDPOINT: POST /api/v1/auth/login
// AUTH: None (public)
// ============================================

// Login handles user authentication
// REQUEST: LoginInput (email, password)
// RESPONSE: User data + tokens
func (h *AuthHandler) Login(c *gin.Context) {
    var input services.LoginInput
    if err := c.ShouldBindJSON(&input); err != nil {
        HandleBindingError(c, err)
        return
    }

    result, err := h.authService.Login(c.Request.Context(), input)
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data": gin.H{
            "user":          result.User,
            "access_token":  result.AccessToken,
            "refresh_token": result.RefreshToken,
        },
    })
}

// ============================================
// SECTION: Refresh Handler
// ENDPOINT: POST /api/v1/auth/refresh
// AUTH: None (uses refresh token)
// ============================================

// RefreshToken handles token refresh
// REQUEST: RefreshInput (refresh_token)
// RESPONSE: New access_token + refresh_token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
    var input services.RefreshInput
    if err := c.ShouldBindJSON(&input); err != nil {
        HandleBindingError(c, err)
        return
    }

    result, err := h.authService.Refresh(c.Request.Context(), input)
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data": gin.H{
            "access_token":  result.AccessToken,
            "refresh_token": result.RefreshToken,
        },
    })
}

// ============================================
// SECTION: Logout Handler
// ENDPOINT: POST /api/v1/auth/logout
// AUTH: Required
// ============================================

// Logout handles user logout
// EFFECT: Revokes refresh token
func (h *AuthHandler) Logout(c *gin.Context) {
    err := h.authService.Logout(c.Request.Context())
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Logged out successfully",
    })
}

// ============================================
// SECTION: Me Handler
// ENDPOINT: GET /api/v1/auth/me
// AUTH: Required
// ============================================

// Me returns current authenticated user
func (h *AuthHandler) Me(c *gin.Context) {
    user, err := h.authService.Me(c.Request.Context())
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data": user,
    })
}

// ============================================
// SECTION: Change Password Handler
// ENDPOINT: POST /api/v1/auth/change-password
// AUTH: Required
// ============================================

// ChangePassword handles password change
func (h *AuthHandler) ChangePassword(c *gin.Context) {
    var input services.ChangePasswordInput
    if err := c.ShouldBindJSON(&input); err != nil {
        HandleBindingError(c, err)
        return
    }

    err := h.authService.ChangePassword(c.Request.Context(), input)
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Password changed successfully. Please login again.",
    })
}
```

---

## Frontend Integration

### Login Page

```typescript
// ============================================
// FILE: src/app/(auth)/login/page.tsx
// PURPOSE: Login page component
// ============================================

'use client'

import { useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import { useAuth } from '@/context/auth-context'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Loader2 } from 'lucide-react'

export default function LoginPage() {
  // Form state
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  // UI state
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Hooks
  const { login } = useAuth()
  const router = useRouter()

  // Handle form submission
  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    setIsLoading(true)

    try {
      await login(email, password)
      // login() navigates to dashboard on success
    } catch (err: any) {
      setError(err.message || 'Login failed. Please check your credentials.')
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <Card>
      <CardHeader className="space-y-1">
        <CardTitle className="text-2xl">Sign in</CardTitle>
        <CardDescription>
          Enter your email and password to access your account
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit} className="space-y-4">
          {/* Error alert */}
          {error && (
            <Alert variant="destructive">
              <AlertDescription>{error}</AlertDescription>
            </Alert>
          )}

          {/* Email field */}
          <div className="space-y-2">
            <Label htmlFor="email">Email</Label>
            <Input
              id="email"
              type="email"
              placeholder="name@company.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              disabled={isLoading}
            />
          </div>

          {/* Password field */}
          <div className="space-y-2">
            <Label htmlFor="password">Password</Label>
            <Input
              id="password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              disabled={isLoading}
            />
          </div>

          {/* Submit button */}
          <Button type="submit" className="w-full" disabled={isLoading}>
            {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            Sign in
          </Button>

          {/* Register link */}
          <p className="text-center text-sm text-muted-foreground">
            Don't have an account?{' '}
            <Link href="/register" className="text-primary hover:underline">
              Register your company
            </Link>
          </p>
        </form>
      </CardContent>
    </Card>
  )
}
```

---

## Common Mid-Level Mistakes

### Mistake 1: Storing Plaintext Passwords

```go
// ============================================
// WRONG: Storing password directly
// ============================================
user := User{
    Email:    input.Email,
    Password: input.Password,  // NEVER DO THIS
}
db.Create(&user)

// ============================================
// CORRECT: Always hash passwords
// ============================================
hash, err := utils.HashPassword(input.Password)
if err != nil {
    return err
}
user := User{
    Email:        input.Email,
    PasswordHash: hash,
}
db.Create(&user)
```

### Mistake 2: Exposing Password Hash in Response

```go
// ============================================
// WRONG: Including password hash in JSON response
// ============================================
type User struct {
    Email        string `json:"email"`
    PasswordHash string `json:"password_hash"` // EXPOSED!
}

// ============================================
// CORRECT: Exclude password from JSON
// ============================================
type User struct {
    Email        string `json:"email"`
    PasswordHash string `json:"-"` // Never serialized
}
```

### Mistake 3: Different Errors for User Not Found vs Wrong Password

```go
// ============================================
// WRONG: Reveals whether user exists
// ============================================
user, err := findUser(email)
if err != nil {
    return errors.New("user not found") // Reveals user doesn't exist
}
if !checkPassword(password, user.PasswordHash) {
    return errors.New("wrong password") // Reveals user exists
}

// ============================================
// CORRECT: Same error for both cases
// ============================================
user, err := findUser(email)
if err != nil {
    return ErrUnauthorized // Generic error
}
if !checkPassword(password, user.PasswordHash) {
    return ErrUnauthorized // Same generic error
}
```

---

## Security Checklist

```markdown
AUTHENTICATION SECURITY CHECKLIST:

[ ] Password Requirements
    [ ] Minimum 8 characters
    [ ] Uppercase + lowercase
    [ ] Numbers required
    [ ] Stored with bcrypt (cost >= 12)

[ ] Token Security
    [ ] Access token short-lived (15 min)
    [ ] Refresh token in database
    [ ] Token rotation on refresh
    [ ] Family tracking for reuse detection

[ ] Error Messages
    [ ] Generic auth error (no user enumeration)
    [ ] No stack traces to client
    [ ] Proper HTTP status codes

[ ] Rate Limiting
    [ ] Login attempts limited
    [ ] Registration limited
    [ ] Refresh requests limited

[ ] HTTPS
    [ ] All auth endpoints over HTTPS
    [ ] Secure cookie flags (if using cookies)
```

---

## Testing Authentication

### curl Examples

```bash
# Register a new company
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "company_name": "Test Company",
    "company_slug": "testcompany",
    "admin_email": "admin@test.com",
    "admin_password": "SecurePass123",
    "admin_name": "Admin User"
  }'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@test.com",
    "password": "SecurePass123"
  }'

# Get current user (requires access token)
curl http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Refresh tokens
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "YOUR_REFRESH_TOKEN"
  }'

# Logout
curl -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

---

## Next Steps

With authentication complete, proceed to:

**[07-RBAC-PERMISSIONS.md](./07-RBAC-PERMISSIONS.md)** - Role-Based Access Control implementation

This will cover:
1. Permission system design
2. RBAC middleware
3. Role management
4. Frontend permission checks
5. Testing permissions
