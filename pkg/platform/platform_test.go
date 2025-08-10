package platform

import (
	"runtime"
	"testing"
	"time"
)

func TestPlatformManager(t *testing.T) {
	pm, err := NewPlatformManager()
	if err != nil {
		t.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	// Test platform detection
	expectedPlatform := detectPlatform()
	if pm.platform != expectedPlatform {
		t.Errorf("Expected platform %v, got %v", expectedPlatform, pm.platform)
	}

	// Test capabilities
	capabilities := pm.GetCapabilities()
	if capabilities == nil {
		t.Error("Capabilities should not be nil")
	}

	if capabilities.Platform != expectedPlatform {
		t.Errorf("Capability platform %v doesn't match detected %v", capabilities.Platform, expectedPlatform)
	}

	// Test platform info
	info := pm.GetPlatformInfo()
	if info == nil {
		t.Error("Platform info should not be nil")
	}

	if info["platform"] != expectedPlatform {
		t.Error("Platform info should include detected platform")
	}
}

func TestPlatformDetection(t *testing.T) {
	tests := map[string]Platform{
		"linux":   PlatformLinux,
		"darwin":  PlatformMacOS,
		"windows": PlatformWindows,
	}

	currentOS := runtime.GOOS
	expectedPlatform, exists := tests[currentOS]
	if !exists {
		expectedPlatform = PlatformUnknown
	}

	detectedPlatform := detectPlatform()
	if detectedPlatform != expectedPlatform {
		t.Errorf("Expected platform %v for OS %s, got %v", expectedPlatform, currentOS, detectedPlatform)
	}
}

func TestCapabilityDetection(t *testing.T) {
	pm, err := NewPlatformManager()
	if err != nil {
		t.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	caps := pm.GetCapabilities()

	// Test that capabilities are properly initialized
	if caps.TimerResolution <= 0 {
		t.Error("Timer resolution should be positive")
	}

	if caps.MaxPacketSize <= 0 {
		t.Error("Max packet size should be positive")
	}

	if caps.PerformanceProfile.MaxConcurrentConns <= 0 {
		t.Error("Max concurrent connections should be positive")
	}

	// Test that fallback modes are available
	if len(caps.FallbackModes) == 0 {
		t.Error("Should have at least one fallback mode")
	}
}

func TestSocketCreation(t *testing.T) {
	pm, err := NewPlatformManager()
	if err != nil {
		t.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	// Test socket creation - should either succeed or fallback gracefully
	socket, err := pm.CreateSocket()
	if err != nil {
		t.Logf("Socket creation failed (expected on some platforms): %v", err)
		return
	}
	defer socket.Close()

	// Test basic socket operations
	fd := socket.GetFD()
	if fd < 0 {
		t.Log("File descriptor not available (expected for some fallback modes)")
	}
}

func TestTimerCreation(t *testing.T) {
	pm, err := NewPlatformManager()
	if err != nil {
		t.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	timer := pm.CreateTimer()
	if timer == nil {
		t.Error("Timer should not be nil")
	}

	// Test timer functionality
	timer.Start()
	time.Sleep(1 * time.Millisecond)
	elapsed := timer.Elapsed()

	if elapsed <= 0 {
		t.Error("Elapsed time should be positive")
	}

	if elapsed > 10*time.Millisecond {
		t.Errorf("Elapsed time %v seems too large for 1ms sleep", elapsed)
	}

	resolution := timer.GetResolution()
	if resolution <= 0 {
		t.Error("Timer resolution should be positive")
	}
}

func TestRecommendedSettings(t *testing.T) {
	pm, err := NewPlatformManager()
	if err != nil {
		t.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	settings := pm.GetRecommendedSettings()
	if settings == nil {
		t.Error("Recommended settings should not be nil")
	}

	// Check that essential settings are present
	requiredSettings := []string{
		"max_concurrent",
		"default_timeout",
		"packet_size",
		"timer_resolution",
	}

	for _, setting := range requiredSettings {
		if _, exists := settings[setting]; !exists {
			t.Errorf("Recommended settings should include %s", setting)
		}
	}
}

func TestConfigurationValidation(t *testing.T) {
	pm, err := NewPlatformManager()
	if err != nil {
		t.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	tests := []struct {
		name   string
		config map[string]interface{}
		expect int // expected number of warnings
	}{
		{
			name: "valid config",
			config: map[string]interface{}{
				"packet_size":     64,
				"max_concurrent":  100,
				"timer_precision": time.Millisecond,
			},
			expect: 0,
		},
		{
			name: "oversized packet",
			config: map[string]interface{}{
				"packet_size":     100000, // Way too large
				"max_concurrent":  100,
				"timer_precision": time.Millisecond,
			},
			expect: 1,
		},
		{
			name: "too many concurrent",
			config: map[string]interface{}{
				"packet_size":     64,
				"max_concurrent":  1000000, // Way too many
				"timer_precision": time.Millisecond,
			},
			expect: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warnings := pm.ValidateConfiguration(tt.config)
			if len(warnings) != tt.expect {
				t.Errorf("Expected %d warnings, got %d: %v", tt.expect, len(warnings), warnings)
			}
		})
	}
}

func TestConnectivityTest(t *testing.T) {
	pm, err := NewPlatformManager()
	if err != nil {
		t.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	// Test connectivity to localhost
	err = pm.TestConnectivity("127.0.0.1")
	if err != nil {
		t.Logf("Connectivity test failed (may be expected): %v", err)
		// This might fail depending on privileges and platform, so we just log it
	}
}

func TestPerformanceOptimization(t *testing.T) {
	pm, err := NewPlatformManager()
	if err != nil {
		t.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	// Test optimization
	err = pm.OptimizeForPerformance()
	if err != nil {
		t.Errorf("Performance optimization failed: %v", err)
	}

	// Should be marked as optimized
	info := pm.GetPlatformInfo()
	if optimized, ok := info["optimized"].(bool); !ok || !optimized {
		t.Error("Platform should be marked as optimized")
	}
}

func TestLinuxPlatform(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Skipping Linux-specific tests on non-Linux platform")
	}

	lp, err := NewLinuxPlatform()
	if err != nil {
		t.Fatalf("Failed to create Linux platform: %v", err)
	}

	caps := lp.GetCapabilities()
	if caps.Platform != PlatformLinux {
		t.Error("Linux platform should report correct platform type")
	}

	// Test capability detection
	err = lp.DetectCapabilities()
	if err != nil {
		t.Errorf("Linux capability detection failed: %v", err)
	}

	// Test timer creation
	timer := lp.CreateHighPrecisionTimer()
	if timer == nil {
		t.Error("Linux timer should not be nil")
	}
}

func TestMacOSPlatform(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Skipping macOS-specific tests on non-macOS platform")
	}

	mp, err := NewMacOSPlatform()
	if err != nil {
		t.Fatalf("Failed to create macOS platform: %v", err)
	}

	caps := mp.GetCapabilities()
	if caps.Platform != PlatformMacOS {
		t.Error("macOS platform should report correct platform type")
	}

	// Test capability detection
	err = mp.DetectCapabilities()
	if err != nil {
		t.Errorf("macOS capability detection failed: %v", err)
	}
}

func TestWindowsPlatform(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Skipping Windows-specific tests on non-Windows platform")
	}

	wp, err := NewWindowsPlatform()
	if err != nil {
		t.Fatalf("Failed to create Windows platform: %v", err)
	}

	caps := wp.GetCapabilities()
	if caps.Platform != PlatformWindows {
		t.Error("Windows platform should report correct platform type")
	}

	// Test capability detection
	err = wp.DetectCapabilities()
	if err != nil {
		t.Errorf("Windows capability detection failed: %v", err)
	}
}

func BenchmarkPlatformDetection(b *testing.B) {
	for i := 0; i < b.N; i++ {
		detectPlatform()
	}
}

func BenchmarkTimerOperations(b *testing.B) {
	pm, err := NewPlatformManager()
	if err != nil {
		b.Fatalf("Failed to create platform manager: %v", err)
	}
	defer pm.Close()

	timer := pm.CreateTimer()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		timer.Start()
		timer.Elapsed()
	}
}
