package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pingutil/pingutil/internal/engine"
	"github.com/pingutil/pingutil/pkg/config"
)

// PingAPIRequest represents an API ping request
type PingAPIRequest struct {
	Target   string `json:"target"`
	Count    int    `json:"count,omitempty"`
	Interval string `json:"interval,omitempty"`
	Timeout  string `json:"timeout,omitempty"`
}

// PingAPIResponse represents an API response
type PingAPIResponse struct {
	Success bool                 `json:"success"`
	Message string               `json:"message,omitempty"`
	Results []PingResultResponse `json:"results,omitempty"`
	Stats   PingStatsResponse    `json:"stats,omitempty"`
	Meta    PingMetaResponse     `json:"meta"`
}

// PingResultResponse represents a single ping result in API format
type PingResultResponse struct {
	Sequence    int    `json:"sequence"`
	Duration    string `json:"duration"`
	Success     bool   `json:"success"`
	Error       string `json:"error,omitempty"`
	PacketSize  int    `json:"packet_size,omitempty"`
	Protocol    string `json:"protocol"`
	TimePrecise bool   `json:"time_precise"`
}

// PingStatsResponse represents ping statistics
type PingStatsResponse struct {
	PacketsSent     int     `json:"packets_sent"`
	PacketsReceived int     `json:"packets_received"`
	PacketLoss      float64 `json:"packet_loss_percent"`
	MinDuration     string  `json:"min_duration,omitempty"`
	AvgDuration     string  `json:"avg_duration,omitempty"`
	MaxDuration     string  `json:"max_duration,omitempty"`
}

// PingMetaResponse represents metadata about the ping operation
type PingMetaResponse struct {
	Timestamp    time.Time              `json:"timestamp"`
	Version      string                 `json:"version"`
	Engine       string                 `json:"engine"`
	Capabilities map[string]interface{} `json:"capabilities"`
	Performance  map[string]interface{} `json:"performance"`
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status       string                 `json:"status"`
	Timestamp    time.Time              `json:"timestamp"`
	Version      string                 `json:"version"`
	Uptime       string                 `json:"uptime"`
	Capabilities map[string]interface{} `json:"capabilities"`
	Performance  map[string]interface{} `json:"performance"`
}

// PingAPI provides REST API for enterprise integration
type PingAPI struct {
	engine    *engine.Engine
	startTime time.Time
	version   string
}

// NewPingAPI creates a new ping API server
func NewPingAPI() (*PingAPI, error) {
	cfg := config.Default()
	cfg.Performance.BufferSize = 1000

	pingEngine, err := engine.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create ping engine: %w", err)
	}

	return &PingAPI{
		engine:    pingEngine,
		startTime: time.Now(),
		version:   "1.0.0-icmp-enterprise",
	}, nil
}

// Close closes the API and releases resources
func (api *PingAPI) Close() error {
	return api.engine.Close()
}

