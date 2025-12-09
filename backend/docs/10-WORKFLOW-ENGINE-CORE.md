# 10 - Workflow Engine Core

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Workflow Engine Architecture](#workflow-engine-architecture)
3. [State Machine Design](#state-machine-design)
4. [Workflow Definition Processing](#workflow-definition-processing)
5. [Approver Resolution](#approver-resolution)
6. [Workflow Engine Implementation](#workflow-engine-implementation)
7. [Sequential vs Parallel Approvals](#sequential-vs-parallel-approvals)
8. [Conditional Step Routing](#conditional-step-routing)
9. [Complete Data Flow](#complete-data-flow)
10. [Common Mid-Level Mistakes](#common-mid-level-mistakes)

---

## Why This Matters (Senior Perspective)

The workflow engine is the **heart** of the approval system:

```
WORKFLOW ENGINE RESPONSIBILITIES:
├── Determine which approvers should review a request
├── Handle multi-step approval chains
├── Support sequential and parallel approvals
├── Evaluate conditions for dynamic routing
├── Manage state transitions
└── Trigger notifications and audit logs
```

---

## Workflow Engine Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         WORKFLOW ENGINE COMPONENTS                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                      WORKFLOW ENGINE                                 │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                      │    │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                 │    │
│  │  │   Step      │  │  Approver   │  │  Condition  │                 │    │
│  │  │  Processor  │  │  Resolver   │  │  Evaluator  │                 │    │
│  │  └─────────────┘  └─────────────┘  └─────────────┘                 │    │
│  │         │                │                │                         │    │
│  │         └────────────────┼────────────────┘                         │    │
│  │                          │                                          │    │
│  │                          ▼                                          │    │
│  │              ┌─────────────────────┐                                │    │
│  │              │  State Manager      │                                │    │
│  │              │  (Transitions)      │                                │    │
│  │              └─────────────────────┘                                │    │
│  │                          │                                          │    │
│  │         ┌────────────────┼────────────────┐                         │    │
│  │         │                │                │                         │    │
│  │         ▼                ▼                ▼                         │    │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                 │    │
│  │  │ Notification│  │   Audit     │  │  Approval   │                 │    │
│  │  │  Trigger    │  │   Logger    │  │   Tasks     │                 │    │
│  │  └─────────────┘  └─────────────┘  └─────────────┘                 │    │
│  │                                                                      │    │
│  └──────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## State Machine Design

```
REQUEST STATE MACHINE:
═══════════════════════

     ┌─────────┐
     │  DRAFT  │ ◄── Initial state when created
     └────┬────┘
          │ submit()
          ▼
     ┌─────────────┐
     │   PENDING   │ ◄── Awaiting approval(s)
     └──────┬──────┘
            │
    ┌───────┴───────┐
    │               │
    ▼               ▼
┌─────────┐    ┌──────────┐
│APPROVED │    │ REJECTED │
└─────────┘    └──────────┘
    ▲               ▲
    │               │
    │     All steps │  Any step
    │     approved  │  rejected
    │               │
    └───────┬───────┘
            │
       ┌────┴────┐
       │ PENDING │
       └─────────┘

APPROVAL TASK STATE MACHINE:
════════════════════════════

┌─────────────┐
│   PENDING   │ ◄── Created when step is activated
└──────┬──────┘
       │
   ┌───┴───┐
   │       │
   ▼       ▼
┌────────┐ ┌──────────┐
│APPROVED│ │ REJECTED │
└────────┘ └──────────┘

   ┌─────────┐
   │ SKIPPED │ ◄── Parallel approver not needed
   └─────────┘
```

---

## Workflow Definition Processing

```go
// ============================================
// FILE: internal/models/workflow_definition.go
// PURPOSE: Workflow definition structures
// ============================================

package models

// WorkflowDefinition represents the complete workflow configuration
type WorkflowDefinition struct {
    Version  string            `json:"version"`
    Steps    []WorkflowStep    `json:"steps"`
    Settings WorkflowSettings  `json:"settings"`
}

// WorkflowStep represents a single approval step
type WorkflowStep struct {
    // Step number (1-based, same number = parallel)
    StepNumber int `json:"step_number"`

    // Human-readable name
    Name string `json:"name"`

    // How to determine approvers
    ApproverType   string         `json:"approver_type"`
    ApproverConfig ApproverConfig `json:"approver_config"`

    // Whether this step is required
    Required bool `json:"required"`

    // Conditions for when this step applies
    Conditions []StepCondition `json:"conditions,omitempty"`
}

// ApproverConfig holds approver resolution configuration
type ApproverConfig struct {
    UserID     *uint  `json:"user_id,omitempty"`      // For specific_user
    RoleID     *uint  `json:"role_id,omitempty"`      // For role
    FieldPath  string `json:"field_path,omitempty"`   // For dynamic
    LookupType string `json:"lookup_type,omitempty"`  // For dynamic
}

// StepCondition for conditional step execution
type StepCondition struct {
    Field    string      `json:"field"`    // Form field to check
    Operator string      `json:"operator"` // eq, neq, gt, lt, in
    Value    interface{} `json:"value"`    // Value to compare
}

// WorkflowSettings control overall workflow behavior
type WorkflowSettings struct {
    RequireAllApprovals    bool           `json:"require_all_approvals"`
    AllowRequesterApproval bool           `json:"allow_requester_approval"`
    AutoEscalateDays       int            `json:"auto_escalate_days,omitempty"`
    EscalationTarget       *ApproverConfig `json:"escalation_target,omitempty"`
}
```

---

## Approver Resolution

```go
// ============================================
// FILE: internal/services/approver_resolver.go
// PURPOSE: Resolve approvers based on workflow step configuration
// ============================================

package services

import (
    "context"

    "gorm.io/gorm"
    "github.com/yourcompany/approval-system/internal/database"
    "github.com/yourcompany/approval-system/internal/models"
)

type ApproverResolver struct {
    db *gorm.DB
}

func NewApproverResolver(db *gorm.DB) *ApproverResolver {
    return &ApproverResolver{db: db}
}

// ResolveApprovers determines who should approve a request for a given step
// PARAMETERS:
//   - ctx: Context with company info
//   - step: Workflow step definition
//   - request: The request being processed
//   - requester: The user who submitted the request
// RETURNS:
//   - []uint: User IDs who should approve
//   - error: Resolution errors
func (r *ApproverResolver) ResolveApprovers(
    ctx context.Context,
    step models.WorkflowStep,
    request *models.Request,
    requester *models.User,
) ([]uint, error) {
    companyID := request.CompanyID

    switch step.ApproverType {
    case "specific_user":
        // Specific user assigned
        if step.ApproverConfig.UserID != nil {
            return []uint{*step.ApproverConfig.UserID}, nil
        }

    case "role":
        // All users with specified role
        return r.getUsersByRole(companyID, *step.ApproverConfig.RoleID)

    case "requester_manager":
        // Requester's direct manager
        if requester.ManagerID != nil {
            return []uint{*requester.ManagerID}, nil
        }
        // No manager - escalate to department manager
        if requester.DepartmentID != nil {
            return r.getDepartmentManager(companyID, *requester.DepartmentID)
        }

    case "department_head":
        // Head of requester's department
        if requester.DepartmentID != nil {
            return r.getDepartmentManager(companyID, *requester.DepartmentID)
        }

    case "dynamic":
        // Resolve from form data
        return r.resolveDynamic(companyID, step.ApproverConfig, request)
    }

    return nil, nil
}

// getUsersByRole returns all active users with a specific role
func (r *ApproverResolver) getUsersByRole(companyID, roleID uint) ([]uint, error) {
    var userIDs []uint
    err := r.db.Model(&models.User{}).
        Scopes(database.ForCompany(companyID)).
        Where("role_id = ? AND status = ?", roleID, "active").
        Pluck("id", &userIDs).Error
    return userIDs, err
}

// getDepartmentManager returns the manager of a department
func (r *ApproverResolver) getDepartmentManager(companyID, departmentID uint) ([]uint, error) {
    var dept models.Department
    err := r.db.
        Scopes(database.ByIDAndCompany(departmentID, companyID)).
        First(&dept).Error
    if err != nil {
        return nil, err
    }
    if dept.ManagerID != nil {
        return []uint{*dept.ManagerID}, nil
    }
    return nil, nil
}

// resolveDynamic resolves approvers from form data
func (r *ApproverResolver) resolveDynamic(
    companyID uint,
    config models.ApproverConfig,
    request *models.Request,
) ([]uint, error) {
    // Parse form data
    var formData map[string]interface{}
    request.FormData.Unmarshal(&formData)

    // Get value from form data using field path
    value := getNestedValue(formData, config.FieldPath)
    if value == nil {
        return nil, nil
    }

    switch config.LookupType {
    case "user_field":
        // Field contains user ID directly
        if userID, ok := value.(float64); ok {
            return []uint{uint(userID)}, nil
        }

    case "department_head":
        // Field contains department ID, get its manager
        if deptID, ok := value.(float64); ok {
            return r.getDepartmentManager(companyID, uint(deptID))
        }
    }

    return nil, nil
}

// getNestedValue retrieves a value from nested map using dot notation
func getNestedValue(data map[string]interface{}, path string) interface{} {
    parts := strings.Split(path, ".")
    current := data

    for i, part := range parts {
        if val, ok := current[part]; ok {
            if i == len(parts)-1 {
                return val
            }
            if nested, ok := val.(map[string]interface{}); ok {
                current = nested
            } else {
                return nil
            }
        } else {
            return nil
        }
    }

    return nil
}
```

---

## Workflow Engine Implementation

```go
// ============================================
// FILE: internal/services/workflow_engine.go
// PURPOSE: Core workflow processing engine
// ============================================

package services

import (
    "context"
    "encoding/json"
    "time"

    "gorm.io/gorm"
    "github.com/yourcompany/approval-system/internal/models"
    apperrors "github.com/yourcompany/approval-system/pkg/errors"
)

type WorkflowEngine struct {
    db               *gorm.DB
    approverResolver *ApproverResolver
    notificationSvc  *NotificationService
    auditSvc         *AuditService
}

func NewWorkflowEngine(
    db *gorm.DB,
    approverResolver *ApproverResolver,
    notificationSvc *NotificationService,
    auditSvc *AuditService,
) *WorkflowEngine {
    return &WorkflowEngine{
        db:               db,
        approverResolver: approverResolver,
        notificationSvc:  notificationSvc,
        auditSvc:         auditSvc,
    }
}

// Start initiates the workflow for a request
// CALLED: When user submits a request
// EFFECT: Creates approval tasks for first step(s)
func (e *WorkflowEngine) Start(ctx context.Context, request *models.Request) error {
    // Load workflow definition
    var workflow models.Workflow
    if err := e.db.First(&workflow, request.WorkflowID).Error; err != nil {
        return apperrors.Wrap(err, "workflow not found")
    }

    // Parse workflow definition
    var definition models.WorkflowDefinition
    if err := json.Unmarshal(workflow.Definition, &definition); err != nil {
        return apperrors.Wrap(err, "invalid workflow definition")
    }

    // Load requester
    var requester models.User
    if err := e.db.First(&requester, request.RequesterID).Error; err != nil {
        return apperrors.Wrap(err, "requester not found")
    }

    return e.db.Transaction(func(tx *gorm.DB) error {
        // Update request status to pending
        now := time.Now()
        request.Status = models.RequestStatusPending
        request.SubmittedAt = &now
        request.CurrentStep = 1

        if err := tx.Save(request).Error; err != nil {
            return err
        }

        // Create approval tasks for first step(s)
        if err := e.createStepApprovals(ctx, tx, request, &definition, &requester, 1); err != nil {
            return err
        }

        // Log audit
        e.auditSvc.Log(ctx, "request", request.ID, "submit", nil)

        return nil
    })
}

// createStepApprovals creates approval tasks for a specific step number
func (e *WorkflowEngine) createStepApprovals(
    ctx context.Context,
    tx *gorm.DB,
    request *models.Request,
    definition *models.WorkflowDefinition,
    requester *models.User,
    stepNumber int,
) error {
    // Find all steps with this step number (could be multiple for parallel)
    var stepsToProcess []models.WorkflowStep
    for _, step := range definition.Steps {
        if step.StepNumber == stepNumber {
            stepsToProcess = append(stepsToProcess, step)
        }
    }

    if len(stepsToProcess) == 0 {
        // No more steps - mark as approved
        return e.completeRequest(ctx, tx, request, models.RequestStatusApproved)
    }

    for _, step := range stepsToProcess {
        // Evaluate conditions
        if !e.evaluateConditions(step.Conditions, request) {
            continue // Skip this step
        }

        // Resolve approvers
        approverIDs, err := e.approverResolver.ResolveApprovers(ctx, step, request, requester)
        if err != nil {
            return err
        }

        if len(approverIDs) == 0 && step.Required {
            return apperrors.NewValidationError("workflow", "No approvers found for required step: "+step.Name)
        }

        // Filter out requester if not allowed to self-approve
        if !definition.Settings.AllowRequesterApproval {
            approverIDs = filterOut(approverIDs, request.RequesterID)
        }

        // Create approval task for each approver
        for _, approverID := range approverIDs {
            approval := &models.Approval{
                CompanyID:  request.CompanyID,
                RequestID:  request.ID,
                ApproverID: approverID,
                StepNumber: step.StepNumber,
                StepName:   step.Name,
                Status:     models.ApprovalStatusPending,
            }

            // Set due date if SLA configured
            if definition.Settings.AutoEscalateDays > 0 {
                dueAt := time.Now().AddDate(0, 0, definition.Settings.AutoEscalateDays)
                approval.DueAt = &dueAt
            }

            if err := tx.Create(approval).Error; err != nil {
                return err
            }

            // Send notification
            go e.notificationSvc.NotifyApprovalRequired(ctx, approval)
        }
    }

    return nil
}

// ProcessApproval handles an approval decision
// CALLED: When approver approves or rejects
func (e *WorkflowEngine) ProcessApproval(
    ctx context.Context,
    approvalID uint,
    decision string, // "approved" or "rejected"
    comments string,
) error {
    return e.db.Transaction(func(tx *gorm.DB) error {
        // Get approval with locking
        var approval models.Approval
        if err := tx.Set("gorm:query_option", "FOR UPDATE").
            First(&approval, approvalID).Error; err != nil {
            return apperrors.ErrNotFound
        }

        // Validate status
        if approval.Status != models.ApprovalStatusPending {
            return apperrors.NewValidationError("approval", "Approval already processed")
        }

        // Update approval
        now := time.Now()
        approval.Status = models.ApprovalStatus(decision)
        approval.Comments = comments
        approval.DecidedAt = &now

        if err := tx.Save(&approval).Error; err != nil {
            return err
        }

        // Get request
        var request models.Request
        if err := tx.First(&request, approval.RequestID).Error; err != nil {
            return err
        }

        // Get workflow definition
        var workflow models.Workflow
        tx.First(&workflow, request.WorkflowID)
        var definition models.WorkflowDefinition
        json.Unmarshal(workflow.Definition, &definition)

        // Process based on decision
        if decision == "rejected" {
            // Rejection ends the workflow
            return e.completeRequest(ctx, tx, &request, models.RequestStatusRejected)
        }

        // Check if step is complete
        if e.isStepComplete(tx, &request, approval.StepNumber, &definition) {
            // Move to next step
            nextStep := approval.StepNumber + 1

            // Load requester
            var requester models.User
            tx.First(&requester, request.RequesterID)

            request.CurrentStep = nextStep
            tx.Save(&request)

            // Create approvals for next step
            return e.createStepApprovals(ctx, tx, &request, &definition, &requester, nextStep)
        }

        return nil
    })
}

// isStepComplete checks if all required approvals for a step are done
func (e *WorkflowEngine) isStepComplete(
    tx *gorm.DB,
    request *models.Request,
    stepNumber int,
    definition *models.WorkflowDefinition,
) bool {
    // Count pending approvals for this step
    var pendingCount int64
    tx.Model(&models.Approval{}).
        Where("request_id = ? AND step_number = ? AND status = ?",
            request.ID, stepNumber, models.ApprovalStatusPending).
        Count(&pendingCount)

    if pendingCount > 0 {
        if definition.Settings.RequireAllApprovals {
            return false // Need all approvers
        }
        // Any approval is sufficient - mark others as skipped
        tx.Model(&models.Approval{}).
            Where("request_id = ? AND step_number = ? AND status = ?",
                request.ID, stepNumber, models.ApprovalStatusPending).
            Update("status", models.ApprovalStatusSkipped)
    }

    return true
}

// completeRequest finalizes the request
func (e *WorkflowEngine) completeRequest(
    ctx context.Context,
    tx *gorm.DB,
    request *models.Request,
    status models.RequestStatus,
) error {
    now := time.Now()
    request.Status = status
    request.CompletedAt = &now

    if err := tx.Save(request).Error; err != nil {
        return err
    }

    // Send notification to requester
    go e.notificationSvc.NotifyRequestCompleted(ctx, request)

    // Log audit
    e.auditSvc.Log(ctx, "request", request.ID, string(status), nil)

    return nil
}

// evaluateConditions checks if step conditions are met
func (e *WorkflowEngine) evaluateConditions(
    conditions []models.StepCondition,
    request *models.Request,
) bool {
    if len(conditions) == 0 {
        return true
    }

    var formData map[string]interface{}
    request.FormData.Unmarshal(&formData)

    for _, cond := range conditions {
        if !e.evaluateCondition(cond, formData) {
            return false
        }
    }

    return true
}

func (e *WorkflowEngine) evaluateCondition(
    cond models.StepCondition,
    formData map[string]interface{},
) bool {
    fieldValue := formData[cond.Field]

    switch cond.Operator {
    case "eq":
        return fmt.Sprintf("%v", fieldValue) == fmt.Sprintf("%v", cond.Value)
    case "neq":
        return fmt.Sprintf("%v", fieldValue) != fmt.Sprintf("%v", cond.Value)
    case "gt":
        return toFloat(fieldValue) > toFloat(cond.Value)
    case "lt":
        return toFloat(fieldValue) < toFloat(cond.Value)
    case "gte":
        return toFloat(fieldValue) >= toFloat(cond.Value)
    case "lte":
        return toFloat(fieldValue) <= toFloat(cond.Value)
    case "in":
        if arr, ok := cond.Value.([]interface{}); ok {
            for _, v := range arr {
                if fmt.Sprintf("%v", fieldValue) == fmt.Sprintf("%v", v) {
                    return true
                }
            }
        }
        return false
    }

    return true
}

// Helper functions
func filterOut(ids []uint, exclude uint) []uint {
    result := make([]uint, 0, len(ids))
    for _, id := range ids {
        if id != exclude {
            result = append(result, id)
        }
    }
    return result
}

func toFloat(v interface{}) float64 {
    switch val := v.(type) {
    case float64:
        return val
    case int:
        return float64(val)
    case string:
        f, _ := strconv.ParseFloat(val, 64)
        return f
    }
    return 0
}
```

---

## Sequential vs Parallel Approvals

```
SEQUENTIAL APPROVALS (step_number is different):
═══════════════════════════════════════════════
Step 1: Manager Approval
    ↓ (wait for approval)
Step 2: HR Approval
    ↓ (wait for approval)
Step 3: Finance Approval
    ↓
APPROVED

PARALLEL APPROVALS (same step_number):
═════════════════════════════════════
Step 1: Manager Approval ─┐
                          ├─→ All must approve → Step 2
Step 1: Team Lead Approval┘

When require_all_approvals = true:
  ALL approvers at same step must approve

When require_all_approvals = false:
  ANY approver can approve, others are skipped
```

---

## Complete Data Flow

```
REQUEST SUBMISSION AND APPROVAL FLOW:

1. USER SUBMITS REQUEST
   POST /api/v1/requests
   ├── Validate form data against template
   ├── Create request with status=draft
   └── If auto_submit: call WorkflowEngine.Start()

2. WORKFLOW ENGINE START
   ├── Parse workflow definition
   ├── Update request: status=pending, current_step=1
   ├── For step_number=1:
   │   ├── Evaluate conditions
   │   ├── Resolve approvers based on approver_type
   │   └── Create Approval tasks
   └── Send notifications to approvers

3. APPROVER VIEWS PENDING APPROVALS
   GET /api/v1/approvals/pending
   └── Returns approvals where approver_id=current_user AND status=pending

4. APPROVER MAKES DECISION
   POST /api/v1/approvals/:id/approve (or /reject)
   ├── Update approval: status=approved, decided_at=now
   ├── If REJECTED:
   │   └── Complete request as rejected
   ├── If APPROVED and step complete:
   │   ├── Increment current_step
   │   ├── Create approvals for next step
   │   └── Or complete if no more steps
   └── Send notifications

5. REQUEST COMPLETED
   └── Status = approved/rejected, completed_at = now
```

---

## Common Mid-Level Mistakes

### Mistake 1: Not Handling Missing Approvers

```go
// WRONG: Assume approvers always exist
approverIDs, _ := resolver.ResolveApprovers(...)
// What if approverIDs is empty?

// CORRECT: Handle missing approvers
if len(approverIDs) == 0 && step.Required {
    return errors.New("no approvers found for required step")
}
```

### Mistake 2: Race Conditions in Parallel Approvals

```go
// WRONG: Not using transaction or locking
func ProcessApproval(approvalID uint) {
    approval := getApproval(approvalID)
    // Another request might process same approval
    approval.Status = "approved"
    save(approval)
}

// CORRECT: Use SELECT FOR UPDATE
func ProcessApproval(approvalID uint) error {
    return db.Transaction(func(tx *gorm.DB) error {
        var approval Approval
        tx.Set("gorm:query_option", "FOR UPDATE").First(&approval, approvalID)
        if approval.Status != "pending" {
            return errors.New("already processed")
        }
        approval.Status = "approved"
        return tx.Save(&approval).Error
    })
}
```

---

## Next Steps

Proceed to **[11-REQUEST-SUBMISSION-FLOW.md](./11-REQUEST-SUBMISSION-FLOW.md)** for the request submission implementation.
