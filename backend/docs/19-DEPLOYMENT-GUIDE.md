# 19. Deployment Guide

## Why This Matters (Senior Perspective)

Deployment is where code meets reality. A senior developer understands that proper deployment:

1. **Ensures Reliability**: Automated, repeatable deployments reduce human error
2. **Enables Rollback**: Quick recovery from failed deployments
3. **Supports Scaling**: Infrastructure that grows with demand
4. **Maintains Security**: Secure handling of secrets and access controls

This module provides comprehensive deployment configurations for various environments.

---

## Deployment Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                       DEPLOYMENT ARCHITECTURE                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  DEVELOPMENT                    STAGING                    PRODUCTION       │
│  ┌──────────────────┐          ┌──────────────────┐       ┌──────────────┐ │
│  │ Local Docker     │          │ Cloud (Single)   │       │ Cloud (HA)   │ │
│  │ Compose          │───PR────▶│ Instance         │──Tag──▶│ Multi-Node   │ │
│  │                  │          │                  │       │              │ │
│  │ - Hot reload     │          │ - Automated      │       │ - Load       │ │
│  │ - Debug tools    │          │ - Feature flags  │       │   balanced   │ │
│  │ - Mock services  │          │ - Test data      │       │ - Auto-scale │ │
│  └──────────────────┘          └──────────────────┘       │ - HA DB      │ │
│                                                            └──────────────┘ │
│                                                                              │
│  CI/CD PIPELINE                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                                                                      │   │
│  │  Push ──▶ Lint ──▶ Test ──▶ Build ──▶ Scan ──▶ Deploy ──▶ Verify   │   │
│  │                                                                      │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Docker Configuration

### Dockerfile (Backend)

```dockerfile
# Multi-stage Dockerfile for Go backend
# Stage 1: Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Set working directory
WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO is enabled for SQLite support
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-w -s -X main.version=${VERSION:-dev}" \
    -o /app/server \
    ./cmd/server

# Stage 2: Runtime stage
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    sqlite-libs \
    tzdata

# Create non-root user for security
RUN addgroup -g 1000 appuser && \
    adduser -u 1000 -G appuser -s /bin/sh -D appuser

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server /app/server

# Copy any static files or templates if needed
# COPY --from=builder /app/templates /app/templates

# Create data directory for SQLite
RUN mkdir -p /app/data && chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
ENTRYPOINT ["/app/server"]
```

### Dockerfile (Frontend)

```dockerfile
# Multi-stage Dockerfile for Next.js frontend
# Stage 1: Dependencies
FROM node:20-alpine AS deps

WORKDIR /app

# Copy package files
COPY package.json package-lock.json ./

# Install dependencies
RUN npm ci

# Stage 2: Builder
FROM node:20-alpine AS builder

WORKDIR /app

# Copy dependencies from deps stage
COPY --from=deps /app/node_modules ./node_modules
COPY . .

# Set environment variables for build
ENV NEXT_TELEMETRY_DISABLED 1

# Build the application
RUN npm run build

# Stage 3: Runner
FROM node:20-alpine AS runner

WORKDIR /app

# Set production environment
ENV NODE_ENV production
ENV NEXT_TELEMETRY_DISABLED 1

# Create non-root user
RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nextjs

# Copy necessary files from builder
COPY --from=builder /app/public ./public
COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static

# Set ownership
RUN chown -R nextjs:nodejs /app

# Switch to non-root user
USER nextjs

# Expose port
EXPOSE 3000

# Set environment variable for port
ENV PORT 3000

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:3000/api/health || exit 1

# Start the application
CMD ["node", "server.js"]
```

### docker-compose.yml (Development)

