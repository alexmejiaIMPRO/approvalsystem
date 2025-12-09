# 18. Testing Strategy

## Why This Matters (Senior Perspective)

Testing is not optional for production systems. A senior developer understands that proper testing:

1. **Prevents Regressions**: Changes don't break existing functionality
2. **Documents Behavior**: Tests serve as executable documentation
3. **Enables Refactoring**: Safe to improve code with test coverage
4. **Catches Edge Cases**: Systematic testing finds issues manual testing misses

This module defines the testing strategy and provides comprehensive test implementations.

---

## Testing Pyramid

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           TESTING PYRAMID                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│                            /\                                               │
│                           /  \         E2E Tests                            │
│                          /    \        (Few, Slow, High Confidence)         │
│                         /------\                                            │
│                        /        \      Integration Tests                    │
│                       /          \     (Some, Medium Speed)                 │
│                      /------------\                                         │
│                     /              \   Unit Tests                           │
│                    /________________\  (Many, Fast, Focused)                │
│                                                                              │
│  DISTRIBUTION GUIDELINE:                                                    │
│  ├── Unit Tests: 70%        - Test individual functions/methods            │
│  ├── Integration Tests: 20% - Test component interactions                  │
│  └── E2E Tests: 10%         - Test critical user flows                     │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Backend Testing Setup

### internal/testutil/setup.go

