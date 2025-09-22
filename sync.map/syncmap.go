package main

import (
	"fmt"
	"sync"
	"time"
)

func main () {
	// 1. Set up a sync.Map. No struct is needed.
	var m sync.Map

	var wg sync.WaitGroup
	start := time.Now()

	for g := 0; g < 50; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				key := g*1000 + i
				// 2. Use the built-in, thread-safe .Store() method.
				m.Store(key, i)
			}
		}(g)
	}

	wg.Wait()
	elapsed := time.Since(start)

	// 3. To get the length, we must iterate over the map with .Range().
	var length int
	m.Range(func(key, value interface{}) bool {
		length++
		return true // Return true to continue iterating.
	})

	fmt.Println("Final map length:", length)
	fmt.Printf("Time taken: %s\n", elapsed)
}