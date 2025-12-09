# 09 - Dynamic Form Builder

## Table of Contents
1. [Why This Matters (Senior Perspective)](#why-this-matters-senior-perspective)
2. [Form Schema Design](#form-schema-design)
3. [Form Template Service](#form-template-service)
4. [Form Validation Engine](#form-validation-engine)
5. [Backend Implementation](#backend-implementation)
6. [Frontend Form Renderer](#frontend-form-renderer)
7. [Frontend Form Builder](#frontend-form-builder)
8. [Complete Data Flow](#complete-data-flow)
9. [Common Mid-Level Mistakes](#common-mid-level-mistakes)

---

## Why This Matters (Senior Perspective)

Dynamic forms allow non-technical users to create custom request types without code changes:

```
STATIC FORMS (Bad for SaaS):
├── Each form type requires code changes
├── Deployments needed for new request types
├── Can't customize per company
└── Doesn't scale

DYNAMIC FORMS (Our Approach):
├── Forms defined as JSON schema
├── Rendered dynamically at runtime
├── Each company customizes their forms
├── Validation rules in schema
└── No code changes for new form types
```

---

## Form Schema Design

### Field Types

```typescript
// ============================================
// SUPPORTED FIELD TYPES
// ============================================

type FieldType =
  | 'text'           // Single line text
  | 'textarea'       // Multi-line text
  | 'number'         // Integer numbers
  | 'decimal'        // Decimal numbers
  | 'date'           // Date picker
  | 'datetime'       // Date and time picker
  | 'select'         // Dropdown select
  | 'multiselect'    // Multi-select dropdown
  | 'radio'          // Radio buttons
  | 'checkbox'       // Single checkbox (boolean)
  | 'checkboxgroup'  // Multiple checkboxes
  | 'file'           // File upload
  | 'user_select'    // Select user from company
  | 'department_select' // Select department
```

### Complete Field Schema

```go
// ============================================
// FILE: internal/models/form_field.go
// PURPOSE: Form field JSON structure
// ============================================

package models

// FormField represents a single form field definition
type FormField struct {
    // Unique identifier (snake_case)
    // USAGE: Key in form_data JSON when submitted
    ID string `json:"id"`

    // Field type
    Type string `json:"type"`

    // Display label
    Label string `json:"label"`

    // Placeholder text
    Placeholder string `json:"placeholder,omitempty"`

    // Help text shown below field
    HelpText string `json:"help_text,omitempty"`

    // Whether field is required
    Required bool `json:"required"`

    // Default value
    DefaultValue interface{} `json:"default_value,omitempty"`

    // Options for select/radio/checkbox types
    Options []FieldOption `json:"options,omitempty"`

    // Validation rules
    Validation *FieldValidation `json:"validation,omitempty"`

    // Conditional display
    Conditional *FieldCondition `json:"conditional,omitempty"`

    // Display order
    Order int `json:"order"`

    // Width in form layout
    Width string `json:"width"` // "full", "half", "third"
}

// FieldOption for select/radio fields
type FieldOption struct {
    Value string `json:"value"`
    Label string `json:"label"`
}

// FieldValidation rules
type FieldValidation struct {
    // Number validations
    Min *float64 `json:"min,omitempty"`
    Max *float64 `json:"max,omitempty"`

    // String length validations
    MinLength *int `json:"min_length,omitempty"`
    MaxLength *int `json:"max_length,omitempty"`

    // Pattern validation (regex)
    Pattern        string `json:"pattern,omitempty"`
    PatternMessage string `json:"pattern_message,omitempty"`

    // Date validations
    MinDate string `json:"min_date,omitempty"` // "today", "YYYY-MM-DD", "field:other_field"
    MaxDate string `json:"max_date,omitempty"`

    // File validations
    AllowedFileTypes []string `json:"allowed_file_types,omitempty"`
    MaxFileSizeMB    float64  `json:"max_file_size_mb,omitempty"`
}

// FieldCondition for conditional display
type FieldCondition struct {
    Field    string      `json:"field"`    // ID of field to check
    Operator string      `json:"operator"` // "eq", "neq", "in", "gt", "lt"
    Value    interface{} `json:"value"`    // Value to compare against
}
```

### Example Form Definition

```json
{
  "name": "Leave Request Form",
  "description": "Request time off from work",
  "fields": [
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
      "order": 1,
      "width": "full"
    },
    {
      "id": "start_date",
      "type": "date",
      "label": "Start Date",
      "required": true,
      "validation": {
        "min_date": "today"
      },
      "order": 2,
      "width": "half"
    },
    {
      "id": "end_date",
      "type": "date",
      "label": "End Date",
      "required": true,
      "validation": {
        "min_date": "field:start_date"
      },
      "order": 3,
      "width": "half"
    },
    {
      "id": "half_day",
      "type": "checkbox",
      "label": "Half day only",
      "required": false,
      "order": 4,
      "width": "full"
    },
    {
      "id": "reason",
      "type": "textarea",
      "label": "Reason",
      "placeholder": "Please explain the reason for your leave",
      "required": false,
      "validation": {
        "max_length": 500
      },
      "order": 5,
      "width": "full"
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
      "order": 6,
      "width": "full"
    }
  ]
}
```

---

## Form Template Service

```go
// ============================================
// FILE: internal/services/form_template_service.go
// PURPOSE: Form template CRUD operations
// ============================================

package services

import (
    "context"
    "encoding/json"

    "gorm.io/datatypes"
    "gorm.io/gorm"

    "github.com/yourcompany/approval-system/internal/database"
    "github.com/yourcompany/approval-system/internal/middleware"
    "github.com/yourcompany/approval-system/internal/models"
    apperrors "github.com/yourcompany/approval-system/pkg/errors"
)

type FormTemplateService struct {
    db *gorm.DB
}

func NewFormTemplateService(db *gorm.DB) *FormTemplateService {
    return &FormTemplateService{db: db}
}

// List returns all form templates for the company
func (s *FormTemplateService) List(ctx context.Context) ([]models.FormTemplate, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    var templates []models.FormTemplate
    err := s.db.
        Scopes(database.ForCompany(companyID)).
        Order("name ASC").
        Find(&templates).Error

    return templates, err
}

// GetByID returns a single form template
func (s *FormTemplateService) GetByID(ctx context.Context, id uint) (*models.FormTemplate, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    var template models.FormTemplate
    err := s.db.
        Scopes(database.ByIDAndCompany(id, companyID)).
        First(&template).Error

    if err != nil {
        return nil, apperrors.ErrNotFound
    }

    return &template, nil
}

// CreateFormTemplateInput for creating form templates
type CreateFormTemplateInput struct {
    Name        string              `json:"name" binding:"required"`
    Description string              `json:"description"`
    Fields      []models.FormField  `json:"fields" binding:"required,min=1"`
}

// Create creates a new form template
func (s *FormTemplateService) Create(ctx context.Context, input CreateFormTemplateInput) (*models.FormTemplate, error) {
    companyID := middleware.CompanyIDFromContext(ctx)

    // Validate field IDs are unique
    fieldIDs := make(map[string]bool)
    for _, field := range input.Fields {
        if fieldIDs[field.ID] {
            return nil, apperrors.NewValidationError("fields", "Duplicate field ID: "+field.ID)
        }
        fieldIDs[field.ID] = true
    }

    // Convert fields to JSON
    fieldsJSON, err := json.Marshal(input.Fields)
    if err != nil {
        return nil, err
    }

    template := &models.FormTemplate{
        CompanyID:   companyID,
        Name:        input.Name,
        Description: input.Description,
        Fields:      datatypes.JSON(fieldsJSON),
        IsActive:    true,
        Version:     1,
    }

    if err := s.db.Create(template).Error; err != nil {
        return nil, err
    }

    return template, nil
}

// Update updates a form template
type UpdateFormTemplateInput struct {
    Name        *string             `json:"name,omitempty"`
    Description *string             `json:"description,omitempty"`
    Fields      []models.FormField  `json:"fields,omitempty"`
    IsActive    *bool               `json:"is_active,omitempty"`
}

func (s *FormTemplateService) Update(ctx context.Context, id uint, input UpdateFormTemplateInput) (*models.FormTemplate, error) {
    template, err := s.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    updates := make(map[string]interface{})

    if input.Name != nil {
        updates["name"] = *input.Name
    }
    if input.Description != nil {
        updates["description"] = *input.Description
    }
    if input.IsActive != nil {
        updates["is_active"] = *input.IsActive
    }
    if len(input.Fields) > 0 {
        fieldsJSON, _ := json.Marshal(input.Fields)
        updates["fields"] = datatypes.JSON(fieldsJSON)
        updates["version"] = template.Version + 1
    }

    if len(updates) > 0 {
        if err := s.db.Model(template).Updates(updates).Error; err != nil {
            return nil, err
        }
    }

    return s.GetByID(ctx, id)
}
```

---

## Form Validation Engine

```go
// ============================================
// FILE: internal/services/form_validator.go
// PURPOSE: Validate form data against form schema
// ============================================

package services

import (
    "encoding/json"
    "fmt"
    "regexp"
    "strconv"
    "strings"
    "time"

    "github.com/yourcompany/approval-system/internal/models"
    apperrors "github.com/yourcompany/approval-system/pkg/errors"
)

type FormValidator struct{}

func NewFormValidator() *FormValidator {
    return &FormValidator{}
}

// ValidateFormData validates submitted form data against template
// PARAMETERS:
//   - template: Form template with field definitions
//   - data: Submitted form data (JSON object)
// RETURNS:
//   - error: Validation errors (nil if valid)
func (v *FormValidator) ValidateFormData(
    template *models.FormTemplate,
    data map[string]interface{},
) error {
    // Parse fields from template
    var fields []models.FormField
    if err := json.Unmarshal(template.Fields, &fields); err != nil {
        return apperrors.Wrap(err, "invalid form template")
    }

    validationErrors := make(map[string]string)

    for _, field := range fields {
        // Check conditional visibility
        if field.Conditional != nil {
            if !v.evaluateCondition(field.Conditional, data) {
                continue // Skip validation for hidden fields
            }
        }

        value, exists := data[field.ID]

        // Required validation
        if field.Required {
            if !exists || v.isEmpty(value) {
                validationErrors[field.ID] = fmt.Sprintf("%s is required", field.Label)
                continue
            }
        }

        // Skip further validation if no value
        if !exists || v.isEmpty(value) {
            continue
        }

        // Type-specific validation
        if err := v.validateFieldValue(field, value); err != nil {
            validationErrors[field.ID] = err.Error()
        }

        // Custom validation rules
        if field.Validation != nil {
            if err := v.validateRules(field, value, data); err != nil {
                validationErrors[field.ID] = err.Error()
            }
        }
    }

    if len(validationErrors) > 0 {
        return &apperrors.ValidationError{Fields: validationErrors}
    }

    return nil
}

// validateFieldValue validates value matches expected type
func (v *FormValidator) validateFieldValue(field models.FormField, value interface{}) error {
    switch field.Type {
    case "text", "textarea":
        if _, ok := value.(string); !ok {
            return fmt.Errorf("%s must be text", field.Label)
        }

    case "number":
        switch val := value.(type) {
        case float64:
            // JSON numbers are float64
        case int:
            // Direct int
        case string:
            if _, err := strconv.Atoi(val); err != nil {
                return fmt.Errorf("%s must be a number", field.Label)
            }
        default:
            return fmt.Errorf("%s must be a number", field.Label)
        }

    case "decimal":
        switch val := value.(type) {
        case float64:
            // OK
        case string:
            if _, err := strconv.ParseFloat(val, 64); err != nil {
                return fmt.Errorf("%s must be a decimal number", field.Label)
            }
        default:
            return fmt.Errorf("%s must be a decimal number", field.Label)
        }

    case "date", "datetime":
        str, ok := value.(string)
        if !ok {
            return fmt.Errorf("%s must be a date string", field.Label)
        }
        if _, err := time.Parse("2006-01-02", str); err != nil {
            if _, err := time.Parse(time.RFC3339, str); err != nil {
                return fmt.Errorf("%s must be a valid date", field.Label)
            }
        }

    case "select", "radio":
        str, ok := value.(string)
        if !ok {
            return fmt.Errorf("%s must be a string", field.Label)
        }
        // Validate against options
        valid := false
        for _, opt := range field.Options {
            if opt.Value == str {
                valid = true
                break
            }
        }
        if !valid {
            return fmt.Errorf("%s has invalid option", field.Label)
        }

    case "multiselect", "checkboxgroup":
        arr, ok := value.([]interface{})
        if !ok {
            return fmt.Errorf("%s must be an array", field.Label)
        }
        for _, item := range arr {
            str, ok := item.(string)
            if !ok {
                return fmt.Errorf("%s must contain strings", field.Label)
            }
            valid := false
            for _, opt := range field.Options {
                if opt.Value == str {
                    valid = true
                    break
                }
            }
            if !valid {
                return fmt.Errorf("%s contains invalid option: %s", field.Label, str)
            }
        }

    case "checkbox":
        if _, ok := value.(bool); !ok {
            return fmt.Errorf("%s must be true or false", field.Label)
        }
    }

    return nil
}

// validateRules validates custom validation rules
func (v *FormValidator) validateRules(
    field models.FormField,
    value interface{},
    allData map[string]interface{},
) error {
    rules := field.Validation

    // String length validation
    if str, ok := value.(string); ok {
        if rules.MinLength != nil && len(str) < *rules.MinLength {
            return fmt.Errorf("%s must be at least %d characters", field.Label, *rules.MinLength)
        }
        if rules.MaxLength != nil && len(str) > *rules.MaxLength {
            return fmt.Errorf("%s must be at most %d characters", field.Label, *rules.MaxLength)
        }
        if rules.Pattern != "" {
            re, err := regexp.Compile(rules.Pattern)
            if err == nil && !re.MatchString(str) {
                msg := rules.PatternMessage
                if msg == "" {
                    msg = fmt.Sprintf("%s has invalid format", field.Label)
                }
                return fmt.Errorf(msg)
            }
        }
    }

    // Number range validation
    if num := v.toFloat64(value); num != nil {
        if rules.Min != nil && *num < *rules.Min {
            return fmt.Errorf("%s must be at least %v", field.Label, *rules.Min)
        }
        if rules.Max != nil && *num > *rules.Max {
            return fmt.Errorf("%s must be at most %v", field.Label, *rules.Max)
        }
    }

    // Date validation
    if str, ok := value.(string); ok && (field.Type == "date" || field.Type == "datetime") {
        date, _ := time.Parse("2006-01-02", str)

        if rules.MinDate != "" {
            minDate := v.resolveDate(rules.MinDate, allData)
            if minDate != nil && date.Before(*minDate) {
                return fmt.Errorf("%s must be on or after %s", field.Label, minDate.Format("2006-01-02"))
            }
        }
        if rules.MaxDate != "" {
            maxDate := v.resolveDate(rules.MaxDate, allData)
            if maxDate != nil && date.After(*maxDate) {
                return fmt.Errorf("%s must be on or before %s", field.Label, maxDate.Format("2006-01-02"))
            }
        }
    }

    return nil
}

// evaluateCondition checks if a conditional field should be visible
func (v *FormValidator) evaluateCondition(
    cond *models.FieldCondition,
    data map[string]interface{},
) bool {
    fieldValue, exists := data[cond.Field]
    if !exists {
        return false
    }

    switch cond.Operator {
    case "eq":
        return fmt.Sprintf("%v", fieldValue) == fmt.Sprintf("%v", cond.Value)
    case "neq":
        return fmt.Sprintf("%v", fieldValue) != fmt.Sprintf("%v", cond.Value)
    case "in":
        if arr, ok := cond.Value.([]interface{}); ok {
            for _, item := range arr {
                if fmt.Sprintf("%v", fieldValue) == fmt.Sprintf("%v", item) {
                    return true
                }
            }
        }
        return false
    case "gt":
        fv := v.toFloat64(fieldValue)
        cv := v.toFloat64(cond.Value)
        return fv != nil && cv != nil && *fv > *cv
    case "lt":
        fv := v.toFloat64(fieldValue)
        cv := v.toFloat64(cond.Value)
        return fv != nil && cv != nil && *fv < *cv
    }

    return true
}

// Helper functions
func (v *FormValidator) isEmpty(value interface{}) bool {
    if value == nil {
        return true
    }
    switch val := value.(type) {
    case string:
        return strings.TrimSpace(val) == ""
    case []interface{}:
        return len(val) == 0
    }
    return false
}

func (v *FormValidator) toFloat64(value interface{}) *float64 {
    switch val := value.(type) {
    case float64:
        return &val
    case int:
        f := float64(val)
        return &f
    case string:
        if f, err := strconv.ParseFloat(val, 64); err == nil {
            return &f
        }
    }
    return nil
}

func (v *FormValidator) resolveDate(dateStr string, data map[string]interface{}) *time.Time {
    if dateStr == "today" {
        t := time.Now().Truncate(24 * time.Hour)
        return &t
    }
    if strings.HasPrefix(dateStr, "field:") {
        fieldID := strings.TrimPrefix(dateStr, "field:")
        if val, ok := data[fieldID].(string); ok {
            if t, err := time.Parse("2006-01-02", val); err == nil {
                return &t
            }
        }
        return nil
    }
    if t, err := time.Parse("2006-01-02", dateStr); err == nil {
        return &t
    }
    return nil
}
```

---

## Frontend Form Renderer

```typescript
// ============================================
// FILE: src/components/forms/dynamic-form.tsx
// PURPOSE: Render forms from JSON schema
// ============================================

'use client'

import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { FormField } from '@/types/models'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { Calendar } from '@/components/ui/calendar'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { format } from 'date-fns'
import { CalendarIcon } from 'lucide-react'
import { cn } from '@/lib/utils'

interface DynamicFormProps {
  fields: FormField[]
  onSubmit: (data: Record<string, unknown>) => void
  isSubmitting?: boolean
  defaultValues?: Record<string, unknown>
}

export function DynamicForm({
  fields,
  onSubmit,
  isSubmitting = false,
  defaultValues = {},
}: DynamicFormProps) {
  // Build Zod schema from fields
  const schema = buildZodSchema(fields)

  const form = useForm({
    resolver: zodResolver(schema),
    defaultValues,
  })

  // Watch all values for conditional fields
  const watchedValues = form.watch()

  // Check if field should be visible
  function isFieldVisible(field: FormField): boolean {
    if (!field.conditional) return true

    const { field: condField, operator, value } = field.conditional
    const fieldValue = watchedValues[condField]

    switch (operator) {
      case 'eq':
        return fieldValue === value
      case 'neq':
        return fieldValue !== value
      case 'in':
        return Array.isArray(value) && value.includes(fieldValue)
      default:
        return true
    }
  }

  // Render individual field
  function renderField(field: FormField) {
    if (!isFieldVisible(field)) return null

    const error = form.formState.errors[field.id]

    return (
      <div
        key={field.id}
        className={cn(
          'space-y-2',
          field.width === 'half' && 'col-span-1',
          field.width === 'full' && 'col-span-2',
          field.width === 'third' && 'col-span-1'
        )}
      >
        <Label htmlFor={field.id}>
          {field.label}
          {field.required && <span className="text-destructive ml-1">*</span>}
        </Label>

        {renderFieldInput(field)}

        {field.help_text && (
          <p className="text-sm text-muted-foreground">{field.help_text}</p>
        )}

        {error && (
          <p className="text-sm text-destructive">{error.message as string}</p>
        )}
      </div>
    )
  }

  // Render field input based on type
  function renderFieldInput(field: FormField) {
    const { register } = form

    switch (field.type) {
      case 'text':
        return (
          <Input
            id={field.id}
            placeholder={field.placeholder}
            {...register(field.id)}
          />
        )

      case 'textarea':
        return (
          <Textarea
            id={field.id}
            placeholder={field.placeholder}
            {...register(field.id)}
          />
        )

      case 'number':
      case 'decimal':
        return (
          <Input
            id={field.id}
            type="number"
            step={field.type === 'decimal' ? '0.01' : '1'}
            placeholder={field.placeholder}
            {...register(field.id, { valueAsNumber: true })}
          />
        )

      case 'date':
        return (
          <DatePicker
            value={watchedValues[field.id] as string}
            onChange={(date) => form.setValue(field.id, date)}
          />
        )

      case 'select':
        return (
          <Select
            value={watchedValues[field.id] as string}
            onValueChange={(value) => form.setValue(field.id, value)}
          >
            <SelectTrigger>
              <SelectValue placeholder={field.placeholder || 'Select...'} />
            </SelectTrigger>
            <SelectContent>
              {field.options?.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )

      case 'checkbox':
        return (
          <div className="flex items-center space-x-2">
            <Checkbox
              id={field.id}
              checked={watchedValues[field.id] as boolean}
              onCheckedChange={(checked) => form.setValue(field.id, checked)}
            />
            <label htmlFor={field.id} className="text-sm">
              {field.label}
            </label>
          </div>
        )

      case 'radio':
        return (
          <div className="space-y-2">
            {field.options?.map((option) => (
              <div key={option.value} className="flex items-center space-x-2">
                <input
                  type="radio"
                  id={`${field.id}-${option.value}`}
                  value={option.value}
                  {...register(field.id)}
                />
                <label htmlFor={`${field.id}-${option.value}`}>
                  {option.label}
                </label>
              </div>
            ))}
          </div>
        )

      default:
        return (
          <Input
            id={field.id}
            placeholder={field.placeholder}
            {...register(field.id)}
          />
        )
    }
  }

  // Sort fields by order
  const sortedFields = [...fields].sort((a, b) => a.order - b.order)

  return (
    <form onSubmit={form.handleSubmit(onSubmit)}>
      <div className="grid grid-cols-2 gap-4">
        {sortedFields.map(renderField)}
      </div>

      <div className="mt-6 flex justify-end">
        <Button type="submit" disabled={isSubmitting}>
          {isSubmitting ? 'Submitting...' : 'Submit'}
        </Button>
      </div>
    </form>
  )
}

// Build Zod schema from fields
function buildZodSchema(fields: FormField[]) {
  const shape: Record<string, z.ZodTypeAny> = {}

  for (const field of fields) {
    let fieldSchema: z.ZodTypeAny

    switch (field.type) {
      case 'number':
        fieldSchema = z.number()
        if (field.validation?.min !== undefined) {
          fieldSchema = (fieldSchema as z.ZodNumber).min(field.validation.min)
        }
        if (field.validation?.max !== undefined) {
          fieldSchema = (fieldSchema as z.ZodNumber).max(field.validation.max)
        }
        break

      case 'checkbox':
        fieldSchema = z.boolean()
        break

      case 'multiselect':
        fieldSchema = z.array(z.string())
        break

      default:
        fieldSchema = z.string()
        if (field.validation?.min_length) {
          fieldSchema = (fieldSchema as z.ZodString).min(field.validation.min_length)
        }
        if (field.validation?.max_length) {
          fieldSchema = (fieldSchema as z.ZodString).max(field.validation.max_length)
        }
    }

    if (!field.required) {
      fieldSchema = fieldSchema.optional()
    }

    shape[field.id] = fieldSchema
  }

  return z.object(shape)
}

// Date picker component
function DatePicker({
  value,
  onChange,
}: {
  value?: string
  onChange: (date: string) => void
}) {
  const date = value ? new Date(value) : undefined

  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          className={cn(
            'w-full justify-start text-left font-normal',
            !date && 'text-muted-foreground'
          )}
        >
          <CalendarIcon className="mr-2 h-4 w-4" />
          {date ? format(date, 'PPP') : 'Pick a date'}
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-auto p-0">
        <Calendar
          mode="single"
          selected={date}
          onSelect={(d) => d && onChange(format(d, 'yyyy-MM-dd'))}
          initialFocus
        />
      </PopoverContent>
    </Popover>
  )
}
```

---

## Complete Data Flow

```
FORM SUBMISSION DATA FLOW:

1. ADMIN creates Form Template via Builder
   └── POST /api/v1/forms → Stored as JSON in form_templates.fields

2. ADMIN creates Workflow using the Form Template
   └── Workflow references form_template_id

3. USER selects Workflow to submit request
   └── Frontend fetches form template and renders DynamicForm

4. USER fills and submits form
   ├── Frontend validates with Zod (client-side)
   ├── POST /api/v1/requests with form_data JSON
   └── Backend validates with FormValidator (server-side)

5. BACKEND stores request
   └── form_data stored as JSON in requests.form_data

6. APPROVERS view request
   └── Frontend renders form_data using same DynamicForm (read-only mode)
```

---

## Common Mid-Level Mistakes

### Mistake 1: Only Client-Side Validation

```typescript
// WRONG: Trust client validation
async function submitForm(data: any) {
  // No validation here
  await api.post('/requests', data)
}

// CORRECT: Validate on both sides
// Frontend: Zod schema validation
// Backend: FormValidator validates against template
```

### Mistake 2: Not Validating Field Options

```go
// WRONG: Accept any value for select fields
// If user submits "hacked_value" for leave_type, it's stored

// CORRECT: Validate against defined options
for _, opt := range field.Options {
    if opt.Value == str {
        valid = true
        break
    }
}
if !valid {
    return fmt.Errorf("%s has invalid option", field.Label)
}
```

---

## Next Steps

Proceed to **[10-WORKFLOW-ENGINE-CORE.md](./10-WORKFLOW-ENGINE-CORE.md)** for the workflow engine implementation.
