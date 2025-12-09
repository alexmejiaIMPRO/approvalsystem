# 15. Frontend Approval Dashboard

## Why This Matters (Senior Perspective)

The approval dashboard is the primary interface for approvers. A senior developer understands that effective approval interfaces need:

1. **Quick Decision Making**: Surface critical information immediately
2. **Bulk Operations**: Allow processing multiple similar requests efficiently
3. **Context Preservation**: Show enough context without requiring navigation away
4. **Mobile Responsiveness**: Approvers may need to act on the go

This module implements the approver-facing dashboard for managing pending approvals.

---

## Dashboard Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                       APPROVAL DASHBOARD LAYOUT                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    STATS BAR                                         │   │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐                │   │
│  │  │ Pending │  │ Overdue │  │ Approved│  │ Rejected│                │   │
│  │  │   12    │  │    3    │  │   45    │  │    2    │                │   │
│  │  └─────────┘  └─────────┘  └─────────┘  └─────────┘                │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│  ┌──────────────────────────┐  ┌────────────────────────────────────────┐  │
│  │     FILTER PANEL         │  │         APPROVAL LIST                  │  │
│  │  ┌──────────────────┐   │  │  ┌──────────────────────────────────┐  │  │
│  │  │ Status           │   │  │  │  Pending Approval Card           │  │  │
│  │  │ ○ Pending        │   │  │  │  ├── Request Title               │  │  │
│  │  │ ○ All            │   │  │  │  ├── Requester Info              │  │  │
│  │  └──────────────────┘   │  │  │  ├── Priority Badge              │  │  │
│  │  ┌──────────────────┐   │  │  │  ├── Time Remaining              │  │  │
│  │  │ Request Type     │   │  │  │  └── Quick Actions               │  │  │
│  │  │ □ Vacation       │   │  │  └──────────────────────────────────┘  │  │
│  │  │ □ Expense        │   │  │  ┌──────────────────────────────────┐  │  │
│  │  │ □ Equipment      │   │  │  │  Pending Approval Card           │  │  │
│  │  └──────────────────┘   │  │  │  ...                             │  │  │
│  │  ┌──────────────────┐   │  │  └──────────────────────────────────┘  │  │
│  │  │ Priority         │   │  │                                        │  │
│  │  │ □ Urgent         │   │  │                                        │  │
│  │  │ □ High           │   │  │                                        │  │
│  │  └──────────────────┘   │  │                                        │  │
│  └──────────────────────────┘  └────────────────────────────────────────┘  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Main Dashboard Page

### app/(dashboard)/approvals/page.tsx

```tsx
// Approval dashboard page.
// Main interface for approvers to view and act on pending approvals.

import { Suspense } from "react";
import { Metadata } from "next";

import { ApprovalStats } from "@/components/approvals/approval-stats";
import { ApprovalList } from "@/components/approvals/approval-list";
import { ApprovalFilters } from "@/components/approvals/approval-filters";
import { StatsSkeleton, TableSkeleton } from "@/components/ui/skeletons";

export const metadata: Metadata = {
  title: "Approvals | Dashboard",
  description: "Manage your pending approvals",
};

interface ApprovalsPageProps {
  searchParams: {
    status?: string;
    form_template_id?: string;
    priority?: string;
    sort_by?: string;
    page?: string;
  };
}

export default function ApprovalsPage({ searchParams }: ApprovalsPageProps) {
  return (
    <div className="space-y-6">
      {/* Page header */}
      <div>
        <h1 className="text-2xl font-bold">Approvals</h1>
        <p className="text-muted-foreground">
          Review and process requests awaiting your approval
        </p>
      </div>

      {/* Stats bar */}
      <Suspense fallback={<StatsSkeleton />}>
        <ApprovalStats />
      </Suspense>

      {/* Filters */}
      <ApprovalFilters />

      {/* Approval list */}
      <Suspense fallback={<TableSkeleton columns={5} rows={5} />}>
        <ApprovalList searchParams={searchParams} />
      </Suspense>
    </div>
  );
}
```

---

## Approval Stats Component

### components/approvals/approval-stats.tsx