```go
// Package testutil provides testing utilities and helpers.
// This package is only compiled in test builds.
package testutil

import (
    "os"
    "testing"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"

    "approvalsystem/internal/models"
)

// =============================================================================
// DATABASE SETUP
// =============================================================================

// SetupTestDB creates an in-memory SQLite database for testing.
// Each test gets a fresh database to ensure isolation.
//
// Usage:
//
//	func TestSomething(t *testing.T) {
//	    db := testutil.SetupTestDB(t)
//	    // Use db for testing
//	}
func SetupTestDB(t *testing.T) *gorm.DB {
    t.Helper()

    // Use in-memory SQLite for fast, isolated tests
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Silent), // Quiet during tests
    })

    if err != nil {
        t.Fatalf("Failed to connect to test database: %v", err)
    }

    // Run migrations
    err = db.AutoMigrate(
        &models.Company{},
        &models.Role{},
        &models.Department{},
        &models.User{},
        &models.FormTemplate{},
        &models.Workflow{},
        &models.Request{},
        &models.Approval{},
        &models.AuditLog{},
        &models.Notification{},
        &models.RefreshToken{},
    )

    if err != nil {
        t.Fatalf("Failed to migrate test database: %v", err)
    }

    // Cleanup on test completion
    t.Cleanup(func() {
        sqlDB, _ := db.DB()
        sqlDB.Close()
    })

    return db
}

// SetupTestDBWithFile creates a file-based SQLite database.
// Use this when you need to inspect the database after tests.
func SetupTestDBWithFile(t *testing.T, filename string) *gorm.DB {
    t.Helper()

    // Remove existing file
    os.Remove(filename)

    db, err := gorm.Open(sqlite.Open(filename), &gorm.Config{})
    if err != nil {
        t.Fatalf("Failed to create test database: %v", err)
    }

    // Run migrations
    db.AutoMigrate(
        &models.Company{},
        &models.Role{},
        &models.User{},
        // ... other models
    )

    t.Cleanup(func() {
        sqlDB, _ := db.DB()
        sqlDB.Close()
        os.Remove(filename)
    })

    return db
}

// =============================================================================
// TEST DATA FACTORIES
// =============================================================================

// CreateCompany creates a test company.
func CreateCompany(t *testing.T, db *gorm.DB, name string) *models.Company {
    t.Helper()

    company := &models.Company{
        Name:     name,
        Domain:   name + ".test.com",
        IsActive: true,
    }

    if err := db.Create(company).Error; err != nil {
        t.Fatalf("Failed to create test company: %v", err)
    }

    return company
}

// CreateRole creates a test role.
func CreateRole(t *testing.T, db *gorm.DB, companyID uint, name string, permissions ...string) *models.Role {
    t.Helper()

    perms := permissions
    if len(perms) == 0 {
        perms = []string{"requests:create", "requests:read"}
    }

    role := &models.Role{
        CompanyID:   companyID,
        Name:        name,
        Description: "Test role",
        Permissions: strings.Join(perms, ","),
        IsSystem:    false,
    }

    if err := db.Create(role).Error; err != nil {
        t.Fatalf("Failed to create test role: %v", err)
    }

    return role
}

// CreateUser creates a test user with password "password123".
func CreateUser(t *testing.T, db *gorm.DB, companyID uint, email string) *models.User {
    t.Helper()

    // Create default role if needed
    var role models.Role
    result := db.Where("company_id = ?", companyID).First(&role)
    if result.Error != nil {
        role = *CreateRole(t, db, companyID, "Employee")
    }

    hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

    user := &models.User{
        CompanyID:    companyID,
        Email:        email,
        PasswordHash: string(hashedPassword),
        FirstName:    "Test",
        LastName:     "User",
        RoleID:       role.ID,
        IsActive:     true,
    }

    if err := db.Create(user).Error; err != nil {
        t.Fatalf("Failed to create test user: %v", err)
    }

    return user
}

// CreateFormTemplate creates a test form template.
func CreateFormTemplate(t *testing.T, db *gorm.DB, companyID uint, name string) *models.FormTemplate {
    t.Helper()

    fields := `[
        {"name": "reason", "label": "Reason", "type": "textarea", "required": true},
        {"name": "start_date", "label": "Start Date", "type": "date", "required": true},
        {"name": "end_date", "label": "End Date", "type": "date", "required": true}
    ]`

    template := &models.FormTemplate{
        CompanyID:   companyID,
        Name:        name,
        Description: "Test form template",
        Fields:      fields,
        Category:    "Leave",
        IsActive:    true,
    }

    if err := db.Create(template).Error; err != nil {
        t.Fatalf("Failed to create test form template: %v", err)
    }

    return template
}

// CreateWorkflow creates a test workflow with a single approval step.
func CreateWorkflow(t *testing.T, db *gorm.DB, companyID, formTemplateID, approverID uint) *models.Workflow {
    t.Helper()

    definition := fmt.Sprintf(`{
        "steps": [
            {
                "step_number": 1,
                "name": "Manager Approval",
                "approver": {
                    "type": "specific_user",
                    "user_id": %d
                }
            }
        ]
    }`, approverID)

    workflow := &models.Workflow{
        CompanyID:      companyID,
        FormTemplateID: formTemplateID,
        Name:           "Test Workflow",
        Description:    "Single step approval",
        Definition:     definition,
        IsActive:       true,
    }

    if err := db.Create(workflow).Error; err != nil {
        t.Fatalf("Failed to create test workflow: %v", err)
    }

    return workflow
}

// CreateRequest creates a test request.
func CreateRequest(t *testing.T, db *gorm.DB, companyID, requesterID uint, status string) *models.Request {
    t.Helper()

    // Get or create form template
    var template models.FormTemplate
    result := db.Where("company_id = ?", companyID).First(&template)
    if result.Error != nil {
        template = *CreateFormTemplate(t, db, companyID, "Test Form")
    }

    // Get or create workflow
    var workflow models.Workflow
    result = db.Where("company_id = ?", companyID).First(&workflow)
    if result.Error != nil {
        // Need an approver
        approver := CreateUser(t, db, companyID, "approver@test.com")
        workflow = *CreateWorkflow(t, db, companyID, template.ID, approver.ID)
    }

    request := &models.Request{
        CompanyID:      companyID,
        RequesterID:    requesterID,
        FormTemplateID: template.ID,
        WorkflowID:     workflow.ID,
        Title:          "Test Request",
        FormData:       `{"reason": "Testing", "start_date": "2024-01-01", "end_date": "2024-01-05"}`,
        Status:         status,
        Priority:       "normal",
        CurrentStep:    1,
    }

    if err := db.Create(request).Error; err != nil {
        t.Fatalf("Failed to create test request: %v", err)
    }

    return request
}

// CreateApproval creates a test approval.
func CreateApproval(t *testing.T, db *gorm.DB, requestID, approverID uint, stepNumber int) *models.Approval {
    t.Helper()

    approval := &models.Approval{
        RequestID:  requestID,
        StepNumber: stepNumber,
        StepName:   fmt.Sprintf("Step %d", stepNumber),
        ApproverID: approverID,
        Status:     models.ApprovalStatusPending,
    }

    if err := db.Create(approval).Error; err != nil {
        t.Fatalf("Failed to create test approval: %v", err)
    }

    return approval
}

// =============================================================================
// ASSERTIONS
// =============================================================================

// AssertNoError fails the test if error is not nil.
func AssertNoError(t *testing.T, err error) {
    t.Helper()
    if err != nil {
        t.Fatalf("Unexpected error: %v", err)
    }
}

// AssertError fails the test if error is nil.
func AssertError(t *testing.T, err error) {
    t.Helper()
    if err == nil {
        t.Fatal("Expected error but got nil")
    }
}

// AssertEqual fails if expected != actual.
func AssertEqual(t *testing.T, expected, actual interface{}) {
    t.Helper()
    if expected != actual {
        t.Fatalf("Expected %v but got %v", expected, actual)
    }
}
```

