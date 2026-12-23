package programs

import "path/filepath"

// The programs of SE stand in one folder (MOD2): se, which sends each command to the hub; se-hub, the hub; se-modules, the
// module host, which runs the parts of the modules and the commands; and se-hook, which hands over an event of the harness.

// Beside gives the path of SE's program name beside the program at path.
func Beside(path, name string) string { return filepath.Join(filepath.Dir(path), Real{}.File(name)) }

// HubOf gives the program of the hub for the program of SE at path.
func HubOf(path string) string { return Beside(path, "se-hub") }

// ModulesOf gives the program of the module host for the program of SE at path.
func ModulesOf(path string) string { return Beside(path, "se-modules") }

// SEOf gives the program se for the program of SE at path.
func SEOf(path string) string { return Beside(path, "se") }
