// Command reftask is the provisional reference task of the push-time spike: fixed CPU work and fixed small-file
// work, so a budget can scale with its time on another machine (Methods: Timing budgets).
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	start := time.Now()
	buf := make([]byte, 64<<10)
	sum := sha256.Sum256(buf)
	for i := 0; i < 42000; i++ { // CPU part
		copy(buf, sum[:])
		sum = sha256.Sum256(buf)
	}
	dir, err := os.MkdirTemp("", "reftask")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	for round := 0; round < 4; round++ { // small-file part: 2,000 writes and reads of 4 KiB
		for i := 0; i < 500; i++ {
			p := filepath.Join(dir, fmt.Sprintf("f%03d", i))
			if err := os.WriteFile(p, buf[:4096], 0o644); err != nil {
				panic(err)
			}
			if _, err := os.ReadFile(p); err != nil {
				panic(err)
			}
		}
	}
	fmt.Printf("reftask %.3f s %x\n", time.Since(start).Seconds(), sum[:4])
}
