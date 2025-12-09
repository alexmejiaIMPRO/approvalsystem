# 14. Frontend Request Forms

## Why This Matters (Senior Perspective)

Request forms are the primary interface for users to submit requests. A senior developer understands that good form UX requires:

1. **Progressive Disclosure**: Don't overwhelm users with all fields at once
2. **Real-time Validation**: Catch errors before submission
3. **Clear Feedback**: Users should always know the form state
4. **Accessibility**: Forms must work for all users, including those using screen readers

This module implements the dynamic form rendering and submission experience.

---

## Request Form Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        REQUEST FORM FLOW                                     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  1. TEMPLATE SELECTION                                                       │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │  Available Request Types                                             │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │   │
│  │  │  Vacation    │  │   Expense    │  │  Equipment   │              │   │
│  │  │   Request    │  │   Report     │  │   Request    │              │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘              │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                              │                                              │
│                              ▼                                              │
│  2. FORM COMPLETION                                                         │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │  Dynamic Form Renderer                                               │   │
│  │  ├── Form Header (title, description)                               │   │
│  │  ├── Field Renderer (maps field type to component)                  │   │
│  │  │   ├── TextInput                                                  │   │
│  │  │   ├── DatePicker                                                 │   │
│  │  │   ├── Select                                                     │   │
│  │  │   └── ... (other field types)                                    │   │
│  │  ├── Conditional Fields (show/hide based on values)                 │   │
│  │  └── Validation (real-time + on submit)                             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                              │                                              │
│                              ▼                                              │
│  3. REVIEW & SUBMIT                                                         │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │  Review Summary                                                      │   │
│  │  ├── Request Title                                                  │   │
│  │  ├── Form Data Summary                                              │   │
│  │  ├── Priority Selection                                             │   │
│  │  ├── Additional Notes                                               │   │
│  │  └── Submit Button                                                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                              │                                              │
│                              ▼                                              │
│  4. CONFIRMATION                                                            │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │  Success Message                                                     │   │
│  │  ├── Request ID                                                     │   │
│  │  ├── Next Steps                                                     │   │
│  │  └── Actions (View Request, Submit Another)                         │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Dynamic Form Renderer

### components/forms/dynamic-form.tsx

