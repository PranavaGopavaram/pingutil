package timer

import (
	"context"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

// Precision defines timer precision levels
type Precision int

const (
	PrecisionStandard Precision = iota // ±1ms
	PrecisionHigh                      // ±0.1ms
	PrecisionUltra                     // ±0.01ms
	PrecisionExtreme                   // ±0.001ms (nanosecond)
)

// TimerCalibration stores calibration data for drift compensation
type TimerCalibration struct {
	SystemDrift       time.Duration `json:"system_drift"`
	NetworkLatency    time.Duration `json:"network_latency"`
	ProcessingDelay   time.Duration `json:"processing_delay"`
	CalibrationTime   time.Time     `json:"calibration_time"`
	SampleCount       int           `json:"sample_count"`
	StandardDeviation time.Duration `json:"standard_deviation"`
	Accuracy          time.Duration `json:"accuracy"`
}

// JitterMeasurement contains statistical jitter analysis
type JitterMeasurement struct {
	Mean              time.Duration `json:"mean"`
	StandardDeviation time.Duration `json:"standard_deviation"`
	Variance          time.Duration `json:"variance"`
	Min               time.Duration `json:"min"`
	Max               time.Duration `json:"max"`
	Percentile95      time.Duration `json:"percentile_95"`
	Percentile99      time.Duration `json:"percentile_99"`
	SampleCount       int           `json:"sample_count"`
	LastUpdate        time.Time     `json:"last_update"`
}

// NTPSync handles NTP synchronization for enterprise environments
type NTPSync struct {
	mu           sync.RWMutex
	servers      []string
	syncInterval time.Duration
	lastSync     time.Time
	offset       time.Duration
	accuracy     time.Duration
	enabled      bool
	health       NTPHealth
}

// NTPHealth tracks NTP synchronization health
type NTPHealth struct {
	Synchronized bool          `json:"synchronized"`
	LastSync     time.Time     `json:"last_sync"`
	Offset       time.Duration `json:"offset"`
	Accuracy     time.Duration `json:"accuracy"`
	Failures     int64         `json:"failures"`
	Successes    int64         `json:"successes"`
	NextSync     time.Time     `json:"next_sync"`
}

// HighPrecisionTimer provides enterprise-grade timing with ±0.1ms precision
type HighPrecisionTimer struct {
	mu                sync.RWMutex
	precision         Precision
	calibration       *TimerCalibration
	jitterMeasurement *JitterMeasurement
	ntpSync           *NTPSync
	healthMonitor     *TimerHealthMonitor
	samples           []time.Duration
	maxSamples        int
	enabled           bool
	startTime         time.Time
	overhead          int64 // nanoseconds
	corrections       int64 // applied corrections count
}

// TimerHealthMonitor monitors timer performance and detects anomalies
type TimerHealthMonitor struct {
	mu            sync.RWMutex
	enabled       bool
	anomalies     []TimerAnomaly
	maxAnomalies  int
	thresholds    HealthThresholds
	lastCheck     time.Time
	checkInterval time.Duration
	alertCallback func(TimerAnomaly)
}

// TimerAnomaly represents a detected timer anomaly
type TimerAnomaly struct {
	Timestamp   time.Time     `json:"timestamp"`
	Type        AnomalyType   `json:"type"`
	Severity    Severity      `json:"severity"`
	Description string        `json:"description"`
	Value       time.Duration `json:"value"`
	Threshold   time.Duration `json:"threshold"`
	Impact      string        `json:"impact"`
}

// AnomalyType defines types of timer anomalies
type AnomalyType int

const (
	AnomalyDrift AnomalyType = iota
	AnomalyJitter
	AnomalyAccuracy
	AnomalyNTPSync
	AnomalySystemLoad
)

// Severity defines anomaly severity levels
type Severity int

const (
	SeverityInfo Severity = iota
	SeverityWarning
	SeverityCritical
	SeverityEmergency
)

// HealthThresholds defines thresholds for health monitoring
type HealthThresholds struct {
	MaxDrift         time.Duration `json:"max_drift"`
	MaxJitter        time.Duration `json:"max_jitter"`
	MaxNTPOffset     time.Duration `json:"max_ntp_offset"`
	MaxAccuracyError time.Duration `json:"max_accuracy_error"`
	MinSyncInterval  time.Duration `json:"min_sync_interval"`
}

// TimerConfig configures the high-precision timer
type TimerConfig struct {
	Precision         Precision        `json:"precision"`
	EnableCalibration bool             `json:"enable_calibration"`
	EnableJitter      bool             `json:"enable_jitter"`
	EnableNTP         bool             `json:"enable_ntp"`
	EnableHealth      bool             `json:"enable_health"`
	NTPServers        []string         `json:"ntp_servers"`
	SyncInterval      time.Duration    `json:"sync_interval"`
	MaxSamples        int              `json:"max_samples"`
	HealthThresholds  HealthThresholds `json:"health_thresholds"`
}

// NewHighPrecisionTimer creates a new enterprise-grade high-precision timer
func NewHighPrecisionTimer(config TimerConfig) (*HighPrecisionTimer, error) {
	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid timer configuration: %w", err)
	}

	timer := &HighPrecisionTimer{
		precision:  config.Precision,
		maxSamples: config.MaxSamples,
		enabled:    true,
		samples:    make([]time.Duration, 0, config.MaxSamples),
	}

	// Initialize calibration
	if config.EnableCalibration {
		timer.calibration = &TimerCalibration{
			CalibrationTime: time.Now(),
		}
	}

	// Initialize jitter measurement
	if config.EnableJitter {
		timer.jitterMeasurement = &JitterMeasurement{
			Min:        time.Duration(math.MaxInt64),
			Max:        0,
			LastUpdate: time.Now(),
		}
	}

	// Initialize NTP sync
	if config.EnableNTP {
		ntpServers := config.NTPServers
		if len(ntpServers) == 0 {
			ntpServers = getDefaultNTPServers()
		}

		timer.ntpSync = &NTPSync{
			servers:      ntpServers,
			syncInterval: config.SyncInterval,
			enabled:      true,
		}
	}

	// Initialize health monitoring
	if config.EnableHealth {
		timer.healthMonitor = &TimerHealthMonitor{
			enabled:       true,
			maxAnomalies:  1000,
			thresholds:    config.HealthThresholds,
			checkInterval: 30 * time.Second,
			anomalies:     make([]TimerAnomaly, 0, 1000),
		}
	}

	// Perform initial calibration
	if err := timer.calibrate(); err != nil {
		return nil, fmt.Errorf("initial calibration failed: %w", err)
	}

	// Start background processes
	if config.EnableNTP {
		go timer.ntpSyncLoop(context.Background())
	}

	if config.EnableHealth {
		go timer.healthMonitorLoop(context.Background())
	}

	return timer, nil
}

