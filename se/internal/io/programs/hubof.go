package programs

import "path/filepath"

// The program of the hub is se-hub, and that of the guard is se-guard, beside the program se (MOD2). A copy of SE that has none
// runs them in se.

// HubBeside gives the path of se-hub beside the program se.
func HubBeside(se string) string { return filepath.Join(filepath.Dir(se), Real{}.File("se-hub")) }

// SEBeside gives the path of se beside the program at path.
func SEBeside(path string) string { return filepath.Join(filepath.Dir(path), Real{}.File("se")) }

// HubOf gives the command that starts the hub of the program se.
func HubOf(se string) (exe string, args []string) {
	if core := HubBeside(se); StampOf(core) != "" {
		return core, nil
	}
	return se, []string{"hub"}
}

// GuardBeside gives the path of se-guard beside the program se.
func GuardBeside(se string) string { return filepath.Join(filepath.Dir(se), Real{}.File("se-guard")) }

// GuardOf gives the command that starts the guard of the program se; host is the command of se that runs parts.
func GuardOf(se, host string) (exe string, args []string) {
	if g := GuardBeside(se); StampOf(g) != "" {
		return g, nil
	}
	return se, []string{host}
}
