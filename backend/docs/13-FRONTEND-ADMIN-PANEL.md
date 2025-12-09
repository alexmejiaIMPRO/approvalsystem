# 13. Frontend Admin Panel

## Why This Matters (Senior Perspective)

The admin panel is the control center for company administrators. A senior developer understands that admin interfaces require:

1. **Information Density**: Admins need to see and manage lots of data efficiently
2. **Clear Navigation**: Complex systems need intuitive organization
3. **Audit Visibility**: Every action should be traceable
4. **Permission-Aware UI**: Hide/disable features based on user permissions

This module implements the administrative dashboard for managing users, roles, forms, and workflows.

---

## Admin Panel Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        ADMIN PANEL STRUCTURE                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  /dashboard/admin                                                           │
│  ├── /users                    User management                              │
│  │   ├── /                     User list with filters                       │
│  │   ├── /new                  Create new user                              │
│  │   └── /[id]                 Edit user details                            │
│  │                                                                           │
│  ├── /roles                    Role management                              │
│  │   ├── /                     Role list                                    │
│  │   ├── /new                  Create new role                              │
│  │   └── /[id]                 Edit role permissions                        │
│  │                                                                           │
│  ├── /departments              Department management                        │
│  │   ├── /                     Department list                              │
│  │   └── /[id]                 Edit department                              │
│  │                                                                           │
│  ├── /forms                    Form template management                     │
│  │   ├── /                     Form template list                           │
│  │   ├── /new                  Create form template                         │
│  │   └── /[id]                 Edit form template                           │
│  │                                                                           │
│  ├── /workflows                Workflow management                          │
│  │   ├── /                     Workflow list                                │
│  │   ├── /new                  Create workflow                              │
│  │   └── /[id]                 Edit workflow                                │
│  │                                                                           │
│  └── /audit                    Audit log viewer                             │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Admin Layout Component

### app/(dashboard)/admin/layout.tsx

```tsx
// Admin section layout with navigation sidebar.
// This layout wraps all admin pages and provides consistent navigation.
//
// Key Features:
// - Sidebar navigation for admin sections
// - Permission checks for each section
// - Breadcrumb navigation support
// - Responsive design (collapsible on mobile)

import { redirect } from "next/navigation";
import { headers } from "next/headers";

import { AdminSidebar } from "@/components/admin/admin-sidebar";
import { AdminBreadcrumb } from "@/components/admin/admin-breadcrumb";
import { verifySession } from "@/lib/auth/session";

// Admin sections with required permissions
const ADMIN_SECTIONS = [
  {
    title: "Users",
    href: "/dashboard/admin/users",
    icon: "users",
    permission: "users:read",
  },
  {
    title: "Roles",
    href: "/dashboard/admin/roles",
    icon: "shield",
    permission: "roles:read",
  },
  {
    title: "Departments",
    href: "/dashboard/admin/departments",
    icon: "building",
    permission: "departments:read",
  },
  {
    title: "Form Templates",
    href: "/dashboard/admin/forms",
    icon: "file-text",
    permission: "form_templates:read",
  },
  {
    title: "Workflows",
    href: "/dashboard/admin/workflows",
    icon: "git-branch",
    permission: "workflows:read",
  },
  {
    title: "Audit Log",
    href: "/dashboard/admin/audit",
    icon: "scroll",
    permission: "audit_logs:read",
  },
];

interface AdminLayoutProps {
  children: React.ReactNode;
}

export default async function AdminLayout({ children }: AdminLayoutProps) {
  // Verify user has admin access
  const session = await verifySession();

  if (!session) {
    redirect("/login");
  }

  // Check if user has any admin permission
  const hasAdminAccess = ADMIN_SECTIONS.some((section) =>
    session.permissions.includes(section.permission)
  );

  if (!hasAdminAccess) {
    redirect("/dashboard");
  }

  // Filter sections based on user permissions
  const allowedSections = ADMIN_SECTIONS.filter((section) =>
    session.permissions.includes(section.permission)
  );

  return (
    <div className="flex h-full">
      {/* Admin sidebar navigation */}
      <AdminSidebar sections={allowedSections} />

      {/* Main content area */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* Breadcrumb navigation */}
        <AdminBreadcrumb />

        {/* Page content */}
        <main className="flex-1 overflow-y-auto p-6">
          {children}
        </main>
      </div>
    </div>
  );
}
```

---

## Admin Sidebar Component

### components/admin/admin-sidebar.tsx

```tsx
// Admin sidebar with navigation and collapsible sections.
//
// Design Decisions:
// - Icons help with quick visual recognition
// - Active state clearly indicates current section
// - Collapsible on mobile for better space usage
// - Badge support for notification counts

"use client";

import { useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Users,
  Shield,
  Building,
  FileText,
  GitBranch,
  Scroll,
  ChevronLeft,
  ChevronRight,
  Settings,
} from "lucide-react";

import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";

// Icon mapping for sections
const ICONS: Record<string, React.ComponentType<{ className?: string }>> = {
  users: Users,
  shield: Shield,
  building: Building,
  "file-text": FileText,
  "git-branch": GitBranch,
  scroll: Scroll,
};

interface AdminSection {
  title: string;
  href: string;
  icon: string;
  permission: string;
  badge?: number;
}

interface AdminSidebarProps {
  sections: AdminSection[];
}

export function AdminSidebar({ sections }: AdminSidebarProps) {
  const pathname = usePathname();
  const [collapsed, setCollapsed] = useState(false);

  return (
    <TooltipProvider>
      <aside
        className={cn(
          "flex flex-col border-r bg-background transition-all duration-300",
          collapsed ? "w-16" : "w-64"
        )}
      >
        {/* Header */}
        <div className="flex h-14 items-center border-b px-4">
          {!collapsed && (
            <div className="flex items-center gap-2">
              <Settings className="h-5 w-5" />
              <span className="font-semibold">Administration</span>
            </div>
          )}
          <Button
            variant="ghost"
            size="icon"
            className={cn("ml-auto", collapsed && "mx-auto")}
            onClick={() => setCollapsed(!collapsed)}
          >
            {collapsed ? (
              <ChevronRight className="h-4 w-4" />
            ) : (
              <ChevronLeft className="h-4 w-4" />
            )}
          </Button>
        </div>

        {/* Navigation */}
        <nav className="flex-1 space-y-1 p-2">
          {sections.map((section) => {
            const Icon = ICONS[section.icon] || FileText;
            const isActive = pathname.startsWith(section.href);

            const linkContent = (
              <Link
                href={section.href}
                className={cn(
                  "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-primary text-primary-foreground"
                    : "text-muted-foreground hover:bg-accent hover:text-accent-foreground",
                  collapsed && "justify-center px-2"
                )}
              >
                <Icon className="h-5 w-5 flex-shrink-0" />
                {!collapsed && (
                  <>
                    <span className="flex-1">{section.title}</span>
                    {section.badge !== undefined && section.badge > 0 && (
                      <span className="flex h-5 w-5 items-center justify-center rounded-full bg-red-500 text-xs text-white">
                        {section.badge > 99 ? "99+" : section.badge}
                      </span>
                    )}
                  </>
                )}
              </Link>
            );

            // Show tooltip when collapsed
            if (collapsed) {
              return (
                <Tooltip key={section.href} delayDuration={0}>
                  <TooltipTrigger asChild>{linkContent}</TooltipTrigger>
                  <TooltipContent side="right">
                    <p>{section.title}</p>
                  </TooltipContent>
                </Tooltip>
              );
            }

            return <div key={section.href}>{linkContent}</div>;
          })}
        </nav>
      </aside>
    </TooltipProvider>
  );
}
```

