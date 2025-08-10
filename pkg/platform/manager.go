package platform

import (
	"fmt"
	"net"
	"runtime"
	"time"
)

// Platform represents the target platform
type Platform int

const (
	PlatformUnknown Platform = iota
	PlatformLinux
	PlatformMacOS
	PlatformWindows
)

// CapabilityLevel defines the level of platform capabilities
type CapabilityLevel int

const (
	CapabilityNone CapabilityLevel = iota
	CapabilityBasic
	CapabilityFull
	CapabilityPrivileged
)

// PlatformCapabilities describes what the platform can do
type PlatformCapabilities struct {
	Platform             Platform           `json:"platform"`
	SupportsRawSockets   bool               `json:"supports_raw_sockets"`
	RequiresPrivileges   bool               `json:"requires_privileges"`
	SupportsUnprivileged bool               `json:"supports_unprivileged"`
	TimerResolution      time.Duration      `json:"timer_resolution"`
	MaxPacketSize        int                `json:"max_packet_size"`
	CapabilityLevel      CapabilityLevel    `json:"capability_level"`
	FallbackModes        []FallbackMode     `json:"fallback_modes"`
	SecurityConstraints  []string           `json:"security_constraints"`
	PerformanceProfile   PerformanceProfile `json:"performance_profile"`
}

// FallbackMode represents an alternative operation mode
type FallbackMode int

const (
	FallbackNone FallbackMode = iota
	FallbackUDP
	FallbackTCP
	FallbackHTTP
	FallbackDNS
)

// PerformanceProfile contains platform-specific performance characteristics
type PerformanceProfile struct {
	ExpectedLatency    time.Duration `json:"expected_latency"`
	TimerOverhead      time.Duration `json:"timer_overhead"`
	SocketCreateTime   time.Duration `json:"socket_create_time"`
	MaxConcurrentConns int           `json:"max_concurrent_conns"`
	MemoryOverhead     int64         `json:"memory_overhead"`
}

// PlatformInterface defines the platform abstraction interface
type PlatformInterface interface {
	// Capability detection
	GetCapabilities() *PlatformCapabilities
	DetectCapabilities() error

	// Socket operations
	CreateRawSocket() (PlatformSocket, error)
	CreateUnprivilegedSocket() (PlatformSocket, error)

	// Privilege management
	CheckPrivileges() (bool, error)
	RequestPrivileges() error
	DropPrivileges() error

	// Timer operations
	CreateHighPrecisionTimer() PlatformTimer

	// System integration
	GetSystemInfo() map[string]interface{}
	OptimizeForPerformance() error
	RestoreDefaults() error
}

// PlatformSocket represents a platform-specific socket
type PlatformSocket interface {
	Send(data []byte, addr net.Addr) error
	Receive(buffer []byte, timeout time.Duration) (int, net.Addr, error)
	SetTimeout(timeout time.Duration) error
	Close() error
	GetFD() int
}

// PlatformTimer represents a platform-specific high-precision timer
type PlatformTimer interface {
	Start()
	Elapsed() time.Duration
	Reset()
	GetResolution() time.Duration
}

// PlatformManager manages cross-platform operations
type PlatformManager struct {
	platform     Platform
	capabilities *PlatformCapabilities
	impl         PlatformInterface
	fallbackMode FallbackMode
	optimized    bool
}

// NewPlatformManager creates a new platform manager
func NewPlatformManager() (*PlatformManager, error) {
	platform := detectPlatform()

	var impl PlatformInterface
	var err error

	switch platform {
	case PlatformLinux:
		impl, err = NewLinuxPlatform()
	case PlatformMacOS:
		impl, err = NewMacOSPlatform()
	case PlatformWindows:
		impl, err = NewWindowsPlatform()
	default:
		return nil, fmt.Errorf("unsupported platform: %v", platform)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create platform implementation: %w", err)
	}

	pm := &PlatformManager{
		platform: platform,
		impl:     impl,
	}

	// Detect capabilities during initialization
	if err := pm.detectAndSetCapabilities(); err != nil {
		return nil, fmt.Errorf("failed to detect capabilities: %w", err)
	}

	return pm, nil
}

