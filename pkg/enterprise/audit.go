package enterprise

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"
)

// AuditLevel defines the level of audit logging
type AuditLevel int

const (
	AuditLevelNone AuditLevel = iota
	AuditLevelBasic
	AuditLevelFull
	AuditLevelCompliance
)

// AuditEvent represents an auditable event
type AuditEvent struct {
	Timestamp   time.Time              `json:"timestamp"`
	EventType   string                 `json:"event_type"`
	UserID      string                 `json:"user_id,omitempty"`
	CustomerID  string                 `json:"customer_id,omitempty"`
	Resource    string                 `json:"resource"`
	Action      string                 `json:"action"`
	Result      string                 `json:"result"`
	Details     map[string]interface{} `json:"details,omitempty"`
	RequestID   string                 `json:"request_id,omitempty"`
	SessionID   string                 `json:"session_id,omitempty"`
	IPAddress   string                 `json:"ip_address,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	Compliance  bool                   `json:"compliance_event"`
	Severity    string                 `json:"severity"`
	TamperProof string                 `json:"tamper_proof_hash"`
}

// AuditLogger provides enterprise-grade audit logging with tamper protection
type AuditLogger struct {
	mu             sync.RWMutex
	level          AuditLevel
	logger         *slog.Logger
	file           *os.File
	retention      time.Duration
	events         []AuditEvent
	maxEvents      int
	tamperKey      []byte
	complianceMode bool
}

// AuditConfig configures the audit logger
type AuditConfig struct {
	Level          AuditLevel
	LogFile        string
	Retention      time.Duration
	MaxEvents      int
	TamperKey      []byte
	ComplianceMode bool
}

// NewAuditLogger creates a new enterprise audit logger
func NewAuditLogger(config AuditConfig) (*AuditLogger, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	var file *os.File
	var err error
	if config.LogFile != "" {
		file, err = os.OpenFile(config.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
		if err != nil {
			return nil, fmt.Errorf("failed to open audit log file: %w", err)
		}

		logger = slog.New(slog.NewJSONHandler(file, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}

	if config.MaxEvents <= 0 {
		config.MaxEvents = 10000
	}

	if config.Retention <= 0 {
		config.Retention = 7 * 24 * time.Hour // Default 7 days
	}

	if len(config.TamperKey) == 0 {
		config.TamperKey = []byte("default-audit-key-change-in-production")
	}

	return &AuditLogger{
		level:          config.Level,
		logger:         logger,
		file:           file,
		retention:      config.Retention,
		events:         make([]AuditEvent, 0, config.MaxEvents),
		maxEvents:      config.MaxEvents,
		tamperKey:      config.TamperKey,
		complianceMode: config.ComplianceMode,
	}, nil
}

// Close closes the audit logger and flushes any pending events
func (a *AuditLogger) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.file != nil {
		return a.file.Close()
	}
	return nil
}

// LogEvent logs an audit event with tamper protection
func (a *AuditLogger) LogEvent(event AuditEvent) {
	if a.level == AuditLevelNone {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	// Set timestamp if not provided
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	// Calculate tamper protection hash
	event.TamperProof = a.calculateTamperProof(event)

	// Set compliance flag for sensitive operations
	if a.complianceMode {
		event.Compliance = a.isComplianceEvent(event.EventType)
	}

	// Log based on level
	switch a.level {
	case AuditLevelBasic:
		if a.isBasicEvent(event.EventType) {
			a.writeEvent(event)
		}
	case AuditLevelFull, AuditLevelCompliance:
		a.writeEvent(event)
	}

	// Store in memory for compliance queries
	a.events = append(a.events, event)
	if len(a.events) > a.maxEvents {
		// Remove oldest events
		a.events = a.events[len(a.events)-a.maxEvents:]
	}
}

// LogPingOperation logs a ping operation audit event
func (a *AuditLogger) LogPingOperation(userID, customerID, target, result string, details map[string]interface{}) {
	event := AuditEvent{
		EventType:  "ping_operation",
		UserID:     userID,
		CustomerID: customerID,
		Resource:   target,
		Action:     "ping",
		Result:     result,
		Details:    details,
		Severity:   "info",
	}
	a.LogEvent(event)
}

// LogSecurityEvent logs a security-related audit event
func (a *AuditLogger) LogSecurityEvent(eventType, userID, action, result string, details map[string]interface{}) {
	event := AuditEvent{
		EventType:  eventType,
		UserID:     userID,
		Action:     action,
		Result:     result,
		Details:    details,
		Severity:   "warning",
		Compliance: true,
	}
	a.LogEvent(event)
}

// LogComplianceEvent logs a compliance-specific audit event
func (a *AuditLogger) LogComplianceEvent(eventType, customerID, resource, action string, details map[string]interface{}) {
	event := AuditEvent{
		EventType:  eventType,
		CustomerID: customerID,
		Resource:   resource,
		Action:     action,
		Result:     "success",
		Details:    details,
		Severity:   "info",
		Compliance: true,
	}
	a.LogEvent(event)
}

// GetEvents retrieves audit events for compliance queries
func (a *AuditLogger) GetEvents(filter AuditEventFilter) []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var filtered []AuditEvent
	for _, event := range a.events {
		if a.matchesFilter(event, filter) {
			filtered = append(filtered, event)
		}
	}

	return filtered
}

// AuditEventFilter defines criteria for filtering audit events
type AuditEventFilter struct {
	EventType  string
	UserID     string
	CustomerID string
	StartTime  time.Time
	EndTime    time.Time
	Compliance bool
}

// writeEvent writes the event to the configured output
func (a *AuditLogger) writeEvent(event AuditEvent) {
	a.logger.Info("audit_event",
		"timestamp", event.Timestamp,
		"event_type", event.EventType,
		"user_id", event.UserID,
		"customer_id", event.CustomerID,
		"resource", event.Resource,
		"action", event.Action,
		"result", event.Result,
		"compliance", event.Compliance,
		"severity", event.Severity,
		"tamper_proof", event.TamperProof,
		"details", event.Details,
	)
}

// calculateTamperProof generates a tamper protection hash
func (a *AuditLogger) calculateTamperProof(event AuditEvent) string {
	// Create a deterministic representation of the event
	data := fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		event.Timestamp.Format(time.RFC3339Nano),
		event.EventType,
		event.UserID,
		event.Resource,
		event.Action,
		event.Result,
	)

	// Simple HMAC-like hash (in production, use crypto/hmac)
	hash := 0
	for i, b := range []byte(data) {
		hash = hash*31 + int(b) + int(a.tamperKey[i%len(a.tamperKey)])
	}

	return fmt.Sprintf("%x", hash)
}

// isComplianceEvent determines if an event type requires compliance logging
func (a *AuditLogger) isComplianceEvent(eventType string) bool {
	complianceEvents := map[string]bool{
		"authentication":    true,
		"authorization":     true,
		"data_access":       true,
		"configuration":     true,
		"security_event":    true,
		"privacy_operation": true,
		"ping_operation":    false, // Configurable
	}

	return complianceEvents[eventType]
}

// isBasicEvent determines if an event should be logged at basic level
func (a *AuditLogger) isBasicEvent(eventType string) bool {
	basicEvents := map[string]bool{
		"authentication": true,
		"authorization":  true,
		"security_event": true,
		"system_error":   true,
		"ping_operation": false,
	}

	return basicEvents[eventType]
}

// matchesFilter checks if an event matches the filter criteria
func (a *AuditLogger) matchesFilter(event AuditEvent, filter AuditEventFilter) bool {
	if filter.EventType != "" && event.EventType != filter.EventType {
		return false
	}
	if filter.UserID != "" && event.UserID != filter.UserID {
		return false
	}
	if filter.CustomerID != "" && event.CustomerID != filter.CustomerID {
		return false
	}
	if !filter.StartTime.IsZero() && event.Timestamp.Before(filter.StartTime) {
		return false
	}
	if !filter.EndTime.IsZero() && event.Timestamp.After(filter.EndTime) {
		return false
	}
	if filter.Compliance && !event.Compliance {
		return false
	}

	return true
}

// ExportEvents exports audit events for compliance reporting
func (a *AuditLogger) ExportEvents(filter AuditEventFilter) ([]byte, error) {
	events := a.GetEvents(filter)
	return json.MarshalIndent(events, "", "  ")
}

// VerifyIntegrity verifies the integrity of stored audit events
func (a *AuditLogger) VerifyIntegrity() (bool, []string) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var compromised []string
	for i, event := range a.events {
		expectedHash := a.calculateTamperProof(event)
		if event.TamperProof != expectedHash {
			compromised = append(compromised, fmt.Sprintf("Event %d: hash mismatch", i))
		}
	}

	return len(compromised) == 0, compromised
}