```tsx
// Approval statistics cards.
// Shows quick metrics for the current user's approvals.

import { Clock, CheckCircle, XCircle, AlertTriangle } from "lucide-react";
import { Card, CardContent } from "@/components/ui/card";
import { apiClient } from "@/lib/api-client";

interface Stats {
  pending: number;
  overdue: number;
  approved_this_week: number;
  rejected_this_week: number;
  avg_response_time: number; // in seconds
}

async function getStats(): Promise<Stats> {
  return apiClient.get<Stats>("/approvals/stats");
}

export async function ApprovalStats() {
  const stats = await getStats();

  // Format average response time
  const formatDuration = (seconds: number): string => {
    if (seconds < 3600) {
      return `${Math.round(seconds / 60)} min`;
    }
    if (seconds < 86400) {
      return `${Math.round(seconds / 3600)} hrs`;
    }
    return `${Math.round(seconds / 86400)} days`;
  };

  return (
    <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
      {/* Pending */}
      <Card>
        <CardContent className="pt-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-muted-foreground">
                Pending
              </p>
              <p className="text-3xl font-bold">{stats.pending}</p>
            </div>
            <div className="rounded-full bg-yellow-100 p-3">
              <Clock className="h-6 w-6 text-yellow-600" />
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Overdue */}
      <Card className={stats.overdue > 0 ? "border-red-200 bg-red-50" : ""}>
        <CardContent className="pt-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-muted-foreground">
                Overdue
              </p>
              <p className={`text-3xl font-bold ${stats.overdue > 0 ? "text-red-600" : ""}`}>
                {stats.overdue}
              </p>
            </div>
            <div className={`rounded-full p-3 ${stats.overdue > 0 ? "bg-red-100" : "bg-gray-100"}`}>
              <AlertTriangle className={`h-6 w-6 ${stats.overdue > 0 ? "text-red-600" : "text-gray-400"}`} />
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Approved this week */}
      <Card>
        <CardContent className="pt-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-muted-foreground">
                Approved (7d)
              </p>
              <p className="text-3xl font-bold text-green-600">
                {stats.approved_this_week}
              </p>
            </div>
            <div className="rounded-full bg-green-100 p-3">
              <CheckCircle className="h-6 w-6 text-green-600" />
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Rejected this week */}
      <Card>
        <CardContent className="pt-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-muted-foreground">
                Rejected (7d)
              </p>
              <p className="text-3xl font-bold">{stats.rejected_this_week}</p>
            </div>
            <div className="rounded-full bg-gray-100 p-3">
              <XCircle className="h-6 w-6 text-gray-600" />
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
```

---

## Approval List Component

### components/approvals/approval-list.tsx

```tsx
// Approval list with server-side data fetching.

import { apiClient } from "@/lib/api-client";
import { ApprovalListClient } from "./approval-list-client";

interface SearchParams {
  status?: string;
  form_template_id?: string;
  priority?: string;
  sort_by?: string;
  page?: string;
}

interface ApprovalListProps {
  searchParams: SearchParams;
}

export async function ApprovalList({ searchParams }: ApprovalListProps) {
  // Build query string
  const queryParams = new URLSearchParams();

  if (searchParams.form_template_id) {
    queryParams.set("form_template_id", searchParams.form_template_id);
  }
  if (searchParams.priority) {
    queryParams.set("priority", searchParams.priority);
  }
  if (searchParams.sort_by) {
    queryParams.set("sort_by", searchParams.sort_by);
  }
  if (searchParams.page) {
    queryParams.set("page", searchParams.page);
  }

  // Determine which endpoint to use
  const endpoint = searchParams.status === "history"
    ? "/approvals/history"
    : "/approvals/pending";

  const response = await apiClient.get<ApprovalListResponse>(
    `${endpoint}?${queryParams.toString()}`
  );

  return (
    <ApprovalListClient
      initialData={response}
      showHistory={searchParams.status === "history"}
    />
  );
}

interface ApprovalListResponse {
  approvals: Approval[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

interface Approval {
  id: number;
  request_id: number;
  step_number: number;
  step_name: string;
  status: string;
  decision?: string;
  comments?: string;
  assigned_at: string;
  responded_at?: string;
  due_at?: string;
  is_overdue: boolean;
  days_until_due?: number;
  request: {
    id: number;
    title: string;
    priority: string;
    form_data: Record<string, unknown>;
    requester: {
      id: number;
      first_name: string;
      last_name: string;
      email: string;
    };
    form_template: {
      id: number;
      name: string;
      category: string;
    };
    created_at: string;
  };
}
```

### components/approvals/approval-list-client.tsx

