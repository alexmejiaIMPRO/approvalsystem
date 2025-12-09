# 20. Optimization & Scaling

## Why This Matters (Senior Perspective)

Performance optimization and scaling are essential for production systems. A senior developer understands that:

1. **Measure First**: Optimize based on data, not assumptions
2. **Scale Appropriately**: Right-size infrastructure for actual needs
3. **Plan for Growth**: Architecture should support horizontal scaling
4. **Monitor Continuously**: Performance regression detection is critical

This module covers performance optimization techniques and scaling strategies for the approval system.

---

## Performance Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                      PERFORMANCE OPTIMIZATION LAYERS                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  APPLICATION LAYER                                                          │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │ - Query optimization                                                 │   │
│  │ - N+1 query prevention                                              │   │
│  │ - Response caching                                                  │   │
│  │ - Async processing                                                  │   │
│  │ - Connection pooling                                                │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│  DATABASE LAYER                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │ - Proper indexing                                                   │   │
│  │ - Query analysis (EXPLAIN)                                          │   │
│  │ - Read replicas (future)                                            │   │
│  │ - Connection management                                             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│  INFRASTRUCTURE LAYER                                                       │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │ - Load balancing                                                    │   │
│  │ - CDN for static assets                                             │   │
│  │ - Horizontal pod autoscaling                                        │   │
│  │ - Resource limits                                                   │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│  FRONTEND LAYER                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │ - Bundle optimization                                               │   │
│  │ - Code splitting                                                    │   │
│  │ - Image optimization                                                │   │
│  │ - Client-side caching                                               │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Database Optimization

### Index Strategy

```go
// internal/models/indexes.go
// Database index definitions for optimal query performance

package models

import (
    "gorm.io/gorm"
)

// CreateIndexes creates optimized indexes for the database.
// Run this after initial migration for better query performance.
func CreateIndexes(db *gorm.DB) error {
    // =========================================================================
    // REQUEST TABLE INDEXES
    // =========================================================================

    // Index for listing requests by company (multi-tenant queries)
    // This is the most common query pattern
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_requests_company_status
             ON requests(company_id, status, created_at DESC)`)

    // Index for user's own requests (My Requests page)
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_requests_requester
             ON requests(requester_id, status, created_at DESC)`)

    // Index for filtering by form template
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_requests_template
             ON requests(company_id, form_template_id, status)`)

    // =========================================================================
    // APPROVAL TABLE INDEXES
    // =========================================================================

    // Index for pending approvals by user (Approval Dashboard)
    // This is a critical query for approvers
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_approvals_pending
             ON approvals(approver_id, status) WHERE status = 'pending'`)

    // Index for approval history
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_approvals_history
             ON approvals(approver_id, responded_at DESC) WHERE responded_at IS NOT NULL`)

    // Index for request's approvals (detail view)
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_approvals_request
             ON approvals(request_id, step_number)`)

    // =========================================================================
    // USER TABLE INDEXES
    // =========================================================================

    // Index for authentication (login)
    db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email
             ON users(email) WHERE deleted_at IS NULL`)

    // Index for user listing by company
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_users_company
             ON users(company_id, is_active)`)

    // =========================================================================
    // NOTIFICATION TABLE INDEXES
    // =========================================================================

    // Index for unread notifications (badge count, list)
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_notifications_unread
             ON notifications(user_id, created_at DESC) WHERE in_app_read_at IS NULL`)

    // =========================================================================
    // AUDIT LOG INDEXES
    // =========================================================================

    // Index for audit log queries
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_audit_company_time
             ON audit_logs(company_id, created_at DESC)`)

    // Index for resource history
    db.Exec(`CREATE INDEX IF NOT EXISTS idx_audit_resource
             ON audit_logs(resource_type, resource_id, created_at DESC)`)

    return nil
}
```

### Query Optimization Patterns

