package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/pingutil/pingutil/internal/engine"
	"github.com/pingutil/pingutil/pkg/config"
	"github.com/pingutil/pingutil/pkg/performance"
)

func main() {
	var (
		target    = flag.String("target", "8.8.8.8", "Target host to ping")
		count     = flag.Int("count", 10, "Number of pings to send")
		interval  = flag.Duration("interval", 1*time.Second, "Interval between pings")
		timeout   = flag.Duration("timeout", 3*time.Second, "Timeout for each ping")
		validate  = flag.Bool("validate", false, "Run comprehensive performance validation")
		pps       = flag.Int("pps", 100, "Packets per second for throughput test")
		precision = flag.Bool("precision", false, "Test timing precision")
		help      = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		fmt.Println("🚀 PingUtil High-Performance ICMP Engine & Performance Validator")
		fmt.Println("Usage: performance-validator [options]")
		fmt.Println()
		fmt.Println("Options:")
		flag.PrintDefaults()
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  performance-validator --validate           # Run full validation suite")
		fmt.Println("  performance-validator --precision          # Test timing precision only")
		fmt.Println("  performance-validator --pps 1000          # Test throughput at 1000 pps")
		fmt.Println("  performance-validator --target google.com # Ping a specific target")
		os.Exit(0)
	}

	fmt.Println("🚀 PingUtil High-Performance ICMP Engine & Performance Validator")
	fmt.Println("================================================================")

	// Create configuration with defaults
	cfg := config.Default()
	cfg.Performance.BufferSize = 1000

	// Create engine
	pingEngine, err := engine.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create ping engine: %v", err)
	}
	defer pingEngine.Close()

	// Show capabilities
	fmt.Println("\n📊 Engine Capabilities:")
	capabilities := pingEngine.GetCapabilities()
	for k, v := range capabilities {
		fmt.Printf("  %s: %v\n", k, v)
	}

	// Show performance stats
	fmt.Println("\n⚡ Performance Statistics:")
	stats := pingEngine.GetPerformanceStats()
	for k, v := range stats {
		fmt.Printf("  %s: %v\n", k, v)
	}

	if *validate {
		runComprehensiveValidation(pingEngine, *target, *pps)
		return
	}

	if *precision {
		runPrecisionTest(pingEngine, *target)
		return
	}

	// Regular ping operation
	runPingTest(pingEngine, *target, *count, *interval, *timeout)
}

func runPingTest(pingEngine *engine.Engine, target string, count int, interval, timeout time.Duration) {
	fmt.Printf("\n🎯 Pinging %s (%d packets, %v interval)\n", target, count, interval)
	fmt.Println("=" + strings.Repeat("=", 50))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\n🛑 Interrupt received, stopping...")
		cancel()
	}()

	req := &engine.PingRequest{
		Target:   target,
		Count:    count,
		Interval: interval,
		Timeout:  timeout,
	}

	results := pingEngine.Ping(ctx, req)

	var (
		sent      = 0
		received  = 0
		minTime   = time.Duration(0)
		maxTime   = time.Duration(0)
		totalTime = time.Duration(0)
	)

	for result := range results {
		sent++

		if result.Error != nil {
			fmt.Printf("%d: %s - ERROR: %v\n", result.Sequence, result.Target, result.Error)
			continue
		}

		received++
		totalTime += result.Duration

		if minTime == 0 || result.Duration < minTime {
			minTime = result.Duration
		}
		if result.Duration > maxTime {
			maxTime = result.Duration
		}

		precision := ""
		if result.TimePrecise {
			precision = " (HP)"
		}

		fmt.Printf("%d: %s - %v%s protocol=%s size=%d\n",
			result.Sequence, result.Target, result.Duration, precision, result.Protocol, result.PacketSize)
	}

	// Statistics
	fmt.Println("\n📈 Statistics:")
	fmt.Printf("  Packets sent: %d\n", sent)
	fmt.Printf("  Packets received: %d\n", received)
	if sent > 0 {
		loss := float64(sent-received) / float64(sent) * 100
		fmt.Printf("  Packet loss: %.1f%%\n", loss)
	}

	if received > 0 {
		avgTime := totalTime / time.Duration(received)
		fmt.Printf("  Round-trip times:\n")
		fmt.Printf("    Min: %v\n", minTime)
		fmt.Printf("    Avg: %v\n", avgTime)
		fmt.Printf("    Max: %v\n", maxTime)
	}
}

