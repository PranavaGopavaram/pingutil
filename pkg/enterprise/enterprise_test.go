package enterprise

import (
	"testing"
	"time"
)

func TestAuditLogger(t *testing.T) {
	config := AuditConfig{
		Level:          AuditLevelFull,
		MaxEvents:      1000,
		ComplianceMode: true,
	}

	logger, err := NewAuditLogger(config)
	if err != nil {
		t.Fatalf("Failed to create audit logger: %v", err)
	}
	defer logger.Close()

	// Test basic event logging
	event := AuditEvent{
		EventType:  "test_event",
		UserID:     "test_user",
		CustomerID: "test_customer",
		Action:     "test",
		Result:     "success",
		Severity:   "info",
	}

	logger.LogEvent(event)

	// Test event retrieval
	filter := AuditEventFilter{
		EventType: "test_event",
	}

	events := logger.GetEvents(filter)
	if len(events) != 1 {
		t.Errorf("Expected 1 event, got %d", len(events))
	}

	if events[0].EventType != "test_event" {
		t.Errorf("Expected event type 'test_event', got '%s'", events[0].EventType)
	}

	// Test integrity verification
	intact, _ := logger.VerifyIntegrity()
	if !intact {
		t.Error("Audit log integrity check failed")
	}
}

func TestRateLimiter(t *testing.T) {
	config := RateLimiterConfig{
		GlobalLimit: RateLimit{
			RequestsPerSecond: 10,
			BurstSize:         20,
			MaxConcurrent:     5,
		},
	}

	limiter := NewRateLimiter(config)

	// Set a customer tier
	limiter.SetCustomerTier("customer1", TierBasic)

	// Test rate limiting
	allowed, reason := limiter.CheckLimit("customer1")
	if !allowed {
		t.Errorf("First request should be allowed, got: %s", reason)
	}

	// Test that we can make at least a few more requests
	allowedCount := 1         // Already used one
	for i := 0; i < 10; i++ { // Try a reasonable number
		allowed, _ = limiter.CheckLimit("customer1")
		if allowed {
			allowedCount++
		}
	}

	// Should allow at least a few requests
	if allowedCount < 2 {
		t.Errorf("Expected to allow at least 2 requests, got %d", allowedCount)
	}

	// Test release
	limiter.ReleaseLimit("customer1")

	// Get stats
	stats := limiter.GetCustomerStats("customer1")
	if stats["customer_id"] != "customer1" {
		t.Error("Customer stats should include customer ID")
	}
}

func TestQoSManager(t *testing.T) {
	config := QoSConfig{
		QueueSizes: map[QoSPriority]int{
			PriorityHigh:   10,
			PriorityNormal: 20,
		},
		WorkerCounts: map[QoSPriority]int{
			PriorityHigh:   2,
			PriorityNormal: 1,
		},
	}

	qm := NewQoSManager(config)

	// Test SLA configuration
	sla := &SLAConfig{
		MaxLatency:     100 * time.Millisecond,
		MinSuccessRate: 0.99,
		MaxPacketLoss:  0.01,
	}
	qm.SetCustomerSLA("customer1", sla)

	// Test request enqueueing
	req := &QoSRequest{
		ID:         "test-req-1",
		CustomerID: "customer1",
		Priority:   PriorityHigh,
		Target:     "test.example.com",
		CreatedAt:  time.Now(),
		SLA:        sla,
	}

	err := qm.EnqueueRequest(req)
	if err != nil {
		t.Errorf("Failed to enqueue request: %v", err)
	}

	// Test statistics
	stats := qm.GetQoSStats()
	if stats == nil {
		t.Error("QoS stats should not be nil")
	}

	customerStats := qm.GetCustomerSLAStats("customer1")
	if customerStats["customer_id"] != "customer1" {
		t.Error("Customer SLA stats should include customer ID")
	}
}

func TestTelemetryCollector(t *testing.T) {
	tc := NewTelemetryCollector()

	// Record some ping results
	tc.RecordPing("customer1", "target1.com", 50*time.Millisecond, true)
	tc.RecordPing("customer1", "target1.com", 75*time.Millisecond, true)
	tc.RecordPing("customer1", "target2.com", 100*time.Millisecond, false)

	stats := tc.GetStats()
	if stats == nil {
		t.Fatal("Stats should not be nil")
	}

	customers := stats["customers"].(map[string]*CustomerMetrics)
	customer1 := customers["customer1"]

	if customer1 == nil {
		t.Fatal("Customer1 metrics should exist")
	}

	if customer1.TotalRequests != 3 {
		t.Errorf("Expected 3 total requests, got %d", customer1.TotalRequests)
	}

	if customer1.SuccessCount != 2 {
		t.Errorf("Expected 2 successful requests, got %d", customer1.SuccessCount)
	}

	if customer1.FailureCount != 1 {
		t.Errorf("Expected 1 failed request, got %d", customer1.FailureCount)
	}

	// Check target-specific metrics
	if len(customer1.Targets) != 2 {
		t.Errorf("Expected 2 targets, got %d", len(customer1.Targets))
	}

	target1 := customer1.Targets["target1.com"]
	if target1 == nil {
		t.Error("Target1 metrics should exist")
	} else {
		if target1.RequestCount != 2 {
			t.Errorf("Expected 2 requests for target1, got %d", target1.RequestCount)
		}
		if target1.SuccessRate != 1.0 {
			t.Errorf("Expected 100%% success rate for target1, got %f", target1.SuccessRate)
		}
	}
}

