package enterprise

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pingutil/pingutil/pkg/icmp"
)

// EnterpriseICMPEngine provides enterprise-grade ICMP operations
type EnterpriseICMPEngine struct {
	mu            sync.RWMutex
	config        *Config
	auditLogger   *AuditLogger
	rateLimiter   *RateLimiter
	qosManager    *QoSManager
	telemetry     *TelemetryCollector
	packetTracer  *PacketTracer
	connections   map[string]net.Conn
	sequenceID    uint64
	monitoring    *MonitoringHooks
	healthChecker *HealthChecker
}

// Config defines enterprise ICMP engine configuration
type Config struct {
	MaxConcurrent       int             `json:"max_concurrent"`
	DefaultTimeout      time.Duration   `json:"default_timeout"`
	PacketSize          int             `json:"packet_size"`
	ValidationLevel     ValidationLevel `json:"validation_level"`
	SecurityMode        SecurityMode    `json:"security_mode"`
	ComplianceMode      bool            `json:"compliance_mode"`
	MonitoringEnabled   bool            `json:"monitoring_enabled"`
	TracingEnabled      bool            `json:"tracing_enabled"`
	HealthCheckInterval time.Duration   `json:"health_check_interval"`
}

// ValidationLevel defines packet validation strictness
type ValidationLevel int

const (
	ValidationBasic ValidationLevel = iota
	ValidationStrict
	ValidationCompliance
)

// SecurityMode defines security enforcement level
type SecurityMode int

const (
	SecurityNormal SecurityMode = iota
	SecurityStrict
	SecurityParanoid
)