```tsx
// Dynamic form renderer that generates form UI from a JSON schema.
// This is the core component for rendering user-facing request forms.
//
// Key Features:
// - Renders different field types based on schema
// - Handles conditional field visibility
// - Real-time validation with Zod
// - Imperative handle for parent component control
//
// Design Philosophy:
// - Single source of truth: form schema defines everything
// - Separation of concerns: rendering vs validation vs state
// - Extensibility: easy to add new field types

"use client";

import {
  forwardRef,
  useImperativeHandle,
  useCallback,
  useMemo,
  useEffect,
} from "react";
import { useForm, useWatch, Controller } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";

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
import { Textarea } from "@/components/ui/textarea";
import { Checkbox } from "@/components/ui/checkbox";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Calendar } from "@/components/ui/calendar";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Button } from "@/components/ui/button";
import { CalendarIcon } from "lucide-react";
import { format } from "date-fns";

import { FormTemplate, FormField as FormFieldType } from "@/types/form";
import { cn } from "@/lib/utils";

// =============================================================================
// TYPES
// =============================================================================

export interface DynamicFormRef {
  submit: () => void;
  reset: () => void;
  getValues: () => Record<string, unknown>;
  isValid: () => boolean;
}

interface DynamicFormProps {
  template: FormTemplate;
  initialData?: Record<string, unknown>;
  onSubmit: (data: Record<string, unknown>) => void;
  onChange?: (data: Record<string, unknown>) => void;
  disabled?: boolean;
}

// =============================================================================
// SCHEMA BUILDER
// =============================================================================

/**
 * Builds a Zod validation schema from form field definitions.
 * This dynamically creates validation rules based on field configuration.
 *
 * @param fields - Array of field definitions from the form template
 * @returns Zod schema for the entire form
 */
function buildZodSchema(fields: FormFieldType[]): z.ZodObject<any> {
  const schemaShape: Record<string, z.ZodTypeAny> = {};

  for (const field of fields) {
    let fieldSchema: z.ZodTypeAny;

    // Base schema based on field type
    switch (field.type) {
      case "text":
      case "email":
      case "textarea":
        fieldSchema = z.string();
        break;

      case "number":
      case "currency":
        fieldSchema = z.number();
        break;

      case "date":
      case "datetime":
        fieldSchema = z.date();
        break;

      case "checkbox":
        fieldSchema = z.boolean();
        break;

      case "select":
      case "radio":
        fieldSchema = z.string();
        break;

      case "multiselect":
        fieldSchema = z.array(z.string());
        break;

      case "file":
        fieldSchema = z.any(); // File handling is complex
        break;

      default:
        fieldSchema = z.any();
    }

    // Apply validation rules from field config
    if (field.validation) {
      const v = field.validation;

      // String validations
      if (fieldSchema instanceof z.ZodString) {
        if (v.min_length) {
          fieldSchema = fieldSchema.min(v.min_length, `Minimum ${v.min_length} characters`);
        }
        if (v.max_length) {
          fieldSchema = fieldSchema.max(v.max_length, `Maximum ${v.max_length} characters`);
        }
        if (v.pattern) {
          fieldSchema = fieldSchema.regex(new RegExp(v.pattern), v.pattern_message || "Invalid format");
        }
        if (field.type === "email") {
          fieldSchema = fieldSchema.email("Invalid email address");
        }
      }

      // Number validations
      if (fieldSchema instanceof z.ZodNumber) {
        if (v.min !== undefined) {
          fieldSchema = fieldSchema.min(v.min, `Minimum value is ${v.min}`);
        }
        if (v.max !== undefined) {
          fieldSchema = fieldSchema.max(v.max, `Maximum value is ${v.max}`);
        }
      }

      // Date validations
      if (fieldSchema instanceof z.ZodDate) {
        if (v.min_date) {
          const minDate = new Date(v.min_date);
          fieldSchema = fieldSchema.min(minDate, `Date must be after ${v.min_date}`);
        }
        if (v.max_date) {
          const maxDate = new Date(v.max_date);
          fieldSchema = fieldSchema.max(maxDate, `Date must be before ${v.max_date}`);
        }
      }
    }

    // Apply required/optional
    if (!field.required) {
      fieldSchema = fieldSchema.optional().nullable();
    }

    schemaShape[field.name] = fieldSchema;
  }

  return z.object(schemaShape);
}

// =============================================================================
// FIELD RENDERERS
// =============================================================================

/**
 * Renders a form field based on its type.
 * This is a mapping function that selects the appropriate UI component.
 */
function FieldRenderer({
  field,
  control,
  disabled,
}: {
  field: FormFieldType;
  control: any;
  disabled?: boolean;
}) {
  return (
    <FormField
      control={control}
      name={field.name}
      render={({ field: formField }) => (
        <FormItem>
          <FormLabel>
            {field.label}
            {field.required && <span className="text-destructive ml-1">*</span>}
          </FormLabel>
          <FormControl>
            {renderFieldInput(field, formField, disabled)}
          </FormControl>
          {field.description && (
            <FormDescription>{field.description}</FormDescription>
          )}
          <FormMessage />
        </FormItem>
      )}
    />
  );
}

/**
 * Renders the actual input component based on field type.
 */
function renderFieldInput(
  fieldDef: FormFieldType,
  field: any,
  disabled?: boolean
) {
  switch (fieldDef.type) {
    case "text":
      return (
        <Input
          {...field}
          placeholder={fieldDef.placeholder}
          disabled={disabled}
        />
      );

    case "email":
      return (
        <Input
          {...field}
          type="email"
          placeholder={fieldDef.placeholder || "email@example.com"}
          disabled={disabled}
        />
      );

    case "textarea":
      return (
        <Textarea
          {...field}
          placeholder={fieldDef.placeholder}
          rows={fieldDef.rows || 4}
          disabled={disabled}
        />
      );

    case "number":
      return (
        <Input
          {...field}
          type="number"
          placeholder={fieldDef.placeholder}
          disabled={disabled}
          onChange={(e) => field.onChange(parseFloat(e.target.value) || 0)}
        />
      );

    case "currency":
      return (
        <div className="relative">
          <span className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground">
            $
          </span>
          <Input
            {...field}
            type="number"
            step="0.01"
            placeholder="0.00"
            className="pl-7"
            disabled={disabled}
            onChange={(e) => field.onChange(parseFloat(e.target.value) || 0)}
          />
        </div>
      );

    case "date":
      return (
        <Popover>
          <PopoverTrigger asChild>
            <Button
              variant="outline"
              className={cn(
                "w-full justify-start text-left font-normal",
                !field.value && "text-muted-foreground"
              )}
              disabled={disabled}
            >
              <CalendarIcon className="mr-2 h-4 w-4" />
              {field.value ? format(field.value, "PPP") : "Pick a date"}
            </Button>
          </PopoverTrigger>
          <PopoverContent className="w-auto p-0" align="start">
            <Calendar
              mode="single"
              selected={field.value}
              onSelect={field.onChange}
              initialFocus
            />
          </PopoverContent>
        </Popover>
      );

    case "select":
      return (
        <Select
          onValueChange={field.onChange}
          defaultValue={field.value}
          disabled={disabled}
        >
          <SelectTrigger>
            <SelectValue placeholder={fieldDef.placeholder || "Select..."} />
          </SelectTrigger>
          <SelectContent>
            {fieldDef.options?.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      );

    case "radio":
      return (
        <RadioGroup
          onValueChange={field.onChange}
          defaultValue={field.value}
          disabled={disabled}
          className="flex flex-col space-y-2"
        >
          {fieldDef.options?.map((option) => (
            <div key={option.value} className="flex items-center space-x-2">
              <RadioGroupItem value={option.value} id={`${field.name}-${option.value}`} />
              <label
                htmlFor={`${field.name}-${option.value}`}
                className="text-sm font-normal cursor-pointer"
              >
                {option.label}
              </label>
            </div>
          ))}
        </RadioGroup>
      );

    case "checkbox":
      return (
        <div className="flex items-center space-x-2">
          <Checkbox
            checked={field.value}
            onCheckedChange={field.onChange}
            disabled={disabled}
          />
          <label className="text-sm font-normal">
            {fieldDef.checkbox_label || fieldDef.label}
          </label>
        </div>
      );

    default:
      return (
        <Input
          {...field}
          placeholder={fieldDef.placeholder}
          disabled={disabled}
        />
      );
  }
}

// =============================================================================
// MAIN COMPONENT
// =============================================================================

export const DynamicForm = forwardRef<DynamicFormRef, DynamicFormProps>(
  function DynamicForm(
    { template, initialData, onSubmit, onChange, disabled },
    ref
  ) {
    // Get visible fields (those without conditions or with met conditions)
    const fields = template.fields || [];

    // Build validation schema from field definitions
    const schema = useMemo(() => buildZodSchema(fields), [fields]);

    // Build default values
    const defaultValues = useMemo(() => {
      const values: Record<string, unknown> = {};
      for (const field of fields) {
        values[field.name] = initialData?.[field.name] ?? field.default_value ?? null;
      }
      return values;
    }, [fields, initialData]);

    // Initialize form
    const form = useForm({
      resolver: zodResolver(schema),
      defaultValues,
      mode: "onChange", // Validate on change for real-time feedback
    });

    // Watch all values for conditional field logic
    const watchedValues = useWatch({ control: form.control });

    // Notify parent of changes
    useEffect(() => {
      if (onChange) {
        onChange(watchedValues);
      }
    }, [watchedValues, onChange]);

    // Determine which fields are visible based on conditions
    const visibleFields = useMemo(() => {
      return fields.filter((field) => {
        if (!field.condition) return true;

        const { field: condField, operator, value } = field.condition;
        const currentValue = watchedValues[condField];

        switch (operator) {
          case "equals":
            return currentValue === value;
          case "not_equals":
            return currentValue !== value;
          case "contains":
            return String(currentValue).includes(String(value));
          case "greater_than":
            return Number(currentValue) > Number(value);
          case "less_than":
            return Number(currentValue) < Number(value);
          case "is_empty":
            return !currentValue;
          case "is_not_empty":
            return !!currentValue;
          default:
            return true;
        }
      });
    }, [fields, watchedValues]);

    // Expose methods to parent via ref
    useImperativeHandle(ref, () => ({
      submit: () => form.handleSubmit(onSubmit)(),
      reset: () => form.reset(defaultValues),
      getValues: () => form.getValues(),
      isValid: () => form.formState.isValid,
    }));

    // Handle form submission
    const handleSubmit = useCallback(
      (data: Record<string, unknown>) => {
        // Filter out hidden field values
        const visibleFieldNames = visibleFields.map((f) => f.name);
        const filteredData: Record<string, unknown> = {};

        for (const [key, value] of Object.entries(data)) {
          if (visibleFieldNames.includes(key)) {
            filteredData[key] = value;
          }
        }

        onSubmit(filteredData);
      },
      [visibleFields, onSubmit]
    );

    return (
      <Form {...form}>
        <form
          onSubmit={form.handleSubmit(handleSubmit)}
          className="space-y-6"
        >
          {/* Render visible fields */}
          {visibleFields.map((field) => (
            <FieldRenderer
              key={field.name}
              field={field}
              control={form.control}
              disabled={disabled}
            />
          ))}

          {/* Validation summary */}
          {Object.keys(form.formState.errors).length > 0 && (
            <div className="rounded-md bg-destructive/10 p-4 text-sm text-destructive">
              <p className="font-medium">Please fix the following errors:</p>
              <ul className="mt-2 list-disc list-inside">
                {Object.entries(form.formState.errors).map(([key, error]) => (
                  <li key={key}>
                    {fields.find((f) => f.name === key)?.label}: {error?.message as string}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </form>
      </Form>
    );
  }
);
```