```go
// internal/services/request_service_optimized.go
// Optimized query patterns for request operations

package services

import (
    "context"

    "gorm.io/gorm"

    "approvalsystem/internal/dto"
    "approvalsystem/internal/models"
)

// =============================================================================
// OPTIMIZED LIST QUERIES
// =============================================================================

// ListOptimized retrieves requests with optimized loading patterns.
//
// Optimization Techniques:
// 1. Select only needed columns
// 2. Use preloading with constraints
// 3. Avoid N+1 queries
// 4. Use covering indexes
func (s *RequestService) ListOptimized(
    ctx context.Context,
    companyID uint,
    params *dto.RequestListParams,
) (*dto.RequestListResponse, error) {
    params.SetDefaults()

    // Start with a base query selecting only needed columns
    // This reduces data transfer and memory usage
    query := s.db.
        Model(&models.Request{}).
        Select(`
            requests.id,
            requests.title,
            requests.status,
            requests.priority,
            requests.current_step,
            requests.created_at,
            requests.completed_at,
            requests.requester_id,
            requests.form_template_id
        `).
        Where("requests.company_id = ?", companyID)

    // Apply filters (these use the compound index)
    if params.Status != "" {
        query = query.Where("requests.status = ?", params.Status)
    }

    if params.FormTemplateID != 0 {
        query = query.Where("requests.form_template_id = ?", params.FormTemplateID)
    }

    if params.RequesterID != 0 {
        query = query.Where("requests.requester_id = ?", params.RequesterID)
    }

    // Count uses the same filters (can use covering index)
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, err
    }

    // Apply sorting (use indexed column order)
    query = query.Order("requests.created_at DESC")

    // Apply pagination
    offset := (params.Page - 1) * params.PageSize
    query = query.Offset(offset).Limit(params.PageSize)

    // Load requests
    var requests []models.Request
    if err := query.Find(&requests).Error; err != nil {
        return nil, err
    }

    // Batch load associations to avoid N+1
    // This is more efficient than individual preloads
    if len(requests) > 0 {
        requestIDs := make([]uint, len(requests))
        requesterIDs := make([]uint, len(requests))
        templateIDs := make([]uint, len(requests))

        for i, r := range requests {
            requestIDs[i] = r.ID
            requesterIDs[i] = r.RequesterID
            templateIDs[i] = r.FormTemplateID
        }

        // Batch load requesters
        var requesters []models.User
        s.db.Select("id, first_name, last_name, email").
            Where("id IN ?", unique(requesterIDs)).
            Find(&requesters)

        requesterMap := make(map[uint]models.User)
        for _, u := range requesters {
            requesterMap[u.ID] = u
        }

        // Batch load templates
        var templates []models.FormTemplate
        s.db.Select("id, name, category").
            Where("id IN ?", unique(templateIDs)).
            Find(&templates)

        templateMap := make(map[uint]models.FormTemplate)
        for _, t := range templates {
            templateMap[t.ID] = t
        }

        // Assign to requests
        for i := range requests {
            requests[i].Requester = requesterMap[requests[i].RequesterID]
            requests[i].FormTemplate = templateMap[requests[i].FormTemplateID]
        }
    }

    // Convert to response DTOs
    responses := make([]dto.RequestResponse, len(requests))
    for i, r := range requests {
        responses[i] = dto.ToRequestResponse(&r)
    }

    return &dto.RequestListResponse{
        Requests:   responses,
        Total:      total,
        Page:       params.Page,
        PageSize:   params.PageSize,
        TotalPages: (int(total) + params.PageSize - 1) / params.PageSize,
    }, nil
}

// unique returns unique values from a slice
func unique(slice []uint) []uint {
    seen := make(map[uint]bool)
    result := make([]uint, 0)
    for _, v := range slice {
        if !seen[v] {
            seen[v] = true
            result = append(result, v)
        }
    }
    return result
}

// =============================================================================
// AVOIDING N+1 QUERIES
// =============================================================================

// GetPendingApprovalsOptimized demonstrates N+1 prevention.
//
// BAD PATTERN (N+1):
//   approvals := db.Find(&Approval{})
//   for _, a := range approvals {
//       db.Find(&a.Request)  // N additional queries!
//   }
//
// GOOD PATTERN (2 queries):
//   approvals := db.Preload("Request").Find(&Approval{})
func (s *ApprovalService) GetPendingApprovalsOptimized(
    ctx context.Context,
    companyID uint,
    userID uint,
) ([]models.Approval, error) {
    var approvals []models.Approval

    // Single query with joins (more efficient than multiple preloads)
    err := s.db.
        Joins("Request", s.db.Select("id, title, priority, created_at, requester_id, form_template_id").
            Where("requests.company_id = ?", companyID)).
        Joins("Request.Requester", s.db.Select("id, first_name, last_name, email")).
        Joins("Request.FormTemplate", s.db.Select("id, name, category")).
        Where("approvals.approver_id = ? AND approvals.status = ?", userID, "pending").
        Order("approvals.created_at ASC").
        Find(&approvals).Error

    return approvals, err
}
```