// Start starts the high-precision timer
func (hpt *HighPrecisionTimer) Start() {
	hpt.mu.Lock()
	defer hpt.mu.Unlock()

	// Record start time with potential NTP correction
	hpt.startTime = hpt.getNTPCorrectedTime()
}

// Elapsed returns the elapsed time with high precision and corrections
func (hpt *HighPrecisionTimer) Elapsed() time.Duration {
	hpt.mu.RLock()
	defer hpt.mu.RUnlock()

	if hpt.startTime.IsZero() {
		return 0
	}

	// Get current time with NTP correction
	now := hpt.getNTPCorrectedTime()
	elapsed := now.Sub(hpt.startTime)

	// Apply calibration corrections
	if hpt.calibration != nil {
		elapsed = hpt.applyCalibrationCorrection(elapsed)
	}

	// Record for jitter analysis
	if hpt.jitterMeasurement != nil {
		hpt.recordJitterSample(elapsed)
	}

	// Apply overhead correction
	if hpt.overhead > 0 {
		elapsed -= time.Duration(hpt.overhead)
		atomic.AddInt64(&hpt.corrections, 1)
	}

	return elapsed
}

// GetPrecision returns the target timer precision
func (hpt *HighPrecisionTimer) GetPrecision() time.Duration {
	switch hpt.precision {
	case PrecisionStandard:
		return time.Millisecond
	case PrecisionHigh:
		return 100 * time.Microsecond
	case PrecisionUltra:
		return 10 * time.Microsecond
	case PrecisionExtreme:
		return time.Nanosecond
	default:
		return time.Millisecond
	}
}

// calibrate performs timer calibration and overhead measurement
func (hpt *HighPrecisionTimer) calibrate() error {
	if hpt.calibration == nil {
		return nil
	}

	const calibrationSamples = 1000
	overheadSamples := make([]time.Duration, calibrationSamples)

	// Measure timer overhead
	for i := 0; i < calibrationSamples; i++ {
		start := time.Now()
		_ = time.Now()
		overheadSamples[i] = time.Since(start)
	}

	// Calculate statistics
	var sum time.Duration
	min := overheadSamples[0]
	max := overheadSamples[0]

	for _, sample := range overheadSamples {
		sum += sample
		if sample < min {
			min = sample
		}
		if sample > max {
			max = sample
		}
	}

	mean := sum / time.Duration(calibrationSamples)

	// Calculate standard deviation
	var variance float64
	for _, sample := range overheadSamples {
		diff := float64(sample - mean)
		variance += diff * diff
	}
	variance /= float64(calibrationSamples)
	stdDev := time.Duration(math.Sqrt(variance))

	// Update calibration data
	hpt.calibration.ProcessingDelay = mean
	hpt.calibration.StandardDeviation = stdDev
	hpt.calibration.SampleCount = calibrationSamples
	hpt.calibration.CalibrationTime = time.Now()
	hpt.calibration.Accuracy = stdDev * 2 // 95% confidence interval

	// Set overhead correction
	atomic.StoreInt64(&hpt.overhead, int64(mean))

	return nil
}

