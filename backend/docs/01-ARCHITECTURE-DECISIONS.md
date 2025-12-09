# 01 - Architecture Decisions

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Architectural Pattern: Clean Architecture](#architectural-pattern-clean-architecture)
3. [API Design Philosophy](#api-design-philosophy)
4. [Multi-Tenancy Architecture](#multi-tenancy-architecture)
5. [Workflow Engine Architecture](#workflow-engine-architecture)
6. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
7. [Design Decisions & Trade-offs](#design-decisions--trade-offs)
8. [Technology Selection Rationale](#technology-selection-rationale)
9. [Scalability Considerations](#scalability-considerations)

---

## Why This Matters (Senior Perspective)

### The Cost of Poor Architecture

Architecture decisions made in the first weeks of a project affect development velocity for years. Poor choices lead to:

```
BAD ARCHITECTURE CONSEQUENCES:
├── Technical debt accumulation
│   └── Every new feature requires "working around" design flaws
├── Performance issues at scale
│   └── Retrofitting optimization is 10x harder than building it in
├── Security vulnerabilities
│   └── Multi-tenancy bugs can expose customer data
├── Team friction
│   └── Developers fight the architecture instead of building features
└── Expensive rewrites
    └── Eventually, you throw it away and start over
```

### What Senior Engineers Prioritize

```
SENIOR ENGINEER CHECKLIST:
✓ Separation of concerns (testable, maintainable code)
✓ Security by default (not bolted on)
✓ Performance awareness (but not premature optimization)
✓ Extensibility (easy to add features)
✓ Operability (easy to deploy, monitor, debug)
✓ Pragmatism (right tool for the job, not resume-driven)
```

---

## Architectural Pattern: Clean Architecture

### The Dependency Rule

Our backend follows **Clean Architecture** principles. The key rule:

> **Dependencies point inward.** Outer layers know about inner layers, never the reverse.

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         CLEAN ARCHITECTURE LAYERS                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│    ┌─────────────────────────────────────────────────────────────────┐      │
│    │                    EXTERNAL INTERFACES                          │      │
│    │              (HTTP Handlers, CLI, External APIs)                │      │
│    │                                                                 │      │
│    │   ┌─────────────────────────────────────────────────────────┐   │      │
│    │   │                   ADAPTERS                              │   │      │
│    │   │        (Controllers, Presenters, Gateways)              │   │      │
│    │   │                                                         │   │      │
│    │   │   ┌─────────────────────────────────────────────────┐   │   │      │
│    │   │   │              USE CASES (Services)               │   │   │      │
│    │   │   │         (Application Business Logic)            │   │   │      │
│    │   │   │                                                 │   │   │      │
│    │   │   │   ┌─────────────────────────────────────────┐   │   │   │      │
│    │   │   │   │           ENTITIES (Models)             │   │   │   │      │
│    │   │   │   │      (Enterprise Business Rules)        │   │   │   │      │
│    │   │   │   └─────────────────────────────────────────┘   │   │   │      │
│    │   │   │                                                 │   │   │      │
│    │   │   └─────────────────────────────────────────────────┘   │   │      │
│    │   │                                                         │   │      │
│    │   └─────────────────────────────────────────────────────────┘   │      │
│    │                                                                 │      │
│    └─────────────────────────────────────────────────────────────────┘      │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘

DEPENDENCY DIRECTION: Outer → Inner (never the reverse)
```

### How This Maps to Our Go Backend

```go
// ============================================
// SECTION: Layer Mapping
// PURPOSE: Shows how Clean Architecture maps to our directory structure
// ============================================

/*
Directory Structure → Clean Architecture Layer

cmd/server/main.go          → Framework/Driver (HTTP Server setup)
internal/handlers/          → Interface Adapters (HTTP Controllers)
internal/middleware/        → Interface Adapters (Cross-cutting concerns)
internal/services/          → Use Cases (Application business logic)
internal/models/            → Entities (Domain models)
internal/database/          → Interface Adapters (Database gateway)
internal/dto/              → Interface Adapters (Data transformation)
pkg/errors/                → Shared utilities (Error types)
*/

// ============================================
// EXAMPLE: How a request flows through layers
// ============================================

// Layer 1: HTTP Handler (Interface Adapter)
// FILE: internal/handlers/request_handler.go
// RESPONSIBILITY: Parse HTTP request, call service, format response
// KNOWS ABOUT: Services, DTOs
// DOESN'T KNOW ABOUT: Database, SQL

func (h *RequestHandler) CreateRequest(c *gin.Context) {
    // Parse input (HTTP concern)
    var input dto.CreateRequestInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    // Get tenant context (set by middleware)
    ctx := c.Request.Context()

    // Delegate to service (business logic)
    request, err := h.requestService.Create(ctx, input)
    if err != nil {
        // Handle error appropriately
        handleError(c, err)
        return
    }

    // Return response (HTTP concern)
    c.JSON(201, dto.RequestToResponse(request))
}

// Layer 2: Service (Use Case)
// FILE: internal/services/request_service.go
// RESPONSIBILITY: Business logic, orchestration
// KNOWS ABOUT: Models, Repositories (interfaces)
// DOESN'T KNOW ABOUT: HTTP, SQL queries

func (s *RequestService) Create(ctx context.Context, input dto.CreateRequestInput) (*models.Request, error) {
    // Extract tenant from context
    companyID := tenant.FromContext(ctx)

    // Validate business rules
    workflow, err := s.workflowRepo.FindByID(ctx, input.WorkflowID)
    if err != nil {
        return nil, err
    }

    if workflow.CompanyID != companyID {
        return nil, errors.ErrForbidden
    }

    // Validate form data against schema
    if err := s.formValidator.Validate(workflow.FormTemplate, input.FormData); err != nil {
        return nil, err
    }

    // Create request entity
    request := &models.Request{
        CompanyID:    companyID,
        WorkflowID:   workflow.ID,
        RequesterID:  user.FromContext(ctx).ID,
        FormData:     input.FormData,
        Status:       models.StatusDraft,
    }

    // Persist (delegates to repository)
    if err := s.requestRepo.Create(ctx, request); err != nil {
        return nil, err
    }

    // Trigger workflow (if auto-submit)
    if input.Submit {
        if err := s.workflowEngine.Start(ctx, request); err != nil {
            return nil, err
        }
    }

    return request, nil
}

// Layer 3: Entity (Domain Model)
// FILE: internal/models/request.go
// RESPONSIBILITY: Business rules that belong to the entity itself
// KNOWS ABOUT: Nothing external (pure domain)
// DOESN'T KNOW ABOUT: Database, HTTP, other services

type Request struct {
    ID          uint           `gorm:"primaryKey"`
    CompanyID   uint           `gorm:"index;not null"`
    WorkflowID  uint           `gorm:"not null"`
    RequesterID uint           `gorm:"not null"`
    FormData    datatypes.JSON `gorm:"type:json"`
    Status      RequestStatus  `gorm:"size:20;default:'draft'"`
    CreatedAt   time.Time
    UpdatedAt   time.Time

    // Relationships (for GORM preloading)
    Company   Company   `gorm:"foreignKey:CompanyID"`
    Workflow  Workflow  `gorm:"foreignKey:WorkflowID"`
    Requester User      `gorm:"foreignKey:RequesterID"`
    Approvals []Approval `gorm:"foreignKey:RequestID"`
}

// Business rule: Can this request be submitted?
func (r *Request) CanSubmit() bool {
    return r.Status == StatusDraft
}

// Business rule: Can this request be cancelled?
func (r *Request) CanCancel(userID uint) bool {
    return r.RequesterID == userID &&
           (r.Status == StatusDraft || r.Status == StatusPending)
}
```

---

## API Design Philosophy

### RESTful Conventions

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         REST API CONVENTIONS                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  HTTP Method  │  Endpoint Pattern       │  Purpose                          │
│  ────────────────────────────────────────────────────────────────────────── │
│  GET          │  /resources             │  List all (with pagination)       │
│  GET          │  /resources/:id         │  Get single resource              │
│  POST         │  /resources             │  Create new resource              │
│  PUT          │  /resources/:id         │  Replace entire resource          │
│  PATCH        │  /resources/:id         │  Partial update                   │
│  DELETE       │  /resources/:id         │  Delete resource                  │
│                                                                             │
│  NESTED RESOURCES (belongsTo relationships):                                │
│  GET          │  /workflows/:id/steps   │  Get steps for workflow           │
│  POST         │  /requests/:id/approvals│  Add approval to request          │
│                                                                             │
│  ACTIONS (non-CRUD operations):                                             │
│  POST         │  /requests/:id/submit   │  Submit a draft request           │
│  POST         │  /requests/:id/cancel   │  Cancel a request                 │
│  POST         │  /approvals/:id/approve │  Approve a task                   │
│  POST         │  /approvals/:id/reject  │  Reject a task                    │
│                                                                             |
└─────────────────────────────────────────────────────────────────────────────┘
```

### API Versioning Strategy

```go
// ============================================
// SECTION: API Versioning
// STRATEGY: URL path versioning (/api/v1/, /api/v2/)
// WHY: Most explicit, easy to route, easy to document
// ============================================

func SetupRouter() *gin.Engine {
    r := gin.Default()

    // Version 1 API routes
    // LIFECYCLE: Current production version
    // DEPRECATION: Will be deprecated when v2 is stable
    v1 := r.Group("/api/v1")
    {
        // Auth routes (no auth required)
        v1.POST("/auth/register", authHandler.Register)
        v1.POST("/auth/login", authHandler.Login)
        v1.POST("/auth/refresh", authHandler.RefreshToken)

        // Protected routes
        protected := v1.Group("")
        protected.Use(middleware.Auth())
        protected.Use(middleware.TenantScope())
        {
            // User routes
            protected.GET("/users", middleware.RequirePermission("users:read"), userHandler.List)
            protected.POST("/users", middleware.RequirePermission("users:create"), userHandler.Create)

            // ... more routes
        }
    }

    // Future: Version 2 API (breaking changes)
    // v2 := r.Group("/api/v2")

    return r
}
```

### Response Format Standards

```go
// ============================================
// SECTION: Standardized API Responses
// PURPOSE: Consistent response structure across all endpoints
// FRONTEND BENEFIT: Predictable parsing, unified error handling
// ============================================

// Success response with data
// HTTP 200, 201
type SuccessResponse struct {
    Data    interface{} `json:"data"`
    Meta    *Meta       `json:"meta,omitempty"`    // Pagination, etc.
    Message string      `json:"message,omitempty"` // Optional success message
}

// Success response example:
// {
//   "data": {
//     "id": 123,
//     "name": "Vacation Request",
//     "status": "pending"
//   },
//   "message": "Request created successfully"
// }

// List response with pagination
type ListResponse struct {
    Data       interface{} `json:"data"`
    Pagination *Pagination `json:"pagination"`
}

type Pagination struct {
    Page       int   `json:"page"`
    PerPage    int   `json:"per_page"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
}

// List response example:
// {
//   "data": [...],
//   "pagination": {
//     "page": 1,
//     "per_page": 20,
//     "total": 156,
//     "total_pages": 8
//   }
// }

// Error response
// HTTP 400, 401, 403, 404, 500
type ErrorResponse struct {
    Error   string            `json:"error"`            // Human-readable message
    Code    string            `json:"code"`             // Machine-readable code
    Details map[string]string `json:"details,omitempty"` // Field-level errors
}

// Error response example (validation):
// {
//   "error": "Validation failed",
//   "code": "VALIDATION_ERROR",
//   "details": {
//     "email": "Invalid email format",
//     "name": "Name is required"
//   }
// }

// Error response example (auth):
// {
//   "error": "Invalid credentials",
//   "code": "INVALID_CREDENTIALS"
// }
```

### HTTP Status Code Usage

```go
// ============================================
// SECTION: HTTP Status Codes
// CONSISTENCY: Same status code = same meaning everywhere
// ============================================

/*
SUCCESS CODES:
200 OK              - Successful GET, PUT, PATCH, or DELETE
201 Created         - Successful POST that created a resource
204 No Content      - Successful DELETE with no response body

CLIENT ERROR CODES:
400 Bad Request     - Malformed request (invalid JSON, missing fields)
401 Unauthorized    - Authentication required or failed
403 Forbidden       - Authenticated but not authorized
404 Not Found       - Resource doesn't exist
409 Conflict        - Resource conflict (duplicate, state conflict)
422 Unprocessable   - Valid syntax but semantic errors (business rule violation)
429 Too Many Reqs   - Rate limit exceeded

SERVER ERROR CODES:
500 Internal Error  - Unexpected server error (log and alert!)
503 Unavailable     - Server temporarily unavailable (maintenance, overload)
*/

// Helper functions for consistent responses
func respondOK(c *gin.Context, data interface{}) {
    c.JSON(http.StatusOK, SuccessResponse{Data: data})
}

func respondCreated(c *gin.Context, data interface{}, message string) {
    c.JSON(http.StatusCreated, SuccessResponse{Data: data, Message: message})
}

func respondList(c *gin.Context, data interface{}, pagination *Pagination) {
    c.JSON(http.StatusOK, ListResponse{Data: data, Pagination: pagination})
}

func respondError(c *gin.Context, status int, code string, message string) {
    c.JSON(status, ErrorResponse{Error: message, Code: code})
}

func respondValidationError(c *gin.Context, details map[string]string) {
    c.JSON(http.StatusBadRequest, ErrorResponse{
        Error:   "Validation failed",
        Code:    "VALIDATION_ERROR",
        Details: details,
    })
}
```

---

## Multi-Tenancy Architecture

### Strategy: Row-Level Isolation

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    MULTI-TENANCY STRATEGIES COMPARISON                      │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  STRATEGY 1: Separate Databases (per tenant)                                │
│  ├── Pros: Complete isolation, easy to scale per tenant                     │
│  ├── Cons: Expensive, complex deployment, hard to query across tenants      │
│  └── When to use: Enterprise clients with strict compliance requirements    │
│                                                                             │
│  STRATEGY 2: Separate Schemas (same database)                               │
│  ├── Pros: Good isolation, moderate complexity                              │
│  ├── Cons: Migration complexity, connection pooling issues                  │
│  └── When to use: When you need schema customization per tenant             │
│                                                                             │
│  STRATEGY 3: Row-Level Isolation (same tables) ← OUR CHOICE                 │
│  ├── Pros: Simple, efficient, easy to maintain, good for most use cases     │
│  ├── Cons: Must enforce company_id everywhere, potential for bugs           │
│  └── When to use: Standard SaaS with uniform data model                     │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Implementation Pattern

```go
// ============================================
// SECTION: Multi-Tenancy Implementation
// STRATEGY: company_id column on every table, automatic scoping via middleware
// SECURITY: This is our primary data isolation mechanism
// ============================================

// Step 1: Every model includes CompanyID
type User struct {
    ID        uint   `gorm:"primaryKey"`
    CompanyID uint   `gorm:"index;not null"` // CRITICAL: Foreign key to companies
    Email     string `gorm:"uniqueIndex:idx_company_email;size:255"` // Unique per company
    Name      string `gorm:"size:255"`
    // ... other fields
}

// Step 2: Database scope function for automatic filtering
// FILE: internal/database/scopes.go
// USAGE: Every query that touches tenant data MUST use this scope

func ForCompany(companyID uint) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Where("company_id = ?", companyID)
    }
}

// Step 3: Middleware extracts company_id from JWT and adds to context
// FILE: internal/middleware/tenant.go

func TenantScope() gin.HandlerFunc {
    return func(c *gin.Context) {
        // company_id was set by auth middleware after JWT validation
        companyID, exists := c.Get("company_id")
        if !exists {
            c.AbortWithStatusJSON(401, gin.H{"error": "Tenant context missing"})
            return
        }

        // Add to request context for services to access
        ctx := context.WithValue(c.Request.Context(), "company_id", companyID)
        c.Request = c.Request.WithContext(ctx)

        c.Next()
    }
}

// Step 4: Service layer extracts company_id from context
// FILE: internal/services/user_service.go

func (s *UserService) List(ctx context.Context) ([]models.User, error) {
    companyID := ctx.Value("company_id").(uint)

    var users []models.User
    // AUTOMATIC SCOPING: Only returns users from this company
    err := s.db.Scopes(database.ForCompany(companyID)).Find(&users).Error
    return users, err
}

// Step 5: Create operations always set company_id
func (s *UserService) Create(ctx context.Context, input dto.CreateUserInput) (*models.User, error) {
    companyID := ctx.Value("company_id").(uint)

    user := &models.User{
        CompanyID: companyID, // CRITICAL: Set company_id from context, not from input
        Email:     input.Email,
        Name:      input.Name,
    }

    err := s.db.Create(user).Error
    return user, err
}
```

### Security Test for Multi-Tenancy

```go
// ============================================
// SECTION: Multi-Tenancy Security Test
// PURPOSE: Verify that company isolation is enforced
// WHEN TO RUN: Every PR that touches data access
// ============================================

func TestMultiTenancyIsolation(t *testing.T) {
    // Setup: Create two companies with users
    company1 := createTestCompany(t, "Company A")
    company2 := createTestCompany(t, "Company B")

    user1 := createTestUser(t, company1.ID, "user1@a.com")
    user2 := createTestUser(t, company2.ID, "user2@b.com")

    // Test: Company 1 context can only see Company 1 users
    ctx := contextWithCompany(company1.ID)
    users, err := userService.List(ctx)

    assert.NoError(t, err)
    assert.Len(t, users, 1)
    assert.Equal(t, user1.ID, users[0].ID)

    // Test: Company 2 context can only see Company 2 users
    ctx = contextWithCompany(company2.ID)
    users, err = userService.List(ctx)

    assert.NoError(t, err)
    assert.Len(t, users, 1)
    assert.Equal(t, user2.ID, users[0].ID)

    // Test: Cannot access other company's resources directly
    ctx = contextWithCompany(company1.ID)
    _, err = userService.GetByID(ctx, user2.ID)

    assert.Error(t, err)
    assert.Equal(t, ErrNotFound, err) // Should appear as "not found", not "forbidden"
}
```

---

## Workflow Engine Architecture

### State Machine Design

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    WORKFLOW ENGINE STATE MACHINE                            │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  REQUEST STATES:                                                            │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                                                                     │    │
│  │         ┌──────────────────────────────────────────────┐            │    │
│  │         │                                              │            │    │
│  │         ▼                                              │            │    │
│  │    ┌─────────┐    submit()    ┌─────────────┐          │            │    │
│  │    │  DRAFT  │───────────────▶│   PENDING   │─────────┤            │    │
│  │    └─────────┘                └─────────────┘          │           │    │
│  │         │                      │           │           │           │    │
│  │         │                      │           │           │           │    │
│  │         │ cancel()     approve()│         │reject()    │           │    │
│  │         │            (all steps)│          │           │           │    │
│  │         │                      │           │           │           │    │
│  │         ▼                      ▼           ▼           │           │    │
│  │    ┌─────────────┐      ┌──────────┐  ┌──────────┐     │           │    │
│  │    │  CANCELLED  │      │ APPROVED │  │ REJECTED │     │           │    │
│  │    └─────────────┘      └──────────┘  └──────────┘     │           │    │
│  │         ▲                                              │           │    │
│  │         │                                              │           │    │
│  │         └────────────────────────────────────────────-─┘           │    │
│  │                          cancel()                                  │    │
│  │                                                                    │    │
│  └────────────────────────────────────────────────────────────────────┘    │
│                                                                            │
│  APPROVAL TASK STATES:                                                     │
│  ┌────────────────────────────────────────────────────────────────────┐    │
│  │                                                                    │    │
│  │    ┌─────────┐   approve()   ┌──────────┐                          │    │
│  │    │ PENDING │──────────────▶│ APPROVED │                          │   │
│  │    └─────────┘               └──────────┘                          │    │
│  │         │                                                          │    │
│  │         │   reject()                                               │    │
│  │         │                                                          │    │
│  │         ▼                                                          │    │
│  │    ┌──────────┐                                                    │    │
│  │    │ REJECTED │                                                    │    │
│  │    └──────────┘                                                    │    │
│  │                                                                    │    │
│  │    ┌──────────┐ (set when parallel co-approver already decided)    │    │
│  │    │ SKIPPED  │                                                    │    │
│  │    └──────────┘                                                    │    │
│  │                                                                    │    │
│  └────────────────────────────────────────────────────────────────────┘    │
│                                                                            │
└────────────────────────────────────────────────────────────────────────────┘
```

### Workflow Definition Schema

```go
// ============================================
// SECTION: Workflow Definition Data Structure
// PURPOSE: JSON schema for defining approval workflows
// STORED IN: workflows.definition column (JSON)
// ============================================

// WorkflowDefinition is the top-level workflow configuration
// STORED AS: JSON in workflows.definition column
// CREATED BY: Admin via workflow builder UI
// CONSUMED BY: Workflow engine when processing requests
type WorkflowDefinition struct {
    // Version allows future schema migrations
    Version string `json:"version"` // e.g., "1.0"

    // Steps define the approval chain
    Steps []WorkflowStep `json:"steps"`

    // Settings control workflow behavior
    Settings WorkflowSettings `json:"settings"`
}

// WorkflowStep defines a single approval step
type WorkflowStep struct {
    // StepNumber is the order (1-based)
    // PARALLEL STEPS: Multiple steps with same number run in parallel
    StepNumber int `json:"step_number"`

    // Name is human-readable step name
    // DISPLAYED TO: Users in approval UI
    Name string `json:"name"` // e.g., "Manager Approval"

    // ApproverType determines how to find approvers
    // OPTIONS: "specific_user", "role", "requester_manager", "dynamic"
    ApproverType string `json:"approver_type"`

    // ApproverConfig contains type-specific configuration
    ApproverConfig ApproverConfig `json:"approver_config"`

    // Required: true = must be approved, false = can be skipped
    Required bool `json:"required"`

    // Conditions for conditional routing (optional)
    Conditions []StepCondition `json:"conditions,omitempty"`
}

// ApproverConfig varies by ApproverType
type ApproverConfig struct {
    // For "specific_user" type
    UserID uint `json:"user_id,omitempty"`

    // For "role" type
    RoleID uint `json:"role_id,omitempty"`

    // For "dynamic" type (evaluated from form data)
    FieldPath string `json:"field_path,omitempty"` // e.g., "department_id"
    LookupType string `json:"lookup_type,omitempty"` // e.g., "department_head"
}

// StepCondition for conditional step execution
type StepCondition struct {
    // Field is the form field to check
    Field string `json:"field"` // e.g., "amount", "request_type"

    // Operator is the comparison operator
    Operator string `json:"operator"` // "eq", "gt", "lt", "in", "contains"

    // Value to compare against
    Value interface{} `json:"value"`
}

// WorkflowSettings control overall behavior
type WorkflowSettings struct {
    // RequireAllApprovals: true = AND (all must approve), false = OR (any can approve)
    RequireAllApprovals bool `json:"require_all_approvals"`

    // AllowRequesterApproval: can the requester approve their own request?
    AllowRequesterApproval bool `json:"allow_requester_approval"`

    // AutoEscalateDays: auto-escalate after N days of no action
    AutoEscalateDays int `json:"auto_escalate_days,omitempty"`

    // EscalationTarget: who receives escalation
    EscalationTarget *ApproverConfig `json:"escalation_target,omitempty"`
}
```

### Example Workflow Definition (JSON)

```json
{
    "version": "1.0",
    "steps": [
        {
            "step_number": 1,
            "name": "Direct Manager Approval",
            "approver_type": "requester_manager",
            "approver_config": {},
            "required": true,
            "conditions": []
        },
        {
            "step_number": 2,
            "name": "HR Review",
            "approver_type": "role",
            "approver_config": {
                "role_id": 5
            },
            "required": true,
            "conditions": [
                {
                    "field": "leave_days",
                    "operator": "gt",
                    "value": 5
                }
            ]
        },
        {
            "step_number": 2,
            "name": "Finance Approval",
            "approver_type": "role",
            "approver_config": {
                "role_id": 7
            },
            "required": true,
            "conditions": [
                {
                    "field": "amount",
                    "operator": "gt",
                    "value": 1000
                }
            ]
        },
        {
            "step_number": 3,
            "name": "Department Head Approval",
            "approver_type": "dynamic",
            "approver_config": {
                "field_path": "department_id",
                "lookup_type": "department_head"
            },
            "required": true,
            "conditions": []
        }
    ],
    "settings": {
        "require_all_approvals": true,
        "allow_requester_approval": false,
        "auto_escalate_days": 3,
        "escalation_target": {
            "role_id": 1
        }
    }
}
```

### Workflow Processing Flow

```mermaid
flowchart TD
    A[Request Submitted] --> B{Get Current Step}
    B --> C{Evaluate Conditions}
    C -->|Conditions Met| D[Find Approvers]
    C -->|Conditions Not Met| E[Skip Step]
    E --> B
    D --> F[Create Approval Tasks]
    F --> G{Wait for Decisions}
    G -->|Approved| H{More Steps?}
    G -->|Rejected| I[Mark Request Rejected]
    G -->|Timeout| J{Auto-Escalate?}
    J -->|Yes| K[Escalate to Next Level]
    J -->|No| G
    K --> G
    H -->|Yes| B
    H -->|No| L[Mark Request Approved]
    I --> M[Send Rejection Notification]
    L --> N[Send Approval Notification]
```

---

## Common Mid-Level Mistakes

### Mistake 1: Mixing Concerns in Handlers

```go
// ============================================
// WRONG: Handler doing too much
// ============================================
func (h *Handler) CreateUser(c *gin.Context) {
    var input CreateUserInput
    c.ShouldBindJSON(&input)

    // WRONG: Validation logic in handler
    if len(input.Name) < 2 {
        c.JSON(400, gin.H{"error": "name too short"})
        return
    }

    // WRONG: Business logic in handler
    hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 12)

    // WRONG: Direct database access in handler
    user := User{Name: input.Name, Password: string(hashedPassword)}
    h.db.Create(&user)

    // WRONG: Side effects in handler
    h.emailService.SendWelcomeEmail(user.Email)

    c.JSON(201, user)
}

// ============================================
// CORRECT: Handler delegates to service
// ============================================
func (h *Handler) CreateUser(c *gin.Context) {
    // Handler ONLY handles HTTP concerns
    var input dto.CreateUserInput
    if err := c.ShouldBindJSON(&input); err != nil {
        respondValidationError(c, parseBindingErrors(err))
        return
    }

    // Delegate ALL business logic to service
    ctx := c.Request.Context()
    user, err := h.userService.Create(ctx, input)
    if err != nil {
        handleServiceError(c, err)
        return
    }

    respondCreated(c, dto.UserToResponse(user), "User created")
}

// Service handles business logic
func (s *UserService) Create(ctx context.Context, input dto.CreateUserInput) (*models.User, error) {
    // Validation
    if err := s.validator.Validate(input); err != nil {
        return nil, err
    }

    // Business logic
    hashedPassword, err := s.hashPassword(input.Password)
    if err != nil {
        return nil, err
    }

    // Data access
    companyID := tenant.FromContext(ctx)
    user := &models.User{
        CompanyID: companyID,
        Email:     input.Email,
        Name:      input.Name,
        Password:  hashedPassword,
    }

    if err := s.repo.Create(ctx, user); err != nil {
        return nil, err
    }

    // Side effects (async)
    go s.notificationService.SendWelcomeEmail(ctx, user)

    return user, nil
}
```

### Mistake 2: Not Using Transactions for Multi-Step Operations

```go
// ============================================
// WRONG: Multiple operations without transaction
// ============================================
func (s *Service) ApproveRequest(ctx context.Context, requestID uint, comment string) error {
    // Update approval task
    s.db.Model(&Approval{}).Where("id = ?", approvalID).Update("status", "approved")

    // Check if all approvals done
    var pendingCount int64
    s.db.Model(&Approval{}).Where("request_id = ? AND status = ?", requestID, "pending").Count(&pendingCount)

    // Update request status
    if pendingCount == 0 {
        s.db.Model(&Request{}).Where("id = ?", requestID).Update("status", "approved")
    }

    // Create audit log
    s.db.Create(&AuditLog{...})

    // PROBLEM: If any step fails, data is inconsistent!
    return nil
}

// ============================================
// CORRECT: Wrap in transaction
// ============================================
func (s *Service) ApproveRequest(ctx context.Context, requestID uint, comment string) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        // All operations use tx, not s.db

        // Update approval task
        if err := tx.Model(&Approval{}).
            Where("id = ?", approvalID).
            Update("status", "approved").Error; err != nil {
            return err // Transaction rolls back
        }

        // Check if all approvals done
        var pendingCount int64
        if err := tx.Model(&Approval{}).
            Where("request_id = ? AND status = ?", requestID, "pending").
            Count(&pendingCount).Error; err != nil {
            return err // Transaction rolls back
        }

        // Update request status
        if pendingCount == 0 {
            if err := tx.Model(&Request{}).
                Where("id = ?", requestID).
                Update("status", "approved").Error; err != nil {
                return err // Transaction rolls back
            }
        }

        // Create audit log
        if err := tx.Create(&AuditLog{...}).Error; err != nil {
            return err // Transaction rolls back
        }

        return nil // Transaction commits
    })
}
```

### Mistake 3: Exposing Internal Errors to Client

```go
// ============================================
// WRONG: Exposing internal error details
// ============================================
func (h *Handler) GetUser(c *gin.Context) {
    user, err := h.service.GetByID(ctx, id)
    if err != nil {
        // SECURITY RISK: Exposes database details
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    c.JSON(200, user)
}

// ============================================
// CORRECT: Map internal errors to safe responses
// ============================================
func handleServiceError(c *gin.Context, err error) {
    // Log full error for debugging (server-side only)
    log.Error().Err(err).Msg("service error")

    // Map to safe client response
    switch {
    case errors.Is(err, ErrNotFound):
        respondError(c, 404, "NOT_FOUND", "Resource not found")

    case errors.Is(err, ErrForbidden):
        respondError(c, 403, "FORBIDDEN", "Access denied")

    case errors.Is(err, ErrValidation):
        var ve *ValidationError
        if errors.As(err, &ve) {
            respondValidationError(c, ve.Fields)
        } else {
            respondError(c, 400, "VALIDATION_ERROR", "Invalid input")
        }

    case errors.Is(err, ErrConflict):
        respondError(c, 409, "CONFLICT", "Resource already exists")

    default:
        // NEVER expose internal error message
        respondError(c, 500, "INTERNAL_ERROR", "An unexpected error occurred")
    }
}
```

---

## Design Decisions & Trade-offs

### Decision 1: JWT vs Session-Based Auth

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    JWT vs SESSION COMPARISON                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  JWT (Our Choice)                     │  Sessions                           │
│  ───────────────────────────────────────────────────────────────────────── │
│  ✓ Stateless - no server storage     │  ✓ Easy to invalidate               │
│  ✓ Works across services             │  ✓ Smaller request size             │
│  ✓ Contains user claims              │  ✓ No client-side exposure          │
│  ✗ Can't revoke without blacklist    │  ✗ Requires session store           │
│  ✗ Larger request size               │  ✗ Sticky sessions or shared store  │
│                                                                              │
│  WHY JWT:                                                                    │
│  - Stateless backend scales better                                          │
│  - Multi-service architecture friendly                                      │
│  - Mobile app compatibility                                                  │
│  - We use short expiration + refresh tokens for security                    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Decision 2: JSON Columns vs Normalized Tables

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    JSON vs NORMALIZED for Dynamic Data                       │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  WHERE WE USE JSON:                                                          │
│  - Form field definitions (form_templates.fields)                           │
│  - Workflow step definitions (workflows.definition)                          │
│  - Form submission data (requests.form_data)                                │
│  - User permissions array (roles.permissions)                               │
│  - Audit log before/after snapshots                                         │
│                                                                              │
│  WHY JSON FOR THESE:                                                         │
│  - Schema is defined by users (dynamic)                                     │
│  - Querying individual fields is rare                                       │
│  - Schema changes don't require migrations                                  │
│  - Simplifies complex nested structures                                     │
│                                                                              │
│  WHERE WE USE NORMALIZED TABLES:                                             │
│  - Core entities (companies, users, roles)                                  │
│  - Relationships (approvals, workflow steps as separate table)              │
│  - Anything that needs indexing or foreign keys                             │
│  - Anything queried by specific fields frequently                           │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Decision 3: SQLite vs PostgreSQL

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    SQLite vs PostgreSQL                                      │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  SQLite (Our Initial Choice)           │  PostgreSQL (Future Migration)     │
│  ───────────────────────────────────────────────────────────────────────── │
│  ✓ Zero setup                          │  ✓ Better concurrent writes        │
│  ✓ Single file backup                  │  ✓ Advanced JSON (JSONB)           │
│  ✓ Embedded (no server)                │  ✓ Full-text search                │
│  ✓ Fast reads                          │  ✓ Better scalability              │
│  ✗ Single writer                       │  ✗ Requires server setup           │
│  ✗ Limited JSON functions              │  ✗ More complex backup             │
│                                                                              │
│  MIGRATION STRATEGY:                                                         │
│  - GORM abstracts most differences                                          │
│  - Start with SQLite for development and small deployments                  │
│  - Migration path to PostgreSQL when needed:                                │
│    1. Export data                                                           │
│    2. Change GORM config                                                    │
│    3. Run migrations                                                        │
│    4. Import data                                                           │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Technology Selection Rationale

### Backend: Go + Gin

```go
// ============================================
// WHY GO:
// 1. Strong typing catches bugs at compile time
// 2. Excellent performance
// 3. Simple concurrency model
// 4. Single binary deployment
// 5. Strong standard library
//
// WHY GIN:
// 1. Fast (uses httprouter)
// 2. Middleware support
// 3. JSON binding/validation
// 4. Good documentation
// 5. Active community
// ============================================

// Example: Gin's simplicity
func main() {
    r := gin.Default()

    // Middleware is clean
    r.Use(cors.Default())
    r.Use(middleware.Logger())
    r.Use(middleware.Recovery())

    // Routes are intuitive
    r.GET("/users", handlers.ListUsers)
    r.POST("/users", handlers.CreateUser)
    r.GET("/users/:id", handlers.GetUser)

    // Groups for organization
    admin := r.Group("/admin")
    admin.Use(middleware.RequireRole("admin"))
    {
        admin.GET("/stats", handlers.GetStats)
    }

    r.Run(":8080")
}
```

### Frontend: Next.js 14+ with App Router

```typescript
// ============================================
// WHY NEXT.JS:
// 1. React Server Components (reduced client JS)
// 2. File-based routing
// 3. Built-in API routes (if needed)
// 4. Excellent developer experience
// 5. Great ecosystem
//
// WHY APP ROUTER:
// 1. Server-first approach
// 2. Layouts and nested routes
// 3. Loading and error states
// 4. Parallel routes
// 5. Intercepting routes
// ============================================

// Example: App Router structure
// app/
// ├── layout.tsx         (root layout)
// ├── page.tsx           (home page)
// ├── loading.tsx        (loading state)
// ├── error.tsx          (error boundary)
// ├── (auth)/
// │   ├── login/
// │   │   └── page.tsx   (login page - no auth layout)
// └── (dashboard)/
//     ├── layout.tsx     (dashboard layout with sidebar)
//     ├── page.tsx       (dashboard home)
//     └── users/
//         ├── page.tsx   (users list)
//         └── [id]/
//             └── page.tsx (user details)

// Server Component (default in App Router)
// FILE: app/(dashboard)/users/page.tsx
export default async function UsersPage() {
    // This runs on the server!
    const users = await fetchUsers()

    return (
        <div>
            <h1>Users</h1>
            <UserList users={users} />
        </div>
    )
}

// Client Component (when needed for interactivity)
// FILE: components/UserList.tsx
'use client'

import { useState } from 'react'

export function UserList({ users }: { users: User[] }) {
    const [filter, setFilter] = useState('')

    const filtered = users.filter(u =>
        u.name.toLowerCase().includes(filter.toLowerCase())
    )

    return (
        <>
            <input
                value={filter}
                onChange={e => setFilter(e.target.value)}
                placeholder="Search users..."
            />
            <ul>
                {filtered.map(user => (
                    <li key={user.id}>{user.name}</li>
                ))}
            </ul>
        </>
    )
}
```

---

## Scalability Considerations

### Current Design (SQLite + Single Server)

```
Handles:
- Up to ~100 concurrent users per tenant
- Up to ~50 tenants
- Up to ~10,000 requests/day

Limitations:
- Single write at a time (SQLite)
- No horizontal scaling
- All data on one disk
```

### Scaling Path 1: PostgreSQL Migration

```
When to migrate:
- Concurrent write contention
- Need advanced queries
- >100 tenants

Changes needed:
- Update GORM config
- Update JSON column handling
- Add connection pooling
- May need query optimization
```

### Scaling Path 2: Horizontal Scaling

```
When needed:
- >1000 concurrent users
- >500 requests/second
- High availability requirements

Changes needed:
- Stateless backend (JWT helps here)
- Shared session store (if using sessions)
- Database connection pooling
- Load balancer
- Consider read replicas
```

### Scaling Path 3: Microservices (Future)

```
When needed:
- Team scaling (multiple teams)
- Independent deployment needs
- Different scaling requirements per service

Potential services:
- Auth service
- Workflow engine service
- Notification service
- Audit/reporting service

Changes needed:
- Service mesh/API gateway
- Event bus for async communication
- Distributed tracing
- Service discovery
```

---

## Next Steps

With architecture decisions documented, proceed to:

**[02-DATABASE-SCHEMA-DESIGN.md](./02-DATABASE-SCHEMA-DESIGN.md)** - Detailed database schema with all tables, indexes, and relationships

This will cover:
1. Complete entity-relationship diagram
2. All table definitions with columns
3. Index strategy for performance
4. Migration approach
5. Seed data for development
