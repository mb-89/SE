// serves: F60

// Command call-listener is a side tool of SE (F60, Story 15): it lets your dictation app hear both sides of a call, so that
// an agent can follow it. It is for Windows alone. It writes no file, opens no connection and changes no audio setting.
package main

import (
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func main() {
	breaks := make(chan struct{})
	pressed := make(chan os.Signal, 1)
	signal.Notify(pressed, os.Interrupt, syscall.SIGTERM) // Windows sends the second when the window closes
	go func() { <-pressed; close(breaks) }()
	os.Exit(run(machine{goos: runtime.GOOS, stdin: os.Stdin, open: open, station: place{}, breaks: breaks, ticks: func() (<-chan time.Time, func()) {
		t := time.NewTicker(turn)
		return t.C, t.Stop
	}}, os.Args[1:], os.Stdout, os.Stderr))
}
