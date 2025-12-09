# 12. Approval Processing

## Why This Matters (Senior Perspective)

Approval processing is the core business logic of the workflow system. A senior developer recognizes this as a critical path requiring:

1. **Concurrency Safety**: Multiple approvers may act simultaneously
2. **State Machine Rigor**: Status transitions must be valid and atomic
3. **Audit Trail**: Every decision must be recorded immutably
4. **Escalation Paths**: Handle timeouts and delegation scenarios

This module coordinates the progression of requests through approval workflows.

---

## Approval Processing Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                       APPROVAL PROCESSING FLOW                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌──────────────┐    ┌─────────────────────────────────────────────────┐   │
│  │   Approver   │───▶│           POST /approvals/:id/decide            │   │
│  │   Action     │    │   { decision: "approve", comments: "..." }      │   │
│  └──────────────┘    └─────────────────────────────────────────────────┘   │
│                                        │                                    │
│                                        ▼                                    │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                       APPROVAL HANDLER                               │   │
│  │  1. Verify approver identity (from JWT)                             │   │
│  │  2. Parse decision and comments                                      │   │
│  │  3. Call ApprovalService.ProcessDecision()                          │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                        │                                    │
│                                        ▼                                    │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                       APPROVAL SERVICE                               │   │
│  │                    (Database Transaction)                            │   │
│  │                                                                      │   │
│  │  1. Load approval with request (with row lock)                      │   │
│  │  2. Validate approver can make decision                             │   │
│  │  3. Validate decision is allowed for current state                  │   │
│  │  4. Record decision on approval record                              │   │
│  │  5. Delegate to WorkflowEngine.ProcessApproval()                    │   │
│  │     ├─ If REJECTED: Complete workflow, set request rejected         │   │
│  │     ├─ If APPROVED and step complete:                               │   │
│  │     │  ├─ If more steps: Advance to next step, create approvals     │   │
│  │     │  └─ If final step: Complete workflow, set request approved    │   │
│  │     └─ If APPROVED but step incomplete: Wait for other approvers    │   │
│  │  6. Create audit log entry                                          │   │
│  │  7. Queue notifications                                             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Approval State Machine

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                      APPROVAL STATUS STATE MACHINE                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│                              ┌─────────────┐                                │
│                              │   pending   │                                │
│                              └──────┬──────┘                                │
│                                     │                                       │
│              ┌──────────────────────┼──────────────────────┐               │
│              │                      │                      │               │
│              │ decision:            │ decision:            │               │
│              │ approve              │ reject               │               │
│              │                      │                      │               │
│              ▼                      │                      ▼               │
│        ┌──────────┐                 │                ┌──────────┐          │
│        │ approved │                 │                │ rejected │          │
│        └──────────┘                 │                └──────────┘          │
│                                     │                                       │
│                         ┌───────────┴───────────┐                          │
│                         │                       │                          │
│                         │ request               │ step                     │
│                         │ cancelled             │ skipped                  │
│                         │                       │ (parallel)               │
│                         ▼                       ▼                          │
│                   ┌──────────┐            ┌──────────┐                     │
│                   │ skipped  │            │ skipped  │                     │
│                   └──────────┘            └──────────┘                     │
│                                                                              │
│  Note: Delegated approvals create new approval records                      │
│  with "delegated_from" reference to original                                │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Approval Data Transfer Objects

### internal/dto/approval_dto.go