---

## Request Type Selector

### components/forms/request-type-selector.tsx

```tsx
// Request type selector component.
// Displays available form templates as cards for user selection.
//
// Design Considerations:
// - Visual hierarchy: most-used templates should stand out
// - Categorization: group related request types
// - Search: allow filtering for organizations with many templates
// - Descriptions: help users pick the right form

"use client";

import { useState, useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { Search, FileText, Clock, Star } from "lucide-react";

import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

import { apiClient } from "@/lib/api-client";
import { FormTemplate } from "@/types/form";
import { cn } from "@/lib/utils";

// =============================================================================
// TYPES
// =============================================================================

interface RequestTypeSelectorProps {
  onSelect: (template: FormTemplate) => void;
}

// =============================================================================
// COMPONENT
// =============================================================================

export function RequestTypeSelector({ onSelect }: RequestTypeSelectorProps) {
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedCategory, setSelectedCategory] = useState("all");

  // Fetch available templates
  const { data: templates, isLoading } = useQuery({
    queryKey: ["form-templates", "active"],
    queryFn: async () => {
      const response = await apiClient.get<{ templates: FormTemplate[] }>(
        "/form-templates?is_active=true"
      );
      return response.templates;
    },
  });

  // Fetch recent submissions for "Recent" tab
  const { data: recentRequests } = useQuery({
    queryKey: ["requests", "recent"],
    queryFn: async () => {
      const response = await apiClient.get<{ requests: any[] }>(
        "/requests/my?page_size=5&sort_by=created_at&sort_order=desc"
      );
      return response.requests;
    },
  });

  // Get unique categories
  const categories = useMemo(() => {
    if (!templates) return [];
    const cats = new Set(templates.map((t) => t.category).filter(Boolean));
    return Array.from(cats);
  }, [templates]);

  // Filter templates by search and category
  const filteredTemplates = useMemo(() => {
    if (!templates) return [];

    return templates.filter((template) => {
      // Search filter
      if (searchQuery) {
        const query = searchQuery.toLowerCase();
        const matchesSearch =
          template.name.toLowerCase().includes(query) ||
          template.description?.toLowerCase().includes(query) ||
          template.category?.toLowerCase().includes(query);

        if (!matchesSearch) return false;
      }

      // Category filter
      if (selectedCategory !== "all" && template.category !== selectedCategory) {
        return false;
      }

      return true;
    });
  }, [templates, searchQuery, selectedCategory]);

  // Get recently used template IDs
  const recentTemplateIds = useMemo(() => {
    if (!recentRequests) return new Set<number>();
    return new Set(recentRequests.map((r) => r.form_template_id));
  }, [recentRequests]);

  // Loading skeleton
  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-10 w-full" />
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <Skeleton key={i} className="h-32" />
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Search bar */}
      <div className="relative">
        <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          placeholder="Search request types..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="pl-10"
        />
      </div>

      {/* Category tabs */}
      <Tabs value={selectedCategory} onValueChange={setSelectedCategory}>
        <TabsList className="flex-wrap h-auto gap-2">
          <TabsTrigger value="all" className="data-[state=active]:bg-primary">
            All
          </TabsTrigger>
          <TabsTrigger value="recent" className="data-[state=active]:bg-primary">
            <Clock className="mr-1 h-3 w-3" />
            Recent
          </TabsTrigger>
          {categories.map((category) => (
            <TabsTrigger
              key={category}
              value={category!}
              className="data-[state=active]:bg-primary"
            >
              {category}
            </TabsTrigger>
          ))}
        </TabsList>

        {/* Recent tab content */}
        <TabsContent value="recent" className="mt-6">
          {recentTemplateIds.size === 0 ? (
            <div className="rounded-lg border border-dashed p-8 text-center">
              <Clock className="mx-auto h-8 w-8 text-muted-foreground" />
              <p className="mt-2 text-sm text-muted-foreground">
                No recent requests. Your recently used forms will appear here.
              </p>
            </div>
          ) : (
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
              {templates
                ?.filter((t) => recentTemplateIds.has(t.id))
                .map((template) => (
                  <TemplateCard
                    key={template.id}
                    template={template}
                    onSelect={onSelect}
                    isRecent
                  />
                ))}
            </div>
          )}
        </TabsContent>

        {/* All and category tab content */}
        {["all", ...categories].map((category) => (
          <TabsContent key={category || "all"} value={category || "all"} className="mt-6">
            {filteredTemplates.length === 0 ? (
              <div className="rounded-lg border border-dashed p-8 text-center">
                <FileText className="mx-auto h-8 w-8 text-muted-foreground" />
                <p className="mt-2 text-sm text-muted-foreground">
                  {searchQuery
                    ? "No request types match your search."
                    : "No request types available."}
                </p>
              </div>
            ) : (
              <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
                {filteredTemplates.map((template) => (
                  <TemplateCard
                    key={template.id}
                    template={template}
                    onSelect={onSelect}
                    isRecent={recentTemplateIds.has(template.id)}
                  />
                ))}
              </div>
            )}
          </TabsContent>
        ))}
      </Tabs>
    </div>
  );
}

// =============================================================================
// TEMPLATE CARD
// =============================================================================

interface TemplateCardProps {
  template: FormTemplate;
  onSelect: (template: FormTemplate) => void;
  isRecent?: boolean;
}

function TemplateCard({ template, onSelect, isRecent }: TemplateCardProps) {
  return (
    <Card
      className={cn(
        "cursor-pointer transition-all hover:border-primary hover:shadow-md",
        "group relative"
      )}
      onClick={() => onSelect(template)}
    >
      {/* Recent indicator */}
      {isRecent && (
        <div className="absolute right-2 top-2">
          <Badge variant="secondary" className="text-xs">
            <Clock className="mr-1 h-3 w-3" />
            Recent
          </Badge>
        </div>
      )}

      <CardHeader className="pb-2">
        <div className="flex items-start gap-3">
          <div className="rounded-lg bg-primary/10 p-2 text-primary">
            <FileText className="h-5 w-5" />
          </div>
          <div className="flex-1 min-w-0">
            <CardTitle className="text-base group-hover:text-primary transition-colors">
              {template.name}
            </CardTitle>
            {template.category && (
              <Badge variant="outline" className="mt-1 text-xs">
                {template.category}
              </Badge>
            )}
          </div>
        </div>
      </CardHeader>

      <CardContent>
        <CardDescription className="line-clamp-2">
          {template.description || "Submit a new request using this form."}
        </CardDescription>

        {/* Field count indicator */}
        <div className="mt-3 flex items-center gap-4 text-xs text-muted-foreground">
          <span>{template.fields?.length || 0} fields</span>
          {template.estimated_time && (
            <span>~{template.estimated_time} min</span>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
```