---

## User Management Page

### app/(dashboard)/admin/users/page.tsx

```tsx
// User management list page.
// Displays all users in the company with filtering, search, and bulk actions.
//
// Features:
// - Paginated user list with search
// - Filter by role, department, status
// - Bulk actions (activate, deactivate)
// - Quick actions (edit, reset password)

import { Suspense } from "react";
import { Metadata } from "next";

import { UserListTable } from "@/components/admin/users/user-list-table";
import { UserListFilters } from "@/components/admin/users/user-list-filters";
import { UserListHeader } from "@/components/admin/users/user-list-header";
import { TableSkeleton } from "@/components/ui/table-skeleton";

export const metadata: Metadata = {
  title: "User Management | Admin",
  description: "Manage users in your organization",
};

interface UsersPageProps {
  searchParams: {
    page?: string;
    search?: string;
    role_id?: string;
    department_id?: string;
    is_active?: string;
  };
}

export default function UsersPage({ searchParams }: UsersPageProps) {
  return (
    <div className="space-y-6">
      {/* Page header with create button */}
      <UserListHeader />

      {/* Filters */}
      <UserListFilters />

      {/* User table with loading state */}
      <Suspense fallback={<TableSkeleton columns={6} rows={10} />}>
        <UserListTable searchParams={searchParams} />
      </Suspense>
    </div>
  );
}
```

### components/admin/users/user-list-table.tsx

```tsx
// User list table component with server-side data fetching.
//
// Implementation Notes:
// - Server component for initial data fetch
// - Client-side mutations for actions
// - Optimistic updates for better UX
// - Row actions menu for quick operations

import { apiClient } from "@/lib/api-client";
import { UserListTableClient } from "./user-list-table-client";

interface SearchParams {
  page?: string;
  search?: string;
  role_id?: string;
  department_id?: string;
  is_active?: string;
}

interface UserListTableProps {
  searchParams: SearchParams;
}

// Server component for data fetching
export async function UserListTable({ searchParams }: UserListTableProps) {
  // Build query string from search params
  const queryParams = new URLSearchParams();

  if (searchParams.page) queryParams.set("page", searchParams.page);
  if (searchParams.search) queryParams.set("search", searchParams.search);
  if (searchParams.role_id) queryParams.set("role_id", searchParams.role_id);
  if (searchParams.department_id) queryParams.set("department_id", searchParams.department_id);
  if (searchParams.is_active) queryParams.set("is_active", searchParams.is_active);

  // Fetch users from API
  const response = await apiClient.get<UserListResponse>(
    `/users?${queryParams.toString()}`
  );

  return <UserListTableClient initialData={response} />;
}

// types.ts
interface UserListResponse {
  users: User[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

interface User {
  id: number;
  email: string;
  first_name: string;
  last_name: string;
  role: { id: number; name: string };
  department?: { id: number; name: string };
  is_active: boolean;
  last_login_at?: string;
  created_at: string;
}
```

### components/admin/users/user-list-table-client.tsx