```tsx
// Client component for approval list with interactive features.

"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useMutation } from "@tanstack/react-query";
import { formatDistanceToNow } from "date-fns";
import {
  Check,
  X,
  Eye,
  MoreHorizontal,
  Clock,
  AlertTriangle,
  ChevronDown,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Checkbox } from "@/components/ui/checkbox";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { Pagination } from "@/components/ui/pagination";
import { useToast } from "@/components/ui/use-toast";

import { ApprovalDialog } from "./approval-dialog";
import { apiClient } from "@/lib/api-client";
import { cn } from "@/lib/utils";

// =============================================================================
// TYPES
// =============================================================================

interface Approval {
  id: number;
  request_id: number;
  step_number: number;
  step_name: string;
  status: string;
  decision?: string;
  comments?: string;
  assigned_at: string;
  responded_at?: string;
  due_at?: string;
  is_overdue: boolean;
  days_until_due?: number;
  request: {
    id: number;
    title: string;
    priority: string;
    form_data: Record<string, unknown>;
    requester: {
      id: number;
      first_name: string;
      last_name: string;
      email: string;
    };
    form_template: {
      id: number;
      name: string;
      category: string;
    };
    created_at: string;
  };
}

interface ApprovalListResponse {
  approvals: Approval[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

interface ApprovalListClientProps {
  initialData: ApprovalListResponse;
  showHistory?: boolean;
}

// =============================================================================
// COMPONENT
// =============================================================================

export function ApprovalListClient({
  initialData,
  showHistory = false,
}: ApprovalListClientProps) {
  const router = useRouter();
  const { toast } = useToast();

  // Selection state for bulk actions
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());

  // Dialog state
  const [dialogApproval, setDialogApproval] = useState<Approval | null>(null);
  const [dialogAction, setDialogAction] = useState<"approve" | "reject" | "view">("view");

  // Expanded cards (for showing details)
  const [expandedIds, setExpandedIds] = useState<Set<number>>(new Set());

  // ---------------------------------------------------------------------
  // MUTATIONS
  // ---------------------------------------------------------------------

  const decideMutation = useMutation({
    mutationFn: async ({
      approvalId,
      decision,
      comments,
    }: {
      approvalId: number;
      decision: string;
      comments: string;
    }) => {
      return apiClient.post(`/approvals/${approvalId}/decide`, {
        decision,
        comments,
      });
    },
    onSuccess: (_, variables) => {
      toast({
        title: `Request ${variables.decision === "approve" ? "approved" : "rejected"}`,
      });
      router.refresh();
      setDialogApproval(null);
    },
    onError: () => {
      toast({
        title: "Failed to process decision",
        variant: "destructive",
      });
    },
  });

  const bulkApproveMutation = useMutation({
    mutationFn: async (approvalIds: number[]) => {
      return apiClient.post("/approvals/bulk-approve", {
        approval_ids: approvalIds,
        comments: "Bulk approved",
      });
    },
    onSuccess: (response: { success_ids: number[]; error_count: number }) => {
      toast({
        title: `${response.success_ids.length} requests approved`,
        description:
          response.error_count > 0
            ? `${response.error_count} failed`
            : undefined,
      });
      router.refresh();
      setSelectedIds(new Set());
    },
  });

  // ---------------------------------------------------------------------
  // HANDLERS
  // ---------------------------------------------------------------------

  const handleSelectAll = (checked: boolean) => {
    if (checked) {
      setSelectedIds(new Set(initialData.approvals.map((a) => a.id)));
    } else {
      setSelectedIds(new Set());
    }
  };

  const handleSelect = (id: number, checked: boolean) => {
    const newSelected = new Set(selectedIds);
    if (checked) {
      newSelected.add(id);
    } else {
      newSelected.delete(id);
    }
    setSelectedIds(newSelected);
  };

  const handleToggleExpand = (id: number) => {
    const newExpanded = new Set(expandedIds);
    if (newExpanded.has(id)) {
      newExpanded.delete(id);
    } else {
      newExpanded.add(id);
    }
    setExpandedIds(newExpanded);
  };

  const handleQuickApprove = (approval: Approval) => {
    decideMutation.mutate({
      approvalId: approval.id,
      decision: "approve",
      comments: "",
    });
  };

  const handleBulkApprove = () => {
    bulkApproveMutation.mutate(Array.from(selectedIds));
  };

  // ---------------------------------------------------------------------
  // RENDER
  // ---------------------------------------------------------------------

  const allSelected =
    initialData.approvals.length > 0 &&
    initialData.approvals.every((a) => selectedIds.has(a.id));

  return (
    <div className="space-y-4">
      {/* Bulk actions bar */}
      {!showHistory && selectedIds.size > 0 && (
        <Card className="bg-primary/5 border-primary">
          <CardContent className="py-3">
            <div className="flex items-center justify-between">
              <span className="text-sm font-medium">
                {selectedIds.size} selected
              </span>
              <div className="flex gap-2">
                <Button
                  size="sm"
                  onClick={handleBulkApprove}
                  disabled={bulkApproveMutation.isPending}
                >
                  <Check className="mr-2 h-4 w-4" />
                  Approve All
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setSelectedIds(new Set())}
                >
                  Clear
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Empty state */}
      {initialData.approvals.length === 0 ? (
        <Card>
          <CardContent className="py-12 text-center">
            <Clock className="mx-auto h-12 w-12 text-muted-foreground" />
            <h3 className="mt-4 text-lg font-medium">No pending approvals</h3>
            <p className="mt-2 text-sm text-muted-foreground">
              {showHistory
                ? "You haven't processed any approvals yet."
                : "You're all caught up! No requests need your approval."}
            </p>
          </CardContent>
        </Card>
      ) : (
        <>
          {/* Select all header */}
          {!showHistory && (
            <div className="flex items-center gap-3 px-2">
              <Checkbox
                checked={allSelected}
                onCheckedChange={handleSelectAll}
                aria-label="Select all"
              />
              <span className="text-sm text-muted-foreground">
                Select all ({initialData.approvals.length})
              </span>
            </div>
          )}

          {/* Approval cards */}
          <div className="space-y-3">
            {initialData.approvals.map((approval) => (
              <ApprovalCard
                key={approval.id}
                approval={approval}
                isSelected={selectedIds.has(approval.id)}
                isExpanded={expandedIds.has(approval.id)}
                showHistory={showHistory}
                onSelect={(checked) => handleSelect(approval.id, checked)}
                onToggleExpand={() => handleToggleExpand(approval.id)}
                onQuickApprove={() => handleQuickApprove(approval)}
                onApprove={() => {
                  setDialogApproval(approval);
                  setDialogAction("approve");
                }}
                onReject={() => {
                  setDialogApproval(approval);
                  setDialogAction("reject");
                }}
                onView={() => {
                  setDialogApproval(approval);
                  setDialogAction("view");
                }}
              />
            ))}
          </div>

          {/* Pagination */}
          <Pagination
            currentPage={initialData.page}
            totalPages={initialData.total_pages}
            totalItems={initialData.total}
            pageSize={initialData.page_size}
          />
        </>
      )}

      {/* Approval dialog */}
      <ApprovalDialog
        approval={dialogApproval}
        action={dialogAction}
        open={dialogApproval !== null}
        onOpenChange={(open) => {
          if (!open) setDialogApproval(null);
        }}
        onDecide={(decision, comments) => {
          if (dialogApproval) {
            decideMutation.mutate({
              approvalId: dialogApproval.id,
              decision,
              comments,
            });
          }
        }}
        isLoading={decideMutation.isPending}
      />
    </div>
  );
}

// =============================================================================
// APPROVAL CARD
// =============================================================================

interface ApprovalCardProps {
  approval: Approval;
  isSelected: boolean;
  isExpanded: boolean;
  showHistory: boolean;
  onSelect: (checked: boolean) => void;
  onToggleExpand: () => void;
  onQuickApprove: () => void;
  onApprove: () => void;
  onReject: () => void;
  onView: () => void;
}

function ApprovalCard({
  approval,
  isSelected,
  isExpanded,
  showHistory,
  onSelect,
  onToggleExpand,
  onQuickApprove,
  onApprove,
  onReject,
  onView,
}: ApprovalCardProps) {
  const request = approval.request;

  // Priority badge styling
  const priorityStyles: Record<string, string> = {
    urgent: "bg-red-100 text-red-800 border-red-200",
    high: "bg-orange-100 text-orange-800 border-orange-200",
    normal: "bg-blue-100 text-blue-800 border-blue-200",
    low: "bg-gray-100 text-gray-800 border-gray-200",
  };

  // Status badge for history view
  const statusStyles: Record<string, string> = {
    approved: "bg-green-100 text-green-800",
    rejected: "bg-red-100 text-red-800",
  };

  return (
    <Collapsible open={isExpanded} onOpenChange={onToggleExpand}>
      <Card className={cn(isSelected && "border-primary ring-1 ring-primary")}>
        <CardHeader className="pb-3">
          <div className="flex items-start gap-3">
            {/* Selection checkbox (pending only) */}
            {!showHistory && (
              <Checkbox
                checked={isSelected}
                onCheckedChange={onSelect}
                className="mt-1"
              />
            )}

            {/* Main content */}
            <div className="flex-1 min-w-0">
              <div className="flex items-start justify-between gap-4">
                <div className="min-w-0">
                  {/* Title and request type */}
                  <h3 className="font-medium truncate">{request.title}</h3>
                  <div className="flex items-center gap-2 mt-1 text-sm text-muted-foreground">
                    <span>{request.form_template.name}</span>
                    <span>•</span>
                    <span>
                      {request.requester.first_name} {request.requester.last_name}
                    </span>
                  </div>
                </div>

                {/* Priority and time badges */}
                <div className="flex items-center gap-2 flex-shrink-0">
                  {/* Status badge (history) */}
                  {showHistory && approval.decision && (
                    <Badge className={statusStyles[approval.decision]}>
                      {approval.decision}
                    </Badge>
                  )}

                  {/* Priority badge */}
                  <Badge variant="outline" className={priorityStyles[request.priority]}>
                    {request.priority}
                  </Badge>

                  {/* Time indicator */}
                  {!showHistory && (
                    <div
                      className={cn(
                        "flex items-center gap-1 text-sm",
                        approval.is_overdue ? "text-red-600" : "text-muted-foreground"
                      )}
                    >
                      {approval.is_overdue ? (
                        <AlertTriangle className="h-4 w-4" />
                      ) : (
                        <Clock className="h-4 w-4" />
                      )}
                      <span>
                        {approval.is_overdue
                          ? "Overdue"
                          : approval.days_until_due !== undefined
                          ? `${approval.days_until_due}d left`
                          : formatDistanceToNow(new Date(approval.assigned_at), {
                              addSuffix: true,
                            })}
                      </span>
                    </div>
                  )}
                </div>
              </div>
            </div>

            {/* Actions */}
            <div className="flex items-center gap-1">
              {!showHistory && (
                <>
                  <Button
                    size="sm"
                    variant="ghost"
                    className="text-green-600 hover:text-green-700 hover:bg-green-50"
                    onClick={onQuickApprove}
                  >
                    <Check className="h-4 w-4" />
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    className="text-red-600 hover:text-red-700 hover:bg-red-50"
                    onClick={onReject}
                  >
                    <X className="h-4 w-4" />
                  </Button>
                </>
              )}

              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button size="sm" variant="ghost">
                    <MoreHorizontal className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onClick={onView}>
                    <Eye className="mr-2 h-4 w-4" />
                    View Details
                  </DropdownMenuItem>
                  {!showHistory && (
                    <>
                      <DropdownMenuItem onClick={onApprove}>
                        <Check className="mr-2 h-4 w-4" />
                        Approve with Comment
                      </DropdownMenuItem>
                      <DropdownMenuItem onClick={onReject}>
                        <X className="mr-2 h-4 w-4" />
                        Reject
                      </DropdownMenuItem>
                    </>
                  )}
                </DropdownMenuContent>
              </DropdownMenu>

              <CollapsibleTrigger asChild>
                <Button size="sm" variant="ghost">
                  <ChevronDown
                    className={cn(
                      "h-4 w-4 transition-transform",
                      isExpanded && "rotate-180"
                    )}
                  />
                </Button>
              </CollapsibleTrigger>
            </div>
          </div>
        </CardHeader>

        {/* Expandable details */}
        <CollapsibleContent>
          <CardContent className="pt-0 border-t">
            <div className="pt-4 space-y-4">
              {/* Step info */}
              <div className="text-sm">
                <span className="text-muted-foreground">Approval Step:</span>{" "}
                <span className="font-medium">{approval.step_name}</span>
                <span className="text-muted-foreground ml-2">
                  (Step {approval.step_number})
                </span>
              </div>

              {/* Form data preview */}
              <div className="rounded-lg bg-muted/50 p-4">
                <h4 className="text-sm font-medium mb-3">Request Details</h4>
                <dl className="grid gap-2 text-sm">
                  {Object.entries(request.form_data).slice(0, 5).map(([key, value]) => (
                    <div key={key} className="flex gap-2">
                      <dt className="text-muted-foreground capitalize min-w-[120px]">
                        {key.replace(/_/g, " ")}:
                      </dt>
                      <dd className="font-medium">
                        {formatValue(value)}
                      </dd>
                    </div>
                  ))}
                  {Object.keys(request.form_data).length > 5 && (
                    <div className="text-muted-foreground">
                      +{Object.keys(request.form_data).length - 5} more fields
                    </div>
                  )}
                </dl>
              </div>

              {/* History view: show decision and comments */}
              {showHistory && approval.comments && (
                <div className="rounded-lg bg-muted/50 p-4">
                  <h4 className="text-sm font-medium mb-2">Your Comments</h4>
                  <p className="text-sm">{approval.comments}</p>
                </div>
              )}

              {/* Action buttons for expanded view */}
              {!showHistory && (
                <div className="flex gap-2">
                  <Button className="flex-1" onClick={onApprove}>
                    <Check className="mr-2 h-4 w-4" />
                    Approve
                  </Button>
                  <Button variant="destructive" className="flex-1" onClick={onReject}>
                    <X className="mr-2 h-4 w-4" />
                    Reject
                  </Button>
                </div>
              )}
            </div>
          </CardContent>
        </CollapsibleContent>
      </Card>
    </Collapsible>
  );
}

// Helper to format values for display
function formatValue(value: unknown): string {
  if (value === null || value === undefined) return "-";
  if (typeof value === "boolean") return value ? "Yes" : "No";
  if (Array.isArray(value)) return value.join(", ");
  if (value instanceof Date) return value.toLocaleDateString();
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}
```

