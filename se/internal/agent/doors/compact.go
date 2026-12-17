// Package doors holds what the agent binding does at the harness's doors (AB4). compact.go restates the session's
// state after a compaction or a resume (AB4.3, DEC-7b, F4.c).
package doors

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	sio "se/internal/io"
)

// rule is the restate rule: what is picked, the order, the caps and the words (D3). Go holds none of them.
//
//go:embed restate.cue
var rule string

// The hub values the restate reads, through the agent instance's ports status and findings (D2).
const stateName = "work/state"

// findingNames gives the findings values of the agent's port findings.
func findingNames() []string {
	return []string{"findings/checks", "findings/items", "findings/process", "findings/install"}
}

// Restate gives the lines of SE's state for the session start after a compaction (source compact) or a resume
// (source resume), for the package pkg (SE_PACKAGE, may be empty). An error is a port error only.
func Restate(p sio.HubPort, source, pkg string) ([]string, error) {
	in := map[string]any{"source": source, "package": pkg, "known": false}
	v, err := p.Read(stateName)
	if err != nil {
		return nil, err
	}
	if v.Provided && len(v.Messages) == 1 {
		in["known"] = true
		in["state"] = v.Messages[0]
	}
	findings := []any{}
	for _, name := range findingNames() {
		v, err := p.Read(name)
		if err != nil {
			return nil, err
		}
		if !v.Provided {
			continue
		}
		in["known"] = true
		for _, m := range v.Messages {
			findings = append(findings, m)
		}
	}
	in["findings"] = findings
	return Rule([]byte(rule), in)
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
