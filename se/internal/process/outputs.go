package process

import (
	"path"
	"slices"
	"sort"
	"strings"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/work/output"
	wstate "se/internal/work/state"
)

// This file checks the outputs of the steps (PS2.2, F8.f): a step that is done has an output at each path it owns, and
// each Markdown file there is made from the step's template, as the gate of the documents says it (SET1.6). What the fields of
// an output must hold is the gate's check of each item (findings/items).

// Findings is the value of the process findings.
const Findings = "findings/process"

// The rules of the output check. Both have the severity warning (contracts.cue, findings/process).
const (
	RuleOutputMissing  = string(errid.StepOutputMissing)
	RuleOutputTemplate = string(errid.StepOutputTemplate)
)

// MadeFrom asks the gate which template the file at p is made from, "" for none, and whether that is the template want or
// one that starts from it. ok is true too when the gate has no template want: then it can judge nothing.
type MadeFrom func(p, want string) (got string, ok bool)

// Done tells whether a state means the step is finished: a green step or a passed gate.
func Done(state string) bool { return state == wstate.Green || state == "passed" }

// Outputs gives the findings of the outputs of the finished steps, sorted by id. states gives each use's state by its id
// (work/state); a use with no state is not checked. f reaches the files of the project.
func Outputs(uses []Use, states map[string]string, f sio.Files, made MadeFrom) []msg.Finding {
	var out []msg.Finding
	for _, u := range uses {
		if !Done(states[u.ID]) {
			continue
		}
		var missing []string
		for _, own := range u.Owns {
			if !some(f, own) {
				missing = append(missing, own)
			}
		}
		if len(missing) > 0 {
			out = append(out, msg.Finding{ID: RuleOutputMissing + "@" + u.ID, Rule: RuleOutputMissing,
				Severity: "warning", Step: u.ID,
				Cause:       "step " + u.ID + " is " + states[u.ID] + ", but nothing is at the paths it owns: " + strings.Join(missing, ", "),
				Expectation: "a finished step has an output at each path it owns",
				Remedy:      "write " + strings.Join(missing, ", ") + ", or start step " + u.ID + " again",
				Link:        "se help " + RuleOutputMissing})
		}
		if u.Template == "" {
			continue
		}
		var files []string
		for _, own := range u.Owns {
			visit(f, own, func(p string) bool {
				if strings.HasSuffix(p, ".md") && !slices.Contains(files, p) {
					files = append(files, p)
				}
				return true
			})
		}
		for _, p := range files {
			got, ok := made(p, u.Template)
			if ok {
				continue
			}
			has := "the template " + got
			if got == "" {
				has = "no template"
			}
			out = append(out, msg.Finding{ID: RuleOutputTemplate + "@" + u.ID + "#" + p, Rule: RuleOutputTemplate,
				Severity: "warning", Step: u.ID, Path: p,
				Cause:       "the output " + p + " of step " + u.ID + " has " + has + "; the step makes " + u.Template + " items",
				Expectation: "each output of a step has the step's template",
				Remedy:      "set template: " + strings.ToLower(u.Template) + " in " + p + ", or move the file out of " + wstate.OwnerOf(u.Owns, p),
				Link:        "se help " + RuleOutputTemplate})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// some says whether a file is at the owned path.
func some(f sio.Files, own string) bool {
	found := false
	visit(f, own, func(string) bool { found = true; return false })
	return found
}

// visit gives each file at an owned path to see, until see says false: the path itself, each file below a folder ("docs/"),
// or each file with an ending at the top ("*.go"). It leaves out the folders that a build makes.
func visit(f sio.Files, own string, see func(p string) bool) bool {
	dir, folder := strings.CutSuffix(own, "/")
	if strings.HasPrefix(own, "*") {
		dir, folder = ".", true
	}
	if !folder {
		if _, err := f.Read(own); err != nil {
			return visit(f, own+"/", see) // an owned folder that is written without its "/"; no file, no folder: nothing
		}
		return see(own)
	}
	names, err := f.List(dir)
	if err != nil {
		return true
	}
	slices.Sort(names)
	for _, n := range names {
		p := path.Join(dir, path.Base(n))
		switch {
		case slices.Contains(output.Junk(), path.Base(n)):
		case strings.HasPrefix(own, "*"):
			if wstate.OwnerOf([]string{own}, p) == "" {
				continue
			}
			if !see(p) {
				return false
			}
		default:
			if !visit(f, p, see) {
				return false
			}
		}
	}
	return true
}
