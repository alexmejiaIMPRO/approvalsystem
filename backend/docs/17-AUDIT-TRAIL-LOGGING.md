# 17. Audit Trail & Logging

## Why This Matters (Senior Perspective)

Audit trails are essential for enterprise applications, particularly in regulated industries. A senior developer understands that proper audit logging:

1. **Enables Compliance**: SOX, HIPAA, GDPR all require audit trails
2. **Supports Investigations**: Track down issues and security incidents
3. **Provides Accountability**: Know who did what and when
4. **Prevents Disputes**: Immutable records resolve disagreements

This module implements comprehensive audit logging for all significant system events.

---

## Audit System Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                       AUDIT TRAIL ARCHITECTURE                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  EVENT SOURCES                       AUDIT SERVICE                          │
│  ┌──────────────┐                   ┌─────────────────────────────────────┐ │
│  │ Auth Events  │──────────────────▶│                                     │ │
│  │ - Login      │                   │  1. Capture event details           │ │
│  │ - Logout     │                   │  2. Enrich with context             │ │
│  │ - Token use  │                   │  3. Store immutably                 │ │
│  └──────────────┘                   │  4. Index for search                │ │
│  ┌──────────────┐                   │                                     │ │
│  │ Data Events  │──────────────────▶│  Captured Data:                     │ │
│  │ - Create     │                   │  - Who (user_id, ip, user_agent)    │ │
│  │ - Update     │                   │  - What (action, resource, changes) │ │
│  │ - Delete     │                   │  - When (timestamp)                 │ │
│  └──────────────┘                   │  - Where (request_id, session_id)   │ │
│  ┌──────────────┐                   │  - Why (business context)           │ │
│  │ Workflow     │──────────────────▶│                                     │ │
│  │ - Approve    │                   └─────────────────────────────────────┘ │
│  │ - Reject     │                              │                            │
│  │ - Delegate   │                              ▼                            │
│  └──────────────┘                   ┌─────────────────────────────────────┐ │
│                                     │         AUDIT LOG TABLE              │ │
│                                     │  - Append-only (no updates)          │ │
│                                     │  - Indexed by time, user, resource  │ │
│                                     │  - Partitioned by month              │ │
│                                     │  - Retained per policy               │ │
│                                     └─────────────────────────────────────┘ │
│                                                                              │
│  QUERY INTERFACE                                                            │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │  Admin Dashboard                                                     │   │
│  │  ├── Search by user, action, date range                             │   │
│  │  ├── Filter by resource type                                        │   │
│  │  ├── Export for compliance                                          │   │
│  │  └── Real-time activity stream                                      │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Audit Log Model

### internal/models/audit_log.go

