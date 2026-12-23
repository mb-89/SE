package app

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"se/internal/process"
	processfiles "se/process"
)

// TestMain runs the tests of the package. They share the full process of SE, which a program loads once: a test that changed it
// would change it for the others.
func TestMain(m *testing.M) {
	full := func() string {
		p, _ := process.Load(processfiles.Full)
		b, _ := json.Marshal(p.Uses())
		return string(b)
	}
	was := full()
	code := m.Run()
	if full() != was {
		fmt.Println("a test of this package changed the full process, which all share; remedy: change a copy of it")
		code = 1
	}
	os.Exit(code)
}
