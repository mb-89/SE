package effective

import (
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
	"se/internal/settings"
)

// params are made-up parameters for the unit tests.
func params() []Param {
	return []Param{
		{Key: "finding.no-example", Schema: `"off" | "info" | "warn" | *"error" | "critical"`},
		{Key: "plan.deadline", Schema: `string | *""`},
		{Key: "workers.cap", Schema: `int | *2`},
		{Key: "rule.links.level", Schema: `string | *"error"`},
		{Key: "rule.chk-120.level", Schema: `*"block" | "off"`, Rule: true},
	}
}

func find(t *testing.T, ss []*msg.Settings, key string) *msg.Settings {
	t.Helper()
	for _, s := range ss {
		if s.Key == key {
			return s
		}
	}
	t.Fatalf("no setting %s in %d settings", key, len(ss))
	return nil
}

func project(t *testing.T, text string) map[string]settings.Entry {
	t.Helper()
	p, probs := settings.ParseProject([]byte(text))
	if len(probs) > 0 {
		t.Fatalf("ParseProject: %v", probs)
	}
	return p
}

// T1 (card): one setting in three places resolves to the session value, then the project value, then the default.
func TestThreeLayersResolveInOrder(t *testing.T) {
	proj := project(t, "finding.no-example: info\n")
	sess := map[string]settings.Entry{"finding.no-example": {Value: "warn", By: "person"}}
	cases := []struct {
		name          string
		proj          map[string]settings.Entry
		sess          map[string]settings.Entry
		value, source string
		by            string
	}{
		{"all three", proj, sess, "warn", "session", "person"},
		{"project and default", proj, nil, "info", "project", "project"}, // SE does not know who wrote the file
		{"default only", nil, nil, "error", "default", "se"},
		{"session and default", nil, sess, "warn", "session", "person"},
	}
	for _, c := range cases {
		ss, probs := Resolve(params(), nil, c.proj, c.sess)
		if len(probs) > 0 {
			t.Errorf("%s: problems %v", c.name, probs)
		}
		if len(ss) != len(params()) {
			t.Errorf("%s: %d settings, want %d", c.name, len(ss), len(params()))
			continue
		}
		s := find(t, ss, "finding.no-example")
		if s.Value != c.value || s.Source != c.source || s.By != c.by {
			t.Errorf("%s: %v (%s, by %s); want %s (%s, by %s)", c.name, s.Value, s.Source, s.By, c.value, c.source, c.by)
		}
	}
}

// T2 (card): a hand edit of se.yaml applies at the next read.
func TestHandEditAppliesAtNextRead(t *testing.T) {
	h := owner(t, map[string]string{settings.ProjectFile: "project:\nrule:\n  chk-001:\n    level: info\n"})
	ss := h.write(t)
	if s := find(t, ss, "rule.chk-001.level"); s.Value != "info" || s.Source != "project" {
		t.Fatalf("first read: %v (%s); want info (project)", s.Value, s.Source)
	}
	h.put(t, settings.ProjectFile, "project:\nrule:\n  chk-001:\n    level: critical\n")
	ss = h.write(t)
	if s := find(t, ss, "rule.chk-001.level"); s.Value != "critical" {
		t.Errorf("after the hand edit: %v; want critical", s.Value)
	}
	if err := h.tree.Remove(settings.ProjectFile, instance); err != nil {
		t.Fatal(err)
	}
	ss = h.write(t)
	if s := find(t, ss, "rule.chk-001.level"); s.Value != "warning" || s.Source != "default" {
		t.Errorf("after se.yaml is gone: %v (%s); want warning (default)", s.Value, s.Source)
	}
}

// T3: nested and dotted keys both resolve; steps and template are not settings of this package.
func TestNestedAndDottedKeys(t *testing.T) {
	p, probs := settings.ParseProject([]byte(`template: settings/1
rule:
  links:
    level: warn
workers.cap: 1
plan:
  deadline: 2027-03-01
steps:
  "3.2":
    tools-first: refuse
`))
	if len(probs) > 0 {
		t.Fatalf("ParseProject: %v", probs)
	}
	ss, probs := Resolve(params(), nil, p, nil)
	if len(probs) > 0 {
		t.Errorf("Resolve: %v", probs)
	}
	for key, want := range map[string]any{"rule.links.level": "warn", "workers.cap": 1, "plan.deadline": "2027-03-01"} {
		if s := find(t, ss, key); s.Value != want || s.Source != "project" {
			t.Errorf("%s: %#v (%s); want %#v (project)", key, s.Value, s.Source, want)
		}
	}
	for k := range p {
		if strings.HasPrefix(k, "steps") || k == "template" {
			t.Errorf("the key %s is read as a setting", k)
		}
	}
}

