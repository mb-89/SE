package programs

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// Name is the request the Runner answers.
const Name = "programs/run"

// logName is the request a run is logged with.
const logName = "log/append"

// RunList gives the programs of programs/run (contracts.cue, assume): no shell, and no program another I/O module
// owns (git is the version control door's).
func RunList() []string { return []string{"go", "vale", "git-cliff"} }

// Runner is the Programs element: it answers programs/run with a run of the door and logs each run (PR1 P1).
type Runner struct {
	door sio.Programs
	port sio.HubPort
}

// NewRunner gives the element on the door. The door's own list should be RunList (Real{List: RunList()}); the
// element refuses any other program before the door sees it.
func NewRunner(door sio.Programs) *Runner { return &Runner{door: door} }

// Serve answers programs/run on the port of the instance programs until stop. The port also logs each run.
func (r *Runner) Serve(p sio.HubPort) (stop func(), err error) {
	r.port = p
	return p.Answer(Name, r.Run)
}

// RunRaw reads the ask strictly from JSON, as the hub does, and runs it. A newer version, an unknown field or
// another type is refused with Q5 before anything runs.
func (r *Runner) RunRaw(data []byte) ([]msg.Message, error) {
	var q msg.Request
	if err := msg.DecodeInto(data, &q); err != nil {
		return nil, err
	}
	return r.Run(&q)
}

// refusal is a Q5 refusal of programs/run, with the ID of the error that module.yaml declares.
func refusal(id, cause, remedy string) *msg.Refusal {
	return &msg.Refusal{ID: id, Cause: cause, Remedy: remedy,
		Expectation: "args {program: one of " + strings.Join(RunList(), ", ") + ", args: a list of strings}"}
}

// Run runs the program of the ask and answers its output: stdout, then stderr. A non-zero exit is an answer
// (P7). An ask outside assume, a missing program and a refused one are Q5 refusals, and nothing runs.
func (r *Runner) Run(ask msg.Message) ([]msg.Message, error) {
	q, ok := ask.(*msg.Request)
	if !ok {
		return nil, refusal("programs.ask.invalid", fmt.Sprintf("programs/run got a %s message", msg.NameOf(ask)), "send a request")
	}
	if want := msg.Version("request"); q.V != 0 && q.V != want {
		return nil, &msg.Refusal{ID: "programs.ask.newer", Cause: fmt.Sprintf("request v%d is not the version this se reads (v%d)", q.V, want),
			Expectation: fmt.Sprintf("request with v %d", want),
			Remedy:      "update se on this machine, so that every process on the hub reads the same versions"}
	}
	program, args, err := within(q.Args)
	if err != nil {
		return nil, err
	}
	res, err := r.door.Run(program, args, "")
	if err != nil {
		var ref *sio.Refused
		remedy := "run the program by hand to see why it does not start"
		if errors.As(err, &ref) {
			remedy = "see the cause"
		}
		if strings.Contains(err.Error(), "remedy: ") {
			remedy = err.Error()[strings.Index(err.Error(), "remedy: ")+len("remedy: "):]
		}
		return nil, refusal("programs.run.failed", "programs/run could not run "+program+": "+err.Error(), remedy)
	}
	a := &msg.Answer{Text: res.Stdout + res.Stderr}
	if err := r.log(q.Session, Line(program, args)); err != nil { // the program ran: answer, and say the log lost it
		a.Lines = []string{"the run was not logged: " + err.Error()}
	}
	return []msg.Message{a}, nil
}

// within checks the ask's args against assume: close({program: one of RunList, args: [...string]}).
func within(a map[string]any) (string, []string, error) {
	for k := range a {
		if k != "program" && k != "args" {
			return "", nil, refusal("programs.ask.invalid", "the ask of programs/run has the key "+k+" beside program and args",
				"send only program and args")
		}
	}
	program, _ := a["program"].(string)
	if !slices.Contains(RunList(), program) {
		return "", nil, refusal("programs.ask.invalid", fmt.Sprintf("the program %q is not one programs/run runs; git is the version control door's, "+
			"and no shell runs", a["program"]), "ask for go, vale or git-cliff, or ask the module that owns "+
			"the program")
	}
	var args []string
	switch l := a["args"].(type) {
	case nil:
	case []string:
		args = l
	case []any:
		for i, v := range l {
			s, ok := v.(string)
			if !ok {
				return "", nil, refusal("programs.ask.invalid", fmt.Sprintf("argument %d of the program %s is %v, not a string", i+1,
					program, v), "send each argument as a string")
			}
			args = append(args, s)
		}
	default:
		return "", nil, refusal("programs.ask.invalid", fmt.Sprintf("the args of the program %s are %v, not a list", program, l),
			"send args as a list of strings, one per argument; no shell splits them")
	}
	if err := checkArgs(program, args); err != nil {
		return "", nil, refusal("programs.ask.invalid", err.Error(), "leave the NUL byte out of the program's arguments")
	}
	return program, args, nil
}

// log appends the run to the session's log. An ask with no session logs nothing (P8). A run without a port (a
// test of Run alone) logs nothing.
func (r *Runner) log(session, line string) error {
	if session == "" || r.port == nil {
		return nil
	}
	_, err := r.port.Call(logName, &msg.Log{Session: session, Kind: "operation", Text: line})
	return err
}
