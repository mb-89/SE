// Package module is the module SDK (HUB1.4, DEC-U46): the code a module program runs to join the hub. A module
// takes the lock of its version, connects to its own account with the token the hub gives it, serves its names
// as the endpoints of one service, and says hello to the hub. It ends when its connection closes. The hub is the
// only path to a module: the module reaches no workspace account.
package module

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// The module's fixed names.
const (
	// Protocol is the version of the start handshake. The hub stops a module that says another one.
	Protocol = 1
	// HelloSubject is the subject of the start handshake in the module account.
	HelloSubject = "hub.hello"
	// ExitHeld is the exit code of a module whose version lock another copy holds. It is no fault.
	ExitHeld = 4
	// ExitNoHub is the exit code of a module that cannot join the hub.
	ExitNoHub = 3
)

// The variables the hub gives a module program.
const (
	NameEnv    = "SE_MODULE"         // the module's name
	VersionEnv = "SE_MODULE_VERSION" // its version, as the install record has it
	TokenEnv   = "SE_MODULE_TOKEN"   // the token of its account
	URLEnv     = "SE_MODULE_URL"     // where the hub listens
	LocksEnv   = "SE_MODULE_LOCKS"   // the folder of the version locks
)

// Hello is the message on HelloSubject: the module says which protocol, module, version and names it serves.
type Hello struct {
	Protocol int      `json:"protocol"`
	Module   string   `json:"module"`
	Version  string   `json:"version"`
	Names    []string `json:"names"`
	Pid      int      `json:"pid"`
}

// Handler answers the ask of workspace on the standard name name. It gives the reply (a msg.Reply as JSON).
type Handler func(workspace, name string, ask []byte) []byte

// Endpoints is the module's connection to its account.
type Endpoints interface {
	// Add serves subject (with a wildcard for the workspace) as the endpoint name; fn gets the subject of each ask.
	Add(name, subject string, fn func(subject string, data []byte) []byte) error
	Publish(subject string, data []byte) error
	// Closed is closed when the connection ends.
	Closed() <-chan struct{}
}

// Sys is what Run needs of the machine: the variables, the lock, the dial and the process id.
type Sys struct {
	Env     map[string]string
	TryLock func(path string) (unlock func(), held bool, err error)
	// Dial connects to the hub at url with token, as the service service of version version.
	Dial func(url, token, service, version string) (Endpoints, error)
	Pid  int
}

// Subject gives the subject on which the hub forwards an ask of workspace on name to a module:
// mod.<workspace>.<name>, with / as a dot.
func Subject(workspace, name string) string {
	return "mod." + workspace + "." + strings.Replace(name, "/", ".", 1)
}

// Service gives the name of a module's service: se-<module>.
func Service(module string) string { return "se-" + module }

// LockPath gives the path of the version lock of module in the folder dir: <module>@<version>.lock.
func LockPath(dir, module, version string) string {
	return filepath.Join(dir, module+"@"+strings.NewReplacer("/", "_", `\`, "_").Replace(version)+".lock")
}

// Run is a module program's main: lock, join, serve, say hello, and wait for the end of the connection. It gives
// the exit code: 0 when the connection ended, ExitHeld when another copy holds the lock.
func Run(s Sys, names []string, handle Handler) int {
	return 0
}

// Serve adds an endpoint mod.*.<name> for each name and then says hello h on HelloSubject.
func Serve(e Endpoints, h Hello, handle Handler) error {
	return nil
}

// mustJSON gives v as JSON; v is a plain struct.
func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