---

## Approval Dialog Component

### components/approvals/approval-dialog.tsx

```tsx
// Approval dialog for detailed view and decision making.
// Shows full request details and allows approve/reject with comments.

"use client";

import { useState } from "react";
import { Check, X, Loader2 } from "lucide-react";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import { ScrollArea } from "@/components/ui/scroll-area";

import { formatDate } from "@/lib/utils";

// =============================================================================
// TYPES
// =============================================================================

interface Approval {
  id: number;
  request_id: number;
  step_number: number;
  step_name: string;
  status: string;
  due_at?: string;
  is_overdue: boolean;
  request: {
    id: number;
    title: string;
    priority: string;
    notes?: string;
    form_data: Record<string, unknown>;
    requester: {
      id: number;
      first_name: string;
      last_name: string;
      email: string;
    };
    form_template: {
      id: number;
      name: string;
      category: string;
    };
    created_at: string;
  };
}

interface ApprovalDialogProps {
  approval: Approval | null;
  action: "approve" | "reject" | "view";
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDecide: (decision: string, comments: string) => void;
  isLoading?: boolean;
}

// =============================================================================
// COMPONENT
// =============================================================================

export function ApprovalDialog({
  approval,
  action,
  open,
  onOpenChange,
  onDecide,
  isLoading,
}: ApprovalDialogProps) {
  const [comments, setComments] = useState("");

  if (!approval) return null;

  const request = approval.request;

  const handleDecide = (decision: string) => {
    onDecide(decision, comments);
    setComments(""); // Reset for next use
  };

  const isViewOnly = action === "view";
  const requiresComment = action === "reject";

  const priorityColors: Record<string, string> = {
    urgent: "bg-red-100 text-red-800",
    high: "bg-orange-100 text-orange-800",
    normal: "bg-blue-100 text-blue-800",
    low: "bg-gray-100 text-gray-800",
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl max-h-[90vh]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            {request.title}
            <Badge className={priorityColors[request.priority]}>
              {request.priority}
            </Badge>
          </DialogTitle>
          <DialogDescription>
            {request.form_template.name} • Submitted by{" "}
            {request.requester.first_name} {request.requester.last_name}
          </DialogDescription>
        </DialogHeader>

        <ScrollArea className="max-h-[50vh]">
          <div className="space-y-6 pr-4">
            {/* Request metadata */}
            <div className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span className="text-muted-foreground">Request ID:</span>{" "}
                <span className="font-medium">#{request.id}</span>
              </div>
              <div>
                <span className="text-muted-foreground">Submitted:</span>{" "}
                <span className="font-medium">
                  {formatDate(request.created_at)}
                </span>
              </div>
              <div>
                <span className="text-muted-foreground">Approval Step:</span>{" "}
                <span className="font-medium">{approval.step_name}</span>
              </div>
              {approval.due_at && (
                <div>
                  <span className="text-muted-foreground">Due:</span>{" "}
                  <span
                    className={`font-medium ${
                      approval.is_overdue ? "text-red-600" : ""
                    }`}
                  >
                    {formatDate(approval.due_at)}
                    {approval.is_overdue && " (Overdue)"}
                  </span>
                </div>
              )}
            </div>

            <Separator />

            {/* Form data */}
            <div>
              <h4 className="font-medium mb-3">Request Details</h4>
              <dl className="space-y-3">
                {Object.entries(request.form_data).map(([key, value]) => (
                  <div key={key} className="grid grid-cols-3 gap-2">
                    <dt className="text-sm text-muted-foreground capitalize">
                      {key.replace(/_/g, " ")}
                    </dt>
                    <dd className="text-sm font-medium col-span-2">
                      {formatFormValue(value)}
                    </dd>
                  </div>
                ))}
              </dl>
            </div>

            {/* Requester notes */}
            {request.notes && (
              <>
                <Separator />
                <div>
                  <h4 className="font-medium mb-2">Additional Notes</h4>
                  <p className="text-sm text-muted-foreground">
                    {request.notes}
                  </p>
                </div>
              </>
            )}

            {/* Requester info */}
            <Separator />
            <div>
              <h4 className="font-medium mb-2">Requester</h4>
              <div className="flex items-center gap-3">
                <div className="h-10 w-10 rounded-full bg-primary/10 flex items-center justify-center">
                  <span className="text-sm font-medium text-primary">
                    {request.requester.first_name[0]}
                    {request.requester.last_name[0]}
                  </span>
                </div>
                <div>
                  <div className="font-medium">
                    {request.requester.first_name} {request.requester.last_name}
                  </div>
                  <div className="text-sm text-muted-foreground">
                    {request.requester.email}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </ScrollArea>

        {/* Comments input for decisions */}
        {!isViewOnly && (
          <div className="space-y-2 pt-4 border-t">
            <Label htmlFor="comments">
              Comments {requiresComment && <span className="text-red-500">*</span>}
            </Label>
            <Textarea
              id="comments"
              placeholder={
                action === "approve"
                  ? "Add any comments (optional)..."
                  : "Please provide a reason for rejection..."
              }
              value={comments}
              onChange={(e) => setComments(e.target.value)}
              rows={3}
            />
            {requiresComment && !comments && (
              <p className="text-xs text-red-500">
                A comment is required when rejecting a request
              </p>
            )}
          </div>
        )}

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {isViewOnly ? "Close" : "Cancel"}
          </Button>

          {!isViewOnly && (
            <>
              {action === "approve" || action === "view" ? (
                <Button
                  onClick={() => handleDecide("approve")}
                  disabled={isLoading}
                >
                  {isLoading ? (
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  ) : (
                    <Check className="mr-2 h-4 w-4" />
                  )}
                  Approve
                </Button>
              ) : null}

              {action === "reject" && (
                <Button
                  variant="destructive"
                  onClick={() => handleDecide("reject")}
                  disabled={isLoading || !comments}
                >
                  {isLoading ? (
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  ) : (
                    <X className="mr-2 h-4 w-4" />
                  )}
                  Reject
                </Button>
              )}
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

// Helper to format form values
function formatFormValue(value: unknown): string {
  if (value === null || value === undefined) return "-";
  if (typeof value === "boolean") return value ? "Yes" : "No";
  if (Array.isArray(value)) return value.join(", ");
  if (value instanceof Date) return value.toLocaleDateString();
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}
```

