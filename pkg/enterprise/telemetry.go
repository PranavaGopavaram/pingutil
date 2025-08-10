package enterprise

import (
	"context"
	"sync"
	"time"
)

// TelemetryCollector collects and aggregates performance telemetry
type TelemetryCollector struct {
	mu          sync.RWMutex
	metrics     map[string]*CustomerMetrics
	globalStats *GlobalStats
}

// CustomerMetrics tracks metrics for a specific customer
type CustomerMetrics struct {
	CustomerID     string                    `json:"customer_id"`
	TotalRequests  int64                     `json:"total_requests"`
	SuccessCount   int64                     `json:"success_count"`
	FailureCount   int64                     `json:"failure_count"`
	AverageLatency time.Duration             `json:"average_latency"`
	MinLatency     time.Duration             `json:"min_latency"`
	MaxLatency     time.Duration             `json:"max_latency"`
	LastUpdate     time.Time                 `json:"last_update"`
	Targets        map[string]*TargetMetrics `json:"targets"`
}

// TargetMetrics tracks metrics for a specific target
type TargetMetrics struct {
	Target         string        `json:"target"`
	RequestCount   int64         `json:"request_count"`
	SuccessRate    float64       `json:"success_rate"`
	AverageLatency time.Duration `json:"average_latency"`
	PacketLoss     float64       `json:"packet_loss"`
	LastSeen       time.Time     `json:"last_seen"`
}

// GlobalStats tracks system-wide statistics
type GlobalStats struct {
	TotalCustomers int           `json:"total_customers"`
	TotalRequests  int64         `json:"total_requests"`
	AverageLatency time.Duration `json:"average_latency"`
	SystemUptime   time.Duration `json:"system_uptime"`
	LastUpdate     time.Time     `json:"last_update"`
	startTime      time.Time
}

// NewTelemetryCollector creates a new telemetry collector
func NewTelemetryCollector() *TelemetryCollector {
	return &TelemetryCollector{
		metrics: make(map[string]*CustomerMetrics),
		globalStats: &GlobalStats{
			startTime:  time.Now(),
			LastUpdate: time.Now(),
		},
	}
}

// RecordPing records a ping operation result
func (tc *TelemetryCollector) RecordPing(customerID, target string, duration time.Duration, success bool) {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	// Update customer metrics
	customer, exists := tc.metrics[customerID]
	if !exists {
		customer = &CustomerMetrics{
			CustomerID: customerID,
			Targets:    make(map[string]*TargetMetrics),
		}
		tc.metrics[customerID] = customer
		tc.globalStats.TotalCustomers++
	}

	customer.TotalRequests++
	if success {
		customer.SuccessCount++
	} else {
		customer.FailureCount++
	}

	// Update latency statistics
	if customer.TotalRequests == 1 {
		customer.AverageLatency = duration
		customer.MinLatency = duration
		customer.MaxLatency = duration
	} else {
		customer.AverageLatency = (customer.AverageLatency*time.Duration(customer.TotalRequests-1) + duration) / time.Duration(customer.TotalRequests)
		if duration < customer.MinLatency {
			customer.MinLatency = duration
		}
		if duration > customer.MaxLatency {
			customer.MaxLatency = duration
		}
	}

	customer.LastUpdate = time.Now()

	// Update target-specific metrics
	targetMetrics, exists := customer.Targets[target]
	if !exists {
		targetMetrics = &TargetMetrics{
			Target: target,
		}
		customer.Targets[target] = targetMetrics
	}

	targetMetrics.RequestCount++
	successCount := int64(0)
	if success {
		successCount = 1
	}

	// Update target statistics
	if targetMetrics.RequestCount == 1 {
		targetMetrics.AverageLatency = duration
		targetMetrics.SuccessRate = float64(successCount)
	} else {
		targetMetrics.AverageLatency = (targetMetrics.AverageLatency*time.Duration(targetMetrics.RequestCount-1) + duration) / time.Duration(targetMetrics.RequestCount)
		targetMetrics.SuccessRate = (targetMetrics.SuccessRate*float64(targetMetrics.RequestCount-1) + float64(successCount)) / float64(targetMetrics.RequestCount)
	}

	targetMetrics.PacketLoss = 1.0 - targetMetrics.SuccessRate
	targetMetrics.LastSeen = time.Now()

	// Update global statistics
	tc.globalStats.TotalRequests++
	tc.globalStats.AverageLatency = (tc.globalStats.AverageLatency*time.Duration(tc.globalStats.TotalRequests-1) + duration) / time.Duration(tc.globalStats.TotalRequests)
	tc.globalStats.SystemUptime = time.Since(tc.globalStats.startTime)
	tc.globalStats.LastUpdate = time.Now()
}

// GetStats returns comprehensive telemetry statistics
func (tc *TelemetryCollector) GetStats() map[string]any {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	stats := map[string]any{
		"global":    tc.globalStats,
		"customers": make(map[string]*CustomerMetrics),
	}

	for id, metrics := range tc.metrics {
		stats["customers"].(map[string]*CustomerMetrics)[id] = metrics
	}

	return stats
}