```yaml
# Docker Compose for local development
version: "3.8"

services:
  # Backend API
  api:
    build:
      context: ./backend
      dockerfile: Dockerfile.dev
    ports:
      - "8080:8080"
    volumes:
      - ./backend:/app
      - ./data:/app/data
    environment:
      - ENV=development
      - PORT=8080
      - DATABASE_PATH=/app/data/approval.db
      - JWT_SECRET=dev-secret-change-in-production
      - JWT_EXPIRY=24h
      - REFRESH_TOKEN_EXPIRY=168h
      - CORS_ORIGINS=http://localhost:3000
      - LOG_LEVEL=debug
    depends_on:
      - mailhog
    networks:
      - approval-network

  # Frontend
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile.dev
    ports:
      - "3000:3000"
    volumes:
      - ./frontend:/app
      - /app/node_modules
    environment:
      - NEXT_PUBLIC_API_URL=http://localhost:8080/api
      - WATCHPACK_POLLING=true
    depends_on:
      - api
    networks:
      - approval-network

  # Mail testing (MailHog)
  mailhog:
    image: mailhog/mailhog
    ports:
      - "1025:1025"  # SMTP
      - "8025:8025"  # Web UI
    networks:
      - approval-network

networks:
  approval-network:
    driver: bridge

volumes:
  data:
```

### docker-compose.prod.yml (Production)

```yaml
# Docker Compose for production
version: "3.8"

services:
  # Backend API with replicas
  api:
    image: ${REGISTRY}/approval-api:${TAG}
    deploy:
      replicas: 2
      update_config:
        parallelism: 1
        delay: 10s
        failure_action: rollback
      restart_policy:
        condition: on-failure
        max_attempts: 3
      resources:
        limits:
          cpus: "1"
          memory: 512M
        reservations:
          cpus: "0.25"
          memory: 128M
    ports:
      - "8080:8080"
    volumes:
      - app-data:/app/data
    environment:
      - ENV=production
      - PORT=8080
      - DATABASE_PATH=/app/data/approval.db
    env_file:
      - .env.production
    healthcheck:
      test: ["CMD", "wget", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
    networks:
      - approval-network

  # Frontend
  frontend:
    image: ${REGISTRY}/approval-frontend:${TAG}
    deploy:
      replicas: 2
      update_config:
        parallelism: 1
        delay: 10s
      restart_policy:
        condition: on-failure
    ports:
      - "3000:3000"
    environment:
      - NEXT_PUBLIC_API_URL=${API_URL}
    networks:
      - approval-network

  # Reverse proxy (Caddy)
  caddy:
    image: caddy:2-alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile
      - caddy-data:/data
      - caddy-config:/config
    depends_on:
      - api
      - frontend
    networks:
      - approval-network

networks:
  approval-network:
    driver: overlay

volumes:
  app-data:
    driver: local
  caddy-data:
  caddy-config:
```

---

## Kubernetes Configuration

### k8s/namespace.yaml

```yaml
# Kubernetes namespace for the application
apiVersion: v1
kind: Namespace
metadata:
  name: approval-system
  labels:
    app: approval-system
```

### k8s/backend-deployment.yaml

```yaml
# Backend API Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: approval-api
  namespace: approval-system
  labels:
    app: approval-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: approval-api
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  template:
    metadata:
      labels:
        app: approval-api
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"
    spec:
      serviceAccountName: approval-api
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
      containers:
        - name: api
          image: ${REGISTRY}/approval-api:${TAG}
          imagePullPolicy: Always
          ports:
            - containerPort: 8080
              protocol: TCP
          env:
            - name: ENV
              value: "production"
            - name: PORT
              value: "8080"
            - name: DATABASE_PATH
              value: "/app/data/approval.db"
            - name: JWT_SECRET
              valueFrom:
                secretKeyRef:
                  name: approval-secrets
                  key: jwt-secret
            - name: SMTP_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: approval-secrets
                  key: smtp-password
          envFrom:
            - configMapRef:
                name: approval-config
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
            limits:
              cpu: "500m"
              memory: "512Mi"
          volumeMounts:
            - name: data
              mountPath: /app/data
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 15
            periodSeconds: 20
            timeoutSeconds: 5
            failureThreshold: 3
          readinessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 10
            timeoutSeconds: 3
            failureThreshold: 3
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: approval-data-pvc
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
            - weight: 100
              podAffinityTerm:
                labelSelector:
                  matchExpressions:
                    - key: app
                      operator: In
                      values:
                        - approval-api
                topologyKey: kubernetes.io/hostname
---
# Backend Service
apiVersion: v1
kind: Service
metadata:
  name: approval-api
  namespace: approval-system
spec:
  selector:
    app: approval-api
  ports:
    - port: 80
      targetPort: 8080
  type: ClusterIP
```

