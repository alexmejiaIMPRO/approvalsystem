# 16. Notifications System

## Why This Matters (Senior Perspective)

A robust notification system is critical for workflow-based applications. A senior developer recognizes that notifications must be:

1. **Reliable**: Notifications must be delivered even if the app fails
2. **Timely**: Users need to act on approvals quickly
3. **Non-Blocking**: Sending notifications shouldn't slow down the main request
4. **Multi-Channel**: Support email, in-app, and potentially push notifications

This module implements a queue-based notification system with multiple delivery channels.

---

## Notification System Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                       NOTIFICATION SYSTEM FLOW                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  TRIGGER EVENTS                  NOTIFICATION SERVICE                       │
│  ┌──────────────┐               ┌─────────────────────────────────────────┐ │
│  │ Request      │──────────────▶│                                         │ │
│  │ Created      │               │  1. Create notification record          │ │
│  └──────────────┘               │  2. Queue for async processing          │ │
│  ┌──────────────┐               │  3. Process through channels:           │ │
│  │ Approval     │──────────────▶│     ├── In-App (immediate)             │ │
│  │ Required     │               │     ├── Email (queued)                  │ │
│  └──────────────┘               │     └── Push (if configured)           │ │
│  ┌──────────────┐               │                                         │ │
│  │ Request      │──────────────▶│  4. Track delivery status              │ │
│  │ Approved     │               │  5. Handle failures with retry         │ │
│  └──────────────┘               │                                         │ │
│  ┌──────────────┐               └─────────────────────────────────────────┘ │
│  │ Request      │                              │                            │
│  │ Rejected     │──────────────────────────────┘                            │
│  └──────────────┘                                                           │
│                                                                              │
│  DELIVERY CHANNELS                                                          │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │  IN-APP          │  EMAIL              │  PUSH (FUTURE)              │   │
│  │  ┌─────────────┐ │  ┌──────────────┐  │  ┌───────────────────┐      │   │
│  │  │ Store in DB │ │  │ SMTP/API     │  │  │ Firebase/APNs     │      │   │
│  │  │ Real-time   │ │  │ Templates    │  │  │ Web Push          │      │   │
│  │  │ via SSE     │ │  │ Rate limits  │  │  │ Mobile            │      │   │
│  │  └─────────────┘ │  └──────────────┘  │  └───────────────────────┘      │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Notification Model

### internal/models/notification.go

```go
// Package models contains the notification domain model.
package models

import (
    "time"

    "gorm.io/gorm"
)

// =============================================================================
// NOTIFICATION MODEL
// =============================================================================

// Notification represents a notification to be sent to a user.
// This model stores both the notification content and delivery tracking.
//
// Design Decisions:
// - Separate record per user per notification (not shared)
// - Track delivery status per channel
// - Support multiple delivery channels
// - Soft delete for audit trail
type Notification struct {
    gorm.Model

    // Tenant isolation
    CompanyID uint `gorm:"not null;index" json:"company_id"`

    // Recipient
    UserID uint `gorm:"not null;index" json:"user_id"`
    User   User `gorm:"foreignKey:UserID" json:"user,omitempty"`

    // Notification content
    Type    string `gorm:"size:50;not null" json:"type"`    // e.g., "approval_required", "request_approved"
    Title   string `gorm:"size:200;not null" json:"title"`  // Short summary
    Message string `gorm:"type:text;not null" json:"message"` // Full message
    Data    string `gorm:"type:text" json:"data"`           // JSON payload with additional data

    // Related resource (for linking in UI)
    ResourceType string `gorm:"size:50" json:"resource_type"` // e.g., "request", "approval"
    ResourceID   uint   `gorm:"index" json:"resource_id"`

    // Delivery tracking
    Channels       string     `gorm:"size:100" json:"channels"`        // Comma-separated: "in_app,email"
    InAppReadAt    *time.Time `gorm:"index" json:"in_app_read_at"`     // When user read in-app
    EmailSentAt    *time.Time `json:"email_sent_at"`                   // When email was sent
    EmailDelivered *bool      `json:"email_delivered"`                 // Email delivery confirmed
    PushSentAt     *time.Time `json:"push_sent_at"`                    // When push was sent

    // Priority for display ordering
    Priority string `gorm:"size:20;default:'normal'" json:"priority"` // low, normal, high, urgent
}

// TableName specifies the table name for GORM.
func (Notification) TableName() string {
    return "notifications"
}

// =============================================================================
// NOTIFICATION TYPES
// =============================================================================

// Notification type constants
const (
    NotificationTypeApprovalRequired = "approval_required"
    NotificationTypeApprovalDelegated = "approval_delegated"
    NotificationTypeRequestApproved  = "request_approved"
    NotificationTypeRequestRejected  = "request_rejected"
    NotificationTypeApprovalReminder = "approval_reminder"
    NotificationTypeApprovalOverdue  = "approval_overdue"
)

// NotificationChannels
const (
    ChannelInApp = "in_app"
    ChannelEmail = "email"
    ChannelPush  = "push"
)

// =============================================================================
// GORM HOOKS
// =============================================================================

// BeforeCreate sets default values.
func (n *Notification) BeforeCreate(tx *gorm.DB) error {
    if n.Channels == "" {
        n.Channels = "in_app,email" // Default channels
    }
    if n.Priority == "" {
        n.Priority = "normal"
    }
    return nil
}
```