```tsx
// Client component for user table with interactive features.
//
// Features:
// - Column sorting
// - Row selection for bulk actions
// - Action menu per row
// - Optimistic updates

"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  MoreHorizontal,
  Pencil,
  Trash2,
  KeyRound,
  UserCheck,
  UserX,
} from "lucide-react";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Badge } from "@/components/ui/badge";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Pagination } from "@/components/ui/pagination";
import { useToast } from "@/components/ui/use-toast";
import { apiClient } from "@/lib/api-client";
import { formatDate } from "@/lib/utils";
import { usePermission } from "@/hooks/use-permission";

interface User {
  id: number;
  email: string;
  first_name: string;
  last_name: string;
  role: { id: number; name: string };
  department?: { id: number; name: string };
  is_active: boolean;
  last_login_at?: string;
  created_at: string;
}

interface UserListResponse {
  users: User[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

interface UserListTableClientProps {
  initialData: UserListResponse;
}

export function UserListTableClient({ initialData }: UserListTableClientProps) {
  const router = useRouter();
  const { toast } = useToast();
  const queryClient = useQueryClient();

  // Permission checks
  const canEdit = usePermission("users:update");
  const canDelete = usePermission("users:delete");

  // Selection state
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());

  // Dialog states
  const [deleteUserId, setDeleteUserId] = useState<number | null>(null);
  const [resetPasswordUserId, setResetPasswordUserId] = useState<number | null>(null);

  // ---------------------------------------------------------------------
  // MUTATIONS
  // ---------------------------------------------------------------------

  const deleteMutation = useMutation({
    mutationFn: (userId: number) => apiClient.delete(`/users/${userId}`),
    onSuccess: () => {
      toast({ title: "User deleted successfully" });
      router.refresh();
    },
    onError: () => {
      toast({ title: "Failed to delete user", variant: "destructive" });
    },
  });

  const toggleStatusMutation = useMutation({
    mutationFn: ({ userId, isActive }: { userId: number; isActive: boolean }) =>
      apiClient.patch(`/users/${userId}`, { is_active: isActive }),
    onSuccess: () => {
      toast({ title: "User status updated" });
      router.refresh();
    },
    onError: () => {
      toast({ title: "Failed to update user", variant: "destructive" });
    },
  });

  const resetPasswordMutation = useMutation({
    mutationFn: (userId: number) =>
      apiClient.post(`/users/${userId}/reset-password`, {}),
    onSuccess: () => {
      toast({
        title: "Password reset email sent",
        description: "The user will receive instructions to reset their password.",
      });
      setResetPasswordUserId(null);
    },
    onError: () => {
      toast({ title: "Failed to send reset email", variant: "destructive" });
    },
  });

  // ---------------------------------------------------------------------
  // HANDLERS
  // ---------------------------------------------------------------------

  const handleSelectAll = (checked: boolean) => {
    if (checked) {
      setSelectedIds(new Set(initialData.users.map((u) => u.id)));
    } else {
      setSelectedIds(new Set());
    }
  };

  const handleSelectRow = (userId: number, checked: boolean) => {
    const newSelected = new Set(selectedIds);
    if (checked) {
      newSelected.add(userId);
    } else {
      newSelected.delete(userId);
    }
    setSelectedIds(newSelected);
  };

  const handleDelete = () => {
    if (deleteUserId) {
      deleteMutation.mutate(deleteUserId);
      setDeleteUserId(null);
    }
  };

  const handleToggleStatus = (user: User) => {
    toggleStatusMutation.mutate({
      userId: user.id,
      isActive: !user.is_active,
    });
  };

  // ---------------------------------------------------------------------
  // RENDER
  // ---------------------------------------------------------------------

  const allSelected =
    initialData.users.length > 0 &&
    initialData.users.every((u) => selectedIds.has(u.id));

  return (
    <div className="space-y-4">
      {/* Bulk actions bar (shown when items selected) */}
      {selectedIds.size > 0 && (
        <div className="flex items-center gap-4 rounded-lg border bg-muted/50 p-4">
          <span className="text-sm font-medium">
            {selectedIds.size} user{selectedIds.size > 1 ? "s" : ""} selected
          </span>
          <div className="flex gap-2">
            <Button variant="outline" size="sm">
              <UserCheck className="mr-2 h-4 w-4" />
              Activate
            </Button>
            <Button variant="outline" size="sm">
              <UserX className="mr-2 h-4 w-4" />
              Deactivate
            </Button>
          </div>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setSelectedIds(new Set())}
            className="ml-auto"
          >
            Clear selection
          </Button>
        </div>
      )}

      {/* Table */}
      <div className="rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-12">
                <Checkbox
                  checked={allSelected}
                  onCheckedChange={handleSelectAll}
                  aria-label="Select all users"
                />
              </TableHead>
              <TableHead>Name</TableHead>
              <TableHead>Email</TableHead>
              <TableHead>Role</TableHead>
              <TableHead>Department</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Last Login</TableHead>
              <TableHead className="w-12"></TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {initialData.users.length === 0 ? (
              <TableRow>
                <TableCell colSpan={8} className="h-24 text-center">
                  No users found
                </TableCell>
              </TableRow>
            ) : (
              initialData.users.map((user) => (
                <TableRow key={user.id}>
                  <TableCell>
                    <Checkbox
                      checked={selectedIds.has(user.id)}
                      onCheckedChange={(checked) =>
                        handleSelectRow(user.id, checked as boolean)
                      }
                      aria-label={`Select ${user.first_name}`}
                    />
                  </TableCell>
                  <TableCell className="font-medium">
                    {user.first_name} {user.last_name}
                  </TableCell>
                  <TableCell>{user.email}</TableCell>
                  <TableCell>
                    <Badge variant="outline">{user.role.name}</Badge>
                  </TableCell>
                  <TableCell>{user.department?.name || "-"}</TableCell>
                  <TableCell>
                    <Badge variant={user.is_active ? "default" : "secondary"}>
                      {user.is_active ? "Active" : "Inactive"}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-muted-foreground">
                    {user.last_login_at ? formatDate(user.last_login_at) : "Never"}
                  </TableCell>
                  <TableCell>
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon">
                          <MoreHorizontal className="h-4 w-4" />
                          <span className="sr-only">Actions</span>
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        {canEdit && (
                          <DropdownMenuItem
                            onClick={() =>
                              router.push(`/dashboard/admin/users/${user.id}`)
                            }
                          >
                            <Pencil className="mr-2 h-4 w-4" />
                            Edit
                          </DropdownMenuItem>
                        )}
                        <DropdownMenuItem
                          onClick={() => setResetPasswordUserId(user.id)}
                        >
                          <KeyRound className="mr-2 h-4 w-4" />
                          Reset Password
                        </DropdownMenuItem>
                        {canEdit && (
                          <DropdownMenuItem onClick={() => handleToggleStatus(user)}>
                            {user.is_active ? (
                              <>
                                <UserX className="mr-2 h-4 w-4" />
                                Deactivate
                              </>
                            ) : (
                              <>
                                <UserCheck className="mr-2 h-4 w-4" />
                                Activate
                              </>
                            )}
                          </DropdownMenuItem>
                        )}
                        {canDelete && (
                          <>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                              className="text-destructive"
                              onClick={() => setDeleteUserId(user.id)}
                            >
                              <Trash2 className="mr-2 h-4 w-4" />
                              Delete
                            </DropdownMenuItem>
                          </>
                        )}
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {/* Pagination */}
      <Pagination
        currentPage={initialData.page}
        totalPages={initialData.total_pages}
        totalItems={initialData.total}
        pageSize={initialData.page_size}
      />

      {/* Delete confirmation dialog */}
      <AlertDialog open={deleteUserId !== null} onOpenChange={() => setDeleteUserId(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete User</AlertDialogTitle>
            <AlertDialogDescription>
              Are you sure you want to delete this user? This action cannot be undone.
              The user's requests and approval history will be preserved for audit purposes.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleDelete}
              className="bg-destructive text-destructive-foreground"
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* Reset password confirmation */}
      <AlertDialog
        open={resetPasswordUserId !== null}
        onOpenChange={() => setResetPasswordUserId(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Reset Password</AlertDialogTitle>
            <AlertDialogDescription>
              This will send a password reset email to the user. They will need to
              create a new password before they can log in again.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => resetPasswordUserId && resetPasswordMutation.mutate(resetPasswordUserId)}
            >
              Send Reset Email
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
```

---

## User Edit Form

### app/(dashboard)/admin/users/[id]/page.tsx

```tsx
// User edit page with comprehensive user management form.
//
// Features:
// - Edit user details (name, email, role, department)
// - Manage user permissions
// - View user activity history
// - Reset password option

import { notFound } from "next/navigation";
import { Metadata } from "next";

import { UserEditForm } from "@/components/admin/users/user-edit-form";
import { apiClient } from "@/lib/api-client";

interface UserEditPageProps {
  params: { id: string };
}

export async function generateMetadata({ params }: UserEditPageProps): Promise<Metadata> {
  const user = await apiClient.get<User>(`/users/${params.id}`);
  return {
    title: `Edit ${user.first_name} ${user.last_name} | Admin`,
  };
}

export default async function UserEditPage({ params }: UserEditPageProps) {
  // Fetch user data
  const user = await apiClient.get<User>(`/users/${params.id}`).catch(() => null);

  if (!user) {
    notFound();
  }

  // Fetch roles and departments for dropdowns
  const [roles, departments] = await Promise.all([
    apiClient.get<{ roles: Role[] }>("/roles"),
    apiClient.get<{ departments: Department[] }>("/departments"),
  ]);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Edit User</h1>
        <p className="text-muted-foreground">
          Update user information and permissions
        </p>
      </div>

      <UserEditForm
        user={user}
        roles={roles.roles}
        departments={departments.departments}
      />
    </div>
  );
}
```

