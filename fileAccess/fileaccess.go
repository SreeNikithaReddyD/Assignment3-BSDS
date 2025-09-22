package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

const (
	iterations = 100000
	filename   = "output.txt"
	line       = "This is a line of text being written to the file.\n"
)

// unbufferedWrite performs a direct write to the file on every iteration.
func unbufferedWrite() time.Duration {
	// Create or overwrite the file.
	f, err := os.Create(filename)
	if err != nil {
		panic(err)
	}
	defer f.Close() // Ensure the file is closed when the function ends.

	start := time.Now()
	for i := 0; i < iterations; i++ {
		// Each call to f.Write() is a direct request to the operating system.
		_, err := f.Write([]byte(line))
		if err != nil {
			panic(err)
		}
	}
	return time.Since(start)
}

// bufferedWrite uses a bufio.Writer to write to an in-memory buffer first.
func bufferedWrite() time.Duration {
	f, err := os.Create(filename)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Wrap the file in a buffered writer.
	writer := bufio.NewWriter(f)

	start := time.Now()
	for i := 0; i < iterations; i++ {
		// writer.WriteString() is very fast; it just copies to a memory buffer.
		_, err := writer.WriteString(line)
		if err != nil {
			panic(err)
		}
	}

	// This is the crucial step! Flush() writes the data from the memory
	// buffer to the actual file on the disk.
	writer.Flush()

	return time.Since(start)
}

func main() {
	unbufferedDuration := unbufferedWrite()
	fmt.Printf("Unbuffered write took: %s\n", unbufferedDuration)

	bufferedDuration := bufferedWrite()
	fmt.Printf("Buffered write took:   %s\n", bufferedDuration)

	// Clean up the created file.
	os.Remove(filename)
}