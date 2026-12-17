package templates

// This file checks the outputs of the steps (PS2.2, F8.f, row 8.12): a step that is done has an output at each path
// it owns, and each output item has the step's template. Its findings go to findings/process, which has one writer,
// ProcessReporter.

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
)

// ProcessFindings is the value of the process findings.
const ProcessFindings = "findings/process"

// The rules of the output check. Both have the severity warning (contracts.cue, findings/process).
const (
	RuleOutputMissing  = "step.output-missing"
	RuleOutputTemplate = "step.output-template"
)

// done tells whether a step state means the step is finished: a green step or a passed gate.
func done(state string) bool { return state == "green" || state == "passed" }

// Outputs gives the findings of the outputs of the finished steps, sorted by id. states gives each use's state by
// its id (contracts.cue #Step); a use with no state is not checked. files maps each path that exists to the template
// name of its item ("" for a file that is no item); the caller gives the index and the other files the steps own.
func Outputs(uses []process.Use, states map[string]string, files map[string]string) []msg.Finding {
	paths := slices.Sorted(mapKeys(files))
	var out []msg.Finding
	for _, u := range uses {
		if !done(states[u.ID]) {
			continue
		}
		var missing []string
		for _, own := range u.Owns {
			if len(under(paths, own)) == 0 {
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
		for _, own := range u.Owns {
			for _, p := range under(paths, own) {
				got := NameOf(files[p])
				if !strings.HasSuffix(p, ".md") || key(got) == key(u.Template) {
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
					Remedy:      "set template: " + strings.ToLower(u.Template) + " in " + p + ", or move the file out of " + own,
					Link:        "se help " + RuleOutputTemplate})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// under gives the sorted paths at an owned path: the path itself, or each path in it for a folder ("docs/b/").
func under(paths []string, own string) []string {
	if !strings.HasSuffix(own, "/") {
		if _, ok := slices.BinarySearch(paths, own); ok {
			return []string{own}
		}
		return nil
	}
	var out []string
	for i, _ := slices.BinarySearch(paths, own); i < len(paths) && strings.HasPrefix(paths[i], own); i++ {
		out = append(out, paths[i])
	}
	return out
}

// ProcessReporter is the one writer of findings/process. It holds the findings in parts (the outputs here; PS2.3
// adds the versions out of date) and writes their union, sorted by id, when the union changed. It writes nothing
// before the first Set: until then the hub gives the default, unknown. Its calls are safe at the same time.
type ProcessReporter struct {
	port sio.HubPort

	mu    sync.Mutex
	parts map[string][]msg.Finding
	last  string // the union of the last write, as JSON; "" before the first write
}

// NewProcessReporter gives the writer of findings/process on the port of the instance process.
func NewProcessReporter(p sio.HubPort) *ProcessReporter {
	return &ProcessReporter{port: p, parts: map[string][]msg.Finding{}}
}

// Set replaces a part and writes the value when the union changed. A failed write is written again at the next Set.
func (r *ProcessReporter) Set(part string, fs []msg.Finding) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.parts[part] = slices.Clone(fs)
	byID := map[string]msg.Finding{}
	for _, p := range slices.Sorted(mapKeys(r.parts)) {
		for _, f := range r.parts[p] {
			if _, ok := byID[f.ID]; !ok {
				byID[f.ID] = f
			}
		}
	}
	ms := make([]msg.Message, 0, len(byID))
	for _, id := range slices.Sorted(mapKeys(byID)) {
		f := byID[id]
		ms = append(ms, &f)
	}
	b, err := json.Marshal(ms)
	if err != nil {
		return err
	}
	if r.last == string(b) {
		return nil
	}
	if err := r.port.Write(ProcessFindings, ms...); err != nil {
		return err
	}
	r.last = string(b)
	return nil
}
