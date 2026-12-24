package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"

	"se/internal/hub"
)

func main() {
	n, _ := strconv.Atoi(os.Args[2])
	hub.Stress(os.Args[1], time.Duration(n)*time.Second)
	time.Sleep(3 * time.Second)
	fmt.Println("goroutines left", runtime.NumGoroutine())
	if len(os.Args) > 3 {
		b := make([]byte, 1<<20)
		fmt.Println(string(b[:runtime.Stack(b, true)]))
	}
}