---

## Unit Tests

### internal/services/form_validator_test.go

```go
package services

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"

    "approvalsystem/internal/models"
)

func TestFormValidator_Validate(t *testing.T) {
    validator := NewFormValidator()

    // Setup: Create a form template with various field types
    template := &models.FormTemplate{
        Fields: `[
            {
                "name": "title",
                "label": "Title",
                "type": "text",
                "required": true,
                "validation": {
                    "min_length": 5,
                    "max_length": 100
                }
            },
            {
                "name": "amount",
                "label": "Amount",
                "type": "number",
                "required": true,
                "validation": {
                    "min": 0,
                    "max": 10000
                }
            },
            {
                "name": "email",
                "label": "Email",
                "type": "email",
                "required": false
            },
            {
                "name": "start_date",
                "label": "Start Date",
                "type": "date",
                "required": true
            },
            {
                "name": "notes",
                "label": "Notes",
                "type": "textarea",
                "required": false
            }
        ]`,
    }

    t.Run("valid data passes validation", func(t *testing.T) {
        formData := map[string]interface{}{
            "title":      "Expense Report",
            "amount":     500.00,
            "email":      "test@example.com",
            "start_date": "2024-01-15",
            "notes":      "Business travel",
        }

        errors := validator.Validate(template, formData)

        assert.Empty(t, errors)
    })

    t.Run("missing required field", func(t *testing.T) {
        formData := map[string]interface{}{
            "amount": 500.00,
            // Missing required "title" and "start_date"
        }

        errors := validator.Validate(template, formData)

        assert.Len(t, errors, 2)
        assert.Contains(t, errors[0].Message, "required")
    })

    t.Run("string too short", func(t *testing.T) {
        formData := map[string]interface{}{
            "title":      "Hi", // Min length is 5
            "amount":     500.00,
            "start_date": "2024-01-15",
        }

        errors := validator.Validate(template, formData)

        assert.Len(t, errors, 1)
        assert.Equal(t, "title", errors[0].Field)
        assert.Contains(t, errors[0].Message, "at least 5")
    })

    t.Run("number out of range", func(t *testing.T) {
        formData := map[string]interface{}{
            "title":      "Valid Title",
            "amount":     15000.00, // Max is 10000
            "start_date": "2024-01-15",
        }

        errors := validator.Validate(template, formData)

        assert.Len(t, errors, 1)
        assert.Equal(t, "amount", errors[0].Field)
        assert.Contains(t, errors[0].Message, "maximum")
    })

    t.Run("invalid email format", func(t *testing.T) {
        formData := map[string]interface{}{
            "title":      "Valid Title",
            "amount":     500.00,
            "email":      "not-an-email",
            "start_date": "2024-01-15",
        }

        errors := validator.Validate(template, formData)

        assert.Len(t, errors, 1)
        assert.Equal(t, "email", errors[0].Field)
    })

    t.Run("optional fields can be empty", func(t *testing.T) {
        formData := map[string]interface{}{
            "title":      "Valid Title",
            "amount":     500.00,
            "start_date": "2024-01-15",
            // email and notes are optional
        }

        errors := validator.Validate(template, formData)

        assert.Empty(t, errors)
    })
}

func TestFormValidator_ConditionalFields(t *testing.T) {
    validator := NewFormValidator()

    template := &models.FormTemplate{
        Fields: `[
            {
                "name": "expense_type",
                "label": "Expense Type",
                "type": "select",
                "required": true,
                "options": [
                    {"value": "travel", "label": "Travel"},
                    {"value": "equipment", "label": "Equipment"}
                ]
            },
            {
                "name": "destination",
                "label": "Destination",
                "type": "text",
                "required": true,
                "condition": {
                    "field": "expense_type",
                    "operator": "equals",
                    "value": "travel"
                }
            },
            {
                "name": "equipment_name",
                "label": "Equipment Name",
                "type": "text",
                "required": true,
                "condition": {
                    "field": "expense_type",
                    "operator": "equals",
                    "value": "equipment"
                }
            }
        ]`,
    }

    t.Run("conditional field required when condition met", func(t *testing.T) {
        formData := map[string]interface{}{
            "expense_type": "travel",
            // Missing destination (required when expense_type is travel)
        }

        errors := validator.Validate(template, formData)

        assert.Len(t, errors, 1)
        assert.Equal(t, "destination", errors[0].Field)
    })

    t.Run("conditional field not required when condition not met", func(t *testing.T) {
        formData := map[string]interface{}{
            "expense_type":   "equipment",
            "equipment_name": "Laptop",
            // destination is not required because expense_type is not "travel"
        }

        errors := validator.Validate(template, formData)

        assert.Empty(t, errors)
    })
}
```