---

## Notification Service

### internal/services/notification_service.go

```go
// Package services contains the notification service implementation.
// This service handles creating, sending, and tracking notifications
// across multiple delivery channels.
package services

import (
    "context"
    "encoding/json"
    "fmt"
    "strings"
    "sync"
    "time"

    "gorm.io/gorm"

    "approvalsystem/internal/models"
)

// =============================================================================
// NOTIFICATION SERVICE
// =============================================================================

// NotificationService manages notification lifecycle and delivery.
//
// Thread Safety:
// This service is designed to be called from multiple goroutines.
// Database operations provide atomicity; the email sender handles
// its own rate limiting.
type NotificationService struct {
    db          *gorm.DB
    emailSender EmailSender
    pushSender  PushSender

    // Channel for async processing
    notifQueue chan *NotificationJob
    wg         sync.WaitGroup
}

// NotificationJob represents a notification to be processed asynchronously.
type NotificationJob struct {
    Notification *models.Notification
    Channels     []string
}

// Notification represents the input for creating a notification.
type Notification struct {
    UserID       uint
    Type         string
    Title        string
    Message      string
    Data         map[string]interface{}
    ResourceType string
    ResourceID   uint
    Priority     string
    Channels     []string // Override default channels
}

// EmailSender interface for email delivery.
type EmailSender interface {
    Send(ctx context.Context, to string, subject string, body string, html string) error
}

// PushSender interface for push notification delivery.
type PushSender interface {
    Send(ctx context.Context, userID uint, title string, body string, data map[string]interface{}) error
}

// NewNotificationService creates a notification service.
func NewNotificationService(
    db *gorm.DB,
    emailSender EmailSender,
    pushSender PushSender,
) *NotificationService {
    svc := &NotificationService{
        db:          db,
        emailSender: emailSender,
        pushSender:  pushSender,
        notifQueue:  make(chan *NotificationJob, 1000), // Buffer for async processing
    }

    // Start background workers
    svc.startWorkers(3) // 3 concurrent workers

    return svc
}

// startWorkers starts background workers for processing notifications.
func (s *NotificationService) startWorkers(count int) {
    for i := 0; i < count; i++ {
        s.wg.Add(1)
        go s.worker()
    }
}

// worker processes notifications from the queue.
func (s *NotificationService) worker() {
    defer s.wg.Done()

    for job := range s.notifQueue {
        s.processNotification(context.Background(), job)
    }
}

// Shutdown gracefully shuts down the notification service.
func (s *NotificationService) Shutdown() {
    close(s.notifQueue)
    s.wg.Wait()
}

// =============================================================================
// SEND NOTIFICATION
// =============================================================================

// Send creates and queues a notification for delivery.
// This method returns immediately; actual delivery happens asynchronously.
//
// Usage:
//
//	svc.Send(ctx, &Notification{
//	    UserID:  123,
//	    Type:    "approval_required",
//	    Title:   "New Approval Request",
//	    Message: "You have a new request to review",
//	    Data:    map[string]interface{}{"request_id": 456},
//	})
func (s *NotificationService) Send(ctx context.Context, notif *Notification) error {
    // Load user to get company ID and email
    var user models.User
    if err := s.db.First(&user, notif.UserID).Error; err != nil {
        return fmt.Errorf("failed to load user: %w", err)
    }

    // Check user notification preferences
    if !s.shouldNotify(&user, notif.Type) {
        return nil // User has disabled this notification type
    }

    // Serialize data
    var dataJSON string
    if notif.Data != nil {
        bytes, _ := json.Marshal(notif.Data)
        dataJSON = string(bytes)
    }

    // Determine channels
    channels := notif.Channels
    if len(channels) == 0 {
        channels = s.getDefaultChannels(notif.Type)
    }

    // Create notification record
    notification := &models.Notification{
        CompanyID:    user.CompanyID,
        UserID:       notif.UserID,
        Type:         notif.Type,
        Title:        notif.Title,
        Message:      notif.Message,
        Data:         dataJSON,
        ResourceType: notif.ResourceType,
        ResourceID:   notif.ResourceID,
        Priority:     notif.Priority,
        Channels:     strings.Join(channels, ","),
    }

    if err := s.db.Create(notification).Error; err != nil {
        return fmt.Errorf("failed to create notification: %w", err)
    }

    // Queue for async processing
    select {
    case s.notifQueue <- &NotificationJob{
        Notification: notification,
        Channels:     channels,
    }:
        // Queued successfully
    default:
        // Queue full - process synchronously as fallback
        go s.processNotification(ctx, &NotificationJob{
            Notification: notification,
            Channels:     channels,
        })
    }

    return nil
}

// shouldNotify checks if the user wants this notification type.
func (s *NotificationService) shouldNotify(user *models.User, notifType string) bool {
    // In a full implementation, check user preferences
    // For now, always notify
    return user.IsActive
}

// getDefaultChannels returns default channels for a notification type.
func (s *NotificationService) getDefaultChannels(notifType string) []string {
    // High-priority notifications get all channels
    switch notifType {
    case models.NotificationTypeApprovalOverdue:
        return []string{models.ChannelInApp, models.ChannelEmail, models.ChannelPush}
    case models.NotificationTypeApprovalRequired, models.NotificationTypeApprovalDelegated:
        return []string{models.ChannelInApp, models.ChannelEmail}
    default:
        return []string{models.ChannelInApp}
    }
}

// =============================================================================
// PROCESS NOTIFICATION
// =============================================================================

// processNotification handles delivery across channels.
func (s *NotificationService) processNotification(ctx context.Context, job *NotificationJob) {
    notification := job.Notification

    // Load user for email
    var user models.User
    if err := s.db.First(&user, notification.UserID).Error; err != nil {
        // Log error and return
        return
    }

    for _, channel := range job.Channels {
        switch channel {
        case models.ChannelInApp:
            // In-app is already stored; just mark as created
            // Real-time delivery via SSE handled separately

        case models.ChannelEmail:
            s.sendEmail(ctx, &user, notification)

        case models.ChannelPush:
            s.sendPush(ctx, &user, notification)
        }
    }
}

// sendEmail sends email notification.
func (s *NotificationService) sendEmail(ctx context.Context, user *models.User, notification *models.Notification) {
    if s.emailSender == nil {
        return
    }

    // Generate email content
    subject := notification.Title
    body := notification.Message
    html := s.generateEmailHTML(notification)

    // Send email
    err := s.emailSender.Send(ctx, user.Email, subject, body, html)

    // Update notification record
    now := time.Now()
    notification.EmailSentAt = &now

    if err == nil {
        delivered := true
        notification.EmailDelivered = &delivered
    } else {
        delivered := false
        notification.EmailDelivered = &delivered
    }

    s.db.Save(notification)
}

// sendPush sends push notification.
func (s *NotificationService) sendPush(ctx context.Context, user *models.User, notification *models.Notification) {
    if s.pushSender == nil {
        return
    }

    var data map[string]interface{}
    if notification.Data != "" {
        json.Unmarshal([]byte(notification.Data), &data)
    }

    err := s.pushSender.Send(ctx, user.ID, notification.Title, notification.Message, data)

    if err == nil {
        now := time.Now()
        notification.PushSentAt = &now
        s.db.Save(notification)
    }
}

// generateEmailHTML creates HTML email content.
func (s *NotificationService) generateEmailHTML(notification *models.Notification) string {
    // In production, use a template engine
    return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #3b82f6; color: white; padding: 20px; border-radius: 8px 8px 0 0; }
        .content { background: #f9fafb; padding: 20px; border: 1px solid #e5e7eb; }
        .button { background: #3b82f6; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; display: inline-block; margin-top: 16px; }
        .footer { text-align: center; padding: 20px; color: #6b7280; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1 style="margin: 0;">%s</h1>
        </div>
        <div class="content">
            <p>%s</p>
            <a href="%s" class="button">View Details</a>
        </div>
        <div class="footer">
            <p>This is an automated notification from the Approval System.</p>
        </div>
    </div>
</body>
</html>
    `, notification.Title, notification.Message, s.getNotificationLink(notification))
}