---

## Multi-Step Form Wizard

### components/forms/request-wizard.tsx

```tsx
// Multi-step request wizard for guiding users through form submission.
// Breaks down the submission process into manageable steps.
//
// Steps:
// 1. Basic Info: Title and priority
// 2. Form Details: Dynamic form fields
// 3. Review: Summary before submission
// 4. Confirmation: Success message

"use client";

import { useState, useRef, useCallback } from "react";
import { useRouter } from "next/navigation";
import { useMutation } from "@tanstack/react-query";
import { AnimatePresence, motion } from "framer-motion";
import { ChevronLeft, ChevronRight, Check, Loader2 } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";

import { DynamicForm, DynamicFormRef } from "./dynamic-form";
import { BasicInfoStep } from "./wizard-steps/basic-info-step";
import { ReviewStep } from "./wizard-steps/review-step";
import { ConfirmationStep } from "./wizard-steps/confirmation-step";

import { apiClient } from "@/lib/api-client";
import { FormTemplate, CreateRequestInput, RequestResponse } from "@/types";
import { cn } from "@/lib/utils";

// =============================================================================
// TYPES
// =============================================================================

interface RequestWizardProps {
  template: FormTemplate;
  onCancel: () => void;
}

interface WizardState {
  title: string;
  priority: "low" | "normal" | "high" | "urgent";
  notes: string;
  formData: Record<string, unknown>;
}

type Step = "basic" | "form" | "review" | "confirmation";

const STEPS: Step[] = ["basic", "form", "review", "confirmation"];

const STEP_LABELS: Record<Step, string> = {
  basic: "Basic Info",
  form: "Details",
  review: "Review",
  confirmation: "Done",
};

// =============================================================================
// COMPONENT
// =============================================================================

export function RequestWizard({ template, onCancel }: RequestWizardProps) {
  const router = useRouter();
  const dynamicFormRef = useRef<DynamicFormRef>(null);

  // Current step
  const [currentStep, setCurrentStep] = useState<Step>("basic");
  const currentStepIndex = STEPS.indexOf(currentStep);

  // Wizard state
  const [state, setState] = useState<WizardState>({
    title: `${template.name} Request`,
    priority: "normal",
    notes: "",
    formData: {},
  });

  // Submitted request (for confirmation step)
  const [submittedRequest, setSubmittedRequest] = useState<RequestResponse | null>(null);

  // Submission mutation
  const submitMutation = useMutation({
    mutationFn: async (data: CreateRequestInput) => {
      return apiClient.post<RequestResponse>("/requests", data);
    },
    onSuccess: (response) => {
      setSubmittedRequest(response);
      setCurrentStep("confirmation");
    },
  });

  // ---------------------------------------------------------------------
  // STEP NAVIGATION
  // ---------------------------------------------------------------------

  const canGoBack = currentStepIndex > 0 && currentStep !== "confirmation";
  const canGoForward = currentStepIndex < STEPS.length - 1 && currentStep !== "confirmation";

  const goBack = useCallback(() => {
    if (canGoBack) {
      setCurrentStep(STEPS[currentStepIndex - 1]);
    }
  }, [canGoBack, currentStepIndex]);

  const goForward = useCallback(async () => {
    // Validate current step before proceeding
    switch (currentStep) {
      case "basic":
        // Basic info validation
        if (!state.title.trim()) {
          // Show error (would use form validation in real implementation)
          return;
        }
        setCurrentStep("form");
        break;

      case "form":
        // Trigger dynamic form validation
        if (dynamicFormRef.current) {
          dynamicFormRef.current.submit();
        }
        // The form's onSubmit will handle moving to review
        break;

      case "review":
        // Submit the request
        const payload: CreateRequestInput = {
          form_template_id: template.id,
          title: state.title,
          form_data: state.formData,
          priority: state.priority,
          notes: state.notes,
        };
        submitMutation.mutate(payload);
        break;
    }
  }, [currentStep, state, template.id, submitMutation]);

  // Handle dynamic form submission (moves to review)
  const handleFormSubmit = useCallback((data: Record<string, unknown>) => {
    setState((prev) => ({ ...prev, formData: data }));
    setCurrentStep("review");
  }, []);

  // Handle basic info update
  const handleBasicInfoChange = useCallback((updates: Partial<WizardState>) => {
    setState((prev) => ({ ...prev, ...updates }));
  }, []);

  // ---------------------------------------------------------------------
  // RENDER
  // ---------------------------------------------------------------------

  return (
    <div className="space-y-6">
      {/* Progress indicator */}
      {currentStep !== "confirmation" && (
        <div className="space-y-2">
          <div className="flex justify-between text-sm">
            {STEPS.slice(0, -1).map((step, index) => (
              <span
                key={step}
                className={cn(
                  "font-medium",
                  index <= currentStepIndex
                    ? "text-primary"
                    : "text-muted-foreground"
                )}
              >
                {STEP_LABELS[step]}
              </span>
            ))}
          </div>
          <Progress
            value={((currentStepIndex + 1) / (STEPS.length - 1)) * 100}
            className="h-2"
          />
        </div>
      )}

      {/* Step content with animation */}
      <AnimatePresence mode="wait">
        <motion.div
          key={currentStep}
          initial={{ opacity: 0, x: 20 }}
          animate={{ opacity: 1, x: 0 }}
          exit={{ opacity: 0, x: -20 }}
          transition={{ duration: 0.2 }}
        >
          {/* Basic Info Step */}
          {currentStep === "basic" && (
            <BasicInfoStep
              templateName={template.name}
              title={state.title}
              priority={state.priority}
              notes={state.notes}
              onChange={handleBasicInfoChange}
            />
          )}

          {/* Dynamic Form Step */}
          {currentStep === "form" && (
            <Card>
              <CardHeader>
                <CardTitle>Request Details</CardTitle>
              </CardHeader>
              <CardContent>
                <DynamicForm
                  ref={dynamicFormRef}
                  template={template}
                  initialData={state.formData}
                  onSubmit={handleFormSubmit}
                />
              </CardContent>
            </Card>
          )}

          {/* Review Step */}
          {currentStep === "review" && (
            <ReviewStep
              template={template}
              title={state.title}
              priority={state.priority}
              notes={state.notes}
              formData={state.formData}
              onEdit={(step) => setCurrentStep(step as Step)}
            />
          )}

          {/* Confirmation Step */}
          {currentStep === "confirmation" && submittedRequest && (
            <ConfirmationStep
              request={submittedRequest}
              onViewRequest={() =>
                router.push(`/dashboard/requests/${submittedRequest.id}`)
              }
              onSubmitAnother={onCancel}
            />
          )}
        </motion.div>
      </AnimatePresence>

      {/* Navigation buttons */}
      {currentStep !== "confirmation" && (
        <div className="flex justify-between pt-4 border-t">
          <Button
            variant="outline"
            onClick={canGoBack ? goBack : onCancel}
          >
            <ChevronLeft className="mr-2 h-4 w-4" />
            {canGoBack ? "Back" : "Cancel"}
          </Button>

          <Button
            onClick={goForward}
            disabled={submitMutation.isPending}
          >
            {submitMutation.isPending ? (
              <>
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                Submitting...
              </>
            ) : currentStep === "review" ? (
              <>
                <Check className="mr-2 h-4 w-4" />
                Submit Request
              </>
            ) : (
              <>
                Next
                <ChevronRight className="ml-2 h-4 w-4" />
              </>
            )}
          </Button>
        </div>
      )}

      {/* Error display */}
      {submitMutation.isError && (
        <div className="rounded-md bg-destructive/10 p-4 text-destructive text-sm">
          Failed to submit request. Please try again.
        </div>
      )}
    </div>
  );
}
```