```go
// Package dto contains Data Transfer Objects for approval operations.
package dto

import (
    "time"

    "approvalsystem/internal/models"
)

// =============================================================================
// APPROVAL DECISION DTOs
// =============================================================================

// ApprovalDecisionInput represents an approver's decision on a request.
//
// Decision Values:
// - "approve": Approver approves the request for their step
// - "reject": Approver rejects the request (terminates workflow)
// - "request_changes": Approver requests modifications (sends back to requester)
//
// Design Note: We use string decision values rather than booleans because:
// 1. More than two outcomes are possible (approve/reject/request_changes)
// 2. String values are self-documenting in API payloads
// 3. Easy to extend with new decision types if needed
type ApprovalDecisionInput struct {
    // Decision is the approver's choice.
    // Required: true
    // Values: "approve", "reject", "request_changes"
    Decision string `json:"decision" binding:"required,oneof=approve reject request_changes"`

    // Comments explain the decision (required for reject/request_changes).
    // For approvals, comments are optional but encouraged.
    // Max length: 2000 characters
    Comments string `json:"comments" binding:"max=2000"`
}

// Validate performs additional validation beyond struct tags.
func (d *ApprovalDecisionInput) Validate() error {
    // Require comments for rejection and change requests
    if (d.Decision == "reject" || d.Decision == "request_changes") && d.Comments == "" {
        return &ValidationError{
            Field:   "comments",
            Message: "Comments are required when rejecting or requesting changes",
        }
    }
    return nil
}

// DelegateApprovalInput allows an approver to delegate to another user.
type DelegateApprovalInput struct {
    // DelegateToUserID is the user who will receive the delegated approval.
    // Must be in the same company and have appropriate permissions.
    DelegateToUserID uint `json:"delegate_to_user_id" binding:"required"`

    // Reason explains why delegation is happening.
    // Required: true
    Reason string `json:"reason" binding:"required,max=500"`
}

// =============================================================================
// APPROVAL LIST/FILTER DTOs
// =============================================================================

// PendingApprovalsParams filters the pending approvals list.
type PendingApprovalsParams struct {
    // Pagination
    Page     int `form:"page" binding:"min=1"`
    PageSize int `form:"page_size" binding:"min=1,max=100"`

    // Filters
    FormTemplateID uint   `form:"form_template_id"`
    Priority       string `form:"priority" binding:"omitempty,oneof=low normal high urgent"`

    // Sorting
    SortBy    string `form:"sort_by" binding:"omitempty,oneof=created_at due_at priority"`
    SortOrder string `form:"sort_order" binding:"omitempty,oneof=asc desc"`
}

// SetDefaults applies default values.
func (p *PendingApprovalsParams) SetDefaults() {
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
        p.SortOrder = "asc" // Oldest first (FIFO)
    }
}

// ApprovalHistoryParams filters the approval history.
type ApprovalHistoryParams struct {
    Page       int    `form:"page" binding:"min=1"`
    PageSize   int    `form:"page_size" binding:"min=1,max=100"`
    Decision   string `form:"decision" binding:"omitempty,oneof=approved rejected"`
    DateAfter  string `form:"date_after"`
    DateBefore string `form:"date_before"`
}

// SetDefaults applies default values.
func (p *ApprovalHistoryParams) SetDefaults() {
    if p.Page == 0 {
        p.Page = 1
    }
    if p.PageSize == 0 {
        p.PageSize = 20
    }
}

// =============================================================================
// APPROVAL RESPONSE DTOs
// =============================================================================

// ApprovalDetailResponse provides comprehensive approval details.
type ApprovalDetailResponse struct {
    ID           uint       `json:"id"`
    RequestID    uint       `json:"request_id"`
    StepNumber   int        `json:"step_number"`
    StepName     string     `json:"step_name"`
    ApproverID   uint       `json:"approver_id"`
    Status       string     `json:"status"`
    Decision     string     `json:"decision,omitempty"`
    Comments     string     `json:"comments,omitempty"`

    // Approver information
    Approver     *UserBrief `json:"approver,omitempty"`

    // Request summary for context
    Request      *RequestSummary `json:"request,omitempty"`

    // Delegation info
    DelegatedFrom *uint     `json:"delegated_from,omitempty"`
    DelegatedTo   *uint     `json:"delegated_to,omitempty"`

    // Timestamps
    AssignedAt   time.Time  `json:"assigned_at"`
    RespondedAt  *time.Time `json:"responded_at,omitempty"`
    DueAt        *time.Time `json:"due_at,omitempty"`

    // Computed fields
    IsOverdue    bool       `json:"is_overdue"`
    DaysUntilDue *int       `json:"days_until_due,omitempty"`
}

// RequestSummary provides request context for approval views.
type RequestSummary struct {
    ID             uint                   `json:"id"`
    Title          string                 `json:"title"`
    FormData       map[string]interface{} `json:"form_data"`
    Priority       string                 `json:"priority"`
    Notes          string                 `json:"notes,omitempty"`
    Requester      *UserBrief             `json:"requester"`
    FormTemplate   *FormTemplateBrief     `json:"form_template"`
    CreatedAt      time.Time              `json:"created_at"`
}

// PendingApprovalsResponse wraps paginated pending approvals.
type PendingApprovalsResponse struct {
    Approvals  []ApprovalDetailResponse `json:"approvals"`
    Total      int64                    `json:"total"`
    Page       int                      `json:"page"`
    PageSize   int                      `json:"page_size"`
    TotalPages int                      `json:"total_pages"`
}

// =============================================================================
// CONVERSION FUNCTIONS
// =============================================================================

// ToApprovalDetailResponse converts model to response DTO.
func ToApprovalDetailResponse(a *models.Approval) ApprovalDetailResponse {
    resp := ApprovalDetailResponse{
        ID:            a.ID,
        RequestID:     a.RequestID,
        StepNumber:    a.StepNumber,
        StepName:      a.StepName,
        ApproverID:    a.ApproverID,
        Status:        a.Status,
        Decision:      a.Decision,
        Comments:      a.Comments,
        DelegatedFrom: a.DelegatedFrom,
        AssignedAt:    a.CreatedAt,
        RespondedAt:   a.RespondedAt,
        DueAt:         a.DueAt,
    }

    // Calculate overdue status
    if a.DueAt != nil && a.Status == models.ApprovalStatusPending {
        resp.IsOverdue = time.Now().After(*a.DueAt)
        daysUntil := int(time.Until(*a.DueAt).Hours() / 24)
        resp.DaysUntilDue = &daysUntil
    }

    // Include approver if loaded
    if a.Approver.ID != 0 {
        resp.Approver = &UserBrief{
            ID:        a.Approver.ID,
            FirstName: a.Approver.FirstName,
            LastName:  a.Approver.LastName,
            Email:     a.Approver.Email,
        }
    }

    // Include request summary if loaded
    if a.Request.ID != 0 {
        resp.Request = &RequestSummary{
            ID:        a.Request.ID,
            Title:     a.Request.Title,
            Priority:  a.Request.Priority,
            Notes:     a.Request.Notes,
            CreatedAt: a.Request.CreatedAt,
        }

        // Parse form data
        if a.Request.FormData != "" {
            _ = json.Unmarshal([]byte(a.Request.FormData), &resp.Request.FormData)
        }

        // Include requester
        if a.Request.Requester.ID != 0 {
            resp.Request.Requester = &UserBrief{
                ID:        a.Request.Requester.ID,
                FirstName: a.Request.Requester.FirstName,
                LastName:  a.Request.Requester.LastName,
                Email:     a.Request.Requester.Email,
            }
        }

        // Include form template
        if a.Request.FormTemplate.ID != 0 {
            resp.Request.FormTemplate = &FormTemplateBrief{
                ID:          a.Request.FormTemplate.ID,
                Name:        a.Request.FormTemplate.Name,
                Description: a.Request.FormTemplate.Description,
                Category:    a.Request.FormTemplate.Category,
            }
        }
    }

    return resp
}
```

---

## Approval Service Implementation

### internal/services/approval_service.go