---

## Response Caching

### Cache Service

```go
// internal/services/cache_service.go
// In-memory cache for frequently accessed data

package services

import (
    "sync"
    "time"
)

// =============================================================================
// CACHE SERVICE
// =============================================================================

// CacheService provides in-memory caching with TTL support.
// For larger deployments, consider Redis or Memcached.
type CacheService struct {
    items map[string]*cacheItem
    mu    sync.RWMutex
}

type cacheItem struct {
    value      interface{}
    expiration time.Time
}

// NewCacheService creates a new cache service.
func NewCacheService() *CacheService {
    cache := &CacheService{
        items: make(map[string]*cacheItem),
    }

    // Start cleanup goroutine
    go cache.cleanup()

    return cache
}

// Get retrieves a value from cache.
func (c *CacheService) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()

    item, found := c.items[key]
    if !found {
        return nil, false
    }

    if time.Now().After(item.expiration) {
        return nil, false
    }

    return item.value, true
}

// Set stores a value in cache with TTL.
func (c *CacheService) Set(key string, value interface{}, ttl time.Duration) {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.items[key] = &cacheItem{
        value:      value,
        expiration: time.Now().Add(ttl),
    }
}

// Delete removes a value from cache.
func (c *CacheService) Delete(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()

    delete(c.items, key)
}

// DeletePrefix removes all keys with a given prefix.
// Useful for invalidating related cache entries.
func (c *CacheService) DeletePrefix(prefix string) {
    c.mu.Lock()
    defer c.mu.Unlock()

    for key := range c.items {
        if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
            delete(c.items, key)
        }
    }
}

// cleanup removes expired items periodically.
func (c *CacheService) cleanup() {
    ticker := time.NewTicker(5 * time.Minute)
    for range ticker.C {
        c.mu.Lock()
        now := time.Now()
        for key, item := range c.items {
            if now.After(item.expiration) {
                delete(c.items, key)
            }
        }
        c.mu.Unlock()
    }
}

// =============================================================================
// CACHE PATTERNS
// =============================================================================

// CacheKey generates a cache key for common patterns.
func CacheKey(prefix string, parts ...interface{}) string {
    key := prefix
    for _, part := range parts {
        key += fmt.Sprintf(":%v", part)
    }
    return key
}

// Example usage in services:
//
// func (s *FormTemplateService) GetByID(companyID, id uint) (*models.FormTemplate, error) {
//     cacheKey := CacheKey("form_template", companyID, id)
//
//     // Try cache first
//     if cached, found := s.cache.Get(cacheKey); found {
//         return cached.(*models.FormTemplate), nil
//     }
//
//     // Load from database
//     var template models.FormTemplate
//     err := s.db.Where("company_id = ? AND id = ?", companyID, id).First(&template).Error
//     if err != nil {
//         return nil, err
//     }
//
//     // Store in cache
//     s.cache.Set(cacheKey, &template, 5*time.Minute)
//
//     return &template, nil
// }
```

### HTTP Response Caching

