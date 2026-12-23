// Command endpoints is a test module of HUB1.4 (S18) that serves its names as endpoints: it answers each ask with its module, version, process and
// workspace; it crashes on "crash" and hangs on "hang". The door suite builds it.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"se/internal/module"
)

func main() {
	os.Exit(module.Main([]string{"echo/ask"}, func(ws, name string, ask []byte) []byte {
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
