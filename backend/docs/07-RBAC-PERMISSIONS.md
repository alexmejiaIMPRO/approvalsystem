# 07 - RBAC Permissions System

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Permission System Design](#permission-system-design)
3. [Permission String Format](#permission-string-format)
4. [RBAC Middleware Implementation](#rbac-middleware-implementation)
5. [Role Management](#role-management)
6. [Frontend Permission Checks](#frontend-permission-checks)
7. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
8. [Testing Permissions](#testing-permissions)

---

## Why This Matters (Senior Perspective)

### RBAC vs Other Authorization Models

```
AUTHORIZATION MODELS COMPARISON:
├── ACL (Access Control Lists)
│   └── Per-resource permissions (complex, hard to manage)
├── ABAC (Attribute-Based Access Control)
│   └── Policy-based on attributes (powerful but complex)
├── RBAC (Role-Based Access Control) ← OUR CHOICE
│   └── Role-based permissions (simple, scalable, auditable)
└── ReBAC (Relationship-Based Access Control)
    └── Based on resource relationships (for social features)

WHY RBAC FOR THIS PROJECT:
├── Fits organizational structure (roles match job functions)
├── Easy to understand (admin, manager, employee)
├── Auditable (who has access to what)
├── Scalable (add users without managing individual permissions)
└── Industry standard for enterprise applications
```

---

## Permission System Design

### Permission Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         PERMISSION ARCHITECTURE                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  USER ─────► ROLE ─────► PERMISSIONS                                        │
│                                                                              │
│  ┌─────────┐    ┌──────────────┐    ┌────────────────────────────────┐     │
│  │  Alice  │───►│  HR Manager  │───►│ users:read                     │     │
│  └─────────┘    └──────────────┘    │ users:create                   │     │
│                                      │ users:update                   │     │
│  ┌─────────┐    ┌──────────────┐    │ requests:read                  │     │
│  │   Bob   │───►│   Employee   │───►│ requests:approve               │     │
│  └─────────┘    └──────────────┘    └────────────────────────────────┘     │
│                        │                                                    │
│                        ▼            ┌────────────────────────────────┐     │
│                  ┌──────────────┐   │ requests:read                  │     │
│                  │   Employee   │──►│ requests:create                │     │
│                  └──────────────┘   │ workflows:read                 │     │
│                                     └────────────────────────────────┘     │
│                                                                              │
│  SPECIAL: Wildcard permission "*" grants all permissions                    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Permission String Format

### Format Definition

```go
// ============================================
// PERMISSION STRING FORMAT
// ============================================

// Format: "resource:action"
// Examples:
//   - users:read       → Can view users
//   - users:create     → Can create users
//   - users:update     → Can update users
//   - users:delete     → Can delete users
//   - requests:read    → Can view requests
//   - requests:create  → Can submit requests
//   - requests:approve → Can approve/reject requests
//   - workflows:read   → Can view workflows
//   - workflows:create → Can create workflows
//   - *                → Super admin (all permissions)

// ============================================
// FILE: internal/models/permissions.go
// PURPOSE: Define all available permissions
// ============================================

package models

// Permission constants
const (
    // Wildcard (super admin)
    PermissionAll = "*"

    // User management
    PermissionUsersRead   = "users:read"
    PermissionUsersCreate = "users:create"
    PermissionUsersUpdate = "users:update"
    PermissionUsersDelete = "users:delete"

    // Role management
    PermissionRolesRead   = "roles:read"
    PermissionRolesCreate = "roles:create"
    PermissionRolesUpdate = "roles:update"
    PermissionRolesDelete = "roles:delete"

    // Department management
    PermissionDepartmentsRead   = "departments:read"
    PermissionDepartmentsCreate = "departments:create"
    PermissionDepartmentsUpdate = "departments:update"
    PermissionDepartmentsDelete = "departments:delete"

    // Workflow management
    PermissionWorkflowsRead   = "workflows:read"
    PermissionWorkflowsCreate = "workflows:create"
    PermissionWorkflowsUpdate = "workflows:update"
    PermissionWorkflowsDelete = "workflows:delete"

    // Form template management
    PermissionFormsRead   = "forms:read"
    PermissionFormsCreate = "forms:create"
    PermissionFormsUpdate = "forms:update"
    PermissionFormsDelete = "forms:delete"

    // Request management
    PermissionRequestsRead    = "requests:read"
    PermissionRequestsCreate  = "requests:create"
    PermissionRequestsApprove = "requests:approve"
    PermissionRequestsDelete  = "requests:delete"

    // Reports
    PermissionReportsRead = "reports:read"

    // Audit logs
    PermissionAuditRead = "audit:read"

    // Settings
    PermissionSettingsRead   = "settings:read"
    PermissionSettingsUpdate = "settings:update"
)

// AllPermissions lists all valid permissions for validation
var AllPermissions = []string{
    PermissionAll,
    PermissionUsersRead, PermissionUsersCreate, PermissionUsersUpdate, PermissionUsersDelete,
    PermissionRolesRead, PermissionRolesCreate, PermissionRolesUpdate, PermissionRolesDelete,
    PermissionDepartmentsRead, PermissionDepartmentsCreate, PermissionDepartmentsUpdate, PermissionDepartmentsDelete,
    PermissionWorkflowsRead, PermissionWorkflowsCreate, PermissionWorkflowsUpdate, PermissionWorkflowsDelete,
    PermissionFormsRead, PermissionFormsCreate, PermissionFormsUpdate, PermissionFormsDelete,
    PermissionRequestsRead, PermissionRequestsCreate, PermissionRequestsApprove, PermissionRequestsDelete,
    PermissionReportsRead,
    PermissionAuditRead,
    PermissionSettingsRead, PermissionSettingsUpdate,
}

// IsValidPermission checks if a permission string is valid
func IsValidPermission(permission string) bool {
    for _, p := range AllPermissions {
        if p == permission {
            return true
        }
    }
    return false
}
```

---

## RBAC Middleware Implementation

```go
// ============================================
// FILE: internal/middleware/rbac.go
// PURPOSE: Permission checking middleware
// ============================================

package middleware

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

// ============================================
// SECTION: Permission Check Middleware
// PURPOSE: Verify user has required permission before handler
// ============================================

// RequirePermission creates middleware that checks for a specific permission
// PARAMETERS:
//   - permission: Permission string to check (e.g., "users:create")
// RETURNS: Gin middleware function
// RESPONSE ON FAILURE: 403 Forbidden
// USAGE: router.POST("/users", middleware.RequirePermission("users:create"), handler.Create)
func RequirePermission(permission string) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get permissions from context (set by Auth middleware)
        permissions := GetPermissions(c)

        // Check if user has permission
        if !hasPermission(permissions, permission) {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
                "error": "You don't have permission to perform this action",
                "code":  "FORBIDDEN",
                "required_permission": permission,
            })
            return
        }

        c.Next()
    }
}

// RequireAnyPermission creates middleware that checks for any of the permissions
// USAGE: When multiple permissions can grant access
func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userPermissions := GetPermissions(c)

        for _, required := range permissions {
            if hasPermission(userPermissions, required) {
                c.Next()
                return
            }
        }

        c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
            "error": "You don't have permission to perform this action",
            "code":  "FORBIDDEN",
        })
    }
}

// RequireAllPermissions creates middleware that checks for all permissions
// USAGE: When multiple permissions are ALL required
func RequireAllPermissions(permissions ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userPermissions := GetPermissions(c)

        for _, required := range permissions {
            if !hasPermission(userPermissions, required) {
                c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
                    "error": "You don't have permission to perform this action",
                    "code":  "FORBIDDEN",
                })
                return
            }
        }

        c.Next()
    }
}

// hasPermission checks if user has a specific permission
// HANDLES: Wildcard "*" permission for super admins
func hasPermission(userPermissions []string, required string) bool {
    for _, p := range userPermissions {
        // Wildcard grants all permissions
        if p == "*" {
            return true
        }
        // Direct match
        if p == required {
            return true
        }
    }
    return false
}

// ============================================
// SECTION: Helper Functions for Handlers
// PURPOSE: Check permissions within handlers
// ============================================

// HasPermission checks if current user has permission
// USAGE: In handlers when permission check is conditional
func HasPermission(c *gin.Context, permission string) bool {
    return hasPermission(GetPermissions(c), permission)
}

// HasAnyPermission checks if user has any of the permissions
func HasAnyPermission(c *gin.Context, permissions ...string) bool {
    userPerms := GetPermissions(c)
    for _, p := range permissions {
        if hasPermission(userPerms, p) {
            return true
        }
    }
    return false
}
```

---

## Role Management

### Role Service

```go
// ============================================
// FILE: internal/services/role_service.go
// PURPOSE: Role CRUD operations
// ============================================

package services

import (
    "context"
    "errors"

    "gorm.io/datatypes"
    "gorm.io/gorm"

    "github.com/yourcompany/approval-system/internal/database"
    "github.com/yourcompany/approval-system/internal/middleware"
    "github.com/yourcompany/approval-system/internal/models"
    apperrors "github.com/yourcompany/approval-system/pkg/errors"
)

type RoleService struct {
    db *gorm.DB
}

func NewRoleService(db *gorm.DB) *RoleService {
    return &RoleService{db: db}
}

// List returns all roles for the current tenant
func (s *RoleService) List(ctx context.Context) ([]models.Role, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    var roles []models.Role
    err := s.db.
        Scopes(database.ForCompany(companyID)).
        Order("name ASC").
        Find(&roles).Error

    return roles, err
}

// GetByID returns a single role
func (s *RoleService) GetByID(ctx context.Context, id uint) (*models.Role, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    var role models.Role
    err := s.db.
        Scopes(database.ByIDAndCompany(id, companyID)).
        First(&role).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, apperrors.ErrNotFound
    }

    return &role, err
}

// CreateRoleInput holds data for creating a role
type CreateRoleInput struct {
    Name        string   `json:"name" binding:"required,min=2,max=100"`
    Description string   `json:"description"`
    Permissions []string `json:"permissions" binding:"required,min=1"`
}

// Create creates a new role
func (s *RoleService) Create(ctx context.Context, input CreateRoleInput) (*models.Role, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    // Validate permissions
    for _, p := range input.Permissions {
        if !models.IsValidPermission(p) {
            return nil, apperrors.NewValidationError("permissions", "Invalid permission: "+p)
        }
    }

    // Check name uniqueness
    var count int64
    s.db.Model(&models.Role{}).
        Scopes(database.ForCompany(companyID)).
        Where("name = ?", input.Name).
        Count(&count)

    if count > 0 {
        return nil, apperrors.NewValidationError("name", "Role name already exists")
    }

    // Convert permissions to JSON
    permissionsJSON, _ := json.Marshal(input.Permissions)

    role := &models.Role{
        CompanyID:   companyID,
        Name:        input.Name,
        Description: input.Description,
        Permissions: datatypes.JSON(permissionsJSON),
    }

    if err := s.db.Create(role).Error; err != nil {
        return nil, apperrors.Wrap(err, "failed to create role")
    }

    return role, nil
}

// UpdateRoleInput holds data for updating a role
type UpdateRoleInput struct {
    Name        *string  `json:"name,omitempty"`
    Description *string  `json:"description,omitempty"`
    Permissions []string `json:"permissions,omitempty"`
}

// Update updates an existing role
func (s *RoleService) Update(ctx context.Context, id uint, input UpdateRoleInput) (*models.Role, error) {
    role, err := s.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // Prevent updating system roles
    if role.IsSystemRole {
        return nil, apperrors.NewValidationError("role", "Cannot modify system role")
    }

    // Build updates
    updates := make(map[string]interface{})

    if input.Name != nil {
        // Check uniqueness
        companyID := middleware.CompanyIDFromContext(ctx)
        var count int64
        s.db.Model(&models.Role{}).
            Scopes(database.ForCompany(companyID)).
            Where("name = ? AND id != ?", *input.Name, id).
            Count(&count)
        if count > 0 {
            return nil, apperrors.NewValidationError("name", "Role name already exists")
        }
        updates["name"] = *input.Name
    }

    if input.Description != nil {
        updates["description"] = *input.Description
    }

    if len(input.Permissions) > 0 {
        // Validate permissions
        for _, p := range input.Permissions {
            if !models.IsValidPermission(p) {
                return nil, apperrors.NewValidationError("permissions", "Invalid permission: "+p)
            }
        }
        permissionsJSON, _ := json.Marshal(input.Permissions)
        updates["permissions"] = datatypes.JSON(permissionsJSON)
    }

    if len(updates) > 0 {
        if err := s.db.Model(role).Updates(updates).Error; err != nil {
            return nil, apperrors.Wrap(err, "failed to update role")
        }
    }

    return s.GetByID(ctx, id)
}

// Delete soft-deletes a role
func (s *RoleService) Delete(ctx context.Context, id uint) error {
    role, err := s.GetByID(ctx, id)
    if err != nil {
        return err
    }

    // Prevent deleting system roles
    if role.IsSystemRole {
        return apperrors.NewValidationError("role", "Cannot delete system role")
    }

    // Check if role is in use
    var userCount int64
    s.db.Model(&models.User{}).Where("role_id = ?", id).Count(&userCount)
    if userCount > 0 {
        return apperrors.NewValidationError("role", "Cannot delete role with assigned users")
    }

    return s.db.Delete(role).Error
}
```

---

## Frontend Permission Checks

### Permission Hook

```typescript
// ============================================
// FILE: src/hooks/use-permissions.ts
// PURPOSE: Permission checking hook for frontend
// ============================================

import { useAuth } from '@/context/auth-context'

// Hook for permission checking
export function usePermissions() {
  const { user, hasPermission, hasAnyPermission, hasAllPermissions } = useAuth()

  return {
    // Current user's permissions
    permissions: user?.role?.permissions ?? [],

    // Check single permission
    can: hasPermission,

    // Check any of multiple permissions
    canAny: hasAnyPermission,

    // Check all permissions
    canAll: hasAllPermissions,

    // Convenience methods for common checks
    canManageUsers: () => hasAnyPermission(['users:read', 'users:create']),
    canManageRoles: () => hasAnyPermission(['roles:read', 'roles:create']),
    canManageWorkflows: () => hasAnyPermission(['workflows:read', 'workflows:create']),
    canApproveRequests: () => hasPermission('requests:approve'),
    isAdmin: () => hasPermission('*'),
  }
}
```

### Permission Gate Component

```typescript
// ============================================
// FILE: src/components/shared/permission-gate.tsx
// PURPOSE: Conditionally render based on permissions
// ============================================

'use client'

import { ReactNode } from 'react'
import { usePermissions } from '@/hooks/use-permissions'

interface PermissionGateProps {
  // Required permission(s)
  permission?: string
  permissions?: string[]
  requireAll?: boolean

  // What to render
  children: ReactNode
  fallback?: ReactNode
}

export function PermissionGate({
  permission,
  permissions,
  requireAll = false,
  children,
  fallback = null,
}: PermissionGateProps) {
  const { can, canAny, canAll } = usePermissions()

  // Check permissions
  let hasAccess = false

  if (permission) {
    hasAccess = can(permission)
  } else if (permissions && permissions.length > 0) {
    hasAccess = requireAll ? canAll(permissions) : canAny(permissions)
  } else {
    hasAccess = true // No permission specified = allow
  }

  if (!hasAccess) {
    return <>{fallback}</>
  }

  return <>{children}</>
}

// Usage example:
// <PermissionGate permission="users:create">
//   <Button>Create User</Button>
// </PermissionGate>
```

---

## Common Mid-Level Mistakes

### Mistake 1: Checking Permissions Only on Frontend

```typescript
// ============================================
// WRONG: Only frontend permission check
// ============================================
function DeleteUserButton({ userId }: { userId: number }) {
  const { can } = usePermissions()

  if (!can('users:delete')) {
    return null // Hidden but API not protected!
  }

  return <button onClick={() => api.delete(`/users/${userId}`)}>Delete</button>
}

// ============================================
// CORRECT: Frontend AND backend checks
// ============================================

// Frontend: Hide UI
function DeleteUserButton({ userId }: { userId: number }) {
  const { can } = usePermissions()

  if (!can('users:delete')) {
    return null
  }

  return <button onClick={() => api.delete(`/users/${userId}`)}>Delete</button>
}

// Backend: Enforce permission
// router.DELETE("/users/:id", middleware.RequirePermission("users:delete"), handler.Delete)
```

### Mistake 2: Not Validating Permission Strings

```go
// ============================================
// WRONG: Accepting any permission string
// ============================================
func (s *RoleService) Create(input CreateRoleInput) (*models.Role, error) {
    // No validation - could store invalid permissions!
    role := &models.Role{
        Permissions: input.Permissions,
    }
    return s.db.Create(role)
}

// ============================================
// CORRECT: Validate against known permissions
// ============================================
func (s *RoleService) Create(input CreateRoleInput) (*models.Role, error) {
    for _, p := range input.Permissions {
        if !models.IsValidPermission(p) {
            return nil, apperrors.NewValidationError("permissions", "Invalid permission: "+p)
        }
    }
    // Continue with creation
}
```

---

## Testing Permissions

### Permission Tests

```go
func TestRequirePermission_Allowed(t *testing.T) {
    // Setup router with middleware
    router := gin.New()
    router.Use(mockAuthMiddleware([]string{"users:create"}))
    router.POST("/users", middleware.RequirePermission("users:create"), func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    // Make request
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/users", nil)
    router.ServeHTTP(w, req)

    // Assert allowed
    assert.Equal(t, 200, w.Code)
}

func TestRequirePermission_Denied(t *testing.T) {
    // Setup router - user has read but not create
    router := gin.New()
    router.Use(mockAuthMiddleware([]string{"users:read"}))
    router.POST("/users", middleware.RequirePermission("users:create"), func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    // Make request
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/users", nil)
    router.ServeHTTP(w, req)

    // Assert denied
    assert.Equal(t, 403, w.Code)
}

func TestWildcardPermission(t *testing.T) {
    // Super admin with "*" permission
    router := gin.New()
    router.Use(mockAuthMiddleware([]string{"*"}))
    router.DELETE("/users/1", middleware.RequirePermission("users:delete"), func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    w := httptest.NewRecorder()
    req, _ := http.NewRequest("DELETE", "/users/1", nil)
    router.ServeHTTP(w, req)

    // Wildcard should allow any permission
    assert.Equal(t, 200, w.Code)
}
```

---

## Next Steps

Proceed to **[08-COMPANY-USER-MANAGEMENT.md](./08-COMPANY-USER-MANAGEMENT.md)** for user and company management implementation.