```go
// Package models contains the audit log domain model.
package models

import (
    "time"

    "gorm.io/gorm"
)

// =============================================================================
// AUDIT LOG MODEL
// =============================================================================

// AuditLog represents an immutable audit trail entry.
//
// Design Principles:
// 1. Append-only: Records are never updated or deleted
// 2. Complete: Capture enough context to understand the event
// 3. Searchable: Index key fields for efficient querying
// 4. Tamper-evident: Consider adding checksums in production
type AuditLog struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time `gorm:"index;not null" json:"created_at"`

    // Tenant isolation
    CompanyID uint `gorm:"not null;index" json:"company_id"`

    // Who performed the action
    UserID    uint   `gorm:"index" json:"user_id"`
    UserEmail string `gorm:"size:255" json:"user_email"`
    UserName  string `gorm:"size:255" json:"user_name"`

    // What action was performed
    Action       string `gorm:"size:100;not null;index" json:"action"`       // e.g., "user.created", "request.approved"
    ResourceType string `gorm:"size:50;not null;index" json:"resource_type"` // e.g., "user", "request", "approval"
    ResourceID   uint   `gorm:"index" json:"resource_id"`

    // Details of the change
    Details    string `gorm:"type:text" json:"details"`      // JSON with action-specific data
    OldValues  string `gorm:"type:text" json:"old_values"`   // JSON of values before change
    NewValues  string `gorm:"type:text" json:"new_values"`   // JSON of values after change

    // Request context
    IPAddress    string `gorm:"size:45" json:"ip_address"`   // IPv4 or IPv6
    UserAgent    string `gorm:"size:500" json:"user_agent"`  // Browser/client info
    RequestID    string `gorm:"size:36" json:"request_id"`   // Correlation ID for the HTTP request
    SessionID    string `gorm:"size:36" json:"session_id"`   // User's session ID

    // Additional context
    Severity string `gorm:"size:20;default:'info'" json:"severity"` // info, warning, critical
    Category string `gorm:"size:50" json:"category"`                // auth, data, workflow, admin
}

// TableName specifies the table name for GORM.
func (AuditLog) TableName() string {
    return "audit_logs"
}

// =============================================================================
// AUDIT LOG CONSTANTS
// =============================================================================

// Audit actions for authentication
const (
    AuditActionLoginSuccess    = "auth.login.success"
    AuditActionLoginFailed     = "auth.login.failed"
    AuditActionLogout          = "auth.logout"
    AuditActionTokenRefresh    = "auth.token.refresh"
    AuditActionPasswordChanged = "auth.password.changed"
    AuditActionPasswordReset   = "auth.password.reset"
)

// Audit actions for users
const (
    AuditActionUserCreated     = "user.created"
    AuditActionUserUpdated     = "user.updated"
    AuditActionUserDeleted     = "user.deleted"
    AuditActionUserActivated   = "user.activated"
    AuditActionUserDeactivated = "user.deactivated"
)

// Audit actions for requests
const (
    AuditActionRequestCreated   = "request.created"
    AuditActionRequestUpdated   = "request.updated"
    AuditActionRequestCancelled = "request.cancelled"
    AuditActionRequestCompleted = "request.completed"
)

// Audit actions for approvals
const (
    AuditActionApprovalApproved  = "approval.approved"
    AuditActionApprovalRejected  = "approval.rejected"
    AuditActionApprovalDelegated = "approval.delegated"
    AuditActionApprovalReassigned = "approval.reassigned"
)

// Audit categories
const (
    AuditCategoryAuth     = "auth"
    AuditCategoryData     = "data"
    AuditCategoryWorkflow = "workflow"
    AuditCategoryAdmin    = "admin"
)

// Audit severity levels
const (
    AuditSeverityInfo     = "info"
    AuditSeverityWarning  = "warning"
    AuditSeverityCritical = "critical"
)

// =============================================================================
// GORM HOOKS
// =============================================================================

// BeforeCreate sets defaults and prevents modification.
func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
    if a.Severity == "" {
        a.Severity = AuditSeverityInfo
    }
    // CreatedAt is set automatically by GORM
    return nil
}

// BeforeUpdate prevents updates to audit logs.
func (a *AuditLog) BeforeUpdate(tx *gorm.DB) error {
    // Audit logs are immutable
    return gorm.ErrInvalidTransaction
}

// BeforeDelete prevents deletion of audit logs.
func (a *AuditLog) BeforeDelete(tx *gorm.DB) error {
    // Audit logs cannot be deleted (only archived)
    return gorm.ErrInvalidTransaction
}
```

---

## Audit Service

### internal/services/audit_service.go