// getNotificationLink generates the URL for the notification action.
func (s *NotificationService) getNotificationLink(notification *models.Notification) string {
    baseURL := "https://app.example.com" // From config in production

    switch notification.ResourceType {
    case "request":
        return fmt.Sprintf("%s/dashboard/requests/%d", baseURL, notification.ResourceID)
    case "approval":
        return fmt.Sprintf("%s/dashboard/approvals", baseURL)
    default:
        return fmt.Sprintf("%s/dashboard", baseURL)
    }
}

// =============================================================================
// GET NOTIFICATIONS
// =============================================================================

// GetForUser retrieves notifications for a user.
func (s *NotificationService) GetForUser(
    ctx context.Context,
    companyID uint,
    userID uint,
    unreadOnly bool,
    limit int,
) ([]models.Notification, error) {
    query := s.db.
        Where("company_id = ? AND user_id = ?", companyID, userID).
        Order("created_at DESC")

    if unreadOnly {
        query = query.Where("in_app_read_at IS NULL")
    }

    if limit > 0 {
        query = query.Limit(limit)
    }

    var notifications []models.Notification
    err := query.Find(&notifications).Error

    return notifications, err
}

// GetUnreadCount returns the count of unread notifications.
func (s *NotificationService) GetUnreadCount(ctx context.Context, companyID, userID uint) (int64, error) {
    var count int64
    err := s.db.
        Model(&models.Notification{}).
        Where("company_id = ? AND user_id = ? AND in_app_read_at IS NULL", companyID, userID).
        Count(&count).Error

    return count, err
}

