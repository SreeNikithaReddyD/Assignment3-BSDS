package main

import (
	"fmt"
	"sync"
)

func main() {
	// 1. Set up a plain map[int]int.
	m := make(map[int]int)

	// Use a WaitGroup to wait for all goroutines to finish.
	var wg sync.WaitGroup
	// 2. Spawn 50 goroutines.
	for g := 0; g < 50; g++ {
		wg.Add(1) // Increment the WaitGroup counter.

		go func(g int) {
			// Ensure Done is called when the goroutine finishes.
			defer wg.Done()

			// 3. In each goroutine, loop 1,000 times.
			for i := 0; i < 1000; i++ {
				key := g*1000 + i
				// This line will cause the program to crash.
				m[key] = i
			}
		}(g)
	}

	// 4. Wait for all 50 goroutines to finish.
	wg.Wait()

	// This line will likely not be reached.
	fmt.Println("Final map length:", len(m))
}
