package enterprise

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// RateLimitTier defines different rate limiting tiers for customers
type RateLimitTier int

const (
	TierBasic RateLimitTier = iota
	TierProfessional
	TierEnterprise
	TierCustom
)

// RateLimit defines rate limiting parameters
type RateLimit struct {
	RequestsPerSecond int           `json:"requests_per_second"`
	BurstSize         int           `json:"burst_size"`
	WindowSize        time.Duration `json:"window_size"`
	MaxConcurrent     int           `json:"max_concurrent"`
}

// GetTierLimits returns default rate limits for each tier
func GetTierLimits(tier RateLimitTier) RateLimit {
	limits := map[RateLimitTier]RateLimit{
		TierBasic: {
			RequestsPerSecond: 10,
			BurstSize:         20,
			WindowSize:        time.Minute,
			MaxConcurrent:     5,
		},
		TierProfessional: {
			RequestsPerSecond: 100,
			BurstSize:         200,
			WindowSize:        time.Minute,
			MaxConcurrent:     50,
		},
		TierEnterprise: {
			RequestsPerSecond: 1000,
			BurstSize:         2000,
			WindowSize:        time.Minute,
			MaxConcurrent:     500,
		},
		TierCustom: {
			RequestsPerSecond: 10000,
			BurstSize:         20000,
			WindowSize:        time.Minute,
			MaxConcurrent:     5000,
		},
	}
	return limits[tier]
}

// TokenBucket implements a token bucket rate limiter
type TokenBucket struct {
	mu            sync.Mutex
	capacity      int
	tokens        int
	refillRate    time.Duration
	lastRefill    time.Time
	maxConcurrent int
	concurrent    int
}

// NewTokenBucket creates a new token bucket rate limiter
func NewTokenBucket(limit RateLimit) *TokenBucket {
	refillRate := time.Second / time.Duration(limit.RequestsPerSecond)

	return &TokenBucket{
		capacity:      limit.BurstSize,
		tokens:        limit.BurstSize,
		refillRate:    refillRate,
		lastRefill:    time.Now(),
		maxConcurrent: limit.MaxConcurrent,
		concurrent:    0,
	}
}

// Allow checks if a request is allowed under the rate limit
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	if tb.tokens > 0 && tb.concurrent < tb.maxConcurrent {
		tb.tokens--
		tb.concurrent++
		return true
	}

	return false
}

// Release decrements the concurrent request counter
func (tb *TokenBucket) Release() {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	if tb.concurrent > 0 {
		tb.concurrent--
	}
}

// refill adds tokens based on elapsed time
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	tokensToAdd := int(elapsed / tb.refillRate)

	if tokensToAdd > 0 {
		tb.tokens = min(tb.capacity, tb.tokens+tokensToAdd)
		tb.lastRefill = now
	}
}

// GetStats returns current bucket statistics
func (tb *TokenBucket) GetStats() map[string]interface{} {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	return map[string]interface{}{
		"tokens_available": tb.tokens,
		"capacity":         tb.capacity,
		"concurrent":       tb.concurrent,
		"max_concurrent":   tb.maxConcurrent,
		"utilization":      float64(tb.concurrent) / float64(tb.maxConcurrent),
	}
}

// RateLimiter provides multi-tier rate limiting
type RateLimiter struct {
	mu           sync.RWMutex
	buckets      map[string]*TokenBucket // customer_id -> bucket
	globalBucket *TokenBucket
	auditLogger  *AuditLogger
}

// RateLimiterConfig configures the rate limiter
type RateLimiterConfig struct {
	GlobalLimit RateLimit
	AuditLogger *AuditLogger
}

// NewRateLimiter creates a new multi-tier rate limiter
func NewRateLimiter(config RateLimiterConfig) *RateLimiter {
	return &RateLimiter{
		buckets:      make(map[string]*TokenBucket),
		globalBucket: NewTokenBucket(config.GlobalLimit),
		auditLogger:  config.AuditLogger,
	}
}