### k8s/frontend-deployment.yaml

```yaml
# Frontend Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: approval-frontend
  namespace: approval-system
  labels:
    app: approval-frontend
spec:
  replicas: 2
  selector:
    matchLabels:
      app: approval-frontend
  template:
    metadata:
      labels:
        app: approval-frontend
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 1001
      containers:
        - name: frontend
          image: ${REGISTRY}/approval-frontend:${TAG}
          imagePullPolicy: Always
          ports:
            - containerPort: 3000
          env:
            - name: NEXT_PUBLIC_API_URL
              valueFrom:
                configMapKeyRef:
                  name: approval-config
                  key: api-url
          resources:
            requests:
              cpu: "50m"
              memory: "64Mi"
            limits:
              cpu: "200m"
              memory: "256Mi"
          livenessProbe:
            httpGet:
              path: /api/health
              port: 3000
            initialDelaySeconds: 10
            periodSeconds: 30
          readinessProbe:
            httpGet:
              path: /api/health
              port: 3000
            initialDelaySeconds: 5
            periodSeconds: 10
---
# Frontend Service
apiVersion: v1
kind: Service
metadata:
  name: approval-frontend
  namespace: approval-system
spec:
  selector:
    app: approval-frontend
  ports:
    - port: 80
      targetPort: 3000
  type: ClusterIP
```

### k8s/ingress.yaml

```yaml
# Ingress for external access
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: approval-ingress
  namespace: approval-system
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/proxy-body-size: "10m"
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/rate-limit-window: "1m"
spec:
  tls:
    - hosts:
        - approval.example.com
      secretName: approval-tls
  rules:
    - host: approval.example.com
      http:
        paths:
          # API routes
          - path: /api
            pathType: Prefix
            backend:
              service:
                name: approval-api
                port:
                  number: 80
          # Frontend routes
          - path: /
            pathType: Prefix
            backend:
              service:
                name: approval-frontend
                port:
                  number: 80
```

### k8s/secrets.yaml

```yaml
# Secrets (use external secret management in production)
apiVersion: v1
kind: Secret
metadata:
  name: approval-secrets
  namespace: approval-system
type: Opaque
stringData:
  jwt-secret: "${JWT_SECRET}"
  smtp-password: "${SMTP_PASSWORD}"
---
# ConfigMap for non-sensitive configuration
apiVersion: v1
kind: ConfigMap
metadata:
  name: approval-config
  namespace: approval-system
data:
  api-url: "https://approval.example.com/api"
  cors-origins: "https://approval.example.com"
  log-level: "info"
  smtp-host: "smtp.example.com"
  smtp-port: "587"
  smtp-from: "noreply@example.com"
```

---

## CI/CD Pipeline

### .github/workflows/ci.yml