---

## Wizard Step Components

### components/forms/wizard-steps/basic-info-step.tsx

```tsx
// Basic info step for request wizard.
// Captures title, priority, and optional notes.

"use client";

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";

interface BasicInfoStepProps {
  templateName: string;
  title: string;
  priority: "low" | "normal" | "high" | "urgent";
  notes: string;
  onChange: (updates: {
    title?: string;
    priority?: "low" | "normal" | "high" | "urgent";
    notes?: string;
  }) => void;
}

const PRIORITIES = [
  { value: "low", label: "Low", description: "No time pressure" },
  { value: "normal", label: "Normal", description: "Standard processing" },
  { value: "high", label: "High", description: "Needs attention soon" },
  { value: "urgent", label: "Urgent", description: "Requires immediate action" },
];

export function BasicInfoStep({
  templateName,
  title,
  priority,
  notes,
  onChange,
}: BasicInfoStepProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Basic Information</CardTitle>
        <CardDescription>
          Provide a title and set the priority for your {templateName}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        {/* Title input */}
        <div className="space-y-2">
          <Label htmlFor="title">Request Title *</Label>
          <Input
            id="title"
            value={title}
            onChange={(e) => onChange({ title: e.target.value })}
            placeholder="Enter a descriptive title"
          />
          <p className="text-xs text-muted-foreground">
            A clear title helps approvers understand your request quickly
          </p>
        </div>

        {/* Priority selector */}
        <div className="space-y-3">
          <Label>Priority</Label>
          <RadioGroup
            value={priority}
            onValueChange={(value) =>
              onChange({ priority: value as typeof priority })
            }
            className="grid grid-cols-2 gap-4"
          >
            {PRIORITIES.map((p) => (
              <label
                key={p.value}
                htmlFor={`priority-${p.value}`}
                className={`flex cursor-pointer items-start space-x-3 rounded-lg border p-4 transition-colors ${
                  priority === p.value
                    ? "border-primary bg-primary/5"
                    : "hover:border-muted-foreground/50"
                }`}
              >
                <RadioGroupItem value={p.value} id={`priority-${p.value}`} className="mt-1" />
                <div>
                  <span className="font-medium">{p.label}</span>
                  <p className="text-xs text-muted-foreground">{p.description}</p>
                </div>
              </label>
            ))}
          </RadioGroup>
        </div>

        {/* Notes input */}
        <div className="space-y-2">
          <Label htmlFor="notes">Additional Notes (Optional)</Label>
          <Textarea
            id="notes"
            value={notes}
            onChange={(e) => onChange({ notes: e.target.value })}
            placeholder="Add any additional context for approvers..."
            rows={3}
          />
        </div>
      </CardContent>
    </Card>
  );
}
```

