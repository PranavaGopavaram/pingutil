package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/pingutil/pingutil/pkg/performance"
)

func main() {
	var (
		help = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		fmt.Println("Performance Validation Tool for PingUtil")
		fmt.Println("Usage: performance-validator [options]")
		fmt.Println()
		fmt.Println("Options:")
		flag.PrintDefaults()
		os.Exit(0)
	}

	fmt.Println("PingUtil Performance Validation")
	fmt.Println("==============================")
	fmt.Println()

	// Run timing validation tests
	tests, err := performance.RunTimingValidation()
	if err != nil {
		log.Fatalf("Performance validation failed: %v", err)
	}

	// Summary
	fmt.Println("=== VALIDATION SUMMARY ===")
	allPassed := true
	for _, test := range tests {
		status := "✅ PASS"
		if !test.Statistics.MeetsTarget {
			status = "❌ FAIL"
			allPassed = false
		}
		fmt.Printf("%s - %s (±%.3f ms precision)\n",
			status, test.Name, float64(test.Statistics.Precision.Nanoseconds())/1e6)
	}

	if allPassed {
		fmt.Println("\n🎉 All performance validation tests PASSED!")
		fmt.Println("✅ ±0.1ms timing precision target achieved")
		os.Exit(0)
	} else {
		fmt.Println("\n⚠️  Some performance validation tests FAILED!")
		fmt.Println("❌ ±0.1ms timing precision target not met")
		os.Exit(1)
	}
}