```go
// Package services contains the approval processing business logic.
// This is the core of the workflow system, handling approval decisions
// and coordinating workflow progression.
package services

import (
    "context"
    "errors"
    "fmt"
    "time"

    "gorm.io/gorm"
    "gorm.io/gorm/clause"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/models"
)

// =============================================================================
// APPROVAL SERVICE
// =============================================================================

// ApprovalService handles approval operations and workflow progression.
//
// Key Responsibilities:
// - Process approver decisions (approve/reject/request_changes)
// - Coordinate with WorkflowEngine for step progression
// - Handle delegation of approvals
// - Manage approval timeouts and escalations
// - Maintain audit trail for all decisions
type ApprovalService struct {
    db              *gorm.DB
    workflowEngine  *WorkflowEngine
    notificationSvc *NotificationService
    auditSvc        *AuditService
}

// NewApprovalService creates an approval service with dependencies.
func NewApprovalService(
    db *gorm.DB,
    workflowEngine *WorkflowEngine,
    notificationSvc *NotificationService,
    auditSvc *AuditService,
) *ApprovalService {
    return &ApprovalService{
        db:              db,
        workflowEngine:  workflowEngine,
        notificationSvc: notificationSvc,
        auditSvc:        auditSvc,
    }
}

// =============================================================================
// PROCESS APPROVAL DECISION
// =============================================================================

// ProcessDecision records an approver's decision and updates workflow state.
//
// This is the primary method for handling approval actions. It:
// 1. Validates the approver can make this decision
// 2. Records the decision with timestamp
// 3. Delegates to WorkflowEngine for workflow progression
// 4. Creates audit log entry
// 5. Sends notifications
//
// Concurrency Handling:
// Uses database row locking (SELECT FOR UPDATE) to prevent race conditions
// when multiple approvers act on the same request simultaneously.
//
// Transaction Scope:
// All database operations happen within a single transaction to ensure
// consistency between approval status and request status.
func (s *ApprovalService) ProcessDecision(
    ctx context.Context,
    companyID uint,
    approvalID uint,
    approverID uint,
    input *dto.ApprovalDecisionInput,
) (*models.Approval, error) {

    // Perform additional validation
    if err := input.Validate(); err != nil {
        return nil, err
    }

    var approval models.Approval

    err := s.db.Transaction(func(tx *gorm.DB) error {
        // ---------------------------------------------------------------------
        // STEP 1: Load approval with row lock
        // ---------------------------------------------------------------------
        //
        // The FOR UPDATE lock prevents concurrent modifications to this
        // approval record. This is critical for handling cases like:
        // - Two approvers clicking "approve" at the same time
        // - Admin attempting to reassign while approver is deciding
        //
        // The lock is held until the transaction commits or rolls back.

        err := tx.
            Clauses(clause.Locking{Strength: "UPDATE"}).
            Preload("Request").
            Preload("Request.Workflow").
            First(&approval, approvalID).Error

        if err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                return ErrNotFound
            }
            return fmt.Errorf("failed to load approval: %w", err)
        }

        // ---------------------------------------------------------------------
        // STEP 2: Validate tenant isolation
        // ---------------------------------------------------------------------
        //
        // Even though we loaded the approval by ID, we must verify it belongs
        // to the correct company. This prevents cross-tenant attacks where
        // an attacker might guess approval IDs from other companies.

        if approval.Request.CompanyID != companyID {
            return ErrNotFound // Don't reveal that it exists
        }

        // ---------------------------------------------------------------------
        // STEP 3: Validate approver identity
        // ---------------------------------------------------------------------
        //
        // Only the assigned approver (or their delegate) can make a decision.
        // This prevents other users from approving requests not assigned to them.

        if approval.ApproverID != approverID {
            return &ValidationError{
                Field:   "approver",
                Message: "You are not authorized to approve this request",
            }
        }

        // ---------------------------------------------------------------------
        // STEP 4: Validate approval is still pending
        // ---------------------------------------------------------------------
        //
        // An approval can only be decided once. If it's already been acted on,
        // reject the duplicate decision. This handles:
        // - Double-click submissions
        // - Concurrent requests from different sessions
        // - Attempts to change a previous decision

        if approval.Status != models.ApprovalStatusPending {
            return &ValidationError{
                Field:   "status",
                Message: fmt.Sprintf("This approval has already been %s", approval.Status),
            }
        }

        // ---------------------------------------------------------------------
        // STEP 5: Validate request is still pending
        // ---------------------------------------------------------------------
        //
        // If the request has been cancelled or already completed through
        // another approval path, we shouldn't allow this decision.

        if approval.Request.Status != models.RequestStatusPending {
            return &ValidationError{
                Field:   "request_status",
                Message: fmt.Sprintf("Request is no longer pending (status: %s)", approval.Request.Status),
            }
        }

        // ---------------------------------------------------------------------
        // STEP 6: Record the decision
        // ---------------------------------------------------------------------

        now := time.Now()
        approval.Status = decisionToStatus(input.Decision)
        approval.Decision = input.Decision
        approval.Comments = input.Comments
        approval.RespondedAt = &now

        if err := tx.Save(&approval).Error; err != nil {
            return fmt.Errorf("failed to save approval: %w", err)
        }

        // ---------------------------------------------------------------------
        // STEP 7: Process workflow progression
        // ---------------------------------------------------------------------
        //
        // The WorkflowEngine determines what happens next:
        // - If rejected: Request is rejected, workflow ends
        // - If approved and step complete: Advance to next step or complete
        // - If approved but step incomplete: Wait for other approvers
        //
        // This abstraction keeps approval logic separate from workflow logic.

        err = s.workflowEngine.ProcessApproval(ctx, tx, &approval)
        if err != nil {
            return fmt.Errorf("failed to process workflow: %w", err)
        }

        // ---------------------------------------------------------------------
        // STEP 8: Create audit log
        // ---------------------------------------------------------------------

        return s.auditSvc.LogWithTx(tx, &AuditEntry{
            CompanyID:    companyID,
            UserID:       approverID,
            Action:       fmt.Sprintf("approval.%s", input.Decision),
            ResourceType: "approval",
            ResourceID:   approval.ID,
            Details: map[string]interface{}{
                "request_id":  approval.RequestID,
                "step_number": approval.StepNumber,
                "step_name":   approval.StepName,
                "comments":    input.Comments,
            },
        })
    })

    if err != nil {
        return nil, err
    }

    // Send notifications asynchronously (after transaction committed)
    go s.notifyDecision(ctx, &approval, input.Decision)

    // Reload with full associations for response
    s.db.
        Preload("Approver").
        Preload("Request.Requester").
        Preload("Request.FormTemplate").
        First(&approval, approval.ID)

    return &approval, nil
}

// decisionToStatus maps decision string to approval status.
func decisionToStatus(decision string) string {
    switch decision {
    case "approve":
        return models.ApprovalStatusApproved
    case "reject":
        return models.ApprovalStatusRejected
    case "request_changes":
        return models.ApprovalStatusRejected // Treated as rejection with return
    default:
        return models.ApprovalStatusPending
    }
}

// notifyDecision sends notifications based on the approval decision.
func (s *ApprovalService) notifyDecision(ctx context.Context, approval *models.Approval, decision string) {
    // Reload request with associations for notification
    var request models.Request
    s.db.
        Preload("Requester").
        Preload("Approvals", "status = ?", models.ApprovalStatusPending).
        Preload("Approvals.Approver").
        First(&request, approval.RequestID)

    switch decision {
    case "approve":
        // If request is now fully approved
        if request.Status == models.RequestStatusApproved {
            s.notificationSvc.Send(ctx, &Notification{
                UserID:  request.RequesterID,
                Type:    "request_approved",
                Title:   "Request Approved",
                Message: fmt.Sprintf("Your request '%s' has been approved", request.Title),
                Data: map[string]interface{}{
                    "request_id": request.ID,
                },
            })
        } else {
            // Notify next approvers
            for _, nextApproval := range request.Approvals {
                if nextApproval.Status == models.ApprovalStatusPending {
                    s.notificationSvc.Send(ctx, &Notification{
                        UserID:  nextApproval.ApproverID,
                        Type:    "approval_required",
                        Title:   "Approval Required",
                        Message: fmt.Sprintf("Request '%s' needs your approval", request.Title),
                        Data: map[string]interface{}{
                            "request_id":  request.ID,
                            "approval_id": nextApproval.ID,
                        },
                    })
                }
            }
        }

    case "reject", "request_changes":
        // Notify requester of rejection
        var message string
        if decision == "reject" {
            message = fmt.Sprintf("Your request '%s' has been rejected", request.Title)
        } else {
            message = fmt.Sprintf("Changes requested for '%s'", request.Title)
        }

        s.notificationSvc.Send(ctx, &Notification{
            UserID:  request.RequesterID,
            Type:    "request_rejected",
            Title:   "Request Update",
            Message: message,
            Data: map[string]interface{}{
                "request_id": request.ID,
                "comments":   approval.Comments,
            },
        })
    }
}

// =============================================================================
// GET PENDING APPROVALS
// =============================================================================

// GetPendingForUser retrieves approvals waiting for a specific user's decision.
// This powers the "My Pending Approvals" view in the dashboard.
func (s *ApprovalService) GetPendingForUser(
    ctx context.Context,
    companyID uint,
    userID uint,
    params *dto.PendingApprovalsParams,
) (*dto.PendingApprovalsResponse, error) {

    params.SetDefaults()

    // Build query for pending approvals assigned to this user
    query := s.db.
        Model(&models.Approval{}).
        Joins("JOIN requests ON requests.id = approvals.request_id").
        Where("requests.company_id = ?", companyID).
        Where("approvals.approver_id = ?", userID).
        Where("approvals.status = ?", models.ApprovalStatusPending).
        Where("requests.status = ?", models.RequestStatusPending)

    // Apply filters
    if params.FormTemplateID != 0 {
        query = query.Where("requests.form_template_id = ?", params.FormTemplateID)
    }

    if params.Priority != "" {
        query = query.Where("requests.priority = ?", params.Priority)
    }

    // Count total
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, fmt.Errorf("failed to count approvals: %w", err)
    }

    // Apply sorting
    var orderClause string
    switch params.SortBy {
    case "due_at":
        orderClause = fmt.Sprintf("approvals.due_at %s NULLS LAST", params.SortOrder)
    case "priority":
        // Custom ordering for priority
        orderClause = fmt.Sprintf("CASE requests.priority WHEN 'urgent' THEN 1 WHEN 'high' THEN 2 WHEN 'normal' THEN 3 ELSE 4 END %s", params.SortOrder)
    default:
        orderClause = fmt.Sprintf("approvals.created_at %s", params.SortOrder)
    }
    query = query.Order(orderClause)

    // Apply pagination
    offset := (params.Page - 1) * params.PageSize
    query = query.Offset(offset).Limit(params.PageSize)

    // Load approvals with associations
    var approvals []models.Approval
    err := query.
        Preload("Approver").
        Preload("Request.Requester").
        Preload("Request.FormTemplate").
        Find(&approvals).Error

    if err != nil {
        return nil, fmt.Errorf("failed to load approvals: %w", err)
    }

    // Convert to response DTOs
    responses := make([]dto.ApprovalDetailResponse, len(approvals))
    for i, a := range approvals {
        responses[i] = dto.ToApprovalDetailResponse(&a)
    }

    // Calculate pagination info
    totalPages := int(total) / params.PageSize
    if int(total)%params.PageSize > 0 {
        totalPages++
    }

    return &dto.PendingApprovalsResponse{
        Approvals:  responses,
        Total:      total,
        Page:       params.Page,
        PageSize:   params.PageSize,
        TotalPages: totalPages,
    }, nil
}

// =============================================================================
// GET APPROVAL HISTORY
// =============================================================================

// GetHistoryForUser retrieves completed approvals for a user.
// This shows what the user has previously approved or rejected.
func (s *ApprovalService) GetHistoryForUser(
    ctx context.Context,
    companyID uint,
    userID uint,
    params *dto.ApprovalHistoryParams,
) (*dto.PendingApprovalsResponse, error) {

    params.SetDefaults()

    query := s.db.
        Model(&models.Approval{}).
        Joins("JOIN requests ON requests.id = approvals.request_id").
        Where("requests.company_id = ?", companyID).
        Where("approvals.approver_id = ?", userID).
        Where("approvals.status IN ?", []string{
            models.ApprovalStatusApproved,
            models.ApprovalStatusRejected,
        })

    // Apply filters
    if params.Decision != "" {
        query = query.Where("approvals.decision = ?", params.Decision)
    }

    if params.DateAfter != "" {
        if t, err := time.Parse(time.RFC3339, params.DateAfter); err == nil {
            query = query.Where("approvals.responded_at >= ?", t)
        }
    }

    if params.DateBefore != "" {
        if t, err := time.Parse(time.RFC3339, params.DateBefore); err == nil {
            query = query.Where("approvals.responded_at <= ?", t)
        }
    }

    // Count and paginate
    var total int64
    query.Count(&total)

    offset := (params.Page - 1) * params.PageSize
    query = query.
        Order("approvals.responded_at DESC").
        Offset(offset).
        Limit(params.PageSize)

    var approvals []models.Approval
    err := query.
        Preload("Approver").
        Preload("Request.Requester").
        Preload("Request.FormTemplate").
        Find(&approvals).Error

    if err != nil {
        return nil, fmt.Errorf("failed to load approval history: %w", err)
    }

    responses := make([]dto.ApprovalDetailResponse, len(approvals))
    for i, a := range approvals {
        responses[i] = dto.ToApprovalDetailResponse(&a)
    }

    totalPages := int(total) / params.PageSize
    if int(total)%params.PageSize > 0 {
        totalPages++
    }

    return &dto.PendingApprovalsResponse{
        Approvals:  responses,
        Total:      total,
        Page:       params.Page,
        PageSize:   params.PageSize,
        TotalPages: totalPages,
    }, nil
}

// =============================================================================
// GET APPROVAL BY ID
// =============================================================================

// GetByID retrieves a single approval with full details.
func (s *ApprovalService) GetByID(
    ctx context.Context,
    companyID uint,
    approvalID uint,
) (*models.Approval, error) {

    var approval models.Approval

    err := s.db.
        Preload("Approver").
        Preload("Request", func(db *gorm.DB) *gorm.DB {
            return db.Where("company_id = ?", companyID)
        }).
        Preload("Request.Requester").
        Preload("Request.FormTemplate").
        Preload("Request.Workflow").
        First(&approval, approvalID).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, ErrNotFound
        }
        return nil, fmt.Errorf("failed to load approval: %w", err)
    }

    // Verify tenant isolation
    if approval.Request.ID == 0 || approval.Request.CompanyID != companyID {
        return nil, ErrNotFound
    }

    return &approval, nil
}

// =============================================================================
// DELEGATION
// =============================================================================

// Delegate transfers an approval to another user.
//
// Use Cases:
// - Approver is out of office
// - Approver wants to defer to someone with more expertise
// - Manager delegating to team lead
//
// Rules:
// - Only the currently assigned approver can delegate
// - Can only delegate pending approvals
// - Delegate must be in the same company
// - Original approval is marked as delegated (for audit trail)
// - New approval record created for delegate
func (s *ApprovalService) Delegate(
    ctx context.Context,
    companyID uint,
    approvalID uint,
    approverID uint,
    input *dto.DelegateApprovalInput,
) (*models.Approval, error) {

    // Verify delegate user exists in same company
    var delegateUser models.User
    err := s.db.
        Scopes(models.ForCompany(companyID)).
        First(&delegateUser, input.DelegateToUserID).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, &ValidationError{
                Field:   "delegate_to_user_id",
                Message: "Delegate user not found",
            }
        }
        return nil, err
    }

    var newApproval models.Approval

    err = s.db.Transaction(func(tx *gorm.DB) error {
        // Load original approval with lock
        var original models.Approval
        err := tx.
            Clauses(clause.Locking{Strength: "UPDATE"}).
            Preload("Request").
            First(&original, approvalID).Error

        if err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                return ErrNotFound
            }
            return err
        }

        // Validate tenant
        if original.Request.CompanyID != companyID {
            return ErrNotFound
        }

        // Validate approver is current assignee
        if original.ApproverID != approverID {
            return ErrForbidden
        }

        // Validate approval is pending
        if original.Status != models.ApprovalStatusPending {
            return &ValidationError{
                Field:   "status",
                Message: "Can only delegate pending approvals",
            }
        }

        // Prevent self-delegation
        if input.DelegateToUserID == approverID {
            return &ValidationError{
                Field:   "delegate_to_user_id",
                Message: "Cannot delegate to yourself",
            }
        }

        // Mark original as delegated
        original.Status = models.ApprovalStatusSkipped
        original.Comments = fmt.Sprintf("Delegated to user %d: %s", input.DelegateToUserID, input.Reason)
        now := time.Now()
        original.RespondedAt = &now

        if err := tx.Save(&original).Error; err != nil {
            return err
        }

        // Create new approval for delegate
        newApproval = models.Approval{
            RequestID:     original.RequestID,
            StepNumber:    original.StepNumber,
            StepName:      original.StepName,
            ApproverID:    input.DelegateToUserID,
            Status:        models.ApprovalStatusPending,
            DelegatedFrom: &original.ID,
            DueAt:         original.DueAt, // Preserve original due date
        }

        if err := tx.Create(&newApproval).Error; err != nil {
            return err
        }

        // Audit log
        return s.auditSvc.LogWithTx(tx, &AuditEntry{
            CompanyID:    companyID,
            UserID:       approverID,
            Action:       "approval.delegated",
            ResourceType: "approval",
            ResourceID:   original.ID,
            Details: map[string]interface{}{
                "request_id":        original.RequestID,
                "delegated_to":      input.DelegateToUserID,
                "new_approval_id":   newApproval.ID,
                "reason":            input.Reason,
            },
        })
    })

    if err != nil {
        return nil, err
    }

    // Notify delegate
    go s.notificationSvc.Send(ctx, &Notification{
        UserID:  input.DelegateToUserID,
        Type:    "approval_delegated",
        Title:   "Approval Delegated to You",
        Message: "An approval has been delegated to you for review",
        Data: map[string]interface{}{
            "approval_id": newApproval.ID,
        },
    })

    // Reload with associations
    s.db.
        Preload("Approver").
        Preload("Request.Requester").
        First(&newApproval, newApproval.ID)

    return &newApproval, nil
}

// =============================================================================
// BULK OPERATIONS
// =============================================================================

// BulkApprove approves multiple approvals at once.
// This is useful for approvers who have many similar requests to process.
func (s *ApprovalService) BulkApprove(
    ctx context.Context,
    companyID uint,
    approverID uint,
    approvalIDs []uint,
    comments string,
) ([]uint, []error) {

    successIDs := make([]uint, 0)
    errors := make([]error, 0)

    for _, id := range approvalIDs {
        input := &dto.ApprovalDecisionInput{
            Decision: "approve",
            Comments: comments,
        }

        _, err := s.ProcessDecision(ctx, companyID, id, approverID, input)
        if err != nil {
            errors = append(errors, fmt.Errorf("approval %d: %w", id, err))
        } else {
            successIDs = append(successIDs, id)
        }
    }

    return successIDs, errors
}

// =============================================================================
// STATS & METRICS
// =============================================================================

// GetApprovalStats returns approval statistics for a user.
func (s *ApprovalService) GetApprovalStats(
    ctx context.Context,
    companyID uint,
    userID uint,
) (*ApprovalStats, error) {

    stats := &ApprovalStats{}

    // Count pending
    s.db.
        Model(&models.Approval{}).
        Joins("JOIN requests ON requests.id = approvals.request_id").
        Where("requests.company_id = ? AND approvals.approver_id = ? AND approvals.status = ?",
            companyID, userID, models.ApprovalStatusPending).
        Count(&stats.Pending)

    // Count overdue
    s.db.
        Model(&models.Approval{}).
        Joins("JOIN requests ON requests.id = approvals.request_id").
        Where("requests.company_id = ? AND approvals.approver_id = ? AND approvals.status = ? AND approvals.due_at < ?",
            companyID, userID, models.ApprovalStatusPending, time.Now()).
        Count(&stats.Overdue)

    // Count approved this week
    weekAgo := time.Now().AddDate(0, 0, -7)
    s.db.
        Model(&models.Approval{}).
        Joins("JOIN requests ON requests.id = approvals.request_id").
        Where("requests.company_id = ? AND approvals.approver_id = ? AND approvals.decision = ? AND approvals.responded_at >= ?",
            companyID, userID, "approve", weekAgo).
        Count(&stats.ApprovedThisWeek)

    // Count rejected this week
    s.db.
        Model(&models.Approval{}).
        Joins("JOIN requests ON requests.id = approvals.request_id").
        Where("requests.company_id = ? AND approvals.approver_id = ? AND approvals.decision = ? AND approvals.responded_at >= ?",
            companyID, userID, "reject", weekAgo).
        Count(&stats.RejectedThisWeek)

    // Average response time (last 30 days)
    var avgResponseSeconds float64
    s.db.
        Model(&models.Approval{}).
        Joins("JOIN requests ON requests.id = approvals.request_id").
        Where("requests.company_id = ? AND approvals.approver_id = ? AND approvals.responded_at IS NOT NULL AND approvals.responded_at >= ?",
            companyID, userID, time.Now().AddDate(0, 0, -30)).
        Select("AVG(JULIANDAY(approvals.responded_at) - JULIANDAY(approvals.created_at)) * 86400").
        Scan(&avgResponseSeconds)

    stats.AvgResponseTime = time.Duration(avgResponseSeconds) * time.Second

    return stats, nil
}

// ApprovalStats contains approval metrics for a user.
type ApprovalStats struct {
    Pending          int64         `json:"pending"`
    Overdue          int64         `json:"overdue"`
    ApprovedThisWeek int64         `json:"approved_this_week"`
    RejectedThisWeek int64         `json:"rejected_this_week"`
    AvgResponseTime  time.Duration `json:"avg_response_time"`
}
```