// T4: an unknown key, a value outside the list, a wrong type and broken YAML are not applied and give Q5.
func TestBadValuesAreNotApplied(t *testing.T) {
	cases := []struct{ name, yaml, key string }{
		{"unknown key", "finding.no-exampel: warn\n", "finding.no-example"},
		{"value outside the list", "finding.no-example: loud\n", "finding.no-example"},
		{"wrong type", "workers.cap: many\n", "workers.cap"},
	}
	for _, c := range cases {
		p, probs := settings.ParseProject([]byte(c.yaml))
		ss, more := Resolve(params(), nil, p, nil)
		probs = append(probs, more...)
		if len(probs) != 1 {
			t.Errorf("%s: %d problems, want 1: %v", c.name, len(probs), probs)
			continue
		}
		kit.Refused(t, probs[0])
		if s := find(t, ss, c.key); s.Source != "default" {
			t.Errorf("%s: %s comes from %s; want the default", c.name, c.key, s.Source)
		}
	}
	if r := firstProblem(settings.ParseProject([]byte("finding.no-exampel: warn\n"))); r != nil {
		t.Errorf("an unknown key is a problem of Resolve, not of the parse: %v", r)
	}
	_, probs := Resolve(params(), nil, project(t, "finding.no-exampel: warn\n"), nil)
	if len(probs) == 1 && !strings.Contains(probs[0].Remedy, "finding.no-example") {
		t.Errorf("the remedy of an unknown key names no close key: %s", probs[0].Remedy)
	}
	_, probs = settings.ParseProject([]byte("finding: [unclosed\n"))
	if len(probs) != 1 {
		t.Fatalf("broken YAML: %d problems, want 1", len(probs))
	}
	kit.Refused(t, probs[0])
	// A bad session value falls back to the project.
	ss, probs := Resolve(params(), nil, project(t, "finding.no-example: info\n"),
		map[string]settings.Entry{"finding.no-example": {Value: "loud", By: "person"}})
	if s := find(t, ss, "finding.no-example"); len(probs) != 1 || s.Value != "info" {
		t.Errorf("a bad session value: %v with %d problems; want info with 1", s.Value, len(probs))
	}
}

func firstProblem(_ map[string]settings.Entry, probs []*msg.Refusal) *msg.Refusal {
	if len(probs) == 0 {
		return nil
	}
	return probs[0]
}

// T5: a rule above the default needs a reason; without one it stays where it was.
func TestALevelNeedsWhy(t *testing.T) {
	ss, probs := Resolve(params(), nil, project(t, "rule.chk-120.level: \"off\"\n"), nil)
	if s := find(t, ss, "rule.chk-120.level"); s.Value != "block" || s.Source != "default" || len(probs) != 1 {
		t.Errorf("a rule off without why: %v (%s) with %d problems; want block (default) with 1", s.Value, s.Source, len(probs))
	}
	ss, probs = Resolve(params(), nil, project(t, `rule:
  chk-120.level:
    value: "off"
    why: the old requirements have no examples yet
`), nil)
	s := find(t, ss, "rule.chk-120.level")
	if len(probs) > 0 || s.Value != "off" || s.Source != "project" || s.Why == "" {
		t.Errorf("a rule off with why: %+v %v; want off (project) with the reason", s, probs)
	}
	ss, probs = Resolve(params(), nil, nil, map[string]settings.Entry{"rule.chk-120.level": {Value: "off", By: "person"}})
	if s := find(t, ss, "rule.chk-120.level"); s.Source != "default" || len(probs) != 1 {
		t.Errorf("a session rule without why: %s with %d problems; want the default with 1", s.Source, len(probs))
	}
}

