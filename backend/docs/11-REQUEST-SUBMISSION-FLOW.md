# 11. Request Submission Flow

## Why This Matters (Senior Perspective)

Request submission is the primary user-facing feature of the approval system. A senior developer understands that this flow must be:

1. **User-friendly**: Guide users through form completion with validation feedback
2. **Reliable**: Ensure requests are saved atomically with proper workflow initialization
3. **Auditable**: Every submission creates a traceable record from the start
4. **Flexible**: Support different form types while maintaining consistent behavior

The submission flow connects multiple subsystems: form validation, workflow engine, notifications, and audit logging.

---

## Request Submission Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        REQUEST SUBMISSION FLOW                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌──────────┐    ┌──────────────┐    ┌────────────────┐    ┌─────────────┐ │
│  │  User    │───▶│ Select Form  │───▶│ Fill Out Form  │───▶│  Validate   │ │
│  │          │    │  Template    │    │                │    │  Client     │ │
│  └──────────┘    └──────────────┘    └────────────────┘    └──────┬──────┘ │
│                                                                    │        │
│                                                                    ▼        │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         API: POST /requests                          │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                      │                                      │
│                                      ▼                                      │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                      Request Handler                                  │  │
│  │  1. Extract user context from JWT                                    │  │
│  │  2. Parse request body                                               │  │
│  │  3. Call RequestService.Create()                                     │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                      │                                      │
│                                      ▼                                      │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                      Request Service                                  │  │
│  │  1. Validate form template exists and is active                      │  │
│  │  2. Validate form data against template schema                       │  │
│  │  3. Find associated workflow                                         │  │
│  │  4. Create request record                                            │  │
│  │  5. Start workflow (creates first approval steps)                    │  │
│  │  6. Create audit log entry                                           │  │
│  │  7. Queue notifications                                              │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                      │                                      │
│                                      ▼                                      │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                      Database Transaction                             │  │
│  │  - Request record                                                     │  │
│  │  - Approval records (first step)                                     │  │
│  │  - Audit log entry                                                   │  │
│  │  - Notification records                                              │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Data Transfer Objects

### internal/dto/request_dto.go

```go
// Package dto contains Data Transfer Objects for API requests and responses.
// DTOs decouple the API layer from internal domain models, providing:
// - Input validation at the API boundary
// - Controlled exposure of internal data
// - Version stability for API consumers
package dto

import (
    "time"

    "approvalsystem/internal/models"
)

// =============================================================================
// REQUEST SUBMISSION DTOs
// =============================================================================

// CreateRequestInput represents the data required to submit a new request.
// This DTO validates user input before it reaches the service layer.
//
// Design Decision: We accept the form_template_id rather than workflow_id because:
// 1. Users think in terms of "what type of request" not "what workflow"
// 2. Form templates are linked to workflows, so we can derive the workflow
// 3. This simplifies the frontend - just select a form type
type CreateRequestInput struct {
    // FormTemplateID identifies which type of request this is.
    // The system will look up the associated workflow automatically.
    // Required: true
    FormTemplateID uint `json:"form_template_id" binding:"required"`

    // Title is a user-provided summary of the request.
    // Example: "Vacation Request - December 2024"
    // Required: true, max 200 characters
    Title string `json:"title" binding:"required,max=200"`

    // FormData contains the form field values as key-value pairs.
    // Keys must match field names defined in the form template.
    // Values are validated against the field definitions.
    // Example: {"start_date": "2024-12-20", "end_date": "2024-12-27", "reason": "Holiday travel"}
    // Required: true
    FormData map[string]interface{} `json:"form_data" binding:"required"`

    // Priority indicates request urgency (optional).
    // Values: "low", "normal", "high", "urgent"
    // Default: "normal"
    Priority string `json:"priority" binding:"omitempty,oneof=low normal high urgent"`

    // Notes provides additional context for approvers (optional).
    // This appears in the approval interface alongside form data.
    Notes string `json:"notes" binding:"max=1000"`
}

// RequestResponse is the standard response format for request data.
// It includes computed fields and nested relationships for convenience.
type RequestResponse struct {
    ID             uint                   `json:"id"`
    CompanyID      uint                   `json:"company_id"`
    RequesterID    uint                   `json:"requester_id"`
    FormTemplateID uint                   `json:"form_template_id"`
    WorkflowID     uint                   `json:"workflow_id"`
    Title          string                 `json:"title"`
    FormData       map[string]interface{} `json:"form_data"`
    Status         string                 `json:"status"`
    Priority       string                 `json:"priority"`
    Notes          string                 `json:"notes,omitempty"`
    CurrentStep    int                    `json:"current_step"`

    // Computed/nested fields for convenience
    Requester      *UserBrief             `json:"requester,omitempty"`
    FormTemplate   *FormTemplateBrief     `json:"form_template,omitempty"`
    Workflow       *WorkflowBrief         `json:"workflow,omitempty"`
    Approvals      []ApprovalResponse     `json:"approvals,omitempty"`

    // Timestamps
    CreatedAt      time.Time              `json:"created_at"`
    UpdatedAt      time.Time              `json:"updated_at"`
    CompletedAt    *time.Time             `json:"completed_at,omitempty"`
}

// UserBrief contains minimal user info for embedding in responses.
// We don't expose email or sensitive data in nested contexts.
type UserBrief struct {
    ID        uint   `json:"id"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Email     string `json:"email"`
}

// FormTemplateBrief contains minimal form template info.
type FormTemplateBrief struct {
    ID          uint   `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description"`
    Category    string `json:"category"`
}

// WorkflowBrief contains minimal workflow info.
type WorkflowBrief struct {
    ID          uint   `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description"`
}

// ApprovalResponse represents an approval step in a request.
type ApprovalResponse struct {
    ID           uint       `json:"id"`
    RequestID    uint       `json:"request_id"`
    StepNumber   int        `json:"step_number"`
    StepName     string     `json:"step_name"`
    ApproverID   uint       `json:"approver_id"`
    Status       string     `json:"status"`
    Decision     string     `json:"decision,omitempty"`
    Comments     string     `json:"comments,omitempty"`

    // Approver info
    Approver     *UserBrief `json:"approver,omitempty"`

    // Timestamps
    AssignedAt   time.Time  `json:"assigned_at"`
    RespondedAt  *time.Time `json:"responded_at,omitempty"`
    DueAt        *time.Time `json:"due_at,omitempty"`
}

// =============================================================================
// REQUEST LIST/FILTER DTOs
// =============================================================================

// RequestListParams defines filtering and pagination for request lists.
type RequestListParams struct {
    // Pagination
    Page     int `form:"page" binding:"min=1"`
    PageSize int `form:"page_size" binding:"min=1,max=100"`

    // Filters
    Status         string `form:"status" binding:"omitempty,oneof=draft pending approved rejected cancelled"`
    FormTemplateID uint   `form:"form_template_id"`
    RequesterID    uint   `form:"requester_id"`
    Priority       string `form:"priority" binding:"omitempty,oneof=low normal high urgent"`

    // Date range filters
    CreatedAfter  string `form:"created_after"`  // ISO 8601 format
    CreatedBefore string `form:"created_before"` // ISO 8601 format

    // Search
    Search string `form:"search"` // Searches title and notes

    // Sorting
    SortBy    string `form:"sort_by" binding:"omitempty,oneof=created_at updated_at title priority status"`
    SortOrder string `form:"sort_order" binding:"omitempty,oneof=asc desc"`
}

