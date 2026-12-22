// Package module is the module SDK (HUB1.4, DEC-U46): the code a module program runs to join the hub. A module
// takes the lock of its version, connects to its own account with the token the hub gives it, serves its names
// as the endpoints of one service, and says hello to the hub. It ends when its connection closes. The hub is the
// only path to a module: the module reaches no workspace account.
//
// A module is installed as a folder ~/.se/modules/<module> with its program and a module.yaml, whose program: row
// names the file, its version and the requests it answers:
//
//	template: manifest/1
//	element: echo
//	program: {file: echo-1.0.0, version: 1.0.0, names: [echo/ask]}
//
// The hub reads the folders at its start and again when one changed. It starts the program once, when the first project
// names the module in the components of its se.yaml. To install another version, write its program under a new name (a
// program that runs cannot be replaced on Windows) and replace the module.yaml last, in one step: the new version
// takes over once it serves, and the old one ends.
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
	VersionEnv = "SE_MODULE_VERSION" // its version, as the hub names it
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
	return join(s, func(e Endpoints, h Hello) (func(), error) {
		h.Names = names
		return nil, Serve(e, h, handle)
	})
}

// join takes the lock of the module's version, connects to its account and runs serve, which says hello h; then it
// waits for the end of the connection and runs the stop that serve gave, before the lock goes. It gives the exit
// code as Run does.
func join(s Sys, serve func(e Endpoints, h Hello) (stop func(), err error)) int {
	module, version := s.Env[NameEnv], s.Env[VersionEnv]
	unlock, held, err := s.TryLock(LockPath(s.Env[LocksEnv], module, version))
	if held {
		return ExitHeld
	}
	if err != nil {
		return ExitNoHub
	}
	defer unlock()
	e, err := s.Dial(s.Env[URLEnv], s.Env[TokenEnv], Service(module), version)
	if err != nil {
		return ExitNoHub
	}
	stop, err := serve(e, Hello{Protocol: Protocol, Module: module, Version: version, Pid: s.Pid})
	if stop != nil {
		defer stop()
	}
	if err != nil {
		return ExitNoHub
	}
	<-e.Closed()
	return 0
}

// Serve adds an endpoint mod.*.<name> for each name and then says hello h on HelloSubject.
func Serve(e Endpoints, h Hello, handle Handler) error {
	for _, name := range h.Names {
		n := name
		err := e.Add(strings.ReplaceAll(n, "/", "-"), Subject("*", n), func(subject string, data []byte) []byte {
			return handle(workspaceOf(subject), n, data)
		})
		if err != nil {
			return err
		}
	}
	return e.Publish(HelloSubject, mustJSON(h))
}

// workspaceOf gives the workspace part of a subject mod.<workspace>.<name>.
func workspaceOf(subject string) string {
	parts := strings.SplitN(subject, ".", 3)
	if len(parts) < 3 {
		return ""
	}
	return parts[1]
}

// mustJSON gives v as JSON; v is a plain struct.
func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