// detectPlatform determines the current platform
func detectPlatform() Platform {
	switch runtime.GOOS {
	case "linux":
		return PlatformLinux
	case "darwin":
		return PlatformMacOS
	case "windows":
		return PlatformWindows
	default:
		return PlatformUnknown
	}
}

// detectAndSetCapabilities probes platform capabilities
func (pm *PlatformManager) detectAndSetCapabilities() error {
	if err := pm.impl.DetectCapabilities(); err != nil {
		return err
	}

	pm.capabilities = pm.impl.GetCapabilities()

	// Determine optimal fallback mode
	pm.determineFallbackMode()

	return nil
}

// determineFallbackMode selects the best fallback mode for the platform
func (pm *PlatformManager) determineFallbackMode() {
	if pm.capabilities.SupportsRawSockets && !pm.capabilities.RequiresPrivileges {
		pm.fallbackMode = FallbackNone
		return
	}

	// Check available fallback modes in order of preference
	for _, mode := range pm.capabilities.FallbackModes {
		switch mode {
		case FallbackUDP:
			// Test UDP socket creation
			if conn, err := net.Dial("udp", "127.0.0.1:0"); err == nil {
				conn.Close()
				pm.fallbackMode = FallbackUDP
				return
			}
		case FallbackTCP:
			// Test TCP socket creation
			if conn, err := net.Dial("tcp", "127.0.0.1:80"); err == nil {
				conn.Close()
				pm.fallbackMode = FallbackTCP
				return
			}
		case FallbackHTTP:
			pm.fallbackMode = FallbackHTTP
			return
		case FallbackDNS:
			pm.fallbackMode = FallbackDNS
			return
		}
	}

	// Default to UDP if nothing else works
	pm.fallbackMode = FallbackUDP
}

// CreateSocket creates the best available socket for the platform
func (pm *PlatformManager) CreateSocket() (PlatformSocket, error) {
	// Try raw socket first if supported
	if pm.capabilities.SupportsRawSockets {
		if socket, err := pm.impl.CreateRawSocket(); err == nil {
			return socket, nil
		}
	}

	// Fall back to unprivileged socket
	if pm.capabilities.SupportsUnprivileged {
		if socket, err := pm.impl.CreateUnprivilegedSocket(); err == nil {
			return socket, nil
		}
	}

	// Use fallback mode
	return pm.createFallbackSocket()
}

// createFallbackSocket creates a socket using the determined fallback mode
func (pm *PlatformManager) createFallbackSocket() (PlatformSocket, error) {
	switch pm.fallbackMode {
	case FallbackUDP:
		return NewUDPFallbackSocket()
	case FallbackTCP:
		return NewTCPFallbackSocket()
	case FallbackHTTP:
		return NewHTTPFallbackSocket()
	case FallbackDNS:
		return NewDNSFallbackSocket()
	default:
		return nil, fmt.Errorf("no fallback mode available")
	}
}

// CreateTimer creates a high-precision timer for the platform
func (pm *PlatformManager) CreateTimer() PlatformTimer {
	return pm.impl.CreateHighPrecisionTimer()
}

// OptimizeForPerformance applies platform-specific optimizations
func (pm *PlatformManager) OptimizeForPerformance() error {
	if pm.optimized {
		return nil
	}

	if err := pm.impl.OptimizeForPerformance(); err != nil {
		return fmt.Errorf("failed to optimize platform: %w", err)
	}

	pm.optimized = true
	return nil
}

// GetCapabilities returns current platform capabilities
func (pm *PlatformManager) GetCapabilities() *PlatformCapabilities {
	return pm.capabilities
}

// GetPlatformInfo returns comprehensive platform information
func (pm *PlatformManager) GetPlatformInfo() map[string]interface{} {
	info := map[string]interface{}{
		"platform":      pm.platform,
		"capabilities":  pm.capabilities,
		"fallback_mode": pm.fallbackMode,
		"optimized":     pm.optimized,
	}

	// Add system-specific information
	if sysInfo := pm.impl.GetSystemInfo(); sysInfo != nil {
		info["system"] = sysInfo
	}

	return info
}