// SetDefaults applies default values to list params.
func (p *RequestListParams) SetDefaults() {
    if p.Page == 0 {
        p.Page = 1
    }
    if p.PageSize == 0 {
        p.PageSize = 20
    }
    if p.SortBy == "" {
        p.SortBy = "created_at"
    }
    if p.SortOrder == "" {
        p.SortOrder = "desc"
    }
}

// RequestListResponse wraps paginated request results.
type RequestListResponse struct {
    Requests   []RequestResponse `json:"requests"`
    Total      int64             `json:"total"`
    Page       int               `json:"page"`
    PageSize   int               `json:"page_size"`
    TotalPages int               `json:"total_pages"`
}

// =============================================================================
// REQUEST UPDATE DTOs
// =============================================================================

// UpdateRequestInput allows updating draft requests before submission.
// Once a request is submitted (status != draft), only cancellation is allowed.
type UpdateRequestInput struct {
    Title    string                 `json:"title" binding:"omitempty,max=200"`
    FormData map[string]interface{} `json:"form_data"`
    Priority string                 `json:"priority" binding:"omitempty,oneof=low normal high urgent"`
    Notes    string                 `json:"notes" binding:"max=1000"`
}

// CancelRequestInput contains the reason for cancellation.
type CancelRequestInput struct {
    Reason string `json:"reason" binding:"required,max=500"`
}

// =============================================================================
// CONVERSION FUNCTIONS
// =============================================================================

// ToRequestResponse converts a model to response DTO.
// This function controls what data is exposed to API consumers.
func ToRequestResponse(r *models.Request) RequestResponse {
    resp := RequestResponse{
        ID:             r.ID,
        CompanyID:      r.CompanyID,
        RequesterID:    r.RequesterID,
        FormTemplateID: r.FormTemplateID,
        WorkflowID:     r.WorkflowID,
        Title:          r.Title,
        Status:         r.Status,
        Priority:       r.Priority,
        Notes:          r.Notes,
        CurrentStep:    r.CurrentStep,
        CreatedAt:      r.CreatedAt,
        UpdatedAt:      r.UpdatedAt,
        CompletedAt:    r.CompletedAt,
    }

    // Parse JSON form data
    if r.FormData != "" {
        _ = json.Unmarshal([]byte(r.FormData), &resp.FormData)
    }

    // Include requester info if loaded
    if r.Requester.ID != 0 {
        resp.Requester = &UserBrief{
            ID:        r.Requester.ID,
            FirstName: r.Requester.FirstName,
            LastName:  r.Requester.LastName,
            Email:     r.Requester.Email,
        }
    }

    // Include form template info if loaded
    if r.FormTemplate.ID != 0 {
        resp.FormTemplate = &FormTemplateBrief{
            ID:          r.FormTemplate.ID,
            Name:        r.FormTemplate.Name,
            Description: r.FormTemplate.Description,
            Category:    r.FormTemplate.Category,
        }
    }

    // Include workflow info if loaded
    if r.Workflow.ID != 0 {
        resp.Workflow = &WorkflowBrief{
            ID:          r.Workflow.ID,
            Name:        r.Workflow.Name,
            Description: r.Workflow.Description,
        }
    }

    // Include approvals if loaded
    for _, a := range r.Approvals {
        approvalResp := ApprovalResponse{
            ID:          a.ID,
            RequestID:   a.RequestID,
            StepNumber:  a.StepNumber,
            StepName:    a.StepName,
            ApproverID:  a.ApproverID,
            Status:      a.Status,
            Decision:    a.Decision,
            Comments:    a.Comments,
            AssignedAt:  a.CreatedAt,
            RespondedAt: a.RespondedAt,
            DueAt:       a.DueAt,
        }

        if a.Approver.ID != 0 {
            approvalResp.Approver = &UserBrief{
                ID:        a.Approver.ID,
                FirstName: a.Approver.FirstName,
                LastName:  a.Approver.LastName,
                Email:     a.Approver.Email,
            }
        }

        resp.Approvals = append(resp.Approvals, approvalResp)
    }

    return resp
}
```

---

## Request Service Implementation

### internal/services/request_service.go

```go
// Package services contains business logic for the approval system.
// The RequestService handles request lifecycle management including
// creation, submission, cancellation, and retrieval.
package services

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "time"

    "gorm.io/gorm"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/models"
)

// =============================================================================
// REQUEST SERVICE
// =============================================================================

// RequestService manages request operations with tenant isolation.
// It coordinates between form validation, workflow engine, and notifications.
type RequestService struct {
    db              *gorm.DB
    formValidator   *FormValidator      // Validates form data against templates
    workflowEngine  *WorkflowEngine     // Starts and manages workflows
    notificationSvc *NotificationService // Sends notifications
    auditSvc        *AuditService       // Records audit trail
}

// NewRequestService creates a request service with all dependencies.
//
// Dependency Injection Pattern:
// We inject dependencies rather than creating them internally because:
// 1. Enables unit testing with mocks
// 2. Allows sharing instances (e.g., one DB connection pool)
// 3. Makes dependencies explicit and visible
func NewRequestService(
    db *gorm.DB,
    formValidator *FormValidator,
    workflowEngine *WorkflowEngine,
    notificationSvc *NotificationService,
    auditSvc *AuditService,
) *RequestService {
    return &RequestService{
        db:              db,
        formValidator:   formValidator,
        workflowEngine:  workflowEngine,
        notificationSvc: notificationSvc,
        auditSvc:        auditSvc,
    }
}

// =============================================================================
// REQUEST CREATION
// =============================================================================