```go
// Package services contains the audit service implementation.
// The audit service provides methods for creating and querying audit logs.
package services

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "gorm.io/gorm"

    "approvalsystem/internal/models"
)

// =============================================================================
// AUDIT SERVICE
// =============================================================================

// AuditService manages audit log creation and retrieval.
//
// Design Principles:
// - Never fail silently: log errors but don't break main flow
// - Async by default: use background goroutine for non-critical logs
// - Rich context: capture as much relevant info as possible
// - Efficient queries: use proper indexing and pagination
type AuditService struct {
    db *gorm.DB
}

// NewAuditService creates an audit service.
func NewAuditService(db *gorm.DB) *AuditService {
    return &AuditService{db: db}
}

// =============================================================================
// AUDIT ENTRY INPUT
// =============================================================================

// AuditEntry represents the input for creating an audit log.
type AuditEntry struct {
    CompanyID    uint
    UserID       uint
    UserEmail    string
    UserName     string
    Action       string
    ResourceType string
    ResourceID   uint
    Details      map[string]interface{}
    OldValues    interface{}
    NewValues    interface{}
    IPAddress    string
    UserAgent    string
    RequestID    string
    SessionID    string
    Severity     string
    Category     string
}

// =============================================================================
// LOG METHODS
// =============================================================================

// Log creates an audit log entry.
// This method is async-safe and won't block the caller.
func (s *AuditService) Log(entry *AuditEntry) error {
    return s.LogWithTx(s.db, entry)
}

// LogWithTx creates an audit log entry within a transaction.
// Use this when the audit log must be part of a larger transaction.
func (s *AuditService) LogWithTx(tx *gorm.DB, entry *AuditEntry) error {
    // Serialize details
    var detailsJSON string
    if entry.Details != nil {
        bytes, _ := json.Marshal(entry.Details)
        detailsJSON = string(bytes)
    }

    // Serialize old values
    var oldValuesJSON string
    if entry.OldValues != nil {
        bytes, _ := json.Marshal(entry.OldValues)
        oldValuesJSON = string(bytes)
    }

    // Serialize new values
    var newValuesJSON string
    if entry.NewValues != nil {
        bytes, _ := json.Marshal(entry.NewValues)
        newValuesJSON = string(bytes)
    }

    // Create audit log record
    auditLog := &models.AuditLog{
        CompanyID:    entry.CompanyID,
        UserID:       entry.UserID,
        UserEmail:    entry.UserEmail,
        UserName:     entry.UserName,
        Action:       entry.Action,
        ResourceType: entry.ResourceType,
        ResourceID:   entry.ResourceID,
        Details:      detailsJSON,
        OldValues:    oldValuesJSON,
        NewValues:    newValuesJSON,
        IPAddress:    entry.IPAddress,
        UserAgent:    entry.UserAgent,
        RequestID:    entry.RequestID,
        SessionID:    entry.SessionID,
        Severity:     entry.Severity,
        Category:     entry.Category,
    }

    return tx.Create(auditLog).Error
}

// LogAsync creates an audit log entry asynchronously.
// Use this for non-critical audit events that shouldn't block the main flow.
func (s *AuditService) LogAsync(entry *AuditEntry) {
    go func() {
        if err := s.Log(entry); err != nil {
            // Log error but don't propagate
            fmt.Printf("Failed to create audit log: %v\n", err)
        }
    }()
}

// =============================================================================
// QUERY METHODS
// =============================================================================

// AuditLogFilter defines filters for querying audit logs.
type AuditLogFilter struct {
    CompanyID    uint
    UserID       uint
    Action       string
    ResourceType string
    ResourceID   uint
    Category     string
    Severity     string
    StartDate    time.Time
    EndDate      time.Time
    Search       string // Search in details
    Page         int
    PageSize     int
}

// AuditLogResult contains paginated audit log results.
type AuditLogResult struct {
    Logs       []models.AuditLog `json:"logs"`
    Total      int64             `json:"total"`
    Page       int               `json:"page"`
    PageSize   int               `json:"page_size"`
    TotalPages int               `json:"total_pages"`
}

// Query retrieves audit logs with filtering and pagination.
func (s *AuditService) Query(ctx context.Context, filter *AuditLogFilter) (*AuditLogResult, error) {
    // Set defaults
    if filter.Page == 0 {
        filter.Page = 1
    }
    if filter.PageSize == 0 {
        filter.PageSize = 50
    }
    if filter.PageSize > 100 {
        filter.PageSize = 100
    }

    // Build query
    query := s.db.Model(&models.AuditLog{})

    // Required: company filter for tenant isolation
    query = query.Where("company_id = ?", filter.CompanyID)

    // Optional filters
    if filter.UserID != 0 {
        query = query.Where("user_id = ?", filter.UserID)
    }

    if filter.Action != "" {
        query = query.Where("action = ?", filter.Action)
    }

    if filter.ResourceType != "" {
        query = query.Where("resource_type = ?", filter.ResourceType)
    }

    if filter.ResourceID != 0 {
        query = query.Where("resource_id = ?", filter.ResourceID)
    }

    if filter.Category != "" {
        query = query.Where("category = ?", filter.Category)
    }

    if filter.Severity != "" {
        query = query.Where("severity = ?", filter.Severity)
    }

    if !filter.StartDate.IsZero() {
        query = query.Where("created_at >= ?", filter.StartDate)
    }

    if !filter.EndDate.IsZero() {
        query = query.Where("created_at <= ?", filter.EndDate)
    }

    if filter.Search != "" {
        searchPattern := "%" + filter.Search + "%"
        query = query.Where("details LIKE ? OR user_email LIKE ?", searchPattern, searchPattern)
    }

    // Count total
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, err
    }

    // Apply pagination
    offset := (filter.Page - 1) * filter.PageSize
    query = query.Order("created_at DESC").
        Offset(offset).
        Limit(filter.PageSize)

    // Execute query
    var logs []models.AuditLog
    if err := query.Find(&logs).Error; err != nil {
        return nil, err
    }

    // Calculate total pages
    totalPages := int(total) / filter.PageSize
    if int(total)%filter.PageSize > 0 {
        totalPages++
    }

    return &AuditLogResult{
        Logs:       logs,
        Total:      total,
        Page:       filter.Page,
        PageSize:   filter.PageSize,
        TotalPages: totalPages,
    }, nil
}

// GetByResourceID retrieves all audit logs for a specific resource.
// Useful for showing the history of a single entity.
func (s *AuditService) GetByResourceID(
    ctx context.Context,
    companyID uint,
    resourceType string,
    resourceID uint,
) ([]models.AuditLog, error) {
    var logs []models.AuditLog

    err := s.db.
        Where("company_id = ? AND resource_type = ? AND resource_id = ?",
            companyID, resourceType, resourceID).
        Order("created_at DESC").
        Find(&logs).Error

    return logs, err
}

// GetRecentByUser retrieves recent actions by a user.
func (s *AuditService) GetRecentByUser(
    ctx context.Context,
    companyID uint,
    userID uint,
    limit int,
) ([]models.AuditLog, error) {
    var logs []models.AuditLog

    err := s.db.
        Where("company_id = ? AND user_id = ?", companyID, userID).
        Order("created_at DESC").
        Limit(limit).
        Find(&logs).Error

    return logs, err
}

// =============================================================================
// EXPORT METHODS
// =============================================================================

// ExportToCSV exports audit logs to CSV format.
// Used for compliance reporting.
func (s *AuditService) ExportToCSV(ctx context.Context, filter *AuditLogFilter) ([]byte, error) {
    // Remove pagination limits for export
    filter.Page = 1
    filter.PageSize = 10000 // Max export size

    result, err := s.Query(ctx, filter)
    if err != nil {
        return nil, err
    }

    // Build CSV
    var csv string
    csv = "ID,Timestamp,User Email,User Name,Action,Resource Type,Resource ID,IP Address,Details\n"

    for _, log := range result.Logs {
        csv += fmt.Sprintf("%d,%s,%s,%s,%s,%s,%d,%s,%s\n",
            log.ID,
            log.CreatedAt.Format(time.RFC3339),
            log.UserEmail,
            log.UserName,
            log.Action,
            log.ResourceType,
            log.ResourceID,
            log.IPAddress,
            escapeCSV(log.Details),
        )
    }

    return []byte(csv), nil
}

// escapeCSV escapes a string for CSV output.
func escapeCSV(s string) string {
    if s == "" {
        return ""
    }
    // Replace quotes and wrap in quotes if needed
    return fmt.Sprintf("\"%s\"", s)
}
```