```yaml
# GitHub Actions CI/CD Pipeline
name: CI/CD Pipeline

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  # Lint and Test Backend
  backend-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: "1.21"

      - name: Install dependencies
        working-directory: ./backend
        run: go mod download

      - name: Run linter
        uses: golangci/golangci-lint-action@v3
        with:
          working-directory: ./backend
          version: latest

      - name: Run tests
        working-directory: ./backend
        run: |
          go test -v -race -coverprofile=coverage.out ./...
          go tool cover -func=coverage.out

      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./backend/coverage.out
          flags: backend

  # Lint and Test Frontend
  frontend-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Set up Node
        uses: actions/setup-node@v4
        with:
          node-version: "20"
          cache: "npm"
          cache-dependency-path: ./frontend/package-lock.json

      - name: Install dependencies
        working-directory: ./frontend
        run: npm ci

      - name: Run linter
        working-directory: ./frontend
        run: npm run lint

      - name: Run type check
        working-directory: ./frontend
        run: npm run type-check

      - name: Run tests
        working-directory: ./frontend
        run: npm test -- --coverage

      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./frontend/coverage/lcov.info
          flags: frontend

  # Build Docker images
  build:
    needs: [backend-test, frontend-test]
    runs-on: ubuntu-latest
    if: github.event_name == 'push'
    permissions:
      contents: read
      packages: write
    steps:
      - uses: actions/checkout@v4

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3

      - name: Login to Container Registry
        uses: docker/login-action@v3
        with:
          registry: ${{ env.REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Extract metadata
        id: meta
        uses: docker/metadata-action@v5
        with:
          images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
          tags: |
            type=sha,prefix=
            type=ref,event=branch
            type=semver,pattern={{version}}

      # Build Backend
      - name: Build and push backend
        uses: docker/build-push-action@v5
        with:
          context: ./backend
          push: true
          tags: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-api:${{ steps.meta.outputs.version }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

      # Build Frontend
      - name: Build and push frontend
        uses: docker/build-push-action@v5
        with:
          context: ./frontend
          push: true
          tags: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-frontend:${{ steps.meta.outputs.version }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

  # Security Scanning
  security-scan:
    needs: build
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Run Trivy vulnerability scanner
        uses: aquasecurity/trivy-action@master
        with:
          image-ref: "${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-api:${{ github.sha }}"
          format: "sarif"
          output: "trivy-results.sarif"

      - name: Upload Trivy scan results
        uses: github/codeql-action/upload-sarif@v2
        with:
          sarif_file: "trivy-results.sarif"

  # Deploy to Staging
  deploy-staging:
    needs: [build, security-scan]
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/develop'
    environment: staging
    steps:
      - uses: actions/checkout@v4

      - name: Deploy to Staging
        run: |
          echo "Deploying to staging..."
          # Add your staging deployment commands here
          # kubectl apply -f k8s/ --namespace=staging

  # Deploy to Production
  deploy-production:
    needs: [build, security-scan]
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    environment: production
    steps:
      - uses: actions/checkout@v4

      - name: Deploy to Production
        run: |
          echo "Deploying to production..."
          # Add your production deployment commands here
          # kubectl apply -f k8s/ --namespace=production

  # E2E Tests
  e2e-tests:
    needs: deploy-staging
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/develop'
    steps:
      - uses: actions/checkout@v4

      - name: Set up Node
        uses: actions/setup-node@v4
        with:
          node-version: "20"

      - name: Install Playwright
        working-directory: ./frontend
        run: |
          npm ci
          npx playwright install --with-deps

      - name: Run E2E tests
        working-directory: ./frontend
        run: npx playwright test
        env:
          BASE_URL: ${{ secrets.STAGING_URL }}

      - name: Upload test results
        uses: actions/upload-artifact@v3
        if: always()
        with:
          name: playwright-report
          path: frontend/playwright-report/
```

---

## Environment Configuration

### .env.example

```bash
# Application
ENV=development
PORT=8080
LOG_LEVEL=debug

# Database
DATABASE_PATH=./data/approval.db

# JWT Configuration
JWT_SECRET=your-secret-key-change-in-production
JWT_EXPIRY=24h
REFRESH_TOKEN_EXPIRY=168h

# CORS
CORS_ORIGINS=http://localhost:3000

# Email (SMTP)
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM=noreply@example.com
SMTP_USE_TLS=true

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=60

# Feature Flags
ENABLE_NOTIFICATIONS=true
ENABLE_AUDIT_LOGS=true
```

---

## Database Migrations

### cmd/migrate/main.go