---

## Approval Handler Implementation

### internal/handlers/approval_handler.go

```go
// Package handlers contains HTTP handlers for approval operations.
package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/middleware"
    "approvalsystem/internal/services"
)

// =============================================================================
// APPROVAL HANDLER
// =============================================================================

// ApprovalHandler handles HTTP requests for approval operations.
type ApprovalHandler struct {
    approvalService *services.ApprovalService
}

// NewApprovalHandler creates an approval handler.
func NewApprovalHandler(approvalService *services.ApprovalService) *ApprovalHandler {
    return &ApprovalHandler{
        approvalService: approvalService,
    }
}

// RegisterRoutes registers all approval-related routes.
//
// Route Structure:
// GET    /api/approvals/pending     - List pending approvals for current user
// GET    /api/approvals/history     - List completed approvals for current user
// GET    /api/approvals/stats       - Get approval statistics for current user
// GET    /api/approvals/:id         - Get single approval details
// POST   /api/approvals/:id/decide  - Submit decision on an approval
// POST   /api/approvals/:id/delegate - Delegate approval to another user
// POST   /api/approvals/bulk-approve - Bulk approve multiple requests
func (h *ApprovalHandler) RegisterRoutes(r *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
    approvals := r.Group("/approvals")
    approvals.Use(authMiddleware)
    {
        // List endpoints (any authenticated user)
        approvals.GET("/pending", h.ListPending)
        approvals.GET("/history", h.ListHistory)
        approvals.GET("/stats", h.GetStats)

        // Single approval operations
        approvals.GET("/:id", h.GetByID)
        approvals.POST("/:id/decide", h.Decide)
        approvals.POST("/:id/delegate", h.Delegate)

        // Bulk operations
        approvals.POST("/bulk-approve", h.BulkApprove)
    }
}

// =============================================================================
// LIST ENDPOINTS
// =============================================================================

// ListPending handles GET /api/approvals/pending
//
// Returns approvals waiting for the current user's decision.
// Supports filtering by form template, priority, and pagination.
//
// @Summary      List pending approvals
// @Description  Get approvals awaiting the current user's decision
// @Tags         approvals
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        page_size query int false "Items per page" default(20)
// @Param        form_template_id query int false "Filter by form template"
// @Param        priority query string false "Filter by priority"
// @Param        sort_by query string false "Sort field" Enums(created_at, due_at, priority)
// @Success      200 {object} dto.PendingApprovalsResponse
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Router       /approvals/pending [get]
func (h *ApprovalHandler) ListPending(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    var params dto.PendingApprovalsParams
    if err := c.ShouldBindQuery(&params); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid query parameters",
            Details: err.Error(),
        })
        return
    }

    result, err := h.approvalService.GetPendingForUser(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
        &params,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error: "Failed to list pending approvals",
        })
        return
    }

    c.JSON(http.StatusOK, result)
}

// ListHistory handles GET /api/approvals/history
//
// Returns approvals the current user has already acted on.
// Useful for tracking past decisions and auditing.
//
// @Summary      List approval history
// @Description  Get approvals the current user has previously decided
// @Tags         approvals
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        page_size query int false "Items per page" default(20)
// @Param        decision query string false "Filter by decision" Enums(approved, rejected)
// @Success      200 {object} dto.PendingApprovalsResponse
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Router       /approvals/history [get]
func (h *ApprovalHandler) ListHistory(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    var params dto.ApprovalHistoryParams
    if err := c.ShouldBindQuery(&params); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid query parameters",
            Details: err.Error(),
        })
        return
    }

    result, err := h.approvalService.GetHistoryForUser(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
        &params,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error: "Failed to list approval history",
        })
        return
    }

    c.JSON(http.StatusOK, result)
}

// GetStats handles GET /api/approvals/stats
//
// Returns approval statistics for the current user.
// Used for dashboard metrics display.
//
// @Summary      Get approval statistics
// @Description  Get approval metrics for the current user
// @Tags         approvals
// @Accept       json
// @Produce      json
// @Success      200 {object} services.ApprovalStats
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Router       /approvals/stats [get]
func (h *ApprovalHandler) GetStats(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    stats, err := h.approvalService.GetApprovalStats(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error: "Failed to get approval stats",
        })
        return
    }

    c.JSON(http.StatusOK, stats)
}

// =============================================================================
// SINGLE APPROVAL ENDPOINTS
// =============================================================================

// GetByID handles GET /api/approvals/:id
//
// Returns detailed information about a specific approval.
// Users can only view approvals assigned to them or for requests they submitted.
//
// @Summary      Get approval details
// @Description  Get detailed information about a specific approval
// @Tags         approvals
// @Accept       json
// @Produce      json
// @Param        id path int true "Approval ID"
// @Success      200 {object} dto.ApprovalDetailResponse
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "Not found"
// @Router       /approvals/{id} [get]
func (h *ApprovalHandler) GetByID(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    id, err := parseUintParam(c, "id")
    if err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid approval ID"})
        return
    }

    approval, err := h.approvalService.GetByID(
        c.Request.Context(),
        claims.CompanyID,
        id,
    )

    if err != nil {
        if err == services.ErrNotFound {
            c.JSON(http.StatusNotFound, ErrorResponse{Error: "Approval not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to get approval"})
        return
    }

    // Check access: approver or request requester
    if approval.ApproverID != claims.UserID && approval.Request.RequesterID != claims.UserID {
        // Check for admin permission
        if !middleware.HasPermission(c, "approvals:read") {
            c.JSON(http.StatusForbidden, ErrorResponse{
                Error: "You can only view approvals assigned to you or for your requests",
            })
            return
        }
    }

    c.JSON(http.StatusOK, dto.ToApprovalDetailResponse(approval))
}

// Decide handles POST /api/approvals/:id/decide
//
// Records the approver's decision on an approval.
// This is the primary action for approvers to approve or reject requests.
//
// @Summary      Submit approval decision
// @Description  Approve, reject, or request changes for a request
// @Tags         approvals
// @Accept       json
// @Produce      json
// @Param        id path int true "Approval ID"
// @Param        request body dto.ApprovalDecisionInput true "Decision data"
// @Success      200 {object} dto.ApprovalDetailResponse
// @Failure      400 {object} ErrorResponse "Validation error"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      403 {object} ErrorResponse "Not your approval"
// @Failure      404 {object} ErrorResponse "Not found"
// @Router       /approvals/{id}/decide [post]
func (h *ApprovalHandler) Decide(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    id, err := parseUintParam(c, "id")
    if err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid approval ID"})
        return
    }

    var input dto.ApprovalDecisionInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid request body",
            Details: err.Error(),
        })
        return
    }

    approval, err := h.approvalService.ProcessDecision(
        c.Request.Context(),
        claims.CompanyID,
        id,
        claims.UserID,
        &input,
    )

    if err != nil {
        switch err {
        case services.ErrNotFound:
            c.JSON(http.StatusNotFound, ErrorResponse{Error: "Approval not found"})
        case services.ErrForbidden:
            c.JSON(http.StatusForbidden, ErrorResponse{Error: "Not authorized to decide on this approval"})
        default:
            if ve, ok := err.(*services.ValidationError); ok {
                c.JSON(http.StatusBadRequest, ErrorResponse{
                    Error: ve.Message,
                    Field: ve.Field,
                })
            } else {
                c.JSON(http.StatusInternalServerError, ErrorResponse{
                    Error: "Failed to process decision",
                })
            }
        }
        return
    }

    c.JSON(http.StatusOK, dto.ToApprovalDetailResponse(approval))
}

// Delegate handles POST /api/approvals/:id/delegate
//
// Transfers an approval to another user.
// Only the currently assigned approver can delegate.
//
// @Summary      Delegate approval
// @Description  Transfer an approval to another user
// @Tags         approvals
// @Accept       json
// @Produce      json
// @Param        id path int true "Approval ID"
// @Param        request body dto.DelegateApprovalInput true "Delegation data"
// @Success      200 {object} dto.ApprovalDetailResponse
// @Failure      400 {object} ErrorResponse "Validation error"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      403 {object} ErrorResponse "Not your approval"
// @Failure      404 {object} ErrorResponse "Not found"
// @Router       /approvals/{id}/delegate [post]
func (h *ApprovalHandler) Delegate(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    id, err := parseUintParam(c, "id")
    if err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid approval ID"})
        return
    }

    var input dto.DelegateApprovalInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid request body",
            Details: err.Error(),
        })
        return
    }

    approval, err := h.approvalService.Delegate(
        c.Request.Context(),
        claims.CompanyID,
        id,
        claims.UserID,
        &input,
    )

    if err != nil {
        switch err {
        case services.ErrNotFound:
            c.JSON(http.StatusNotFound, ErrorResponse{Error: "Approval not found"})
        case services.ErrForbidden:
            c.JSON(http.StatusForbidden, ErrorResponse{Error: "Only the assigned approver can delegate"})
        default:
            if ve, ok := err.(*services.ValidationError); ok {
                c.JSON(http.StatusBadRequest, ErrorResponse{
                    Error: ve.Message,
                    Field: ve.Field,
                })
            } else {
                c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to delegate approval"})
            }
        }
        return
    }

    c.JSON(http.StatusOK, dto.ToApprovalDetailResponse(approval))
}

// =============================================================================
// BULK OPERATIONS
// =============================================================================

// BulkApproveInput represents a bulk approval request.
type BulkApproveInput struct {
    ApprovalIDs []uint `json:"approval_ids" binding:"required,min=1,max=50"`
    Comments    string `json:"comments" binding:"max=2000"`
}

// BulkApproveResponse contains results of bulk approval.
type BulkApproveResponse struct {
    SuccessIDs []uint   `json:"success_ids"`
    ErrorCount int      `json:"error_count"`
    Errors     []string `json:"errors,omitempty"`
}

// BulkApprove handles POST /api/approvals/bulk-approve
//
// Approves multiple approvals at once. Useful for approvers
// who have many similar requests to process quickly.
//
// @Summary      Bulk approve
// @Description  Approve multiple requests at once
// @Tags         approvals
// @Accept       json
// @Produce      json
// @Param        request body BulkApproveInput true "Approval IDs and comments"
// @Success      200 {object} BulkApproveResponse
// @Failure      400 {object} ErrorResponse "Validation error"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Router       /approvals/bulk-approve [post]
func (h *ApprovalHandler) BulkApprove(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authentication required"})
        return
    }

    var input BulkApproveInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "Invalid request body",
            Details: err.Error(),
        })
        return
    }

    successIDs, errs := h.approvalService.BulkApprove(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
        input.ApprovalIDs,
        input.Comments,
    )

    // Convert errors to strings
    errorStrings := make([]string, len(errs))
    for i, e := range errs {
        errorStrings[i] = e.Error()
    }

    c.JSON(http.StatusOK, BulkApproveResponse{
        SuccessIDs: successIDs,
        ErrorCount: len(errs),
        Errors:     errorStrings,
    })
}
```