// MarkAsRead marks a notification as read.
func (s *NotificationService) MarkAsRead(ctx context.Context, companyID, userID, notificationID uint) error {
    now := time.Now()
    return s.db.
        Model(&models.Notification{}).
        Where("company_id = ? AND user_id = ? AND id = ?", companyID, userID, notificationID).
        Update("in_app_read_at", now).Error
}

// MarkAllAsRead marks all notifications as read for a user.
func (s *NotificationService) MarkAllAsRead(ctx context.Context, companyID, userID uint) error {
    now := time.Now()
    return s.db.
        Model(&models.Notification{}).
        Where("company_id = ? AND user_id = ? AND in_app_read_at IS NULL", companyID, userID).
        Update("in_app_read_at", now).Error
}
```

---

## Email Sender Implementation

### internal/services/email_sender.go

```go
// Package services contains the email sender implementation.
package services

import (
    "context"
    "crypto/tls"
    "fmt"
    "net/smtp"
    "time"

    "golang.org/x/time/rate"
)

// =============================================================================
// SMTP EMAIL SENDER
// =============================================================================

// SMTPConfig holds SMTP server configuration.
type SMTPConfig struct {
    Host     string
    Port     int
    Username string
    Password string
    From     string
    UseTLS   bool
}

// SMTPEmailSender sends emails via SMTP.
//
// Features:
// - Rate limiting to prevent abuse
// - TLS support
// - Retry logic for transient failures
type SMTPEmailSender struct {
    config  SMTPConfig
    limiter *rate.Limiter
}

// NewSMTPEmailSender creates an SMTP email sender.
func NewSMTPEmailSender(config SMTPConfig) *SMTPEmailSender {
    return &SMTPEmailSender{
        config:  config,
        limiter: rate.NewLimiter(rate.Every(time.Second), 10), // 10 emails per second max
    }
}