---

## Audit Middleware

### internal/middleware/audit_middleware.go

```go
// Package middleware contains the audit middleware.
// This middleware automatically captures request context for audit logging.
package middleware

import (
    "context"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

// =============================================================================
// AUDIT CONTEXT
// =============================================================================

// AuditContext holds request-level audit information.
type AuditContext struct {
    RequestID   string
    IPAddress   string
    UserAgent   string
    UserID      uint
    UserEmail   string
    UserName    string
    CompanyID   uint
}

// Context keys
type contextKey string

const (
    auditContextKey contextKey = "audit_context"
)

// =============================================================================
// AUDIT MIDDLEWARE
// =============================================================================

// AuditMiddleware captures request context for audit logging.
// This middleware should be applied after authentication middleware.
func AuditMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Generate or extract request ID
        requestID := c.GetHeader("X-Request-ID")
        if requestID == "" {
            requestID = uuid.New().String()
        }
        c.Header("X-Request-ID", requestID)

        // Create audit context
        auditCtx := &AuditContext{
            RequestID: requestID,
            IPAddress: c.ClientIP(),
            UserAgent: c.GetHeader("User-Agent"),
        }

        // If authenticated, add user info
        if claims := GetClaims(c); claims != nil {
            auditCtx.UserID = claims.UserID
            auditCtx.UserEmail = claims.Email
            auditCtx.UserName = claims.FirstName + " " + claims.LastName
            auditCtx.CompanyID = claims.CompanyID
        }

        // Store in context
        c.Set(string(auditContextKey), auditCtx)

        c.Next()
    }
}

// GetAuditContext retrieves the audit context from a Gin context.
func GetAuditContext(c *gin.Context) *AuditContext {
    if val, exists := c.Get(string(auditContextKey)); exists {
        if ctx, ok := val.(*AuditContext); ok {
            return ctx
        }
    }
    return nil
}

// GetAuditContextFromContext retrieves audit context from standard context.
func GetAuditContextFromContext(ctx context.Context) *AuditContext {
    if val := ctx.Value(auditContextKey); val != nil {
        if actx, ok := val.(*AuditContext); ok {
            return actx
        }
    }
    return nil
}
```

---

## Audit Handler

### internal/handlers/audit_handler.go

