package performance

import (
	"context"
	"fmt"
	"math"
	"net"
	"sort"
	"testing"
	"time"

	"github.com/pingutil/pingutil/pkg/icmp"
)

// TimingTest represents a timing precision test
type TimingTest struct {
	Name       string
	Target     string
	Iterations int
	Results    []time.Duration
	Statistics *TimingStatistics
}

// TimingStatistics contains statistical analysis of timing tests
type TimingStatistics struct {
	Mean        time.Duration
	Median      time.Duration
	StdDev      time.Duration
	Min         time.Duration
	Max         time.Duration
	P95         time.Duration
	P99         time.Duration
	Precision   time.Duration
	MeetsTarget bool
}

// RunTimingValidation runs comprehensive timing validation tests
func RunTimingValidation() ([]*TimingTest, error) {
	tests := []*TimingTest{
		{
			Name:       "Timer Precision Test",
			Target:     "127.0.0.1",
			Iterations: 1000,
		},
		{
			Name:       "Network Timing Test",
			Target:     "8.8.8.8",
			Iterations: 100,
		},
		{
			Name:       "Cross-Platform Timer Test",
			Target:     "localhost",
			Iterations: 500,
		},
	}

	for _, test := range tests {
		if err := runSingleTimingTest(test); err != nil {
			return nil, fmt.Errorf("test %s failed: %w", test.Name, err)
		}
	}

	return tests, nil
}

// runSingleTimingTest executes a single timing test
func runSingleTimingTest(test *TimingTest) error {
	fmt.Printf("Running %s with %d iterations...\n", test.Name, test.Iterations)

	test.Results = make([]time.Duration, 0, test.Iterations)
	timer := icmp.NewTimer()

	// Resolve target once
	addr, err := net.ResolveIPAddr("ip", test.Target)
	if err != nil {
		return fmt.Errorf("failed to resolve %s: %w", test.Target, err)
	}

	for i := 0; i < test.Iterations; i++ {
		// Start timing
		timer.Start()

		// Simulate ping operation with actual network call
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		// Use TCP connection for timing validation (ICMP requires privileges)
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(addr.IP.String(), "80"), 1*time.Second)
		if err != nil {
			// For local tests, just measure timer overhead
			time.Sleep(1 * time.Millisecond)
		} else {
			conn.Close()
		}

		// Measure elapsed time
		elapsed := timer.Elapsed()
		test.Results = append(test.Results, elapsed)

		// Check context
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		// Small delay between iterations
		time.Sleep(10 * time.Millisecond)
	}

	// Calculate statistics
	test.Statistics = calculateStatistics(test.Results)

	// Print results
	printTestResults(test)

	return nil
}

// calculateStatistics computes statistical metrics for timing results
func calculateStatistics(results []time.Duration) *TimingStatistics {
	if len(results) == 0 {
		return nil
	}

	// Sort results for percentile calculations
	sorted := make([]time.Duration, len(results))
	copy(sorted, results)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})

	stats := &TimingStatistics{
		Min: sorted[0],
		Max: sorted[len(sorted)-1],
	}

	// Calculate mean
	var sum time.Duration
	for _, d := range results {
		sum += d
	}
	stats.Mean = sum / time.Duration(len(results))

	// Calculate median
	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		stats.Median = (sorted[mid-1] + sorted[mid]) / 2
	} else {
		stats.Median = sorted[mid]
	}

	// Calculate standard deviation
	var variance float64
	meanNanos := float64(stats.Mean.Nanoseconds())
	for _, d := range results {
		diff := float64(d.Nanoseconds()) - meanNanos
		variance += diff * diff
	}
	variance /= float64(len(results))
	stats.StdDev = time.Duration(math.Sqrt(variance))

	// Calculate percentiles
	p95Index := int(0.95 * float64(len(sorted)))
	p99Index := int(0.99 * float64(len(sorted)))

	if p95Index >= len(sorted) {
		p95Index = len(sorted) - 1
	}
	if p99Index >= len(sorted) {
		p99Index = len(sorted) - 1
	}

	stats.P95 = sorted[p95Index]
	stats.P99 = sorted[p99Index]

	// Estimate precision (2 * standard deviation)
	stats.Precision = 2 * stats.StdDev

	// Check if meets target (±0.1ms = ±100µs)
	targetPrecision := 100 * time.Microsecond
	stats.MeetsTarget = stats.Precision <= targetPrecision

	return stats
}

// printTestResults displays test results
func printTestResults(test *TimingTest) {
	s := test.Statistics
	fmt.Printf("\n=== %s Results ===\n", test.Name)
	fmt.Printf("Iterations: %d\n", test.Iterations)
	fmt.Printf("Mean:       %.3f ms\n", float64(s.Mean.Nanoseconds())/1e6)
	fmt.Printf("Median:     %.3f ms\n", float64(s.Median.Nanoseconds())/1e6)
	fmt.Printf("Std Dev:    %.3f ms\n", float64(s.StdDev.Nanoseconds())/1e6)
	fmt.Printf("Min:        %.3f ms\n", float64(s.Min.Nanoseconds())/1e6)
	fmt.Printf("Max:        %.3f ms\n", float64(s.Max.Nanoseconds())/1e6)
	fmt.Printf("95th perc:  %.3f ms\n", float64(s.P95.Nanoseconds())/1e6)
	fmt.Printf("99th perc:  %.3f ms\n", float64(s.P99.Nanoseconds())/1e6)
	fmt.Printf("Precision:  ±%.3f ms\n", float64(s.Precision.Nanoseconds())/1e6)

	if s.MeetsTarget {
		fmt.Printf("✅ PASSED: Meets ±0.1ms precision target\n")
	} else {
		fmt.Printf("❌ FAILED: Does not meet ±0.1ms precision target\n")
	}
	fmt.Println()
}

// BenchmarkTimerPrecision benchmarks timer precision
func BenchmarkTimerPrecision(b *testing.B) {
	timer := icmp.NewTimer()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		timer.Start()
		_ = timer.Elapsed()
	}
}

// BenchmarkICMPPacketMarshaling benchmarks ICMP packet marshaling
func BenchmarkICMPPacketMarshaling(b *testing.B) {
	packet := icmp.NewICMPPacket(1234, 1, []byte("Hello, World!"))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := packet.Marshal()
		if err != nil {
			b.Fatal(err)
		}
	}
}

// TestPlatformCapabilities tests platform-specific capabilities
func TestPlatformCapabilities(t *testing.T) {
	info := icmp.GetPlatformInfo()

	t.Logf("Platform capabilities:")
	t.Logf("  Raw socket support: %v", info.RawSocketSupport)
	t.Logf("  Requires privileges: %v", info.RequiresPrivileges)
	t.Logf("  Unprivileged support: %v", info.UnprivilegedSupport)
	t.Logf("  Timer resolution: %v", info.TimerResolution)

	// At least one method should be available
	if !info.RawSocketSupport && !info.UnprivilegedSupport {
		t.Error("No ping method available on this platform")
	}
}
