package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

const handoffs = 1000000

func runPingPong() time.Duration {
	ch := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2) // We are waiting for two goroutines to finish

	start := time.Now()

	// Goroutine 1
	go func() {
		defer wg.Done()
		for i := 0; i < handoffs; i++ {
			ch <- struct{}{}
		}
	}()

	// Goroutine 2
	go func() {
		defer wg.Done()
		for i := 0; i < handoffs; i++ {
			<-ch
		}
	}()

	// Wait for BOTH goroutines to complete their work
	wg.Wait()

	return time.Since(start)
}

func main() {
	// --- Experiment 1: Constrained to one OS thread ---
	runtime.GOMAXPROCS(1)
	duration1 := runPingPong()
	avgSwitch1 := duration1.Nanoseconds() / (2 * handoffs)

	fmt.Printf("With GOMAXPROCS=1:\n")
	fmt.Printf("  Total duration: %s\n", duration1)
	fmt.Printf("  Average switch time: %d ns\n\n", avgSwitch1)

	// --- Experiment 2: Using all available OS threads ---
	runtime.GOMAXPROCS(runtime.NumCPU())
	duration2 := runPingPong()
	avgSwitch2 := duration2.Nanoseconds() / (2 * handoffs)

	fmt.Printf("With GOMAXPROCS=%d:\n", runtime.NumCPU())
	fmt.Printf("  Total duration: %s\n", duration2)
	fmt.Printf("  Average switch time: %d ns\n", avgSwitch2)
}