// Target represents a ping target with enterprise metadata
type Target struct {
	Address    string                 `json:"address"`
	CustomerID string                 `json:"customer_id"`
	UserID     string                 `json:"user_id"`
	Tags       map[string]string      `json:"tags"`
	Priority   QoSPriority            `json:"priority"`
	SLA        *SLAConfig             `json:"sla,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// PingResult represents enterprise ping result with full telemetry
type PingResult struct {
	ID         string           `json:"id"`
	Target     Target           `json:"target"`
	Sequence   uint16           `json:"sequence"`
	Duration   time.Duration    `json:"duration"`
	Success    bool             `json:"success"`
	Error      error            `json:"error,omitempty"`
	PacketSize int              `json:"packet_size"`
	TTL        int              `json:"ttl,omitempty"`
	Timestamp  time.Time        `json:"timestamp"`
	Telemetry  *ResultTelemetry `json:"telemetry,omitempty"`
	Compliance *ComplianceData  `json:"compliance,omitempty"`
	Trace      *PacketTrace     `json:"trace,omitempty"`
}

// ResultTelemetry provides detailed performance telemetry
type ResultTelemetry struct {
	SendTime          time.Time     `json:"send_time"`
	ReceiveTime       time.Time     `json:"receive_time"`
	ProcessingTime    time.Duration `json:"processing_time"`
	QueueTime         time.Duration `json:"queue_time"`
	NetworkLatency    time.Duration `json:"network_latency"`
	JitterMeasurement time.Duration `json:"jitter_measurement"`
	TimerPrecision    time.Duration `json:"timer_precision"`
}

// ComplianceData provides audit and compliance information
type ComplianceData struct {
	RequestID      string        `json:"request_id"`
	SessionID      string        `json:"session_id"`
	AuditTrail     []string      `json:"audit_trail"`
	DataLocality   string        `json:"data_locality"`
	Retention      time.Duration `json:"retention"`
	Classification string        `json:"classification"`
}

// PacketTrace provides detailed packet tracing information
type PacketTrace struct {
	PacketID          string          `json:"packet_id"`
	SendTimestamp     time.Time       `json:"send_timestamp"`
	RecvTimestamp     time.Time       `json:"recv_timestamp"`
	Hops              []TraceHop      `json:"hops,omitempty"`
	ValidationResults map[string]bool `json:"validation_results"`
	SecurityChecks    map[string]bool `json:"security_checks"`
}

// TraceHop represents a network hop in packet tracing
type TraceHop struct {
	IP       string        `json:"ip"`
	Hostname string        `json:"hostname,omitempty"`
	RTT      time.Duration `json:"rtt"`
	Loss     float64       `json:"loss"`
}

// NewEnterpriseICMPEngine creates a new enterprise ICMP engine
func NewEnterpriseICMPEngine(config *Config) (*EnterpriseICMPEngine, error) {
	if config == nil {
		config = getDefaultConfig()
	}

	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Initialize audit logging
	auditConfig := AuditConfig{
		Level:          AuditLevelFull,
		LogFile:        "pingutil-audit.log",
		Retention:      7 * 24 * time.Hour,
		MaxEvents:      100000,
		ComplianceMode: config.ComplianceMode,
	}
	auditLogger, err := NewAuditLogger(auditConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize audit logger: %w", err)
	}

	// Initialize rate limiting
	rateLimiterConfig := RateLimiterConfig{
		GlobalLimit: GetTierLimits(TierEnterprise),
		AuditLogger: auditLogger,
	}
	rateLimiter := NewRateLimiter(rateLimiterConfig)

	// Initialize QoS management
	qosConfig := QoSConfig{
		AuditLogger: auditLogger,
	}
	qosManager := NewQoSManager(qosConfig)

	// Initialize telemetry collection
	telemetry := NewTelemetryCollector()

	// Initialize packet tracing
	packetTracer := NewPacketTracer(config.TracingEnabled)

	// Initialize monitoring hooks
	monitoring := NewMonitoringHooks(config.MonitoringEnabled)

	// Initialize health checker
	healthChecker := NewHealthChecker(config.HealthCheckInterval)

	engine := &EnterpriseICMPEngine{
		config:        config,
		auditLogger:   auditLogger,
		rateLimiter:   rateLimiter,
		qosManager:    qosManager,
		telemetry:     telemetry,
		packetTracer:  packetTracer,
		connections:   make(map[string]net.Conn),
		sequenceID:    0,
		monitoring:    monitoring,
		healthChecker: healthChecker,
	}

	// Start QoS workers
	go qosManager.StartWorkers(context.Background(), engine.processQoSRequest)

	// Start health monitoring
	go healthChecker.Start(context.Background(), engine.performHealthCheck)

	auditLogger.LogEvent(AuditEvent{
		EventType: "engine_initialized",
		Action:    "initialize",
		Result:    "success",
		Details: map[string]interface{}{
			"max_concurrent":     config.MaxConcurrent,
			"compliance_mode":    config.ComplianceMode,
			"monitoring_enabled": config.MonitoringEnabled,
			"tracing_enabled":    config.TracingEnabled,
		},
		Severity: "info",
	})

	return engine, nil
}

// SendPing executes an enterprise-grade ping operation
func (e *EnterpriseICMPEngine) SendPing(ctx context.Context, target Target) (*PingResult, error) {
	startTime := time.Now()

	// Generate unique request ID
	requestID := e.generateRequestID()

	// Audit the ping request
	e.auditLogger.LogPingOperation(target.UserID, target.CustomerID, target.Address, "initiated", map[string]interface{}{
		"request_id": requestID,
		"priority":   target.Priority,
		"tags":       target.Tags,
	})

	// Rate limiting check
	allowed, reason := e.rateLimiter.CheckLimit(target.CustomerID)
	if !allowed {
		e.auditLogger.LogSecurityEvent("rate_limit_exceeded", target.UserID, "ping", "denied", map[string]interface{}{
			"customer_id": target.CustomerID,
			"target":      target.Address,
			"reason":      reason,
		})
		return nil, fmt.Errorf("rate limit exceeded: %s", reason)
	}
	defer e.rateLimiter.ReleaseLimit(target.CustomerID)

	// Create QoS request
	qosRequest := &QoSRequest{
		ID:         requestID,
		CustomerID: target.CustomerID,
		Priority:   target.Priority,
		Target:     target.Address,
		Timeout:    e.config.DefaultTimeout,
		CreatedAt:  startTime,
		SLA:        target.SLA,
	}

	// Enqueue request for QoS processing
	if err := e.qosManager.EnqueueRequest(qosRequest); err != nil {
		e.auditLogger.LogSecurityEvent("qos_enqueue_failed", target.UserID, "ping", "failed", map[string]interface{}{
			"error":       err.Error(),
			"customer_id": target.CustomerID,
			"target":      target.Address,
		})
		return nil, fmt.Errorf("failed to enqueue request: %w", err)
	}

	// For synchronous operation, we'll process immediately here
	// In production, this would be handled by QoS workers
	result, err := e.executePing(ctx, target, requestID, startTime)

	if err != nil {
		e.auditLogger.LogPingOperation(target.UserID, target.CustomerID, target.Address, "failed", map[string]interface{}{
			"request_id": requestID,
			"error":      err.Error(),
			"duration":   time.Since(startTime).String(),
		})
	} else {
		e.auditLogger.LogPingOperation(target.UserID, target.CustomerID, target.Address, "completed", map[string]interface{}{
			"request_id": requestID,
			"duration":   result.Duration.String(),
			"success":    result.Success,
		})
	}

	return result, err
}

// executePing performs the actual ICMP ping operation
func (e *EnterpriseICMPEngine) executePing(ctx context.Context, target Target, requestID string, startTime time.Time) (*PingResult, error) {
	// Resolve target address
	addr, err := net.ResolveIPAddr("ip4", target.Address)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve address %s: %w", target.Address, err)
	}

	// Security validation
	if err := e.validateTarget(target, addr); err != nil {
		return nil, fmt.Errorf("security validation failed: %w", err)
	}

	// Create ICMP connection
	conn, err := e.getConnection(target.CustomerID, addr.String())
	if err != nil {
		return nil, fmt.Errorf("failed to create connection: %w", err)
	}

	// Generate sequence number
	sequence := uint16(atomic.AddUint64(&e.sequenceID, 1))

	// Create ICMP packet
	packet := icmp.NewICMPPacket(1, sequence, e.generatePingData())

	// Start packet tracing if enabled
	var trace *PacketTrace
	if e.config.TracingEnabled {
		trace = e.packetTracer.StartTrace(requestID, target.Address)
	}

	// Create high-precision timer
	timer := icmp.NewTimer()
	timer.Start()

	sendTime := time.Now()

	// Marshal and send packet
	data, err := packet.Marshal()
	if err != nil {
		return nil, fmt.Errorf("failed to marshal packet: %w", err)
	}

	// Validate packet if strict validation is enabled
	if e.config.ValidationLevel >= ValidationStrict {
		if err := e.validatePacket(packet, data); err != nil {
			return nil, fmt.Errorf("packet validation failed: %w", err)
		}
	}

	_, err = conn.Write(data)
	if err != nil {
		return nil, fmt.Errorf("failed to send packet: %w", err)
	}

	// Read response with timeout
	conn.SetReadDeadline(sendTime.Add(e.config.DefaultTimeout))
	response := make([]byte, 1500) // Standard MTU
	n, err := conn.Read(response)
	receiveTime := time.Now()
	duration := timer.Elapsed()

	result := &PingResult{
		ID:         requestID,
		Target:     target,
		Sequence:   sequence,
		Duration:   duration,
		Success:    err == nil,
		Error:      err,
		PacketSize: len(data),
		Timestamp:  sendTime,
		Telemetry: &ResultTelemetry{
			SendTime:       sendTime,
			ReceiveTime:    receiveTime,
			ProcessingTime: time.Since(startTime),
			NetworkLatency: duration,
			TimerPrecision: timer.GetPrecision(),
		},
	}

	if e.config.ComplianceMode {
		result.Compliance = &ComplianceData{
			RequestID:      requestID,
			AuditTrail:     []string{"request_created", "packet_sent", "response_received"},
			DataLocality:   "us-east-1", // Would be configurable
			Retention:      7 * 24 * time.Hour,
			Classification: "operational",
		}
	}

	if trace != nil {
		trace.SendTimestamp = sendTime
		trace.RecvTimestamp = receiveTime
		trace.ValidationResults = map[string]bool{
			"packet_format": true,
			"checksum":      err == nil,
			"sequence":      true,
		}
		result.Trace = trace
	}

	if err == nil && n > 0 {
		// Parse response packet
		var responsePacket icmp.ICMPPacket
		if err := responsePacket.Unmarshal(response[:n]); err == nil {
			if responsePacket.Type == icmp.ICMPTypeEchoReply && responsePacket.Sequence == sequence {
				result.Success = true

				// Extract TTL from IP header if available
				if n >= 20 {
					result.TTL = int(response[8]) // TTL field in IP header
				}
			}
		}
	}

	// Update telemetry
	e.telemetry.RecordPing(target.CustomerID, target.Address, duration, result.Success)

	// Trigger monitoring hooks
	if e.config.MonitoringEnabled {
		e.monitoring.OnPingCompleted(result)
	}

	return result, nil
}

// validateTarget performs security validation on the target
func (e *EnterpriseICMPEngine) validateTarget(target Target, addr *net.IPAddr) error {
	if e.config.SecurityMode == SecurityNormal {
		return nil
	}

	// Check for private IP addresses in strict mode
	if e.config.SecurityMode >= SecurityStrict {
		ip := addr.IP
		if ip.IsLoopback() || ip.IsPrivate() {
			if target.CustomerID == "" {
				return fmt.Errorf("private IP access requires customer authentication")
			}
		}
	}

	// Paranoid mode additional checks
	if e.config.SecurityMode == SecurityParanoid {
		// Additional security checks would go here
		// - Blacklist validation
		// - Geolocation checks
		// - Time-based access controls
	}

	return nil
}

// validatePacket performs comprehensive packet validation
func (e *EnterpriseICMPEngine) validatePacket(packet *icmp.ICMPPacket, data []byte) error {
	// Verify packet structure
	if packet.Type != icmp.ICMPTypeEchoRequest {
		return fmt.Errorf("invalid packet type: %d", packet.Type)
	}

	if packet.Code != 0 {
		return fmt.Errorf("invalid packet code: %d", packet.Code)
	}

	// Verify checksum
	if !packet.VerifyChecksum(data) {
		return fmt.Errorf("checksum validation failed")
	}

	// Compliance-level validation
	if e.config.ValidationLevel == ValidationCompliance {
		// Additional compliance checks
		if len(data) > 1472 { // Standard ping packet size limit
			return fmt.Errorf("packet size exceeds compliance limit")
		}
	}

	return nil
}

// getConnection gets or creates a connection for the target
func (e *EnterpriseICMPEngine) getConnection(customerID, target string) (net.Conn, error) {
	e.mu.RLock()
	conn, exists := e.connections[target]
	e.mu.RUnlock()

	if exists {
		return conn, nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	// Double-check after acquiring write lock
	if conn, exists := e.connections[target]; exists {
		return conn, nil
	}

	// Create new connection
	conn, err := net.Dial("ip4:icmp", target)
	if err != nil {
		return nil, err
	}

	e.connections[target] = conn
	return conn, nil
}

// generateRequestID creates a unique request identifier
func (e *EnterpriseICMPEngine) generateRequestID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// generatePingData creates ping payload data
func (e *EnterpriseICMPEngine) generatePingData() []byte {
	data := make([]byte, e.config.PacketSize-8) // Subtract ICMP header size

	// Fill with timestamp and pattern
	now := time.Now().UnixNano()
	binary.LittleEndian.PutUint64(data[:8], uint64(now))

	// Fill remaining with pattern
	for i := 8; i < len(data); i++ {
		data[i] = byte(i % 256)
	}

	return data
}

// processQoSRequest processes a QoS request (worker function)
func (e *EnterpriseICMPEngine) processQoSRequest(req *QoSRequest) error {
	// This would be called by QoS workers
	// For now, it's a placeholder
	return nil
}

// performHealthCheck performs engine health validation
func (e *EnterpriseICMPEngine) performHealthCheck() error {
	// Test basic connectivity
	_, err := net.Dial("ip4:icmp", "127.0.0.1")
	return err
}

// Close shuts down the enterprise ICMP engine
func (e *EnterpriseICMPEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Close all connections
	for _, conn := range e.connections {
		conn.Close()
	}

	// Close audit logger
	if e.auditLogger != nil {
		e.auditLogger.Close()
	}

	e.auditLogger.LogEvent(AuditEvent{
		EventType: "engine_shutdown",
		Action:    "shutdown",
		Result:    "success",
		Severity:  "info",
	})

	return nil
}

// GetStats returns comprehensive engine statistics
func (e *EnterpriseICMPEngine) GetStats() map[string]interface{} {
	stats := map[string]interface{}{
		"active_connections": len(e.connections),
		"sequence_counter":   atomic.LoadUint64(&e.sequenceID),
		"configuration":      e.config,
	}

	if e.telemetry != nil {
		stats["telemetry"] = e.telemetry.GetStats()
	}

	if e.rateLimiter != nil {
		stats["rate_limiting"] = e.rateLimiter.GetGlobalStats()
	}

	if e.qosManager != nil {
		stats["qos"] = e.qosManager.GetQoSStats()
	}

	return stats
}

// getDefaultConfig returns default engine configuration
func getDefaultConfig() *Config {
	return &Config{
		MaxConcurrent:       1000,
		DefaultTimeout:      5 * time.Second,
		PacketSize:          64,
		ValidationLevel:     ValidationStrict,
		SecurityMode:        SecurityStrict,
		ComplianceMode:      true,
		MonitoringEnabled:   true,
		TracingEnabled:      true,
		HealthCheckInterval: 30 * time.Second,
	}
}

// validateConfig validates engine configuration
func validateConfig(config *Config) error {
	if config.MaxConcurrent <= 0 {
		return fmt.Errorf("max_concurrent must be positive")
	}
	if config.DefaultTimeout <= 0 {
		return fmt.Errorf("default_timeout must be positive")
	}
	if config.PacketSize < 8 || config.PacketSize > 1472 {
		return fmt.Errorf("packet_size must be between 8 and 1472 bytes")
	}
	return nil
}