---

## Integration Tests

### internal/services/request_service_integration_test.go

```go
// +build integration

package services_test

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/models"
    "approvalsystem/internal/services"
    "approvalsystem/internal/testutil"
)

func TestRequestService_CreateAndApprove_Integration(t *testing.T) {
    // Setup
    db := testutil.SetupTestDB(t)

    company := testutil.CreateCompany(t, db, "Integration Test Corp")
    requester := testutil.CreateUser(t, db, company.ID, "requester@test.com")
    approver := testutil.CreateUser(t, db, company.ID, "approver@test.com")
    formTemplate := testutil.CreateFormTemplate(t, db, company.ID, "Leave Request")
    workflow := testutil.CreateWorkflow(t, db, company.ID, formTemplate.ID, approver.ID)

    // Create services
    formValidator := services.NewFormValidator()
    workflowEngine := services.NewWorkflowEngine(db)
    notificationSvc := &testutil.MockNotificationService{}
    auditSvc := services.NewAuditService(db)

    requestSvc := services.NewRequestService(db, formValidator, workflowEngine, notificationSvc, auditSvc)
    approvalSvc := services.NewApprovalService(db, workflowEngine, notificationSvc, auditSvc)

    ctx := context.Background()

    // Test: Create request
    t.Run("create request starts workflow", func(t *testing.T) {
        input := &dto.CreateRequestInput{
            FormTemplateID: formTemplate.ID,
            Title:          "Vacation Request",
            FormData: map[string]interface{}{
                "reason":     "Holiday travel",
                "start_date": "2024-12-20",
                "end_date":   "2024-12-27",
            },
            Priority: "normal",
        }

        request, err := requestSvc.Create(ctx, company.ID, requester.ID, input)

        require.NoError(t, err)
        assert.NotNil(t, request)
        assert.Equal(t, models.RequestStatusPending, request.Status)
        assert.Equal(t, 1, request.CurrentStep)

        // Verify approval was created
        var approvals []models.Approval
        db.Where("request_id = ?", request.ID).Find(&approvals)
        assert.Len(t, approvals, 1)
        assert.Equal(t, approver.ID, approvals[0].ApproverID)
        assert.Equal(t, models.ApprovalStatusPending, approvals[0].Status)
    })

    // Test: Approve request
    t.Run("approval completes workflow", func(t *testing.T) {
        // Create a fresh request for this test
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        decisionInput := &dto.ApprovalDecisionInput{
            Decision: "approve",
            Comments: "Looks good, approved!",
        }

        updatedApproval, err := approvalSvc.ProcessDecision(
            ctx, company.ID, approval.ID, approver.ID, decisionInput,
        )

        require.NoError(t, err)
        assert.Equal(t, models.ApprovalStatusApproved, updatedApproval.Status)
        assert.Equal(t, "approve", updatedApproval.Decision)

        // Verify request status updated
        var updatedRequest models.Request
        db.First(&updatedRequest, request.ID)
        assert.Equal(t, models.RequestStatusApproved, updatedRequest.Status)
        assert.NotNil(t, updatedRequest.CompletedAt)
    })

    // Test: Reject request
    t.Run("rejection terminates workflow", func(t *testing.T) {
        request := testutil.CreateRequest(t, db, company.ID, requester.ID, models.RequestStatusPending)
        approval := testutil.CreateApproval(t, db, request.ID, approver.ID, 1)

        decisionInput := &dto.ApprovalDecisionInput{
            Decision: "reject",
            Comments: "Insufficient justification",
        }

        _, err := approvalSvc.ProcessDecision(
            ctx, company.ID, approval.ID, approver.ID, decisionInput,
        )

        require.NoError(t, err)

        // Verify request rejected
        var updatedRequest models.Request
        db.First(&updatedRequest, request.ID)
        assert.Equal(t, models.RequestStatusRejected, updatedRequest.Status)
    })
}

func TestRequestService_TenantIsolation_Integration(t *testing.T) {
    db := testutil.SetupTestDB(t)

    // Create two companies
    company1 := testutil.CreateCompany(t, db, "Company One")
    company2 := testutil.CreateCompany(t, db, "Company Two")

    user1 := testutil.CreateUser(t, db, company1.ID, "user@company1.com")
    user2 := testutil.CreateUser(t, db, company2.ID, "user@company2.com")

    formTemplate1 := testutil.CreateFormTemplate(t, db, company1.ID, "Form 1")
    testutil.CreateWorkflow(t, db, company1.ID, formTemplate1.ID, user1.ID)

    requestSvc := services.NewRequestService(
        db,
        services.NewFormValidator(),
        services.NewWorkflowEngine(db),
        &testutil.MockNotificationService{},
        services.NewAuditService(db),
    )

    ctx := context.Background()

    t.Run("user cannot access other company form template", func(t *testing.T) {
        input := &dto.CreateRequestInput{
            FormTemplateID: formTemplate1.ID, // Belongs to company1
            Title:          "Cross-tenant attack",
            FormData:       map[string]interface{}{},
        }

        // User from company2 tries to use company1's form template
        _, err := requestSvc.Create(ctx, company2.ID, user2.ID, input)

        assert.Error(t, err)
        assert.Contains(t, err.Error(), "not found")
    })

    t.Run("user cannot see other company requests", func(t *testing.T) {
        // Create request in company1
        request := testutil.CreateRequest(t, db, company1.ID, user1.ID, models.RequestStatusPending)

        // User from company2 tries to access it
        _, err := requestSvc.GetByID(ctx, company2.ID, request.ID)

        assert.Error(t, err)
        assert.Equal(t, services.ErrNotFound, err)
    })
}
```

