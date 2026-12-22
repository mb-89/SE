// Command echo is the test module of HUB1.4 (S18): it answers each ask with its module, version, process and
// workspace; it crashes on "crash" and hangs on "hang". Its arguments are the names it answers, else echo/ask. The door
// suite builds it.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"se/internal/module"
)

func main() {
	names := os.Args[1:]
	if len(names) == 0 {
		names = []string{"echo/ask"}
	}
	os.Exit(module.Main(names, func(ws, name string, ask []byte) []byte {
		switch string(ask) {
		case `"crash"`:
			fmt.Fprintln(os.Stderr, "echo crashed on request")
			os.Exit(2)
		case `"hang"`:
			select {}
		}
		b, _ := json.Marshal(map[string]string{"answer": os.Getenv(module.NameEnv) + " " +
			os.Getenv(module.VersionEnv) + " " + strconv.Itoa(os.Getpid()) + " " + ws + " " + string(ask)})
		return b
	}))
}