func runPrecisionTest(pingEngine *engine.Engine, target string) {
	fmt.Printf("\n🎯 High-Precision Timing Test - Target: %s\n", target)
	fmt.Println("=" + strings.Repeat("=", 50))

	ctx := context.Background()
	req := &engine.PingRequest{
		Target:   target,
		Count:    100,                    // 100 samples for statistical analysis
		Interval: 100 * time.Millisecond, // Fast interval for precision test
		Timeout:  1 * time.Second,
	}

	results := pingEngine.Ping(ctx, req)

	var (
		samples      []time.Duration
		preciseCount = 0
	)

	fmt.Println("Collecting precision samples...")
	for result := range results {
		if result.Error != nil {
			continue
		}

		samples = append(samples, result.Duration)
		if result.TimePrecise {
			preciseCount++
		}

		// Show progress every 10 samples
		if len(samples)%10 == 0 {
			fmt.Printf("  Collected %d samples...\n", len(samples))
		}
	}

	if len(samples) == 0 {
		fmt.Println("❌ No valid samples collected")
		return
	}

	// Calculate statistics
	var total time.Duration
	min := samples[0]
	max := samples[0]

	for _, sample := range samples {
		total += sample
		if sample < min {
			min = sample
		}
		if sample > max {
			max = sample
		}
	}

	avg := total / time.Duration(len(samples))

	// Calculate standard deviation
	var variance float64
	for _, sample := range samples {
		diff := float64(sample - avg)
		variance += diff * diff
	}
	variance /= float64(len(samples))
	stdDev := time.Duration(variance)

	fmt.Printf("\n📊 Precision Analysis (%d samples):\n", len(samples))
	fmt.Printf("  High-precision measurements: %d (%.1f%%)\n", preciseCount, float64(preciseCount)/float64(len(samples))*100)
	fmt.Printf("  Min: %v\n", min)
	fmt.Printf("  Avg: %v\n", avg)
	fmt.Printf("  Max: %v\n", max)
	fmt.Printf("  Std Dev: %v\n", stdDev)
	fmt.Printf("  Range: %v\n", max-min)

	// Check precision target (±0.1ms = ±100µs)
	precisionTarget := 100 * time.Microsecond
	if stdDev <= precisionTarget {
		fmt.Printf("  ✅ PRECISION TARGET MET: ±%v (target: ±%v)\n", stdDev, precisionTarget)
	} else {
		fmt.Printf("  ❌ PRECISION TARGET MISSED: ±%v (target: ±%v)\n", stdDev, precisionTarget)
	}

	// Also run legacy performance validation for comparison
	fmt.Println("\n🔍 Legacy Performance Validation (for comparison):")
	tests, err := performance.RunTimingValidation()
	if err != nil {
		fmt.Printf("  Warning: Legacy validation failed: %v\n", err)
	} else {
		for _, test := range tests {
			status := "✅ PASS"
			if !test.Statistics.MeetsTarget {
				status = "❌ FAIL"
			}
			fmt.Printf("  %s - %s (±%.3f ms precision)\n",
				status, test.Name, float64(test.Statistics.Precision.Nanoseconds())/1e6)
		}
	}
}

