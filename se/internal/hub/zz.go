package hub

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var zzMu sync.Mutex

// ZZ notes the stage name for the diagnosis.
func ZZ(name string) {
	p := os.Getenv("SE_DIAG")
	if p == "" {
		return
	}
	zzMu.Lock()
	defer zzMu.Unlock()
	f, err := os.OpenFile(p+"-stages", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		_, _ = fmt.Fprintln(f, name, time.Now().UnixNano())
		_ = f.Close()
	}
}