// Send sends an email via SMTP.
func (s *SMTPEmailSender) Send(ctx context.Context, to, subject, body, html string) error {
    // Wait for rate limiter
    if err := s.limiter.Wait(ctx); err != nil {
        return fmt.Errorf("rate limit exceeded: %w", err)
    }

    // Build email message
    message := s.buildMessage(to, subject, body, html)

    // Connect to SMTP server
    addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)

    var auth smtp.Auth
    if s.config.Username != "" {
        auth = smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)
    }

    // Send with retry
    var lastErr error
    for attempt := 0; attempt < 3; attempt++ {
        if attempt > 0 {
            time.Sleep(time.Duration(attempt) * time.Second)
        }

        if s.config.UseTLS {
            lastErr = s.sendWithTLS(addr, auth, to, message)
        } else {
            lastErr = smtp.SendMail(addr, auth, s.config.From, []string{to}, message)
        }

        if lastErr == nil {
            return nil
        }
    }

    return fmt.Errorf("failed to send email after 3 attempts: %w", lastErr)
}

// buildMessage creates a MIME email message.
func (s *SMTPEmailSender) buildMessage(to, subject, body, html string) []byte {
    headers := fmt.Sprintf(
        "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=boundary42\r\n\r\n",
        s.config.From, to, subject,
    )

    message := headers
    message += "--boundary42\r\n"
    message += "Content-Type: text/plain; charset=utf-8\r\n\r\n"
    message += body + "\r\n\r\n"
    message += "--boundary42\r\n"
    message += "Content-Type: text/html; charset=utf-8\r\n\r\n"
    message += html + "\r\n\r\n"
    message += "--boundary42--"

    return []byte(message)
}

// sendWithTLS sends email using TLS.
func (s *SMTPEmailSender) sendWithTLS(addr string, auth smtp.Auth, to string, message []byte) error {
    conn, err := tls.Dial("tcp", addr, &tls.Config{
        ServerName: s.config.Host,
    })
    if err != nil {
        return err
    }
    defer conn.Close()

    client, err := smtp.NewClient(conn, s.config.Host)
    if err != nil {
        return err
    }
    defer client.Close()

    if auth != nil {
        if err := client.Auth(auth); err != nil {
            return err
        }
    }

    if err := client.Mail(s.config.From); err != nil {
        return err
    }

    if err := client.Rcpt(to); err != nil {
        return err
    }

    w, err := client.Data()
    if err != nil {
        return err
    }

    _, err = w.Write(message)
    if err != nil {
        return err
    }

    return w.Close()
}
```

---

## Notification Handler

### internal/handlers/notification_handler.go

```go
// Package handlers contains the notification HTTP handlers.
package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "approvalsystem/internal/middleware"
    "approvalsystem/internal/services"
)

// =============================================================================
// NOTIFICATION HANDLER
// =============================================================================

// NotificationHandler handles notification-related HTTP requests.
type NotificationHandler struct {
    notificationSvc *services.NotificationService
}

// NewNotificationHandler creates a notification handler.
func NewNotificationHandler(notificationSvc *services.NotificationService) *NotificationHandler {
    return &NotificationHandler{
        notificationSvc: notificationSvc,
    }
}

// RegisterRoutes registers notification routes.
func (h *NotificationHandler) RegisterRoutes(r *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
    notifications := r.Group("/notifications")
    notifications.Use(authMiddleware)
    {
        notifications.GET("", h.List)
        notifications.GET("/unread-count", h.GetUnreadCount)
        notifications.POST("/:id/read", h.MarkAsRead)
        notifications.POST("/read-all", h.MarkAllAsRead)
    }
}

// List returns notifications for the current user.
//
// @Summary      List notifications
// @Description  Get notifications for the current user
// @Tags         notifications
// @Accept       json
// @Produce      json
// @Param        unread_only query bool false "Only return unread notifications"
// @Param        limit query int false "Maximum number to return" default(20)
// @Success      200 {object} NotificationListResponse
// @Router       /notifications [get]
func (h *NotificationHandler) List(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    unreadOnly := c.Query("unread_only") == "true"
    limit := 20
    if l := c.Query("limit"); l != "" {
        fmt.Sscanf(l, "%d", &limit)
    }

    notifications, err := h.notificationSvc.GetForUser(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
        unreadOnly,
        limit,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load notifications"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "notifications": notifications,
    })
}