---

## API Handler Tests

### internal/handlers/request_handler_test.go

```go
package handlers_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/handlers"
    "approvalsystem/internal/middleware"
    "approvalsystem/internal/models"
    "approvalsystem/internal/services"
    "approvalsystem/internal/testutil"
)

func setupTestRouter(t *testing.T) (*gin.Engine, *gorm.DB, *models.User) {
    gin.SetMode(gin.TestMode)

    db := testutil.SetupTestDB(t)
    company := testutil.CreateCompany(t, db, "Test Corp")
    user := testutil.CreateUser(t, db, company.ID, "test@test.com")

    router := gin.New()

    // Setup services
    requestSvc := services.NewRequestService(
        db,
        services.NewFormValidator(),
        services.NewWorkflowEngine(db),
        &testutil.MockNotificationService{},
        services.NewAuditService(db),
    )

    // Setup handler
    requestHandler := handlers.NewRequestHandler(requestSvc)

    // Setup auth middleware that injects test user
    authMiddleware := func(c *gin.Context) {
        c.Set("claims", &middleware.Claims{
            UserID:    user.ID,
            CompanyID: company.ID,
            Email:     user.Email,
        })
        c.Next()
    }

    // Register routes
    api := router.Group("/api")
    requestHandler.RegisterRoutes(api, authMiddleware, nil)

    return router, db, user
}

func TestRequestHandler_Create(t *testing.T) {
    router, db, user := setupTestRouter(t)

    // Create form template and workflow
    company := &models.Company{}
    db.First(company, user.CompanyID)
    formTemplate := testutil.CreateFormTemplate(t, db, company.ID, "Leave Request")
    testutil.CreateWorkflow(t, db, company.ID, formTemplate.ID, user.ID)

    t.Run("successful creation returns 201", func(t *testing.T) {
        input := dto.CreateRequestInput{
            FormTemplateID: formTemplate.ID,
            Title:          "Vacation Request",
            FormData: map[string]interface{}{
                "reason":     "Holiday",
                "start_date": "2024-12-20",
                "end_date":   "2024-12-27",
            },
            Priority: "normal",
        }

        body, _ := json.Marshal(input)
        req := httptest.NewRequest("POST", "/api/requests", bytes.NewReader(body))
        req.Header.Set("Content-Type", "application/json")
        rec := httptest.NewRecorder()

        router.ServeHTTP(rec, req)

        assert.Equal(t, http.StatusCreated, rec.Code)

        var response dto.RequestResponse
        err := json.Unmarshal(rec.Body.Bytes(), &response)
        require.NoError(t, err)
        assert.Equal(t, "Vacation Request", response.Title)
        assert.Equal(t, "pending", response.Status)
    })

    t.Run("invalid form template returns 400", func(t *testing.T) {
        input := dto.CreateRequestInput{
            FormTemplateID: 99999, // Non-existent
            Title:          "Test",
            FormData:       map[string]interface{}{},
        }

        body, _ := json.Marshal(input)
        req := httptest.NewRequest("POST", "/api/requests", bytes.NewReader(body))
        req.Header.Set("Content-Type", "application/json")
        rec := httptest.NewRecorder()

        router.ServeHTTP(rec, req)

        assert.Equal(t, http.StatusBadRequest, rec.Code)
    })

    t.Run("missing required fields returns 400", func(t *testing.T) {
        input := dto.CreateRequestInput{
            FormTemplateID: formTemplate.ID,
            // Missing title
            FormData: map[string]interface{}{},
        }

        body, _ := json.Marshal(input)
        req := httptest.NewRequest("POST", "/api/requests", bytes.NewReader(body))
        req.Header.Set("Content-Type", "application/json")
        rec := httptest.NewRecorder()

        router.ServeHTTP(rec, req)

        assert.Equal(t, http.StatusBadRequest, rec.Code)
    })
}

func TestRequestHandler_List(t *testing.T) {
    router, db, user := setupTestRouter(t)

    // Create some requests
    for i := 0; i < 5; i++ {
        testutil.CreateRequest(t, db, user.CompanyID, user.ID, models.RequestStatusPending)
    }

    t.Run("returns paginated results", func(t *testing.T) {
        req := httptest.NewRequest("GET", "/api/requests?page=1&page_size=3", nil)
        rec := httptest.NewRecorder()

        router.ServeHTTP(rec, req)

        assert.Equal(t, http.StatusOK, rec.Code)

        var response dto.RequestListResponse
        err := json.Unmarshal(rec.Body.Bytes(), &response)
        require.NoError(t, err)
        assert.Len(t, response.Requests, 3)
        assert.Equal(t, int64(5), response.Total)
        assert.Equal(t, 2, response.TotalPages)
    })

    t.Run("filters by status", func(t *testing.T) {
        // Create an approved request
        testutil.CreateRequest(t, db, user.CompanyID, user.ID, models.RequestStatusApproved)

        req := httptest.NewRequest("GET", "/api/requests?status=approved", nil)
        rec := httptest.NewRecorder()

        router.ServeHTTP(rec, req)

        assert.Equal(t, http.StatusOK, rec.Code)

        var response dto.RequestListResponse
        json.Unmarshal(rec.Body.Bytes(), &response)
        assert.Equal(t, int64(1), response.Total)
    })
}
```

