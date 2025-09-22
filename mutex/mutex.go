package main

import (
	"fmt"
	"sync"
	"time"
)

type SafeMap struct {
	mu       sync.Mutex
	m  map[int]int
}

func main() {
	// Initialize the SafeMap.
	sm := SafeMap{
		m: make(map[int]int),
	}

	var wg sync.WaitGroup

	// Record the start time before spawning goroutines.
	start := time.Now()

	// Spawn 50 goroutines as required.
	for g := 0; g < 50; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()

			// Each goroutine loops 1,000 times.
			for i := 0; i < 1000; i++ {
				// Calculate the unique key according to the assignment's formula.
				key := g*1000 + i

				// Lock the mutex before writing to the shared map.
				sm.mu.Lock()
				// Perform the write operation.
				sm.m[key] = i
				// Unlock the mutex so another goroutine can proceed.
				sm.mu.Unlock()
			}
		}(g) // Pass g into the goroutine to capture its current value.
	}

	// Wait for all goroutines to finish their work.
	wg.Wait()

	// Calculate and print the total time taken.
	elapsed := time.Since(start)
	fmt.Println("Final map length:", len(sm.m))
	fmt.Printf("Time taken: %s\n", elapsed)
}