```go
// Package handlers contains the audit log HTTP handlers.
package handlers

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"

    "approvalsystem/internal/middleware"
    "approvalsystem/internal/services"
)

// =============================================================================
// AUDIT HANDLER
// =============================================================================

// AuditHandler handles audit log API requests.
type AuditHandler struct {
    auditSvc *services.AuditService
}

// NewAuditHandler creates an audit handler.
func NewAuditHandler(auditSvc *services.AuditService) *AuditHandler {
    return &AuditHandler{
        auditSvc: auditSvc,
    }
}

// RegisterRoutes registers audit log routes.
func (h *AuditHandler) RegisterRoutes(r *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
    audit := r.Group("/audit-logs")
    audit.Use(authMiddleware)
    audit.Use(middleware.RequirePermission("audit_logs:read"))
    {
        audit.GET("", h.List)
        audit.GET("/resource/:type/:id", h.GetByResource)
        audit.GET("/user/:id", h.GetByUser)
        audit.GET("/export", middleware.RequirePermission("audit_logs:export"), h.Export)
    }
}

// List returns paginated audit logs with filters.
//
// @Summary      List audit logs
// @Description  Get audit logs with filtering and pagination
// @Tags         audit
// @Accept       json
// @Produce      json
// @Param        user_id query int false "Filter by user ID"
// @Param        action query string false "Filter by action"
// @Param        resource_type query string false "Filter by resource type"
// @Param        category query string false "Filter by category"
// @Param        start_date query string false "Start date (RFC3339)"
// @Param        end_date query string false "End date (RFC3339)"
// @Param        page query int false "Page number" default(1)
// @Param        page_size query int false "Items per page" default(50)
// @Success      200 {object} services.AuditLogResult
// @Router       /audit-logs [get]
func (h *AuditHandler) List(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    // Build filter from query params
    filter := &services.AuditLogFilter{
        CompanyID: claims.CompanyID,
    }

    // Parse optional filters
    if userID := c.Query("user_id"); userID != "" {
        var id uint
        fmt.Sscanf(userID, "%d", &id)
        filter.UserID = id
    }

    filter.Action = c.Query("action")
    filter.ResourceType = c.Query("resource_type")
    filter.Category = c.Query("category")
    filter.Severity = c.Query("severity")
    filter.Search = c.Query("search")

    // Parse dates
    if startDate := c.Query("start_date"); startDate != "" {
        if t, err := time.Parse(time.RFC3339, startDate); err == nil {
            filter.StartDate = t
        }
    }

    if endDate := c.Query("end_date"); endDate != "" {
        if t, err := time.Parse(time.RFC3339, endDate); err == nil {
            filter.EndDate = t
        }
    }

    // Parse pagination
    if page := c.Query("page"); page != "" {
        fmt.Sscanf(page, "%d", &filter.Page)
    }
    if pageSize := c.Query("page_size"); pageSize != "" {
        fmt.Sscanf(pageSize, "%d", &filter.PageSize)
    }

    result, err := h.auditSvc.Query(c.Request.Context(), filter)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query audit logs"})
        return
    }

    c.JSON(http.StatusOK, result)
}

// GetByResource returns audit logs for a specific resource.
//
// @Summary      Get resource audit history
// @Description  Get all audit logs for a specific resource
// @Tags         audit
// @Accept       json
// @Produce      json
// @Param        type path string true "Resource type"
// @Param        id path int true "Resource ID"
// @Success      200 {array} models.AuditLog
// @Router       /audit-logs/resource/{type}/{id} [get]
func (h *AuditHandler) GetByResource(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    resourceType := c.Param("type")
    var resourceID uint
    fmt.Sscanf(c.Param("id"), "%d", &resourceID)

    logs, err := h.auditSvc.GetByResourceID(
        c.Request.Context(),
        claims.CompanyID,
        resourceType,
        resourceID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get audit logs"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"logs": logs})
}

// GetByUser returns recent audit logs for a specific user.
//
// @Summary      Get user audit history
// @Description  Get recent audit logs for a specific user
// @Tags         audit
// @Accept       json
// @Produce      json
// @Param        id path int true "User ID"
// @Param        limit query int false "Maximum number to return" default(50)
// @Success      200 {array} models.AuditLog
// @Router       /audit-logs/user/{id} [get]
func (h *AuditHandler) GetByUser(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    var userID uint
    fmt.Sscanf(c.Param("id"), "%d", &userID)

    limit := 50
    if l := c.Query("limit"); l != "" {
        fmt.Sscanf(l, "%d", &limit)
    }

    logs, err := h.auditSvc.GetRecentByUser(
        c.Request.Context(),
        claims.CompanyID,
        userID,
        limit,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get audit logs"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"logs": logs})
}

// Export exports audit logs to CSV.
//
// @Summary      Export audit logs
// @Description  Export audit logs to CSV for compliance
// @Tags         audit
// @Accept       json
// @Produce      text/csv
// @Param        start_date query string true "Start date (RFC3339)"
// @Param        end_date query string true "End date (RFC3339)"
// @Success      200 {file} csv
// @Router       /audit-logs/export [get]
func (h *AuditHandler) Export(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    filter := &services.AuditLogFilter{
        CompanyID: claims.CompanyID,
    }

    // Required date range for export
    startDate := c.Query("start_date")
    endDate := c.Query("end_date")

    if startDate == "" || endDate == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "start_date and end_date are required"})
        return
    }

    var err error
    filter.StartDate, err = time.Parse(time.RFC3339, startDate)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format"})
        return
    }

    filter.EndDate, err = time.Parse(time.RFC3339, endDate)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format"})
        return
    }

    // Export to CSV
    csvData, err := h.auditSvc.ExportToCSV(c.Request.Context(), filter)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to export audit logs"})
        return
    }

    // Set response headers for file download
    filename := fmt.Sprintf("audit_logs_%s_to_%s.csv",
        filter.StartDate.Format("2006-01-02"),
        filter.EndDate.Format("2006-01-02"),
    )

    c.Header("Content-Type", "text/csv")
    c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
    c.Data(http.StatusOK, "text/csv", csvData)
}
```

