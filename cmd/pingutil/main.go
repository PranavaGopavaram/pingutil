package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pingutil/pingutil/internal/engine"
	"github.com/pingutil/pingutil/pkg/config"
)

var (
	version   = "dev"
	buildTime = "unknown"
	gitCommit = "unknown"
)

func main() {
	var (
		target     = flag.String("target", "", "Target host to ping")
		interval   = flag.Duration("interval", time.Second, "Interval between pings")
		timeout    = flag.Duration("timeout", 3*time.Second, "Timeout for each ping")
		count      = flag.Int("count", 0, "Number of pings (0 for infinite)")
		verbose    = flag.Bool("verbose", false, "Verbose output")
		showVer    = flag.Bool("version", false, "Show version information")
		configFile = flag.String("config", "", "Configuration file path")
	)
	flag.Parse()

	if *showVer {
		fmt.Printf("pingutil version %s\n", version)
		fmt.Printf("Build time: %s\n", buildTime)
		fmt.Printf("Git commit: %s\n", gitCommit)
		os.Exit(0)
	}

	if *target == "" {
		fmt.Fprintf(os.Stderr, "Error: target is required\n")
		flag.Usage()
		os.Exit(1)
	}

	// Load configuration
	cfg, err := config.Load(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Override config with command line flags
	if *verbose {
		cfg.Logging.Level = "debug"
	}

	// Create engine
	eng, err := engine.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create engine: %v", err)
	}
	defer eng.Close()

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nShutting down...")
		cancel()
	}()

	// Execute ping
	result := eng.Ping(ctx, &engine.PingRequest{
		Target:   *target,
		Interval: *interval,
		Timeout:  *timeout,
		Count:    *count,
	})

	// Process results
	for r := range result {
		if r.Error != nil {
			fmt.Printf("PING %s: %v\n", *target, r.Error)
			continue
		}

		fmt.Printf("PING %s: seq=%d time=%.3fms\n",
			*target, r.Sequence, float64(r.Duration.Nanoseconds())/1e6)
	}
}
