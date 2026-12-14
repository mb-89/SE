package hub

// The module supervisor (HUB1.4, DEC-U46, DEC-U47). The hub starts every installed, enabled module of the install
// record when it starts, one process per module version per machine. It is the only path to a module: it answers
// each module name in each workspace account and forwards the ask to the module's own account.

import (
	"encoding/json"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// RecordFile is the install record of the components (S3), which the installer (IN1.8) writes.
const RecordFile = "components.json"

// Component is one entry of the install record.
type Component struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"` // the declared version, a plus and 8 hex of the program's SHA-256 (S4)
	Program      string   `json:"program"`
	Hub          bool     `json:"hub"` // the hub starts it; a side tool has false (S5)
	Names        []string `json:"names"`
	Dependencies []string `json:"dependencies"`
	Enabled      bool     `json:"enabled"`
}

// Record is the install record components.json.
type Record struct {
	Components []Component `json:"components"`
}

// ReadRecord decodes an install record strictly: an unknown field is an error.
func ReadRecord(b []byte) (Record, error) {
	return Record{}, nil
}

// VersionOf gives the version of a module program: its declared version, a plus and 8 hex of the SHA-256 of
// the program (S4).
func VersionOf(declared string, program []byte) string {
	return declared
}

// ModuleAccount gives the account of a module version (S7).
func ModuleAccount(module, version string) string {
	return "MOD_" + module + "_" + version
}

// Proc is a started module process.
type Proc interface {
	Kill()
}

// Procs is the port that starts module programs (S17): os/exec in the door, goroutines in the fake.
type Procs interface {
	// Start runs program with the variables env. exited is called once, when the process ends, with its exit
	// code and the last lines it wrote to its error stream.
	Start(program string, env map[string]string, exited func(code int, text string)) (Proc, error)
}

// SuperviseConfig is what the supervisor needs of the hub.
type SuperviseConfig struct {
	Clock sio.Clock
	Procs Procs
	// Dial gives the hub's own connection into account; it counts as no client.
	Dial func(account string) (Conn, error)
	// Grant lets token connect to account.
	Grant func(token, account string)
	// Read reads a workspace's own install record (S6).
	Read   func(path string) ([]byte, error)
	Record Record
	URL    string // where the hub listens, for the module programs
	Locks  string // the folder of the module version locks
}

// Supervisor runs the module processes of one hub.
type Supervisor struct {
	c SuperviseConfig
}

// NewSupervisor gives a supervisor that has started nothing yet.
func NewSupervisor(c SuperviseConfig) *Supervisor { return &Supervisor{c: c} }

// Start starts every enabled hub module of the install record (S5).
func (s *Supervisor) Start() {}

// Register answers the module names in workspace's account. modules is the folder of the workspace's own module
// builds, or "" (S6).
func (s *Supervisor) Register(workspace, account, modules string) error { return nil }

// Tick starts again the modules whose wait is over: a broken module after its minute, a held copy.
func (s *Supervisor) Tick() {}

// Stop stops every module and closes the hub's connections.
func (s *Supervisor) Stop() {}

// Faults gives the faults of a module version within the last minute.
func (s *Supervisor) Faults(module, version string) int { return 0 }

// idleWatch is the hub's idle stop (HUB1.1): only workspace connections count as clients (S14).
type idleWatch struct {
	idle time.Duration
	last time.Time
}

// done says whether the hub has stood idle long enough, given the users of its connections at now.
func (w *idleWatch) done(now time.Time, users []string) bool { return false }

// workspaceClients counts the workspace connections among users.
func workspaceClients(users []string) int { return len(users) }

// registered reads a register ask and its reply: the workspace, its own module folder and the token given.
func registered(ask, reply []byte) (workspace, modules, token string, ok bool) {
	var a struct {
		Workspace string `json:"workspace"`
		Modules   string `json:"modules"`
	}
	var r msg.Reply
	if json.Unmarshal(ask, &a) != nil || json.Unmarshal(reply, &r) != nil || r.Refused != nil {
		return "", "", "", false
	}
	token, _ = r.Answer.(string)
	return a.Workspace, a.Modules, token, token != ""
}

// The user names of the hub's connections that are no clients (S14).
const (
	hubUser    = "se-hub:" // the hub's own connection into an account
	moduleUser = "mod:"    // a module's connection to its account
)

// RecordEnv sets the path of the install record (tests); else the hub reads components.json of the installed SE.
const RecordEnv = "SE_COMPONENTS"