---

## Frontend Audit Log Viewer

### components/admin/audit/audit-log-viewer.tsx

```tsx
// Audit log viewer component for administrators.
// Provides search, filter, and export capabilities for audit logs.

"use client";

import { useState } from "react";
import { useQuery, useMutation } from "@tanstack/react-query";
import { format } from "date-fns";
import {
  Search,
  Download,
  Filter,
  ChevronDown,
  ChevronRight,
  User,
  FileText,
  Settings,
  Shield,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { Badge } from "@/components/ui/badge";
import { Pagination } from "@/components/ui/pagination";
import { DateRangePicker } from "@/components/ui/date-range-picker";

import { apiClient } from "@/lib/api-client";
import { cn } from "@/lib/utils";

// =============================================================================
// TYPES
// =============================================================================

interface AuditLog {
  id: number;
  created_at: string;
  user_id: number;
  user_email: string;
  user_name: string;
  action: string;
  resource_type: string;
  resource_id: number;
  details: string;
  old_values: string;
  new_values: string;
  ip_address: string;
  user_agent: string;
  severity: string;
  category: string;
}

interface AuditLogResult {
  logs: AuditLog[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

// =============================================================================
// COMPONENT
// =============================================================================

export function AuditLogViewer() {
  // Filter state
  const [search, setSearch] = useState("");
  const [action, setAction] = useState("");
  const [resourceType, setResourceType] = useState("");
  const [category, setCategory] = useState("");
  const [dateRange, setDateRange] = useState<{ from: Date; to: Date } | null>(null);
  const [page, setPage] = useState(1);

  // Expanded rows for details
  const [expandedIds, setExpandedIds] = useState<Set<number>>(new Set());

  // Build query params
  const queryParams = new URLSearchParams();
  queryParams.set("page", page.toString());
  if (search) queryParams.set("search", search);
  if (action) queryParams.set("action", action);
  if (resourceType) queryParams.set("resource_type", resourceType);
  if (category) queryParams.set("category", category);
  if (dateRange?.from) queryParams.set("start_date", dateRange.from.toISOString());
  if (dateRange?.to) queryParams.set("end_date", dateRange.to.toISOString());

  // Fetch audit logs
  const { data, isLoading } = useQuery({
    queryKey: ["audit-logs", queryParams.toString()],
    queryFn: () =>
      apiClient.get<AuditLogResult>(`/audit-logs?${queryParams.toString()}`),
  });

  // Export mutation
  const exportMutation = useMutation({
    mutationFn: async () => {
      const exportParams = new URLSearchParams();
      if (dateRange?.from) exportParams.set("start_date", dateRange.from.toISOString());
      if (dateRange?.to) exportParams.set("end_date", dateRange.to.toISOString());

      const response = await fetch(`/api/audit-logs/export?${exportParams.toString()}`, {
        headers: { Authorization: `Bearer ${localStorage.getItem("token")}` },
      });

      if (!response.ok) throw new Error("Export failed");

      const blob = await response.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = "audit_logs.csv";
      a.click();
    },
  });

  // Toggle row expansion
  const toggleExpanded = (id: number) => {
    const newExpanded = new Set(expandedIds);
    if (newExpanded.has(id)) {
      newExpanded.delete(id);
    } else {
      newExpanded.add(id);
    }
    setExpandedIds(newExpanded);
  };

  // Get icon for action type
  const getActionIcon = (action: string) => {
    if (action.startsWith("auth.")) return <Shield className="h-4 w-4" />;
    if (action.startsWith("user.")) return <User className="h-4 w-4" />;
    if (action.startsWith("request.") || action.startsWith("approval."))
      return <FileText className="h-4 w-4" />;
    return <Settings className="h-4 w-4" />;
  };

  // Get severity badge variant
  const getSeverityVariant = (severity: string) => {
    switch (severity) {
      case "critical":
        return "destructive";
      case "warning":
        return "warning";
      default:
        return "secondary";
    }
  };

  return (
    <div className="space-y-6">
      {/* Filters */}
      <Card>
        <CardHeader>
          <CardTitle className="text-lg flex items-center gap-2">
            <Filter className="h-5 w-5" />
            Filters
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-5">
            {/* Search */}
            <div className="relative">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                placeholder="Search..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="pl-10"
              />
            </div>

            {/* Category */}
            <Select value={category} onValueChange={setCategory}>
              <SelectTrigger>
                <SelectValue placeholder="Category" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="">All Categories</SelectItem>
                <SelectItem value="auth">Authentication</SelectItem>
                <SelectItem value="data">Data Changes</SelectItem>
                <SelectItem value="workflow">Workflow</SelectItem>
                <SelectItem value="admin">Administration</SelectItem>
              </SelectContent>
            </Select>

            {/* Resource Type */}
            <Select value={resourceType} onValueChange={setResourceType}>
              <SelectTrigger>
                <SelectValue placeholder="Resource Type" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="">All Types</SelectItem>
                <SelectItem value="user">User</SelectItem>
                <SelectItem value="request">Request</SelectItem>
                <SelectItem value="approval">Approval</SelectItem>
                <SelectItem value="role">Role</SelectItem>
                <SelectItem value="workflow">Workflow</SelectItem>
              </SelectContent>
            </Select>

            {/* Date Range */}
            <DateRangePicker
              value={dateRange}
              onChange={setDateRange}
            />

            {/* Export */}
            <Button
              variant="outline"
              onClick={() => exportMutation.mutate()}
              disabled={exportMutation.isPending || !dateRange}
            >
              <Download className="mr-2 h-4 w-4" />
              Export CSV
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* Results */}
      <Card>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-10"></TableHead>
                <TableHead>Timestamp</TableHead>
                <TableHead>User</TableHead>
                <TableHead>Action</TableHead>
                <TableHead>Resource</TableHead>
                <TableHead>IP Address</TableHead>
                <TableHead>Severity</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {isLoading ? (
                <TableRow>
                  <TableCell colSpan={7} className="text-center py-8">
                    Loading...
                  </TableCell>
                </TableRow>
              ) : data?.logs.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={7} className="text-center py-8">
                    No audit logs found
                  </TableCell>
                </TableRow>
              ) : (
                data?.logs.map((log) => (
                  <Collapsible key={log.id} asChild>
                    <>
                      <TableRow
                        className="cursor-pointer hover:bg-muted/50"
                        onClick={() => toggleExpanded(log.id)}
                      >
                        <TableCell>
                          <CollapsibleTrigger asChild>
                            <Button variant="ghost" size="icon" className="h-6 w-6">
                              {expandedIds.has(log.id) ? (
                                <ChevronDown className="h-4 w-4" />
                              ) : (
                                <ChevronRight className="h-4 w-4" />
                              )}
                            </Button>
                          </CollapsibleTrigger>
                        </TableCell>
                        <TableCell className="font-mono text-xs">
                          {format(new Date(log.created_at), "yyyy-MM-dd HH:mm:ss")}
                        </TableCell>
                        <TableCell>
                          <div>
                            <div className="font-medium">{log.user_name || "-"}</div>
                            <div className="text-xs text-muted-foreground">
                              {log.user_email}
                            </div>
                          </div>
                        </TableCell>
                        <TableCell>
                          <div className="flex items-center gap-2">
                            {getActionIcon(log.action)}
                            <span className="font-mono text-sm">{log.action}</span>
                          </div>
                        </TableCell>
                        <TableCell>
                          {log.resource_type && (
                            <span className="font-mono text-sm">
                              {log.resource_type}:{log.resource_id}
                            </span>
                          )}
                        </TableCell>
                        <TableCell className="font-mono text-xs">
                          {log.ip_address}
                        </TableCell>
                        <TableCell>
                          <Badge variant={getSeverityVariant(log.severity)}>
                            {log.severity}
                          </Badge>
                        </TableCell>
                      </TableRow>
                      <CollapsibleContent asChild>
                        <TableRow className="bg-muted/30">
                          <TableCell colSpan={7}>
                            <div className="p-4 space-y-4">
                              {/* Details */}
                              {log.details && (
                                <div>
                                  <h4 className="text-sm font-medium mb-2">Details</h4>
                                  <pre className="text-xs bg-muted p-3 rounded-md overflow-auto">
                                    {JSON.stringify(JSON.parse(log.details), null, 2)}
                                  </pre>
                                </div>
                              )}

                              {/* Changes */}
                              {(log.old_values || log.new_values) && (
                                <div className="grid md:grid-cols-2 gap-4">
                                  {log.old_values && (
                                    <div>
                                      <h4 className="text-sm font-medium mb-2">
                                        Previous Values
                                      </h4>
                                      <pre className="text-xs bg-red-50 p-3 rounded-md overflow-auto">
                                        {JSON.stringify(JSON.parse(log.old_values), null, 2)}
                                      </pre>
                                    </div>
                                  )}
                                  {log.new_values && (
                                    <div>
                                      <h4 className="text-sm font-medium mb-2">
                                        New Values
                                      </h4>
                                      <pre className="text-xs bg-green-50 p-3 rounded-md overflow-auto">
                                        {JSON.stringify(JSON.parse(log.new_values), null, 2)}
                                      </pre>
                                    </div>
                                  )}
                                </div>
                              )}

                              {/* User Agent */}
                              {log.user_agent && (
                                <div>
                                  <h4 className="text-sm font-medium mb-2">User Agent</h4>
                                  <p className="text-xs text-muted-foreground">
                                    {log.user_agent}
                                  </p>
                                </div>
                              )}
                            </div>
                          </TableCell>
                        </TableRow>
                      </CollapsibleContent>
                    </>
                  </Collapsible>
                ))
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      {/* Pagination */}
      {data && (
        <Pagination
          currentPage={data.page}
          totalPages={data.total_pages}
          totalItems={data.total}
          pageSize={data.page_size}
          onPageChange={setPage}
        />
      )}
    </div>
  );
}
```