```go
// internal/middleware/cache_middleware.go
// HTTP response caching middleware

package middleware

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"

    "approvalsystem/internal/services"
)

// CacheMiddleware caches GET responses.
func CacheMiddleware(cache *services.CacheService, ttl time.Duration) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Only cache GET requests
        if c.Request.Method != http.MethodGet {
            c.Next()
            return
        }

        // Skip if user-specific (has auth)
        if c.GetHeader("Authorization") != "" {
            // For authenticated requests, include user ID in cache key
            claims := GetClaims(c)
            if claims == nil {
                c.Next()
                return
            }
        }

        // Generate cache key from URL
        cacheKey := generateCacheKey(c)

        // Try to get from cache
        if cached, found := cache.Get(cacheKey); found {
            response := cached.(*cachedResponse)
            for k, v := range response.Headers {
                c.Header(k, v)
            }
            c.Header("X-Cache", "HIT")
            c.Data(response.Status, response.ContentType, response.Body)
            c.Abort()
            return
        }

        // Capture response
        writer := &responseCapture{
            ResponseWriter: c.Writer,
            body:           &bytes.Buffer{},
        }
        c.Writer = writer

        c.Next()

        // Only cache successful responses
        if writer.status >= 200 && writer.status < 300 {
            response := &cachedResponse{
                Status:      writer.status,
                ContentType: writer.Header().Get("Content-Type"),
                Headers:     make(map[string]string),
                Body:        writer.body.Bytes(),
            }

            // Copy relevant headers
            for _, header := range []string{"Content-Type", "ETag"} {
                if v := writer.Header().Get(header); v != "" {
                    response.Headers[header] = v
                }
            }

            cache.Set(cacheKey, response, ttl)
        }

        c.Header("X-Cache", "MISS")
    }
}

type cachedResponse struct {
    Status      int
    ContentType string
    Headers     map[string]string
    Body        []byte
}

type responseCapture struct {
    gin.ResponseWriter
    body   *bytes.Buffer
    status int
}

func (r *responseCapture) Write(b []byte) (int, error) {
    r.body.Write(b)
    return r.ResponseWriter.Write(b)
}

func (r *responseCapture) WriteHeader(code int) {
    r.status = code
    r.ResponseWriter.WriteHeader(code)
}

func generateCacheKey(c *gin.Context) string {
    // Hash the full URL including query params
    hash := sha256.Sum256([]byte(c.Request.URL.String()))
    return "http:" + hex.EncodeToString(hash[:])
}
```

---

## Frontend Optimization

### next.config.js (Optimized)

```javascript
// next.config.js
// Next.js configuration with performance optimizations

/** @type {import('next').NextConfig} */
const nextConfig = {
  // Enable standalone output for smaller Docker images
  output: "standalone",

  // Compiler optimizations
  compiler: {
    // Remove console.log in production
    removeConsole: process.env.NODE_ENV === "production",
  },

  // Image optimization
  images: {
    formats: ["image/avif", "image/webp"],
    deviceSizes: [640, 750, 828, 1080, 1200, 1920],
    imageSizes: [16, 32, 48, 64, 96, 128, 256],
    minimumCacheTTL: 60 * 60 * 24, // 24 hours
  },

  // Headers for caching static assets
  async headers() {
    return [
      {
        source: "/:all*(svg|jpg|png|webp|avif)",
        headers: [
          {
            key: "Cache-Control",
            value: "public, max-age=31536000, immutable",
          },
        ],
      },
      {
        source: "/_next/static/:path*",
        headers: [
          {
            key: "Cache-Control",
            value: "public, max-age=31536000, immutable",
          },
        ],
      },
    ];
  },

  // Experimental features for performance
  experimental: {
    // Optimize package imports
    optimizePackageImports: [
      "lucide-react",
      "@radix-ui/react-icons",
      "date-fns",
    ],
  },

  // Bundle analyzer (enable with ANALYZE=true)
  ...(process.env.ANALYZE === "true" && {
    webpack: (config, { isServer }) => {
      const { BundleAnalyzerPlugin } = require("webpack-bundle-analyzer");
      config.plugins.push(
        new BundleAnalyzerPlugin({
          analyzerMode: "static",
          reportFilename: isServer
            ? "../analyze/server.html"
            : "./analyze/client.html",
        })
      );
      return config;
    },
  }),
};

module.exports = nextConfig;
```