// GetUnreadCount returns the count of unread notifications.
//
// @Summary      Get unread count
// @Description  Get the count of unread notifications
// @Tags         notifications
// @Accept       json
// @Produce      json
// @Success      200 {object} UnreadCountResponse
// @Router       /notifications/unread-count [get]
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    count, err := h.notificationSvc.GetUnreadCount(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get count"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "unread_count": count,
    })
}

// MarkAsRead marks a notification as read.
//
// @Summary      Mark as read
// @Description  Mark a single notification as read
// @Tags         notifications
// @Accept       json
// @Produce      json
// @Param        id path int true "Notification ID"
// @Success      200 {object} SuccessResponse
// @Router       /notifications/{id}/read [post]
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    var id uint
    if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
        return
    }

    err := h.notificationSvc.MarkAsRead(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
        id,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark as read"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"success": true})
}

// MarkAllAsRead marks all notifications as read.
//
// @Summary      Mark all as read
// @Description  Mark all notifications as read
// @Tags         notifications
// @Accept       json
// @Produce      json
// @Success      200 {object} SuccessResponse
// @Router       /notifications/read-all [post]
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
    claims := middleware.GetClaims(c)
    if claims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    err := h.notificationSvc.MarkAllAsRead(
        c.Request.Context(),
        claims.CompanyID,
        claims.UserID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark all as read"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"success": true})
}
```

---

## Frontend Notification Components

### components/notifications/notification-bell.tsx

```tsx
// Notification bell icon with unread count badge.
// Shows dropdown with recent notifications.

"use client";

import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Bell, Check, CheckCheck, Loader2 } from "lucide-react";
import { formatDistanceToNow } from "date-fns";

import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Separator } from "@/components/ui/separator";

import { apiClient } from "@/lib/api-client";
import { cn } from "@/lib/utils";

// =============================================================================
// TYPES
// =============================================================================

interface Notification {
  id: number;
  type: string;
  title: string;
  message: string;
  data: string;
  resource_type: string;
  resource_id: number;
  priority: string;
  in_app_read_at: string | null;
  created_at: string;
}

// =============================================================================
// COMPONENT
// =============================================================================

export function NotificationBell() {
  const [open, setOpen] = useState(false);
  const queryClient = useQueryClient();

  // Fetch unread count
  const { data: countData } = useQuery({
    queryKey: ["notifications", "unread-count"],
    queryFn: () =>
      apiClient.get<{ unread_count: number }>("/notifications/unread-count"),
    refetchInterval: 30000, // Poll every 30 seconds
  });

  // Fetch notifications when popover opens
  const { data: notificationsData, isLoading } = useQuery({
    queryKey: ["notifications", "recent"],
    queryFn: () =>
      apiClient.get<{ notifications: Notification[] }>(
        "/notifications?limit=10"
      ),
    enabled: open,
  });

  // Mark as read mutation
  const markAsReadMutation = useMutation({
    mutationFn: (id: number) =>
      apiClient.post(`/notifications/${id}/read`, {}),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["notifications"] });
    },
  });

  // Mark all as read mutation
  const markAllAsReadMutation = useMutation({
    mutationFn: () => apiClient.post("/notifications/read-all", {}),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["notifications"] });
    },
  });

  const unreadCount = countData?.unread_count || 0;
  const notifications = notificationsData?.notifications || [];

  // Handle notification click
  const handleNotificationClick = (notification: Notification) => {
    // Mark as read
    if (!notification.in_app_read_at) {
      markAsReadMutation.mutate(notification.id);
    }

    // Navigate based on resource type
    if (notification.resource_type === "request") {
      window.location.href = `/dashboard/requests/${notification.resource_id}`;
    } else if (notification.resource_type === "approval") {
      window.location.href = `/dashboard/approvals`;
    }

    setOpen(false);
  };

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button variant="ghost" size="icon" className="relative">
          <Bell className="h-5 w-5" />
          {unreadCount > 0 && (
            <Badge
              variant="destructive"
              className="absolute -right-1 -top-1 h-5 w-5 rounded-full p-0 text-xs flex items-center justify-center"
            >
              {unreadCount > 9 ? "9+" : unreadCount}
            </Badge>
          )}
        </Button>
      </PopoverTrigger>

      <PopoverContent className="w-80 p-0" align="end">
        {/* Header */}
        <div className="flex items-center justify-between p-4 border-b">
          <h3 className="font-semibold">Notifications</h3>
          {unreadCount > 0 && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => markAllAsReadMutation.mutate()}
              disabled={markAllAsReadMutation.isPending}
            >
              <CheckCheck className="h-4 w-4 mr-1" />
              Mark all read
            </Button>
          )}
        </div>

        {/* Notification list */}
        <ScrollArea className="h-[300px]">
          {isLoading ? (
            <div className="flex items-center justify-center h-20">
              <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
            </div>
          ) : notifications.length === 0 ? (
            <div className="flex flex-col items-center justify-center h-20 text-muted-foreground">
              <Bell className="h-8 w-8 mb-2 opacity-50" />
              <p className="text-sm">No notifications</p>
            </div>
          ) : (
            <div>
              {notifications.map((notification) => (
                <NotificationItem
                  key={notification.id}
                  notification={notification}
                  onClick={() => handleNotificationClick(notification)}
                />
              ))}
            </div>
          )}
        </ScrollArea>

        {/* Footer */}
        <Separator />
        <div className="p-2">
          <Button
            variant="ghost"
            className="w-full justify-center text-sm"
            onClick={() => {
              window.location.href = "/dashboard/notifications";
              setOpen(false);
            }}
          >
            View all notifications
          </Button>
        </div>
      </PopoverContent>
    </Popover>
  );
}

