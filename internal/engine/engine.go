package engine

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/pingutil/pingutil/pkg/config"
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
	Target   string
	Sequence int
	Duration time.Duration
	Error    error
	Success  bool
}

// Engine represents the ping engine
type Engine struct {
	config *config.Config
}

// New creates a new ping engine
func New(cfg *config.Config) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &Engine{
		config: cfg,
	}, nil
}

// Close closes the engine and releases resources
func (e *Engine) Close() error {
	// Cleanup resources
	return nil
}

// Ping executes a ping operation
func (e *Engine) Ping(ctx context.Context, req *PingRequest) <-chan *PingResult {
	results := make(chan *PingResult, e.config.Performance.BufferSize)

	go func() {
		defer close(results)

		// Resolve target
		addr, err := net.ResolveIPAddr("ip", req.Target)
		if err != nil {
			results <- &PingResult{
				Target: req.Target,
				Error:  fmt.Errorf("failed to resolve %s: %w", req.Target, err),
			}
			return
		}

		seq := 0
		ticker := time.NewTicker(req.Interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				seq++

				// Simple ping simulation (will be replaced with real ICMP)
				start := time.Now()

				// Check if we can reach the host (simplified connectivity test)
				conn, err := net.DialTimeout("tcp", net.JoinHostPort(addr.IP.String(), "80"), req.Timeout)
				duration := time.Since(start)

				result := &PingResult{
					Target:   req.Target,
					Sequence: seq,
					Duration: duration,
					Success:  err == nil,
				}

				if err != nil {
					// For now, simulate timing even on failure for development
					result.Duration = req.Timeout / 2
					result.Error = err
				} else {
					conn.Close()
				}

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