### React Query Configuration

```tsx
// lib/query-client.ts
// Optimized React Query configuration

import { QueryClient } from "@tanstack/react-query";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // Data is considered fresh for 30 seconds
      staleTime: 30 * 1000,

      // Cache data for 5 minutes
      gcTime: 5 * 60 * 1000,

      // Retry failed requests 3 times with exponential backoff
      retry: 3,
      retryDelay: (attemptIndex) => Math.min(1000 * 2 ** attemptIndex, 30000),

      // Don't refetch on window focus in production
      refetchOnWindowFocus: process.env.NODE_ENV === "development",

      // Enable background refetching
      refetchOnMount: "always",
    },
    mutations: {
      // Retry mutations once
      retry: 1,
    },
  },
});

// Prefetch commonly needed data
export function prefetchCommonData() {
  // Prefetch form templates (needed for new request page)
  queryClient.prefetchQuery({
    queryKey: ["form-templates", "active"],
    queryFn: () => fetch("/api/form-templates?is_active=true").then((r) => r.json()),
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}
```

### Code Splitting

```tsx
// app/(dashboard)/layout.tsx
// Dynamic imports for code splitting

import dynamic from "next/dynamic";
import { Suspense } from "react";

// Lazy load heavy components
const NotificationBell = dynamic(
  () => import("@/components/notifications/notification-bell").then((mod) => mod.NotificationBell),
  {
    ssr: false, // Client-only component
    loading: () => <div className="h-8 w-8 animate-pulse bg-muted rounded" />,
  }
);

const CommandPalette = dynamic(
  () => import("@/components/command-palette").then((mod) => mod.CommandPalette),
  {
    ssr: false,
  }
);

export default function DashboardLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex h-screen">
      <Sidebar />
      <div className="flex-1 flex flex-col">
        <Header>
          <Suspense fallback={null}>
            <NotificationBell />
          </Suspense>
        </Header>
        <main className="flex-1 overflow-auto p-6">{children}</main>
      </div>
      <Suspense fallback={null}>
        <CommandPalette />
      </Suspense>
    </div>
  );
}
```

---

## Horizontal Scaling

### Kubernetes HPA Configuration

```yaml
# k8s/hpa.yaml
# Horizontal Pod Autoscaler configuration

apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: approval-api-hpa
  namespace: approval-system
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: approval-api
  minReplicas: 2
  maxReplicas: 10
  metrics:
    # Scale based on CPU usage
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    # Scale based on memory usage
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
    # Scale based on request rate (custom metric)
    - type: Pods
      pods:
        metric:
          name: http_requests_per_second
        target:
          type: AverageValue
          averageValue: "100"
  behavior:
    scaleUp:
      stabilizationWindowSeconds: 60
      policies:
        - type: Pods
          value: 2
          periodSeconds: 60
    scaleDown:
      stabilizationWindowSeconds: 300
      policies:
        - type: Percent
          value: 25
          periodSeconds: 120

---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: approval-frontend-hpa
  namespace: approval-system
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: approval-frontend
  minReplicas: 2
  maxReplicas: 5
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
```

---

## Performance Monitoring

### Prometheus Metrics

```go
// internal/metrics/metrics.go
// Prometheus metrics for performance monitoring

package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    // HTTP request duration histogram
    HTTPRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration in seconds",
            Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
        },
        []string{"method", "path", "status"},
    )

    // HTTP requests total counter
    HTTPRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "path", "status"},
    )

    // Database query duration
    DBQueryDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "db_query_duration_seconds",
            Help:    "Database query duration in seconds",
            Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
        },
        []string{"operation", "table"},
    )

    // Active requests gauge
    ActiveRequests = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "http_active_requests",
            Help: "Number of active HTTP requests",
        },
    )

    // Approval processing time
    ApprovalProcessingTime = promauto.NewHistogram(
        prometheus.HistogramOpts{
            Name:    "approval_processing_seconds",
            Help:    "Time to process an approval decision",
            Buckets: []float64{.01, .025, .05, .1, .25, .5, 1, 2.5},
        },
    )

    // Cache hit ratio
    CacheHits = promauto.NewCounter(
        prometheus.CounterOpts{
            Name: "cache_hits_total",
            Help: "Total number of cache hits",
        },
    )

    CacheMisses = promauto.NewCounter(
        prometheus.CounterOpts{
            Name: "cache_misses_total",
            Help: "Total number of cache misses",
        },
    )
)
```