// =============================================================================
// NOTIFICATION ITEM
// =============================================================================

interface NotificationItemProps {
  notification: Notification;
  onClick: () => void;
}

function NotificationItem({ notification, onClick }: NotificationItemProps) {
  const isUnread = !notification.in_app_read_at;

  // Icon based on notification type
  const getIcon = () => {
    switch (notification.type) {
      case "approval_required":
        return "🔔";
      case "request_approved":
        return "✅";
      case "request_rejected":
        return "❌";
      case "approval_overdue":
        return "⚠️";
      default:
        return "📬";
    }
  };

  // Priority styling
  const priorityStyles: Record<string, string> = {
    urgent: "border-l-red-500",
    high: "border-l-orange-500",
    normal: "border-l-blue-500",
    low: "border-l-gray-300",
  };

  return (
    <button
      className={cn(
        "w-full text-left p-4 hover:bg-muted/50 transition-colors border-l-4",
        priorityStyles[notification.priority] || "border-l-transparent",
        isUnread && "bg-blue-50/50"
      )}
      onClick={onClick}
    >
      <div className="flex gap-3">
        <span className="text-lg">{getIcon()}</span>
        <div className="flex-1 min-w-0">
          <div className="flex items-start justify-between gap-2">
            <p
              className={cn(
                "text-sm truncate",
                isUnread ? "font-semibold" : "font-medium"
              )}
            >
              {notification.title}
            </p>
            {isUnread && (
              <div className="h-2 w-2 rounded-full bg-blue-500 flex-shrink-0 mt-1.5" />
            )}
          </div>
          <p className="text-xs text-muted-foreground line-clamp-2 mt-1">
            {notification.message}
          </p>
          <p className="text-xs text-muted-foreground mt-1">
            {formatDistanceToNow(new Date(notification.created_at), {
              addSuffix: true,
            })}
          </p>
        </div>
      </div>
    </button>
  );
}
```

---

## Reminder Job

### internal/jobs/approval_reminder.go

```go
// Package jobs contains background job implementations.
// This file implements the approval reminder job that sends
// reminder notifications for pending approvals.
package jobs

import (
    "context"
    "log"
    "time"

    "gorm.io/gorm"

    "approvalsystem/internal/models"
    "approvalsystem/internal/services"
)

// =============================================================================
// APPROVAL REMINDER JOB
// =============================================================================

// ApprovalReminderJob sends reminders for pending approvals.
//
// Schedule: Run daily at 9 AM
//
// Logic:
// - Find approvals pending > 24 hours
// - Send reminder if not reminded in last 24 hours
// - Escalate if overdue
type ApprovalReminderJob struct {
    db              *gorm.DB
    notificationSvc *services.NotificationService
}