---

## Frontend Testing

### components/forms/dynamic-form.test.tsx

```tsx
// Dynamic form component tests using React Testing Library.

import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { DynamicForm } from "./dynamic-form";
import { FormTemplate } from "@/types/form";

// Mock form template
const mockTemplate: FormTemplate = {
  id: 1,
  name: "Test Form",
  description: "A test form",
  fields: [
    {
      name: "title",
      label: "Title",
      type: "text",
      required: true,
      validation: { min_length: 5 },
    },
    {
      name: "amount",
      label: "Amount",
      type: "number",
      required: true,
      validation: { min: 0, max: 1000 },
    },
    {
      name: "category",
      label: "Category",
      type: "select",
      required: true,
      options: [
        { value: "travel", label: "Travel" },
        { value: "equipment", label: "Equipment" },
      ],
    },
    {
      name: "notes",
      label: "Notes",
      type: "textarea",
      required: false,
    },
  ],
  category: "Test",
  is_active: true,
};

describe("DynamicForm", () => {
  const mockOnSubmit = jest.fn();

  beforeEach(() => {
    mockOnSubmit.mockClear();
  });

  it("renders all fields from template", () => {
    render(<DynamicForm template={mockTemplate} onSubmit={mockOnSubmit} />);

    expect(screen.getByLabelText(/title/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/amount/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/category/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/notes/i)).toBeInTheDocument();
  });

  it("shows required indicator for required fields", () => {
    render(<DynamicForm template={mockTemplate} onSubmit={mockOnSubmit} />);

    const titleLabel = screen.getByText(/title/i);
    expect(titleLabel.parentElement).toHaveTextContent("*");
  });

  it("validates required fields on submit", async () => {
    const user = userEvent.setup();
    const ref = { current: null };

    render(
      <DynamicForm
        ref={ref}
        template={mockTemplate}
        onSubmit={mockOnSubmit}
      />
    );

    // Trigger submit without filling required fields
    ref.current?.submit();

    await waitFor(() => {
      expect(screen.getByText(/title is required/i)).toBeInTheDocument();
    });

    expect(mockOnSubmit).not.toHaveBeenCalled();
  });

  it("validates minimum length", async () => {
    const user = userEvent.setup();
    const ref = { current: null };

    render(
      <DynamicForm
        ref={ref}
        template={mockTemplate}
        onSubmit={mockOnSubmit}
      />
    );

    // Enter text that's too short
    await user.type(screen.getByLabelText(/title/i), "Hi");
    ref.current?.submit();

    await waitFor(() => {
      expect(screen.getByText(/at least 5 characters/i)).toBeInTheDocument();
    });
  });

  it("validates number range", async () => {
    const user = userEvent.setup();
    const ref = { current: null };

    render(
      <DynamicForm
        ref={ref}
        template={mockTemplate}
        onSubmit={mockOnSubmit}
      />
    );

    await user.type(screen.getByLabelText(/title/i), "Valid Title");
    await user.type(screen.getByLabelText(/amount/i), "2000");
    await user.selectOptions(screen.getByLabelText(/category/i), "travel");

    ref.current?.submit();

    await waitFor(() => {
      expect(screen.getByText(/maximum/i)).toBeInTheDocument();
    });
  });

  it("submits valid data", async () => {
    const user = userEvent.setup();
    const ref = { current: null };

    render(
      <DynamicForm
        ref={ref}
        template={mockTemplate}
        onSubmit={mockOnSubmit}
      />
    );

    await user.type(screen.getByLabelText(/title/i), "Valid Title");
    await user.type(screen.getByLabelText(/amount/i), "500");
    await user.selectOptions(screen.getByLabelText(/category/i), "travel");
    await user.type(screen.getByLabelText(/notes/i), "Some notes");

    ref.current?.submit();

    await waitFor(() => {
      expect(mockOnSubmit).toHaveBeenCalledWith({
        title: "Valid Title",
        amount: 500,
        category: "travel",
        notes: "Some notes",
      });
    });
  });

  it("populates initial data", () => {
    const initialData = {
      title: "Existing Title",
      amount: 100,
      category: "equipment",
    };

    render(
      <DynamicForm
        template={mockTemplate}
        initialData={initialData}
        onSubmit={mockOnSubmit}
      />
    );

    expect(screen.getByLabelText(/title/i)).toHaveValue("Existing Title");
    expect(screen.getByLabelText(/amount/i)).toHaveValue(100);
  });

  it("handles conditional fields", async () => {
    const user = userEvent.setup();

    const templateWithCondition: FormTemplate = {
      ...mockTemplate,
      fields: [
        {
          name: "has_receipt",
          label: "Has Receipt",
          type: "checkbox",
          required: false,
        },
        {
          name: "receipt_number",
          label: "Receipt Number",
          type: "text",
          required: true,
          condition: {
            field: "has_receipt",
            operator: "equals",
            value: true,
          },
        },
      ],
    };

    render(
      <DynamicForm template={templateWithCondition} onSubmit={mockOnSubmit} />
    );

    // Receipt number should not be visible initially
    expect(screen.queryByLabelText(/receipt number/i)).not.toBeInTheDocument();

    // Check the checkbox
    await user.click(screen.getByLabelText(/has receipt/i));

    // Receipt number should now be visible
    await waitFor(() => {
      expect(screen.getByLabelText(/receipt number/i)).toBeInTheDocument();
    });
  });
});
```