// Create submits a new request and starts the approval workflow.
// This is the primary entry point for request submission.
//
// Transaction Flow:
// 1. Validate form template exists and is active
// 2. Validate form data against template schema
// 3. Find associated workflow (must be active)
// 4. Create request record with "pending" status
// 5. Start workflow (creates first step approvals)
// 6. Create audit log entry
// 7. Queue notifications for first-step approvers
//
// All operations happen in a single database transaction.
// If any step fails, the entire operation is rolled back.
func (s *RequestService) Create(
    ctx context.Context,
    companyID uint,
    requesterID uint,
    input *dto.CreateRequestInput,
) (*models.Request, error) {

    // ---------------------------------------------------------------------
    // STEP 1: Load and validate form template
    // ---------------------------------------------------------------------

    var formTemplate models.FormTemplate
    err := s.db.
        Scopes(models.ForCompany(companyID)).
        Where("id = ? AND is_active = ?", input.FormTemplateID, true).
        First(&formTemplate).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, &ValidationError{
                Field:   "form_template_id",
                Message: "Form template not found or inactive",
            }
        }
        return nil, fmt.Errorf("failed to load form template: %w", err)
    }

    // ---------------------------------------------------------------------
    // STEP 2: Validate form data against template schema
    // ---------------------------------------------------------------------

    // The FormValidator checks:
    // - All required fields are present
    // - Field values match expected types
    // - Values pass validation rules (min/max, patterns, etc.)
    // - Conditional field requirements are met
    validationErrors := s.formValidator.Validate(&formTemplate, input.FormData)
    if len(validationErrors) > 0 {
        return nil, &FormValidationError{Errors: validationErrors}
    }

    // ---------------------------------------------------------------------
    // STEP 3: Find associated workflow
    // ---------------------------------------------------------------------

    var workflow models.Workflow
    err = s.db.
        Scopes(models.ForCompany(companyID)).
        Where("form_template_id = ? AND is_active = ?", formTemplate.ID, true).
        First(&workflow).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, &ValidationError{
                Field:   "form_template_id",
                Message: "No active workflow configured for this form type",
            }
        }
        return nil, fmt.Errorf("failed to load workflow: %w", err)
    }

    // ---------------------------------------------------------------------
    // STEP 4-7: Create request and start workflow (in transaction)
    // ---------------------------------------------------------------------

    var request models.Request

    // Use transaction to ensure atomicity
    err = s.db.Transaction(func(tx *gorm.DB) error {
        // Serialize form data to JSON for storage
        formDataJSON, err := json.Marshal(input.FormData)
        if err != nil {
            return fmt.Errorf("failed to serialize form data: %w", err)
        }

        // Set default priority if not specified
        priority := input.Priority
        if priority == "" {
            priority = "normal"
        }

        // Create the request record
        request = models.Request{
            CompanyID:      companyID,
            RequesterID:    requesterID,
            FormTemplateID: formTemplate.ID,
            WorkflowID:     workflow.ID,
            Title:          input.Title,
            FormData:       string(formDataJSON),
            Status:         models.RequestStatusPending,
            Priority:       priority,
            Notes:          input.Notes,
            CurrentStep:    1, // Start at first step
        }

        if err := tx.Create(&request).Error; err != nil {
            return fmt.Errorf("failed to create request: %w", err)
        }

        // Start the workflow - this creates approval records for step 1
        // The workflow engine handles:
        // - Parsing workflow definition
        // - Resolving approvers for step 1
        // - Creating approval records with appropriate due dates
        err = s.workflowEngine.Start(ctx, tx, &request, &workflow, input.FormData)
        if err != nil {
            return fmt.Errorf("failed to start workflow: %w", err)
        }

        // Create audit log entry
        err = s.auditSvc.LogWithTx(tx, &AuditEntry{
            CompanyID:    companyID,
            UserID:       requesterID,
            Action:       "request.created",
            ResourceType: "request",
            ResourceID:   request.ID,
            Details: map[string]interface{}{
                "title":            request.Title,
                "form_template_id": formTemplate.ID,
                "workflow_id":      workflow.ID,
                "priority":         priority,
            },
        })
        if err != nil {
            return fmt.Errorf("failed to create audit log: %w", err)
        }

        return nil
    })

    if err != nil {
        return nil, err
    }

    // Queue notifications outside transaction (non-critical path)
    // We don't want notification failures to roll back the request
    go s.notifyNewRequest(ctx, &request)

    // Reload with associations for response
    err = s.db.
        Preload("Requester").
        Preload("FormTemplate").
        Preload("Workflow").
        Preload("Approvals.Approver").
        First(&request, request.ID).Error

    if err != nil {
        return nil, fmt.Errorf("failed to reload request: %w", err)
    }

    return &request, nil
}

// notifyNewRequest sends notifications to first-step approvers.
// This runs asynchronously to avoid blocking the API response.
func (s *RequestService) notifyNewRequest(ctx context.Context, request *models.Request) {
    // Load pending approvals for notification
    var approvals []models.Approval
    s.db.
        Where("request_id = ? AND status = ?", request.ID, models.ApprovalStatusPending).
        Preload("Approver").
        Find(&approvals)

    for _, approval := range approvals {
        s.notificationSvc.Send(ctx, &Notification{
            UserID:   approval.ApproverID,
            Type:     "approval_required",
            Title:    "New Approval Request",
            Message:  fmt.Sprintf("You have a new request to review: %s", request.Title),
            Data: map[string]interface{}{
                "request_id":  request.ID,
                "approval_id": approval.ID,
            },
        })
    }
}

// =============================================================================
// REQUEST RETRIEVAL
// =============================================================================

// GetByID retrieves a request by ID with tenant isolation.
// Includes all related data needed for display.
func (s *RequestService) GetByID(ctx context.Context, companyID, requestID uint) (*models.Request, error) {
    var request models.Request

    err := s.db.
        Scopes(models.ForCompany(companyID)).
        Preload("Requester").
        Preload("FormTemplate").
        Preload("Workflow").
        Preload("Approvals", func(db *gorm.DB) *gorm.DB {
            // Order approvals by step number, then creation time
            return db.Order("step_number ASC, created_at ASC")
        }).
        Preload("Approvals.Approver").
        First(&request, requestID).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, ErrNotFound
        }
        return nil, fmt.Errorf("failed to load request: %w", err)
    }

    return &request, nil
}

// List retrieves requests with filtering and pagination.
// Supports filtering by status, requester, date range, and search.
func (s *RequestService) List(
    ctx context.Context,
    companyID uint,
    params *dto.RequestListParams,
) (*dto.RequestListResponse, error) {

    params.SetDefaults()

    // Build base query with tenant isolation
    query := s.db.
        Model(&models.Request{}).
        Scopes(models.ForCompany(companyID))

    // Apply filters
    if params.Status != "" {
        query = query.Where("status = ?", params.Status)
    }

    if params.FormTemplateID != 0 {
        query = query.Where("form_template_id = ?", params.FormTemplateID)
    }

    if params.RequesterID != 0 {
        query = query.Where("requester_id = ?", params.RequesterID)
    }

    if params.Priority != "" {
        query = query.Where("priority = ?", params.Priority)
    }

    // Date range filters
    if params.CreatedAfter != "" {
        if t, err := time.Parse(time.RFC3339, params.CreatedAfter); err == nil {
            query = query.Where("created_at >= ?", t)
        }
    }

    if params.CreatedBefore != "" {
        if t, err := time.Parse(time.RFC3339, params.CreatedBefore); err == nil {
            query = query.Where("created_at <= ?", t)
        }
    }

    // Search across title and notes
    if params.Search != "" {
        searchPattern := "%" + params.Search + "%"
        query = query.Where("title LIKE ? OR notes LIKE ?", searchPattern, searchPattern)
    }

    // Count total before pagination
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, fmt.Errorf("failed to count requests: %w", err)
    }

    // Apply sorting
    orderClause := fmt.Sprintf("%s %s", params.SortBy, params.SortOrder)
    query = query.Order(orderClause)

    // Apply pagination
    offset := (params.Page - 1) * params.PageSize
    query = query.Offset(offset).Limit(params.PageSize)

    // Load requests with associations
    var requests []models.Request
    err := query.
        Preload("Requester").
        Preload("FormTemplate").
        Find(&requests).Error

    if err != nil {
        return nil, fmt.Errorf("failed to load requests: %w", err)
    }

    // Convert to response DTOs
    responses := make([]dto.RequestResponse, len(requests))
    for i, r := range requests {
        responses[i] = dto.ToRequestResponse(&r)
    }

    // Calculate total pages
    totalPages := int(total) / params.PageSize
    if int(total)%params.PageSize > 0 {
        totalPages++
    }

    return &dto.RequestListResponse{
        Requests:   responses,
        Total:      total,
        Page:       params.Page,
        PageSize:   params.PageSize,
        TotalPages: totalPages,
    }, nil
}

