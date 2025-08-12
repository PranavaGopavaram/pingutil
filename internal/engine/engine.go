package engine

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pingutil/pingutil/pkg/config"
	"github.com/pingutil/pingutil/pkg/icmp"
	"github.com/pingutil/pingutil/pkg/timer"
)

// PingRequest represents a ping request
type PingRequest struct {
	Target   string
	Interval time.Duration
	Timeout  time.Duration
	Count    int
}

// PingResult represents a single ping result
type PingResult struct {
	Target      string
	Sequence    int
	Duration    time.Duration
	Error       error
	Success     bool
	PacketSize  int
	TTL         int
	Protocol    string
	TimePrecise bool // Whether timing was done with high-precision timer
}

// Engine represents the high-performance ICMP ping engine
type Engine struct {
	config     *config.Config
	timer      *timer.HighPrecisionTimer
	conn       net.PacketConn
	connMutex  sync.RWMutex
	packetID   uint32
	privileged bool
	platform   *icmp.PlatformInfo
}

// New creates a new high-performance ping engine
func New(cfg *config.Config) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Initialize high-precision timer
	timerConfig := timer.TimerConfig{
		Precision:         timer.PrecisionHigh, // ±0.1ms target
		EnableCalibration: true,
		EnableJitter:      true,
		EnableNTP:         true,
		EnableHealth:      true,
		SyncInterval:      5 * time.Minute,
		MaxSamples:        1000,
		HealthThresholds: timer.HealthThresholds{
			MaxDrift:         25 * time.Microsecond,
			MaxJitter:        10 * time.Microsecond,
			MaxNTPOffset:     10 * time.Millisecond,
			MaxAccuracyError: 100 * time.Microsecond,
			MinSyncInterval:  1 * time.Minute,
		},
	}

	hpTimer, err := timer.NewHighPrecisionTimer(timerConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create high-precision timer: %w", err)
	}

	// Get platform capabilities
	platform := icmp.GetPlatformInfo()

	engine := &Engine{
		config:   cfg,
		timer:    hpTimer,
		platform: platform,
	}

	// Try to initialize ICMP connection
	if err := engine.initConnection(); err != nil {
		return nil, fmt.Errorf("failed to initialize ICMP connection: %w", err)
	}

	return engine, nil
}

// initConnection initializes the ICMP connection with fallback support
func (e *Engine) initConnection() error {
	e.connMutex.Lock()
	defer e.connMutex.Unlock()

	// Try privileged raw socket first
	if conn, err := net.ListenPacket("ip4:icmp", "0.0.0.0"); err == nil {
		e.conn = conn
		e.privileged = true
		return nil
	}

	// Try unprivileged ICMP socket (Linux ping socket)
	if conn, err := net.ListenPacket("ip4:icmp", "0.0.0.0"); err == nil {
		e.conn = conn
		e.privileged = false
		return nil
	}

	// Fallback to UDP (simulated ping)
	if conn, err := net.ListenPacket("udp4", ":0"); err == nil {
		e.conn = conn
		e.privileged = false
		fmt.Fprintf(os.Stderr, "Warning: Using UDP fallback mode (no raw socket privileges)\n")
		return nil
	}

	return fmt.Errorf("failed to create any suitable network connection")
}

// Close closes the engine and releases resources
func (e *Engine) Close() error {
	e.connMutex.Lock()
	defer e.connMutex.Unlock()

	var err error
	if e.conn != nil {
		err = e.conn.Close()
		e.conn = nil
	}

	if e.timer != nil {
		e.timer.Close()
	}

	return err
}

// Ping executes a high-performance ICMP ping operation
func (e *Engine) Ping(ctx context.Context, req *PingRequest) <-chan *PingResult {
	results := make(chan *PingResult, e.config.Performance.BufferSize)

	go func() {
		defer close(results)

		// Resolve target
		addr, err := net.ResolveIPAddr("ip4", req.Target)
		if err != nil {
			results <- &PingResult{
				Target:   req.Target,
				Error:    fmt.Errorf("failed to resolve %s: %w", req.Target, err),
				Protocol: "resolution_failed",
			}
			return
		}

		// Generate unique packet ID
		packetID := uint16(atomic.AddUint32(&e.packetID, 1))
		seq := 0

		ticker := time.NewTicker(req.Interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				seq++

				result := e.sendICMPPing(addr, packetID, uint16(seq), req.Timeout)
				result.Target = req.Target
				result.Sequence = seq

				select {
				case results <- result:
				case <-ctx.Done():
					return
				}

				// Check count limit
				if req.Count > 0 && seq >= req.Count {
					return
				}
			}
		}
	}()

	return results
}

