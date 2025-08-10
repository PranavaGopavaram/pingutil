package config

import (
	"os"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg == nil {
		t.Fatal("Default() returned nil")
	}

	if cfg.Performance.TimerPrecision != 100*time.Microsecond {
		t.Errorf("Expected timer precision 100µs, got %v", cfg.Performance.TimerPrecision)
	}

	if cfg.Performance.MaxConcurrency != 1000 {
		t.Errorf("Expected max concurrency 1000, got %d", cfg.Performance.MaxConcurrency)
	}

	if cfg.Network.DefaultTTL != 64 {
		t.Errorf("Expected default TTL 64, got %d", cfg.Network.DefaultTTL)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "valid default config",
			config:  Default(),
			wantErr: false,
		},
		{
			name: "invalid max concurrency",
			config: &Config{
				Performance: struct {
					TimerPrecision time.Duration `json:"timer_precision"`
					MaxConcurrency int           `json:"max_concurrency"`
					BufferSize     int           `json:"buffer_size"`
				}{
					MaxConcurrency: 0,
					BufferSize:     1000,
				},
				Network: struct {
					Interface    string        `json:"interface"`
					IPv6Enabled  bool          `json:"ipv6_enabled"`
					DefaultTTL   int           `json:"default_ttl"`
					SocketBuffer int           `json:"socket_buffer"`
					Timeout      time.Duration `json:"timeout"`
				}{
					DefaultTTL: 64,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid TTL",
			config: &Config{
				Performance: struct {
					TimerPrecision time.Duration `json:"timer_precision"`
					MaxConcurrency int           `json:"max_concurrency"`
					BufferSize     int           `json:"buffer_size"`
				}{
					MaxConcurrency: 1000,
					BufferSize:     1000,
				},
				Network: struct {
					Interface    string        `json:"interface"`
					IPv6Enabled  bool          `json:"ipv6_enabled"`
					DefaultTTL   int           `json:"default_ttl"`
					SocketBuffer int           `json:"socket_buffer"`
					Timeout      time.Duration `json:"timeout"`
				}{
					DefaultTTL: 0,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	// Test loading non-existent file (should return default)
	cfg, err := Load("nonexistent.json")
	if err != nil {
		t.Errorf("Load() error = %v", err)
	}
	if cfg == nil {
		t.Fatal("Load() returned nil config")
	}

	// Test loading empty path (should return default)
	cfg, err = Load("")
	if err != nil {
		t.Errorf("Load() error = %v", err)
	}
	if cfg == nil {
		t.Fatal("Load() returned nil config")
	}

	// Test loading invalid JSON
	tmpFile, err := os.CreateTemp("", "invalid.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.WriteString("{invalid json")
	tmpFile.Close()

	_, err = Load(tmpFile.Name())
	if err == nil {
		t.Error("Load() should have failed with invalid JSON")
	}
}