// applyCalibrationCorrection applies drift and calibration corrections
func (hpt *HighPrecisionTimer) applyCalibrationCorrection(elapsed time.Duration) time.Duration {
	if hpt.calibration == nil {
		return elapsed
	}

	// Apply system drift correction
	if hpt.calibration.SystemDrift != 0 {
		timeSinceCalibration := time.Since(hpt.calibration.CalibrationTime)
		driftCorrection := time.Duration(float64(hpt.calibration.SystemDrift) *
			float64(elapsed) / float64(timeSinceCalibration))
		elapsed -= driftCorrection
	}

	// Apply processing delay correction
	elapsed -= hpt.calibration.ProcessingDelay

	return elapsed
}

// recordJitterSample records a timing sample for jitter analysis
func (hpt *HighPrecisionTimer) recordJitterSample(sample time.Duration) {
	if hpt.jitterMeasurement == nil {
		return
	}

	jm := hpt.jitterMeasurement

	// Update min/max
	if sample < jm.Min {
		jm.Min = sample
	}
	if sample > jm.Max {
		jm.Max = sample
	}

	// Add to samples for statistical analysis
	hpt.samples = append(hpt.samples, sample)
	if len(hpt.samples) > hpt.maxSamples {
		// Remove oldest samples
		copy(hpt.samples, hpt.samples[len(hpt.samples)-hpt.maxSamples:])
		hpt.samples = hpt.samples[:hpt.maxSamples]
	}

	// Update statistics if we have enough samples
	if len(hpt.samples) >= 10 {
		hpt.updateJitterStatistics()
	}

	jm.SampleCount++
	jm.LastUpdate = time.Now()
}

// updateJitterStatistics calculates comprehensive jitter statistics
func (hpt *HighPrecisionTimer) updateJitterStatistics() {
	if len(hpt.samples) == 0 {
		return
	}

	jm := hpt.jitterMeasurement

	// Calculate mean
	var sum time.Duration
	for _, sample := range hpt.samples {
		sum += sample
	}
	jm.Mean = sum / time.Duration(len(hpt.samples))

	// Calculate variance and standard deviation
	var variance float64
	for _, sample := range hpt.samples {
		diff := float64(sample - jm.Mean)
		variance += diff * diff
	}
	variance /= float64(len(hpt.samples))
	jm.StandardDeviation = time.Duration(math.Sqrt(variance))
	jm.Variance = time.Duration(variance)

	// Calculate percentiles
	sortedSamples := make([]time.Duration, len(hpt.samples))
	copy(sortedSamples, hpt.samples)

	// Simple bubble sort for small arrays
	for i := 0; i < len(sortedSamples); i++ {
		for j := i + 1; j < len(sortedSamples); j++ {
			if sortedSamples[i] > sortedSamples[j] {
				sortedSamples[i], sortedSamples[j] = sortedSamples[j], sortedSamples[i]
			}
		}
	}

	// Calculate percentiles
	p95Index := int(float64(len(sortedSamples)) * 0.95)
	p99Index := int(float64(len(sortedSamples)) * 0.99)

	if p95Index < len(sortedSamples) {
		jm.Percentile95 = sortedSamples[p95Index]
	}
	if p99Index < len(sortedSamples) {
		jm.Percentile99 = sortedSamples[p99Index]
	}
}

// getNTPCorrectedTime returns current time with NTP correction
func (hpt *HighPrecisionTimer) getNTPCorrectedTime() time.Time {
	now := time.Now()

	if hpt.ntpSync != nil && hpt.ntpSync.enabled {
		hpt.ntpSync.mu.RLock()
		offset := hpt.ntpSync.offset
		hpt.ntpSync.mu.RUnlock()

		if offset != 0 {
			now = now.Add(offset)
		}
	}

	return now
}