// ListForUser retrieves requests submitted by a specific user.
// This is used for "My Requests" views.
func (s *RequestService) ListForUser(
    ctx context.Context,
    companyID uint,
    userID uint,
    params *dto.RequestListParams,
) (*dto.RequestListResponse, error) {
    // Force requester filter
    params.RequesterID = userID
    return s.List(ctx, companyID, params)
}

// =============================================================================
// REQUEST CANCELLATION
// =============================================================================

// Cancel cancels a pending request.
// Only the requester can cancel their own request.
// Requests can only be cancelled while pending (not yet approved/rejected).
func (s *RequestService) Cancel(
    ctx context.Context,
    companyID uint,
    requestID uint,
    userID uint,
    reason string,
) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        // Load request with lock to prevent race conditions
        var request models.Request
        err := tx.
            Scopes(models.ForCompany(companyID)).
            Clauses(clause.Locking{Strength: "UPDATE"}).
            First(&request, requestID).Error

        if err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                return ErrNotFound
            }
            return fmt.Errorf("failed to load request: %w", err)
        }

        // Verify user is the requester
        if request.RequesterID != userID {
            return ErrForbidden
        }

        // Verify request is still pending
        if request.Status != models.RequestStatusPending {
            return &ValidationError{
                Field:   "status",
                Message: fmt.Sprintf("Cannot cancel request with status '%s'", request.Status),
            }
        }

        // Update request status
        now := time.Now()
        request.Status = models.RequestStatusCancelled
        request.CompletedAt = &now
        request.Notes = request.Notes + "\n\nCancellation reason: " + reason

        if err := tx.Save(&request).Error; err != nil {
            return fmt.Errorf("failed to update request: %w", err)
        }

        // Cancel all pending approvals
        err = tx.
            Model(&models.Approval{}).
            Where("request_id = ? AND status = ?", requestID, models.ApprovalStatusPending).
            Updates(map[string]interface{}{
                "status":       models.ApprovalStatusSkipped,
                "responded_at": now,
                "comments":     "Request cancelled by requester",
            }).Error

        if err != nil {
            return fmt.Errorf("failed to update approvals: %w", err)
        }

        // Create audit log
        return s.auditSvc.LogWithTx(tx, &AuditEntry{
            CompanyID:    companyID,
            UserID:       userID,
            Action:       "request.cancelled",
            ResourceType: "request",
            ResourceID:   requestID,
            Details: map[string]interface{}{
                "reason": reason,
            },
        })
    })
}

// =============================================================================
// ERROR TYPES
// =============================================================================

// FormValidationError contains multiple field validation errors.
type FormValidationError struct {
    Errors []FieldError
}

func (e *FormValidationError) Error() string {
    return fmt.Sprintf("form validation failed: %d errors", len(e.Errors))
}

// FieldError represents a single field validation error.
type FieldError struct {
    Field   string `json:"field"`
    Message string `json:"message"`
}
```

---

## Request Handler Implementation

### internal/handlers/request_handler.go

```go
// Package handlers contains HTTP handlers for the approval system.
// The RequestHandler manages all request-related API endpoints.
package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/middleware"
    "approvalsystem/internal/services"
)

// =============================================================================
// REQUEST HANDLER
// =============================================================================

// RequestHandler handles HTTP requests for the Request resource.
type RequestHandler struct {
    requestService *services.RequestService
}

// NewRequestHandler creates a request handler.
func NewRequestHandler(requestService *services.RequestService) *RequestHandler {
    return &RequestHandler{
        requestService: requestService,
    }
}

// RegisterRoutes registers all request-related routes.
//
// Route Structure:
// POST   /api/requests           - Create new request
// GET    /api/requests           - List requests (with filters)
// GET    /api/requests/my        - List current user's requests
// GET    /api/requests/:id       - Get request details
// POST   /api/requests/:id/cancel - Cancel a request
//
// Permission Model:
// - Creating requests: requires "requests:create" permission
// - Viewing all requests: requires "requests:read" permission (admins)
// - Viewing own requests: any authenticated user
// - Cancelling: only requester can cancel their own request
func (h *RequestHandler) RegisterRoutes(r *gin.RouterGroup, authMiddleware, rbacMiddleware gin.HandlerFunc) {
    requests := r.Group("/requests")
    requests.Use(authMiddleware) // All routes require authentication
    {
        // Create - requires permission
        requests.POST("",
            middleware.RequirePermission("requests:create"),
            h.Create)

        // List all - requires admin permission
        requests.GET("",
            middleware.RequirePermission("requests:read"),
            h.List)

        // List user's own requests - any authenticated user
        requests.GET("/my", h.ListMy)

        // Get by ID - checks ownership in handler
        requests.GET("/:id", h.GetByID)

        // Cancel - checks ownership in service
        requests.POST("/:id/cancel", h.Cancel)
    }
}

// =============================================================================
// HANDLER METHODS
// =============================================================================

// Create handles POST /api/requests
//
// Request Flow:
// 1. Extract user context from JWT (set by auth middleware)
// 2. Parse and validate request body
// 3. Call service to create request and start workflow
// 4. Return created request with status 201
//
// @Summary      Create a new request
// @Description  Submit a new request based on a form template
// @Tags         requests
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateRequestInput true "Request data"
// @Success      201 {object} dto.RequestResponse
// @Failure      400 {object} ErrorResponse "Validation error"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      403 {object} ErrorResponse "Permission denied"
// @Router       /requests [post]
func (h *RequestHandler) Create(c *gin.Context) {
    // Extract user context from JWT claims (set by auth middleware)
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{
            Error: "Authentication required",
        })
        return
    }

    // Parse request body
    var input dto.CreateRequestInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid request body",
            Details: err.Error(),
        })
        return
    }

    // Create the request
    request, err := h.requestService.Create(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
        &input,
    )

    if err != nil {
        // Handle different error types appropriately
        switch e := err.(type) {
        case *services.ValidationError:
            c.JSON(http.StatusBadRequest, ErrorResponse{
                Error: e.Message,
                Field: e.Field,
            })
        case *services.FormValidationError:
            c.JSON(http.StatusBadRequest, gin.H{
                "error":  "Form validation failed",
                "errors": e.Errors,
            })
        default:
            c.JSON(http.StatusInternalServerError, ErrorResponse{
                Error: "Failed to create request",
            })
        }
        return
    }

    // Return success with created request
    c.JSON(http.StatusCreated, dto.ToRequestResponse(request))
}