func TestPacketTracer(t *testing.T) {
	tracer := NewPacketTracer(true)

	// Start a trace
	trace := tracer.StartTrace("req-1", "example.com")
	if trace == nil {
		t.Error("Trace should not be nil when tracing is enabled")
	}

	if trace.PacketID != "req-1" {
		t.Errorf("Expected packet ID 'req-1', got '%s'", trace.PacketID)
	}

	// Test disabled tracer
	disabledTracer := NewPacketTracer(false)
	disabledTrace := disabledTracer.StartTrace("req-2", "example.com")
	if disabledTrace != nil {
		t.Error("Trace should be nil when tracing is disabled")
	}
}

func TestMonitoringHooks(t *testing.T) {
	hooks := NewMonitoringHooks(true)

	// Track if hook was called
	hookCalled := false
	testHook := func(result *PingResult) {
		hookCalled = true
	}

	hooks.AddHook(testHook)

	// Trigger hooks
	result := &PingResult{
		ID:      "test-result",
		Success: true,
	}

	hooks.OnPingCompleted(result)

	// Give time for async execution
	time.Sleep(10 * time.Millisecond)

	if !hookCalled {
		t.Error("Monitoring hook should have been called")
	}
}

func TestHealthChecker(t *testing.T) {
	hc := NewHealthChecker(10 * time.Millisecond)

	// Test healthy check function
	healthyCheck := func() error {
		return nil
	}

	// Perform a single check
	hc.performCheck(healthyCheck)

	status := hc.GetStatus()
	if !status.Healthy {
		t.Error("Health status should be healthy")
	}

	if status.LastCheck.IsZero() {
		t.Error("Last check time should be set")
	}

	// Test history
	history := hc.GetHistory()
	if len(history) != 1 {
		t.Errorf("Expected 1 history entry, got %d", len(history))
	}

	if !history[0].Healthy {
		t.Error("History entry should show healthy status")
	}
}

func TestEnterpriseICMPEngine(t *testing.T) {
	config := &Config{
		MaxConcurrent:       10,
		DefaultTimeout:      1 * time.Second,
		PacketSize:          64,
		ValidationLevel:     ValidationBasic,
		SecurityMode:        SecurityNormal,
		ComplianceMode:      false,
		MonitoringEnabled:   false,
		TracingEnabled:      false,
		HealthCheckInterval: 30 * time.Second,
	}

	engine, err := NewEnterpriseICMPEngine(config)
	if err != nil {
		t.Fatalf("Failed to create enterprise ICMP engine: %v", err)
	}
	defer engine.Close()

	// Test configuration validation
	if engine.config.MaxConcurrent != 10 {
		t.Errorf("Expected max concurrent 10, got %d", engine.config.MaxConcurrent)
	}

	// Test stats retrieval
	stats := engine.GetStats()
	if stats == nil {
		t.Error("Engine stats should not be nil")
	}

	if stats["active_connections"] != 0 {
		t.Error("Active connections should be 0 initially")
	}

	// Test rate limiter setup
	engine.rateLimiter.SetCustomerTier("test_customer", TierBasic)
	allowed, _ := engine.rateLimiter.CheckLimit("test_customer")
	if !allowed {
		t.Error("Rate limiter should allow initial request")
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				MaxConcurrent:  10,
				DefaultTimeout: 5 * time.Second,
				PacketSize:     64,
			},
			wantErr: false,
		},
		{
			name: "invalid max concurrent",
			config: &Config{
				MaxConcurrent:  0,
				DefaultTimeout: 5 * time.Second,
				PacketSize:     64,
			},
			wantErr: true,
		},
		{
			name: "invalid timeout",
			config: &Config{
				MaxConcurrent:  10,
				DefaultTimeout: 0,
				PacketSize:     64,
			},
			wantErr: true,
		},
		{
			name: "invalid packet size",
			config: &Config{
				MaxConcurrent:  10,
				DefaultTimeout: 5 * time.Second,
				PacketSize:     2000, // Too large
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRateLimitTiers(t *testing.T) {
	tiers := []RateLimitTier{TierBasic, TierProfessional, TierEnterprise, TierCustom}

	for _, tier := range tiers {
		limits := GetTierLimits(tier)

		if limits.RequestsPerSecond <= 0 {
			t.Errorf("Tier %d should have positive requests per second", tier)
		}

		if limits.BurstSize <= 0 {
			t.Errorf("Tier %d should have positive burst size", tier)
		}

		if limits.MaxConcurrent <= 0 {
			t.Errorf("Tier %d should have positive max concurrent", tier)
		}
	}
}

func BenchmarkRateLimiter(b *testing.B) {
	config := RateLimiterConfig{
		GlobalLimit: GetTierLimits(TierEnterprise),
	}
	limiter := NewRateLimiter(config)
	limiter.SetCustomerTier("customer1", TierEnterprise)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			allowed, _ := limiter.CheckLimit("customer1")
			if allowed {
				limiter.ReleaseLimit("customer1")
			}
		}
	})
}

func BenchmarkAuditLogger(b *testing.B) {
	config := AuditConfig{
		Level:     AuditLevelBasic,
		MaxEvents: 100000,
	}
	logger, _ := NewAuditLogger(config)
	defer logger.Close()

	event := AuditEvent{
		EventType:  "benchmark_event",
		UserID:     "bench_user",
		CustomerID: "bench_customer",
		Action:     "benchmark",
		Result:     "success",
		Severity:   "info",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.LogEvent(event)
	}
}

func BenchmarkTelemetryCollector(b *testing.B) {
	tc := NewTelemetryCollector()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		customerID := "customer1"
		target := "target.example.com"
		duration := 50 * time.Millisecond

		for pb.Next() {
			tc.RecordPing(customerID, target, duration, true)
		}
	})
}