### components/admin/users/user-edit-form.tsx

```tsx
// User edit form with validation and optimistic updates.
//
// Design Notes:
// - Uses React Hook Form for form management
// - Zod for schema validation
// - Sections for logical grouping of fields
// - Loading states during submission

"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation } from "@tanstack/react-query";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Separator } from "@/components/ui/separator";
import { useToast } from "@/components/ui/use-toast";
import { Loader2 } from "lucide-react";

import { apiClient } from "@/lib/api-client";

// =============================================================================
// SCHEMA
// =============================================================================

const userEditSchema = z.object({
  first_name: z
    .string()
    .min(1, "First name is required")
    .max(100, "First name is too long"),
  last_name: z
    .string()
    .min(1, "Last name is required")
    .max(100, "Last name is too long"),
  email: z.string().email("Invalid email address"),
  role_id: z.string().min(1, "Role is required"),
  department_id: z.string().optional(),
  manager_id: z.string().optional(),
  is_active: z.boolean(),
});

type UserEditFormValues = z.infer<typeof userEditSchema>;

// =============================================================================
// COMPONENT
// =============================================================================

interface User {
  id: number;
  email: string;
  first_name: string;
  last_name: string;
  role: { id: number; name: string };
  department?: { id: number; name: string };
  manager?: { id: number; first_name: string; last_name: string };
  is_active: boolean;
  created_at: string;
  last_login_at?: string;
}

interface Role {
  id: number;
  name: string;
}

interface Department {
  id: number;
  name: string;
}

interface UserEditFormProps {
  user: User;
  roles: Role[];
  departments: Department[];
}

export function UserEditForm({ user, roles, departments }: UserEditFormProps) {
  const router = useRouter();
  const { toast } = useToast();

  // Initialize form with user data
  const form = useForm<UserEditFormValues>({
    resolver: zodResolver(userEditSchema),
    defaultValues: {
      first_name: user.first_name,
      last_name: user.last_name,
      email: user.email,
      role_id: user.role.id.toString(),
      department_id: user.department?.id.toString() || "",
      manager_id: user.manager?.id.toString() || "",
      is_active: user.is_active,
    },
  });

  // Update mutation
  const updateMutation = useMutation({
    mutationFn: (data: UserEditFormValues) =>
      apiClient.put(`/users/${user.id}`, {
        ...data,
        role_id: parseInt(data.role_id),
        department_id: data.department_id ? parseInt(data.department_id) : null,
        manager_id: data.manager_id ? parseInt(data.manager_id) : null,
      }),
    onSuccess: () => {
      toast({ title: "User updated successfully" });
      router.push("/dashboard/admin/users");
      router.refresh();
    },
    onError: (error: any) => {
      toast({
        title: "Failed to update user",
        description: error.message,
        variant: "destructive",
      });
    },
  });

  const onSubmit = (data: UserEditFormValues) => {
    updateMutation.mutate(data);
  };

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
        {/* Basic Information */}
        <Card>
          <CardHeader>
            <CardTitle>Basic Information</CardTitle>
            <CardDescription>
              User's personal information and contact details
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid gap-4 md:grid-cols-2">
              <FormField
                control={form.control}
                name="first_name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>First Name</FormLabel>
                    <FormControl>
                      <Input placeholder="John" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="last_name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Last Name</FormLabel>
                    <FormControl>
                      <Input placeholder="Doe" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <FormField
              control={form.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Email Address</FormLabel>
                  <FormControl>
                    <Input
                      type="email"
                      placeholder="john.doe@company.com"
                      {...field}
                    />
                  </FormControl>
                  <FormDescription>
                    This email is used for login and notifications
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
          </CardContent>
        </Card>

        {/* Organization */}
        <Card>
          <CardHeader>
            <CardTitle>Organization</CardTitle>
            <CardDescription>
              User's role and position in the organization
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <FormField
              control={form.control}
              name="role_id"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Role</FormLabel>
                  <Select
                    onValueChange={field.onChange}
                    defaultValue={field.value}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="Select a role" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {roles.map((role) => (
                        <SelectItem key={role.id} value={role.id.toString()}>
                          {role.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormDescription>
                    The role determines the user's permissions
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="department_id"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Department</FormLabel>
                  <Select
                    onValueChange={field.onChange}
                    defaultValue={field.value}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="Select a department" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      <SelectItem value="">No department</SelectItem>
                      {departments.map((dept) => (
                        <SelectItem key={dept.id} value={dept.id.toString()}>
                          {dept.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />
          </CardContent>
        </Card>

        {/* Account Status */}
        <Card>
          <CardHeader>
            <CardTitle>Account Status</CardTitle>
            <CardDescription>
              Manage the user's account access
            </CardDescription>
          </CardHeader>
          <CardContent>
            <FormField
              control={form.control}
              name="is_active"
              render={({ field }) => (
                <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                  <div className="space-y-0.5">
                    <FormLabel className="text-base">Active Account</FormLabel>
                    <FormDescription>
                      Inactive users cannot log in or receive notifications
                    </FormDescription>
                  </div>
                  <FormControl>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  </FormControl>
                </FormItem>
              )}
            />
          </CardContent>
        </Card>

        {/* Account Info (Read-only) */}
        <Card>
          <CardHeader>
            <CardTitle>Account Information</CardTitle>
          </CardHeader>
          <CardContent>
            <dl className="grid gap-4 md:grid-cols-2 text-sm">
              <div>
                <dt className="text-muted-foreground">Created</dt>
                <dd className="font-medium">
                  {new Date(user.created_at).toLocaleDateString()}
                </dd>
              </div>
              <div>
                <dt className="text-muted-foreground">Last Login</dt>
                <dd className="font-medium">
                  {user.last_login_at
                    ? new Date(user.last_login_at).toLocaleDateString()
                    : "Never"}
                </dd>
              </div>
            </dl>
          </CardContent>
        </Card>

        {/* Form Actions */}
        <div className="flex justify-end gap-4">
          <Button
            type="button"
            variant="outline"
            onClick={() => router.back()}
            disabled={updateMutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" disabled={updateMutation.isPending}>
            {updateMutation.isPending && (
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            )}
            Save Changes
          </Button>
        </div>
      </form>
    </Form>
  );
}
```

---

## Role Management

### components/admin/roles/role-permissions-editor.tsx