// SetCustomerLimit sets a custom rate limit for a specific customer
func (rl *RateLimiter) SetCustomerLimit(customerID string, limit RateLimit) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.buckets[customerID] = NewTokenBucket(limit)

	if rl.auditLogger != nil {
		rl.auditLogger.LogComplianceEvent("rate_limit_updated", customerID, "rate_limiter", "set_limit", map[string]interface{}{
			"requests_per_second": limit.RequestsPerSecond,
			"burst_size":          limit.BurstSize,
			"max_concurrent":      limit.MaxConcurrent,
		})
	}
}

// SetCustomerTier sets a customer to a predefined tier
func (rl *RateLimiter) SetCustomerTier(customerID string, tier RateLimitTier) {
	limit := GetTierLimits(tier)
	rl.SetCustomerLimit(customerID, limit)
}

// CheckLimit verifies if a request is allowed for a customer
func (rl *RateLimiter) CheckLimit(customerID string) (bool, string) {
	// Check global limit first
	if !rl.globalBucket.Allow() {
		if rl.auditLogger != nil {
			rl.auditLogger.LogSecurityEvent("rate_limit_exceeded", "", "global_limit_check", "denied", map[string]interface{}{
				"customer_id": customerID,
				"limit_type":  "global",
			})
		}
		return false, "global rate limit exceeded"
	}

	// Check customer-specific limit
	rl.mu.RLock()
	bucket, exists := rl.buckets[customerID]
	rl.mu.RUnlock()

	if !exists {
		// Use basic tier as default
		rl.SetCustomerTier(customerID, TierBasic)
		rl.mu.RLock()
		bucket = rl.buckets[customerID]
		rl.mu.RUnlock()
	}

	if !bucket.Allow() {
		rl.globalBucket.Release() // Release global token since customer limit failed
		if rl.auditLogger != nil {
			rl.auditLogger.LogSecurityEvent("rate_limit_exceeded", "", "customer_limit_check", "denied", map[string]interface{}{
				"customer_id": customerID,
				"limit_type":  "customer",
			})
		}
		return false, "customer rate limit exceeded"
	}

	return true, ""
}

// ReleaseLimit releases tokens for a completed request
func (rl *RateLimiter) ReleaseLimit(customerID string) {
	rl.globalBucket.Release()

	rl.mu.RLock()
	bucket, exists := rl.buckets[customerID]
	rl.mu.RUnlock()

	if exists {
		bucket.Release()
	}
}

// GetCustomerStats returns rate limiting statistics for a customer
func (rl *RateLimiter) GetCustomerStats(customerID string) map[string]interface{} {
	rl.mu.RLock()
	bucket, exists := rl.buckets[customerID]
	rl.mu.RUnlock()

	if !exists {
		return map[string]interface{}{
			"error": "customer not found",
		}
	}

	stats := bucket.GetStats()
	stats["customer_id"] = customerID
	return stats
}

// GetGlobalStats returns global rate limiting statistics
func (rl *RateLimiter) GetGlobalStats() map[string]interface{} {
	stats := rl.globalBucket.GetStats()

	rl.mu.RLock()
	stats["active_customers"] = len(rl.buckets)
	rl.mu.RUnlock()

	return stats
}

// QoSPriority defines Quality of Service priority levels
type QoSPriority int

const (
	PriorityLow QoSPriority = iota
	PriorityNormal
	PriorityHigh
	PriorityCritical
	PriorityEmergency
)

// QoSRequest represents a request with QoS parameters
type QoSRequest struct {
	ID         string        `json:"id"`
	CustomerID string        `json:"customer_id"`
	Priority   QoSPriority   `json:"priority"`
	Target     string        `json:"target"`
	Timeout    time.Duration `json:"timeout"`
	CreatedAt  time.Time     `json:"created_at"`
	SLA        *SLAConfig    `json:"sla,omitempty"`
}

// SLAConfig defines Service Level Agreement parameters
type SLAConfig struct {
	MaxLatency     time.Duration `json:"max_latency"`
	MinSuccessRate float64       `json:"min_success_rate"`
	MaxPacketLoss  float64       `json:"max_packet_loss"`
	AlertThreshold float64       `json:"alert_threshold"`
}

// QoSManager handles Quality of Service and request prioritization
type QoSManager struct {
	mu          sync.RWMutex
	queues      map[QoSPriority]chan *QoSRequest
	workers     map[QoSPriority]int
	auditLogger *AuditLogger
	metrics     *QoSMetrics
	slaConfigs  map[string]*SLAConfig // customer_id -> SLA
}