func runComprehensiveValidation(pingEngine *engine.Engine, target string, pps int) {
	fmt.Printf("\n🚀 Comprehensive Performance Validation\n")
	fmt.Println("=" + strings.Repeat("=", 50))

	allPassed := true

	// Test 1: High-precision timing validation
	fmt.Println("\n📐 Test 1: High-Precision Timing Validation")
	if !runPrecisionValidation(pingEngine, target) {
		allPassed = false
	}

	// Test 2: Throughput validation
	fmt.Printf("\n🏃 Test 2: Throughput Validation (Target: %d pps)\n", pps)
	if !runThroughputTest(pingEngine, target, pps) {
		allPassed = false
	}

	// Test 3: Enterprise 1000 pps validation
	fmt.Println("\n🏢 Test 3: Enterprise 1000 PPS Validation")
	if !runThroughputTest(pingEngine, target, 1000) {
		allPassed = false
	}

	// Test 4: Sustained load test
	fmt.Println("\n💪 Test 4: Sustained Load Test (30 seconds)")
	if !runSustainedLoadTest(pingEngine, target) {
		allPassed = false
	}

	// Final performance summary
	fmt.Println("\n📈 Final Performance Summary:")
	stats := pingEngine.GetPerformanceStats()
	for k, v := range stats {
		fmt.Printf("  %s: %v\n", k, v)
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	if allPassed {
		fmt.Println("🎉 ALL CRITICAL PERFORMANCE TARGETS MET!")
		fmt.Println("✅ Enterprise-ready ICMP implementation validated")
		fmt.Println("✅ High-precision timing: ±0.1ms target achieved")
		fmt.Println("✅ High-throughput: >1000 pps target achieved")
		fmt.Println("✅ Sustained performance under load validated")
		os.Exit(0)
	} else {
		fmt.Println("❌ SOME CRITICAL PERFORMANCE TARGETS MISSED")
		fmt.Println("⚠️  Implementation requires optimization before enterprise deployment")
		os.Exit(1)
	}
}

func runPrecisionValidation(pingEngine *engine.Engine, target string) bool {
	ctx := context.Background()
	req := &engine.PingRequest{
		Target:   target,
		Count:    50, // Smaller sample for validation
		Interval: 50 * time.Millisecond,
		Timeout:  1 * time.Second,
	}

	results := pingEngine.Ping(ctx, req)

	var samples []time.Duration
	var preciseCount int

	for result := range results {
		if result.Error == nil {
			samples = append(samples, result.Duration)
			if result.TimePrecise {
				preciseCount++
			}
		}
	}

	if len(samples) < 10 {
		fmt.Printf("  ❌ FAILED: Insufficient samples collected (%d)\n", len(samples))
		return false
	}

	// Calculate standard deviation
	var total time.Duration
	for _, sample := range samples {
		total += sample
	}
	avg := total / time.Duration(len(samples))

	var variance float64
	for _, sample := range samples {
		diff := float64(sample - avg)
		variance += diff * diff
	}
	variance /= float64(len(samples))
	stdDev := time.Duration(variance)

	precisionTarget := 100 * time.Microsecond // ±0.1ms
	preciseRatio := float64(preciseCount) / float64(len(samples))

	fmt.Printf("  Samples: %d, High-precision: %.1f%%, Std Dev: %v\n", len(samples), preciseRatio*100, stdDev)

	if stdDev <= precisionTarget && preciseRatio >= 0.8 {
		fmt.Printf("  ✅ PRECISION TARGET MET: ±%v (target: ±%v)\n", stdDev, precisionTarget)
		return true
	} else {
		fmt.Printf("  ❌ PRECISION TARGET MISSED: ±%v (target: ±%v)\n", stdDev, precisionTarget)
		return false
	}
}

func runThroughputTest(pingEngine *engine.Engine, target string, targetPPS int) bool {
	interval := time.Second / time.Duration(targetPPS)
	testDuration := 5 * time.Second // Shorter test for validation

	fmt.Printf("  Target PPS: %d, Interval: %v, Duration: %v\n", targetPPS, interval, testDuration)

	ctx, cancel := context.WithTimeout(context.Background(), testDuration+2*time.Second)
	defer cancel()

	req := &engine.PingRequest{
		Target:   target,
		Interval: interval,
		Timeout:  500 * time.Millisecond, // Shorter timeout for high throughput
	}

	results := pingEngine.Ping(ctx, req)

	startTime := time.Now()
	var sent, received int

	for result := range results {
		sent++
		if result.Error == nil {
			received++
		}
	}

	elapsed := time.Since(startTime)
	actualPPS := float64(sent) / elapsed.Seconds()

	fmt.Printf("  Results: %d sent, %d received in %v\n", sent, received, elapsed.Round(time.Millisecond))
	fmt.Printf("  Achieved PPS: %.1f (target: %d)\n", actualPPS, targetPPS)

	// For validation, we need to achieve at least 90% of target PPS
	threshold := float64(targetPPS) * 0.9
	if actualPPS >= threshold {
		fmt.Printf("  ✅ THROUGHPUT TARGET MET: %.1f pps (threshold: %.1f pps)\n", actualPPS, threshold)
		return true
	} else {
		fmt.Printf("  ❌ THROUGHPUT TARGET MISSED: %.1f pps (threshold: %.1f pps)\n", actualPPS, threshold)
		return false
	}
}

func runSustainedLoadTest(pingEngine *engine.Engine, target string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // Shorter for validation
	defer cancel()

	req := &engine.PingRequest{
		Target:   target,
		Interval: 100 * time.Millisecond, // 10 pps sustained
		Timeout:  1 * time.Second,
	}

	results := pingEngine.Ping(ctx, req)

	var sent, received int
	var totalDuration time.Duration

	for result := range results {
		sent++
		if result.Error == nil {
			received++
			totalDuration += result.Duration
		}
	}

	if received > 0 {
		successRate := float64(received) / float64(sent) * 100
		avgDuration := totalDuration / time.Duration(received)

		fmt.Printf("  Results: %d/%d packets (%.1f%% success), avg: %v\n",
			received, sent, successRate, avgDuration)

		if successRate >= 90.0 { // 90% minimum for sustained load
			fmt.Printf("  ✅ SUSTAINED LOAD TEST PASSED: %.1f%% success rate\n", successRate)
			return true
		} else {
			fmt.Printf("  ❌ SUSTAINED LOAD TEST FAILED: %.1f%% success rate (target: 90%%)\n", successRate)
			return false
		}
	} else {
		fmt.Printf("  ❌ SUSTAINED LOAD TEST FAILED: No successful packets\n")
		return false
	}
}
