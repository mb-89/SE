package checks

import (
	"path"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/checks/finds"
	"se/internal/errid"
	"se/internal/sedoc"
	"se/std"
)

// ReleaseProblems is chk-106 (F44.d): each place where b, the record of a release at p, is not what its template allows.
// The version is the name of the file, which the template cannot see.
func ReleaseProblems(p string, b []byte) []finds.Finding {
	bad := func(cause, remedy string) []finds.Finding {
		return []finds.Finding{{Rule: string(errid.ReleaseRecordForm), Path: p, Line: 1, Cause: cause, Remedy: remedy}}
	}
	tp, err := sedoc.Load(std.FS, "release")
	if err != nil {
		return bad("the template of a release does not load ("+err.Error()+")", "install SE again")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return bad("the record is no YAML with fields", "restore "+p+" from Git")
	}
	top, inst, lines := doc.Content[0], map[string]any{}, map[string]int{}
	for i := 0; i+1 < len(top.Content); i += 2 {
		k, v := top.Content[i], top.Content[i+1]
		lines[k.Value] = k.Line
		inst[k.Value] = textsOf(v)
	}
	var out []finds.Finding
	for _, e := range tp.Check(inst, sedoc.Complete) {
		field, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
		out = append(out, finds.Finding{Rule: string(errid.ReleaseRecordForm), Path: p, Line: max(lines[field], 1),
			Cause: e.Path + " is " + e.Observed + "; the template allows " + e.Allowed, Remedy: e.Remedy})
	}
	name := strings.TrimSuffix(path.Base(p), path.Ext(p))
	if v, ok := inst["version"].(string); ok && v != name {
		out = append(out, finds.Finding{Rule: string(errid.ReleaseRecordForm), Path: p, Line: lines["version"],
			Cause: "the version is " + v + "; the file is named " + name, Remedy: "restore " + p + " from Git"})
	}
	return out
}

// textsOf gives the value of n with each scalar as the text that stands there, for YAML reads the version 1.0 as a number.
func textsOf(n *yaml.Node) any {
	switch n.Kind {
	case yaml.SequenceNode:
		out := []any{}
		for _, c := range n.Content {
			out = append(out, textsOf(c))
		}
		return out
	case yaml.MappingNode:
		out := map[string]any{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			out[n.Content[i].Value] = textsOf(n.Content[i+1])
		}
		return out
	}
	return n.Value
}
