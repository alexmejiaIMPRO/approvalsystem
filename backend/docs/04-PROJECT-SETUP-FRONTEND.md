# 04 - Project Setup: Frontend (Next.js 14+)

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Prerequisites](#prerequisites)
3. [Project Initialization](#project-initialization)
4. [Directory Structure](#directory-structure)
5. [TypeScript Configuration](#typescript-configuration)
6. [Tailwind CSS Setup](#tailwind-css-setup)
7. [shadcn/ui Installation](#shadcnui-installation)
8. [API Client Configuration](#api-client-configuration)
9. [Type Definitions](#type-definitions)
10. [Authentication Context](#authentication-context)
11. [Layout System](#layout-system)
12. [Common Mid-Level Mistakes](#common-mid-level-mistakes)
13. [Running the Development Server](#running-the-development-server)

---

## Why This Matters (Senior Perspective)

### Frontend Architecture Decisions

The frontend architecture affects user experience, developer productivity, and long-term maintainability:

```
GOOD FRONTEND ARCHITECTURE:
├── Type safety throughout (TypeScript)
├── Consistent UI patterns (component library)
├── Centralized state management (auth context)
├── Reusable API client (error handling, auth)
├── Clear routing structure (file-based)
└── Proper error boundaries (graceful failures)

BAD FRONTEND ARCHITECTURE:
├── Any types everywhere (runtime errors)
├── Inconsistent styling (messy UI)
├── Authentication checks scattered
├── Fetch calls everywhere (no error handling)
├── Deep folder nesting (hard to navigate)
└── No loading/error states (poor UX)
```

### Next.js 14 App Router Benefits

```
APP ROUTER ADVANTAGES:
├── Server Components by default (less JS shipped)
├── Layouts for shared UI (DRY principle)
├── Loading and error states (automatic)
├── Parallel routes (complex layouts)
├── Route groups (organizational)
└── Streaming (progressive rendering)
```

---

## Prerequisites

### Required Software

```bash
# Check Node.js version (requires 18.17+)
node --version
# Expected: v18.17.0 or higher

# Check npm version
npm --version
# Expected: 9.x or higher

# Alternative: Use pnpm for faster installs
# npm install -g pnpm
# pnpm --version
```

---

## Project Initialization

### Step 1: Create Next.js Project

```bash
# Navigate to project root
cd ~/projects/approval-system

# Create Next.js app with all recommended options
npx create-next-app@latest frontend --typescript --tailwind --eslint --app --src-dir --import-alias "@/*"

# Navigate to frontend directory
cd frontend
```

### Interactive Prompts (if any)

```
✔ Would you like to use TypeScript? Yes
✔ Would you like to use ESLint? Yes
✔ Would you like to use Tailwind CSS? Yes
✔ Would you like to use `src/` directory? Yes
✔ Would you like to use App Router? Yes
✔ Would you like to customize the default import alias? Yes → @/*
```

### Step 2: Install Additional Dependencies

```bash
# ============================================
# UI COMPONENTS
# ============================================

# shadcn/ui CLI (we'll use this to add components)
npx shadcn-ui@latest init

# When prompted:
# - TypeScript: yes
# - Style: Default
# - Base color: Slate (or your preference)
# - Global CSS: src/app/globals.css
# - CSS variables: yes
# - tailwind.config.js: tailwind.config.ts
# - Components alias: @/components
# - Utils alias: @/lib/utils
# - RSC: yes

# ============================================
# STATE MANAGEMENT & DATA FETCHING
# ============================================

# TanStack Query for data fetching
npm install @tanstack/react-query

# Zustand for lightweight global state (optional)
npm install zustand

# ============================================
# FORM HANDLING
# ============================================

# React Hook Form for form management
npm install react-hook-form

# Zod for schema validation
npm install zod

# Hook form resolver for zod
npm install @hookform/resolvers

# ============================================
# UTILITIES
# ============================================

# Date formatting
npm install date-fns

# Class name utilities (installed by shadcn)
# clsx and tailwind-merge already installed

# ============================================
# ICONS
# ============================================

# Lucide icons (recommended by shadcn)
npm install lucide-react

# ============================================
# DEVELOPMENT TOOLS
# ============================================

# TypeScript types for node
npm install -D @types/node
```

### Step 3: Add shadcn/ui Components

```bash
# Add essential components we'll use
npx shadcn-ui@latest add button
npx shadcn-ui@latest add input
npx shadcn-ui@latest add label
npx shadcn-ui@latest add card
npx shadcn-ui@latest add dialog
npx shadcn-ui@latest add dropdown-menu
npx shadcn-ui@latest add form
npx shadcn-ui@latest add select
npx shadcn-ui@latest add table
npx shadcn-ui@latest add toast
npx shadcn-ui@latest add tabs
npx shadcn-ui@latest add badge
npx shadcn-ui@latest add avatar
npx shadcn-ui@latest add separator
npx shadcn-ui@latest add skeleton
npx shadcn-ui@latest add alert
npx shadcn-ui@latest add textarea
npx shadcn-ui@latest add checkbox
npx shadcn-ui@latest add switch
npx shadcn-ui@latest add calendar
npx shadcn-ui@latest add popover
npx shadcn-ui@latest add command
npx shadcn-ui@latest add sheet
```

---

## Directory Structure

### Final Directory Structure

```
frontend/
├── src/
│   ├── app/
│   │   ├── (auth)/                    # Auth route group (no layout)
│   │   │   ├── login/
│   │   │   │   └── page.tsx
│   │   │   ├── register/
│   │   │   │   └── page.tsx
│   │   │   └── layout.tsx             # Minimal auth layout
│   │   ├── (dashboard)/               # Dashboard route group
│   │   │   ├── layout.tsx             # Dashboard layout with sidebar
│   │   │   ├── page.tsx               # Dashboard home
│   │   │   ├── requests/
│   │   │   │   ├── page.tsx           # My requests list
│   │   │   │   ├── new/
│   │   │   │   │   └── page.tsx       # New request
│   │   │   │   └── [id]/
│   │   │   │       └── page.tsx       # Request details
│   │   │   ├── approvals/
│   │   │   │   ├── page.tsx           # Pending approvals
│   │   │   │   └── [id]/
│   │   │   │       └── page.tsx       # Approval action
│   │   │   └── admin/
│   │   │       ├── users/
│   │   │       │   └── page.tsx
│   │   │       ├── roles/
│   │   │       │   └── page.tsx
│   │   │       ├── workflows/
│   │   │       │   ├── page.tsx
│   │   │       │   └── [id]/
│   │   │       │       └── page.tsx
│   │   │       └── forms/
│   │   │           ├── page.tsx
│   │   │           └── [id]/
│   │   │               └── page.tsx
│   │   ├── globals.css                # Global styles
│   │   ├── layout.tsx                 # Root layout
│   │   └── loading.tsx                # Global loading state
│   ├── components/
│   │   ├── ui/                        # shadcn/ui components
│   │   ├── forms/                     # Form-related components
│   │   │   ├── dynamic-form.tsx
│   │   │   └── form-builder.tsx
│   │   ├── layout/                    # Layout components
│   │   │   ├── header.tsx
│   │   │   ├── sidebar.tsx
│   │   │   └── footer.tsx
│   │   └── shared/                    # Shared components
│   │       ├── data-table.tsx
│   │       ├── loading-spinner.tsx
│   │       └── error-message.tsx
│   ├── lib/
│   │   ├── api.ts                     # API client
│   │   ├── utils.ts                   # Utility functions
│   │   └── validations.ts             # Zod schemas
│   ├── hooks/
│   │   ├── use-auth.ts                # Authentication hook
│   │   ├── use-requests.ts            # Requests data hook
│   │   └── use-toast.ts               # Toast notifications
│   ├── types/
│   │   ├── api.ts                     # API types
│   │   └── models.ts                  # Domain model types
│   ├── context/
│   │   ├── auth-context.tsx           # Auth provider
│   │   └── query-provider.tsx         # React Query provider
│   └── config/
│       └── site.ts                    # Site configuration
├── public/
│   └── ...                            # Static assets
├── .env.local                         # Local environment
├── .env.example                       # Environment template
├── next.config.js
├── tailwind.config.ts
├── tsconfig.json
└── package.json
```

### Create Directory Structure

```bash
# Create all directories
mkdir -p src/app/\(auth\)/login
mkdir -p src/app/\(auth\)/register
mkdir -p src/app/\(dashboard\)/requests/new
mkdir -p src/app/\(dashboard\)/requests/\[id\]
mkdir -p src/app/\(dashboard\)/approvals/\[id\]
mkdir -p src/app/\(dashboard\)/admin/users
mkdir -p src/app/\(dashboard\)/admin/roles
mkdir -p src/app/\(dashboard\)/admin/workflows/\[id\]
mkdir -p src/app/\(dashboard\)/admin/forms/\[id\]
mkdir -p src/components/forms
mkdir -p src/components/layout
mkdir -p src/components/shared
mkdir -p src/hooks
mkdir -p src/types
mkdir -p src/context
mkdir -p src/config
```

---

## TypeScript Configuration

### tsconfig.json

```json
// ============================================
// FILE: tsconfig.json
// PURPOSE: TypeScript compiler configuration
// ============================================
{
  "compilerOptions": {
    // Target modern JavaScript
    "target": "ES2017",
    "lib": ["dom", "dom.iterable", "esnext"],

    // Module system
    "module": "esnext",
    "moduleResolution": "bundler",

    // Strict type checking (IMPORTANT!)
    "strict": true,
    "noEmit": true,

    // JSX for React
    "jsx": "preserve",

    // Allow default imports
    "esModuleInterop": true,
    "allowSyntheticDefaultImports": true,

    // Skip lib check for faster builds
    "skipLibCheck": true,

    // Resolve JSON modules
    "resolveJsonModule": true,
    "isolatedModules": true,

    // Incremental compilation
    "incremental": true,

    // Path aliases
    "baseUrl": ".",
    "paths": {
      "@/*": ["./src/*"]
    },

    // Next.js plugin
    "plugins": [
      {
        "name": "next"
      }
    ]
  },
  "include": [
    "next-env.d.ts",
    "**/*.ts",
    "**/*.tsx",
    ".next/types/**/*.ts"
  ],
  "exclude": ["node_modules"]
}
```

---

## Tailwind CSS Setup

### tailwind.config.ts

```typescript
// ============================================
// FILE: tailwind.config.ts
// PURPOSE: Tailwind CSS configuration with shadcn/ui
// ============================================

import type { Config } from "tailwindcss"

const config = {
  // Enable dark mode via class
  darkMode: ["class"],

  // Content paths
  content: [
    './pages/**/*.{ts,tsx}',
    './components/**/*.{ts,tsx}',
    './app/**/*.{ts,tsx}',
    './src/**/*.{ts,tsx}',
  ],

  // Prefix for utility classes (optional)
  prefix: "",

  theme: {
    // Container settings
    container: {
      center: true,
      padding: "2rem",
      screens: {
        "2xl": "1400px",
      },
    },

    extend: {
      // Custom colors using CSS variables (shadcn pattern)
      colors: {
        border: "hsl(var(--border))",
        input: "hsl(var(--input))",
        ring: "hsl(var(--ring))",
        background: "hsl(var(--background))",
        foreground: "hsl(var(--foreground))",
        primary: {
          DEFAULT: "hsl(var(--primary))",
          foreground: "hsl(var(--primary-foreground))",
        },
        secondary: {
          DEFAULT: "hsl(var(--secondary))",
          foreground: "hsl(var(--secondary-foreground))",
        },
        destructive: {
          DEFAULT: "hsl(var(--destructive))",
          foreground: "hsl(var(--destructive-foreground))",
        },
        muted: {
          DEFAULT: "hsl(var(--muted))",
          foreground: "hsl(var(--muted-foreground))",
        },
        accent: {
          DEFAULT: "hsl(var(--accent))",
          foreground: "hsl(var(--accent-foreground))",
        },
        popover: {
          DEFAULT: "hsl(var(--popover))",
          foreground: "hsl(var(--popover-foreground))",
        },
        card: {
          DEFAULT: "hsl(var(--card))",
          foreground: "hsl(var(--card-foreground))",
        },
      },

      // Border radius using CSS variables
      borderRadius: {
        lg: "var(--radius)",
        md: "calc(var(--radius) - 2px)",
        sm: "calc(var(--radius) - 4px)",
      },

      // Custom animations for shadcn components
      keyframes: {
        "accordion-down": {
          from: { height: "0" },
          to: { height: "var(--radix-accordion-content-height)" },
        },
        "accordion-up": {
          from: { height: "var(--radix-accordion-content-height)" },
          to: { height: "0" },
        },
      },
      animation: {
        "accordion-down": "accordion-down 0.2s ease-out",
        "accordion-up": "accordion-up 0.2s ease-out",
      },
    },
  },

  plugins: [require("tailwindcss-animate")],
} satisfies Config

export default config
```

---

## API Client Configuration

### Environment Variables

```bash
# ============================================
# FILE: .env.example
# PURPOSE: Environment variable template
# ============================================

# API Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1

# App Configuration
NEXT_PUBLIC_APP_NAME=Approval System
NEXT_PUBLIC_APP_URL=http://localhost:3000
```

### API Client

```typescript
// ============================================
// FILE: src/lib/api.ts
// PURPOSE: Centralized API client with authentication
// FEATURES: Token management, error handling, type safety
// ============================================

// ============================================
// SECTION: Types
// ============================================

// API error response type
// MATCHES: Backend error response format
interface ApiError {
  error: string
  code: string
  details?: Record<string, string>
}

// Generic API response wrapper
interface ApiResponse<T> {
  data: T
  message?: string
}

// Pagination metadata
interface Pagination {
  page: number
  per_page: number
  total: number
  total_pages: number
}

// Paginated response
interface PaginatedResponse<T> {
  data: T[]
  pagination: Pagination
}

// ============================================
// SECTION: Configuration
// ============================================

// API base URL from environment
// FALLBACK: localhost for development
const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1'

// ============================================
// SECTION: Token Management
// ============================================

// Token storage keys
const ACCESS_TOKEN_KEY = 'access_token'
const REFRESH_TOKEN_KEY = 'refresh_token'

// Get stored access token
// STORAGE: localStorage (client-side only)
export function getAccessToken(): string | null {
  if (typeof window === 'undefined') return null
  return localStorage.getItem(ACCESS_TOKEN_KEY)
}

// Get stored refresh token
export function getRefreshToken(): string | null {
  if (typeof window === 'undefined') return null
  return localStorage.getItem(REFRESH_TOKEN_KEY)
}

// Store tokens after login
// CALLED: After successful login or token refresh
export function setTokens(accessToken: string, refreshToken: string): void {
  if (typeof window === 'undefined') return
  localStorage.setItem(ACCESS_TOKEN_KEY, accessToken)
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken)
}

// Clear tokens on logout
// CALLED: On logout or when refresh fails
export function clearTokens(): void {
  if (typeof window === 'undefined') return
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  localStorage.removeItem(REFRESH_TOKEN_KEY)
}

// ============================================
// SECTION: Error Classes
// ============================================

// Custom error class for API errors
// PURPOSE: Distinguish API errors from network errors
export class ApiException extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public details?: Record<string, string>
  ) {
    super(message)
    this.name = 'ApiException'
  }
}

// ============================================
// SECTION: Core Fetch Function
// ============================================

// Generic fetch wrapper with authentication
// FEATURES:
// - Automatic token injection
// - Token refresh on 401
// - Consistent error handling
// - Type-safe responses
async function fetchApi<T>(
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  // Build full URL
  const url = `${API_BASE_URL}${endpoint}`

  // Get access token
  const accessToken = getAccessToken()

  // Build headers
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...options.headers,
  }

  // Add authorization header if token exists
  if (accessToken) {
    headers['Authorization'] = `Bearer ${accessToken}`
  }

  // Make request
  let response = await fetch(url, {
    ...options,
    headers,
  })

  // Handle 401 - try to refresh token
  if (response.status === 401 && accessToken) {
    const refreshed = await tryRefreshToken()
    if (refreshed) {
      // Retry request with new token
      headers['Authorization'] = `Bearer ${getAccessToken()}`
      response = await fetch(url, {
        ...options,
        headers,
      })
    } else {
      // Refresh failed - clear tokens and redirect to login
      clearTokens()
      if (typeof window !== 'undefined') {
        window.location.href = '/login'
      }
      throw new ApiException(401, 'UNAUTHORIZED', 'Session expired')
    }
  }

  // Parse response
  const data = await response.json()

  // Handle error responses
  if (!response.ok) {
    const errorData = data as ApiError
    throw new ApiException(
      response.status,
      errorData.code || 'UNKNOWN_ERROR',
      errorData.error || 'An error occurred',
      errorData.details
    )
  }

  return data as T
}

// Attempt to refresh the access token
// RETURNS: true if refresh succeeded
async function tryRefreshToken(): Promise<boolean> {
  const refreshToken = getRefreshToken()
  if (!refreshToken) return false

  try {
    const response = await fetch(`${API_BASE_URL}/auth/refresh`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ refresh_token: refreshToken }),
    })

    if (!response.ok) return false

    const data = await response.json()
    setTokens(data.data.access_token, data.data.refresh_token)
    return true
  } catch {
    return false
  }
}

// ============================================
// SECTION: HTTP Method Helpers
// ============================================

// GET request
// USAGE: const users = await api.get<User[]>('/users')
export async function get<T>(endpoint: string): Promise<T> {
  return fetchApi<ApiResponse<T>>(endpoint).then(res => res.data)
}

// GET with pagination
// USAGE: const result = await api.getList<User>('/users', { page: 1 })
export async function getList<T>(
  endpoint: string,
  params?: Record<string, string | number>
): Promise<PaginatedResponse<T>> {
  const searchParams = new URLSearchParams()
  if (params) {
    Object.entries(params).forEach(([key, value]) => {
      searchParams.append(key, String(value))
    })
  }
  const queryString = searchParams.toString()
  const url = queryString ? `${endpoint}?${queryString}` : endpoint
  return fetchApi<PaginatedResponse<T>>(url)
}

// POST request
// USAGE: const user = await api.post<User>('/users', userData)
export async function post<T>(endpoint: string, body: unknown): Promise<T> {
  return fetchApi<ApiResponse<T>>(endpoint, {
    method: 'POST',
    body: JSON.stringify(body),
  }).then(res => res.data)
}

// PUT request
// USAGE: await api.put<User>('/users/1', userData)
export async function put<T>(endpoint: string, body: unknown): Promise<T> {
  return fetchApi<ApiResponse<T>>(endpoint, {
    method: 'PUT',
    body: JSON.stringify(body),
  }).then(res => res.data)
}

// PATCH request
// USAGE: await api.patch<User>('/users/1', { name: 'New Name' })
export async function patch<T>(endpoint: string, body: unknown): Promise<T> {
  return fetchApi<ApiResponse<T>>(endpoint, {
    method: 'PATCH',
    body: JSON.stringify(body),
  }).then(res => res.data)
}

// DELETE request
// USAGE: await api.delete('/users/1')
export async function del(endpoint: string): Promise<void> {
  await fetchApi(endpoint, { method: 'DELETE' })
}

// ============================================
// SECTION: Auth-Specific Functions
// ============================================

// Login response type
interface LoginResponse {
  user: {
    id: number
    email: string
    name: string
    role: {
      id: number
      name: string
      permissions: string[]
    }
  }
  access_token: string
  refresh_token: string
}

// Login function
// STORES: Tokens in localStorage
// RETURNS: User data
export async function login(email: string, password: string): Promise<LoginResponse['user']> {
  const response = await fetchApi<ApiResponse<LoginResponse>>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  })

  // Store tokens
  setTokens(response.data.access_token, response.data.refresh_token)

  return response.data.user
}

// Logout function
// CLEARS: Tokens from localStorage
// CALLS: Backend to invalidate refresh token
export async function logout(): Promise<void> {
  try {
    await fetchApi('/auth/logout', { method: 'POST' })
  } finally {
    clearTokens()
  }
}

// Get current user
// USAGE: Check if user is still authenticated
export async function getCurrentUser(): Promise<LoginResponse['user']> {
  return get<LoginResponse['user']>('/auth/me')
}

// ============================================
// SECTION: Export API Object
// PURPOSE: Convenient namespace for imports
// USAGE: import { api } from '@/lib/api'
// ============================================

export const api = {
  get,
  getList,
  post,
  put,
  patch,
  delete: del,
  login,
  logout,
  getCurrentUser,
  getAccessToken,
  clearTokens,
}
```

---

## Type Definitions

### API Types

```typescript
// ============================================
// FILE: src/types/api.ts
// PURPOSE: API response types
// SYNC: Must match backend response structures
// ============================================

// ============================================
// SECTION: Common Types
// ============================================

// Pagination metadata from API
export interface Pagination {
  page: number
  per_page: number
  total: number
  total_pages: number
}

// Generic paginated response
export interface PaginatedResponse<T> {
  data: T[]
  pagination: Pagination
}

// ============================================
// SECTION: Auth Types
// ============================================

export interface LoginRequest {
  email: string
  password: string
}

export interface RegisterRequest {
  company_name: string
  company_slug: string
  admin_email: string
  admin_password: string
  admin_name: string
}

export interface AuthResponse {
  user: User
  access_token: string
  refresh_token: string
}

// ============================================
// SECTION: Query Params
// ============================================

export interface ListParams {
  page?: number
  per_page?: number
  search?: string
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export interface RequestListParams extends ListParams {
  status?: string
  workflow_id?: number
}

export interface ApprovalListParams extends ListParams {
  status?: 'pending' | 'approved' | 'rejected'
}
```

### Domain Model Types

```typescript
// ============================================
// FILE: src/types/models.ts
// PURPOSE: Domain model types matching backend entities
// SYNC: Must match Go struct JSON tags exactly
// ============================================

// ============================================
// SECTION: Base Types
// ============================================

// Base fields present on all entities
export interface BaseModel {
  id: number
  created_at: string  // ISO 8601 date string
  updated_at: string
}

// ============================================
// SECTION: Company
// ============================================

export interface Company extends BaseModel {
  name: string
  slug: string
  settings: CompanySettings
  plan: 'trial' | 'basic' | 'professional' | 'enterprise'
}

export interface CompanySettings {
  timezone?: string
  date_format?: string
  notification_email?: string
}

// ============================================
// SECTION: Role
// ============================================

export interface Role extends BaseModel {
  company_id: number
  name: string
  description: string
  permissions: string[]  // e.g., ["users:read", "users:create"]
  is_system_role: boolean
}

// Permission string type for type safety
export type Permission =
  | 'users:read' | 'users:create' | 'users:update' | 'users:delete'
  | 'roles:read' | 'roles:create' | 'roles:update' | 'roles:delete'
  | 'workflows:read' | 'workflows:create' | 'workflows:update' | 'workflows:delete'
  | 'forms:read' | 'forms:create' | 'forms:update' | 'forms:delete'
  | 'requests:read' | 'requests:create' | 'requests:approve'
  | 'reports:read'
  | '*'  // Super admin wildcard

// ============================================
// SECTION: Department
// ============================================

export interface Department extends BaseModel {
  company_id: number
  name: string
  code?: string
  manager_id?: number
  parent_id?: number
  manager?: User
  parent?: Department
  children?: Department[]
}

// ============================================
// SECTION: User
// ============================================

export interface User extends BaseModel {
  company_id: number
  role_id: number
  department_id?: number
  manager_id?: number
  email: string
  name: string
  phone?: string
  avatar_url?: string
  employee_id?: string
  job_title?: string
  hire_date?: string
  status: 'active' | 'inactive' | 'pending_activation'
  email_verified_at?: string
  last_login_at?: string
  // Populated relationships
  role?: Role
  department?: Department
  manager?: User
}

// User for auth context (with role permissions)
export interface AuthUser {
  id: number
  email: string
  name: string
  company_id: number
  role: {
    id: number
    name: string
    permissions: string[]
  }
}

// ============================================
// SECTION: Form Template
// ============================================

export interface FormTemplate extends BaseModel {
  company_id: number
  name: string
  description: string
  fields: FormField[]
  validation_rules: Record<string, unknown>
  layout: FormLayout
  version: number
  is_active: boolean
}

export interface FormField {
  id: string           // Unique field identifier (snake_case)
  type: FormFieldType
  label: string
  placeholder?: string
  help_text?: string
  required: boolean
  default_value?: unknown
  options?: FormFieldOption[]  // For select, radio, checkbox
  validation?: FormFieldValidation
  conditional?: FormFieldCondition
  order: number
  width: 'full' | 'half' | 'third'
}

export type FormFieldType =
  | 'text'
  | 'textarea'
  | 'number'
  | 'decimal'
  | 'date'
  | 'datetime'
  | 'select'
  | 'multiselect'
  | 'radio'
  | 'checkbox'
  | 'file'
  | 'user_select'
  | 'department_select'

export interface FormFieldOption {
  value: string
  label: string
}

export interface FormFieldValidation {
  min?: number
  max?: number
  min_length?: number
  max_length?: number
  pattern?: string
  pattern_message?: string
  min_date?: string
  max_date?: string
  allowed_file_types?: string[]
  max_file_size_mb?: number
}

export interface FormFieldCondition {
  field: string
  operator: 'eq' | 'neq' | 'in' | 'not_in' | 'gt' | 'lt'
  value: unknown
}

export interface FormLayout {
  columns?: number
  sections?: FormSection[]
}

export interface FormSection {
  title: string
  fields: string[]  // Field IDs
}

// ============================================
// SECTION: Workflow
// ============================================

export interface Workflow extends BaseModel {
  company_id: number
  form_template_id: number
  name: string
  description: string
  category?: string
  definition: WorkflowDefinition
  default_sla_hours?: number
  is_active: boolean
  version: number
  // Populated
  form_template?: FormTemplate
}

export interface WorkflowDefinition {
  version: string
  steps: WorkflowStep[]
  settings: WorkflowSettings
}

export interface WorkflowStep {
  step_number: number
  name: string
  approver_type: 'specific_user' | 'role' | 'requester_manager' | 'department_head' | 'dynamic'
  approver_config: {
    user_id?: number
    role_id?: number
    field_path?: string
    lookup_type?: string
  }
  required: boolean
  conditions: StepCondition[]
}

export interface StepCondition {
  field: string
  operator: 'eq' | 'neq' | 'gt' | 'lt' | 'gte' | 'lte' | 'in' | 'contains'
  value: unknown
}

export interface WorkflowSettings {
  require_all_approvals: boolean
  allow_requester_approval: boolean
  auto_escalate_days?: number
  escalation_target?: {
    user_id?: number
    role_id?: number
  }
}

// ============================================
// SECTION: Request
// ============================================

export interface Request extends BaseModel {
  company_id: number
  reference_number: string
  workflow_id: number
  requester_id: number
  form_data: Record<string, unknown>
  status: RequestStatus
  current_step: number
  priority: 'low' | 'normal' | 'high' | 'urgent'
  submitted_at?: string
  completed_at?: string
  cancelled_at?: string
  cancelled_by?: number
  cancellation_reason?: string
  // Populated
  workflow?: Workflow
  requester?: User
  approvals?: Approval[]
}

export type RequestStatus = 'draft' | 'pending' | 'approved' | 'rejected' | 'cancelled'

// ============================================
// SECTION: Approval
// ============================================

export interface Approval extends BaseModel {
  company_id: number
  request_id: number
  approver_id: number
  step_number: number
  step_name: string
  status: ApprovalStatus
  comments?: string
  decided_at?: string
  delegated_to?: number
  delegated_at?: string
  due_at?: string
  reminder_sent_at?: string
  reminder_count: number
  // Populated
  request?: Request
  approver?: User
  delegate?: User
}

export type ApprovalStatus = 'pending' | 'approved' | 'rejected' | 'skipped'

// ============================================
// SECTION: Audit Log
// ============================================

export interface AuditLog {
  id: number
  created_at: string
  company_id: number
  user_id?: number
  entity_type: string
  entity_id: number
  action: string
  changes?: {
    before?: Record<string, unknown>
    after?: Record<string, unknown>
  }
  ip_address?: string
  user_agent?: string
  // Populated
  user?: User
}

// ============================================
// SECTION: Notification
// ============================================

export interface Notification {
  id: number
  created_at: string
  company_id: number
  user_id: number
  type: NotificationType
  title: string
  body?: string
  entity_type?: string
  entity_id?: number
  read_at?: string
  email_sent_at?: string
}

export type NotificationType =
  | 'approval_required'
  | 'request_approved'
  | 'request_rejected'
  | 'request_cancelled'
  | 'reminder'
  | 'mention'
```

---

## Authentication Context

```typescript
// ============================================
// FILE: src/context/auth-context.tsx
// PURPOSE: Authentication state management
// FEATURES: Login, logout, permission checking
// ============================================

'use client'

import {
  createContext,
  useContext,
  useEffect,
  useState,
  ReactNode,
} from 'react'
import { useRouter } from 'next/navigation'
import { api } from '@/lib/api'
import type { AuthUser } from '@/types/models'

// ============================================
// SECTION: Context Types
// ============================================

interface AuthContextType {
  // Current user (null if not authenticated)
  user: AuthUser | null

  // Loading state (true during initial check)
  isLoading: boolean

  // Authentication status
  isAuthenticated: boolean

  // Actions
  login: (email: string, password: string) => Promise<void>
  logout: () => Promise<void>

  // Permission checking
  hasPermission: (permission: string) => boolean
  hasAnyPermission: (permissions: string[]) => boolean
  hasAllPermissions: (permissions: string[]) => boolean
}

// ============================================
// SECTION: Context Creation
// ============================================

// Create context with undefined default
// USAGE: Must be wrapped in AuthProvider
const AuthContext = createContext<AuthContextType | undefined>(undefined)

// ============================================
// SECTION: Auth Provider Component
// ============================================

interface AuthProviderProps {
  children: ReactNode
}

export function AuthProvider({ children }: AuthProviderProps) {
  // State
  const [user, setUser] = useState<AuthUser | null>(null)
  const [isLoading, setIsLoading] = useState(true)

  const router = useRouter()

  // Check authentication on mount
  // WHY: Restore session from stored token
  useEffect(() => {
    checkAuth()
  }, [])

  // Check if user is authenticated
  // CALLED: On mount and after login
  async function checkAuth() {
    try {
      // Check if we have a token
      const token = api.getAccessToken()
      if (!token) {
        setIsLoading(false)
        return
      }

      // Validate token by fetching current user
      const userData = await api.getCurrentUser()
      setUser(userData)
    } catch (error) {
      // Token invalid or expired - clear it
      api.clearTokens()
      setUser(null)
    } finally {
      setIsLoading(false)
    }
  }

  // Login function
  // STORES: Tokens and user data
  // NAVIGATES: To dashboard on success
  async function login(email: string, password: string) {
    const userData = await api.login(email, password)
    setUser(userData)
    router.push('/')
  }

  // Logout function
  // CLEARS: Tokens and user data
  // NAVIGATES: To login page
  async function logout() {
    await api.logout()
    setUser(null)
    router.push('/login')
  }

  // Check if user has a specific permission
  // USAGE: hasPermission('users:create')
  function hasPermission(permission: string): boolean {
    if (!user?.role?.permissions) return false

    // Super admin has all permissions
    if (user.role.permissions.includes('*')) return true

    // Check specific permission
    return user.role.permissions.includes(permission)
  }

  // Check if user has any of the permissions
  // USAGE: hasAnyPermission(['users:read', 'users:create'])
  function hasAnyPermission(permissions: string[]): boolean {
    return permissions.some(p => hasPermission(p))
  }

  // Check if user has all permissions
  // USAGE: hasAllPermissions(['users:read', 'users:create'])
  function hasAllPermissions(permissions: string[]): boolean {
    return permissions.every(p => hasPermission(p))
  }

  // Context value
  const value: AuthContextType = {
    user,
    isLoading,
    isAuthenticated: !!user,
    login,
    logout,
    hasPermission,
    hasAnyPermission,
    hasAllPermissions,
  }

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  )
}

// ============================================
// SECTION: Custom Hook
// ============================================

// useAuth hook for consuming auth context
// THROWS: If used outside AuthProvider
export function useAuth(): AuthContextType {
  const context = useContext(AuthContext)

  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider')
  }

  return context
}

// ============================================
// SECTION: Protected Route Wrapper
// ============================================

interface RequireAuthProps {
  children: ReactNode
  permissions?: string[]
  fallback?: ReactNode
}

// Component to protect routes
// USAGE: <RequireAuth permissions={['users:read']}><UsersPage /></RequireAuth>
export function RequireAuth({
  children,
  permissions = [],
  fallback = null,
}: RequireAuthProps) {
  const { isLoading, isAuthenticated, hasAllPermissions } = useAuth()
  const router = useRouter()

  useEffect(() => {
    if (!isLoading && !isAuthenticated) {
      router.push('/login')
    }
  }, [isLoading, isAuthenticated, router])

  // Show nothing while loading
  if (isLoading) {
    return fallback
  }

  // Not authenticated
  if (!isAuthenticated) {
    return fallback
  }

  // Check permissions
  if (permissions.length > 0 && !hasAllPermissions(permissions)) {
    return (
      <div className="flex items-center justify-center h-full">
        <div className="text-center">
          <h2 className="text-xl font-semibold">Access Denied</h2>
          <p className="text-muted-foreground">
            You don't have permission to access this page.
          </p>
        </div>
      </div>
    )
  }

  return <>{children}</>
}
```

---

## Layout System

### Root Layout

```typescript
// ============================================
// FILE: src/app/layout.tsx
// PURPOSE: Root layout for entire application
// INCLUDES: Providers, fonts, global styles
// ============================================

import type { Metadata } from 'next'
import { Inter } from 'next/font/google'
import './globals.css'
import { AuthProvider } from '@/context/auth-context'
import { QueryProvider } from '@/context/query-provider'
import { Toaster } from '@/components/ui/toaster'

// Font configuration
const inter = Inter({ subsets: ['latin'] })

// Metadata
export const metadata: Metadata = {
  title: 'Approval System',
  description: 'Enterprise Approval & Request Management',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body className={inter.className}>
        {/* Query Provider for data fetching */}
        <QueryProvider>
          {/* Auth Provider for authentication */}
          <AuthProvider>
            {/* Main content */}
            {children}

            {/* Toast notifications */}
            <Toaster />
          </AuthProvider>
        </QueryProvider>
      </body>
    </html>
  )
}
```

### Query Provider

```typescript
// ============================================
// FILE: src/context/query-provider.tsx
// PURPOSE: React Query configuration
// ============================================

'use client'

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ReactNode, useState } from 'react'

export function QueryProvider({ children }: { children: ReactNode }) {
  // Create client once per component instance
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            // Stale time: 60 seconds
            staleTime: 60 * 1000,
            // Cache time: 5 minutes
            gcTime: 5 * 60 * 1000,
            // Retry once on failure
            retry: 1,
            // Refetch on window focus
            refetchOnWindowFocus: true,
          },
        },
      })
  )

  return (
    <QueryClientProvider client={queryClient}>
      {children}
    </QueryClientProvider>
  )
}
```

### Auth Layout (for login/register pages)

```typescript
// ============================================
// FILE: src/app/(auth)/layout.tsx
// PURPOSE: Layout for authentication pages
// FEATURES: Centered content, no sidebar
// ============================================

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <div className="min-h-screen flex items-center justify-center bg-background">
      <div className="w-full max-w-md p-6">
        {children}
      </div>
    </div>
  )
}
```

### Dashboard Layout

```typescript
// ============================================
// FILE: src/app/(dashboard)/layout.tsx
// PURPOSE: Layout for authenticated dashboard pages
// FEATURES: Sidebar, header, protected routes
// ============================================

'use client'

import { RequireAuth } from '@/context/auth-context'
import { Sidebar } from '@/components/layout/sidebar'
import { Header } from '@/components/layout/header'

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <RequireAuth>
      <div className="flex h-screen">
        {/* Sidebar navigation */}
        <Sidebar />

        {/* Main content area */}
        <div className="flex-1 flex flex-col overflow-hidden">
          {/* Header with user menu */}
          <Header />

          {/* Page content */}
          <main className="flex-1 overflow-auto p-6 bg-muted/30">
            {children}
          </main>
        </div>
      </div>
    </RequireAuth>
  )
}
```

### Sidebar Component

```typescript
// ============================================
// FILE: src/components/layout/sidebar.tsx
// PURPOSE: Navigation sidebar
// FEATURES: Role-based menu items
// ============================================

'use client'

import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { cn } from '@/lib/utils'
import { useAuth } from '@/context/auth-context'
import {
  LayoutDashboard,
  FileText,
  CheckSquare,
  Users,
  Shield,
  GitBranch,
  FormInput,
  Settings,
} from 'lucide-react'

// Navigation item type
interface NavItem {
  title: string
  href: string
  icon: React.ComponentType<{ className?: string }>
  permission?: string
}

// Navigation configuration
const navItems: NavItem[] = [
  {
    title: 'Dashboard',
    href: '/',
    icon: LayoutDashboard,
  },
  {
    title: 'My Requests',
    href: '/requests',
    icon: FileText,
    permission: 'requests:read',
  },
  {
    title: 'Approvals',
    href: '/approvals',
    icon: CheckSquare,
    permission: 'requests:approve',
  },
]

// Admin navigation
const adminNavItems: NavItem[] = [
  {
    title: 'Users',
    href: '/admin/users',
    icon: Users,
    permission: 'users:read',
  },
  {
    title: 'Roles',
    href: '/admin/roles',
    icon: Shield,
    permission: 'roles:read',
  },
  {
    title: 'Workflows',
    href: '/admin/workflows',
    icon: GitBranch,
    permission: 'workflows:read',
  },
  {
    title: 'Forms',
    href: '/admin/forms',
    icon: FormInput,
    permission: 'forms:read',
  },
]

export function Sidebar() {
  const pathname = usePathname()
  const { hasPermission, user } = useAuth()

  // Filter items based on permissions
  const visibleNavItems = navItems.filter(
    item => !item.permission || hasPermission(item.permission)
  )

  const visibleAdminItems = adminNavItems.filter(
    item => !item.permission || hasPermission(item.permission)
  )

  return (
    <div className="w-64 bg-card border-r flex flex-col">
      {/* Logo */}
      <div className="h-16 flex items-center px-6 border-b">
        <Link href="/" className="flex items-center space-x-2">
          <div className="w-8 h-8 bg-primary rounded-md flex items-center justify-center">
            <span className="text-primary-foreground font-bold">A</span>
          </div>
          <span className="font-semibold">Approvals</span>
        </Link>
      </div>

      {/* Navigation */}
      <nav className="flex-1 p-4 space-y-1">
        {/* Main nav items */}
        {visibleNavItems.map(item => (
          <NavLink
            key={item.href}
            item={item}
            isActive={pathname === item.href}
          />
        ))}

        {/* Admin section */}
        {visibleAdminItems.length > 0 && (
          <>
            <div className="pt-4 pb-2">
              <span className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
                Administration
              </span>
            </div>
            {visibleAdminItems.map(item => (
              <NavLink
                key={item.href}
                item={item}
                isActive={pathname.startsWith(item.href)}
              />
            ))}
          </>
        )}
      </nav>

      {/* User info */}
      <div className="p-4 border-t">
        <div className="flex items-center space-x-3">
          <div className="w-8 h-8 rounded-full bg-primary/10 flex items-center justify-center">
            <span className="text-sm font-medium">
              {user?.name?.charAt(0).toUpperCase()}
            </span>
          </div>
          <div className="flex-1 min-w-0">
            <p className="text-sm font-medium truncate">{user?.name}</p>
            <p className="text-xs text-muted-foreground truncate">
              {user?.role?.name}
            </p>
          </div>
        </div>
      </div>
    </div>
  )
}

// Navigation link component
function NavLink({
  item,
  isActive,
}: {
  item: NavItem
  isActive: boolean
}) {
  const Icon = item.icon

  return (
    <Link
      href={item.href}
      className={cn(
        'flex items-center space-x-3 px-3 py-2 rounded-md text-sm transition-colors',
        isActive
          ? 'bg-primary text-primary-foreground'
          : 'text-muted-foreground hover:text-foreground hover:bg-muted'
      )}
    >
      <Icon className="w-5 h-5" />
      <span>{item.title}</span>
    </Link>
  )
}
```

### Header Component

```typescript
// ============================================
// FILE: src/components/layout/header.tsx
// PURPOSE: Top header with user menu
// ============================================

'use client'

import { useAuth } from '@/context/auth-context'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Bell, LogOut, Settings, User } from 'lucide-react'

export function Header() {
  const { user, logout } = useAuth()

  return (
    <header className="h-16 border-b bg-card flex items-center justify-between px-6">
      {/* Page title / breadcrumbs can go here */}
      <div />

      {/* Right side actions */}
      <div className="flex items-center space-x-4">
        {/* Notifications */}
        <Button variant="ghost" size="icon" className="relative">
          <Bell className="w-5 h-5" />
          {/* Notification badge */}
          <span className="absolute top-1 right-1 w-2 h-2 bg-destructive rounded-full" />
        </Button>

        {/* User menu */}
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" className="relative h-8 w-8 rounded-full">
              <Avatar className="h-8 w-8">
                <AvatarFallback>
                  {user?.name?.charAt(0).toUpperCase()}
                </AvatarFallback>
              </Avatar>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent className="w-56" align="end" forceMount>
            <DropdownMenuLabel className="font-normal">
              <div className="flex flex-col space-y-1">
                <p className="text-sm font-medium">{user?.name}</p>
                <p className="text-xs text-muted-foreground">{user?.email}</p>
              </div>
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem>
              <User className="mr-2 h-4 w-4" />
              Profile
            </DropdownMenuItem>
            <DropdownMenuItem>
              <Settings className="mr-2 h-4 w-4" />
              Settings
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem onClick={logout}>
              <LogOut className="mr-2 h-4 w-4" />
              Log out
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  )
}
```

---

## Common Mid-Level Mistakes

### Mistake 1: Not Using TypeScript Strictly

```typescript
// ============================================
// WRONG: Using 'any' type
// ============================================
const handleSubmit = async (data: any) => {
  await api.post('/users', data)
}

// ============================================
// CORRECT: Define proper types
// ============================================
interface CreateUserInput {
  email: string
  name: string
  role_id: number
}

const handleSubmit = async (data: CreateUserInput) => {
  await api.post<User>('/users', data)
}
```

### Mistake 2: Not Handling Loading/Error States

```typescript
// ============================================
// WRONG: No loading or error states
// ============================================
function UsersPage() {
  const [users, setUsers] = useState<User[]>([])

  useEffect(() => {
    api.get<User[]>('/users').then(setUsers)
  }, [])

  return <UserList users={users} />
}

// ============================================
// CORRECT: Proper loading and error handling
// ============================================
function UsersPage() {
  const [users, setUsers] = useState<User[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    api.get<User[]>('/users')
      .then(setUsers)
      .catch(err => setError(err.message))
      .finally(() => setIsLoading(false))
  }, [])

  if (isLoading) return <LoadingSpinner />
  if (error) return <ErrorMessage message={error} />
  return <UserList users={users} />
}

// EVEN BETTER: Use React Query
function UsersPage() {
  const { data: users, isLoading, error } = useQuery({
    queryKey: ['users'],
    queryFn: () => api.get<User[]>('/users'),
  })

  if (isLoading) return <LoadingSpinner />
  if (error) return <ErrorMessage message={error.message} />
  return <UserList users={users ?? []} />
}
```

### Mistake 3: Client Components Everywhere

```typescript
// ============================================
// WRONG: Making everything a client component
// ============================================
'use client'

export default function StaticPage() {
  // This could be a server component!
  return (
    <div>
      <h1>About Us</h1>
      <p>Static content that doesn't need client JS</p>
    </div>
  )
}

// ============================================
// CORRECT: Use server components by default
// ============================================
// No 'use client' directive - this is a server component
export default function StaticPage() {
  return (
    <div>
      <h1>About Us</h1>
      <p>Static content rendered on server</p>
    </div>
  )
}

// Only use 'use client' when you need:
// - useState, useEffect, other hooks
// - Event handlers (onClick, onChange, etc.)
// - Browser APIs (localStorage, etc.)
```

---

## Running the Development Server

### Start Development

```bash
# Navigate to frontend directory
cd frontend

# Install dependencies (if not already done)
npm install

# Start development server
npm run dev

# Server runs at http://localhost:3000
```

### Available Scripts

```json
{
  "scripts": {
    "dev": "next dev",
    "build": "next build",
    "start": "next start",
    "lint": "next lint",
    "type-check": "tsc --noEmit"
  }
}
```

### Test the Setup

```bash
# Check TypeScript
npm run type-check

# Check linting
npm run lint

# Build for production (catches more errors)
npm run build
```

---

## Next Steps

With both backend and frontend set up, proceed to:

**[05-MULTI-TENANCY-IMPLEMENTATION.md](./05-MULTI-TENANCY-IMPLEMENTATION.md)** - Implementing multi-tenant data isolation

This will cover:
1. JWT claims with company_id
2. Middleware for tenant scoping
3. GORM scopes for automatic filtering
4. Testing multi-tenant isolation
5. Security considerations
