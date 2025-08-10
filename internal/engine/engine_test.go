package engine

import (
	"context"
	"testing"
	"time"

	"github.com/pingutil/pingutil/pkg/config"
)

func TestEngineCreation(t *testing.T) {
	cfg := config.Default()

	engine, err := New(cfg)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	// Test capabilities
	capabilities := engine.GetCapabilities()
	if capabilities == nil {
		t.Fatal("Capabilities should not be nil")
	}

	// Check required capabilities
	requiredKeys := []string{"timer_precision", "requires_privileges", "platform_resolution"}
	for _, key := range requiredKeys {
		if _, exists := capabilities[key]; !exists {
			t.Errorf("Missing capability: %s", key)
		}
	}
}

func TestEnginePerformanceStats(t *testing.T) {
	cfg := config.Default()

	engine, err := New(cfg)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	stats := engine.GetPerformanceStats()
	if stats == nil {
		t.Fatal("Performance stats should not be nil")
	}

	// Check timer availability
	if available, ok := stats["timer_available"]; !ok || !available.(bool) {
		t.Error("Timer should be available")
	}

	// Check timer precision
	if precision, ok := stats["timer_precision"]; ok {
		t.Logf("Timer precision: %v", precision)
	}

	// Check timer overhead
	if overhead, ok := stats["timer_overhead_ns"]; ok {
		overheadNs := overhead.(int64)
		t.Logf("Timer overhead: %d ns", overheadNs)

		// Verify overhead is within acceptable range (should be < 50µs = 50,000ns)
		if overheadNs > 50000 {
			t.Errorf("Timer overhead too high: %d ns (should be < 50,000 ns)", overheadNs)
		}
	}
}

func TestTimingPrecision(t *testing.T) {
	cfg := config.Default()

	engine, err := New(cfg)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	capabilities := engine.GetCapabilities()

	// Check timer precision meets ±0.1ms target
	if precision, ok := capabilities["timer_precision"]; ok {
		if dur, ok := precision.(time.Duration); ok {
			target := 100 * time.Microsecond // ±0.1ms
			if dur > target {
				t.Errorf("Timer precision %v exceeds target %v", dur, target)
			} else {
				t.Logf("✅ Precision target MET: %v (target: ±%v)", dur, target)
			}
		}
	}
}

func TestPingExecution(t *testing.T) {
	cfg := config.Default()

	engine, err := New(cfg)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &PingRequest{
		Target:   "127.0.0.1", // localhost should always be reachable
		Count:    3,
		Interval: 100 * time.Millisecond,
		Timeout:  1 * time.Second,
	}

	results := engine.Ping(ctx, req)

	count := 0
	for result := range results {
		count++
		t.Logf("Ping %d: Success=%v, Duration=%v, Protocol=%s, TimePrecise=%v",
			result.Sequence, result.Success, result.Duration, result.Protocol, result.TimePrecise)

		if result.Error != nil {
			t.Logf("  Error: %v", result.Error)
		}

		// Verify sequence numbers
		if result.Sequence != count {
			t.Errorf("Expected sequence %d, got %d", count, result.Sequence)
		}

		// Verify target is set
		if result.Target != req.Target {
			t.Errorf("Expected target %s, got %s", req.Target, result.Target)
		}
	}

	if count != req.Count {
		t.Errorf("Expected %d results, got %d", req.Count, count)
	}
}

func TestEngineClose(t *testing.T) {
	cfg := config.Default()

	engine, err := New(cfg)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}

	// Test that close doesn't error
	err = engine.Close()
	if err != nil {
		t.Errorf("Engine close failed: %v", err)
	}

	// Test that multiple closes don't error
	err = engine.Close()
	if err != nil {
		t.Errorf("Second engine close failed: %v", err)
	}
}

// Benchmark timer performance
func BenchmarkTimerPerformance(b *testing.B) {
	cfg := config.Default()

	engine, err := New(cfg)
	if err != nil {
		b.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// Simulate timing operation
			engine.timer.Start()
			_ = engine.timer.Elapsed()
		}
	})
}

// Benchmark ping operation overhead
func BenchmarkPingCreation(b *testing.B) {
	cfg := config.Default()

	engine, err := New(cfg)
	if err != nil {
		b.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	req := &PingRequest{
		Target:   "127.0.0.1",
		Count:    1,
		Interval: 1 * time.Millisecond,
		Timeout:  1 * time.Second,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		results := engine.Ping(ctx, req)
		// Just start the ping, don't wait for results
		go func() {
			for range results {
				// Drain results
			}
		}()
	}
}

// Test throughput capability
func TestThroughputCapability(t *testing.T) {
	cfg := config.Default()

	engine, err := New(cfg)
	if err != nil {
		t.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	// Test high-frequency ping generation
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 100 pps for 2 seconds = 200 pings
	req := &PingRequest{
		Target:   "127.0.0.1",
		Interval: 10 * time.Millisecond, // 100 pps
		Timeout:  100 * time.Millisecond,
	}

	results := engine.Ping(ctx, req)

	startTime := time.Now()
	count := 0
	for result := range results {
		count++
		_ = result // Process result
	}
	elapsed := time.Since(startTime)

	actualPPS := float64(count) / elapsed.Seconds()
	t.Logf("Generated %d pings in %v (%.1f pps)", count, elapsed, actualPPS)

	// We should be able to generate at least 50 pps even with fallback mode
	if actualPPS < 50 {
		t.Errorf("Throughput too low: %.1f pps (expected > 50 pps)", actualPPS)
	}

	// Log whether we're meeting enterprise targets
	if actualPPS >= 1000 {
		t.Logf("✅ ENTERPRISE THROUGHPUT TARGET MET: %.1f pps", actualPPS)
	} else {
		t.Logf("⚠️  Enterprise throughput target not met: %.1f pps (target: 1000 pps)", actualPPS)
		t.Logf("   This may be due to unprivileged mode or system limitations")
	}
}
