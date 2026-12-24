// Package release is the release of Checks (CK5). merge.go is CK5.1, the run `se release-run`:
// it merges the committed default branch into the release branch with no checkout, so the person's branch, files and
// uncommitted work stay as they are (F15.a). The result goes into release/status.
// Nothing is pushed: the push comes at the confirmed release (DEC-U82).
package release

import (
	"fmt"
	"se/internal/sentinel/sentinelname"
	"strings"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// The names of the instance checks in the wiring.
const (
	Instance     = sentinelname.ModuleName
	StartName    = "release/start"
	StatusName   = "release/status"
	SettingsName = "settings/effective"
)

// BranchKey is the setting of the release branch; DefaultBranch is its default.
const (
	BranchKey     = "release.branch"
	DefaultBranch = "release"
)

// RunCommand is the hidden command of SE that runs the merge: `se release-run`.
const RunCommand = "release-run"

// link is where the rules of the release merge are written.
const link = "ch7/i2/packages/CK5.1.md"

// refusal gives a Q5 refusal (DEC-U81).
func refusal(id errid.ID, cause, expectation, remedy string) *msg.Refusal {
	return msg.Refuse(id, cause, expectation, remedy).See(link)
}

// Git is what the run needs of the version-control port.
type Git interface {
	DefaultBranch() (branch, remote string, err error)
	MergeInto(branch, into, message string, trailers sio.Trailers) (id string, conflicts []string, err error)
}

// Branch gives the release branch: release.branch from the project or the default, never a chat's (Q9).
func Branch(p sio.HubPort) (string, error) {
	v, err := p.Read(SettingsName)
	if err != nil {
		return "", err
	}
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok || s.Key != BranchKey || (s.Source != "project" && s.Source != "default") {
			continue
		}
		if b, ok := s.Value.(string); ok && b != "" {
			return b, nil
		}
	}
	return DefaultBranch, nil
}

// write writes release/status with the phase ("" for none), the passes and the fails.
func write(p sio.HubPort, phase string, passes, fails []string) error {
	values := map[string]any{"passes": toAny(passes), "fails": toAny(fails)}
	if phase != "" {
		values["phase"] = phase
	}
	return p.Write(StatusName, &msg.State{Type: "state", V: msg.Version("state"), Kind: "release",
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
		return refusal(errid.VcDefaultNone, "no default branch: "+err.Error(),
			"the repository names its default branch", "git config init.defaultBranch <branch>, then se release")
	}
	rel, err := Branch(p)
	if err != nil {
		return refusal(errid.ReleaseMergeFailed, "the settings that name the release branch cannot be read: "+err.Error(), "the settings say which branch takes "+main, "run se release again")
	}
	_, conflicts, err := g.MergeInto(main, rel, "Merge "+main+" into "+rel, nil)
	switch {
	case len(conflicts) > 0:
		cause := fmt.Sprintf("merge conflict between %s and %s in %s", main, rel, strings.Join(conflicts, ", "))
		remedy := "merge " + main + " into " + rel + " by hand, then se release"
		if werr := write(p, "", nil, []string{cause + ": " + remedy}); werr != nil {
			return werr
		}
		r := refusal(errid.VcConflict, cause, rel+" takes "+main+" without a conflict", remedy)
		r.Detail = map[string]any{"conflicts": conflicts}
		return r
	case err != nil:
		cause := "the merge of " + main + " into " + rel + " failed: " + err.Error()
		_ = write(p, "", nil, []string{cause + ": run se release again"})
		return refusal(errid.ReleaseMergeFailed, cause, rel+" takes "+main, "run se release again")
	}
	return write(p, "merged", []string{"merge of " + main + " into " + rel}, nil)
}