---

## Workflow Engine Integration

The approval processing integrates with the workflow engine defined in document 10:

```go
// internal/services/workflow_engine.go - ProcessApproval method

// ProcessApproval handles the workflow progression after an approval decision.
// This method is called by ApprovalService after recording the decision.
//
// Decision Handling:
// - REJECT: Immediately reject the entire request
// - APPROVE: Check if step is complete, then advance or complete workflow
func (e *WorkflowEngine) ProcessApproval(
    ctx context.Context,
    tx *gorm.DB,
    approval *models.Approval,
) error {

    // Reload request with latest state
    var request models.Request
    if err := tx.First(&request, approval.RequestID).Error; err != nil {
        return err
    }

    // Handle rejection - terminates workflow immediately
    if approval.Decision == "reject" || approval.Decision == "request_changes" {
        return e.rejectRequest(tx, &request, approval)
    }

    // Handle approval - check if step is complete
    return e.checkStepCompletion(ctx, tx, &request, approval)
}

// rejectRequest marks the request as rejected and skips remaining approvals.
func (e *WorkflowEngine) rejectRequest(
    tx *gorm.DB,
    request *models.Request,
    triggeringApproval *models.Approval,
) error {

    now := time.Now()

    // Update request status
    request.Status = models.RequestStatusRejected
    request.CompletedAt = &now

    if err := tx.Save(request).Error; err != nil {
        return err
    }

    // Skip all other pending approvals
    return tx.
        Model(&models.Approval{}).
        Where("request_id = ? AND status = ? AND id != ?",
            request.ID, models.ApprovalStatusPending, triggeringApproval.ID).
        Updates(map[string]interface{}{
            "status":       models.ApprovalStatusSkipped,
            "comments":     "Request rejected by another approver",
            "responded_at": now,
        }).Error
}

// checkStepCompletion determines if the current step is complete.
// For parallel approvals, all must approve. For sequential, just this one.
func (e *WorkflowEngine) checkStepCompletion(
    ctx context.Context,
    tx *gorm.DB,
    request *models.Request,
    approval *models.Approval,
) error {

    // Load workflow definition
    var workflow models.Workflow
    if err := tx.First(&workflow, request.WorkflowID).Error; err != nil {
        return err
    }

    var def WorkflowDefinition
    if err := json.Unmarshal([]byte(workflow.Definition), &def); err != nil {
        return err
    }

    // Find current step configuration
    var currentStep *WorkflowStep
    for i := range def.Steps {
        if def.Steps[i].StepNumber == approval.StepNumber {
            currentStep = &def.Steps[i]
            break
        }
    }

    if currentStep == nil {
        return fmt.Errorf("step %d not found in workflow definition", approval.StepNumber)
    }

    // Check if all approvals for this step are complete
    var pendingCount int64
    tx.Model(&models.Approval{}).
        Where("request_id = ? AND step_number = ? AND status = ?",
            request.ID, approval.StepNumber, models.ApprovalStatusPending).
        Count(&pendingCount)

    if pendingCount > 0 {
        // Step not complete yet - wait for other approvers
        return nil
    }

    // Step is complete - check for next step or complete workflow
    return e.advanceWorkflow(ctx, tx, request, &def, currentStep)
}

// advanceWorkflow moves to the next step or completes the workflow.
func (e *WorkflowEngine) advanceWorkflow(
    ctx context.Context,
    tx *gorm.DB,
    request *models.Request,
    def *WorkflowDefinition,
    completedStep *WorkflowStep,
) error {

    // Find next step
    var nextStep *WorkflowStep
    for i := range def.Steps {
        if def.Steps[i].StepNumber == completedStep.StepNumber+1 {
            // Check if step condition is met
            if e.evaluateCondition(&def.Steps[i], request) {
                nextStep = &def.Steps[i]
            }
            break
        }
    }

    if nextStep == nil {
        // No more steps - workflow complete
        return e.completeWorkflow(tx, request)
    }

    // Advance to next step
    request.CurrentStep = nextStep.StepNumber
    if err := tx.Save(request).Error; err != nil {
        return err
    }

    // Create approvals for next step
    return e.createStepApprovals(ctx, tx, request, nextStep)
}

// completeWorkflow marks the request as approved.
func (e *WorkflowEngine) completeWorkflow(tx *gorm.DB, request *models.Request) error {
    now := time.Now()
    request.Status = models.RequestStatusApproved
    request.CompletedAt = &now
    return tx.Save(request).Error
}
```