```tsx
// Role permissions editor component.
// Allows administrators to configure which permissions are assigned to a role.
//
// Features:
// - Grouped permissions by resource
// - Select all / deselect all per group
// - Visual indication of permission descriptions
// - Dirty state tracking

"use client";

import { useState, useEffect } from "react";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";

// =============================================================================
// PERMISSION DEFINITIONS
// =============================================================================

// All available permissions grouped by resource
const PERMISSION_GROUPS = [
  {
    resource: "users",
    title: "User Management",
    description: "Manage user accounts in the organization",
    permissions: [
      { key: "users:create", label: "Create", description: "Add new users" },
      { key: "users:read", label: "View", description: "View user details" },
      { key: "users:update", label: "Edit", description: "Modify user information" },
      { key: "users:delete", label: "Delete", description: "Remove users" },
    ],
  },
  {
    resource: "roles",
    title: "Role Management",
    description: "Manage roles and permissions",
    permissions: [
      { key: "roles:create", label: "Create", description: "Create new roles" },
      { key: "roles:read", label: "View", description: "View role details" },
      { key: "roles:update", label: "Edit", description: "Modify role permissions" },
      { key: "roles:delete", label: "Delete", description: "Remove roles" },
    ],
  },
  {
    resource: "departments",
    title: "Department Management",
    description: "Manage organizational departments",
    permissions: [
      { key: "departments:create", label: "Create", description: "Create departments" },
      { key: "departments:read", label: "View", description: "View departments" },
      { key: "departments:update", label: "Edit", description: "Edit departments" },
      { key: "departments:delete", label: "Delete", description: "Delete departments" },
    ],
  },
  {
    resource: "form_templates",
    title: "Form Templates",
    description: "Manage request form templates",
    permissions: [
      { key: "form_templates:create", label: "Create", description: "Create form templates" },
      { key: "form_templates:read", label: "View", description: "View form templates" },
      { key: "form_templates:update", label: "Edit", description: "Modify form templates" },
      { key: "form_templates:delete", label: "Delete", description: "Delete form templates" },
    ],
  },
  {
    resource: "workflows",
    title: "Workflows",
    description: "Manage approval workflows",
    permissions: [
      { key: "workflows:create", label: "Create", description: "Create workflows" },
      { key: "workflows:read", label: "View", description: "View workflows" },
      { key: "workflows:update", label: "Edit", description: "Modify workflows" },
      { key: "workflows:delete", label: "Delete", description: "Delete workflows" },
    ],
  },
  {
    resource: "requests",
    title: "Requests",
    description: "Manage approval requests",
    permissions: [
      { key: "requests:create", label: "Create", description: "Submit requests" },
      { key: "requests:read", label: "View All", description: "View all requests" },
      { key: "requests:update", label: "Edit", description: "Edit requests" },
      { key: "requests:delete", label: "Delete", description: "Delete requests" },
    ],
  },
  {
    resource: "approvals",
    title: "Approvals",
    description: "Manage approval actions",
    permissions: [
      { key: "approvals:read", label: "View All", description: "View all approvals" },
      { key: "approvals:reassign", label: "Reassign", description: "Reassign approvals to others" },
    ],
  },
  {
    resource: "audit_logs",
    title: "Audit Logs",
    description: "Access audit trail",
    permissions: [
      { key: "audit_logs:read", label: "View", description: "View audit logs" },
      { key: "audit_logs:export", label: "Export", description: "Export audit data" },
    ],
  },
];

// =============================================================================
// COMPONENT
// =============================================================================

interface RolePermissionsEditorProps {
  initialPermissions: string[];
  onChange: (permissions: string[]) => void;
  disabled?: boolean;
}

export function RolePermissionsEditor({
  initialPermissions,
  onChange,
  disabled = false,
}: RolePermissionsEditorProps) {
  const [selectedPermissions, setSelectedPermissions] = useState<Set<string>>(
    new Set(initialPermissions)
  );

  // Notify parent of changes
  useEffect(() => {
    onChange(Array.from(selectedPermissions));
  }, [selectedPermissions, onChange]);

  // Toggle individual permission
  const togglePermission = (permissionKey: string) => {
    const newSelected = new Set(selectedPermissions);
    if (newSelected.has(permissionKey)) {
      newSelected.delete(permissionKey);
    } else {
      newSelected.add(permissionKey);
    }
    setSelectedPermissions(newSelected);
  };

  // Toggle all permissions in a group
  const toggleGroup = (group: typeof PERMISSION_GROUPS[0]) => {
    const groupKeys = group.permissions.map((p) => p.key);
    const allSelected = groupKeys.every((key) => selectedPermissions.has(key));

    const newSelected = new Set(selectedPermissions);
    if (allSelected) {
      // Deselect all in group
      groupKeys.forEach((key) => newSelected.delete(key));
    } else {
      // Select all in group
      groupKeys.forEach((key) => newSelected.add(key));
    }
    setSelectedPermissions(newSelected);
  };

  // Check if all permissions in a group are selected
  const isGroupSelected = (group: typeof PERMISSION_GROUPS[0]) => {
    return group.permissions.every((p) => selectedPermissions.has(p.key));
  };

  // Check if some (but not all) permissions in a group are selected
  const isGroupIndeterminate = (group: typeof PERMISSION_GROUPS[0]) => {
    const selected = group.permissions.filter((p) =>
      selectedPermissions.has(p.key)
    );
    return selected.length > 0 && selected.length < group.permissions.length;
  };

  return (
    <div className="space-y-4">
      {PERMISSION_GROUPS.map((group) => (
        <Card key={group.resource}>
          <CardHeader className="pb-3">
            <div className="flex items-center gap-3">
              <Checkbox
                id={`group-${group.resource}`}
                checked={isGroupSelected(group)}
                // @ts-ignore - indeterminate is valid but not typed
                indeterminate={isGroupIndeterminate(group)}
                onCheckedChange={() => toggleGroup(group)}
                disabled={disabled}
              />
              <div className="flex-1">
                <Label
                  htmlFor={`group-${group.resource}`}
                  className="text-base font-medium cursor-pointer"
                >
                  {group.title}
                </Label>
                <CardDescription>{group.description}</CardDescription>
              </div>
            </div>
          </CardHeader>
          <CardContent>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              {group.permissions.map((permission) => (
                <div
                  key={permission.key}
                  className={cn(
                    "flex items-start space-x-3 rounded-lg border p-3",
                    selectedPermissions.has(permission.key) && "border-primary bg-primary/5"
                  )}
                >
                  <Checkbox
                    id={permission.key}
                    checked={selectedPermissions.has(permission.key)}
                    onCheckedChange={() => togglePermission(permission.key)}
                    disabled={disabled}
                  />
                  <div className="space-y-1">
                    <Label
                      htmlFor={permission.key}
                      className="cursor-pointer font-medium"
                    >
                      {permission.label}
                    </Label>
                    <p className="text-xs text-muted-foreground">
                      {permission.description}
                    </p>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      ))}

      {/* Summary */}
      <div className="rounded-lg border bg-muted/50 p-4">
        <p className="text-sm">
          <span className="font-medium">{selectedPermissions.size}</span>{" "}
          permissions selected
        </p>
      </div>
    </div>
  );
}
```

