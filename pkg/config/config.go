package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Config represents the application configuration
type Config struct {
	// Logging configuration
	Logging struct {
		Level  string `json:"level"`
		Format string `json:"format"`
	} `json:"logging"`

	// Performance configuration
	Performance struct {
		TimerPrecision time.Duration `json:"timer_precision"`
		MaxConcurrency int           `json:"max_concurrency"`
		BufferSize     int           `json:"buffer_size"`
	} `json:"performance"`

	// Security configuration
	Security struct {
		RequireAuth bool   `json:"require_auth"`
		AuditLevel  string `json:"audit_level"`
	} `json:"security"`

	// Network configuration
	Network struct {
		Interface    string        `json:"interface"`
		IPv6Enabled  bool          `json:"ipv6_enabled"`
		DefaultTTL   int           `json:"default_ttl"`
		SocketBuffer int           `json:"socket_buffer"`
		Timeout      time.Duration `json:"timeout"`
	} `json:"network"`

	// Enterprise features
	Enterprise struct {
		MultiTenant  bool `json:"multi_tenant"`
		Compliance   bool `json:"compliance"`
		AdvancedAuth bool `json:"advanced_auth"`
	} `json:"enterprise"`
}

// Default returns a configuration with sensible defaults
func Default() *Config {
	return &Config{
		Logging: struct {
			Level  string `json:"level"`
			Format string `json:"format"`
		}{
			Level:  "info",
			Format: "json",
		},
		Performance: struct {
			TimerPrecision time.Duration `json:"timer_precision"`
			MaxConcurrency int           `json:"max_concurrency"`
			BufferSize     int           `json:"buffer_size"`
		}{
			TimerPrecision: 100 * time.Microsecond, // 0.1ms target
			MaxConcurrency: 1000,
			BufferSize:     10000,
		},
		Network: struct {
			Interface    string        `json:"interface"`
			IPv6Enabled  bool          `json:"ipv6_enabled"`
			DefaultTTL   int           `json:"default_ttl"`
			SocketBuffer int           `json:"socket_buffer"`
			Timeout      time.Duration `json:"timeout"`
		}{
			Interface:    "",
			IPv6Enabled:  true,
			DefaultTTL:   64,
			SocketBuffer: 65536,
			Timeout:      3 * time.Second,
		},
		Security: struct {
			RequireAuth bool   `json:"require_auth"`
			AuditLevel  string `json:"audit_level"`
		}{
			RequireAuth: false,
			AuditLevel:  "basic",
		},
		Enterprise: struct {
			MultiTenant  bool `json:"multi_tenant"`
			Compliance   bool `json:"compliance"`
			AdvancedAuth bool `json:"advanced_auth"`
		}{
			MultiTenant:  false,
			Compliance:   false,
			AdvancedAuth: false,
		},
	}
}

// Load loads configuration from file or returns default
func Load(path string) (*Config, error) {
	cfg := Default()

	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	return cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Performance.MaxConcurrency <= 0 {
		return fmt.Errorf("max_concurrency must be positive")
	}

	if c.Performance.BufferSize <= 0 {
		return fmt.Errorf("buffer_size must be positive")
	}

	if c.Network.DefaultTTL <= 0 || c.Network.DefaultTTL > 255 {
		return fmt.Errorf("default_ttl must be between 1 and 255")
	}

	return nil
}
