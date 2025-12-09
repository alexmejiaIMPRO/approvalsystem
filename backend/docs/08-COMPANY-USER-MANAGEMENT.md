# 08 - Company and User Management

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Company Management](#company-management)
3. [User Management](#user-management)
4. [Department Management](#department-management)
5. [User Handlers Implementation](#user-handlers-implementation)
6. [Frontend User Management](#frontend-user-management)
7. [Complete Data Flow](#complete-data-flow)
8. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
9. [Testing User Management](#testing-user-management)

---

## Why This Matters (Senior Perspective)

User management is the administrative backbone of multi-tenant SaaS:

```
USER MANAGEMENT RESPONSIBILITIES:
├── Onboarding (invite users, set roles)
├── Offboarding (deactivate, preserve audit trail)
├── Access control (role assignment)
├── Organizational structure (departments, managers)
└── Data integrity (can't delete users with history)
```

---

## Company Management

### Company Service

```go
// ============================================
// FILE: internal/services/company_service.go
// PURPOSE: Company settings and management
// ============================================

package services

import (
    "context"
    "gorm.io/gorm"
    "github.com/yourcompany/approval-system/internal/middleware"
    "github.com/yourcompany/approval-system/internal/models"
)

type CompanyService struct {
    db *gorm.DB
}

func NewCompanyService(db *gorm.DB) *CompanyService {
    return &CompanyService{db: db}
}

// GetCurrent returns the current user's company
func (s *CompanyService) GetCurrent(ctx context.Context) (*models.Company, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    var company models.Company
    if err := s.db.First(&company, companyID).Error; err != nil {
        return nil, err
    }

    return &company, nil
}

// UpdateSettings updates company settings
type UpdateCompanyInput struct {
    Name     *string                `json:"name,omitempty"`
    Settings *models.CompanySettings `json:"settings,omitempty"`
}

func (s *CompanyService) Update(ctx context.Context, input UpdateCompanyInput) (*models.Company, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    updates := make(map[string]interface{})

    if input.Name != nil {
        updates["name"] = *input.Name
    }
    if input.Settings != nil {
        settingsJSON, _ := json.Marshal(input.Settings)
        updates["settings"] = datatypes.JSON(settingsJSON)
    }

    if err := s.db.Model(&models.Company{}).Where("id = ?", companyID).Updates(updates).Error; err != nil {
        return nil, err
    }

    return s.GetCurrent(ctx)
}

// GetStats returns company statistics
type CompanyStats struct {
    TotalUsers     int64 `json:"total_users"`
    ActiveUsers    int64 `json:"active_users"`
    TotalRequests  int64 `json:"total_requests"`
    PendingApprovals int64 `json:"pending_approvals"`
}

func (s *CompanyService) GetStats(ctx context.Context) (*CompanyStats, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    var stats CompanyStats

    // Count users
    s.db.Model(&models.User{}).Where("company_id = ?", companyID).Count(&stats.TotalUsers)
    s.db.Model(&models.User{}).Where("company_id = ? AND status = ?", companyID, "active").Count(&stats.ActiveUsers)

    // Count requests
    s.db.Model(&models.Request{}).Where("company_id = ?", companyID).Count(&stats.TotalRequests)

    // Count pending approvals
    s.db.Model(&models.Approval{}).Where("company_id = ? AND status = ?", companyID, "pending").Count(&stats.PendingApprovals)

    return &stats, nil
}
```

---

## User Management

### User Service (Complete)

```go
// ============================================
// FILE: internal/services/user_service.go
// PURPOSE: Complete user CRUD operations
// ============================================

package services

import (
    "context"
    "errors"
    "strings"

    "gorm.io/gorm"
    "github.com/yourcompany/approval-system/internal/database"
    "github.com/yourcompany/approval-system/internal/middleware"
    "github.com/yourcompany/approval-system/internal/models"
    "github.com/yourcompany/approval-system/internal/utils"
    apperrors "github.com/yourcompany/approval-system/pkg/errors"
)

type UserService struct {
    db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
    return &UserService{db: db}
}

// ============================================
// LIST USERS
// ============================================

type UserListParams struct {
    Page         int
    PerPage      int
    Search       string
    Status       string
    RoleID       *uint
    DepartmentID *uint
}

type UserListResult struct {
    Users      []models.User
    Total      int64
    Page       int
    PerPage    int
    TotalPages int
}

func (s *UserService) List(ctx context.Context, params UserListParams) (*UserListResult, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    // Defaults
    if params.Page < 1 {
        params.Page = 1
    }
    if params.PerPage < 1 || params.PerPage > 100 {
        params.PerPage = 20
    }

    query := s.db.Model(&models.User{}).Scopes(database.ForCompany(companyID))

    // Apply filters
    if params.Search != "" {
        search := "%" + params.Search + "%"
        query = query.Where("name LIKE ? OR email LIKE ?", search, search)
    }
    if params.Status != "" {
        query = query.Where("status = ?", params.Status)
    }
    if params.RoleID != nil {
        query = query.Where("role_id = ?", *params.RoleID)
    }
    if params.DepartmentID != nil {
        query = query.Where("department_id = ?", *params.DepartmentID)
    }

    // Count total
    var total int64
    query.Count(&total)

    // Fetch with pagination
    var users []models.User
    err := query.
        Scopes(database.Paginate(params.Page, params.PerPage)).
        Preload("Role").
        Preload("Department").
        Order("name ASC").
        Find(&users).Error

    if err != nil {
        return nil, err
    }

    totalPages := int(total) / params.PerPage
    if int(total)%params.PerPage > 0 {
        totalPages++
    }

    return &UserListResult{
        Users:      users,
        Total:      total,
        Page:       params.Page,
        PerPage:    params.PerPage,
        TotalPages: totalPages,
    }, nil
}

// ============================================
// CREATE USER
// ============================================

type CreateUserInput struct {
    Email        string  `json:"email" binding:"required,email"`
    Name         string  `json:"name" binding:"required,min=2"`
    Password     string  `json:"password" binding:"required,min=8"`
    RoleID       uint    `json:"role_id" binding:"required"`
    DepartmentID *uint   `json:"department_id,omitempty"`
    ManagerID    *uint   `json:"manager_id,omitempty"`
    JobTitle     string  `json:"job_title,omitempty"`
    Phone        string  `json:"phone,omitempty"`
    EmployeeID   string  `json:"employee_id,omitempty"`
}

func (s *UserService) Create(ctx context.Context, input CreateUserInput) (*models.User, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    // Validate role belongs to company
    var role models.Role
    err := s.db.Scopes(database.ByIDAndCompany(input.RoleID, companyID)).First(&role).Error
    if err != nil {
        return nil, apperrors.NewValidationError("role_id", "Invalid role")
    }

    // Validate department if provided
    if input.DepartmentID != nil {
        var dept models.Department
        err := s.db.Scopes(database.ByIDAndCompany(*input.DepartmentID, companyID)).First(&dept).Error
        if err != nil {
            return nil, apperrors.NewValidationError("department_id", "Invalid department")
        }
    }

    // Validate manager if provided
    if input.ManagerID != nil {
        var manager models.User
        err := s.db.Scopes(database.ByIDAndCompany(*input.ManagerID, companyID)).First(&manager).Error
        if err != nil {
            return nil, apperrors.NewValidationError("manager_id", "Invalid manager")
        }
    }

    // Check email uniqueness
    var count int64
    s.db.Model(&models.User{}).
        Scopes(database.ForCompany(companyID)).
        Where("email = ?", strings.ToLower(input.Email)).
        Count(&count)
    if count > 0 {
        return nil, apperrors.NewValidationError("email", "Email already exists")
    }

    // Hash password
    passwordHash, err := utils.HashPassword(input.Password)
    if err != nil {
        return nil, err
    }

    user := &models.User{
        CompanyID:    companyID,
        Email:        strings.ToLower(input.Email),
        PasswordHash: passwordHash,
        Name:         input.Name,
        RoleID:       input.RoleID,
        DepartmentID: input.DepartmentID,
        ManagerID:    input.ManagerID,
        JobTitle:     input.JobTitle,
        Phone:        input.Phone,
        EmployeeID:   input.EmployeeID,
        Status:       "active",
    }

    if err := s.db.Create(user).Error; err != nil {
        return nil, err
    }

    return s.GetByID(ctx, user.ID)
}

// ============================================
// GET USER BY ID
// ============================================

func (s *UserService) GetByID(ctx context.Context, id uint) (*models.User, error) {
    companyID := middleware.CompanyIDFromContext(ctx)
    if companyID == 0 {
        return nil, apperrors.ErrUnauthorized
    }

    var user models.User
    err := s.db.
        Scopes(database.ByIDAndCompany(id, companyID)).
        Preload("Role").
        Preload("Department").
        Preload("Manager").
        First(&user).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, apperrors.ErrNotFound
    }

    return &user, err
}

// ============================================
// UPDATE USER
// ============================================

type UpdateUserInput struct {
    Name         *string `json:"name,omitempty"`
    RoleID       *uint   `json:"role_id,omitempty"`
    DepartmentID *uint   `json:"department_id,omitempty"`
    ManagerID    *uint   `json:"manager_id,omitempty"`
    JobTitle     *string `json:"job_title,omitempty"`
    Phone        *string `json:"phone,omitempty"`
    EmployeeID   *string `json:"employee_id,omitempty"`
    Status       *string `json:"status,omitempty"`
}

func (s *UserService) Update(ctx context.Context, id uint, input UpdateUserInput) (*models.User, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    user, err := s.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    updates := make(map[string]interface{})

    if input.Name != nil {
        updates["name"] = *input.Name
    }
    if input.RoleID != nil {
        // Validate role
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
    if input.JobTitle != nil {
        updates["job_title"] = *input.JobTitle
    }
    if input.Phone != nil {
        updates["phone"] = *input.Phone
    }
    if input.EmployeeID != nil {
        updates["employee_id"] = *input.EmployeeID
    }
    if input.Status != nil {
        if *input.Status != "active" && *input.Status != "inactive" {
            return nil, apperrors.NewValidationError("status", "Invalid status")
        }
        updates["status"] = *input.Status
    }

    if len(updates) > 0 {
        if err := s.db.Model(user).Updates(updates).Error; err != nil {
            return nil, err
        }
    }

    return s.GetByID(ctx, id)
}

// ============================================
// DELETE USER (SOFT DELETE)
// ============================================

func (s *UserService) Delete(ctx context.Context, id uint) error {
    user, err := s.GetByID(ctx, id)
    if err != nil {
        return err
    }

    currentUserID := middleware.UserIDFromContext(ctx)
    if user.ID == currentUserID {
        return apperrors.NewValidationError("id", "Cannot delete your own account")
    }

    // Soft delete
    return s.db.Delete(user).Error
}

// ============================================
// RESET PASSWORD (Admin action)
// ============================================

type ResetPasswordInput struct {
    NewPassword string `json:"new_password" binding:"required,min=8"`
}

func (s *UserService) ResetPassword(ctx context.Context, id uint, input ResetPasswordInput) error {
    user, err := s.GetByID(ctx, id)
    if err != nil {
        return err
    }

    passwordHash, err := utils.HashPassword(input.NewPassword)
    if err != nil {
        return err
    }

    return s.db.Model(user).Update("password_hash", passwordHash).Error
}
```

---

## Department Management

### Department Service

```go
// ============================================
// FILE: internal/services/department_service.go
// PURPOSE: Department CRUD operations
// ============================================

package services

type DepartmentService struct {
    db *gorm.DB
}

func NewDepartmentService(db *gorm.DB) *DepartmentService {
    return &DepartmentService{db: db}
}

func (s *DepartmentService) List(ctx context.Context) ([]models.Department, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    var departments []models.Department
    err := s.db.
        Scopes(database.ForCompany(companyID)).
        Preload("Manager").
        Order("name ASC").
        Find(&departments).Error

    return departments, err
}

type CreateDepartmentInput struct {
    Name      string `json:"name" binding:"required"`
    Code      string `json:"code,omitempty"`
    ManagerID *uint  `json:"manager_id,omitempty"`
    ParentID  *uint  `json:"parent_id,omitempty"`
}

func (s *DepartmentService) Create(ctx context.Context, input CreateDepartmentInput) (*models.Department, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    // Check name uniqueness
    var count int64
    s.db.Model(&models.Department{}).
        Scopes(database.ForCompany(companyID)).
        Where("name = ?", input.Name).
        Count(&count)
    if count > 0 {
        return nil, apperrors.NewValidationError("name", "Department name already exists")
    }

    dept := &models.Department{
        CompanyID: companyID,
        Name:      input.Name,
        Code:      input.Code,
        ManagerID: input.ManagerID,
        ParentID:  input.ParentID,
    }

    if err := s.db.Create(dept).Error; err != nil {
        return nil, err
    }

    return s.GetByID(ctx, dept.ID)
}

func (s *DepartmentService) GetByID(ctx context.Context, id uint) (*models.Department, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    var dept models.Department
    err := s.db.
        Scopes(database.ByIDAndCompany(id, companyID)).
        Preload("Manager").
        First(&dept).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, apperrors.ErrNotFound
    }

    return &dept, err
}
```

---

## User Handlers Implementation

```go
// ============================================
// FILE: internal/handlers/user_handler.go
// PURPOSE: HTTP handlers for user management
// ============================================

package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "github.com/yourcompany/approval-system/internal/services"
)

type UserHandler struct {
    userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
    return &UserHandler{userService: userService}
}

// List handles GET /api/v1/users
func (h *UserHandler) List(c *gin.Context) {
    params := services.UserListParams{
        Page:    parseIntQuery(c, "page", 1),
        PerPage: parseIntQuery(c, "per_page", 20),
        Search:  c.Query("search"),
        Status:  c.Query("status"),
    }

    if roleID := c.Query("role_id"); roleID != "" {
        if id, err := strconv.ParseUint(roleID, 10, 64); err == nil {
            uid := uint(id)
            params.RoleID = &uid
        }
    }

    result, err := h.userService.List(c.Request.Context(), params)
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data": result.Users,
        "pagination": gin.H{
            "page":        result.Page,
            "per_page":    result.PerPage,
            "total":       result.Total,
            "total_pages": result.TotalPages,
        },
    })
}

// Get handles GET /api/v1/users/:id
func (h *UserHandler) Get(c *gin.Context) {
    id, err := parseUintParam(c, "id")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }

    user, err := h.userService.GetByID(c.Request.Context(), id)
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{"data": user})
}

// Create handles POST /api/v1/users
func (h *UserHandler) Create(c *gin.Context) {
    var input services.CreateUserInput
    if err := c.ShouldBindJSON(&input); err != nil {
        HandleBindingError(c, err)
        return
    }

    user, err := h.userService.Create(c.Request.Context(), input)
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "data":    user,
        "message": "User created successfully",
    })
}

// Update handles PUT /api/v1/users/:id
func (h *UserHandler) Update(c *gin.Context) {
    id, err := parseUintParam(c, "id")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }

    var input services.UpdateUserInput
    if err := c.ShouldBindJSON(&input); err != nil {
        HandleBindingError(c, err)
        return
    }

    user, err := h.userService.Update(c.Request.Context(), id, input)
    if err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{"data": user})
}

// Delete handles DELETE /api/v1/users/:id
func (h *UserHandler) Delete(c *gin.Context) {
    id, err := parseUintParam(c, "id")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }

    if err := h.userService.Delete(c.Request.Context(), id); err != nil {
        HandleError(c, err)
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

// Helper functions
func parseUintParam(c *gin.Context, param string) (uint, error) {
    id, err := strconv.ParseUint(c.Param(param), 10, 64)
    return uint(id), err
}

func parseIntQuery(c *gin.Context, key string, defaultVal int) int {
    if val := c.Query(key); val != "" {
        if parsed, err := strconv.Atoi(val); err == nil {
            return parsed
        }
    }
    return defaultVal
}
```

---

## Frontend User Management

### Users List Page

```typescript
// ============================================
// FILE: src/app/(dashboard)/admin/users/page.tsx
// PURPOSE: User management page
// ============================================

'use client'

import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { User } from '@/types/models'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { DataTable } from '@/components/shared/data-table'
import { CreateUserDialog } from './create-user-dialog'
import { PermissionGate } from '@/components/shared/permission-gate'
import { Badge } from '@/components/ui/badge'
import { Plus, Search } from 'lucide-react'

export default function UsersPage() {
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [isCreateOpen, setIsCreateOpen] = useState(false)

  const queryClient = useQueryClient()

  // Fetch users
  const { data, isLoading } = useQuery({
    queryKey: ['users', page, search],
    queryFn: () => api.getList<User>('/users', { page, search }),
  })

  // Delete mutation
  const deleteMutation = useMutation({
    mutationFn: (id: number) => api.delete(`/users/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
    },
  })

  const columns = [
    { header: 'Name', accessorKey: 'name' },
    { header: 'Email', accessorKey: 'email' },
    {
      header: 'Role',
      accessorKey: 'role.name',
      cell: ({ row }: any) => (
        <Badge variant="outline">{row.original.role?.name}</Badge>
      ),
    },
    {
      header: 'Status',
      accessorKey: 'status',
      cell: ({ row }: any) => (
        <Badge variant={row.original.status === 'active' ? 'default' : 'secondary'}>
          {row.original.status}
        </Badge>
      ),
    },
    {
      header: 'Actions',
      cell: ({ row }: any) => (
        <PermissionGate permission="users:delete">
          <Button
            variant="ghost"
            size="sm"
            onClick={() => deleteMutation.mutate(row.original.id)}
          >
            Delete
          </Button>
        </PermissionGate>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h1 className="text-2xl font-bold">Users</h1>
        <PermissionGate permission="users:create">
          <Button onClick={() => setIsCreateOpen(true)}>
            <Plus className="w-4 h-4 mr-2" />
            Add User
          </Button>
        </PermissionGate>
      </div>

      {/* Search */}
      <div className="flex gap-4">
        <div className="relative flex-1 max-w-sm">
          <Search className="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="Search users..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="pl-9"
          />
        </div>
      </div>

      {/* Table */}
      <DataTable
        columns={columns}
        data={data?.data ?? []}
        isLoading={isLoading}
      />

      {/* Pagination */}
      {data?.pagination && (
        <div className="flex justify-center gap-2">
          <Button
            variant="outline"
            disabled={page === 1}
            onClick={() => setPage(p => p - 1)}
          >
            Previous
          </Button>
          <span className="py-2 px-4">
            Page {page} of {data.pagination.total_pages}
          </span>
          <Button
            variant="outline"
            disabled={page >= data.pagination.total_pages}
            onClick={() => setPage(p => p + 1)}
          >
            Next
          </Button>
        </div>
      )}

      {/* Create Dialog */}
      <CreateUserDialog
        open={isCreateOpen}
        onOpenChange={setIsCreateOpen}
        onSuccess={() => {
          setIsCreateOpen(false)
          queryClient.invalidateQueries({ queryKey: ['users'] })
        }}
      />
    </div>
  )
}
```

---

## Complete Data Flow

```
USER CREATION DATA FLOW:

1. FRONTEND (CreateUserDialog)
   ├── User fills form (name, email, password, role)
   ├── Client-side validation (required fields)
   └── Submits: POST /api/v1/users

2. BACKEND (Middleware Stack)
   ├── Auth middleware: Validates JWT, extracts company_id
   ├── RBAC middleware: Checks users:create permission
   └── Passes to handler

3. BACKEND (Handler)
   ├── Parses JSON body to CreateUserInput
   ├── Validates input (binding tags)
   └── Calls userService.Create(ctx, input)

4. BACKEND (Service)
   ├── Extracts company_id from context
   ├── Validates role belongs to company
   ├── Validates email uniqueness
   ├── Hashes password
   ├── Creates user with company_id from context
   └── Returns user with relationships

5. BACKEND (Response)
   └── Returns 201 Created with user data

6. FRONTEND (React Query)
   ├── Receives response
   ├── Invalidates users cache
   └── UI updates to show new user
```

---

## Common Mid-Level Mistakes

### Mistake 1: Not Validating Related Entity Ownership

```go
// WRONG: Accepting any role_id
user := &models.User{
    RoleID: input.RoleID,  // Could be from another company!
}

// CORRECT: Validate role belongs to same company
err := s.db.Scopes(database.ByIDAndCompany(input.RoleID, companyID)).First(&role).Error
if err != nil {
    return nil, apperrors.NewValidationError("role_id", "Invalid role")
}
```

### Mistake 2: Allowing Users to Delete Themselves

```go
// WRONG: No self-delete check
func (s *UserService) Delete(ctx context.Context, id uint) error {
    return s.db.Delete(&models.User{}, id).Error
}

// CORRECT: Prevent self-deletion
func (s *UserService) Delete(ctx context.Context, id uint) error {
    currentUserID := middleware.UserIDFromContext(ctx)
    if id == currentUserID {
        return apperrors.NewValidationError("id", "Cannot delete your own account")
    }
    return s.db.Delete(&models.User{}, id).Error
}
```

---

## Testing User Management

```bash
# List users
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN"

# Create user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newuser@company.com",
    "name": "New User",
    "password": "SecurePass123",
    "role_id": 2
  }'

# Update user
curl -X PUT http://localhost:8080/api/v1/users/5 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "inactive"}'

# Delete user
curl -X DELETE http://localhost:8080/api/v1/users/5 \
  -H "Authorization: Bearer $TOKEN"
```

---

## Next Steps

Proceed to **[09-DYNAMIC-FORM-BUILDER.md](./09-DYNAMIC-FORM-BUILDER.md)** for the dynamic form system.