---

## Form Template Builder

### components/admin/forms/form-template-builder.tsx

```tsx
// Form template builder for creating dynamic forms.
// This is a visual editor for defining form fields and their properties.
//
// Features:
// - Drag-and-drop field ordering
// - Field type selection
// - Validation rules configuration
// - Conditional field logic
// - Live preview

"use client";

import { useState, useCallback } from "react";
import {
  DndContext,
  closestCenter,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  DragEndEvent,
} from "@dnd-kit/core";
import {
  arrayMove,
  SortableContext,
  sortableKeyboardCoordinates,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Plus, Eye, Code } from "lucide-react";

import { SortableFieldItem } from "./sortable-field-item";
import { FieldConfigDialog } from "./field-config-dialog";
import { FormPreview } from "./form-preview";
import { FormField } from "@/types/form";

// =============================================================================
// FIELD TYPES
// =============================================================================

const FIELD_TYPES = [
  { type: "text", label: "Text Input", icon: "type" },
  { type: "textarea", label: "Text Area", icon: "align-left" },
  { type: "number", label: "Number", icon: "hash" },
  { type: "email", label: "Email", icon: "mail" },
  { type: "date", label: "Date", icon: "calendar" },
  { type: "datetime", label: "Date & Time", icon: "clock" },
  { type: "select", label: "Dropdown", icon: "chevron-down" },
  { type: "radio", label: "Radio Group", icon: "circle-dot" },
  { type: "checkbox", label: "Checkbox", icon: "check-square" },
  { type: "file", label: "File Upload", icon: "paperclip" },
  { type: "currency", label: "Currency", icon: "dollar-sign" },
];

// =============================================================================
// COMPONENT
// =============================================================================

interface FormTemplateBuilderProps {
  initialFields?: FormField[];
  onChange: (fields: FormField[]) => void;
}

export function FormTemplateBuilder({
  initialFields = [],
  onChange,
}: FormTemplateBuilderProps) {
  const [fields, setFields] = useState<FormField[]>(initialFields);
  const [editingField, setEditingField] = useState<FormField | null>(null);
  const [isAddingField, setIsAddingField] = useState(false);

  // DnD sensors
  const sensors = useSensors(
    useSensor(PointerSensor),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    })
  );

  // ---------------------------------------------------------------------
  // HANDLERS
  // ---------------------------------------------------------------------

  // Handle drag end for reordering
  const handleDragEnd = useCallback(
    (event: DragEndEvent) => {
      const { active, over } = event;

      if (over && active.id !== over.id) {
        const oldIndex = fields.findIndex((f) => f.name === active.id);
        const newIndex = fields.findIndex((f) => f.name === over.id);

        const newFields = arrayMove(fields, oldIndex, newIndex);
        setFields(newFields);
        onChange(newFields);
      }
    },
    [fields, onChange]
  );

  // Add new field
  const handleAddField = useCallback(
    (field: FormField) => {
      const newFields = [...fields, field];
      setFields(newFields);
      onChange(newFields);
      setIsAddingField(false);
    },
    [fields, onChange]
  );

  // Update existing field
  const handleUpdateField = useCallback(
    (updatedField: FormField) => {
      const newFields = fields.map((f) =>
        f.name === updatedField.name ? updatedField : f
      );
      setFields(newFields);
      onChange(newFields);
      setEditingField(null);
    },
    [fields, onChange]
  );

  // Delete field
  const handleDeleteField = useCallback(
    (fieldName: string) => {
      const newFields = fields.filter((f) => f.name !== fieldName);
      setFields(newFields);
      onChange(newFields);
    },
    [fields, onChange]
  );

  // Duplicate field
  const handleDuplicateField = useCallback(
    (field: FormField) => {
      const baseName = field.name.replace(/_\d+$/, "");
      const existingCount = fields.filter((f) =>
        f.name.startsWith(baseName)
      ).length;
      const newField: FormField = {
        ...field,
        name: `${baseName}_${existingCount + 1}`,
        label: `${field.label} (Copy)`,
      };
      const newFields = [...fields, newField];
      setFields(newFields);
      onChange(newFields);
    },
    [fields, onChange]
  );

  // ---------------------------------------------------------------------
  // RENDER
  // ---------------------------------------------------------------------

  return (
    <div className="space-y-6">
      <Tabs defaultValue="builder">
        <TabsList>
          <TabsTrigger value="builder">
            <Plus className="mr-2 h-4 w-4" />
            Builder
          </TabsTrigger>
          <TabsTrigger value="preview">
            <Eye className="mr-2 h-4 w-4" />
            Preview
          </TabsTrigger>
          <TabsTrigger value="json">
            <Code className="mr-2 h-4 w-4" />
            JSON
          </TabsTrigger>
        </TabsList>

        {/* Builder Tab */}
        <TabsContent value="builder" className="space-y-4">
          {/* Field type selector */}
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="text-sm">Add Field</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="flex flex-wrap gap-2">
                {FIELD_TYPES.map((fieldType) => (
                  <Button
                    key={fieldType.type}
                    variant="outline"
                    size="sm"
                    onClick={() => {
                      setEditingField({
                        name: `field_${fields.length + 1}`,
                        label: fieldType.label,
                        type: fieldType.type,
                        required: false,
                        validation: {},
                      });
                      setIsAddingField(true);
                    }}
                  >
                    {fieldType.label}
                  </Button>
                ))}
              </div>
            </CardContent>
          </Card>

          {/* Fields list */}
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">
                Form Fields ({fields.length})
              </CardTitle>
            </CardHeader>
            <CardContent>
              {fields.length === 0 ? (
                <div className="flex h-32 items-center justify-center rounded-lg border border-dashed">
                  <p className="text-sm text-muted-foreground">
                    No fields yet. Click a field type above to add one.
                  </p>
                </div>
              ) : (
                <DndContext
                  sensors={sensors}
                  collisionDetection={closestCenter}
                  onDragEnd={handleDragEnd}
                >
                  <SortableContext
                    items={fields.map((f) => f.name)}
                    strategy={verticalListSortingStrategy}
                  >
                    <div className="space-y-2">
                      {fields.map((field) => (
                        <SortableFieldItem
                          key={field.name}
                          field={field}
                          onEdit={() => setEditingField(field)}
                          onDelete={() => handleDeleteField(field.name)}
                          onDuplicate={() => handleDuplicateField(field)}
                        />
                      ))}
                    </div>
                  </SortableContext>
                </DndContext>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* Preview Tab */}
        <TabsContent value="preview">
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">Form Preview</CardTitle>
            </CardHeader>
            <CardContent>
              <FormPreview fields={fields} />
            </CardContent>
          </Card>
        </TabsContent>

        {/* JSON Tab */}
        <TabsContent value="json">
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">JSON Schema</CardTitle>
            </CardHeader>
            <CardContent>
              <pre className="max-h-96 overflow-auto rounded-lg bg-muted p-4 text-xs">
                {JSON.stringify(fields, null, 2)}
              </pre>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      {/* Field configuration dialog */}
      <FieldConfigDialog
        field={editingField}
        open={editingField !== null}
        onOpenChange={(open) => {
          if (!open) {
            setEditingField(null);
            setIsAddingField(false);
          }
        }}
        onSave={isAddingField ? handleAddField : handleUpdateField}
        existingFieldNames={fields.map((f) => f.name)}
        isNew={isAddingField}
      />
    </div>
  );
}
```