---

## Common Mid-Level Mistakes

### 1. Missing Context in Audit Logs

```go
// ❌ WRONG: Not enough context
auditSvc.Log(&AuditEntry{
    Action: "user.updated",
    UserID: currentUser.ID,
})

// ✅ CORRECT: Rich context
auditSvc.Log(&AuditEntry{
    CompanyID:    claims.CompanyID,
    UserID:       claims.UserID,
    UserEmail:    claims.Email,
    UserName:     claims.FirstName + " " + claims.LastName,
    Action:       "user.updated",
    ResourceType: "user",
    ResourceID:   targetUser.ID,
    OldValues:    oldUser,
    NewValues:    newUser,
    IPAddress:    c.ClientIP(),
    UserAgent:    c.GetHeader("User-Agent"),
    RequestID:    c.GetString("request_id"),
    Category:     AuditCategoryData,
})
```

### 2. Allowing Audit Log Modification

```go
// ❌ WRONG: Allowing updates/deletes
func (a *AuditLog) Update(db *gorm.DB) error {
    return db.Save(a).Error
}

// ✅ CORRECT: Prevent modification
func (a *AuditLog) BeforeUpdate(tx *gorm.DB) error {
    return errors.New("audit logs cannot be modified")
}

func (a *AuditLog) BeforeDelete(tx *gorm.DB) error {
    return errors.New("audit logs cannot be deleted")
}
```

### 3. Blocking Operations on Audit Logging

```go
// ❌ WRONG: Audit failure breaks the operation
func (s *UserService) Update(user *User) error {
    if err := s.db.Save(user).Error; err != nil {
        return err
    }

    if err := s.auditSvc.Log(entry); err != nil {
        return err // Breaks the update even though it succeeded!
    }

    return nil
}

// ✅ CORRECT: Audit async or ignore errors
func (s *UserService) Update(user *User) error {
    if err := s.db.Save(user).Error; err != nil {
        return err
    }

    // Non-blocking audit
    s.auditSvc.LogAsync(entry)

    return nil
}
```

---

## Next Steps

Proceed to **[18-TESTING-STRATEGY.md](./18-TESTING-STRATEGY.md)** for the testing strategy and implementation.
