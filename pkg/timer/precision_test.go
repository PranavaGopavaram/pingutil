package timer

import (
	"testing"
	"time"
)

func TestHighPrecisionTimer(t *testing.T) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: true,
		EnableJitter:      true,
		EnableNTP:         false, // Disable for testing
		EnableHealth:      true,
		MaxSamples:        100,
		HealthThresholds: HealthThresholds{
			MaxDrift:         100 * time.Millisecond,
			MaxJitter:        50 * time.Millisecond,
			MaxNTPOffset:     10 * time.Millisecond,
			MaxAccuracyError: 1 * time.Millisecond,
			MinSyncInterval:  time.Hour,
		},
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		t.Fatalf("Failed to create high precision timer: %v", err)
	}
	defer timer.Close()

	// Test timer precision
	expectedPrecision := 100 * time.Microsecond
	if timer.GetPrecision() != expectedPrecision {
		t.Errorf("Expected precision %v, got %v", expectedPrecision, timer.GetPrecision())
	}

	// Test timing functionality
	timer.Start()
	time.Sleep(10 * time.Millisecond)
	elapsed := timer.Elapsed()

	if elapsed < 9*time.Millisecond || elapsed > 15*time.Millisecond {
		t.Errorf("Elapsed time %v is outside expected range [9ms, 15ms]", elapsed)
	}

	// Test statistics
	stats := timer.GetStats()
	if stats == nil {
		t.Error("Timer stats should not be nil")
	}

	if _, ok := stats["precision"]; !ok {
		t.Error("Stats should include precision")
	}

	if _, ok := stats["calibration"]; !ok {
		t.Error("Stats should include calibration data")
	}
}

func TestTimerCalibration(t *testing.T) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: true,
		EnableJitter:      false,
		EnableNTP:         false,
		EnableHealth:      false,
		MaxSamples:        50,
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		t.Fatalf("Failed to create timer: %v", err)
	}
	defer timer.Close()

	// Calibration should have been performed during initialization
	if timer.calibration == nil {
		t.Error("Calibration should be initialized")
	}

	if timer.calibration.SampleCount == 0 {
		t.Error("Calibration should have samples")
	}

	if timer.calibration.ProcessingDelay == 0 {
		t.Error("Processing delay should be measured")
	}

	if timer.calibration.CalibrationTime.IsZero() {
		t.Error("Calibration time should be set")
	}
}

func TestJitterMeasurement(t *testing.T) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: false,
		EnableJitter:      true,
		EnableNTP:         false,
		EnableHealth:      false,
		MaxSamples:        20,
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		t.Fatalf("Failed to create timer: %v", err)
	}
	defer timer.Close()

	// Generate some timing samples
	for i := 0; i < 15; i++ {
		timer.Start()
		time.Sleep(time.Duration(i+1) * time.Millisecond)
		timer.Elapsed()
	}

	if timer.jitterMeasurement == nil {
		t.Error("Jitter measurement should be initialized")
	}

	jm := timer.jitterMeasurement
	if jm.SampleCount != 15 {
		t.Errorf("Expected 15 samples, got %d", jm.SampleCount)
	}

	if jm.Min >= jm.Max {
		t.Error("Min should be less than max")
	}

	if jm.Mean == 0 {
		t.Error("Mean should be calculated")
	}

	if jm.StandardDeviation == 0 {
		t.Error("Standard deviation should be calculated")
	}
}

func TestNTPSync(t *testing.T) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: false,
		EnableJitter:      false,
		EnableNTP:         true,
		EnableHealth:      false,
		NTPServers:        []string{"time.example.com"},
		SyncInterval:      time.Minute,
		MaxSamples:        10,
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		t.Fatalf("Failed to create timer: %v", err)
	}
	defer timer.Close()

	if timer.ntpSync == nil {
		t.Error("NTP sync should be initialized")
	}

	if !timer.ntpSync.enabled {
		t.Error("NTP sync should be enabled")
	}

	if len(timer.ntpSync.servers) != 1 {
		t.Errorf("Expected 1 NTP server, got %d", len(timer.ntpSync.servers))
	}

	if timer.ntpSync.servers[0] != "time.example.com" {
		t.Errorf("Expected server 'time.example.com', got '%s'", timer.ntpSync.servers[0])
	}
}