### components/forms/wizard-steps/review-step.tsx

```tsx
// Review step for request wizard.
// Shows a summary of all entered data before submission.

"use client";

import { Pencil } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";

import { FormTemplate } from "@/types/form";
import { formatFieldValue } from "@/lib/form-utils";

interface ReviewStepProps {
  template: FormTemplate;
  title: string;
  priority: string;
  notes: string;
  formData: Record<string, unknown>;
  onEdit: (step: string) => void;
}

const PRIORITY_COLORS: Record<string, string> = {
  low: "bg-gray-100 text-gray-800",
  normal: "bg-blue-100 text-blue-800",
  high: "bg-orange-100 text-orange-800",
  urgent: "bg-red-100 text-red-800",
};

export function ReviewStep({
  template,
  title,
  priority,
  notes,
  formData,
  onEdit,
}: ReviewStepProps) {
  return (
    <div className="space-y-6">
      {/* Basic info section */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <div>
            <CardTitle className="text-lg">Basic Information</CardTitle>
            <CardDescription>Request title and priority</CardDescription>
          </div>
          <Button variant="ghost" size="sm" onClick={() => onEdit("basic")}>
            <Pencil className="mr-2 h-4 w-4" />
            Edit
          </Button>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <dt className="text-sm text-muted-foreground">Request Type</dt>
            <dd className="font-medium">{template.name}</dd>
          </div>
          <div>
            <dt className="text-sm text-muted-foreground">Title</dt>
            <dd className="font-medium">{title}</dd>
          </div>
          <div>
            <dt className="text-sm text-muted-foreground">Priority</dt>
            <dd>
              <Badge className={PRIORITY_COLORS[priority]}>
                {priority.charAt(0).toUpperCase() + priority.slice(1)}
              </Badge>
            </dd>
          </div>
          {notes && (
            <div>
              <dt className="text-sm text-muted-foreground">Notes</dt>
              <dd className="text-sm">{notes}</dd>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Form data section */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <div>
            <CardTitle className="text-lg">Request Details</CardTitle>
            <CardDescription>Information from the form</CardDescription>
          </div>
          <Button variant="ghost" size="sm" onClick={() => onEdit("form")}>
            <Pencil className="mr-2 h-4 w-4" />
            Edit
          </Button>
        </CardHeader>
        <CardContent>
          <dl className="space-y-4">
            {Object.entries(formData).map(([key, value]) => {
              // Find field definition for label
              const fieldDef = template.fields?.find((f) => f.name === key);
              if (!fieldDef) return null;

              return (
                <div key={key}>
                  <dt className="text-sm text-muted-foreground">
                    {fieldDef.label}
                  </dt>
                  <dd className="font-medium">
                    {formatFieldValue(value, fieldDef.type)}
                  </dd>
                </div>
              );
            })}
          </dl>
        </CardContent>
      </Card>

      {/* Submission notice */}
      <div className="rounded-lg border bg-muted/50 p-4 text-sm">
        <p className="font-medium">Ready to submit?</p>
        <p className="text-muted-foreground mt-1">
          Once submitted, your request will be sent to the approval workflow.
          You'll receive notifications as your request progresses.
        </p>
      </div>
    </div>
  );
}
```

