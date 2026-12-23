// serves: F60

// Command call-listener is a side tool of SE (F60, Story 15): it lets your dictation app hear both sides of a call, so that
// an agent can follow it. It is for Windows alone. It writes no file, opens no connection and changes no audio setting.
package main

import (
	"os"
	"runtime"
)

func main() {
	os.Exit(run(runtime.GOOS, os.Args[1:], open, os.Stdout, os.Stderr))
}