### Metrics Middleware

```go
// internal/middleware/metrics_middleware.go
// Middleware to collect HTTP metrics

package middleware

import (
    "strconv"
    "time"

    "github.com/gin-gonic/gin"

    "approvalsystem/internal/metrics"
)

// MetricsMiddleware collects HTTP metrics.
func MetricsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Track active requests
        metrics.ActiveRequests.Inc()
        defer metrics.ActiveRequests.Dec()

        // Start timer
        start := time.Now()

        // Process request
        c.Next()

        // Calculate duration
        duration := time.Since(start).Seconds()

        // Get path template (not actual path to avoid high cardinality)
        path := c.FullPath()
        if path == "" {
            path = "unknown"
        }

        status := strconv.Itoa(c.Writer.Status())
        method := c.Request.Method

        // Record metrics
        metrics.HTTPRequestDuration.WithLabelValues(method, path, status).Observe(duration)
        metrics.HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()
    }
}
```

---

## Performance Benchmarks

### Load Testing Script

```go
// cmd/loadtest/main.go
// Load testing tool for the API

package main

import (
    "bytes"
    "encoding/json"
    "flag"
    "fmt"
    "net/http"
    "sync"
    "time"
)

func main() {
    baseURL := flag.String("url", "http://localhost:8080", "Base URL")
    concurrency := flag.Int("c", 10, "Number of concurrent workers")
    duration := flag.Duration("d", 30*time.Second, "Test duration")
    token := flag.String("token", "", "JWT token for authentication")
    flag.Parse()

    results := make(chan requestResult, 10000)
    var wg sync.WaitGroup

    // Start workers
    stop := make(chan struct{})
    for i := 0; i < *concurrency; i++ {
        wg.Add(1)
        go worker(*baseURL, *token, results, stop, &wg)
    }

    // Run for duration
    time.Sleep(*duration)
    close(stop)
    wg.Wait()
    close(results)

    // Analyze results
    var total, success, errors int
    var totalDuration time.Duration
    var maxDuration time.Duration
    var minDuration = time.Hour

    for r := range results {
        total++
        totalDuration += r.duration
        if r.err != nil {
            errors++
        } else {
            success++
        }
        if r.duration > maxDuration {
            maxDuration = r.duration
        }
        if r.duration < minDuration {
            minDuration = r.duration
        }
    }

    // Print results
    fmt.Println("=== Load Test Results ===")
    fmt.Printf("Total Requests: %d\n", total)
    fmt.Printf("Successful: %d (%.1f%%)\n", success, float64(success)/float64(total)*100)
    fmt.Printf("Errors: %d\n", errors)
    fmt.Printf("Requests/sec: %.1f\n", float64(total)/duration.Seconds())
    fmt.Printf("Avg Latency: %v\n", totalDuration/time.Duration(total))
    fmt.Printf("Min Latency: %v\n", minDuration)
    fmt.Printf("Max Latency: %v\n", maxDuration)
}

type requestResult struct {
    duration time.Duration
    err      error
}

func worker(baseURL, token string, results chan<- requestResult, stop <-chan struct{}, wg *sync.WaitGroup) {
    defer wg.Done()

    client := &http.Client{Timeout: 10 * time.Second}

    for {
        select {
        case <-stop:
            return
        default:
            start := time.Now()
            err := makeRequest(client, baseURL, token)
            results <- requestResult{
                duration: time.Since(start),
                err:      err,
            }
        }
    }
}

func makeRequest(client *http.Client, baseURL, token string) error {
    // Example: List pending approvals
    req, _ := http.NewRequest("GET", baseURL+"/api/approvals/pending", nil)
    req.Header.Set("Authorization", "Bearer "+token)

    resp, err := client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 400 {
        return fmt.Errorf("status %d", resp.StatusCode)
    }

    return nil
}
```