// T6: each installed component gets component.<name>; a key a manifest declares stays the manifest's.
func TestComponentsFromTheInstallRecord(t *testing.T) {
	manifests := sio.Value{Name: "registry/manifests", Provided: true, Messages: []msg.Message{&msg.Item{
		Path: "m/settings.yaml", Template: "manifest/1", Hash: "1",
		Fields: map[string]any{"element": "settings", "parameters": []any{map[string]any{
			"key": "component.release-notes", "schema": `"on" | *"off"`}}}}}}
	install := sio.Value{Name: "install/record", Provided: true, Messages: []msg.Message{&msg.Item{
		Path: "install/record", Template: "install-record/1", Hash: "1",
		Fields: map[string]any{"version": "0.9.1", "components": map[string]any{"release-notes": "1.0", "vale": "3.7"}}}}}
	ps, err := Params(manifests, install)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	for _, p := range ps {
		got[p.Key] = p.Default()
	}
	if len(ps) != 2 || got["component.release-notes"] != "off" || got["component.vale"] != "on" {
		t.Errorf("Params: %v; want component.release-notes off (the manifest's) and component.vale on", got)
	}
}

// T7: every parameter and rule of the built-in manifests is in the value, at its default.
func TestEveryManifestParameterIsResolved(t *testing.T) {
	ss := builtinDefaults(t)
	keys := map[string]bool{}
	for _, s := range ss {
		keys[s.Key] = true
		if s.Source != "default" || s.By != "se" {
			t.Errorf("%s: %s by %s; want the default by se", s.Key, s.Source, s.By)
		}
	}
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, m := range ms {
		for _, p := range m.Parameters {
			n++
			if !keys[p.Key] {
				t.Errorf("the parameter %s of %s is not resolved", p.Key, m.Element)
			}
		}
		for _, g := range m.Rules {
			if g.Fixed != "" {
				continue
			}
			n++
			if !keys["rule."+g.ID+".level"] {
				t.Errorf("the rule %s of %s is not resolved", g.Name, m.Element)
			}
		}
	}
	for _, e := range errid.Rules() {
		if !keys["rule."+e.ID.String()+".level"] {
			t.Errorf("the level of %s is not resolved", e.ID)
		}
	}
	if n == 0 || len(ss) != n {
		t.Errorf("%d settings for %d parameters and rules", len(ss), n)
	}
	for _, key := range []string{"private.list"} { // PC1 reads it
		if !keys[key] {
			t.Errorf("%s is not registered", key)
		}
	}
}

// ST1.6: the components list of se.yaml is no parameter of this package; the resolver skips it.
func TestComponentsKeyIsSkipped(t *testing.T) {
	project, probs := settings.ParseProject([]byte("components:\n  obs: {version: \"^4.0\"}\n"))
	_, more := Resolve(nil, nil, project, nil)
	if probs = append(probs, more...); len(probs) != 0 {
		t.Fatalf("components gives %d problems: %+v", len(probs), probs[0])
	}
}

// ER1.7: the person sets the level of each rule of the register, also of a module from outside SE. A setting of an
// entry that is fixed is refused with the reason why.
func TestTheLevelOfARule(t *testing.T) {
	outside := &msg.Item{Type: "item", V: 1, Path: "m/module.yaml", Template: "manifest/1", Fields: map[string]any{"element": "pump", "rules": []any{
		map[string]any{"id": "pmp-001", "name": "pump.dry", "level": "warning"},
		map[string]any{"id": "pmp-002", "name": "pump.gone", "level": "error", "fixed": "there is no pump"}}}}
	manifests := sio.Value{Messages: []msg.Message{outside}}
	ps, err := Params(manifests, sio.Value{})
	if err != nil {
		t.Fatal(err)
	}
	es, err := register(manifests)
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		"rule.pmp-001.level: \"off\"\n": "", "rule.pmp-001.level: loud\n": "one of off, info, warning, error, critical",
		"rule.dry.level: info\n":     "rule.dry.level, which no element registers",
		"rule.pmp-002.level: info\n": "which is fixed: there is no pump",
	} {
		ss, probs := Resolve(ps, es, project(t, text), nil)
		if want == "" {
			if s := find(t, ss, "rule.pmp-001.level"); len(probs) != 0 || s.Value != "off" {
				t.Errorf("%q: %+v %v", text, s, probs)
			}
			if fs := api.Leveled([]msg.Finding{{Rule: "pmp-001", Severity: "warning"}, {Rule: "pmp-009", Severity: "error"}}, messagesOf(ss)); len(fs) != 1 || fs[0].Rule != "pmp-009" {
				t.Errorf("off drops the finding: %+v", fs)
			}
			continue
		}
		if len(probs) != 1 || !strings.Contains(probs[0].Error(), want) {
			t.Errorf("%q: %v; want %q", text, probs, want)
		}
	}
}

func messagesOf(ss []*msg.Settings) sio.Value { return sio.Value{Messages: messages(ss)} }
