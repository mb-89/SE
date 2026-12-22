// Package doors holds what the agent binding does at the harness's doors (AB4). compact.go restates the session's
// state after a compaction or a resume (AB4.3, DEC-7b, F4.c).
package doors

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	sio "se/internal/io"
	"se/internal/msg"
	wstate "se/internal/work/state"
)

// rule is the restate rule: what is picked, the order, the caps and the words (D3). Go holds none of them.
//
//go:embed restate.cue
var rule string

// The hub values the restate reads, through the agent instance's ports status and findings (D2).
const stateName = "work/state"

// findingNames gives the findings value of the agent's port findings: the family, every writer present (MOD1 D13).
func findingNames() []string { return []string{"findings/*"} }

// Restate gives the lines of SE's state for the session start after a compaction (source compact) or a resume
// (source resume), for the package pkg (SE_PACKAGE, may be empty). clock says how old Q is; nil: nobody says it. An error
// is a port error only.
func Restate(p sio.HubPort, source, pkg string, clock interface{ Now() time.Time }) ([]string, error) {
	in := map[string]any{"source": source, "package": pkg, "known": false}
	v, err := p.Read(stateName)
	if err != nil {
		return nil, err
	}
	if v.Provided && len(v.Messages) == 1 {
		in["known"] = true
		in["state"] = v.Messages[0]
		if s, ok := v.Messages[0].(*msg.State); ok && clock != nil {
			in["age"], _ = wstate.QueueAge(s, clock.Now())
		}
	}
	picked, err := severities([]byte(rule))
	if err != nil {
		return nil, err
	}
	findings := []any{}
	for _, name := range findingNames() {
		v, err := p.Read(name)
		if err != nil {
			return nil, err
		}
		if wstate.Settled(v) {
			in["known"] = true
		}
		for _, m := range v.Messages {
			if f, ok := m.(*msg.Finding); ok {
				in["known"] = true
				if _, ok := picked[f.Severity]; ok {
					findings = append(findings, m)
				}
			}
		}
	}
	in["findings"] = findings
	return Rule([]byte(rule), in)
}

// severities gives the severities that the restate rule picks.
func severities(rule []byte) (map[string]int, error) {
	var out map[string]int
	if err := cuecontext.New().CompileBytes(rule).LookupPath(cue.ParsePath("severities")).Decode(&out); err != nil {
		return nil, fmt.Errorf("restate.cue: %w", err)
	}
	return out, nil
}

// Rule gives the lines of the restate rule for in, the JSON input of restate.cue (its field in).
func Rule(rule []byte, in any) ([]string, error) {
	b, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	ctx := cuecontext.New()
	r := ctx.CompileBytes(rule, cue.Filename("restate.cue"))
	if r.Err() != nil {
		return nil, fmt.Errorf("restate.cue: %w", r.Err())
	}
	data := ctx.CompileBytes(b, cue.Filename("in.json"))
	if data.Err() != nil {
		return nil, data.Err()
	}
	out := r.FillPath(cue.ParsePath("in"), data).LookupPath(cue.ParsePath("out.lines"))
	var lines []string
	if err := out.Decode(&lines); err != nil {
		return nil, fmt.Errorf("restate.cue: %w", err)
	}
	return lines, nil
}
