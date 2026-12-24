package checks

import (
	"path"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/checks/store"
	"se/internal/errid"
	"se/internal/sedoc"
	"se/std"
)

// ReleaseProblems is chk-106 (F44.d): each place where b, the record of a release at p, is not what its template allows.
// The version is the name of the file, which the template cannot see.
func ReleaseProblems(p string, b []byte) (out []store.Finding) {
	add := func(line int, cause, remedy string) {
		out = append(out, store.Finding{Rule: string(errid.ReleaseRecordForm), Path: p, Line: max(line, 1), Cause: cause, Remedy: remedy})
	}
	tp, err := sedoc.Load(std.FS, "release")
	if err != nil {
		add(1, "the template of a release does not load ("+err.Error()+")", "install SE again")
		return out
	}
	var doc yaml.Node
	inst, lines := map[string]any{}, map[string]int{}
	if err = yaml.Unmarshal(b, &doc); err == nil {
		asTexts(&doc)
		err = doc.Decode(&inst)
	}
	if err != nil || len(doc.Content) == 0 {
		add(1, "the record is no YAML with fields", "restore "+p+" from Git")
		return out
	}
	for i := 0; i < len(doc.Content[0].Content); i += 2 { // a field, then its value
		lines[doc.Content[0].Content[i].Value] = doc.Content[0].Content[i].Line
	}
	for _, e := range tp.Check(inst, sedoc.Complete) {
		field, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
		add(lines[field], e.Path+" is "+e.Observed+"; the template allows "+e.Allowed, e.Remedy)
	}
	name := strings.TrimSuffix(path.Base(p), path.Ext(p))
	if v, ok := inst["version"].(string); ok && v != name {
		add(lines["version"], "the version is "+v+"; the file is named "+name, "restore "+p+" from Git")
	}
	return out
}

// asTexts makes each scalar of n the text that stands there, for YAML reads the version 1.0 as a number.
func asTexts(n *yaml.Node) {
	if n.Kind == yaml.ScalarNode {
		n.Tag = "!!str"
	}
	for _, c := range n.Content {
		asTexts(c)
	}
}