---

## Workflow Builder

### components/admin/workflows/workflow-step-editor.tsx

```tsx
// Workflow step editor for configuring approval steps.
// Allows administrators to define sequential and parallel approval steps.
//
// Features:
// - Add/remove approval steps
// - Configure approver type (specific user, role, manager, etc.)
// - Set step conditions
// - Define parallel vs sequential processing

"use client";

import { useState } from "react";
import { Plus, Trash2, GripVertical, Users, User, Building, UserCog } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";

import { WorkflowStep, ApproverConfig } from "@/types/workflow";

// =============================================================================
// APPROVER TYPES
// =============================================================================

const APPROVER_TYPES = [
  {
    value: "specific_user",
    label: "Specific User",
    icon: User,
    description: "A specific user must approve",
  },
  {
    value: "role",
    label: "Role",
    icon: Users,
    description: "Any user with this role can approve",
  },
  {
    value: "requester_manager",
    label: "Requester's Manager",
    icon: UserCog,
    description: "The requester's direct manager",
  },
  {
    value: "department_head",
    label: "Department Head",
    icon: Building,
    description: "The head of the requester's department",
  },
  {
    value: "dynamic",
    label: "Dynamic (Form Field)",
    icon: UserCog,
    description: "Determined by a form field value",
  },
];

// =============================================================================
// COMPONENT
// =============================================================================

interface WorkflowStepEditorProps {
  steps: WorkflowStep[];
  onChange: (steps: WorkflowStep[]) => void;
  users: { id: number; name: string }[];
  roles: { id: number; name: string }[];
  formFields: { name: string; label: string }[];
}

export function WorkflowStepEditor({
  steps,
  onChange,
  users,
  roles,
  formFields,
}: WorkflowStepEditorProps) {
  // Add new step
  const handleAddStep = () => {
    const newStep: WorkflowStep = {
      step_number: steps.length + 1,
      name: `Step ${steps.length + 1}`,
      description: "",
      approver: {
        type: "specific_user",
      },
      is_parallel: false,
      timeout_hours: 72,
    };
    onChange([...steps, newStep]);
  };

  // Update step
  const handleUpdateStep = (index: number, updates: Partial<WorkflowStep>) => {
    const newSteps = steps.map((step, i) =>
      i === index ? { ...step, ...updates } : step
    );
    onChange(newSteps);
  };

  // Delete step
  const handleDeleteStep = (index: number) => {
    const newSteps = steps
      .filter((_, i) => i !== index)
      .map((step, i) => ({ ...step, step_number: i + 1 }));
    onChange(newSteps);
  };

  // Update approver config
  const handleUpdateApprover = (
    stepIndex: number,
    approverUpdates: Partial<ApproverConfig>
  ) => {
    const step = steps[stepIndex];
    handleUpdateStep(stepIndex, {
      approver: { ...step.approver, ...approverUpdates },
    });
  };

  return (
    <div className="space-y-4">
      {/* Steps list */}
      {steps.map((step, index) => (
        <Card key={index}>
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="flex h-8 w-8 items-center justify-center rounded-full bg-primary text-primary-foreground text-sm font-medium">
                  {step.step_number}
                </div>
                <div>
                  <Input
                    value={step.name}
                    onChange={(e) =>
                      handleUpdateStep(index, { name: e.target.value })
                    }
                    className="h-7 text-base font-medium"
                    placeholder="Step name"
                  />
                </div>
              </div>
              <Button
                variant="ghost"
                size="icon"
                onClick={() => handleDeleteStep(index)}
              >
                <Trash2 className="h-4 w-4" />
              </Button>
            </div>
          </CardHeader>
          <CardContent className="space-y-4">
            {/* Step description */}
            <div className="space-y-2">
              <Label>Description (optional)</Label>
              <Textarea
                value={step.description || ""}
                onChange={(e) =>
                  handleUpdateStep(index, { description: e.target.value })
                }
                placeholder="Describe what this approval step is for..."
                rows={2}
              />
            </div>

            <Separator />

            {/* Approver configuration */}
            <div className="space-y-4">
              <Label>Who should approve?</Label>

              {/* Approver type selector */}
              <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                {APPROVER_TYPES.map((type) => {
                  const Icon = type.icon;
                  const isSelected = step.approver.type === type.value;

                  return (
                    <div
                      key={type.value}
                      className={`cursor-pointer rounded-lg border p-3 transition-colors ${
                        isSelected
                          ? "border-primary bg-primary/5"
                          : "hover:border-muted-foreground/50"
                      }`}
                      onClick={() =>
                        handleUpdateApprover(index, { type: type.value as any })
                      }
                    >
                      <div className="flex items-center gap-2">
                        <Icon className="h-4 w-4" />
                        <span className="text-sm font-medium">{type.label}</span>
                      </div>
                      <p className="mt-1 text-xs text-muted-foreground">
                        {type.description}
                      </p>
                    </div>
                  );
                })}
              </div>

              {/* Type-specific configuration */}
              {step.approver.type === "specific_user" && (
                <div className="space-y-2">
                  <Label>Select User</Label>
                  <Select
                    value={step.approver.user_id?.toString() || ""}
                    onValueChange={(value) =>
                      handleUpdateApprover(index, { user_id: parseInt(value) })
                    }
                  >
                    <SelectTrigger>
                      <SelectValue placeholder="Choose a user" />
                    </SelectTrigger>
                    <SelectContent>
                      {users.map((user) => (
                        <SelectItem key={user.id} value={user.id.toString()}>
                          {user.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              )}

              {step.approver.type === "role" && (
                <div className="space-y-2">
                  <Label>Select Role</Label>
                  <Select
                    value={step.approver.role_id?.toString() || ""}
                    onValueChange={(value) =>
                      handleUpdateApprover(index, { role_id: parseInt(value) })
                    }
                  >
                    <SelectTrigger>
                      <SelectValue placeholder="Choose a role" />
                    </SelectTrigger>
                    <SelectContent>
                      {roles.map((role) => (
                        <SelectItem key={role.id} value={role.id.toString()}>
                          {role.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              )}

              {step.approver.type === "dynamic" && (
                <div className="space-y-2">
                  <Label>Form Field</Label>
                  <Select
                    value={step.approver.field_name || ""}
                    onValueChange={(value) =>
                      handleUpdateApprover(index, { field_name: value })
                    }
                  >
                    <SelectTrigger>
                      <SelectValue placeholder="Select form field" />
                    </SelectTrigger>
                    <SelectContent>
                      {formFields.map((field) => (
                        <SelectItem key={field.name} value={field.name}>
                          {field.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <p className="text-xs text-muted-foreground">
                    The field value should contain a user ID
                  </p>
                </div>
              )}
            </div>

            <Separator />

            {/* Step options */}
            <div className="flex flex-wrap gap-6">
              {/* Parallel approval */}
              <div className="flex items-center space-x-2">
                <Switch
                  id={`parallel-${index}`}
                  checked={step.is_parallel}
                  onCheckedChange={(checked) =>
                    handleUpdateStep(index, { is_parallel: checked })
                  }
                />
                <Label htmlFor={`parallel-${index}`}>
                  Allow parallel approval
                </Label>
              </div>

              {/* Timeout */}
              <div className="flex items-center gap-2">
                <Label htmlFor={`timeout-${index}`}>Timeout:</Label>
                <Input
                  id={`timeout-${index}`}
                  type="number"
                  className="w-20"
                  value={step.timeout_hours || 72}
                  onChange={(e) =>
                    handleUpdateStep(index, {
                      timeout_hours: parseInt(e.target.value) || 72,
                    })
                  }
                />
                <span className="text-sm text-muted-foreground">hours</span>
              </div>
            </div>

            {/* Step conditions (optional) */}
            {index > 0 && (
              <>
                <Separator />
                <div className="space-y-2">
                  <Label>Condition (optional)</Label>
                  <p className="text-xs text-muted-foreground">
                    Only execute this step if the condition is met
                  </p>
                  <div className="flex gap-2">
                    <Select
                      value={step.condition?.field || ""}
                      onValueChange={(value) =>
                        handleUpdateStep(index, {
                          condition: {
                            ...step.condition,
                            field: value,
                            operator: step.condition?.operator || "equals",
                          },
                        })
                      }
                    >
                      <SelectTrigger className="w-40">
                        <SelectValue placeholder="Field" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="">No condition</SelectItem>
                        {formFields.map((field) => (
                          <SelectItem key={field.name} value={field.name}>
                            {field.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>

                    {step.condition?.field && (
                      <>
                        <Select
                          value={step.condition.operator}
                          onValueChange={(value) =>
                            handleUpdateStep(index, {
                              condition: {
                                ...step.condition!,
                                operator: value as any,
                              },
                            })
                          }
                        >
                          <SelectTrigger className="w-32">
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            <SelectItem value="equals">equals</SelectItem>
                            <SelectItem value="not_equals">not equals</SelectItem>
                            <SelectItem value="greater_than">greater than</SelectItem>
                            <SelectItem value="less_than">less than</SelectItem>
                            <SelectItem value="contains">contains</SelectItem>
                          </SelectContent>
                        </Select>

                        <Input
                          placeholder="Value"
                          value={step.condition.value?.toString() || ""}
                          onChange={(e) =>
                            handleUpdateStep(index, {
                              condition: {
                                ...step.condition!,
                                value: e.target.value,
                              },
                            })
                          }
                          className="flex-1"
                        />
                      </>
                    )}
                  </div>
                </div>
              </>
            )}
          </CardContent>
        </Card>
      ))}

      {/* Add step button */}
      <Button onClick={handleAddStep} variant="outline" className="w-full">
        <Plus className="mr-2 h-4 w-4" />
        Add Approval Step
      </Button>

      {/* Visual workflow preview */}
      {steps.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Workflow Preview</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="flex items-center gap-2 overflow-x-auto pb-2">
              <Badge variant="outline">Start</Badge>
              {steps.map((step, index) => (
                <div key={index} className="flex items-center gap-2">
                  <div className="h-px w-8 bg-border" />
                  <Badge>
                    {step.step_number}. {step.name}
                  </Badge>
                </div>
              ))}
              <div className="h-px w-8 bg-border" />
              <Badge variant="outline">End</Badge>
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
```