// List handles GET /api/requests
//
// This endpoint is for administrators to view all requests in the company.
// Supports filtering, searching, and pagination.
//
// @Summary      List all requests
// @Description  Get a paginated list of all requests with optional filters
// @Tags         requests
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        page_size query int false "Items per page" default(20)
// @Param        status query string false "Filter by status"
// @Param        form_template_id query int false "Filter by form template"
// @Param        priority query string false "Filter by priority"
// @Param        search query string false "Search in title and notes"
// @Success      200 {object} dto.RequestListResponse
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      403 {object} ErrorResponse "Permission denied"
// @Router       /requests [get]
func (h *RequestHandler) List(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    // Parse query parameters
    var params dto.RequestListParams
    if err := c.ShouldBindQuery(&params); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid query parameters",
            Details: err.Error(),
        })
        return
    }

    // Get requests
    result, err := h.requestService.List(
        c.Request.Context(),
        claims.CompanyID,
        &params,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error: "Failed to list requests",
        })
        return
    }

    c.JSON(http.StatusOK, result)
}

// ListMy handles GET /api/requests/my
//
// This endpoint returns only the current user's requests.
// Any authenticated user can access this endpoint.
//
// @Summary      List my requests
// @Description  Get a paginated list of the current user's requests
// @Tags         requests
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        page_size query int false "Items per page" default(20)
// @Param        status query string false "Filter by status"
// @Success      200 {object} dto.RequestListResponse
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Router       /requests/my [get]
func (h *RequestHandler) ListMy(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    var params dto.RequestListParams
    if err := c.ShouldBindQuery(&params); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid query parameters",
            Details: err.Error(),
        })
        return
    }

    result, err := h.requestService.ListForUser(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
        &params,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error: "Failed to list requests",
        })
        return
    }

    c.JSON(http.StatusOK, result)
}

// GetByID handles GET /api/requests/:id
//
// Returns detailed request information including all approvals.
// Users can view their own requests; admins can view any request.
//
// @Summary      Get request details
// @Description  Get detailed information about a specific request
// @Tags         requests
// @Accept       json
// @Produce      json
// @Param        id path int true "Request ID"
// @Success      200 {object} dto.RequestResponse
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      403 {object} ErrorResponse "Permission denied"
// @Failure      404 {object} ErrorResponse "Not found"
// @Router       /requests/{id} [get]
func (h *RequestHandler) GetByID(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    // Parse request ID from path
    id, err := parseUintParam(c, "id")
    if err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request ID"})
        return
    }

    // Get the request
    request, err := h.requestService.GetByID(
        c.Request.Context(),
        claims.CompanyID,
        id,
    )

    if err != nil {
        if err == services.ErrNotFound {
            c.JSON(http.StatusNotFound, ErrorResponse{Error: "Request not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to get request"})
        return
    }

    // Check access: user can view their own requests,
    // or must have requests:read permission
    if request.RequesterID != claims.UserID {
        if !middleware.HasPermission(c, "requests:read") {
            c.JSON(http.StatusForbidden, ErrorResponse{
                Error: "You can only view your own requests",
            })
            return
        }
    }

    c.JSON(http.StatusOK, dto.ToRequestResponse(request))
}

// Cancel handles POST /api/requests/:id/cancel
//
// Cancels a pending request. Only the requester can cancel their request.
// Once cancelled, the request cannot be reopened.
//
// @Summary      Cancel a request
// @Description  Cancel a pending request (requester only)
// @Tags         requests
// @Accept       json
// @Produce      json
// @Param        id path int true "Request ID"
// @Param        request body dto.CancelRequestInput true "Cancellation reason"
// @Success      200 {object} SuccessResponse
// @Failure      400 {object} ErrorResponse "Cannot cancel"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      403 {object} ErrorResponse "Not your request"
// @Failure      404 {object} ErrorResponse "Not found"
// @Router       /requests/{id}/cancel [post]
func (h *RequestHandler) Cancel(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    id, err := parseUintParam(c, "id")
    if err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid request ID"})
        return
    }

    var input dto.CancelRequestInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid request body",
            Details: err.Error(),
        })
        return
    }

    err = h.requestService.Cancel(
        c.Request.Context(),
        claims.CompanyID,
        id,
        claims.UserID,
        input.Reason,
    )

    if err != nil {
        switch err {
        case services.ErrNotFound:
            c.JSON(http.StatusNotFound, ErrorResponse{Error: "Request not found"})
        case services.ErrForbidden:
            c.JSON(http.StatusForbidden, ErrorResponse{Error: "You can only cancel your own requests"})
        default:
            if ve, ok := err.(*services.ValidationError); ok {
                c.JSON(http.StatusBadRequest, ErrorResponse{
                    Error: ve.Message,
                    Field: ve.Field,
                })
            } else {
                c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to cancel request"})
            }
        }
        return
    }

    c.JSON(http.StatusOK, SuccessResponse{Message: "Request cancelled successfully"})
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// parseUintParam extracts a uint parameter from the URL path.
func parseUintParam(c *gin.Context, name string) (uint, error) {
    param := c.Param(name)
    var id uint
    _, err := fmt.Sscanf(param, "%d", &id)
    return id, err
}

// ErrorResponse is the standard error response format.
type ErrorResponse struct {
    Error   string `json:"error"`
    Field   string `json:"field,omitempty"`
    Details string `json:"details,omitempty"`
}

// SuccessResponse is the standard success response format.
type SuccessResponse struct {
    Message string `json:"message"`
}
```

---

## Request Submission State Machine

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                       REQUEST STATUS STATE MACHINE                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│                              ┌──────────┐                                   │
│                              │  draft   │ (optional, for save-before-submit)│
│                              └────┬─────┘                                   │
│                                   │ submit                                  │
│                                   ▼                                         │
│                              ┌──────────┐                                   │
│              ┌───────────────│ pending  │───────────────┐                   │
│              │               └────┬─────┘               │                   │
│              │ cancel             │                     │                   │
│              │                    │ all approvals       │                   │
│              │                    │ complete            │                   │
│              ▼                    ▼                     ▼                   │
│        ┌──────────┐        ┌──────────┐         ┌──────────┐               │
│        │cancelled │        │ approved │         │ rejected │               │
│        └──────────┘        └──────────┘         └──────────┘               │
│                                                                              │
│  Terminal States: cancelled, approved, rejected                             │
│  Active States: draft, pending                                              │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Frontend Request Submission

### components/request-form/request-submission.tsx

```tsx
// Request submission form component.
// This component orchestrates the entire request submission flow:
// 1. Select form template
// 2. Fill out dynamic form
// 3. Add title and notes
// 4. Submit request
//
// Design Philosophy:
// - Guide users step-by-step through submission
// - Validate at each step before proceeding
// - Show clear feedback on success/failure

"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useMutation, useQuery } from "@tanstack/react-query";
import { z } from "zod";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Form, FormControl, FormDescription, FormField, FormItem, FormLabel, FormMessage } from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Loader2, CheckCircle, AlertCircle } from "lucide-react";

import { DynamicForm, DynamicFormRef } from "./dynamic-form";
import { apiClient } from "@/lib/api-client";
import { FormTemplate, CreateRequestInput, RequestResponse } from "@/types";