// QoSMetrics tracks QoS performance metrics
type QoSMetrics struct {
	mu                sync.RWMutex
	requestsProcessed map[QoSPriority]int64
	averageLatency    map[QoSPriority]time.Duration
	slaViolations     map[string]int64 // customer_id -> violations
}

// QoSConfig configures the QoS manager
type QoSConfig struct {
	QueueSizes   map[QoSPriority]int
	WorkerCounts map[QoSPriority]int
	AuditLogger  *AuditLogger
}

// NewQoSManager creates a new Quality of Service manager
func NewQoSManager(config QoSConfig) *QoSManager {
	defaultQueueSizes := map[QoSPriority]int{
		PriorityLow:       1000,
		PriorityNormal:    2000,
		PriorityHigh:      1000,
		PriorityCritical:  500,
		PriorityEmergency: 100,
	}

	defaultWorkerCounts := map[QoSPriority]int{
		PriorityLow:       5,
		PriorityNormal:    10,
		PriorityHigh:      15,
		PriorityCritical:  20,
		PriorityEmergency: 25,
	}

	if config.QueueSizes == nil {
		config.QueueSizes = defaultQueueSizes
	}
	if config.WorkerCounts == nil {
		config.WorkerCounts = defaultWorkerCounts
	}

	qm := &QoSManager{
		queues:      make(map[QoSPriority]chan *QoSRequest),
		workers:     config.WorkerCounts,
		auditLogger: config.AuditLogger,
		metrics: &QoSMetrics{
			requestsProcessed: make(map[QoSPriority]int64),
			averageLatency:    make(map[QoSPriority]time.Duration),
			slaViolations:     make(map[string]int64),
		},
		slaConfigs: make(map[string]*SLAConfig),
	}

	// Initialize queues
	for priority, size := range config.QueueSizes {
		qm.queues[priority] = make(chan *QoSRequest, size)
	}

	return qm
}

// SetCustomerSLA sets SLA configuration for a customer
func (qm *QoSManager) SetCustomerSLA(customerID string, sla *SLAConfig) {
	qm.mu.Lock()
	defer qm.mu.Unlock()

	qm.slaConfigs[customerID] = sla

	if qm.auditLogger != nil {
		qm.auditLogger.LogComplianceEvent("sla_updated", customerID, "qos_manager", "set_sla", map[string]interface{}{
			"max_latency":      sla.MaxLatency.String(),
			"min_success_rate": sla.MinSuccessRate,
			"max_packet_loss":  sla.MaxPacketLoss,
			"alert_threshold":  sla.AlertThreshold,
		})
	}
}

// EnqueueRequest adds a request to the appropriate priority queue
func (qm *QoSManager) EnqueueRequest(req *QoSRequest) error {
	queue, exists := qm.queues[req.Priority]
	if !exists {
		return fmt.Errorf("invalid priority level: %d", req.Priority)
	}

	select {
	case queue <- req:
		if qm.auditLogger != nil {
			qm.auditLogger.LogEvent(AuditEvent{
				EventType:  "qos_enqueue",
				CustomerID: req.CustomerID,
				Resource:   req.Target,
				Action:     "enqueue",
				Result:     "success",
				Details: map[string]interface{}{
					"priority":   req.Priority,
					"request_id": req.ID,
				},
				Severity: "info",
			})
		}
		return nil
	default:
		// Queue is full
		if qm.auditLogger != nil {
			qm.auditLogger.LogSecurityEvent("qos_queue_full", "", "enqueue", "failed", map[string]interface{}{
				"priority":    req.Priority,
				"customer_id": req.CustomerID,
				"request_id":  req.ID,
			})
		}
		return fmt.Errorf("priority queue %d is full", req.Priority)
	}
}

// StartWorkers starts QoS workers for processing requests
func (qm *QoSManager) StartWorkers(ctx context.Context, handler func(*QoSRequest) error) {
	for priority, count := range qm.workers {
		queue := qm.queues[priority]

		for i := 0; i < count; i++ {
			go qm.worker(ctx, priority, queue, handler)
		}
	}
}

