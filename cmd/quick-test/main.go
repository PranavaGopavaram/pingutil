package main

import (
	"fmt"
	"time"

	"github.com/pingutil/pingutil/pkg/icmp"
)

func main() {
	fmt.Println("Quick Performance Validation Test")
	fmt.Println("=================================")

	// Test timer precision
	timer := icmp.NewTimer()

	fmt.Println("Testing timer precision...")
	var results []time.Duration

	for i := 0; i < 100; i++ {
		timer.Start()
		time.Sleep(1 * time.Millisecond)
		elapsed := timer.Elapsed()
		results = append(results, elapsed)
	}

	// Calculate average
	var sum time.Duration
	for _, d := range results {
		sum += d
	}
	avg := sum / time.Duration(len(results))

	fmt.Printf("Average timing (100 iterations): %.3f ms\n", float64(avg.Nanoseconds())/1e6)
	fmt.Printf("Timer precision target: ±0.1ms\n")

	// Test platform capabilities
	fmt.Println("\nTesting platform capabilities...")
	info := icmp.GetPlatformInfo()
	fmt.Printf("Raw socket support: %v\n", info.RawSocketSupport)
	fmt.Printf("Requires privileges: %v\n", info.RequiresPrivileges)
	fmt.Printf("Unprivileged support: %v\n", info.UnprivilegedSupport)
	fmt.Printf("Timer resolution: %v\n", info.TimerResolution)

	// Test ICMP packet creation
	fmt.Println("\nTesting ICMP packet creation...")
	packet := icmp.NewICMPPacket(1234, 1, []byte("test"))
	data, err := packet.Marshal()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("ICMP packet created successfully (%d bytes)\n", len(data))
	}

	fmt.Println("\n✅ Basic performance validation completed!")
}
