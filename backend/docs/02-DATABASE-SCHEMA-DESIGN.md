# 02 - Database Schema Design

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Entity Relationship Diagram](#entity-relationship-diagram)
3. [Table Definitions](#table-definitions)
4. [Index Strategy](#index-strategy)
5. [JSON Column Schemas](#json-column-schemas)
6. [GORM Model Definitions](#gorm-model-definitions)
7. [Migration Strategy](#migration-strategy)
8. [Seed Data](#seed-data)
9. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
10. [Performance Considerations](#performance-considerations)

---

## Why This Matters (Senior Perspective)

### Database Design is Your Foundation

Your database schema is the single most important technical decision. Bad schema design leads to:

```
CONSEQUENCES OF POOR SCHEMA DESIGN:
├── N+1 query problems (missing relationships)
├── Full table scans (missing indexes)
├── Data inconsistency (missing constraints)
├── Security holes (missing tenant isolation)
├── Inflexibility (wrong normalization level)
└── Technical debt that compounds over time
```

### Schema Design Principles for This System

```
PRINCIPLES WE FOLLOW:
1. Every table has company_id (multi-tenant isolation)
2. Soft deletes for audit trail (deleted_at column)
3. Timestamps on everything (created_at, updated_at)
4. UUIDs for external references (security)
5. JSON for user-defined schemas (flexibility)
6. Proper indexes for all query patterns
7. Foreign keys for referential integrity
```

---

## Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              ENTITY RELATIONSHIP DIAGRAM                             │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                      │
│  ┌───────────────┐                                                                  │
│  │   COMPANIES   │                                                                  │
│  ├───────────────┤                                                                  │
│  │ id (PK)       │                                                                  │
│  │ name          │                                                                  │
│  │ slug          │──────────────────────────────────────────────────────────────┐   │
│  │ settings      │                                                              │   │
│  │ created_at    │                                                              │   │
│  │ updated_at    │                                                              │   │
│  │ deleted_at    │                                                              │   │
│  └───────┬───────┘                                                              │   │
│          │                                                                      │   │
│          │ 1:N                                                                  │   │
│          ▼                                                                      │   │
│  ┌───────────────┐         ┌───────────────┐         ┌───────────────┐         │   │
│  │     USERS     │         │     ROLES     │         │  DEPARTMENTS  │         │   │
│  ├───────────────┤         ├───────────────┤         ├───────────────┤         │   │
│  │ id (PK)       │    N:1  │ id (PK)       │         │ id (PK)       │         │   │
│  │ company_id(FK)│◄────────│ company_id(FK)│────────►│ company_id(FK)│         │   │
│  │ role_id (FK)  │────────►│ name          │         │ name          │         │   │
│  │ department_id │────────►│ permissions   │         │ manager_id    │         │   │
│  │ manager_id    │         │ created_at    │         │ created_at    │         │   │
│  │ email         │         │ updated_at    │         │ updated_at    │         │   │
│  │ password_hash │         │ deleted_at    │         │ deleted_at    │         │   │
│  │ name          │         └───────────────┘         └───────────────┘         │   │
│  │ status        │                                                              │   │
│  │ created_at    │                                                              │   │
│  │ updated_at    │                                                              │   │
│  │ deleted_at    │                                                              │   │
│  └───────┬───────┘                                                              │   │
│          │                                                                      │   │
│          │ 1:N (requester)                                                      │   │
│          ▼                                                                      │   │
│  ┌───────────────┐         ┌───────────────┐         ┌───────────────┐         │   │
│  │   WORKFLOWS   │────────►│ FORM_TEMPLATES│         │   REQUESTS    │         │   │
│  ├───────────────┤   1:1   ├───────────────┤         ├───────────────┤         │   │
│  │ id (PK)       │         │ id (PK)       │    N:1  │ id (PK)       │         │   │
│  │ company_id(FK)│         │ company_id(FK)│◄────────│ company_id(FK)│         │   │
│  │ name          │         │ name          │         │ workflow_id   │─────────┤   │
│  │ description   │         │ description   │         │ requester_id  │         │   │
│  │ form_templ_id │────────►│ fields        │         │ form_data     │         │   │
│  │ definition    │         │ validation    │         │ status        │         │   │
│  │ is_active     │         │ created_at    │         │ submitted_at  │         │   │
│  │ created_at    │         │ updated_at    │         │ completed_at  │         │   │
│  │ updated_at    │         │ deleted_at    │         │ created_at    │         │   │
│  │ deleted_at    │         └───────────────┘         │ updated_at    │         │   │
│  └───────────────┘                                   │ deleted_at    │         │   │
│                                                      └───────┬───────┘         │   │
│                                                              │                 │   │
│                                                              │ 1:N             │   │
│                                                              ▼                 │   │
│                                                      ┌───────────────┐         │   │
│                                                      │   APPROVALS   │         │   │
│                                                      ├───────────────┤         │   │
│                                                      │ id (PK)       │         │   │
│                                                      │ company_id(FK)│─────────┘   │
│                                                      │ request_id(FK)│             │
│                                                      │ approver_id   │             │
│                                                      │ step_number   │             │
│                                                      │ step_name     │             │
│                                                      │ status        │             │
│                                                      │ comments      │             │
│                                                      │ decided_at    │             │
│                                                      │ created_at    │             │
│                                                      │ updated_at    │             │
│                                                      └───────────────┘             │
│                                                                                     │
│  ┌───────────────┐         ┌───────────────┐                                       │
│  │  AUDIT_LOGS   │         │ REFRESH_TOKENS│                                       │
│  ├───────────────┤         ├───────────────┤                                       │
│  │ id (PK)       │         │ id (PK)       │                                       │
│  │ company_id(FK)│         │ user_id (FK)  │                                       │
│  │ user_id (FK)  │         │ token_hash    │                                       │
│  │ entity_type   │         │ expires_at    │                                       │
│  │ entity_id     │         │ created_at    │                                       │
│  │ action        │         │ revoked_at    │                                       │
│  │ changes       │         └───────────────┘                                       │
│  │ ip_address    │                                                                 │
│  │ user_agent    │                                                                 │
│  │ created_at    │                                                                 │
│  └───────────────┘                                                                 │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Table Definitions

### Companies Table

```sql
-- ============================================
-- TABLE: companies
-- PURPOSE: Tenant (organization) data
-- MULTI-TENANCY: This IS the tenant table
-- RELATIONSHIPS: Parent of all tenant-specific data
-- ============================================

CREATE TABLE companies (
    -- Primary key
    -- AUTO-INCREMENT: SQLite handles this automatically
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Company name (display)
    -- VALIDATION: Required, 2-100 characters
    -- FRONTEND: Shown in header, reports
    name VARCHAR(100) NOT NULL,

    -- URL-safe slug for subdomain/routing
    -- VALIDATION: Unique globally, lowercase, alphanumeric with hyphens
    -- USAGE: https://app.example.com/{slug} or {slug}.app.example.com
    slug VARCHAR(50) NOT NULL UNIQUE,

    -- Company settings (JSON)
    -- CONTAINS: timezone, date_format, notification preferences
    -- DEFAULT: Empty JSON object
    settings TEXT DEFAULT '{}',

    -- Subscription/plan information
    -- VALUES: 'trial', 'basic', 'professional', 'enterprise'
    plan VARCHAR(20) DEFAULT 'trial',

    -- Timestamps
    -- GORM: Automatically managed
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Soft delete
    -- GORM: Automatically filtered in queries when set
    -- AUDIT: Preserves data for compliance
    deleted_at DATETIME
);

-- Indexes
CREATE INDEX idx_companies_slug ON companies(slug);
CREATE INDEX idx_companies_deleted_at ON companies(deleted_at);
```

### Roles Table

```sql
-- ============================================
-- TABLE: roles
-- PURPOSE: Define permission sets for users
-- MULTI-TENANCY: company_id required
-- RELATIONSHIPS: Has many Users
-- ============================================

CREATE TABLE roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation
    -- CRITICAL: Every query must filter by this
    -- FOREIGN KEY: References companies(id)
    company_id INTEGER NOT NULL,

    -- Role name (display)
    -- VALIDATION: Required, unique per company
    -- EXAMPLES: "Admin", "HR Manager", "Employee"
    name VARCHAR(100) NOT NULL,

    -- Role description
    -- USAGE: Help text in admin UI
    description TEXT,

    -- Permissions array (JSON)
    -- FORMAT: ["permission:action", "permission:action"]
    -- EXAMPLES: ["users:read", "users:create", "requests:approve"]
    -- FRONTEND: Controls UI visibility and API access
    permissions TEXT DEFAULT '[]',

    -- System role flag
    -- TRUE: Cannot be deleted, special handling
    -- EXAMPLES: "Super Admin" role for company owner
    is_system_role BOOLEAN DEFAULT FALSE,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),

    -- Unique role name per company
    UNIQUE(company_id, name)
);

-- Indexes
CREATE INDEX idx_roles_company_id ON roles(company_id);
CREATE INDEX idx_roles_deleted_at ON roles(deleted_at);
```

### Departments Table

```sql
-- ============================================
-- TABLE: departments
-- PURPOSE: Organizational structure for routing approvals
-- MULTI-TENANCY: company_id required
-- RELATIONSHIPS: Has many Users, has one Manager (User)
-- ============================================

CREATE TABLE departments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation
    company_id INTEGER NOT NULL,

    -- Department name
    -- EXAMPLES: "Engineering", "Human Resources", "Finance"
    name VARCHAR(100) NOT NULL,

    -- Department code (optional)
    -- USAGE: Integration with external systems
    code VARCHAR(20),

    -- Department manager
    -- USAGE: "requester_manager" approval type uses this
    -- NULL: Department has no manager assigned
    manager_id INTEGER,

    -- Parent department (for hierarchy)
    -- NULL: Top-level department
    parent_id INTEGER,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),
    FOREIGN KEY (manager_id) REFERENCES users(id),
    FOREIGN KEY (parent_id) REFERENCES departments(id),

    -- Unique department name per company
    UNIQUE(company_id, name)
);

-- Indexes
CREATE INDEX idx_departments_company_id ON departments(company_id);
CREATE INDEX idx_departments_manager_id ON departments(manager_id);
CREATE INDEX idx_departments_deleted_at ON departments(deleted_at);
```

### Users Table

```sql
-- ============================================
-- TABLE: users
-- PURPOSE: User accounts and profiles
-- MULTI-TENANCY: company_id required
-- RELATIONSHIPS: Belongs to Company, Role, Department
-- ============================================

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation
    company_id INTEGER NOT NULL,

    -- User's role (permission set)
    -- REQUIRED: Every user must have a role
    role_id INTEGER NOT NULL,

    -- User's department (optional)
    -- USAGE: Approval routing, reporting
    department_id INTEGER,

    -- User's direct manager (optional)
    -- USAGE: "requester_manager" approval type
    -- NULL: No manager assigned
    manager_id INTEGER,

    -- Authentication
    -- UNIQUE: Per company (allows same email in different companies)
    email VARCHAR(255) NOT NULL,

    -- Password hash (bcrypt)
    -- NEVER: Store or log plaintext passwords
    password_hash VARCHAR(255) NOT NULL,

    -- Profile information
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    avatar_url VARCHAR(500),

    -- Employee information
    employee_id VARCHAR(50),  -- External employee ID
    job_title VARCHAR(100),
    hire_date DATE,

    -- Account status
    -- VALUES: 'active', 'inactive', 'pending_activation'
    status VARCHAR(20) DEFAULT 'active',

    -- Email verification
    email_verified_at DATETIME,

    -- Last login tracking
    last_login_at DATETIME,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),
    FOREIGN KEY (role_id) REFERENCES roles(id),
    FOREIGN KEY (department_id) REFERENCES departments(id),
    FOREIGN KEY (manager_id) REFERENCES users(id),

    -- Unique email per company
    UNIQUE(company_id, email)
);

-- Indexes
CREATE INDEX idx_users_company_id ON users(company_id);
CREATE INDEX idx_users_role_id ON users(role_id);
CREATE INDEX idx_users_department_id ON users(department_id);
CREATE INDEX idx_users_manager_id ON users(manager_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_status ON users(status);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);

-- Composite index for login query
CREATE INDEX idx_users_company_email ON users(company_id, email);
```

### Form Templates Table

```sql
-- ============================================
-- TABLE: form_templates
-- PURPOSE: Define dynamic form structures
-- MULTI-TENANCY: company_id required
-- RELATIONSHIPS: Used by Workflows
-- ============================================

CREATE TABLE form_templates (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation
    company_id INTEGER NOT NULL,

    -- Form name
    -- EXAMPLES: "Vacation Request Form", "Expense Claim Form"
    name VARCHAR(100) NOT NULL,

    -- Form description
    -- USAGE: Help text shown to users
    description TEXT,

    -- Form fields definition (JSON)
    -- FORMAT: See JSON Schema section below
    -- CONTAINS: Field types, labels, validation rules
    fields TEXT NOT NULL DEFAULT '[]',

    -- Form-level validation rules (JSON)
    -- CONTAINS: Cross-field validation, conditional requirements
    validation_rules TEXT DEFAULT '{}',

    -- Form layout settings (JSON)
    -- CONTAINS: Columns, sections, styling hints
    layout TEXT DEFAULT '{}',

    -- Version for tracking changes
    -- INCREMENT: When form structure changes
    version INTEGER DEFAULT 1,

    -- Active status
    is_active BOOLEAN DEFAULT TRUE,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),

    -- Unique form name per company
    UNIQUE(company_id, name)
);

-- Indexes
CREATE INDEX idx_form_templates_company_id ON form_templates(company_id);
CREATE INDEX idx_form_templates_is_active ON form_templates(is_active);
CREATE INDEX idx_form_templates_deleted_at ON form_templates(deleted_at);
```

### Workflows Table

```sql
-- ============================================
-- TABLE: workflows
-- PURPOSE: Define approval workflow processes
-- MULTI-TENANCY: company_id required
-- RELATIONSHIPS: Has one Form Template, Has many Requests
-- ============================================

CREATE TABLE workflows (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation
    company_id INTEGER NOT NULL,

    -- Associated form template
    -- REQUIRED: Every workflow must have a form
    form_template_id INTEGER NOT NULL,

    -- Workflow name
    -- EXAMPLES: "Vacation Approval", "Expense Reimbursement"
    name VARCHAR(100) NOT NULL,

    -- Workflow description
    -- USAGE: Help text and documentation
    description TEXT,

    -- Workflow type/category
    -- EXAMPLES: "leave", "expense", "purchase", "general"
    category VARCHAR(50),

    -- Workflow definition (JSON)
    -- FORMAT: See JSON Schema section below
    -- CONTAINS: Steps, approvers, conditions, settings
    definition TEXT NOT NULL,

    -- SLA settings
    -- DEFAULT_SLA_HOURS: Expected completion time
    default_sla_hours INTEGER,

    -- Active status
    -- FALSE: New requests cannot use this workflow
    is_active BOOLEAN DEFAULT TRUE,

    -- Version for tracking changes
    version INTEGER DEFAULT 1,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),
    FOREIGN KEY (form_template_id) REFERENCES form_templates(id),

    -- Unique workflow name per company
    UNIQUE(company_id, name)
);

-- Indexes
CREATE INDEX idx_workflows_company_id ON workflows(company_id);
CREATE INDEX idx_workflows_form_template_id ON workflows(form_template_id);
CREATE INDEX idx_workflows_category ON workflows(category);
CREATE INDEX idx_workflows_is_active ON workflows(is_active);
CREATE INDEX idx_workflows_deleted_at ON workflows(deleted_at);
```

### Requests Table

```sql
-- ============================================
-- TABLE: requests
-- PURPOSE: Store submitted requests
-- MULTI-TENANCY: company_id required
-- RELATIONSHIPS: Belongs to Workflow, User; Has many Approvals
-- ============================================

CREATE TABLE requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation
    company_id INTEGER NOT NULL,

    -- Public reference number
    -- FORMAT: REQ-{company_id}-{sequential}
    -- USAGE: Displayed to users, used in emails
    reference_number VARCHAR(50) NOT NULL,

    -- Associated workflow
    workflow_id INTEGER NOT NULL,

    -- Request creator
    requester_id INTEGER NOT NULL,

    -- Form data (JSON)
    -- CONTAINS: User-submitted form values
    -- MATCHES: form_template.fields structure
    form_data TEXT NOT NULL,

    -- Request status
    -- VALUES: 'draft', 'pending', 'approved', 'rejected', 'cancelled'
    status VARCHAR(20) NOT NULL DEFAULT 'draft',

    -- Current step in workflow
    -- TRACKS: Progress through multi-step approvals
    current_step INTEGER DEFAULT 0,

    -- Priority level
    -- VALUES: 'low', 'normal', 'high', 'urgent'
    priority VARCHAR(20) DEFAULT 'normal',

    -- Status timestamps
    submitted_at DATETIME,
    completed_at DATETIME,

    -- Cancellation information
    cancelled_at DATETIME,
    cancelled_by INTEGER,
    cancellation_reason TEXT,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),
    FOREIGN KEY (workflow_id) REFERENCES workflows(id),
    FOREIGN KEY (requester_id) REFERENCES users(id),
    FOREIGN KEY (cancelled_by) REFERENCES users(id),

    -- Unique reference number globally
    UNIQUE(reference_number)
);

-- Indexes
CREATE INDEX idx_requests_company_id ON requests(company_id);
CREATE INDEX idx_requests_workflow_id ON requests(workflow_id);
CREATE INDEX idx_requests_requester_id ON requests(requester_id);
CREATE INDEX idx_requests_status ON requests(status);
CREATE INDEX idx_requests_reference_number ON requests(reference_number);
CREATE INDEX idx_requests_created_at ON requests(created_at);
CREATE INDEX idx_requests_deleted_at ON requests(deleted_at);

-- Composite index for common queries
CREATE INDEX idx_requests_company_status ON requests(company_id, status);
CREATE INDEX idx_requests_requester_status ON requests(requester_id, status);
```

### Approvals Table

```sql
-- ============================================
-- TABLE: approvals
-- PURPOSE: Track individual approval decisions
-- MULTI-TENANCY: company_id required
-- RELATIONSHIPS: Belongs to Request, User
-- ============================================

CREATE TABLE approvals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation (denormalized for query performance)
    company_id INTEGER NOT NULL,

    -- Parent request
    request_id INTEGER NOT NULL,

    -- Assigned approver
    approver_id INTEGER NOT NULL,

    -- Step information (denormalized from workflow)
    step_number INTEGER NOT NULL,
    step_name VARCHAR(100),

    -- Approval status
    -- VALUES: 'pending', 'approved', 'rejected', 'skipped'
    status VARCHAR(20) NOT NULL DEFAULT 'pending',

    -- Decision details
    comments TEXT,
    decided_at DATETIME,

    -- Delegation information
    -- If someone else approved on behalf of assigned approver
    delegated_to INTEGER,
    delegated_at DATETIME,

    -- Due date for SLA tracking
    due_at DATETIME,

    -- Reminder tracking
    reminder_sent_at DATETIME,
    reminder_count INTEGER DEFAULT 0,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),
    FOREIGN KEY (request_id) REFERENCES requests(id),
    FOREIGN KEY (approver_id) REFERENCES users(id),
    FOREIGN KEY (delegated_to) REFERENCES users(id)
);

-- Indexes
CREATE INDEX idx_approvals_company_id ON approvals(company_id);
CREATE INDEX idx_approvals_request_id ON approvals(request_id);
CREATE INDEX idx_approvals_approver_id ON approvals(approver_id);
CREATE INDEX idx_approvals_status ON approvals(status);
CREATE INDEX idx_approvals_step_number ON approvals(step_number);

-- Composite index for pending approvals query
CREATE INDEX idx_approvals_approver_status ON approvals(approver_id, status);
CREATE INDEX idx_approvals_request_step ON approvals(request_id, step_number);
```

### Audit Logs Table

```sql
-- ============================================
-- TABLE: audit_logs
-- PURPOSE: Immutable record of all system actions
-- MULTI-TENANCY: company_id required
-- RELATIONSHIPS: References any entity (polymorphic)
-- CRITICAL: Append-only, no updates or deletes
-- ============================================

CREATE TABLE audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation
    company_id INTEGER NOT NULL,

    -- Actor who performed the action
    -- NULL: System-generated actions
    user_id INTEGER,

    -- Entity being acted upon (polymorphic)
    -- EXAMPLES: 'request', 'approval', 'user', 'workflow'
    entity_type VARCHAR(50) NOT NULL,
    entity_id INTEGER NOT NULL,

    -- Action performed
    -- EXAMPLES: 'create', 'update', 'delete', 'submit', 'approve', 'reject'
    action VARCHAR(50) NOT NULL,

    -- Change details (JSON)
    -- CONTAINS: before/after values for updates
    -- FORMAT: {"before": {...}, "after": {...}}
    changes TEXT,

    -- Request context
    ip_address VARCHAR(45),  -- IPv6 compatible
    user_agent TEXT,

    -- Timestamp (immutable)
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),
    FOREIGN KEY (user_id) REFERENCES users(id)

    -- NOTE: No updated_at or deleted_at - audit logs are immutable
);

-- Indexes for common queries
CREATE INDEX idx_audit_logs_company_id ON audit_logs(company_id);
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

-- Composite index for entity history
CREATE INDEX idx_audit_logs_entity_time ON audit_logs(entity_type, entity_id, created_at);
```

### Refresh Tokens Table

```sql
-- ============================================
-- TABLE: refresh_tokens
-- PURPOSE: Store JWT refresh tokens for token rotation
-- SECURITY: Tokens are hashed, supports revocation
-- ============================================

CREATE TABLE refresh_tokens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Owner of the token
    user_id INTEGER NOT NULL,

    -- Token hash (SHA-256 of actual token)
    -- SECURITY: Never store plaintext tokens
    token_hash VARCHAR(64) NOT NULL UNIQUE,

    -- Token family for rotation detection
    -- SECURITY: Detect token reuse attacks
    family_id VARCHAR(36) NOT NULL,

    -- Expiration
    expires_at DATETIME NOT NULL,

    -- Revocation (soft delete for this table)
    revoked_at DATETIME,

    -- Device/session info
    device_info TEXT,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Indexes
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_refresh_tokens_family_id ON refresh_tokens(family_id);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);
```

### Notifications Table

```sql
-- ============================================
-- TABLE: notifications
-- PURPOSE: Store in-app notifications
-- MULTI-TENANCY: company_id required
-- ============================================

CREATE TABLE notifications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- Tenant isolation
    company_id INTEGER NOT NULL,

    -- Recipient
    user_id INTEGER NOT NULL,

    -- Notification type
    -- EXAMPLES: 'approval_required', 'request_approved', 'request_rejected'
    type VARCHAR(50) NOT NULL,

    -- Notification content
    title VARCHAR(255) NOT NULL,
    body TEXT,

    -- Related entity (optional)
    entity_type VARCHAR(50),
    entity_id INTEGER,

    -- Read status
    read_at DATETIME,

    -- Email sent status
    email_sent_at DATETIME,

    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    FOREIGN KEY (company_id) REFERENCES companies(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Indexes
CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_type ON notifications(type);
CREATE INDEX idx_notifications_read_at ON notifications(read_at);
CREATE INDEX idx_notifications_created_at ON notifications(created_at);

-- Composite index for unread notifications query
CREATE INDEX idx_notifications_user_unread ON notifications(user_id, read_at);
```

---

## Index Strategy

### Index Design Principles

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         INDEX STRATEGY                                       │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  RULE 1: Always index company_id                                            │
│  WHY: Every query filters by tenant                                         │
│                                                                              │
│  RULE 2: Index foreign keys                                                  │
│  WHY: JOINs need these for performance                                      │
│                                                                              │
│  RULE 3: Index columns used in WHERE clauses                                │
│  WHY: Direct lookups                                                         │
│                                                                              │
│  RULE 4: Create composite indexes for common query patterns                 │
│  WHY: Cover entire query with single index                                  │
│                                                                              │
│  RULE 5: Index deleted_at for soft delete queries                           │
│  WHY: GORM auto-adds "deleted_at IS NULL" to queries                        │
│                                                                              │
│  RULE 6: Don't over-index                                                    │
│  WHY: Each index slows writes and uses storage                              │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Common Query Patterns and Their Indexes

```sql
-- ============================================
-- QUERY PATTERN 1: Get user's pending approvals
-- ============================================
-- SELECT * FROM approvals
-- WHERE approver_id = ? AND status = 'pending'
-- ORDER BY created_at DESC

-- SUPPORTED BY:
CREATE INDEX idx_approvals_approver_status ON approvals(approver_id, status);

-- ============================================
-- QUERY PATTERN 2: Get company's requests by status
-- ============================================
-- SELECT * FROM requests
-- WHERE company_id = ? AND status = ?
-- ORDER BY created_at DESC

-- SUPPORTED BY:
CREATE INDEX idx_requests_company_status ON requests(company_id, status);

-- ============================================
-- QUERY PATTERN 3: User login lookup
-- ============================================
-- SELECT * FROM users
-- WHERE company_id = ? AND email = ?
-- AND deleted_at IS NULL

-- SUPPORTED BY:
CREATE INDEX idx_users_company_email ON users(company_id, email);

-- ============================================
-- QUERY PATTERN 4: Entity audit history
-- ============================================
-- SELECT * FROM audit_logs
-- WHERE entity_type = ? AND entity_id = ?
-- ORDER BY created_at DESC

-- SUPPORTED BY:
CREATE INDEX idx_audit_logs_entity_time ON audit_logs(entity_type, entity_id, created_at);

-- ============================================
-- QUERY PATTERN 5: User's own requests
-- ============================================
-- SELECT * FROM requests
-- WHERE requester_id = ? AND status IN (...)
-- ORDER BY created_at DESC

-- SUPPORTED BY:
CREATE INDEX idx_requests_requester_status ON requests(requester_id, status);
```

---

## JSON Column Schemas

### Form Template Fields Schema

```json
{
    "$schema": "http://json-schema.org/draft-07/schema#",
    "title": "FormFields",
    "description": "Schema for form_templates.fields column",
    "type": "array",
    "items": {
        "type": "object",
        "required": ["id", "type", "label"],
        "properties": {
            "id": {
                "type": "string",
                "description": "Unique field identifier (snake_case)",
                "pattern": "^[a-z][a-z0-9_]*$",
                "examples": ["leave_type", "start_date", "amount"]
            },
            "type": {
                "type": "string",
                "enum": [
                    "text",
                    "textarea",
                    "number",
                    "decimal",
                    "date",
                    "datetime",
                    "select",
                    "multiselect",
                    "radio",
                    "checkbox",
                    "file",
                    "user_select",
                    "department_select"
                ],
                "description": "Field input type"
            },
            "label": {
                "type": "string",
                "description": "Display label",
                "minLength": 1,
                "maxLength": 100
            },
            "placeholder": {
                "type": "string",
                "description": "Input placeholder text"
            },
            "help_text": {
                "type": "string",
                "description": "Help text shown below field"
            },
            "required": {
                "type": "boolean",
                "default": false,
                "description": "Whether field is required"
            },
            "default_value": {
                "description": "Default value for the field"
            },
            "options": {
                "type": "array",
                "description": "Options for select/radio fields",
                "items": {
                    "type": "object",
                    "required": ["value", "label"],
                    "properties": {
                        "value": { "type": "string" },
                        "label": { "type": "string" }
                    }
                }
            },
            "validation": {
                "type": "object",
                "description": "Validation rules",
                "properties": {
                    "min": { "type": "number" },
                    "max": { "type": "number" },
                    "min_length": { "type": "integer" },
                    "max_length": { "type": "integer" },
                    "pattern": { "type": "string" },
                    "pattern_message": { "type": "string" },
                    "min_date": { "type": "string" },
                    "max_date": { "type": "string" },
                    "allowed_file_types": {
                        "type": "array",
                        "items": { "type": "string" }
                    },
                    "max_file_size_mb": { "type": "number" }
                }
            },
            "conditional": {
                "type": "object",
                "description": "Show/hide based on other field values",
                "properties": {
                    "field": { "type": "string" },
                    "operator": {
                        "type": "string",
                        "enum": ["eq", "neq", "in", "not_in", "gt", "lt"]
                    },
                    "value": {}
                }
            },
            "order": {
                "type": "integer",
                "description": "Display order"
            },
            "width": {
                "type": "string",
                "enum": ["full", "half", "third"],
                "default": "full",
                "description": "Field width in form layout"
            }
        }
    }
}
```

### Example Form Fields JSON

```json
[
    {
        "id": "leave_type",
        "type": "select",
        "label": "Leave Type",
        "required": true,
        "options": [
            { "value": "annual", "label": "Annual Leave" },
            { "value": "sick", "label": "Sick Leave" },
            { "value": "personal", "label": "Personal Leave" },
            { "value": "unpaid", "label": "Unpaid Leave" }
        ],
        "order": 1
    },
    {
        "id": "start_date",
        "type": "date",
        "label": "Start Date",
        "required": true,
        "validation": {
            "min_date": "today"
        },
        "width": "half",
        "order": 2
    },
    {
        "id": "end_date",
        "type": "date",
        "label": "End Date",
        "required": true,
        "validation": {
            "min_date": "field:start_date"
        },
        "width": "half",
        "order": 3
    },
    {
        "id": "reason",
        "type": "textarea",
        "label": "Reason for Leave",
        "placeholder": "Please provide details about your leave request",
        "required": false,
        "validation": {
            "max_length": 500
        },
        "order": 4
    },
    {
        "id": "medical_certificate",
        "type": "file",
        "label": "Medical Certificate",
        "help_text": "Required for sick leave over 2 days",
        "required": false,
        "validation": {
            "allowed_file_types": ["pdf", "jpg", "png"],
            "max_file_size_mb": 5
        },
        "conditional": {
            "field": "leave_type",
            "operator": "eq",
            "value": "sick"
        },
        "order": 5
    }
]
```

### Workflow Definition Schema

```json
{
    "$schema": "http://json-schema.org/draft-07/schema#",
    "title": "WorkflowDefinition",
    "description": "Schema for workflows.definition column",
    "type": "object",
    "required": ["version", "steps"],
    "properties": {
        "version": {
            "type": "string",
            "const": "1.0"
        },
        "steps": {
            "type": "array",
            "minItems": 1,
            "items": {
                "type": "object",
                "required": ["step_number", "name", "approver_type"],
                "properties": {
                    "step_number": {
                        "type": "integer",
                        "minimum": 1,
                        "description": "Step order (same number = parallel)"
                    },
                    "name": {
                        "type": "string",
                        "description": "Human-readable step name"
                    },
                    "approver_type": {
                        "type": "string",
                        "enum": [
                            "specific_user",
                            "role",
                            "requester_manager",
                            "department_head",
                            "dynamic"
                        ]
                    },
                    "approver_config": {
                        "type": "object",
                        "properties": {
                            "user_id": { "type": "integer" },
                            "role_id": { "type": "integer" },
                            "field_path": { "type": "string" }
                        }
                    },
                    "required": {
                        "type": "boolean",
                        "default": true
                    },
                    "conditions": {
                        "type": "array",
                        "items": {
                            "type": "object",
                            "required": ["field", "operator", "value"],
                            "properties": {
                                "field": { "type": "string" },
                                "operator": {
                                    "type": "string",
                                    "enum": ["eq", "neq", "gt", "lt", "gte", "lte", "in", "contains"]
                                },
                                "value": {}
                            }
                        }
                    }
                }
            }
        },
        "settings": {
            "type": "object",
            "properties": {
                "require_all_approvals": {
                    "type": "boolean",
                    "default": true
                },
                "allow_requester_approval": {
                    "type": "boolean",
                    "default": false
                },
                "auto_escalate_days": {
                    "type": "integer",
                    "minimum": 1
                }
            }
        }
    }
}
```

---

## GORM Model Definitions

```go
// ============================================
// FILE: internal/models/models.go
// PURPOSE: GORM model definitions for all entities
// CONVENTIONS:
//   - All models embed BaseModel for common fields
//   - CompanyScoped trait for tenant isolation
//   - JSON tags for API responses
//   - GORM tags for database mapping
// ============================================

package models

import (
    "time"

    "gorm.io/datatypes"
    "gorm.io/gorm"
)

// ============================================
// BASE MODEL
// PURPOSE: Common fields for all entities
// USAGE: Embed in all models
// ============================================

type BaseModel struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // Soft delete, hidden from JSON
}

// ============================================
// COMPANY MODEL
// TABLE: companies
// PURPOSE: Tenant (organization) entity
// RELATIONSHIPS: Has many users, roles, workflows, etc.
// ============================================

type Company struct {
    BaseModel

    // Company name (display name)
    // VALIDATION: Required, 2-100 characters
    // API: Returned in responses, editable by company admin
    Name string `gorm:"size:100;not null" json:"name"`

    // URL-safe identifier
    // VALIDATION: Unique, lowercase, alphanumeric with hyphens
    // USAGE: Used in URLs, subdomains
    Slug string `gorm:"size:50;not null;uniqueIndex" json:"slug"`

    // Company settings (JSON)
    // CONTAINS: timezone, date_format, notification preferences
    // DEFAULT: Empty JSON object
    Settings datatypes.JSON `gorm:"type:json;default:'{}'" json:"settings"`

    // Subscription plan
    // VALUES: trial, basic, professional, enterprise
    Plan string `gorm:"size:20;default:'trial'" json:"plan"`

    // Relationships (for eager loading)
    Users      []User      `gorm:"foreignKey:CompanyID" json:"-"`
    Roles      []Role      `gorm:"foreignKey:CompanyID" json:"-"`
    Workflows  []Workflow  `gorm:"foreignKey:CompanyID" json:"-"`
}

// TableName specifies the table name for GORM
func (Company) TableName() string {
    return "companies"
}

// ============================================
// ROLE MODEL
// TABLE: roles
// PURPOSE: Permission set for users
// RELATIONSHIPS: Belongs to Company, Has many Users
// ============================================

type Role struct {
    BaseModel

    // Tenant isolation
    // CRITICAL: Must be set on creation
    // FILTER: All queries must include this
    CompanyID uint `gorm:"index;not null" json:"company_id"`

    // Role name
    // VALIDATION: Unique per company
    // EXAMPLES: "Admin", "HR Manager", "Employee"
    Name string `gorm:"size:100;not null" json:"name"`

    // Description for UI help text
    Description string `gorm:"type:text" json:"description"`

    // Permissions array (JSON)
    // FORMAT: ["resource:action", ...]
    // EXAMPLES: ["users:read", "users:create", "requests:approve"]
    Permissions datatypes.JSON `gorm:"type:json;default:'[]'" json:"permissions"`

    // System role flag (cannot be deleted)
    IsSystemRole bool `gorm:"default:false" json:"is_system_role"`

    // Relationships
    Company Company `gorm:"foreignKey:CompanyID" json:"-"`
    Users   []User  `gorm:"foreignKey:RoleID" json:"-"`
}

func (Role) TableName() string {
    return "roles"
}

// HasPermission checks if role has a specific permission
// USAGE: Called by RBAC middleware
// PARAMETERS:
//   - permission: string in format "resource:action"
// RETURNS: true if role has the permission
func (r *Role) HasPermission(permission string) bool {
    var permissions []string
    if err := r.Permissions.Unmarshal(&permissions); err != nil {
        return false
    }

    for _, p := range permissions {
        if p == permission || p == "*" {
            return true
        }
    }
    return false
}

// ============================================
// DEPARTMENT MODEL
// TABLE: departments
// PURPOSE: Organizational structure
// RELATIONSHIPS: Belongs to Company, Has many Users, Has one Manager
// ============================================

type Department struct {
    BaseModel

    CompanyID uint   `gorm:"index;not null" json:"company_id"`
    Name      string `gorm:"size:100;not null" json:"name"`
    Code      string `gorm:"size:20" json:"code"`

    // Manager of this department
    // USAGE: Approval routing
    ManagerID *uint `gorm:"index" json:"manager_id"`

    // Parent department for hierarchy
    ParentID *uint `gorm:"index" json:"parent_id"`

    // Relationships
    Company  Company     `gorm:"foreignKey:CompanyID" json:"-"`
    Manager  *User       `gorm:"foreignKey:ManagerID" json:"manager,omitempty"`
    Parent   *Department `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
    Children []Department `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

func (Department) TableName() string {
    return "departments"
}

// ============================================
// USER MODEL
// TABLE: users
// PURPOSE: User account and profile
// RELATIONSHIPS: Belongs to Company, Role, Department
// ============================================

type User struct {
    BaseModel

    CompanyID    uint  `gorm:"index;not null" json:"company_id"`
    RoleID       uint  `gorm:"index;not null" json:"role_id"`
    DepartmentID *uint `gorm:"index" json:"department_id"`
    ManagerID    *uint `gorm:"index" json:"manager_id"`

    // Authentication
    // EMAIL: Unique per company
    Email        string `gorm:"size:255;not null" json:"email"`
    PasswordHash string `gorm:"size:255;not null" json:"-"` // Never expose in JSON

    // Profile
    Name      string  `gorm:"size:255;not null" json:"name"`
    Phone     string  `gorm:"size:50" json:"phone"`
    AvatarURL string  `gorm:"size:500" json:"avatar_url"`

    // Employee information
    EmployeeID string     `gorm:"size:50" json:"employee_id"`
    JobTitle   string     `gorm:"size:100" json:"job_title"`
    HireDate   *time.Time `json:"hire_date"`

    // Status
    // VALUES: active, inactive, pending_activation
    Status          string     `gorm:"size:20;default:'active'" json:"status"`
    EmailVerifiedAt *time.Time `json:"email_verified_at"`
    LastLoginAt     *time.Time `json:"last_login_at"`

    // Relationships
    Company    Company     `gorm:"foreignKey:CompanyID" json:"-"`
    Role       Role        `gorm:"foreignKey:RoleID" json:"role,omitempty"`
    Department *Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
    Manager    *User       `gorm:"foreignKey:ManagerID" json:"manager,omitempty"`
}

func (User) TableName() string {
    return "users"
}

// IsActive checks if user can authenticate
func (u *User) IsActive() bool {
    return u.Status == "active"
}

// ============================================
// FORM TEMPLATE MODEL
// TABLE: form_templates
// PURPOSE: Dynamic form definition
// RELATIONSHIPS: Belongs to Company, Used by Workflows
// ============================================

type FormTemplate struct {
    BaseModel

    CompanyID uint   `gorm:"index;not null" json:"company_id"`
    Name      string `gorm:"size:100;not null" json:"name"`
    Description string `gorm:"type:text" json:"description"`

    // Form structure (JSON)
    // FORMAT: Array of field definitions
    // SEE: JSON Schema section
    Fields datatypes.JSON `gorm:"type:json;not null;default:'[]'" json:"fields"`

    // Validation rules (JSON)
    ValidationRules datatypes.JSON `gorm:"type:json;default:'{}'" json:"validation_rules"`

    // Layout configuration (JSON)
    Layout datatypes.JSON `gorm:"type:json;default:'{}'" json:"layout"`

    Version  int  `gorm:"default:1" json:"version"`
    IsActive bool `gorm:"default:true" json:"is_active"`

    // Relationships
    Company   Company    `gorm:"foreignKey:CompanyID" json:"-"`
    Workflows []Workflow `gorm:"foreignKey:FormTemplateID" json:"-"`
}

func (FormTemplate) TableName() string {
    return "form_templates"
}

// ============================================
// WORKFLOW MODEL
// TABLE: workflows
// PURPOSE: Approval workflow definition
// RELATIONSHIPS: Belongs to Company, Form Template; Has many Requests
// ============================================

type Workflow struct {
    BaseModel

    CompanyID      uint `gorm:"index;not null" json:"company_id"`
    FormTemplateID uint `gorm:"index;not null" json:"form_template_id"`

    Name        string `gorm:"size:100;not null" json:"name"`
    Description string `gorm:"type:text" json:"description"`
    Category    string `gorm:"size:50" json:"category"`

    // Workflow definition (JSON)
    // FORMAT: Steps, conditions, settings
    // SEE: JSON Schema section
    Definition datatypes.JSON `gorm:"type:json;not null" json:"definition"`

    DefaultSLAHours *int `json:"default_sla_hours"`
    IsActive        bool `gorm:"default:true" json:"is_active"`
    Version         int  `gorm:"default:1" json:"version"`

    // Relationships
    Company      Company      `gorm:"foreignKey:CompanyID" json:"-"`
    FormTemplate FormTemplate `gorm:"foreignKey:FormTemplateID" json:"form_template,omitempty"`
    Requests     []Request    `gorm:"foreignKey:WorkflowID" json:"-"`
}

func (Workflow) TableName() string {
    return "workflows"
}

// ============================================
// REQUEST STATUS ENUM
// PURPOSE: Type-safe status values
// ============================================

type RequestStatus string

const (
    RequestStatusDraft     RequestStatus = "draft"
    RequestStatusPending   RequestStatus = "pending"
    RequestStatusApproved  RequestStatus = "approved"
    RequestStatusRejected  RequestStatus = "rejected"
    RequestStatusCancelled RequestStatus = "cancelled"
)

// ============================================
// REQUEST MODEL
// TABLE: requests
// PURPOSE: Submitted request instance
// RELATIONSHIPS: Belongs to Company, Workflow, User; Has many Approvals
// ============================================

type Request struct {
    BaseModel

    CompanyID       uint          `gorm:"index;not null" json:"company_id"`
    ReferenceNumber string        `gorm:"size:50;not null;uniqueIndex" json:"reference_number"`
    WorkflowID      uint          `gorm:"index;not null" json:"workflow_id"`
    RequesterID     uint          `gorm:"index;not null" json:"requester_id"`

    // Form submission data (JSON)
    FormData datatypes.JSON `gorm:"type:json;not null" json:"form_data"`

    Status      RequestStatus `gorm:"size:20;not null;default:'draft'" json:"status"`
    CurrentStep int           `gorm:"default:0" json:"current_step"`
    Priority    string        `gorm:"size:20;default:'normal'" json:"priority"`

    // Timestamps
    SubmittedAt *time.Time `json:"submitted_at"`
    CompletedAt *time.Time `json:"completed_at"`

    // Cancellation
    CancelledAt        *time.Time `json:"cancelled_at"`
    CancelledBy        *uint      `json:"cancelled_by"`
    CancellationReason string     `gorm:"type:text" json:"cancellation_reason"`

    // Relationships
    Company   Company    `gorm:"foreignKey:CompanyID" json:"-"`
    Workflow  Workflow   `gorm:"foreignKey:WorkflowID" json:"workflow,omitempty"`
    Requester User       `gorm:"foreignKey:RequesterID" json:"requester,omitempty"`
    Approvals []Approval `gorm:"foreignKey:RequestID" json:"approvals,omitempty"`
}

func (Request) TableName() string {
    return "requests"
}

// CanSubmit checks if request can be submitted
func (r *Request) CanSubmit() bool {
    return r.Status == RequestStatusDraft
}

// CanCancel checks if request can be cancelled
func (r *Request) CanCancel(userID uint) bool {
    return r.RequesterID == userID &&
        (r.Status == RequestStatusDraft || r.Status == RequestStatusPending)
}

// IsFinal checks if request is in a terminal state
func (r *Request) IsFinal() bool {
    return r.Status == RequestStatusApproved ||
        r.Status == RequestStatusRejected ||
        r.Status == RequestStatusCancelled
}

// ============================================
// APPROVAL STATUS ENUM
// ============================================

type ApprovalStatus string

const (
    ApprovalStatusPending  ApprovalStatus = "pending"
    ApprovalStatusApproved ApprovalStatus = "approved"
    ApprovalStatusRejected ApprovalStatus = "rejected"
    ApprovalStatusSkipped  ApprovalStatus = "skipped"
)

// ============================================
// APPROVAL MODEL
// TABLE: approvals
// PURPOSE: Individual approval task
// RELATIONSHIPS: Belongs to Company, Request, User
// ============================================

type Approval struct {
    BaseModel

    CompanyID  uint `gorm:"index;not null" json:"company_id"`
    RequestID  uint `gorm:"index;not null" json:"request_id"`
    ApproverID uint `gorm:"index;not null" json:"approver_id"`

    StepNumber int    `gorm:"not null" json:"step_number"`
    StepName   string `gorm:"size:100" json:"step_name"`

    Status    ApprovalStatus `gorm:"size:20;not null;default:'pending'" json:"status"`
    Comments  string         `gorm:"type:text" json:"comments"`
    DecidedAt *time.Time     `json:"decided_at"`

    // Delegation
    DelegatedTo *uint      `json:"delegated_to"`
    DelegatedAt *time.Time `json:"delegated_at"`

    // SLA
    DueAt          *time.Time `json:"due_at"`
    ReminderSentAt *time.Time `json:"reminder_sent_at"`
    ReminderCount  int        `gorm:"default:0" json:"reminder_count"`

    // Relationships
    Company   Company  `gorm:"foreignKey:CompanyID" json:"-"`
    Request   Request  `gorm:"foreignKey:RequestID" json:"-"`
    Approver  User     `gorm:"foreignKey:ApproverID" json:"approver,omitempty"`
    Delegate  *User    `gorm:"foreignKey:DelegatedTo" json:"delegate,omitempty"`
}

func (Approval) TableName() string {
    return "approvals"
}

// IsPending checks if approval is awaiting decision
func (a *Approval) IsPending() bool {
    return a.Status == ApprovalStatusPending
}

// ============================================
// AUDIT LOG MODEL
// TABLE: audit_logs
// PURPOSE: Immutable action log
// NOTE: No UpdatedAt or DeletedAt - logs are immutable
// ============================================

type AuditLog struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time `json:"created_at"`

    CompanyID uint  `gorm:"index;not null" json:"company_id"`
    UserID    *uint `gorm:"index" json:"user_id"`

    EntityType string `gorm:"size:50;not null" json:"entity_type"`
    EntityID   uint   `gorm:"not null" json:"entity_id"`
    Action     string `gorm:"size:50;not null" json:"action"`

    // Change details (JSON)
    Changes datatypes.JSON `gorm:"type:json" json:"changes"`

    IPAddress string `gorm:"size:45" json:"ip_address"`
    UserAgent string `gorm:"type:text" json:"user_agent"`

    // Relationships
    Company Company `gorm:"foreignKey:CompanyID" json:"-"`
    User    *User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (AuditLog) TableName() string {
    return "audit_logs"
}

// ============================================
// REFRESH TOKEN MODEL
// TABLE: refresh_tokens
// PURPOSE: JWT refresh token storage
// ============================================

type RefreshToken struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time `json:"created_at"`

    UserID    uint   `gorm:"index;not null" json:"user_id"`
    TokenHash string `gorm:"size:64;not null;uniqueIndex" json:"-"`
    FamilyID  string `gorm:"size:36;not null;index" json:"family_id"`

    ExpiresAt  time.Time  `json:"expires_at"`
    RevokedAt  *time.Time `json:"revoked_at"`
    DeviceInfo string     `gorm:"type:text" json:"device_info"`

    // Relationships
    User User `gorm:"foreignKey:UserID" json:"-"`
}

func (RefreshToken) TableName() string {
    return "refresh_tokens"
}

// IsValid checks if token is usable
func (rt *RefreshToken) IsValid() bool {
    return rt.RevokedAt == nil && time.Now().Before(rt.ExpiresAt)
}

// ============================================
// NOTIFICATION MODEL
// TABLE: notifications
// PURPOSE: In-app notifications
// ============================================

type Notification struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time `json:"created_at"`

    CompanyID uint   `gorm:"index;not null" json:"company_id"`
    UserID    uint   `gorm:"index;not null" json:"user_id"`
    Type      string `gorm:"size:50;not null" json:"type"`

    Title string `gorm:"size:255;not null" json:"title"`
    Body  string `gorm:"type:text" json:"body"`

    EntityType *string `gorm:"size:50" json:"entity_type"`
    EntityID   *uint   `json:"entity_id"`

    ReadAt      *time.Time `json:"read_at"`
    EmailSentAt *time.Time `json:"email_sent_at"`

    // Relationships
    Company Company `gorm:"foreignKey:CompanyID" json:"-"`
    User    User    `gorm:"foreignKey:UserID" json:"-"`
}

func (Notification) TableName() string {
    return "notifications"
}
```

---

## Migration Strategy

### GORM AutoMigrate (Development)

```go
// ============================================
// FILE: internal/database/migrations.go
// PURPOSE: Database schema migrations
// USAGE: Run on application startup (dev) or via CLI (prod)
// ============================================

package database

import (
    "log"

    "gorm.io/gorm"
    "yourproject/internal/models"
)

// Migrate runs database migrations
// ENVIRONMENT: Development - AutoMigrate
// PRODUCTION: Use versioned migration files
func Migrate(db *gorm.DB) error {
    log.Println("Running database migrations...")

    // AutoMigrate creates/updates tables based on models
    // WARNING: AutoMigrate only adds columns, doesn't remove them
    // WARNING: AutoMigrate doesn't update column types
    err := db.AutoMigrate(
        &models.Company{},
        &models.Role{},
        &models.Department{},
        &models.User{},
        &models.FormTemplate{},
        &models.Workflow{},
        &models.Request{},
        &models.Approval{},
        &models.AuditLog{},
        &models.RefreshToken{},
        &models.Notification{},
    )

    if err != nil {
        return err
    }

    // Create additional indexes not handled by GORM tags
    if err := createCustomIndexes(db); err != nil {
        return err
    }

    log.Println("Migrations completed successfully")
    return nil
}

func createCustomIndexes(db *gorm.DB) error {
    // Composite indexes for common queries
    indexes := []string{
        // User login query
        `CREATE INDEX IF NOT EXISTS idx_users_company_email ON users(company_id, email)`,

        // Requests by company and status
        `CREATE INDEX IF NOT EXISTS idx_requests_company_status ON requests(company_id, status)`,

        // Approvals by approver and status
        `CREATE INDEX IF NOT EXISTS idx_approvals_approver_status ON approvals(approver_id, status)`,

        // Audit log entity history
        `CREATE INDEX IF NOT EXISTS idx_audit_logs_entity_time ON audit_logs(entity_type, entity_id, created_at)`,
    }

    for _, idx := range indexes {
        if err := db.Exec(idx).Error; err != nil {
            log.Printf("Warning: index creation failed: %v", err)
            // Don't fail on index errors (might already exist)
        }
    }

    return nil
}
```

---

## Seed Data

```go
// ============================================
// FILE: internal/database/seeds.go
// PURPOSE: Seed development/test data
// USAGE: Run via CLI command or on first startup
// WARNING: Never run in production!
// ============================================

package database

import (
    "log"
    "time"

    "golang.org/x/crypto/bcrypt"
    "gorm.io/datatypes"
    "gorm.io/gorm"
    "yourproject/internal/models"
)

// Seed populates database with initial data
// ENVIRONMENT: Development and testing only
// IDEMPOTENT: Safe to run multiple times
func Seed(db *gorm.DB) error {
    log.Println("Seeding database...")

    // Check if already seeded
    var count int64
    db.Model(&models.Company{}).Count(&count)
    if count > 0 {
        log.Println("Database already seeded, skipping...")
        return nil
    }

    // Start transaction
    return db.Transaction(func(tx *gorm.DB) error {
        // 1. Create demo company
        company := &models.Company{
            Name:     "Acme Corporation",
            Slug:     "acme",
            Plan:     "professional",
            Settings: datatypes.JSON([]byte(`{"timezone": "UTC", "date_format": "YYYY-MM-DD"}`)),
        }
        if err := tx.Create(company).Error; err != nil {
            return err
        }
        log.Printf("Created company: %s (ID: %d)", company.Name, company.ID)

        // 2. Create roles
        roles := []models.Role{
            {
                CompanyID:    company.ID,
                Name:         "Super Admin",
                Description:  "Full system access",
                Permissions:  datatypes.JSON([]byte(`["*"]`)),
                IsSystemRole: true,
            },
            {
                CompanyID:   company.ID,
                Name:        "HR Manager",
                Description: "Human resources management",
                Permissions: datatypes.JSON([]byte(`[
                    "users:read", "users:create", "users:update",
                    "requests:read", "requests:approve",
                    "workflows:read",
                    "reports:read"
                ]`)),
            },
            {
                CompanyID:   company.ID,
                Name:        "Department Manager",
                Description: "Manage team requests",
                Permissions: datatypes.JSON([]byte(`[
                    "users:read",
                    "requests:read", "requests:approve",
                    "workflows:read"
                ]`)),
            },
            {
                CompanyID:   company.ID,
                Name:        "Employee",
                Description: "Standard employee access",
                Permissions: datatypes.JSON([]byte(`[
                    "requests:read", "requests:create",
                    "workflows:read"
                ]`)),
            },
        }

        for i := range roles {
            if err := tx.Create(&roles[i]).Error; err != nil {
                return err
            }
            log.Printf("Created role: %s (ID: %d)", roles[i].Name, roles[i].ID)
        }

        // 3. Create departments
        departments := []models.Department{
            {CompanyID: company.ID, Name: "Engineering", Code: "ENG"},
            {CompanyID: company.ID, Name: "Human Resources", Code: "HR"},
            {CompanyID: company.ID, Name: "Finance", Code: "FIN"},
            {CompanyID: company.ID, Name: "Marketing", Code: "MKT"},
        }

        for i := range departments {
            if err := tx.Create(&departments[i]).Error; err != nil {
                return err
            }
            log.Printf("Created department: %s (ID: %d)", departments[i].Name, departments[i].ID)
        }

        // 4. Create users
        password, _ := bcrypt.GenerateFromPassword([]byte("password123"), 12)

        users := []models.User{
            {
                CompanyID:    company.ID,
                RoleID:       roles[0].ID, // Super Admin
                Email:        "admin@acme.com",
                PasswordHash: string(password),
                Name:         "System Administrator",
                Status:       "active",
            },
            {
                CompanyID:    company.ID,
                RoleID:       roles[1].ID, // HR Manager
                DepartmentID: &departments[1].ID,
                Email:        "hr@acme.com",
                PasswordHash: string(password),
                Name:         "Jane HR Manager",
                JobTitle:     "HR Director",
                Status:       "active",
            },
            {
                CompanyID:    company.ID,
                RoleID:       roles[2].ID, // Department Manager
                DepartmentID: &departments[0].ID,
                Email:        "manager@acme.com",
                PasswordHash: string(password),
                Name:         "Bob Engineering Manager",
                JobTitle:     "Engineering Manager",
                Status:       "active",
            },
            {
                CompanyID:    company.ID,
                RoleID:       roles[3].ID, // Employee
                DepartmentID: &departments[0].ID,
                Email:        "employee@acme.com",
                PasswordHash: string(password),
                Name:         "Alice Developer",
                JobTitle:     "Software Engineer",
                Status:       "active",
            },
        }

        for i := range users {
            if err := tx.Create(&users[i]).Error; err != nil {
                return err
            }
            log.Printf("Created user: %s (ID: %d)", users[i].Email, users[i].ID)
        }

        // Update department managers
        tx.Model(&departments[0]).Update("manager_id", users[2].ID) // Engineering -> Bob
        tx.Model(&departments[1]).Update("manager_id", users[1].ID) // HR -> Jane

        // Set manager relationships
        tx.Model(&users[3]).Update("manager_id", users[2].ID) // Alice -> Bob

        // 5. Create form template
        formTemplate := &models.FormTemplate{
            CompanyID:   company.ID,
            Name:        "Leave Request Form",
            Description: "Standard leave/vacation request form",
            Fields: datatypes.JSON([]byte(`[
                {
                    "id": "leave_type",
                    "type": "select",
                    "label": "Leave Type",
                    "required": true,
                    "options": [
                        {"value": "annual", "label": "Annual Leave"},
                        {"value": "sick", "label": "Sick Leave"},
                        {"value": "personal", "label": "Personal Leave"}
                    ],
                    "order": 1
                },
                {
                    "id": "start_date",
                    "type": "date",
                    "label": "Start Date",
                    "required": true,
                    "order": 2
                },
                {
                    "id": "end_date",
                    "type": "date",
                    "label": "End Date",
                    "required": true,
                    "order": 3
                },
                {
                    "id": "reason",
                    "type": "textarea",
                    "label": "Reason",
                    "required": false,
                    "order": 4
                }
            ]`)),
            IsActive: true,
        }
        if err := tx.Create(formTemplate).Error; err != nil {
            return err
        }
        log.Printf("Created form template: %s (ID: %d)", formTemplate.Name, formTemplate.ID)

        // 6. Create workflow
        workflow := &models.Workflow{
            CompanyID:      company.ID,
            FormTemplateID: formTemplate.ID,
            Name:           "Leave Approval Workflow",
            Description:    "Standard leave request approval process",
            Category:       "leave",
            Definition: datatypes.JSON([]byte(`{
                "version": "1.0",
                "steps": [
                    {
                        "step_number": 1,
                        "name": "Manager Approval",
                        "approver_type": "requester_manager",
                        "approver_config": {},
                        "required": true,
                        "conditions": []
                    },
                    {
                        "step_number": 2,
                        "name": "HR Approval",
                        "approver_type": "role",
                        "approver_config": {"role_id": ` + fmt.Sprintf("%d", roles[1].ID) + `},
                        "required": true,
                        "conditions": []
                    }
                ],
                "settings": {
                    "require_all_approvals": true,
                    "allow_requester_approval": false
                }
            }`)),
            IsActive: true,
        }
        if err := tx.Create(workflow).Error; err != nil {
            return err
        }
        log.Printf("Created workflow: %s (ID: %d)", workflow.Name, workflow.ID)

        log.Println("Seeding completed successfully")
        return nil
    })
}
```

---

## Common Mid-Level Mistakes

### Mistake 1: Forgetting company_id on New Tables

```go
// ============================================
// WRONG: New table without tenant isolation
// ============================================
type Comment struct {
    ID        uint
    RequestID uint
    UserID    uint
    Content   string
}

// ============================================
// CORRECT: Always include company_id
// ============================================
type Comment struct {
    ID        uint
    CompanyID uint `gorm:"index;not null"` // CRITICAL!
    RequestID uint `gorm:"index;not null"`
    UserID    uint `gorm:"index;not null"`
    Content   string
}
```

### Mistake 2: N+1 Queries with Relationships

```go
// ============================================
// WRONG: Lazy loading causes N+1
// ============================================
func GetRequestsWithApprovers() []Request {
    var requests []Request
    db.Find(&requests)

    for _, r := range requests {
        // This executes a query per request!
        db.Find(&r.Approvals, "request_id = ?", r.ID)
    }
    return requests
}

// ============================================
// CORRECT: Eager load with Preload
// ============================================
func GetRequestsWithApprovers() []Request {
    var requests []Request
    db.Preload("Approvals").        // Loads all approvals in 1 query
       Preload("Approvals.Approver"). // Loads approvers
       Preload("Requester").          // Loads requesters
       Find(&requests)
    return requests
}
```

### Mistake 3: Not Using Transactions

```go
// ============================================
// WRONG: Multiple writes without transaction
// ============================================
func CreateRequestWithApprovals(request *Request, approvals []Approval) error {
    if err := db.Create(request).Error; err != nil {
        return err
    }
    // If this fails, request exists without approvals!
    for _, a := range approvals {
        db.Create(&a)
    }
    return nil
}

// ============================================
// CORRECT: Use transaction for atomic operation
// ============================================
func CreateRequestWithApprovals(request *Request, approvals []Approval) error {
    return db.Transaction(func(tx *gorm.DB) error {
        if err := tx.Create(request).Error; err != nil {
            return err // Rolls back
        }
        for i := range approvals {
            approvals[i].RequestID = request.ID
            if err := tx.Create(&approvals[i]).Error; err != nil {
                return err // Rolls back everything
            }
        }
        return nil // Commits
    })
}
```

---

## Performance Considerations

### Query Optimization Checklist

```
FOR EVERY QUERY, CHECK:
[ ] Uses company_id filter (multi-tenancy)
[ ] Has appropriate index
[ ] Avoids N+1 (use Preload)
[ ] Selects only needed columns
[ ] Uses pagination for lists
[ ] Uses transactions for multi-write operations
```

### SQLite-Specific Optimizations

```go
// ============================================
// SQLite Performance Configuration
// ============================================

func ConfigureSQLite(db *gorm.DB) error {
    sqlDB, err := db.DB()
    if err != nil {
        return err
    }

    // Enable WAL mode for better concurrency
    db.Exec("PRAGMA journal_mode=WAL")

    // Enable foreign keys
    db.Exec("PRAGMA foreign_keys=ON")

    // Increase cache size (negative = KiB)
    db.Exec("PRAGMA cache_size=-64000") // 64MB

    // Synchronous mode (NORMAL is good balance)
    db.Exec("PRAGMA synchronous=NORMAL")

    // Connection pool settings
    sqlDB.SetMaxOpenConns(1) // SQLite only supports 1 writer
    sqlDB.SetMaxIdleConns(1)

    return nil
}
```

---

## Next Steps

With the database schema designed, proceed to:

**[03-PROJECT-SETUP-BACKEND.md](./03-PROJECT-SETUP-BACKEND.md)** - Setting up the Go backend project

This will cover:
1. Go project initialization
2. Directory structure setup
3. Dependency management
4. Configuration system
5. Database connection
6. Basic server setup