// worker processes requests from a priority queue
func (qm *QoSManager) worker(ctx context.Context, priority QoSPriority, queue chan *QoSRequest, handler func(*QoSRequest) error) {
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-queue:
			start := time.Now()
			err := handler(req)
			duration := time.Since(start)

			qm.updateMetrics(priority, req.CustomerID, duration, err == nil)

			if qm.auditLogger != nil {
				result := "success"
				if err != nil {
					result = "error"
				}

				qm.auditLogger.LogEvent(AuditEvent{
					EventType:  "qos_processed",
					CustomerID: req.CustomerID,
					Resource:   req.Target,
					Action:     "process",
					Result:     result,
					Details: map[string]interface{}{
						"priority":    priority,
						"request_id":  req.ID,
						"duration_ms": duration.Milliseconds(),
						"error":       err,
					},
					Severity: "info",
				})
			}

			// Check SLA compliance
			qm.checkSLACompliance(req, duration, err == nil)
		}
	}
}

// updateMetrics updates QoS performance metrics
func (qm *QoSManager) updateMetrics(priority QoSPriority, customerID string, duration time.Duration, success bool) {
	qm.metrics.mu.Lock()
	defer qm.metrics.mu.Unlock()

	qm.metrics.requestsProcessed[priority]++

	// Update average latency (simple moving average)
	currentAvg := qm.metrics.averageLatency[priority]
	count := qm.metrics.requestsProcessed[priority]
	qm.metrics.averageLatency[priority] = (currentAvg*time.Duration(count-1) + duration) / time.Duration(count)
}

// checkSLACompliance verifies if request meets SLA requirements
func (qm *QoSManager) checkSLACompliance(req *QoSRequest, duration time.Duration, success bool) {
	qm.mu.RLock()
	sla, exists := qm.slaConfigs[req.CustomerID]
	qm.mu.RUnlock()

	if !exists || req.SLA != nil {
		sla = req.SLA // Use request-specific SLA if provided
	}

	if sla == nil {
		return // No SLA configured
	}

	violation := false
	violationReasons := []string{}

	if duration > sla.MaxLatency {
		violation = true
		violationReasons = append(violationReasons, fmt.Sprintf("latency %v exceeds max %v", duration, sla.MaxLatency))
	}

	if !success {
		violation = true
		violationReasons = append(violationReasons, "request failed")
	}

	if violation {
		qm.metrics.mu.Lock()
		qm.metrics.slaViolations[req.CustomerID]++
		qm.metrics.mu.Unlock()

		if qm.auditLogger != nil {
			qm.auditLogger.LogComplianceEvent("sla_violation", req.CustomerID, req.Target, "sla_check", map[string]interface{}{
				"request_id":  req.ID,
				"duration":    duration.String(),
				"max_latency": sla.MaxLatency.String(),
				"reasons":     violationReasons,
			})
		}
	}
}

// GetQoSStats returns QoS performance statistics
func (qm *QoSManager) GetQoSStats() map[string]interface{} {
	qm.metrics.mu.RLock()
	defer qm.metrics.mu.RUnlock()

	stats := map[string]interface{}{
		"requests_processed": qm.metrics.requestsProcessed,
		"average_latency":    qm.metrics.averageLatency,
		"sla_violations":     qm.metrics.slaViolations,
		"queue_lengths":      make(map[QoSPriority]int),
	}

	// Get current queue lengths
	for priority, queue := range qm.queues {
		stats["queue_lengths"].(map[QoSPriority]int)[priority] = len(queue)
	}

	return stats
}

// GetCustomerSLAStats returns SLA statistics for a specific customer
func (qm *QoSManager) GetCustomerSLAStats(customerID string) map[string]interface{} {
	qm.metrics.mu.RLock()
	violations := qm.metrics.slaViolations[customerID]
	qm.metrics.mu.RUnlock()

	qm.mu.RLock()
	sla := qm.slaConfigs[customerID]
	qm.mu.RUnlock()

	stats := map[string]interface{}{
		"customer_id":    customerID,
		"sla_violations": violations,
	}

	if sla != nil {
		stats["sla_config"] = sla
	}

	return stats
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