// CheckAndRequestPrivileges handles privilege management
func (pm *PlatformManager) CheckAndRequestPrivileges() error {
	hasPrivileges, err := pm.impl.CheckPrivileges()
	if err != nil {
		return fmt.Errorf("failed to check privileges: %w", err)
	}

	if !hasPrivileges && pm.capabilities.RequiresPrivileges {
		return pm.impl.RequestPrivileges()
	}

	return nil
}

// TestConnectivity performs a platform-specific connectivity test
func (pm *PlatformManager) TestConnectivity(target string) error {
	socket, err := pm.CreateSocket()
	if err != nil {
		return fmt.Errorf("failed to create socket for connectivity test: %w", err)
	}
	defer socket.Close()

	// Resolve target address
	addr, err := net.ResolveIPAddr("ip", target)
	if err != nil {
		return fmt.Errorf("failed to resolve target %s: %w", target, err)
	}

	// Send a simple test packet
	testData := []byte("test")
	if err := socket.Send(testData, addr); err != nil {
		return fmt.Errorf("failed to send test packet: %w", err)
	}

	// Try to receive a response (with short timeout)
	buffer := make([]byte, 1500)
	_, _, err = socket.Receive(buffer, 1*time.Second)

	// We don't require a response for the connectivity test
	// Just that we can send without immediate errors
	return nil
}

// GetRecommendedSettings returns platform-specific recommended settings
func (pm *PlatformManager) GetRecommendedSettings() map[string]interface{} {
	settings := map[string]interface{}{
		"max_concurrent":   pm.capabilities.PerformanceProfile.MaxConcurrentConns,
		"default_timeout":  pm.capabilities.PerformanceProfile.ExpectedLatency * 10,
		"packet_size":      pm.capabilities.MaxPacketSize,
		"timer_resolution": pm.capabilities.TimerResolution,
		"use_raw_sockets":  pm.capabilities.SupportsRawSockets && !pm.capabilities.RequiresPrivileges,
	}

	// Platform-specific recommendations
	switch pm.platform {
	case PlatformLinux:
		settings["buffer_size"] = 65536
		settings["socket_priority"] = true
	case PlatformMacOS:
		settings["buffer_size"] = 32768
		settings["respect_sip"] = true
	case PlatformWindows:
		settings["buffer_size"] = 32768
		settings["handle_uac"] = true
	}

	return settings
}

// ValidateConfiguration checks if configuration is suitable for the platform
func (pm *PlatformManager) ValidateConfiguration(config map[string]interface{}) []string {
	var warnings []string

	// Check packet size
	if packetSize, ok := config["packet_size"].(int); ok {
		if packetSize > pm.capabilities.MaxPacketSize {
			warnings = append(warnings, fmt.Sprintf("packet size %d exceeds platform maximum %d",
				packetSize, pm.capabilities.MaxPacketSize))
		}
	}

	// Check concurrent connections
	if maxConcurrent, ok := config["max_concurrent"].(int); ok {
		if maxConcurrent > pm.capabilities.PerformanceProfile.MaxConcurrentConns {
			warnings = append(warnings, fmt.Sprintf("max concurrent %d exceeds platform recommended %d",
				maxConcurrent, pm.capabilities.PerformanceProfile.MaxConcurrentConns))
		}
	}

	// Check timer requirements
	if timerPrecision, ok := config["timer_precision"].(time.Duration); ok {
		if timerPrecision < pm.capabilities.TimerResolution {
			warnings = append(warnings, fmt.Sprintf("requested timer precision %v is better than platform resolution %v",
				timerPrecision, pm.capabilities.TimerResolution))
		}
	}

	return warnings
}

// Close cleans up platform resources
func (pm *PlatformManager) Close() error {
	if pm.optimized {
		if err := pm.impl.RestoreDefaults(); err != nil {
			return fmt.Errorf("failed to restore platform defaults: %w", err)
		}
	}

	return nil
}