---

## E2E Tests

### e2e/request-workflow.spec.ts

```typescript
// End-to-end tests using Playwright.
// Tests the complete request submission and approval workflow.

import { test, expect } from "@playwright/test";

test.describe("Request Workflow", () => {
  // Test users
  const requester = {
    email: "requester@test.com",
    password: "password123",
  };

  const approver = {
    email: "approver@test.com",
    password: "password123",
  };

  test.beforeEach(async ({ page }) => {
    // Seed test data (in real implementation, call API or use fixtures)
    await page.goto("/");
  });

  test("complete request submission and approval flow", async ({ page }) => {
    // Step 1: Login as requester
    await test.step("Login as requester", async () => {
      await page.goto("/login");
      await page.fill('input[name="email"]', requester.email);
      await page.fill('input[name="password"]', requester.password);
      await page.click('button[type="submit"]');

      await expect(page).toHaveURL("/dashboard");
    });

    // Step 2: Submit a new request
    await test.step("Submit new request", async () => {
      await page.click('text=New Request');
      await expect(page).toHaveURL(/\/requests\/new/);

      // Select form type
      await page.click('text=Leave Request');

      // Fill basic info
      await page.fill('input[name="title"]', "Vacation Request - E2E Test");
      await page.selectOption('select[name="priority"]', "normal");

      // Click next
      await page.click('text=Next');

      // Fill form fields
      await page.fill('textarea[name="reason"]', "E2E test vacation");
      await page.fill('input[name="start_date"]', "2024-12-20");
      await page.fill('input[name="end_date"]', "2024-12-27");

      // Click next to review
      await page.click('text=Continue to Review');

      // Verify review page
      await expect(page.locator("text=Review Your Request")).toBeVisible();
      await expect(page.locator("text=Vacation Request - E2E Test")).toBeVisible();

      // Submit
      await page.click('text=Submit Request');

      // Verify confirmation
      await expect(page.locator("text=Request Submitted")).toBeVisible();
    });

    // Step 3: Logout and login as approver
    await test.step("Login as approver", async () => {
      await page.click('text=Logout');
      await page.goto("/login");
      await page.fill('input[name="email"]', approver.email);
      await page.fill('input[name="password"]', approver.password);
      await page.click('button[type="submit"]');

      await expect(page).toHaveURL("/dashboard");
    });

    // Step 4: Approve the request
    await test.step("Approve request", async () => {
      await page.click('text=Approvals');
      await expect(page).toHaveURL("/dashboard/approvals");

      // Find the pending approval
      const approvalCard = page.locator("text=Vacation Request - E2E Test").first();
      await expect(approvalCard).toBeVisible();

      // Click approve button
      await page.click('button:has-text("Approve")');

      // Confirm in dialog
      await page.fill('textarea[name="comments"]', "Approved via E2E test");
      await page.click('button:has-text("Confirm Approve")');

      // Verify success
      await expect(page.locator("text=Request approved")).toBeVisible();
    });

    // Step 5: Verify request is approved
    await test.step("Verify request status", async () => {
      await page.click('text=Logout');
      await page.goto("/login");
      await page.fill('input[name="email"]', requester.email);
      await page.fill('input[name="password"]', requester.password);
      await page.click('button[type="submit"]');

      await page.click('text=My Requests');

      const requestRow = page.locator("text=Vacation Request - E2E Test").first();
      await expect(requestRow).toBeVisible();

      // Check status badge
      const statusBadge = requestRow.locator("text=Approved");
      await expect(statusBadge).toBeVisible();
    });
  });

  test("rejection flow", async ({ page }) => {
    // Similar structure but tests rejection path
    // ...
  });

  test("handles validation errors", async ({ page }) => {
    await page.goto("/login");
    await page.fill('input[name="email"]', requester.email);
    await page.fill('input[name="password"]', requester.password);
    await page.click('button[type="submit"]');

    await page.click('text=New Request');
    await page.click('text=Leave Request');

    // Try to proceed without filling required fields
    await page.click('text=Next');

    // Should show validation error
    await expect(page.locator("text=Title is required")).toBeVisible();
  });
});
```