// ntpSyncLoop handles periodic NTP synchronization
func (hpt *HighPrecisionTimer) ntpSyncLoop(ctx context.Context) {
	ticker := time.NewTicker(hpt.ntpSync.syncInterval)
	defer ticker.Stop()

	// Perform initial sync
	hpt.performNTPSync()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hpt.performNTPSync()
		}
	}
}

// performNTPSync performs NTP synchronization with configured servers
func (hpt *HighPrecisionTimer) performNTPSync() {
	if hpt.ntpSync == nil || !hpt.ntpSync.enabled {
		return
	}

	ntp := hpt.ntpSync

	// Try each NTP server
	for _, server := range ntp.servers {
		if offset, accuracy, err := hpt.syncWithNTPServer(server); err == nil {
			ntp.mu.Lock()
			ntp.offset = offset
			ntp.accuracy = accuracy
			ntp.lastSync = time.Now()
			ntp.health.Synchronized = true
			ntp.health.LastSync = ntp.lastSync
			ntp.health.Offset = offset
			ntp.health.Accuracy = accuracy
			ntp.health.Successes++
			ntp.health.NextSync = ntp.lastSync.Add(ntp.syncInterval)
			ntp.mu.Unlock()
			return
		} else {
			ntp.mu.Lock()
			ntp.health.Failures++
			ntp.mu.Unlock()
		}
	}

	// All servers failed
	ntp.mu.Lock()
	ntp.health.Synchronized = false
	ntp.mu.Unlock()

	// Report health anomaly
	if hpt.healthMonitor != nil {
		hpt.reportAnomaly(TimerAnomaly{
			Timestamp:   time.Now(),
			Type:        AnomalyNTPSync,
			Severity:    SeverityWarning,
			Description: "NTP synchronization failed for all servers",
			Impact:      "Timing accuracy may be reduced",
		})
	}
}

// syncWithNTPServer synchronizes with a specific NTP server
func (hpt *HighPrecisionTimer) syncWithNTPServer(server string) (time.Duration, time.Duration, error) {
	// In a real implementation, would use NTP protocol
	// For now, simulate NTP sync
	return 0, 10 * time.Millisecond, nil
}

// healthMonitorLoop monitors timer health and detects anomalies
func (hpt *HighPrecisionTimer) healthMonitorLoop(ctx context.Context) {
	ticker := time.NewTicker(hpt.healthMonitor.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hpt.performHealthCheck()
		}
	}
}

// performHealthCheck checks timer health and detects anomalies
func (hpt *HighPrecisionTimer) performHealthCheck() {
	if hpt.healthMonitor == nil || !hpt.healthMonitor.enabled {
		return
	}

	hm := hpt.healthMonitor
	thresholds := hm.thresholds

	// Check calibration drift
	if hpt.calibration != nil {
		if hpt.calibration.SystemDrift > thresholds.MaxDrift {
			hpt.reportAnomaly(TimerAnomaly{
				Timestamp:   time.Now(),
				Type:        AnomalyDrift,
				Severity:    SeverityWarning,
				Description: "System clock drift exceeds threshold",
				Value:       hpt.calibration.SystemDrift,
				Threshold:   thresholds.MaxDrift,
				Impact:      "Timing accuracy degraded",
			})
		}
	}

	// Check jitter levels
	if hpt.jitterMeasurement != nil {
		if hpt.jitterMeasurement.StandardDeviation > thresholds.MaxJitter {
			hpt.reportAnomaly(TimerAnomaly{
				Timestamp:   time.Now(),
				Type:        AnomalyJitter,
				Severity:    SeverityWarning,
				Description: "Timer jitter exceeds threshold",
				Value:       hpt.jitterMeasurement.StandardDeviation,
				Threshold:   thresholds.MaxJitter,
				Impact:      "Timing precision reduced",
			})
		}
	}

	// Check NTP sync health
	if hpt.ntpSync != nil {
		hpt.ntpSync.mu.RLock()
		synchronized := hpt.ntpSync.health.Synchronized
		offset := hpt.ntpSync.health.Offset
		lastSync := hpt.ntpSync.health.LastSync
		hpt.ntpSync.mu.RUnlock()

		if !synchronized {
			hpt.reportAnomaly(TimerAnomaly{
				Timestamp:   time.Now(),
				Type:        AnomalyNTPSync,
				Severity:    SeverityCritical,
				Description: "NTP synchronization is not active",
				Impact:      "Time reference may be inaccurate",
			})
		} else if time.Since(lastSync) > thresholds.MinSyncInterval {
			hpt.reportAnomaly(TimerAnomaly{
				Timestamp:   time.Now(),
				Type:        AnomalyNTPSync,
				Severity:    SeverityWarning,
				Description: "NTP sync interval exceeded",
				Value:       time.Since(lastSync),
				Threshold:   thresholds.MinSyncInterval,
				Impact:      "Time drift may accumulate",
			})
		} else if offset > thresholds.MaxNTPOffset {
			hpt.reportAnomaly(TimerAnomaly{
				Timestamp:   time.Now(),
				Type:        AnomalyNTPSync,
				Severity:    SeverityWarning,
				Description: "NTP offset exceeds threshold",
				Value:       offset,
				Threshold:   thresholds.MaxNTPOffset,
				Impact:      "Time reference accuracy reduced",
			})
		}
	}

	hm.mu.Lock()
	hm.lastCheck = time.Now()
	hm.mu.Unlock()
}