---

## Approval Filters Component

### components/approvals/approval-filters.tsx

```tsx
// Filter controls for the approval list.

"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useCallback } from "react";
import { useQuery } from "@tanstack/react-query";

import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";

import { apiClient } from "@/lib/api-client";

export function ApprovalFilters() {
  const router = useRouter();
  const searchParams = useSearchParams();

  // Fetch form templates for filter
  const { data: templates } = useQuery({
    queryKey: ["form-templates"],
    queryFn: () =>
      apiClient.get<{ templates: { id: number; name: string }[] }>(
        "/form-templates"
      ),
  });

  // Update URL with new filter
  const updateFilter = useCallback(
    (key: string, value: string | null) => {
      const params = new URLSearchParams(searchParams.toString());

      if (value === null || value === "") {
        params.delete(key);
      } else {
        params.set(key, value);
      }

      // Reset to page 1 when filters change
      params.delete("page");

      router.push(`?${params.toString()}`);
    },
    [router, searchParams]
  );

  const currentStatus = searchParams.get("status") || "pending";
  const currentTemplateId = searchParams.get("form_template_id") || "";
  const currentPriority = searchParams.get("priority") || "";
  const currentSort = searchParams.get("sort_by") || "created_at";

  return (
    <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
      {/* Status tabs */}
      <Tabs value={currentStatus} onValueChange={(v) => updateFilter("status", v)}>
        <TabsList>
          <TabsTrigger value="pending">Pending</TabsTrigger>
          <TabsTrigger value="history">History</TabsTrigger>
        </TabsList>
      </Tabs>

      {/* Other filters */}
      <div className="flex flex-wrap gap-2">
        {/* Request type filter */}
        <Select
          value={currentTemplateId}
          onValueChange={(v) => updateFilter("form_template_id", v)}
        >
          <SelectTrigger className="w-[160px]">
            <SelectValue placeholder="Request Type" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">All Types</SelectItem>
            {templates?.templates.map((t) => (
              <SelectItem key={t.id} value={t.id.toString()}>
                {t.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {/* Priority filter */}
        <Select
          value={currentPriority}
          onValueChange={(v) => updateFilter("priority", v)}
        >
          <SelectTrigger className="w-[120px]">
            <SelectValue placeholder="Priority" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">All</SelectItem>
            <SelectItem value="urgent">Urgent</SelectItem>
            <SelectItem value="high">High</SelectItem>
            <SelectItem value="normal">Normal</SelectItem>
            <SelectItem value="low">Low</SelectItem>
          </SelectContent>
        </Select>

        {/* Sort order */}
        <Select
          value={currentSort}
          onValueChange={(v) => updateFilter("sort_by", v)}
        >
          <SelectTrigger className="w-[140px]">
            <SelectValue placeholder="Sort by" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="created_at">Oldest First</SelectItem>
            <SelectItem value="due_at">Due Date</SelectItem>
            <SelectItem value="priority">Priority</SelectItem>
          </SelectContent>
        </Select>

        {/* Clear filters */}
        {(currentTemplateId || currentPriority) && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              router.push("?");
            }}
          >
            Clear Filters
          </Button>
        )}
      </div>
    </div>
  );
}
```