---

## Common Mid-Level Mistakes

### 1. Not Using Row Locks for Concurrent Access

```go
// ❌ WRONG: Race condition when two approvers click simultaneously
func (s *ApprovalService) ProcessDecisionBad(approvalID uint, decision string) error {
    var approval models.Approval
    s.db.First(&approval, approvalID) // No lock!

    if approval.Status != "pending" {
        return errors.New("already decided")
    }

    // Between First() and Save(), another request could modify this
    approval.Status = "approved"
    return s.db.Save(&approval).Error
}

// ✅ CORRECT: Use SELECT FOR UPDATE to lock the row
func (s *ApprovalService) ProcessDecisionGood(approvalID uint, decision string) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        var approval models.Approval
        err := tx.
            Clauses(clause.Locking{Strength: "UPDATE"}). // Row lock
            First(&approval, approvalID).Error

        if err != nil {
            return err
        }

        if approval.Status != "pending" {
            return errors.New("already decided")
        }

        approval.Status = "approved"
        return tx.Save(&approval).Error
    })
}
```

### 2. Exposing Internal IDs Without Tenant Checks

```go
// ❌ WRONG: Trusting the approval ID without tenant verification
func (h *ApprovalHandler) DecideBad(c *gin.Context) {
    id := c.Param("id")
    var approval models.Approval
    db.First(&approval, id) // Could be any company's approval!

    // Processing proceeds without checking company_id
}

// ✅ CORRECT: Always verify tenant ownership
func (h *ApprovalHandler) DecideGood(c *gin.Context) {
    claims := middleware.GetClaims(c)
    id := c.Param("id")

    var approval models.Approval
    err := db.
        Preload("Request").
        First(&approval, id).Error

    // Verify tenant AFTER loading
    if approval.Request.CompanyID != claims.CompanyID {
        c.JSON(404, ErrorResponse{Error: "Not found"})
        return
    }
}
```