---

## Test Coverage Goals

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        TEST COVERAGE TARGETS                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  BACKEND (Go)                                                               │
│  ├── Overall Coverage: >= 80%                                               │
│  ├── Critical Paths:   >= 95%                                               │
│  │   ├── Authentication                                                     │
│  │   ├── Authorization (RBAC)                                               │
│  │   ├── Request submission                                                 │
│  │   ├── Approval processing                                                │
│  │   └── Workflow engine                                                    │
│  └── Services:         >= 85%                                               │
│                                                                              │
│  FRONTEND (TypeScript)                                                      │
│  ├── Overall Coverage: >= 75%                                               │
│  ├── Components:       >= 70%                                               │
│  ├── Hooks:            >= 85%                                               │
│  └── Utils:            >= 90%                                               │
│                                                                              │
│  E2E TESTS                                                                  │
│  ├── Happy paths:      100%                                                 │
│  ├── Error scenarios:  80%                                                  │
│  └── Edge cases:       60%                                                  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Running Tests

```bash
# Backend unit tests
go test ./... -v

# Backend with coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Integration tests (requires build tag)
go test ./... -tags=integration -v

# Frontend unit tests
npm test

# Frontend with coverage
npm test -- --coverage

# E2E tests
npx playwright test

# E2E with UI
npx playwright test --ui
```

---

## Next Steps

Proceed to **[19-DEPLOYMENT-GUIDE.md](./19-DEPLOYMENT-GUIDE.md)** for deployment configuration and instructions.