// PacketTracer provides detailed packet tracing capabilities
type PacketTracer struct {
	mu      sync.RWMutex
	enabled bool
	traces  map[string]*PacketTrace
}

// NewPacketTracer creates a new packet tracer
func NewPacketTracer(enabled bool) *PacketTracer {
	return &PacketTracer{
		enabled: enabled,
		traces:  make(map[string]*PacketTrace),
	}
}

// StartTrace begins tracing a packet
func (pt *PacketTracer) StartTrace(requestID, target string) *PacketTrace {
	if !pt.enabled {
		return nil
	}

	pt.mu.Lock()
	defer pt.mu.Unlock()

	trace := &PacketTrace{
		PacketID:          requestID,
		ValidationResults: make(map[string]bool),
		SecurityChecks:    make(map[string]bool),
	}

	pt.traces[requestID] = trace
	return trace
}

// GetTrace retrieves a packet trace
func (pt *PacketTracer) GetTrace(requestID string) *PacketTrace {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	return pt.traces[requestID]
}

// MonitoringHooks provides integration points for external monitoring systems
type MonitoringHooks struct {
	mu      sync.RWMutex
	enabled bool
	hooks   []func(*PingResult)
}

// NewMonitoringHooks creates new monitoring hooks
func NewMonitoringHooks(enabled bool) *MonitoringHooks {
	return &MonitoringHooks{
		enabled: enabled,
		hooks:   make([]func(*PingResult), 0),
	}
}

// AddHook adds a monitoring hook function
func (mh *MonitoringHooks) AddHook(hook func(*PingResult)) {
	if !mh.enabled {
		return
	}

	mh.mu.Lock()
	defer mh.mu.Unlock()

	mh.hooks = append(mh.hooks, hook)
}

// OnPingCompleted triggers all monitoring hooks
func (mh *MonitoringHooks) OnPingCompleted(result *PingResult) {
	if !mh.enabled {
		return
	}

	mh.mu.RLock()
	hooks := make([]func(*PingResult), len(mh.hooks))
	copy(hooks, mh.hooks)
	mh.mu.RUnlock()

	for _, hook := range hooks {
		go hook(result) // Execute hooks asynchronously
	}
}

// HealthChecker monitors engine health and performance
type HealthChecker struct {
	mu         sync.RWMutex
	interval   time.Duration
	status     HealthStatus
	history    []HealthCheckResult
	maxHistory int
}

// HealthStatus represents the current health status
type HealthStatus struct {
	Healthy     bool           `json:"healthy"`
	LastCheck   time.Time      `json:"last_check"`
	Issues      []string       `json:"issues,omitempty"`
	Performance map[string]any `json:"performance"`
}

// HealthCheckResult represents a single health check result
type HealthCheckResult struct {
	Timestamp time.Time     `json:"timestamp"`
	Healthy   bool          `json:"healthy"`
	Duration  time.Duration `json:"duration"`
	Issues    []string      `json:"issues,omitempty"`
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(interval time.Duration) *HealthChecker {
	return &HealthChecker{
		interval:   interval,
		maxHistory: 100,
		status: HealthStatus{
			Healthy:     true,
			Performance: make(map[string]any),
		},
		history: make([]HealthCheckResult, 0),
	}
}

// Start begins periodic health checking
func (hc *HealthChecker) Start(ctx context.Context, checkFunc func() error) {
	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hc.performCheck(checkFunc)
		}
	}
}

// performCheck executes a health check
func (hc *HealthChecker) performCheck(checkFunc func() error) {
	start := time.Now()
	err := checkFunc()
	duration := time.Since(start)

	hc.mu.Lock()
	defer hc.mu.Unlock()

	result := HealthCheckResult{
		Timestamp: start,
		Healthy:   err == nil,
		Duration:  duration,
	}

	if err != nil {
		result.Issues = []string{err.Error()}
	}

	// Update current status
	hc.status.Healthy = err == nil
	hc.status.LastCheck = start
	hc.status.Performance["last_check_duration"] = duration

	if err != nil {
		hc.status.Issues = result.Issues
	} else {
		hc.status.Issues = nil
	}

	// Add to history
	hc.history = append(hc.history, result)
	if len(hc.history) > hc.maxHistory {
		hc.history = hc.history[1:]
	}
}

// GetStatus returns current health status
func (hc *HealthChecker) GetStatus() HealthStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	// Create a copy to avoid race conditions
	status := hc.status
	status.Performance = make(map[string]any)
	for k, v := range hc.status.Performance {
		status.Performance[k] = v
	}

	return status
}

// GetHistory returns health check history
func (hc *HealthChecker) GetHistory() []HealthCheckResult {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	history := make([]HealthCheckResult, len(hc.history))
	copy(history, hc.history)
	return history
}
