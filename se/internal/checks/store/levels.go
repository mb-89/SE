package store

import (
	"errors"
	"maps"
	"slices"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/state"
)

// Severities are the severities of a finding (F10), the most severe first.
func Severities() []string { return []string{"critical", "error", "warning", "info"} }

// TreePath is the path of the notes that a check of the whole tree leaves in the open findings: one per rule that it left
// out, with the reason. The status counts them (tally.Part).
const TreePath = "the whole tree"

// ToolRule is SE's rule of a check tool that did not run (C05).
const ToolRule = string(errid.ToolMissing)

// FailRule is SE's rule of its own failure (C05, CR-7 G5; C43 use 4, F10): a command answered "se: critical". It is
// a warning (CR-11 K8), on the path "se <command>" ("se state"); the same command working again closes it (app.failed).
const FailRule = string(errid.SeFailed)

// Levels gives the default level of each rule, by its ID: each entry of the register that is not fixed (ER1.7). No rule is
// locked (C04): each has rule.<id>.level, for the person. A person's level replaces the reporter's severity.
func Levels() map[string]string {
	out := map[string]string{}
	for _, e := range register.Rules() {
		out[e.ID.String()] = e.Level
	}
	return out
}

// Level gives the severity of the rule id in force (C04), and false when the rule is off. reported is the
// severity its reporter gave, which stands unless the person set the rule's level; "" takes the level in force.
func Level(in state.Layers, id, reported string) (string, bool) {
	v, _ := in.Get(api.LevelKey(id))
	if v.Value == "off" {
		return "", false
	}
	if s, ok := v.Value.(string); ok && (reported == "" || v.Scope != "default") {
		if s == resolve.LevelBlock { // what it did not stop is a finding of the highest level
			s = "critical"
		}
		return s, true
	}
	return reported, true
}

// Settings are the settings E6 reads, with their defaults (C04).
func Settings() map[string]any {
	m := map[string]any{}
	for id, level := range Levels() {
		m[api.LevelKey(id)] = level
	}
	return m
}

// LevelsOf reads the settings of the project of x once. It gives a function that says the level of a rule in them
// (rule.<id>.level), else the given one, and false for off.
func LevelsOf(x sio.IO) func(rule, given string) (string, bool) {
	var v sio.Value
	if p, err := PortOf(x); err == nil && p != nil {
		if now, err := p.Read("settings/effective"); err == nil {
			v = now
		}
	}
	return func(rule, given string) (string, bool) { return api.LevelOf(v, rule, given) }
}

// KeptFile is one keep of the run: the findings of path p by the rules ids (nil: every rule).
type KeptFile struct {
	Path   string
	IDs    []string
	Shaped []msg.Finding
}

// RemedyOf gives the remedy of a refusal of the hub.
func RemedyOf(err error) string {
	var r *msg.Refusal
	if errors.As(err, &r) && r.Remedy != "" {
		return r.Remedy
	}
	return "run the command again; if it fails again, check that the hub runs"
}

// AtLevel gives those of fs whose rule is on, at the level in force in in.
func AtLevel(in state.Layers, fs []Finding) []Finding {
	out := []Finding{}
	for _, f := range fs {
		if severity, on := Level(in, f.Rule, ""); on {
			if f.Severity != "info" { // a prepared look waits for the person, and stops nothing on the way there
				f.Severity = severity
			}
			out = append(out, f)
		}
	}
	return out
}

// KeptGraph gives what to keep so that the rules ids have the findings now and no other: those of each file with an old or a new finding.
func KeptGraph(x sio.IO, ids []string, now []Finding) (out []KeptFile, err error) {
	o, err := OpenAt(x, ids[0]) // the rules of the graph share one set
	if err != nil {
		return nil, err
	}
	by := map[string][]Finding{}
	for _, f := range o.Findings {
		if slices.Contains(ids, f.Rule) {
			by[f.Path] = nil
		}
	}
	for _, f := range now {
		by[f.Path] = append(by[f.Path], f)
	}
	for _, p := range slices.Sorted(maps.Keys(by)) {
		shaped, err := ShapeAll(by[p])
		if err != nil {
			return nil, err
		}
		out = append(out, KeptFile{Path: p, IDs: ids, Shaped: shaped})
	}
	return out, nil
}

// KeepGraph keeps the findings now of the rules ids, and no other of them.
func KeepGraph(x sio.IO, ids []string, now []Finding) error {
	ks, err := KeptGraph(x, ids, now)
	if err != nil || len(ks) == 0 {
		return err
	}
	return KeepAll(x, ks, false)
}

// CodePath is the path of the one finding for all code of a project with no item.
const CodePath = "the code"

// NoItemHas is in the cause of chk-028 for a file that serves something, and names what nobody has beside it.
const NoItemHas = ", and no item has the ID"