---

## Performance Targets

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                      PERFORMANCE TARGETS                                     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  API ENDPOINTS                                                              │
│  ├── P50 Latency: < 50ms                                                   │
│  ├── P95 Latency: < 200ms                                                  │
│  ├── P99 Latency: < 500ms                                                  │
│  └── Error Rate: < 0.1%                                                    │
│                                                                              │
│  DATABASE                                                                   │
│  ├── Query P50: < 10ms                                                     │
│  ├── Query P95: < 50ms                                                     │
│  └── Connection Pool Usage: < 80%                                          │
│                                                                              │
│  FRONTEND                                                                   │
│  ├── First Contentful Paint: < 1.5s                                       │
│  ├── Time to Interactive: < 3.5s                                          │
│  ├── Largest Contentful Paint: < 2.5s                                     │
│  └── Cumulative Layout Shift: < 0.1                                       │
│                                                                              │
│  THROUGHPUT                                                                 │
│  ├── Requests/sec per pod: 200+                                            │
│  ├── Concurrent users: 1000+                                               │
│  └── Peak load handling: 3x normal                                         │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Common Performance Pitfalls

### 1. N+1 Query Problem

```go
// ❌ BAD: N+1 queries
func getRequestsWithUsers(db *gorm.DB) []Request {
    var requests []Request
    db.Find(&requests)

    for i := range requests {
        db.First(&requests[i].Requester, requests[i].RequesterID) // N extra queries!
    }
    return requests
}

// ✅ GOOD: Single query with preload
func getRequestsWithUsers(db *gorm.DB) []Request {
    var requests []Request
    db.Preload("Requester").Find(&requests)
    return requests
}
```

### 2. Missing Indexes

```sql
-- ❌ BAD: Query without index
SELECT * FROM approvals WHERE approver_id = 123 AND status = 'pending';
-- Full table scan!

-- ✅ GOOD: Add compound index
CREATE INDEX idx_approvals_pending ON approvals(approver_id, status);
```

### 3. Large Payloads

```go
// ❌ BAD: Returning all fields
func (h *Handler) ListRequests(c *gin.Context) {
    var requests []Request
    db.Find(&requests) // Returns everything including large JSON fields
    c.JSON(200, requests)
}

// ✅ GOOD: Select only needed fields
func (h *Handler) ListRequests(c *gin.Context) {
    var requests []RequestSummary
    db.Model(&Request{}).
        Select("id, title, status, created_at").
        Find(&requests)
    c.JSON(200, requests)
}
```

---

## Conclusion

This guide has covered the complete implementation of an Enterprise Approval & Request Management System, from architecture decisions through optimization. Key takeaways:

1. **Architecture**: Clean Architecture with clear separation of concerns
2. **Multi-tenancy**: Row-level isolation with company_id on every table
3. **Security**: JWT authentication with RBAC permissions
4. **Workflows**: Flexible state machine for approval processing
5. **Performance**: Proper indexing, caching, and query optimization
6. **Testing**: Comprehensive testing strategy at all levels
7. **Deployment**: Container-based deployment with CI/CD

The system is designed to scale horizontally and can be extended with additional features as needed.

---

## Quick Reference

| Component | Technology |
|-----------|------------|
| Backend | Go + Gin + GORM |
| Frontend | Next.js 14 + TypeScript |
| Database | SQLite (upgradeable to PostgreSQL) |
| Styling | Tailwind CSS + shadcn/ui |
| Auth | JWT + Refresh Tokens |
| Testing | Go testing + Jest + Playwright |
| Deployment | Docker + Kubernetes |

---

**End of Development Guide**