```go
// Database migration tool
package main

import (
    "flag"
    "fmt"
    "log"
    "os"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"

    "approvalsystem/internal/models"
)

func main() {
    // Parse command line flags
    dbPath := flag.String("db", "./data/approval.db", "Database path")
    action := flag.String("action", "up", "Migration action: up, down, status")
    flag.Parse()

    // Open database
    db, err := gorm.Open(sqlite.Open(*dbPath), &gorm.Config{})
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }

    switch *action {
    case "up":
        runMigrations(db)
    case "down":
        rollbackMigrations(db)
    case "status":
        showMigrationStatus(db)
    default:
        fmt.Printf("Unknown action: %s\n", *action)
        os.Exit(1)
    }
}

func runMigrations(db *gorm.DB) {
    log.Println("Running migrations...")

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
        &models.Notification{},
        &models.RefreshToken{},
    )

    if err != nil {
        log.Fatalf("Migration failed: %v", err)
    }

    log.Println("Migrations completed successfully")
}

func rollbackMigrations(db *gorm.DB) {
    log.Println("Rollback not implemented for AutoMigrate")
    log.Println("Use manual SQL migrations for production systems")
}

func showMigrationStatus(db *gorm.DB) {
    // Get list of tables
    var tables []string
    db.Raw("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name").Scan(&tables)

    fmt.Println("Current tables:")
    for _, table := range tables {
        fmt.Printf("  - %s\n", table)
    }
}
```

---

## Health Check Endpoint

### internal/handlers/health_handler.go

```go
// Health check handler for load balancers and orchestrators
package handlers

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type HealthHandler struct {
    db        *gorm.DB
    startTime time.Time
}

func NewHealthHandler(db *gorm.DB) *HealthHandler {
    return &HealthHandler{
        db:        db,
        startTime: time.Now(),
    }
}

func (h *HealthHandler) RegisterRoutes(r *gin.Engine) {
    r.GET("/health", h.Health)
    r.GET("/ready", h.Ready)
}

// Health returns basic health status
func (h *HealthHandler) Health(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "healthy",
        "uptime": time.Since(h.startTime).String(),
    })
}

// Ready returns readiness status including dependencies
func (h *HealthHandler) Ready(c *gin.Context) {
    // Check database connection
    sqlDB, err := h.db.DB()
    if err != nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{
            "status": "not ready",
            "error":  "database connection failed",
        })
        return
    }

    if err := sqlDB.Ping(); err != nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{
            "status": "not ready",
            "error":  "database ping failed",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": "ready",
        "checks": gin.H{
            "database": "ok",
        },
    })
}
```

---

## Deployment Checklist

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                       DEPLOYMENT CHECKLIST                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  PRE-DEPLOYMENT                                                             │
│  □ All tests passing                                                        │
│  □ Security scan completed                                                  │
│  □ Database migrations tested                                               │
│  □ Environment variables configured                                         │
│  □ Secrets rotated if needed                                               │
│  □ Backup taken (if applicable)                                            │
│  □ Rollback plan documented                                                │
│                                                                              │
│  DEPLOYMENT                                                                  │
│  □ Deploy database migrations first                                        │
│  □ Deploy backend services                                                 │
│  □ Verify backend health checks                                            │
│  □ Deploy frontend services                                                │
│  □ Verify frontend health checks                                           │
│  □ Update load balancer/ingress                                            │
│                                                                              │
│  POST-DEPLOYMENT                                                            │
│  □ Smoke tests passing                                                     │
│  □ Monitor error rates                                                     │
│  □ Monitor response times                                                  │
│  □ Check logs for anomalies                                                │
│  □ Verify key user flows                                                   │
│  □ Update documentation if needed                                          │
│                                                                              │
│  ROLLBACK TRIGGERS                                                          │
│  □ Error rate > 5%                                                         │
│  □ P99 latency > 2s                                                        │
│  □ Critical functionality broken                                           │
│  □ Security vulnerability discovered                                        │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Next Steps

Proceed to **[20-OPTIMIZATION-SCALING.md](./20-OPTIMIZATION-SCALING.md)** for performance optimization and scaling strategies.