### 3. Not Validating State Transitions

```go
// ❌ WRONG: Allowing decisions on non-pending approvals
func (s *ApprovalService) ProcessBad(approval *models.Approval, decision string) error {
    approval.Decision = decision
    approval.Status = "approved"
    return s.db.Save(approval).Error // No state check!
}

// ✅ CORRECT: Validate state before transition
func (s *ApprovalService) ProcessGood(approval *models.Approval, decision string) error {
    // State machine validation
    if approval.Status != models.ApprovalStatusPending {
        return &ValidationError{
            Field:   "status",
            Message: fmt.Sprintf("Cannot decide on %s approval", approval.Status),
        }
    }

    // Also check request status
    if approval.Request.Status != models.RequestStatusPending {
        return &ValidationError{
            Field:   "request_status",
            Message: "Request is no longer pending",
        }
    }

    approval.Decision = decision
    approval.Status = decisionToStatus(decision)
    return s.db.Save(approval).Error
}
```

---

## Testing Approval Processing

### internal/services/approval_service_test.go

```go
package services

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/models"
    "approvalsystem/internal/testutil"
)

func TestApprovalService_ProcessDecision(t *testing.T) {
    db := testutil.SetupTestDB(t)

    company := testutil.CreateCompany(t, db, "Test Corp")
    requester := testutil.CreateUser(t, db, company.ID, "requester@test.com")
    approver := testutil.CreateUser(t, db, company.ID, "approver@test.com")

    workflowEngine := NewWorkflowEngine(db)
    notificationSvc := &MockNotificationService{}
    auditSvc := NewAuditService(db)

    service := NewApprovalService(db, workflowEngine, notificationSvc, auditSvc)

    t.Run("approve single-step workflow", func(t *testing.T) {
        // Create request with single approval step
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        input := &dto.ApprovalDecisionInput{
            Decision: "approve",
            Comments: "Looks good",
        }

        result, err := service.ProcessDecision(
            context.Background(),
            company.ID,
            approval.ID,
            approver.ID,
            input,
        )

        require.NoError(t, err)
        assert.Equal(t, models.ApprovalStatusApproved, result.Status)
        assert.Equal(t, "approve", result.Decision)

        // Verify request is now approved
        var updatedRequest models.Request
        db.First(&updatedRequest, request.ID)
        assert.Equal(t, models.RequestStatusApproved, updatedRequest.Status)
    })

    t.Run("reject terminates workflow", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval1 := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)
        approval2 := testutil.CreateApproval(t, db, request.ID, approver.ID, 2)

        input := &dto.ApprovalDecisionInput{
            Decision: "reject",
            Comments: "Not approved",
        }

        _, err := service.ProcessDecision(
            context.Background(),
            company.ID,
            approval1.ID,
            approver.ID,
            input,
        )

        require.NoError(t, err)

        // Verify request is rejected
        var updatedRequest models.Request
        db.First(&updatedRequest, request.ID)
        assert.Equal(t, models.RequestStatusRejected, updatedRequest.Status)

        // Verify step 2 was skipped
        var skippedApproval models.Approval
        db.First(&skippedApproval, approval2.ID)
        assert.Equal(t, models.ApprovalStatusSkipped, skippedApproval.Status)
    })

    t.Run("reject requires comments", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        input := &dto.ApprovalDecisionInput{
            Decision: "reject",
            Comments: "", // Missing required comments
        }

        _, err := service.ProcessDecision(
            context.Background(),
            company.ID,
            approval.ID,
            approver.ID,
            input,
        )

        require.Error(t, err)
        assert.Contains(t, err.Error(), "Comments are required")
    })

    t.Run("cannot decide on another user's approval", func(t *testing.T) {
        otherApprover := testutil.CreateUser(t, db, company.ID, "other@test.com")
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        input := &dto.ApprovalDecisionInput{
            Decision: "approve",
        }

        _, err := service.ProcessDecision(
            context.Background(),
            company.ID,
            approval.ID,
            otherApprover.ID, // Wrong approver!
            input,
        )

        require.Error(t, err)
        assert.Contains(t, err.Error(), "not authorized")
    })

    t.Run("cannot decide twice", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        input := &dto.ApprovalDecisionInput{
            Decision: "approve",
        }

        // First decision
        _, err := service.ProcessDecision(context.Background(), company.ID, approval.ID, approver.ID, input)
        require.NoError(t, err)

        // Second decision should fail
        _, err = service.ProcessDecision(context.Background(), company.ID, approval.ID, approver.ID, input)
        require.Error(t, err)
        assert.Contains(t, err.Error(), "already been")
    })

    t.Run("tenant isolation", func(t *testing.T) {
        otherCompany := testutil.CreateCompany(t, db, "Other Corp")
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        input := &dto.ApprovalDecisionInput{Decision: "approve"}

        // Try to approve from different company
        _, err := service.ProcessDecision(
            context.Background(),
            otherCompany.ID, // Wrong company!
            approval.ID,
            approver.ID,
            input,
        )

        require.Error(t, err)
        assert.Equal(t, ErrNotFound, err)
    })
}

func TestApprovalService_Delegate(t *testing.T) {
    db := testutil.SetupTestDB(t)

    company := testutil.CreateCompany(t, db, "Test Corp")
    requester := testutil.CreateUser(t, db, company.ID, "requester@test.com")
    approver := testutil.CreateUser(t, db, company.ID, "approver@test.com")
    delegate := testutil.CreateUser(t, db, company.ID, "delegate@test.com")

    service := NewApprovalService(db, nil, &MockNotificationService{}, NewAuditService(db))

    t.Run("successful delegation", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        input := &dto.DelegateApprovalInput{
            DelegateToUserID: delegate.ID,
            Reason:           "Out of office",
        }

        newApproval, err := service.Delegate(
            context.Background(),
            company.ID,
            approval.ID,
            approver.ID,
            input,
        )

        require.NoError(t, err)
        assert.Equal(t, delegate.ID, newApproval.ApproverID)
        assert.Equal(t, models.ApprovalStatusPending, newApproval.Status)

        // Verify original was marked as skipped
        var original models.Approval
        db.First(&original, approval.ID)
        assert.Equal(t, models.ApprovalStatusSkipped, original.Status)
    })

    t.Run("cannot delegate to self", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        input := &dto.DelegateApprovalInput{
            DelegateToUserID: approver.ID, // Same user!
            Reason:           "Test",
        }

        _, err := service.Delegate(context.Background(), company.ID, approval.ID, approver.ID, input)

        require.Error(t, err)
        assert.Contains(t, err.Error(), "yourself")
    })
}
```

---

## Next Steps

Proceed to **[13-FRONTEND-ADMIN-PANEL.md](./13-FRONTEND-ADMIN-PANEL.md)** for the frontend administration interface implementation.