---

## Common Mid-Level Mistakes

### 1. Not Checking Permissions in UI

```tsx
// ❌ WRONG: Showing actions without permission check
function UserActions({ user }) {
  return (
    <Button onClick={() => deleteUser(user.id)}>
      Delete
    </Button>
  );
}

// ✅ CORRECT: Check permissions before showing actions
function UserActions({ user }) {
  const canDelete = usePermission("users:delete");

  return (
    canDelete && (
      <Button onClick={() => deleteUser(user.id)}>
        Delete
      </Button>
    )
  );
}
```

### 2. Missing Loading States

```tsx
// ❌ WRONG: No feedback during async operations
function SaveButton({ onSave }) {
  return <Button onClick={onSave}>Save</Button>;
}

// ✅ CORRECT: Show loading state
function SaveButton({ onSave, isLoading }) {
  return (
    <Button onClick={onSave} disabled={isLoading}>
      {isLoading ? (
        <>
          <Loader2 className="mr-2 h-4 w-4 animate-spin" />
          Saving...
        </>
      ) : (
        "Save"
      )}
    </Button>
  );
}
```

### 3. Not Confirming Destructive Actions

```tsx
// ❌ WRONG: Immediate deletion without confirmation
<Button onClick={() => deleteUser(user.id)}>Delete</Button>

// ✅ CORRECT: Confirm before destructive action
<AlertDialog>
  <AlertDialogTrigger asChild>
    <Button variant="destructive">Delete</Button>
  </AlertDialogTrigger>
  <AlertDialogContent>
    <AlertDialogHeader>
      <AlertDialogTitle>Are you sure?</AlertDialogTitle>
      <AlertDialogDescription>
        This action cannot be undone.
      </AlertDialogDescription>
    </AlertDialogHeader>
    <AlertDialogFooter>
      <AlertDialogCancel>Cancel</AlertDialogCancel>
      <AlertDialogAction onClick={() => deleteUser(user.id)}>
        Delete
      </AlertDialogAction>
    </AlertDialogFooter>
  </AlertDialogContent>
</AlertDialog>
```

---

## Next Steps

Proceed to **[14-FRONTEND-REQUEST-FORMS.md](./14-FRONTEND-REQUEST-FORMS.md)** for the request submission form implementation.
