// Package release is the release of Checks (CK5). merge.go is CK5.1: `se release` answers at once and starts the
// run in the background; the run merges the committed default branch into the release branch with no checkout, so
// the person's branch, files and uncommitted work stay as they are (F15.a). The result goes into release/status.
// Nothing is pushed: the push comes at the confirmed release (DEC-U82).
package release

import (
	"fmt"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// The names of the instance checks in wiring.yaml.
const (
	Instance     = "checks"
	StartName    = "release/start"
	StatusName   = "release/status"
	SettingsName = "settings/effective"
)

// BranchKey is the setting of the release branch; DefaultBranch is its default.
const (
	BranchKey     = "release.branch"
	DefaultBranch = "release"
)

// RunCommand is the hidden command of SE that runs the merge in the background: `se release-run`.
const RunCommand = "release-run"

// running says whether a release runs in the phase: a second start is refused (R4).
func running(phase string) bool { return phase == "merged" || phase == "suite running" }

// link is where the rules of the release merge are written.
const link = "ch7/i2/packages/CK5.1.md"

// refusal gives a Q5 refusal with its ID in detail.id (DEC-U81).
func refusal(id, cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{Cause: cause, Expectation: expectation, Remedy: remedy, Link: link,
		Detail: map[string]any{"id": id}}
}

// Git is what the run needs of the version-control port.
type Git interface {
	DefaultBranch() (branch, remote string, err error)
	MergeInto(branch, into, message string, trailers sio.Trailers) (id string, conflicts []string, err error)
}

// Starter answers release/start. Detach starts SE in the background (Programs.Detach).
type Starter struct {
	Detach func(args []string) error
}

// Serve answers release/start on the port of the instance checks until stop.
func (s Starter) Serve(p sio.HubPort) (stop func(), err error) {
	return p.Answer(StartName, func(ask msg.Message) ([]msg.Message, error) { return s.Ask(p, ask) })
}

// Ask checks the ask and the phase, starts the run in the background and answers at once.
func (s Starter) Ask(p sio.HubPort, ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok || (r.Kind != "" && r.Kind != StartName) {
		return nil, refusal("release.bad-ask", "the ask is not a request of "+StartName,
			"Checks answers "+StartName+" here", "ask the element that answers it")
	}
	for k := range r.Args {
		return nil, refusal("release.bad-ask", StartName+" takes no arg "+k, "se release takes no arguments",
			"leave out "+k)
	}
	v, err := p.Read(StatusName)
	if err != nil {
		return nil, err
	}
	phase, err := ReadPhase(v)
	if err != nil {
		return nil, err
	}
	if running(phase) {
		return nil, refusal("release.running", "a release is running (phase "+phase+")",
			"one release at a time", "wait for release/status, then se release again")
	}
	if err := s.Detach([]string{RunCommand}); err != nil {
		return nil, refusal("release.no-start", "the release could not start: "+err.Error(),
			"SE starts the release merge in the background", "run se release again; if it fails again, run se release-run")
	}
	return []msg.Message{&msg.Answer{Stamp: msg.Stamp{Type: "answer", V: msg.Version("answer")},
		Text: "release started; see release/status"}}, nil
}

// ReadPhase gives the phase of a release/status value, "" for none. A state of a newer major version, or of
// another kind, is refused with Q5.
func ReadPhase(v sio.Value) (string, error) {
	if len(v.Messages) == 0 {
		return "", nil
	}
	s, ok := v.Messages[0].(*msg.State)
	if !ok || s.Kind != "release" {
		return "", refusal("release.bad-status", "release/status holds no release state",
			"release/status is a state of kind release", "start se release again; the hub resets the value")
	}
	if s.V > msg.Version("state") {
		return "", refusal("release.newer-status", fmt.Sprintf("release/status is a state of version %d", s.V),
			fmt.Sprintf("this se reads state version %d", msg.Version("state")), "update se on this machine")
	}
	phase, _ := s.Values["phase"].(string)
	return phase, nil
}

// Branch gives the release branch: release.branch from the project or the default, never a chat's (Q9).
func Branch(p sio.HubPort) string {
	v, err := p.Read(SettingsName)
	if err != nil {
		return DefaultBranch
	}
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok || s.Key != BranchKey || (s.Origin != "project" && s.Origin != "default") {
			continue
		}
		if b, ok := s.Value.(string); ok && b != "" {
			return b
		}
	}
	return DefaultBranch
}

// write writes release/status with the phase ("" for none), the passes and the fails.
func write(p sio.HubPort, phase string, passes, fails []string) error {
	values := map[string]any{"passes": toAny(passes), "fails": toAny(fails)}
	if phase != "" {
		values["phase"] = phase
	}
	return p.Write(StatusName, &msg.State{Stamp: msg.Stamp{Type: "state", V: msg.Version("state")}, Kind: "release",
		Values: values})
}

func toAny(ss []string) []any {
	out := make([]any, 0, len(ss))
	for _, s := range ss {
		out = append(out, s)
	}
	return out
}

// Run is `se release-run`: it merges the committed default branch into the release branch with no checkout and
// writes release/status. At the first release the release branch starts from the default branch. A conflict
// leaves the release branch as it was and writes the fail with its remedy.
func Run(p sio.HubPort, g Git) error {
	main, _, err := g.DefaultBranch()
	if err != nil {
		f := "no default branch: " + err.Error() + ": name it with git config init.defaultBranch <branch>, then se release"
		_ = write(p, "", nil, []string{f})
		return refusal("release.no-default-branch", "no default branch: "+err.Error(),
			"the repository names its default branch", "git config init.defaultBranch <branch>, then se release")
	}
	rel := Branch(p)
	_, conflicts, err := g.MergeInto(main, rel, "Merge "+main+" into "+rel, nil)
	switch {
	case len(conflicts) > 0:
		cause := fmt.Sprintf("merge conflict between %s and %s in %s", main, rel, strings.Join(conflicts, ", "))
		remedy := "merge " + main + " into " + rel + " by hand, then se release"
		if werr := write(p, "", nil, []string{cause + ": " + remedy}); werr != nil {
			return werr
		}
		r := refusal("release.conflict", cause, rel+" takes "+main+" without a conflict", remedy)
		r.Detail["conflicts"] = conflicts
		return r
	case err != nil:
		cause := "the merge of " + main + " into " + rel + " failed: " + err.Error()
		_ = write(p, "", nil, []string{cause + ": run se release again"})
		return refusal("release.merge-failed", cause, rel+" takes "+main, "run se release again")
	}
	return write(p, "merged", []string{"merge of " + main + " into " + rel}, nil)
}