---

## Common Mid-Level Mistakes

### 1. Not Optimizing for Common Actions

```tsx
// ❌ WRONG: Requiring multiple clicks for common actions
<Button onClick={() => openDialog("approve")}>Approve</Button>

// ✅ CORRECT: One-click for common actions, dialog for complex ones
<div>
  <Button onClick={handleQuickApprove}>
    <Check className="h-4 w-4" />
  </Button>
  <Button onClick={() => openDialog("approve-with-comment")}>
    Approve with Comment
  </Button>
</div>
```

### 2. Not Showing Processing State

```tsx
// ❌ WRONG: No feedback during processing
const handleApprove = async () => {
  await apiClient.post("/approve");
  // User doesn't know if it worked
};

// ✅ CORRECT: Clear feedback throughout
const approveMutation = useMutation({
  mutationFn: () => apiClient.post("/approve"),
  onSuccess: () => {
    toast({ title: "Approved successfully" });
    router.refresh();
  },
  onError: () => {
    toast({ title: "Failed to approve", variant: "destructive" });
  },
});

<Button disabled={approveMutation.isPending}>
  {approveMutation.isPending ? <Loader2 className="animate-spin" /> : "Approve"}
</Button>
```

### 3. Not Preserving Filter State

```tsx
// ❌ WRONG: Losing filters on page change
<Link href={`/approvals?page=${page + 1}`}>Next</Link>

// ✅ CORRECT: Preserve all current filters
const nextPageUrl = () => {
  const params = new URLSearchParams(searchParams);
  params.set("page", (page + 1).toString());
  return `?${params.toString()}`;
};

<Link href={nextPageUrl()}>Next</Link>
```

---

## Next Steps

Proceed to **[16-NOTIFICATIONS-SYSTEM.md](./16-NOTIFICATIONS-SYSTEM.md)** for the notifications system implementation.