func TestHealthMonitoring(t *testing.T) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: false,
		EnableJitter:      false,
		EnableNTP:         false,
		EnableHealth:      true,
		MaxSamples:        10,
		HealthThresholds: HealthThresholds{
			MaxDrift:         100 * time.Millisecond,
			MaxJitter:        50 * time.Millisecond,
			MaxNTPOffset:     10 * time.Millisecond,
			MaxAccuracyError: 1 * time.Millisecond,
			MinSyncInterval:  time.Hour,
		},
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		t.Fatalf("Failed to create timer: %v", err)
	}
	defer timer.Close()

	if timer.healthMonitor == nil {
		t.Error("Health monitor should be initialized")
	}

	if !timer.healthMonitor.enabled {
		t.Error("Health monitor should be enabled")
	}

	// Test alert callback
	alertReceived := false
	timer.SetAlertCallback(func(anomaly TimerAnomaly) {
		alertReceived = true
	})

	// Trigger an anomaly manually
	timer.reportAnomaly(TimerAnomaly{
		Timestamp:   time.Now(),
		Type:        AnomalyDrift,
		Severity:    SeverityWarning,
		Description: "Test anomaly",
	})

	anomalies := timer.GetAnomalies()
	if len(anomalies) != 1 {
		t.Errorf("Expected 1 anomaly, got %d", len(anomalies))
	}

	if anomalies[0].Type != AnomalyDrift {
		t.Errorf("Expected drift anomaly, got %v", anomalies[0].Type)
	}

	// Give time for callback to execute
	time.Sleep(10 * time.Millisecond)
	if !alertReceived {
		t.Error("Alert callback should have been triggered")
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  TimerConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: TimerConfig{
				Precision:  PrecisionHigh,
				MaxSamples: 100,
			},
			wantErr: false,
		},
		{
			name: "invalid max samples",
			config: TimerConfig{
				Precision:  PrecisionHigh,
				MaxSamples: 0,
			},
			wantErr: true,
		},
		{
			name: "invalid NTP config",
			config: TimerConfig{
				Precision:    PrecisionHigh,
				MaxSamples:   100,
				EnableNTP:    true,
				SyncInterval: 0,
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

func TestDefaultNTPServers(t *testing.T) {
	servers := getDefaultNTPServers()
	if len(servers) == 0 {
		t.Error("Should have default NTP servers")
	}

	expectedServers := map[string]bool{
		"time.nist.gov":   true,
		"pool.ntp.org":    true,
		"time.google.com": true,
		"time.apple.com":  true,
	}

	for _, server := range servers {
		if !expectedServers[server] {
			t.Errorf("Unexpected NTP server: %s", server)
		}
	}
}

func BenchmarkTimerStart(b *testing.B) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: false,
		EnableJitter:      false,
		EnableNTP:         false,
		EnableHealth:      false,
		MaxSamples:        10,
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		b.Fatalf("Failed to create timer: %v", err)
	}
	defer timer.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		timer.Start()
	}
}

func BenchmarkTimerElapsed(b *testing.B) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: false,
		EnableJitter:      false,
		EnableNTP:         false,
		EnableHealth:      false,
		MaxSamples:        10,
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		b.Fatalf("Failed to create timer: %v", err)
	}
	defer timer.Close()

	timer.Start()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		timer.Elapsed()
	}
}

func BenchmarkTimerWithCalibration(b *testing.B) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: true,
		EnableJitter:      false,
		EnableNTP:         false,
		EnableHealth:      false,
		MaxSamples:        10,
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		b.Fatalf("Failed to create timer: %v", err)
	}
	defer timer.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		timer.Start()
		timer.Elapsed()
	}
}

func BenchmarkTimerWithJitter(b *testing.B) {
	config := TimerConfig{
		Precision:         PrecisionHigh,
		EnableCalibration: false,
		EnableJitter:      true,
		EnableNTP:         false,
		EnableHealth:      false,
		MaxSamples:        100,
	}

	timer, err := NewHighPrecisionTimer(config)
	if err != nil {
		b.Fatalf("Failed to create timer: %v", err)
	}
	defer timer.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		timer.Start()
		timer.Elapsed()
	}
}