### components/forms/wizard-steps/confirmation-step.tsx

```tsx
// Confirmation step shown after successful submission.

"use client";

import { CheckCircle, ExternalLink, Plus } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { RequestResponse } from "@/types";

interface ConfirmationStepProps {
  request: RequestResponse;
  onViewRequest: () => void;
  onSubmitAnother: () => void;
}

export function ConfirmationStep({
  request,
  onViewRequest,
  onSubmitAnother,
}: ConfirmationStepProps) {
  return (
    <Card>
      <CardContent className="pt-6">
        <div className="flex flex-col items-center text-center space-y-6">
          {/* Success icon */}
          <div className="rounded-full bg-green-100 p-4">
            <CheckCircle className="h-12 w-12 text-green-600" />
          </div>

          {/* Success message */}
          <div className="space-y-2">
            <h2 className="text-2xl font-bold">Request Submitted!</h2>
            <p className="text-muted-foreground max-w-md">
              Your request has been successfully submitted and is now awaiting
              approval.
            </p>
          </div>

          {/* Request details */}
          <div className="rounded-lg border bg-muted/50 p-6 w-full max-w-sm">
            <div className="space-y-2 text-sm">
              <div className="flex justify-between">
                <span className="text-muted-foreground">Request ID</span>
                <span className="font-mono font-medium">#{request.id}</span>
              </div>
              <div className="flex justify-between">
                <span className="text-muted-foreground">Status</span>
                <span className="font-medium text-yellow-600">Pending</span>
              </div>
              <div className="flex justify-between">
                <span className="text-muted-foreground">Title</span>
                <span className="font-medium truncate max-w-[200px]">
                  {request.title}
                </span>
              </div>
            </div>
          </div>

          {/* Next steps */}
          <div className="text-sm text-muted-foreground max-w-md">
            <p>
              You will receive email notifications as your request progresses
              through the approval workflow. You can also track its status from
              your dashboard.
            </p>
          </div>

          {/* Actions */}
          <div className="flex gap-4 pt-4">
            <Button variant="outline" onClick={onSubmitAnother}>
              <Plus className="mr-2 h-4 w-4" />
              Submit Another
            </Button>
            <Button onClick={onViewRequest}>
              View Request
              <ExternalLink className="ml-2 h-4 w-4" />
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
```

---

## Form Field Utilities

### lib/form-utils.ts