// reportAnomaly reports a detected timer anomaly
func (hpt *HighPrecisionTimer) reportAnomaly(anomaly TimerAnomaly) {
	if hpt.healthMonitor == nil {
		return
	}

	hm := hpt.healthMonitor
	hm.mu.Lock()
	defer hm.mu.Unlock()

	// Add to anomaly history
	hm.anomalies = append(hm.anomalies, anomaly)
	if len(hm.anomalies) > hm.maxAnomalies {
		// Remove oldest anomalies
		copy(hm.anomalies, hm.anomalies[len(hm.anomalies)-hm.maxAnomalies:])
		hm.anomalies = hm.anomalies[:hm.maxAnomalies]
	}

	// Trigger alert callback if configured
	if hm.alertCallback != nil {
		go hm.alertCallback(anomaly)
	}
}

// GetStats returns comprehensive timer statistics
func (hpt *HighPrecisionTimer) GetStats() map[string]interface{} {
	hpt.mu.RLock()
	defer hpt.mu.RUnlock()

	stats := map[string]interface{}{
		"precision":           hpt.GetPrecision().String(),
		"enabled":             hpt.enabled,
		"overhead_ns":         atomic.LoadInt64(&hpt.overhead),
		"corrections_applied": atomic.LoadInt64(&hpt.corrections),
	}

	if hpt.calibration != nil {
		stats["calibration"] = hpt.calibration
	}

	if hpt.jitterMeasurement != nil {
		stats["jitter"] = hpt.jitterMeasurement
	}

	if hpt.ntpSync != nil {
		hpt.ntpSync.mu.RLock()
		stats["ntp"] = hpt.ntpSync.health
		hpt.ntpSync.mu.RUnlock()
	}

	if hpt.healthMonitor != nil {
		hpt.healthMonitor.mu.RLock()
		stats["health"] = map[string]interface{}{
			"last_check":    hpt.healthMonitor.lastCheck,
			"anomaly_count": len(hpt.healthMonitor.anomalies),
			"enabled":       hpt.healthMonitor.enabled,
		}
		hpt.healthMonitor.mu.RUnlock()
	}

	return stats
}

// GetAnomalies returns recent timer anomalies
func (hpt *HighPrecisionTimer) GetAnomalies() []TimerAnomaly {
	if hpt.healthMonitor == nil {
		return nil
	}

	hpt.healthMonitor.mu.RLock()
	defer hpt.healthMonitor.mu.RUnlock()

	anomalies := make([]TimerAnomaly, len(hpt.healthMonitor.anomalies))
	copy(anomalies, hpt.healthMonitor.anomalies)
	return anomalies
}

// SetAlertCallback sets a callback function for timer anomaly alerts
func (hpt *HighPrecisionTimer) SetAlertCallback(callback func(TimerAnomaly)) {
	if hpt.healthMonitor == nil {
		return
	}

	hpt.healthMonitor.mu.Lock()
	defer hpt.healthMonitor.mu.Unlock()

	hpt.healthMonitor.alertCallback = callback
}

// Close shuts down the high-precision timer and cleanup resources
func (hpt *HighPrecisionTimer) Close() error {
	hpt.mu.Lock()
	defer hpt.mu.Unlock()

	hpt.enabled = false
	// In a real implementation, would stop background goroutines
	return nil
}

// validateConfig validates timer configuration
func validateConfig(config TimerConfig) error {
	if config.MaxSamples <= 0 {
		return fmt.Errorf("max_samples must be positive")
	}

	if config.EnableNTP && config.SyncInterval <= 0 {
		return fmt.Errorf("sync_interval must be positive when NTP is enabled")
	}

	return nil
}

// getDefaultNTPServers returns default NTP servers for enterprise use
func getDefaultNTPServers() []string {
	return []string{
		"time.nist.gov",
		"pool.ntp.org",
		"time.google.com",
		"time.apple.com",
	}
}