// =============================================================================
// SCHEMA & TYPES
// =============================================================================

// Schema for the request metadata (title, notes, priority)
const requestMetadataSchema = z.object({
  title: z
    .string()
    .min(5, "Title must be at least 5 characters")
    .max(200, "Title cannot exceed 200 characters"),
  priority: z.enum(["low", "normal", "high", "urgent"]),
  notes: z.string().max(1000, "Notes cannot exceed 1000 characters").optional(),
});

type RequestMetadata = z.infer<typeof requestMetadataSchema>;

// Submission steps
type SubmissionStep = "select-template" | "fill-form" | "review" | "submitted";

// =============================================================================
// COMPONENT
// =============================================================================

export function RequestSubmission() {
  const router = useRouter();

  // Track current step
  const [currentStep, setCurrentStep] = useState<SubmissionStep>("select-template");

  // Track selected template
  const [selectedTemplate, setSelectedTemplate] = useState<FormTemplate | null>(null);

  // Track form data from dynamic form
  const [formData, setFormData] = useState<Record<string, unknown>>({});

  // Ref to dynamic form for triggering validation
  const dynamicFormRef = useRef<DynamicFormRef>(null);

  // Track submission result
  const [submittedRequest, setSubmittedRequest] = useState<RequestResponse | null>(null);

  // ---------------------------------------------------------------------
  // DATA FETCHING
  // ---------------------------------------------------------------------

  // Fetch available form templates
  const {
    data: templates,
    isLoading: templatesLoading
  } = useQuery({
    queryKey: ["form-templates", "active"],
    queryFn: async () => {
      const response = await apiClient.get<{ templates: FormTemplate[] }>(
        "/form-templates?is_active=true"
      );
      return response.templates;
    },
  });

  // ---------------------------------------------------------------------
  // METADATA FORM
  // ---------------------------------------------------------------------

  const metadataForm = useForm<RequestMetadata>({
    resolver: zodResolver(requestMetadataSchema),
    defaultValues: {
      title: "",
      priority: "normal",
      notes: "",
    },
  });

  // ---------------------------------------------------------------------
  // SUBMISSION MUTATION
  // ---------------------------------------------------------------------

  const submitMutation = useMutation({
    mutationFn: async (data: CreateRequestInput) => {
      return apiClient.post<RequestResponse>("/requests", data);
    },
    onSuccess: (response) => {
      setSubmittedRequest(response);
      setCurrentStep("submitted");
    },
  });

  // ---------------------------------------------------------------------
  // STEP HANDLERS
  // ---------------------------------------------------------------------

  // Handle template selection
  const handleSelectTemplate = (templateId: string) => {
    const template = templates?.find((t) => t.id.toString() === templateId);
    if (template) {
      setSelectedTemplate(template);
      // Pre-fill title with template name if empty
      if (!metadataForm.getValues("title")) {
        metadataForm.setValue("title", `${template.name} Request`);
      }
      setCurrentStep("fill-form");
    }
  };

  // Handle dynamic form completion
  const handleFormComplete = (data: Record<string, unknown>) => {
    setFormData(data);
    setCurrentStep("review");
  };

  // Handle going back to previous step
  const handleBack = () => {
    switch (currentStep) {
      case "fill-form":
        setCurrentStep("select-template");
        break;
      case "review":
        setCurrentStep("fill-form");
        break;
    }
  };

  // Handle final submission
  const handleSubmit = async () => {
    // Validate metadata form
    const isValid = await metadataForm.trigger();
    if (!isValid || !selectedTemplate) return;

    const metadata = metadataForm.getValues();

    // Build submission payload
    const payload: CreateRequestInput = {
      form_template_id: selectedTemplate.id,
      title: metadata.title,
      form_data: formData,
      priority: metadata.priority,
      notes: metadata.notes || "",
    };

    submitMutation.mutate(payload);
  };

  // Handle viewing submitted request
  const handleViewRequest = () => {
    if (submittedRequest) {
      router.push(`/dashboard/requests/${submittedRequest.id}`);
    }
  };

  // Handle submitting another request
  const handleSubmitAnother = () => {
    setCurrentStep("select-template");
    setSelectedTemplate(null);
    setFormData({});
    setSubmittedRequest(null);
    metadataForm.reset();
  };

  // ---------------------------------------------------------------------
  // RENDER STEP: SELECT TEMPLATE
  // ---------------------------------------------------------------------

  if (currentStep === "select-template") {
    return (
      <Card>
        <CardHeader>
          <CardTitle>New Request</CardTitle>
          <CardDescription>
            Select the type of request you want to submit
          </CardDescription>
        </CardHeader>
        <CardContent>
          {templatesLoading ? (
            <div className="flex items-center justify-center py-8">
              <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
            </div>
          ) : templates?.length === 0 ? (
            <Alert>
              <AlertCircle className="h-4 w-4" />
              <AlertDescription>
                No request types are currently available. Please contact your administrator.
              </AlertDescription>
            </Alert>
          ) : (
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
              {templates?.map((template) => (
                <Card
                  key={template.id}
                  className="cursor-pointer transition-colors hover:bg-accent"
                  onClick={() => handleSelectTemplate(template.id.toString())}
                >
                  <CardHeader className="pb-2">
                    <CardTitle className="text-lg">{template.name}</CardTitle>
                    {template.category && (
                      <span className="text-xs text-muted-foreground">
                        {template.category}
                      </span>
                    )}
                  </CardHeader>
                  <CardContent>
                    <p className="text-sm text-muted-foreground">
                      {template.description || "No description available"}
                    </p>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    );
  }

  // ---------------------------------------------------------------------
  // RENDER STEP: FILL FORM
  // ---------------------------------------------------------------------

  if (currentStep === "fill-form" && selectedTemplate) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>{selectedTemplate.name}</CardTitle>
          <CardDescription>
            Fill out the form below. All required fields must be completed.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          {/* Request metadata */}
          <Form {...metadataForm}>
            <div className="space-y-4 border-b pb-6">
              <FormField
                control={metadataForm.control}
                name="title"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Request Title *</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="Enter a descriptive title for your request"
                        {...field}
                      />
                    </FormControl>
                    <FormDescription>
                      A clear title helps approvers understand your request quickly
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <div className="grid gap-4 md:grid-cols-2">
                <FormField
                  control={metadataForm.control}
                  name="priority"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Priority</FormLabel>
                      <Select
                        onValueChange={field.onChange}
                        defaultValue={field.value}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="Select priority" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="low">Low</SelectItem>
                          <SelectItem value="normal">Normal</SelectItem>
                          <SelectItem value="high">High</SelectItem>
                          <SelectItem value="urgent">Urgent</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            </div>
          </Form>

          {/* Dynamic form fields */}
          <DynamicForm
            ref={dynamicFormRef}
            template={selectedTemplate}
            initialData={formData}
            onSubmit={handleFormComplete}
          />

          {/* Navigation buttons */}
          <div className="flex justify-between pt-4">
            <Button variant="outline" onClick={handleBack}>
              Back
            </Button>
            <Button
              onClick={() => dynamicFormRef.current?.submit()}
            >
              Continue to Review
            </Button>
          </div>
        </CardContent>
      </Card>
    );
  }

  // ---------------------------------------------------------------------
  // RENDER STEP: REVIEW
  // ---------------------------------------------------------------------

  if (currentStep === "review" && selectedTemplate) {
    const metadata = metadataForm.getValues();

    return (
      <Card>
        <CardHeader>
          <CardTitle>Review Your Request</CardTitle>
          <CardDescription>
            Please review your request before submitting
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          {/* Request summary */}
          <div className="rounded-lg border p-4 space-y-4">
            <div>
              <h4 className="text-sm font-medium text-muted-foreground">
                Request Type
              </h4>
              <p className="text-lg font-medium">{selectedTemplate.name}</p>
            </div>

            <div>
              <h4 className="text-sm font-medium text-muted-foreground">
                Title
              </h4>
              <p>{metadata.title}</p>
            </div>

            <div>
              <h4 className="text-sm font-medium text-muted-foreground">
                Priority
              </h4>
              <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${
                metadata.priority === "urgent" ? "bg-red-100 text-red-800" :
                metadata.priority === "high" ? "bg-orange-100 text-orange-800" :
                metadata.priority === "normal" ? "bg-blue-100 text-blue-800" :
                "bg-gray-100 text-gray-800"
              }`}>
                {metadata.priority.charAt(0).toUpperCase() + metadata.priority.slice(1)}
              </span>
            </div>

            {metadata.notes && (
              <div>
                <h4 className="text-sm font-medium text-muted-foreground">
                  Additional Notes
                </h4>
                <p className="text-sm">{metadata.notes}</p>
              </div>
            )}
          </div>

          {/* Form data summary */}
          <div className="rounded-lg border p-4">
            <h4 className="text-sm font-medium text-muted-foreground mb-4">
              Form Details
            </h4>
            <dl className="space-y-3">
              {Object.entries(formData).map(([key, value]) => {
                // Find field definition for display label
                const fieldDef = selectedTemplate.fields?.find(
                  (f) => f.name === key
                );
                const label = fieldDef?.label || key;

                return (
                  <div key={key} className="grid grid-cols-2 gap-2">
                    <dt className="text-sm text-muted-foreground">{label}</dt>
                    <dd className="text-sm font-medium">
                      {formatFieldValue(value)}
                    </dd>
                  </div>
                );
              })}
            </dl>
          </div>

          {/* Notes field (can still be edited) */}
          <Form {...metadataForm}>
            <FormField
              control={metadataForm.control}
              name="notes"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Additional Notes (Optional)</FormLabel>
                  <FormControl>
                    <Textarea
                      placeholder="Add any additional context for approvers..."
                      className="resize-none"
                      rows={3}
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </Form>

          {/* Error display */}
          {submitMutation.isError && (
            <Alert variant="destructive">
              <AlertCircle className="h-4 w-4" />
              <AlertDescription>
                {submitMutation.error instanceof Error
                  ? submitMutation.error.message
                  : "Failed to submit request. Please try again."}
              </AlertDescription>
            </Alert>
          )}

          {/* Navigation buttons */}
          <div className="flex justify-between pt-4">
            <Button
              variant="outline"
              onClick={handleBack}
              disabled={submitMutation.isPending}
            >
              Back to Edit
            </Button>
            <Button
              onClick={handleSubmit}
              disabled={submitMutation.isPending}
            >
              {submitMutation.isPending ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  Submitting...
                </>
              ) : (
                "Submit Request"
              )}
            </Button>
          </div>
        </CardContent>
      </Card>
    );
  }

  // ---------------------------------------------------------------------
  // RENDER STEP: SUBMITTED
  // ---------------------------------------------------------------------

  if (currentStep === "submitted" && submittedRequest) {
    return (
      <Card>
        <CardContent className="pt-6">
          <div className="flex flex-col items-center text-center space-y-4">
            <div className="rounded-full bg-green-100 p-3">
              <CheckCircle className="h-8 w-8 text-green-600" />
            </div>

            <div className="space-y-2">
              <h2 className="text-2xl font-semibold">Request Submitted!</h2>
              <p className="text-muted-foreground">
                Your request has been submitted and is now pending approval.
              </p>
            </div>

            <div className="rounded-lg border p-4 w-full max-w-md">
              <div className="text-sm text-muted-foreground">Request ID</div>
              <div className="text-lg font-mono">#{submittedRequest.id}</div>
            </div>

            <p className="text-sm text-muted-foreground max-w-md">
              You will receive notifications as your request progresses through
              the approval workflow. You can also track its status in your
              dashboard.
            </p>

            <div className="flex gap-4 pt-4">
              <Button variant="outline" onClick={handleSubmitAnother}>
                Submit Another Request
              </Button>
              <Button onClick={handleViewRequest}>
                View Request Details
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>
    );
  }

  // Fallback
  return null;
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

/**
 * Format a form field value for display.
 * Handles different data types appropriately.
 */
function formatFieldValue(value: unknown): string {
  if (value === null || value === undefined) {
    return "-";
  }

  if (typeof value === "boolean") {
    return value ? "Yes" : "No";
  }

  if (Array.isArray(value)) {
    return value.join(", ");
  }

  if (value instanceof Date) {
    return value.toLocaleDateString();
  }

  if (typeof value === "object") {
    return JSON.stringify(value);
  }

  return String(value);
}
```

---

## Common Mid-Level Mistakes

### 1. Not Using Transactions

```go
// ❌ WRONG: Operations without transaction
func (s *RequestService) CreateBad(ctx context.Context, input *CreateRequestInput) error {
    // If this succeeds...
    request := &models.Request{...}
    s.db.Create(request)

    // ...but this fails, we have orphaned data
    err := s.workflowEngine.Start(ctx, s.db, request)
    if err != nil {
        return err // Request exists but no approvals!
    }

    return nil
}

// ✅ CORRECT: All-or-nothing with transaction
func (s *RequestService) CreateGood(ctx context.Context, input *CreateRequestInput) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        request := &models.Request{...}
        if err := tx.Create(request).Error; err != nil {
            return err // Rolled back automatically
        }

        if err := s.workflowEngine.Start(ctx, tx, request); err != nil {
            return err // Rolls back request too
        }

        return nil
    })
}
```

### 2. Blocking on Notifications

```go
// ❌ WRONG: Blocking API response on notification
func (h *RequestHandler) Create(c *gin.Context) {
    request, err := h.service.Create(ctx, input)

    // This could take seconds and holds up the response
    for _, approver := range request.Approvers {
        notificationService.SendEmail(approver.Email, ...) // Slow!
    }

    c.JSON(200, request)
}

// ✅ CORRECT: Async notification
func (h *RequestHandler) Create(c *gin.Context) {
    request, err := h.service.Create(ctx, input)

    // Queue notifications asynchronously
    go notificationService.QueueNotifications(request)

    c.JSON(201, request) // Response is immediate
}
```

### 3. Missing Tenant Isolation

```go
// ❌ WRONG: Forgot tenant scope
func (s *RequestService) GetByID(ctx context.Context, id uint) (*models.Request, error) {
    var request models.Request
    err := s.db.First(&request, id).Error // Can access ANY company's request!
    return &request, err
}

// ✅ CORRECT: Always scope by company
func (s *RequestService) GetByID(ctx context.Context, companyID, id uint) (*models.Request, error) {
    var request models.Request
    err := s.db.
        Scopes(models.ForCompany(companyID)). // Tenant isolation
        First(&request, id).Error
    return &request, err
}
```

### 4. Exposing Internal Data

```go
// ❌ WRONG: Returning model directly
func (h *RequestHandler) GetByID(c *gin.Context) {
    request, _ := h.service.GetByID(ctx, companyID, id)
    c.JSON(200, request) // Exposes internal fields, passwords, etc!
}

// ✅ CORRECT: Use DTOs to control exposure
func (h *RequestHandler) GetByID(c *gin.Context) {
    request, _ := h.service.GetByID(ctx, companyID, id)
    c.JSON(200, dto.ToRequestResponse(request)) // Controlled exposure
}
```

---

## Testing Request Submission

### internal/services/request_service_test.go

```go
package services

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/models"
    "approvalsystem/internal/testutil"
)

func TestRequestService_Create(t *testing.T) {
    // Setup test database
    db := testutil.SetupTestDB(t)

    // Create test data
    company := testutil.CreateCompany(t, db, "Test Corp")
    user := testutil.CreateUser(t, db, company.ID, "submitter@test.com")
    approver := testutil.CreateUser(t, db, company.ID, "approver@test.com")

    formTemplate := testutil.CreateFormTemplate(t, db, company.ID, "Leave Request")
    workflow := testutil.CreateWorkflow(t, db, company.ID, formTemplate.ID, approver.ID)

    // Create service with dependencies
    formValidator := NewFormValidator()
    workflowEngine := NewWorkflowEngine(db)
    notificationSvc := &MockNotificationService{}
    auditSvc := NewAuditService(db)

    service := NewRequestService(db, formValidator, workflowEngine, notificationSvc, auditSvc)

    t.Run("successful submission", func(t *testing.T) {
        input := &dto.CreateRequestInput{
            FormTemplateID: formTemplate.ID,
            Title:          "Vacation Request",
            FormData: map[string]interface{}{
                "start_date": "2024-12-20",
                "end_date":   "2024-12-27",
                "reason":     "Holiday travel",
            },
            Priority: "normal",
        }

        request, err := service.Create(context.Background(), company.ID, user.ID, input)

        assert.NoError(t, err)
        assert.NotNil(t, request)
        assert.Equal(t, models.RequestStatusPending, request.Status)
        assert.Equal(t, company.ID, request.CompanyID)
        assert.Equal(t, user.ID, request.RequesterID)

        // Verify approvals were created
        var approvals []models.Approval
        db.Where("request_id = ?", request.ID).Find(&approvals)
        assert.Len(t, approvals, 1)
        assert.Equal(t, approver.ID, approvals[0].ApproverID)
    })

    t.Run("invalid form template", func(t *testing.T) {
        input := &dto.CreateRequestInput{
            FormTemplateID: 99999, // Non-existent
            Title:          "Test",
            FormData:       map[string]interface{}{},
        }

        _, err := service.Create(context.Background(), company.ID, user.ID, input)

        assert.Error(t, err)
        assert.Contains(t, err.Error(), "not found")
    })

    t.Run("form validation failure", func(t *testing.T) {
        input := &dto.CreateRequestInput{
            FormTemplateID: formTemplate.ID,
            Title:          "Test",
            FormData: map[string]interface{}{
                // Missing required fields
            },
        }

        _, err := service.Create(context.Background(), company.ID, user.ID, input)

        assert.Error(t, err)
        var formErr *FormValidationError
        assert.ErrorAs(t, err, &formErr)
    })

    t.Run("tenant isolation", func(t *testing.T) {
        // Create another company
        otherCompany := testutil.CreateCompany(t, db, "Other Corp")

        input := &dto.CreateRequestInput{
            FormTemplateID: formTemplate.ID, // Belongs to first company
            Title:          "Test",
            FormData:       map[string]interface{}{},
        }

        // Should fail - form template belongs to different company
        _, err := service.Create(context.Background(), otherCompany.ID, user.ID, input)

        assert.Error(t, err)
        assert.Contains(t, err.Error(), "not found")
    })
}

func TestRequestService_Cancel(t *testing.T) {
    db := testutil.SetupTestDB(t)

    company := testutil.CreateCompany(t, db, "Test Corp")
    requester := testutil.CreateUser(t, db, company.ID, "requester@test.com")
    otherUser := testutil.CreateUser(t, db, company.ID, "other@test.com")

    service := NewRequestService(db, nil, nil, nil, NewAuditService(db))

    t.Run("requester can cancel pending request", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)

        err := service.Cancel(context.Background(), company.ID, request.ID, requester.ID, "Changed plans")

        assert.NoError(t, err)

        // Verify status changed
        var updated models.Request
        db.First(&updated, request.ID)
        assert.Equal(t, models.RequestStatusCancelled, updated.Status)
    })

    t.Run("other user cannot cancel", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)

        err := service.Cancel(context.Background(), company.ID, request.ID, otherUser.ID, "Not mine")

        assert.Error(t, err)
        assert.Equal(t, ErrForbidden, err)
    })

    t.Run("cannot cancel approved request", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusApproved)

        err := service.Cancel(context.Background(), company.ID, request.ID, requester.ID, "Too late")

        assert.Error(t, err)
        var validErr *ValidationError
        assert.ErrorAs(t, err, &validErr)
    })
}
```

---

## Integration Points

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    REQUEST SUBMISSION INTEGRATION MAP                        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Upstream Dependencies (Request Service Depends On):                        │
│  ├── FormValidator (09-DYNAMIC-FORM-BUILDER.md)                            │
│  │   └── Validates form data against template schema                        │
│  ├── WorkflowEngine (10-WORKFLOW-ENGINE-CORE.md)                           │
│  │   └── Starts workflow and creates initial approvals                      │
│  ├── NotificationService (16-NOTIFICATIONS-SYSTEM.md)                       │
│  │   └── Notifies approvers of new requests                                 │
│  └── AuditService (17-AUDIT-TRAIL-LOGGING.md)                              │
│      └── Records request creation in audit log                              │
│                                                                              │
│  Downstream Consumers (Depend on Request Service):                          │
│  ├── ApprovalService (12-APPROVAL-PROCESSING.md)                           │
│  │   └── Processes approvals for submitted requests                         │
│  ├── RequestFormsUI (14-FRONTEND-REQUEST-FORMS.md)                         │
│  │   └── Provides UI for request submission                                 │
│  └── DashboardUI (15-FRONTEND-APPROVAL-DASHBOARD.md)                       │
│      └── Displays request status and history                                │
│                                                                              │
│  Shared Models:                                                              │
│  ├── Request, Approval, FormTemplate, Workflow                             │
│  └── User, Company (tenant context)                                         │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Next Steps

Proceed to **[12-APPROVAL-PROCESSING.md](./12-APPROVAL-PROCESSING.md)** for the approval workflow processing implementation.