// sendICMPPing sends a single ICMP ping and measures the response time
func (e *Engine) sendICMPPing(addr *net.IPAddr, id, sequence uint16, timeout time.Duration) *PingResult {
	e.connMutex.RLock()
	conn := e.conn
	privileged := e.privileged
	e.connMutex.RUnlock()

	if conn == nil {
		return &PingResult{
			Error:    fmt.Errorf("no connection available"),
			Protocol: "no_connection",
		}
	}

	// If not privileged (UDP fallback mode), use system ping
	if !privileged {
		return e.sendSystemPing(addr.IP.String(), timeout)
	}

	// Create ICMP packet
	data := []byte("PingUtil High-Performance ICMP") // 30 bytes payload
	packet := icmp.NewICMPPacket(id, sequence, data)

	packetBytes, err := packet.Marshal()
	if err != nil {
		return &PingResult{
			Error:    fmt.Errorf("failed to marshal ICMP packet: %w", err),
			Protocol: "icmp_marshal_failed",
		}
	}

	// Start high-precision timing
	e.timer.Start()

	// Send packet
	_, err = conn.WriteTo(packetBytes, addr)
	if err != nil {
		return &PingResult{
			Error:       fmt.Errorf("failed to send ICMP packet: %w", err),
			Protocol:    "icmp_send_failed",
			TimePrecise: true,
		}
	}

	// Set read timeout
	deadline := time.Now().Add(timeout)
	if err := conn.SetReadDeadline(deadline); err != nil {
		return &PingResult{
			Error:       fmt.Errorf("failed to set read deadline: %w", err),
			Protocol:    "icmp_timeout_failed",
			TimePrecise: true,
		}
	}

	// Read response
	buffer := make([]byte, 1500)
	_, _, err = conn.ReadFrom(buffer)
	duration := e.timer.Elapsed()

	if err != nil {
		return &PingResult{
			Duration:    duration,
			Error:       fmt.Errorf("failed to read ICMP response: %w", err),
			Protocol:    "icmp_read_failed",
			TimePrecise: true,
		}
	}

	return &PingResult{
		Duration:    duration,
		Success:     true,
		PacketSize:  len(data) + 8, // ICMP header is 8 bytes
		Protocol:    "icmp",
		TimePrecise: true,
	}
}

// sendSystemPing uses the system ping command as fallback
func (e *Engine) sendSystemPing(target string, timeout time.Duration) *PingResult {
	// Start timing
	start := time.Now()

	// Prepare ping command - works on both macOS and Linux
	timeoutSec := int(timeout.Seconds())
	if timeoutSec < 1 {
		timeoutSec = 1
	}

	var cmd *exec.Cmd
	if _, err := exec.LookPath("ping"); err != nil {
		return &PingResult{
			Error:    fmt.Errorf("system ping command not available"),
			Protocol: "system_ping_unavailable",
		}
	}

	// macOS/BSD ping syntax
	cmd = exec.Command("ping", "-c", "1", "-W", fmt.Sprintf("%d000", timeoutSec), target)

	output, err := cmd.Output()
	duration := time.Since(start)

	if err != nil {
		return &PingResult{
			Duration: duration,
			Error:    fmt.Errorf("system ping failed: %w", err),
			Protocol: "system_ping_failed",
		}
	}

	// Parse ping output to extract timing if possible
	outputStr := string(output)
	if strings.Contains(outputStr, "time=") {
		// Try to extract actual ping time from output
		re := regexp.MustCompile(`time=([0-9.]+)\s*ms`)
		matches := re.FindStringSubmatch(outputStr)
		if len(matches) > 1 {
			if pingTimeMs, err := strconv.ParseFloat(matches[1], 64); err == nil {
				duration = time.Duration(pingTimeMs * float64(time.Millisecond))
			}
		}
	}

	return &PingResult{
		Duration:   duration,
		Success:    true,
		PacketSize: 32, // Standard ping packet size
		Protocol:   "system_ping",
	}
}

// GetCapabilities returns the engine's current capabilities
func (e *Engine) GetCapabilities() map[string]interface{} {
	return map[string]interface{}{
		"icmp_support":         e.privileged,
		"raw_socket_support":   e.platform.RawSocketSupport,
		"unprivileged_support": e.platform.UnprivilegedSupport,
		"timer_precision":      e.timer.GetPrecision(),
		"requires_privileges":  e.platform.RequiresPrivileges,
		"platform_resolution":  e.platform.TimerResolution,
	}
}

// GetPerformanceStats returns current performance statistics
func (e *Engine) GetPerformanceStats() map[string]interface{} {
	if e.timer == nil {
		return map[string]interface{}{
			"timer_available": false,
		}
	}

	stats := e.timer.GetStats()

	// Extract timer statistics from the nested structure
	result := map[string]interface{}{
		"timer_available": true,
		"timer_precision": stats["precision"],
		"timer_enabled":   stats["enabled"],
	}

	// Add overhead if available
	if overhead, ok := stats["overhead_ns"]; ok {
		result["timer_overhead_ns"] = overhead
	}

	// Add calibration info if available
	if calibration, ok := stats["calibration"]; ok {
		result["calibration"] = calibration
	}

	// Add jitter measurements if available
	if jitter, ok := stats["jitter"]; ok {
		result["jitter"] = jitter
	}

	// Add NTP sync info if available
	if ntp, ok := stats["ntp"]; ok {
		result["ntp_health"] = ntp
	}

	// Add health monitoring if available
	if health, ok := stats["health"]; ok {
		result["health"] = health
	}

	return result
}
