package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var opsAtomic uint64 // atomic counter
	var opsRegular int   //  regular counter
	var wg sync.WaitGroup
	// Spawn 50 concurrent goroutines
	for i := 0; i < 50; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			// Each goroutine increments the counters 1,000 times
			for c := 0; c < 1000; c++ {
				// Safely increment the atomic counter
				atomic.AddUint64(&opsAtomic, 1)

				// Unsafely increment the regular counter, which will cause a race condition
				opsRegular = opsRegular + 1
			}
		}()
	}

	// Wait for all goroutines to finish
	wg.Wait()

	// Print the final values
	fmt.Println("Atomic Counter Final Value:", opsAtomic)
	fmt.Println("Regular Counter Final Value:", opsRegular)
}