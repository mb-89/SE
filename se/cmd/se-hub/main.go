// Command se-hub is SE's core program (MOD1 D2, MOD1.9.1): the hub, the configuration, the catalog and the
// resolver. It names no module: it imports only the hub, the resolver, the catalog, the doors it needs and the
// modules' files. It runs the machine's hub daemon until a signal ends it or it stands idle. The modules' parts run
// in the module host, `se modules`, which it starts with the modules that have a part (MOD1.9.2).
package main

import (
	"os"
	"path/filepath"
	"runtime"

	"se/cmd/internal/start"
	"se/internal/resolve"
)

func main() { os.Exit(run(start.Environ())) }

// run serves the hub with no module part and gives the exit code.
func run(env map[string]string) int {
	doors := start.Doors()
	doors.ModuleHost = append([]string{hostProgram(start.Self()), "modules"}, resolve.BuiltinTable().Parts...)
	return start.Serve("se-hub", env, doors, nil)
}

// hostProgram gives the module host's program: the se binary beside se-hub.
func hostProgram(start string) string {
	name := "se"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(filepath.Dir(start), name)
}
