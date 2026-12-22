package main

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

func init() {
	if p := os.Getenv("SE_DIAG"); p != "" {
		var a, b, c, d windows.Filetime
		_ = windows.GetProcessTimes(windows.CurrentProcess(), &a, &b, &c, &d)
		_ = os.WriteFile(p+"-"+os.Args[len(os.Args)-1], []byte(fmt.Sprintf("%d %d", a.Nanoseconds(), time.Now().UnixNano())), 0o600)
	}
}