// handlePing handles POST /api/v1/ping requests
func (api *PingAPI) handlePing(w http.ResponseWriter, r *http.Request) {
	// Handle CORS preflight
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req PingAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.sendError(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	// Validate request
	if req.Target == "" {
		api.sendError(w, http.StatusBadRequest, "Target is required")
		return
	}

	// Set defaults
	if req.Count <= 0 {
		req.Count = 4
	}
	if req.Count > 100 { // Limit for API
		req.Count = 100
	}

	interval := 1 * time.Second
	if req.Interval != "" {
		if parsed, err := time.ParseDuration(req.Interval); err == nil {
			interval = parsed
		}
	}

	timeout := 3 * time.Second
	if req.Timeout != "" {
		if parsed, err := time.ParseDuration(req.Timeout); err == nil {
			timeout = parsed
		}
	}

	// Execute ping
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(req.Count)*interval+10*time.Second)
	defer cancel()

	pingReq := &engine.PingRequest{
		Target:   req.Target,
		Count:    req.Count,
		Interval: interval,
		Timeout:  timeout,
	}

	results := api.engine.Ping(ctx, pingReq)

	// Collect results
	var responses []PingResultResponse
	var totalDuration time.Duration
	var minDuration, maxDuration time.Duration
	sent, received := 0, 0

	for result := range results {
		sent++

		response := PingResultResponse{
			Sequence:    result.Sequence,
			Duration:    result.Duration.String(),
			Success:     result.Success,
			Protocol:    result.Protocol,
			TimePrecise: result.TimePrecise,
		}

		if result.Error != nil {
			response.Error = result.Error.Error()
		} else {
			received++
			response.PacketSize = result.PacketSize
			totalDuration += result.Duration

			if minDuration == 0 || result.Duration < minDuration {
				minDuration = result.Duration
			}
			if result.Duration > maxDuration {
				maxDuration = result.Duration
			}
		}

		responses = append(responses, response)
	}

	// Calculate statistics
	stats := PingStatsResponse{
		PacketsSent:     sent,
		PacketsReceived: received,
	}

	if sent > 0 {
		stats.PacketLoss = float64(sent-received) / float64(sent) * 100
	}

	if received > 0 {
		avgDuration := totalDuration / time.Duration(received)
		stats.MinDuration = minDuration.String()
		stats.AvgDuration = avgDuration.String()
		stats.MaxDuration = maxDuration.String()
	}

	// Send response
	response := PingAPIResponse{
		Success: true,
		Results: responses,
		Stats:   stats,
		Meta: PingMetaResponse{
			Timestamp:    time.Now(),
			Version:      api.version,
			Engine:       "icmp-enterprise",
			Capabilities: api.engine.GetCapabilities(),
			Performance:  api.engine.GetPerformanceStats(),
		},
	}

	api.sendJSON(w, http.StatusOK, response)
}

// handleHealth handles GET /api/v1/health requests
func (api *PingAPI) handleHealth(w http.ResponseWriter, r *http.Request) {
	// Handle CORS preflight
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	uptime := time.Since(api.startTime)

	response := HealthResponse{
		Status:       "healthy",
		Timestamp:    time.Now(),
		Version:      api.version,
		Uptime:       uptime.String(),
		Capabilities: api.engine.GetCapabilities(),
		Performance:  api.engine.GetPerformanceStats(),
	}

	api.sendJSON(w, http.StatusOK, response)
}

// handleCapabilities handles GET /api/v1/capabilities requests
func (api *PingAPI) handleCapabilities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := map[string]interface{}{
		"engine":      api.engine.GetCapabilities(),
		"performance": api.engine.GetPerformanceStats(),
		"api_version": "v1",
		"timestamp":   time.Now(),
	}

	api.sendJSON(w, http.StatusOK, response)
}

// handleMetrics handles GET /api/v1/metrics requests (Prometheus format)
func (api *PingAPI) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain")

	stats := api.engine.GetPerformanceStats()
	capabilities := api.engine.GetCapabilities()

	fmt.Fprintf(w, "# HELP pingutil_timer_precision_microseconds Timer precision in microseconds\n")
	fmt.Fprintf(w, "# TYPE pingutil_timer_precision_microseconds gauge\n")
	if precision, ok := capabilities["timer_precision"]; ok {
		if dur, ok := precision.(time.Duration); ok {
			fmt.Fprintf(w, "pingutil_timer_precision_microseconds %.2f\n", float64(dur.Nanoseconds())/1000.0)
		}
	}

	fmt.Fprintf(w, "# HELP pingutil_timer_overhead_nanoseconds Timer overhead in nanoseconds\n")
	fmt.Fprintf(w, "# TYPE pingutil_timer_overhead_nanoseconds gauge\n")
	if overhead, ok := stats["timer_overhead_ns"]; ok {
		fmt.Fprintf(w, "pingutil_timer_overhead_nanoseconds %v\n", overhead)
	}

	fmt.Fprintf(w, "# HELP pingutil_icmp_support ICMP support capability\n")
	fmt.Fprintf(w, "# TYPE pingutil_icmp_support gauge\n")
	if icmpSupport, ok := capabilities["icmp_support"]; ok {
		value := 0
		if icmpSupport.(bool) {
			value = 1
		}
		fmt.Fprintf(w, "pingutil_icmp_support %d\n", value)
	}

	fmt.Fprintf(w, "# HELP pingutil_uptime_seconds API uptime in seconds\n")
	fmt.Fprintf(w, "# TYPE pingutil_uptime_seconds counter\n")
	fmt.Fprintf(w, "pingutil_uptime_seconds %.0f\n", time.Since(api.startTime).Seconds())
}