```typescript
// Utility functions for form handling.

/**
 * Format a form field value for display.
 * Handles different data types appropriately based on field type.
 */
export function formatFieldValue(value: unknown, fieldType: string): string {
  if (value === null || value === undefined || value === "") {
    return "-";
  }

  switch (fieldType) {
    case "date":
      if (value instanceof Date) {
        return value.toLocaleDateString();
      }
      return new Date(value as string).toLocaleDateString();

    case "datetime":
      if (value instanceof Date) {
        return value.toLocaleString();
      }
      return new Date(value as string).toLocaleString();

    case "currency":
      return new Intl.NumberFormat("en-US", {
        style: "currency",
        currency: "USD",
      }).format(value as number);

    case "number":
      return new Intl.NumberFormat().format(value as number);

    case "checkbox":
      return value ? "Yes" : "No";

    case "multiselect":
      if (Array.isArray(value)) {
        return value.join(", ");
      }
      return String(value);

    case "file":
      if (typeof value === "object" && value !== null && "name" in value) {
        return (value as { name: string }).name;
      }
      return String(value);

    default:
      return String(value);
  }
}

/**
 * Get field options from a field definition.
 * Handles both static options and dynamic option sources.
 */
export function getFieldOptions(
  field: {
    options?: { value: string; label: string }[];
    options_source?: string;
  },
  context?: Record<string, unknown>
): { value: string; label: string }[] {
  // Static options
  if (field.options) {
    return field.options;
  }

  // Dynamic options (from API or context)
  if (field.options_source && context) {
    const source = context[field.options_source];
    if (Array.isArray(source)) {
      return source.map((item) => ({
        value: String(item.id || item.value),
        label: item.name || item.label || String(item),
      }));
    }
  }

  return [];
}

/**
 * Check if a field should be visible based on its condition.
 */
export function isFieldVisible(
  field: {
    condition?: {
      field: string;
      operator: string;
      value: unknown;
    };
  },
  values: Record<string, unknown>
): boolean {
  if (!field.condition) return true;

  const { field: condField, operator, value } = field.condition;
  const currentValue = values[condField];

  switch (operator) {
    case "equals":
      return currentValue === value;
    case "not_equals":
      return currentValue !== value;
    case "contains":
      return String(currentValue).includes(String(value));
    case "greater_than":
      return Number(currentValue) > Number(value);
    case "less_than":
      return Number(currentValue) < Number(value);
    case "is_empty":
      return !currentValue;
    case "is_not_empty":
      return !!currentValue;
    case "in":
      if (Array.isArray(value)) {
        return value.includes(currentValue);
      }
      return false;
    default:
      return true;
  }
}

/**
 * Validate a single field value.
 */
export function validateField(
  value: unknown,
  field: {
    name: string;
    label: string;
    type: string;
    required?: boolean;
    validation?: {
      min_length?: number;
      max_length?: number;
      min?: number;
      max?: number;
      pattern?: string;
      pattern_message?: string;
    };
  }
): string | null {
  // Required check
  if (field.required) {
    if (value === null || value === undefined || value === "") {
      return `${field.label} is required`;
    }
  }

  // Skip other validations if empty and not required
  if (!value) return null;

  const validation = field.validation;
  if (!validation) return null;

  // String validations
  if (typeof value === "string") {
    if (validation.min_length && value.length < validation.min_length) {
      return `${field.label} must be at least ${validation.min_length} characters`;
    }
    if (validation.max_length && value.length > validation.max_length) {
      return `${field.label} must be at most ${validation.max_length} characters`;
    }
    if (validation.pattern) {
      const regex = new RegExp(validation.pattern);
      if (!regex.test(value)) {
        return validation.pattern_message || `${field.label} has an invalid format`;
      }
    }
  }

  // Number validations
  if (typeof value === "number") {
    if (validation.min !== undefined && value < validation.min) {
      return `${field.label} must be at least ${validation.min}`;
    }
    if (validation.max !== undefined && value > validation.max) {
      return `${field.label} must be at most ${validation.max}`;
    }
  }

  return null;
}
```

---

## Common Mid-Level Mistakes

### 1. Not Handling Empty States

```tsx
// ❌ WRONG: Assuming templates always exist
function RequestPage() {
  const { data: templates } = useQuery(...);

  return (
    <div>
      {templates.map(t => <Card key={t.id}>{t.name}</Card>)}
    </div>
  );
}

// ✅ CORRECT: Handle loading and empty states
function RequestPage() {
  const { data: templates, isLoading } = useQuery(...);

  if (isLoading) return <LoadingSkeleton />;

  if (!templates?.length) {
    return (
      <EmptyState
        title="No Request Types"
        description="No request types are available. Contact your administrator."
      />
    );
  }

  return (
    <div>
      {templates.map(t => <Card key={t.id}>{t.name}</Card>)}
    </div>
  );
}
```

### 2. Not Preserving Form Data on Navigation

```tsx
// ❌ WRONG: Losing data when going back
function FormStep({ onNext }) {
  const [data, setData] = useState({});

  return <Form onSubmit={() => onNext(data)} />;
}

// ✅ CORRECT: Lift state to parent for preservation
function Wizard() {
  const [formData, setFormData] = useState({});

  return (
    <FormStep
      initialData={formData}
      onSubmit={(data) => {
        setFormData(data);
        goToNextStep();
      }}
    />
  );
}
```

### 3. Not Validating Before Step Transitions

```tsx
// ❌ WRONG: Allowing progression without validation
<Button onClick={() => setStep(step + 1)}>Next</Button>

// ✅ CORRECT: Validate before allowing progression
const handleNext = async () => {
  const isValid = await form.trigger();
  if (isValid) {
    setStep(step + 1);
  }
};

<Button onClick={handleNext}>Next</Button>
```

---

## Next Steps

Proceed to **[15-FRONTEND-APPROVAL-DASHBOARD.md](./15-FRONTEND-APPROVAL-DASHBOARD.md)** for the approval dashboard implementation.
