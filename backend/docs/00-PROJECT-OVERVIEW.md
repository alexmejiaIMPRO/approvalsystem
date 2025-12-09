# 00 - Project Overview: Enterprise Approval & Request Management System

## Table of Contents
1. [Executive Summary](#executive-summary)
2. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
3. [System Architecture Overview](#system-architecture-overview)
4. [Core Domain Concepts](#core-domain-concepts)
5. [Technology Stack Deep Dive](#technology-stack-deep-dive)
6. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
7. [Project Structure](#project-structure)
8. [Development Workflow](#development-workflow)
9. [Security Philosophy](#security-philosophy)
10. [Performance Goals](#performance-goals)

---

## Executive Summary

### What We're Building

This is a **multi-tenant B2B SaaS platform** that enables organizations to:

1. **Onboard their company** with customizable settings
2. **Define custom roles** with granular permissions (RBAC - Role-Based Access Control)
3. **Build dynamic approval workflows** without code changes
4. **Create custom request forms** using a visual form builder
5. **Submit and track requests** through the entire approval lifecycle
6. **Approve/reject requests** with full audit trail and accountability

### Business Value Proposition

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    BEFORE (Manual Process)                              │
├─────────────────────────────────────────────────────────────────────────┤
│  Employee → Email HR → HR forwards to Manager → Manager emails back     │
│  → HR updates spreadsheet → Employee never knows status                 │
│                                                                         │
│  Problems: Lost emails, no audit trail, inconsistent processes,         │
│            no visibility, compliance nightmares                         │
└─────────────────────────────────────────────────────────────────────────┘
                                    ↓
┌─────────────────────────────────────────────────────────────────────────┐
│                    AFTER (Our System)                                   │
├─────────────────────────────────────────────────────────────────────────┤
│  Employee → Submit Form → Auto-route to correct approvers →             │
│  → Real-time status → Automatic notifications → Full audit log          │
│                                                                         │
│  Benefits: Consistent process, complete visibility, compliance ready,   │
│            automated escalation, data-driven insights                   │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Why This Matters (Senior Perspective)

### The Senior Engineer's Mindset

Building an approval system seems deceptively simple at first glance. Many developers think:
> "It's just forms, a database, and some if-statements for approvals."

**This is dangerously wrong.** Here's what actually matters:

#### 1. Multi-Tenancy is the Foundation, Not an Afterthought

```
WRONG APPROACH (What juniors do):
├── Build features first
├── Add "company_id" column later
├── Hope filtering works everywhere
└── Result: Data leaks, security disasters

CORRECT APPROACH (What seniors do):
├── Design multi-tenancy from day one
├── Every query automatically scoped
├── Security tested before features
└── Result: Bulletproof isolation
```

Multi-tenancy affects EVERY layer of your application:
- **Database**: Every table needs tenant isolation
- **API**: Every endpoint must validate tenant access
- **Frontend**: Users should never see other companies' data
- **Caching**: Cache keys must include tenant ID
- **Logging**: Logs must identify tenant for debugging

#### 2. Workflow Engines Are State Machines

The approval workflow is a **finite state machine** with:
- **States**: Draft, Pending, Approved, Rejected, Cancelled
- **Transitions**: Submit, Approve, Reject, Cancel, Escalate
- **Guards**: Permission checks before transitions
- **Side Effects**: Notifications, audit logs, next-step routing

```
                    ┌──────────────┐
                    │    DRAFT     │
                    └──────┬───────┘
                           │ submit()
                           ▼
                    ┌──────────────┐
          ┌─────────│   PENDING    │─────────┐
          │         └──────────────┘         │
          │ approve()              reject()  │
          ▼                                  ▼
   ┌──────────────┐                 ┌──────────────┐
   │   APPROVED   │                 │   REJECTED   │
   └──────────────┘                 └──────────────┘
```

#### 3. Dynamic Forms Require Schema Validation

When forms are user-defined, you can't hardcode validation. You need:
- **JSON Schema** for form definitions
- **Runtime validation engine** on both frontend and backend
- **Type coercion** for different field types
- **Conditional logic** for field visibility

#### 4. Audit Trails Are Legal Requirements

In many industries (healthcare, finance, government), approval systems must:
- Log every action with timestamp and actor
- Be tamper-proof (append-only)
- Support compliance queries
- Retain data for years

---

## System Architecture Overview

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              FRONTEND LAYER                                 │
│                         Next.js 14+ (App Router)                            │
├─────────────────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │   Admin     │  │   Request   │  │  Approval   │  │   Reports   │         │
│  │   Panel     │  │   Forms     │  │  Dashboard  │  │   Module    │         │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘         │
│                                                                             │
│  Shared: Auth Context, API Client, UI Components (shadcn/ui)                │
└─────────────────────────────────────────────────────────────────────────────┘
                                     │
                                     │ HTTPS/REST
                                     ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              API GATEWAY                                    │
│                           Go + Gin Framework                                │
├─────────────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                        MIDDLEWARE STACK                             │    │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐        │    │
│  │  │  CORS   │→│  Rate   │→│  Auth   │→│  RBAC   │→│ Tenant  │        │    │
│  │  │         │ │ Limiter │ │  JWT    │ │  Check  │ │  Scope  │        │    │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘        │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                             │
│  ┌──────────────────────────────────────────────────────────────────────┐   │
│  │                          BUSINESS LOGIC                              │   │
│  │  ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌───────────┐             │   │
│  │  │   Auth    │ │   User    │ │  Workflow │ │  Request  │             │   │
│  │  │  Service  │ │  Service  │ │   Engine  │ │  Service  │             │   │
│  │  └───────────┘ └───────────┘ └───────────┘ └───────────┘             │   │
│  │  ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌───────────┐             │   │
│  │  │   Form    │ │  Approval │ │   Audit   │ │  Notif    │             │   │
│  │  │  Builder  │ │  Service  │ │  Logger   │ │  Service  │             │   │
│  │  └───────────┘ └───────────┘ └───────────┘ └───────────┘             │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
                                     │
                                     │ GORM ORM
                                     ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                             DATA LAYER                                      │
│                              SQLite                                         │
├─────────────────────────────────────────────────────────────────────────────┤
│  ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌───────────┐      │
│  │ Companies │ │   Users   │ │   Roles   │ │ Workflows │ │ Requests  │      │
│  └───────────┘ └───────────┘ └───────────┘ └───────────┘ └───────────┘      │
│  ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌───────────┐                    │
│  │  Forms    │ │ Approvals │ │   Audit   │ │  Notifs   │                    │
│  │           │ │           │ │   Logs    │ │           │                    │
│  └───────────┘ └───────────┘ └───────────┘ └───────────┘                    │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Request Lifecycle Flow

```mermaid
sequenceDiagram
    participant U as User
    participant FE as Frontend
    participant API as Backend API
    participant WF as Workflow Engine
    participant DB as Database
    participant N as Notification Service

    U->>FE: Fill request form
    FE->>FE: Client-side validation
    FE->>API: POST /api/v1/requests
    API->>API: JWT validation
    API->>API: RBAC permission check
    API->>DB: Get workflow definition
    DB-->>API: Workflow config
    API->>WF: Initialize workflow
    WF->>WF: Determine first approvers
    WF->>DB: Create request + approval tasks
    DB-->>WF: Request ID
    WF->>N: Queue notifications
    N->>N: Send emails to approvers
    API-->>FE: 201 Created (request_id)
    FE-->>U: Show success + tracking ID
```

---

## Core Domain Concepts

### Entity Relationship Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          DOMAIN MODEL                                       │
└─────────────────────────────────────────────────────────────────────────────┘

COMPANY (Tenant)
├── Has many USERS
├── Has many ROLES
├── Has many WORKFLOWS
├── Has many FORM_TEMPLATES
└── Has many REQUESTS

USER
├── Belongs to COMPANY
├── Has one ROLE
├── Can submit REQUESTS
├── Can be assigned APPROVAL_TASKS
└── Has many AUDIT_LOGS

ROLE
├── Belongs to COMPANY
├── Has many PERMISSIONS (JSON array)
└── Has many USERS

WORKFLOW
├── Belongs to COMPANY
├── Has many WORKFLOW_STEPS
├── Has one FORM_TEMPLATE
└── Has many REQUESTS

WORKFLOW_STEP
├── Belongs to WORKFLOW
├── Defines approver rules (role/user/manager)
├── Defines step order and type (sequential/parallel)
└── Defines conditions for routing

FORM_TEMPLATE
├── Belongs to COMPANY
├── Has FIELD_DEFINITIONS (JSON schema)
├── Has VALIDATION_RULES (JSON)
└── Used by WORKFLOWS

REQUEST
├── Belongs to COMPANY
├── Belongs to WORKFLOW
├── Created by USER (requester)
├── Has FORM_DATA (JSON - filled form)
├── Has many APPROVAL_TASKS
├── Has STATUS (draft/pending/approved/rejected)
└── Has many AUDIT_LOGS

APPROVAL_TASK
├── Belongs to REQUEST
├── Assigned to USER (approver)
├── Has STATUS (pending/approved/rejected/skipped)
├── Has STEP_NUMBER
├── Has DECISION_DATE and COMMENTS
└── Has many AUDIT_LOGS

AUDIT_LOG
├── Belongs to COMPANY
├── References any entity (polymorphic)
├── Records ACTION, ACTOR, TIMESTAMP
├── Stores BEFORE/AFTER snapshots
└── Immutable (append-only)
```

### Key Business Rules

```go
// ============================================
// BUSINESS RULES - These govern all operations
// ============================================

// Rule 1: Multi-Tenant Isolation
// EVERY database query MUST include company_id filter
// NO exceptions. This is enforced via GORM scopes.

// Rule 2: Request State Transitions
// Valid transitions:
//   draft    → pending   (submit)
//   pending  → approved  (all required approvals received)
//   pending  → rejected  (any approver rejects)
//   pending  → cancelled (requester cancels)
//   draft    → cancelled (requester cancels)

// Rule 3: Approval Task Assignment
// Approvers determined by workflow step rules:
//   - specific_user: Assigned to a named user
//   - role:          Assigned to all users with that role
//   - manager:       Assigned to requester's manager
//   - dynamic:       Computed from request data (e.g., department head)

// Rule 4: Sequential vs Parallel Approvals
// Sequential: Step N must complete before Step N+1 starts
// Parallel:   Multiple approvers in same step can approve simultaneously

// Rule 5: Audit Everything
// Every state change creates an audit log entry
// Audit logs are immutable - no updates or deletes
```

---

## Technology Stack Deep Dive

### Why Go + Gin for Backend?

```
┌─────────────────────────────────────────────────────────────────┐
│                    GO ADVANTAGES                                │
├─────────────────────────────────────────────────────────────────┤
│ ✓ Static typing catches bugs at compile time                    │
│ ✓ Excellent concurrency model (goroutines, channels)            │
│ ✓ Fast compilation and execution                                │
│ ✓ Single binary deployment (no runtime dependencies)            │
│ ✓ Strong standard library                                       │
│ ✓ Built-in testing framework                                    │
│ ✓ Memory safety without garbage collection pauses               │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                    GIN FRAMEWORK ADVANTAGES                     │
├─────────────────────────────────────────────────────────────────┤
│ ✓ Fast HTTP router (radix tree based)                           │
│ ✓ Middleware support (auth, logging, recovery)                  │
│ ✓ JSON validation and binding                                   │
│ ✓ Error management                                              │
│ ✓ Rendering (JSON, XML, HTML)                                   │
│ ✓ Large ecosystem and community                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Why GORM for ORM?

```go
// ============================================
// GORM FEATURES WE'LL USE
// ============================================

// 1. Auto-migrations (development only)
db.AutoMigrate(&Company{}, &User{}, &Role{}, &Workflow{})

// 2. Hooks for audit logging
func (u *User) AfterUpdate(tx *gorm.DB) error {
    // Automatically log changes
    return createAuditLog(tx, "user", u.ID, "update", changes)
}

// 3. Scopes for multi-tenancy
func ForCompany(companyID uint) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Where("company_id = ?", companyID)
    }
}

// Usage: db.Scopes(ForCompany(123)).Find(&users)

// 4. Preloading for efficient queries
db.Preload("Approvals").Preload("Workflow").Find(&request)

// 5. Transactions for atomic operations
tx := db.Begin()
// ... multiple operations ...
tx.Commit() // or tx.Rollback()
```

### Why Next.js 14+ with App Router?

```
┌─────────────────────────────────────────────────────────────────┐
│                 NEXT.JS 14+ ADVANTAGES                          │
├─────────────────────────────────────────────────────────────────┤
│ ✓ App Router with React Server Components                       │
│ ✓ Built-in routing (file-based)                                 │
│ ✓ Server-side rendering for initial page loads                  │
│ ✓ API routes (though we use Go backend)                         │
│ ✓ TypeScript first-class support                                │
│ ✓ Optimized bundling and code splitting                         │
│ ✓ Image optimization                                            │
│ ✓ Middleware for auth checks                                    │
└─────────────────────────────────────────────────────────────────┘
```

### Why SQLite?

```
┌─────────────────────────────────────────────────────────────────┐
│                 SQLite FOR THIS PROJECT                         │
├─────────────────────────────────────────────────────────────────┤
│ ✓ Zero configuration - single file database                     │
│ ✓ Perfect for development and small-medium deployments          │
│ ✓ ACID compliant transactions                                   │
│ ✓ Supports JSON functions (for dynamic form data)               │
│ ✓ Easy backup (just copy the file)                              │
│ ✓ Can migrate to PostgreSQL later with minimal changes          │
│                                                                 │
│ LIMITATIONS TO BE AWARE OF:                                     │
│ ✗ Single writer at a time (WAL mode helps)                      │
│ ✗ No native JSONB (but JSON1 extension works)                   │
│ ✗ Limited concurrent connections                                │
│                                                                 │
│ MIGRATION PATH: If you outgrow SQLite, switch to PostgreSQL     │
│ GORM makes this mostly transparent                              │
└─────────────────────────────────────────────────────────────────┘
```

---

## Common Mid-Level Mistakes

### Mistake 1: Ignoring Multi-Tenancy Until Later

```go
// ============================================
// WRONG: Forgetting company_id filter
// ============================================
func GetAllUsers(c *gin.Context) {
    var users []User
    // DISASTER: Returns users from ALL companies!
    db.Find(&users)
    c.JSON(200, users)
}

// ============================================
// CORRECT: Always scope by company
// ============================================
func GetAllUsers(c *gin.Context) {
    companyID := c.GetUint("company_id") // From JWT middleware
    var users []User
    // SAFE: Only returns users from requester's company
    db.Where("company_id = ?", companyID).Find(&users)
    c.JSON(200, users)
}
```

### Mistake 2: Hardcoding Workflow Logic

```go
// ============================================
// WRONG: Hardcoded approval chain
// ============================================
func ProcessApproval(request *Request) {
    if request.Type == "vacation" {
        // What if a company wants different rules?
        notifyManager(request.RequesterID)
    } else if request.Type == "expense" {
        if request.Amount > 1000 {
            notifyFinanceDirector(request)
        }
    }
    // This doesn't scale!
}

// ============================================
// CORRECT: Data-driven workflow
// ============================================
func ProcessApproval(request *Request) {
    // Get workflow definition from database
    workflow := getWorkflow(request.WorkflowID)

    // Workflow engine evaluates rules
    nextApprovers := workflowEngine.DetermineApprovers(
        workflow,
        request,
        currentStep,
    )

    // Create approval tasks dynamically
    for _, approver := range nextApprovers {
        createApprovalTask(request, approver)
    }
}
```

### Mistake 3: No Input Validation on Dynamic Forms

```typescript
// ============================================
// WRONG: Trusting user input from dynamic forms
// ============================================
async function submitRequest(formData: any) {
    // formData could contain anything!
    await api.post('/requests', { data: formData })
}

// ============================================
// CORRECT: Validate against form schema
// ============================================
async function submitRequest(formData: unknown, formSchema: FormSchema) {
    // Validate client-side first
    const validationResult = validateAgainstSchema(formData, formSchema)

    if (!validationResult.valid) {
        showErrors(validationResult.errors)
        return
    }

    // Backend will also validate (defense in depth)
    await api.post('/requests', {
        data: formData,
        form_template_id: formSchema.id
    })
}
```

### Mistake 4: Missing Audit Trail

```go
// ============================================
// WRONG: No record of what happened
// ============================================
func ApproveRequest(c *gin.Context) {
    requestID := c.Param("id")
    db.Model(&Request{}).Where("id = ?", requestID).
        Update("status", "approved")
    c.JSON(200, gin.H{"message": "approved"})
}

// ============================================
// CORRECT: Full audit trail
// ============================================
func ApproveRequest(c *gin.Context) {
    requestID := c.Param("id")
    userID := c.GetUint("user_id")
    companyID := c.GetUint("company_id")

    // Use transaction for atomic operation
    tx := db.Begin()

    // Get current state for audit
    var request Request
    tx.First(&request, requestID)
    previousStatus := request.Status

    // Update status
    request.Status = "approved"
    tx.Save(&request)

    // Create audit log
    auditLog := AuditLog{
        CompanyID:    companyID,
        EntityType:   "request",
        EntityID:     request.ID,
        Action:       "status_change",
        ActorID:      userID,
        PreviousData: map[string]any{"status": previousStatus},
        NewData:      map[string]any{"status": "approved"},
        Timestamp:    time.Now(),
        IPAddress:    c.ClientIP(),
    }
    tx.Create(&auditLog)

    tx.Commit()
    c.JSON(200, request)
}
```

### Mistake 5: N+1 Query Problems

```go
// ============================================
// WRONG: N+1 queries (1 query + N additional queries)
// ============================================
func GetRequestsWithApprovers(companyID uint) []RequestDTO {
    var requests []Request
    db.Where("company_id = ?", companyID).Find(&requests)

    var results []RequestDTO
    for _, req := range requests {
        // This executes a query for EACH request!
        var approvals []Approval
        db.Where("request_id = ?", req.ID).Find(&approvals)
        results = append(results, RequestDTO{Request: req, Approvals: approvals})
    }
    return results // If 100 requests, that's 101 queries!
}

// ============================================
// CORRECT: Eager loading with Preload
// ============================================
func GetRequestsWithApprovers(companyID uint) []Request {
    var requests []Request
    db.Where("company_id = ?", companyID).
        Preload("Approvals").         // Load approvals in 1 query
        Preload("Approvals.Approver"). // Load approver details
        Preload("Workflow").          // Load workflow details
        Find(&requests)
    return requests // Just 4 queries total, regardless of count
}
```

---

## Project Structure

### Backend Structure (Go)

```
backend/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go               # Configuration loading
│   ├── database/
│   │   ├── database.go             # Database connection
│   │   ├── migrations.go           # Schema migrations
│   │   └── seeds.go                # Development seed data
│   ├── middleware/
│   │   ├── auth.go                 # JWT authentication
│   │   ├── rbac.go                 # Permission checking
│   │   ├── tenant.go               # Multi-tenant scoping
│   │   ├── ratelimit.go            # Rate limiting
│   │   └── logger.go               # Request logging
│   ├── models/
│   │   ├── company.go              # Company entity
│   │   ├── user.go                 # User entity
│   │   ├── role.go                 # Role entity
│   │   ├── workflow.go             # Workflow entities
│   │   ├── form_template.go        # Form definition
│   │   ├── request.go              # Request entity
│   │   ├── approval.go             # Approval task entity
│   │   └── audit_log.go            # Audit log entity
│   ├── handlers/
│   │   ├── auth_handler.go         # Login, register, refresh
│   │   ├── company_handler.go      # Company management
│   │   ├── user_handler.go         # User CRUD
│   │   ├── role_handler.go         # Role management
│   │   ├── workflow_handler.go     # Workflow CRUD
│   │   ├── form_handler.go         # Form template CRUD
│   │   ├── request_handler.go      # Request operations
│   │   └── approval_handler.go     # Approval operations
│   ├── services/
│   │   ├── auth_service.go         # Authentication logic
│   │   ├── workflow_engine.go      # Workflow processing
│   │   ├── form_validator.go       # Dynamic form validation
│   │   ├── notification_service.go # Email/notification sending
│   │   └── audit_service.go        # Audit log management
│   ├── dto/
│   │   ├── requests.go             # Request DTOs
│   │   └── responses.go            # Response DTOs
│   └── utils/
│       ├── jwt.go                  # JWT utilities
│       ├── hash.go                 # Password hashing
│       └── validators.go           # Custom validators
├── pkg/
│   └── errors/
│       └── errors.go               # Custom error types
├── go.mod
├── go.sum
└── .env.example
```

### Frontend Structure (Next.js)

```
frontend/
├── app/
│   ├── (auth)/
│   │   ├── login/
│   │   │   └── page.tsx            # Login page
│   │   └── register/
│   │       └── page.tsx            # Company registration
│   ├── (dashboard)/
│   │   ├── layout.tsx              # Dashboard layout with sidebar
│   │   ├── page.tsx                # Dashboard home
│   │   ├── requests/
│   │   │   ├── page.tsx            # My requests list
│   │   │   ├── new/
│   │   │   │   └── page.tsx        # New request form
│   │   │   └── [id]/
│   │   │       └── page.tsx        # Request details
│   │   ├── approvals/
│   │   │   ├── page.tsx            # Pending approvals
│   │   │   └── [id]/
│   │   │       └── page.tsx        # Approval action page
│   │   └── admin/
│   │       ├── users/
│   │       │   └── page.tsx        # User management
│   │       ├── roles/
│   │       │   └── page.tsx        # Role management
│   │       ├── workflows/
│   │       │   ├── page.tsx        # Workflow list
│   │       │   └── [id]/
│   │       │       └── page.tsx    # Workflow builder
│   │       └── forms/
│   │           ├── page.tsx        # Form templates
│   │           └── [id]/
│   │               └── page.tsx    # Form builder
│   └── layout.tsx                  # Root layout
├── components/
│   ├── ui/                         # shadcn/ui components
│   ├── forms/
│   │   ├── DynamicForm.tsx         # Renders forms from schema
│   │   └── FormBuilder.tsx         # Visual form builder
│   ├── workflow/
│   │   ├── WorkflowBuilder.tsx     # Visual workflow editor
│   │   └── WorkflowViewer.tsx      # Workflow visualization
│   └── shared/
│       ├── DataTable.tsx           # Generic data table
│       ├── LoadingSpinner.tsx      # Loading state
│       └── ErrorBoundary.tsx       # Error handling
├── lib/
│   ├── api.ts                      # API client
│   ├── auth.ts                     # Auth utilities
│   └── utils.ts                    # Helper functions
├── hooks/
│   ├── useAuth.ts                  # Authentication hook
│   ├── useRequests.ts              # Requests data hook
│   └── useWorkflows.ts             # Workflows data hook
├── types/
│   ├── api.ts                      # API response types
│   ├── models.ts                   # Domain model types
│   └── forms.ts                    # Form schema types
├── package.json
├── tailwind.config.js
├── tsconfig.json
└── next.config.js
```

---

## Development Workflow

### Recommended Order of Development

```
PHASE 1: FOUNDATION (Files 00-06)
├── 1. Project setup (both frontend & backend)
├── 2. Database schema design
├── 3. Multi-tenancy infrastructure
└── 4. Authentication system

PHASE 2: CORE RBAC (Files 07-08)
├── 5. Role and permission system
└── 6. Company and user management

PHASE 3: DYNAMIC FEATURES (Files 09-12)
├── 7. Form builder (data structures)
├── 8. Workflow engine (core logic)
├── 9. Request submission flow
└── 10. Approval processing

PHASE 4: FRONTEND (Files 13-15)
├── 11. Admin panel
├── 12. Request forms UI
└── 13. Approval dashboard

PHASE 5: POLISH (Files 16-20)
├── 14. Notification system
├── 15. Audit trail implementation
├── 16. Testing strategy
├── 17. Deployment
└── 18. Optimization
```

### Git Workflow

```bash
# Branch naming convention
feature/   # New features (feature/workflow-engine)
fix/       # Bug fixes (fix/tenant-isolation)
refactor/  # Code improvements (refactor/api-structure)
docs/      # Documentation (docs/api-reference)

# Commit message format
type(scope): description

# Examples:
feat(workflow): add parallel approval support
fix(auth): resolve JWT expiration handling
refactor(handlers): extract common validation logic
docs(api): add OpenAPI specifications
```

---

## Security Philosophy

### Defense in Depth

```
┌─────────────────────────────────────────────────────────────────┐
│                    SECURITY LAYERS                               │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  Layer 1: Network                                                │
│  ├── HTTPS only (TLS 1.3)                                       │
│  ├── Rate limiting per IP                                       │
│  └── CORS policy                                                │
│                                                                  │
│  Layer 2: Authentication                                         │
│  ├── JWT with short expiration (15 min)                         │
│  ├── Refresh tokens (7 days, rotated)                           │
│  └── Password hashing (bcrypt, cost 12)                         │
│                                                                  │
│  Layer 3: Authorization                                          │
│  ├── RBAC permission checks on every endpoint                   │
│  ├── Resource ownership validation                               │
│  └── Multi-tenant isolation                                      │
│                                                                  │
│  Layer 4: Input Validation                                       │
│  ├── Type checking (Go structs, TypeScript)                     │
│  ├── Schema validation (JSON Schema)                            │
│  └── SQL injection prevention (parameterized queries)           │
│                                                                  │
│  Layer 5: Output Encoding                                        │
│  ├── JSON encoding for API responses                            │
│  ├── HTML escaping in frontend                                  │
│  └── Content-Type headers                                       │
│                                                                  │
│  Layer 6: Audit & Monitoring                                     │
│  ├── All actions logged                                         │
│  ├── Anomaly detection                                          │
│  └── Alerting on suspicious patterns                            │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Security Checklist (Per Feature)

```markdown
For every new endpoint, verify:
[ ] Authentication required? (JWT middleware)
[ ] RBAC permission defined? (which roles can access)
[ ] Multi-tenant filter applied? (company_id in queries)
[ ] Input validated? (struct binding, custom validators)
[ ] Sensitive data protected? (no passwords in responses)
[ ] Audit log created? (for state changes)
[ ] Rate limiting appropriate? (prevent abuse)
[ ] Error messages safe? (no stack traces to client)
```

---

## Performance Goals

### Target Metrics

```
┌─────────────────────────────────────────────────────────────────┐
│                    PERFORMANCE TARGETS                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  API Response Times (p95):                                       │
│  ├── Simple reads (get user):     < 50ms                        │
│  ├── List queries (paginated):    < 100ms                       │
│  ├── Complex queries (reports):   < 500ms                       │
│  └── Write operations:            < 200ms                       │
│                                                                  │
│  Frontend Metrics:                                               │
│  ├── First Contentful Paint:      < 1.5s                        │
│  ├── Time to Interactive:         < 3s                          │
│  └── Largest Contentful Paint:    < 2.5s                        │
│                                                                  │
│  System Capacity (per tenant):                                   │
│  ├── Concurrent users:            500                           │
│  ├── Requests per day:            10,000                        │
│  └── Active workflows:            100                           │
│                                                                  │
│  Database:                                                       │
│  ├── Query time (indexed):        < 10ms                        │
│  └── Write throughput:            100 ops/sec                   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Performance Strategy

```go
// ============================================
// PERFORMANCE PATTERNS WE'LL IMPLEMENT
// ============================================

// 1. Database Indexing
// - Index on company_id (every table)
// - Composite indexes for common queries
// - Partial indexes for status filters

// 2. Eager Loading
// - Preload related entities
// - Avoid N+1 query problems

// 3. Pagination
// - Cursor-based for large datasets
// - Limit + offset for simple cases

// 4. Caching (if needed)
// - Cache workflow definitions (rarely change)
// - Cache user permissions (checked every request)
// - Invalidate on updates

// 5. Connection Pooling
// - GORM connection pool configuration
// - Appropriate pool size for SQLite

// 6. Query Optimization
// - Select only needed columns
// - Use EXISTS instead of COUNT where possible
// - Batch operations for bulk updates
```

---

## Next Steps

With this overview complete, proceed to:

**[01-ARCHITECTURE-DECISIONS.md](./01-ARCHITECTURE-DECISIONS.md)** - Deep dive into architectural patterns and trade-offs

This guide will take you through:
1. Why we chose each technology
2. Alternative approaches we considered
3. The specific patterns we'll implement
4. How each decision affects the overall system

---

## Quick Reference

### Key Files for Each Feature

| Feature | Backend | Frontend |
|---------|---------|----------|
| Auth | `handlers/auth_handler.go`, `middleware/auth.go` | `app/(auth)/*`, `hooks/useAuth.ts` |
| Multi-tenancy | `middleware/tenant.go` | Automatic via API |
| RBAC | `middleware/rbac.go`, `models/role.go` | `hooks/usePermissions.ts` |
| Workflows | `services/workflow_engine.go` | `components/workflow/*` |
| Forms | `services/form_validator.go` | `components/forms/*` |
| Requests | `handlers/request_handler.go` | `app/(dashboard)/requests/*` |
| Approvals | `handlers/approval_handler.go` | `app/(dashboard)/approvals/*` |

### API Endpoint Summary

```
Authentication:
POST   /api/v1/auth/register       # Company + admin user registration
POST   /api/v1/auth/login          # User login
POST   /api/v1/auth/refresh        # Token refresh
POST   /api/v1/auth/logout         # Logout (invalidate refresh token)

Users & Roles:
GET    /api/v1/users               # List company users
POST   /api/v1/users               # Create user
GET    /api/v1/roles               # List company roles
POST   /api/v1/roles               # Create role

Workflows:
GET    /api/v1/workflows           # List workflows
POST   /api/v1/workflows           # Create workflow
PUT    /api/v1/workflows/:id       # Update workflow
GET    /api/v1/workflows/:id       # Get workflow details

Forms:
GET    /api/v1/forms               # List form templates
POST   /api/v1/forms               # Create form template
GET    /api/v1/forms/:id           # Get form schema

Requests:
GET    /api/v1/requests            # List my requests
POST   /api/v1/requests            # Submit new request
GET    /api/v1/requests/:id        # Get request details

Approvals:
GET    /api/v1/approvals/pending   # My pending approvals
POST   /api/v1/approvals/:id/approve  # Approve request
POST   /api/v1/approvals/:id/reject   # Reject request
```