// sendJSON sends a JSON response
func (api *PingAPI) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

// sendError sends an error response
func (api *PingAPI) sendError(w http.ResponseWriter, status int, message string) {
	response := PingAPIResponse{
		Success: false,
		Message: message,
		Meta: PingMetaResponse{
			Timestamp: time.Now(),
			Version:   api.version,
			Engine:    "icmp-enterprise",
		},
	}
	api.sendJSON(w, status, response)
}

// handleStaticFiles serves the web UI files
func (api *PingAPI) handleStaticFiles(w http.ResponseWriter, r *http.Request) {
	// Define the web directory path
	webDir := filepath.Join("web")

	// Default to index.html for root path
	requestPath := r.URL.Path
	if requestPath == "/" {
		requestPath = "/index.html"
	}

	// Clean the path to prevent directory traversal
	cleanPath := filepath.Clean(requestPath)
	if strings.Contains(cleanPath, "..") {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	// Remove leading slash for filepath.Join
	if strings.HasPrefix(cleanPath, "/") {
		cleanPath = cleanPath[1:]
	}

	// Construct the full file path
	filePath := filepath.Join(webDir, cleanPath)

	// Debug logging
	log.Printf("Serving file: %s (request: %s)", filePath, r.URL.Path)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// If file doesn't exist and it's not an API endpoint, serve index.html for SPA routing
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			filePath = filepath.Join(webDir, "index.html")
			log.Printf("Fallback to index.html: %s", filePath)
		} else {
			http.NotFound(w, r)
			return
		}
	}

	// Set appropriate content type
	ext := filepath.Ext(filePath)
	switch ext {
	case ".html":
		w.Header().Set("Content-Type", "text/html")
	case ".css":
		w.Header().Set("Content-Type", "text/css")
	case ".js":
		w.Header().Set("Content-Type", "application/javascript")
	case ".json":
		w.Header().Set("Content-Type", "application/json")
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	case ".ico":
		w.Header().Set("Content-Type", "image/x-icon")
	}

	// Add security headers
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-XSS-Protection", "1; mode=block")

	// Serve the file
	http.ServeFile(w, r, filePath)
}

func main() {
	port := ":8080"
	if len(os.Args) > 1 {
		if p, err := strconv.Atoi(os.Args[1]); err == nil && p > 0 && p < 65536 {
			port = fmt.Sprintf(":%d", p)
		}
	}

	// Create API
	api, err := NewPingAPI()
	if err != nil {
		log.Fatalf("Failed to create ping API: %v", err)
	}
	defer api.Close()

	// Setup API routes
	http.HandleFunc("/api/v1/ping", api.handlePing)
	http.HandleFunc("/api/v1/health", api.handleHealth)
	http.HandleFunc("/api/v1/capabilities", api.handleCapabilities)
	http.HandleFunc("/api/v1/metrics", api.handleMetrics)

	// Setup web UI routes (catch-all for static files and SPA routing)
	http.HandleFunc("/", api.handleStaticFiles)

	fmt.Printf("🚀 PingUtil Enterprise REST API & Web UI Server\n")
	fmt.Printf("===============================================\n")
	fmt.Printf("Starting server on http://localhost%s\n", port)
	fmt.Printf("Web UI: http://localhost%s/\n", port)
	fmt.Printf("API Documentation: http://localhost%s/api/\n", port)
	fmt.Printf("Health Check: http://localhost%s/api/v1/health\n", port)
	fmt.Printf("Metrics: http://localhost%s/api/v1/metrics\n", port)
	fmt.Printf("\nPress Ctrl+C to stop\n\n")

	log.Fatal(http.ListenAndServe(port, nil))
}