// NewApprovalReminderJob creates the job.
func NewApprovalReminderJob(db *gorm.DB, notificationSvc *services.NotificationService) *ApprovalReminderJob {
    return &ApprovalReminderJob{
        db:              db,
        notificationSvc: notificationSvc,
    }
}

// Run executes the reminder job.
func (j *ApprovalReminderJob) Run(ctx context.Context) error {
    log.Println("Starting approval reminder job...")

    // Find pending approvals older than 24 hours
    oneDayAgo := time.Now().Add(-24 * time.Hour)

    var approvals []models.Approval
    err := j.db.
        Where("status = ? AND created_at < ?", models.ApprovalStatusPending, oneDayAgo).
        Preload("Request").
        Find(&approvals).Error

    if err != nil {
        return err
    }

    log.Printf("Found %d pending approvals to remind", len(approvals))

    for _, approval := range approvals {
        // Check if already reminded recently
        var recentReminder models.Notification
        err := j.db.
            Where("user_id = ? AND resource_type = ? AND resource_id = ? AND type = ? AND created_at > ?",
                approval.ApproverID, "approval", approval.ID, models.NotificationTypeApprovalReminder, oneDayAgo).
            First(&recentReminder).Error

        if err == nil {
            // Already reminded, skip
            continue
        }

        // Determine notification type
        notifType := models.NotificationTypeApprovalReminder
        title := "Approval Reminder"
        message := fmt.Sprintf("Request '%s' is still awaiting your approval", approval.Request.Title)
        priority := "normal"

        // Check if overdue
        if approval.DueAt != nil && time.Now().After(*approval.DueAt) {
            notifType = models.NotificationTypeApprovalOverdue
            title = "Overdue Approval"
            message = fmt.Sprintf("Request '%s' is overdue and requires immediate attention", approval.Request.Title)
            priority = "urgent"
        }

        // Send reminder
        j.notificationSvc.Send(ctx, &services.Notification{
            UserID:       approval.ApproverID,
            Type:         notifType,
            Title:        title,
            Message:      message,
            ResourceType: "approval",
            ResourceID:   approval.ID,
            Priority:     priority,
            Data: map[string]interface{}{
                "request_id":  approval.RequestID,
                "approval_id": approval.ID,
            },
        })
    }

    log.Println("Approval reminder job completed")
    return nil
}
```

---

## Common Mid-Level Mistakes

### 1. Blocking Main Request for Notifications

```go
// ❌ WRONG: Blocking request on notification
func (s *RequestService) Create(ctx context.Context, input *CreateRequestInput) error {
    request := createRequest(input)

    // This blocks the API response!
    for _, approver := range approvers {
        sendEmail(approver.Email, "New Request")
    }

    return nil
}

// ✅ CORRECT: Async notification
func (s *RequestService) Create(ctx context.Context, input *CreateRequestInput) error {
    request := createRequest(input)

    // Queue notifications asynchronously
    go s.notificationSvc.Send(ctx, notification)

    return nil
}
```

### 2. Not Handling Notification Failures

```go
// ❌ WRONG: Ignoring failures
func (s *NotificationService) Send(notif *Notification) {
    sendEmail(notif) // What if this fails?
}

// ✅ CORRECT: Handle failures with retry
func (s *NotificationService) Send(notif *Notification) error {
    // Store in DB first
    if err := s.db.Create(notif).Error; err != nil {
        return err
    }

    // Async delivery with retry
    s.queueForDelivery(notif)
    return nil
}
```

### 3. Not Rate Limiting

```go
// ❌ WRONG: No rate limiting
func (s *EmailSender) Send(to, subject, body string) {
    smtp.Send(to, subject, body) // Could overwhelm server
}

// ✅ CORRECT: With rate limiting
func (s *EmailSender) Send(ctx context.Context, to, subject, body string) error {
    if err := s.limiter.Wait(ctx); err != nil {
        return err
    }
    return smtp.Send(to, subject, body)
}
```

---

## Next Steps

Proceed to **[17-AUDIT-TRAIL-LOGGING.md](./17-AUDIT-TRAIL-LOGGING.md)** for the audit trail implementation.
