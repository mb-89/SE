package settings

import (
	"strings"
	"testing"

	"se/internal/msg"
)

// ER1.7: one command writes each old key of se.yaml as SE names it now, with its value, its reason and its comments. A key
// that SE cannot name stays, and the answer names it.
func TestRenewWritesEachOldKey(t *testing.T) {
	x := owner(t, map[string]string{ProjectFile: `project:
  name: rig
# the first release has no examples
finding.no-example: warn
finding:
  links.missing: {value: warn, why: old notes, by: person}
rule.tst-002.level: {value: "off", why: no tests yet, by: person}
rule.dep-001.on: false
rule.chk-020.on: false # a rule of now, too
rule.chk-021.on: true
rule.doc-003.level: {value: error, why: a page for customers, by: person}
guard.no-example: {value: "off", why: a spike, by: person}
my.own: 3 # nobody knows it
components:
  se:
    config:
      checks:
        finding.prose.bluf: info
        guard.git.handover: warn
`})
	x.serve(t)
	ms, err := x.h.Ask(RenewName, &msg.Request{Kind: RenewName, Args: map[string]any{"scope": "project"}, Actor: "person", Proof: "typed command"})
	if err != nil {
		t.Fatal(err)
	}
	a := ms[0].(*msg.Answer)
	t.Logf("%s\n%s", a.Text, strings.Join(a.Lines, "\n"))
	got := x.file(ProjectFile)
	for _, want := range []string{
		"# the first release has no examples\nrule.chk-001.level: warning\n",
		"rule.chk-002.level: {value: warning, why: old notes, by: person}\n",
		"rule.chk-035.level: {value: \"off\", why: no tests yet, by: person}\n",
		"rule.chk-120.level: {value: \"off\", why: a spike, by: person}\n", "rule.prc-023.level: warning\n",
		"rule.chk-007.level: off\n", "rule.chk-016.level: info\n",
		"rule.chk-020.level: off # a rule of now, too\n",
		"rule.chk-009.level: {value: error, why: a page for customers, by: person}\n",
		"rule.chk-011.level: {value: error, why: a page for customers, by: person}\n",
		"rule.chk-031.level: {value: error, why: a page for customers, by: person}\n", "my.own: 3 # nobody knows it\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("se.yaml has no %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "finding") || strings.Contains(got, "guard") || strings.Contains(got, "rule.chk-021") {
		t.Errorf("an old key stays:\n%s", got)
	}
	if a.Text != "renewed 10 of 11 old keys in se.yaml" || a.Lines[len(a.Lines)-1] != "my.own stays: SE has no key for it" {
		t.Errorf("the answer is %q, %q", a.Text, a.Lines)
	}
	for _, m := range x.h.Read(FindingsName).Messages {
		if f := m.(*msg.Finding); !strings.Contains(f.Cause, "my.own") && !strings.Contains(f.Cause, "no reason") {
			t.Errorf("after the command: %s; %s", f.Cause, f.Remedy)
		}
	}
	again, err := x.h.Ask(RenewName, &msg.Request{Kind: RenewName, Args: map[string]any{"scope": "project"}, Actor: "person", Proof: "typed command"})
	if err != nil || again[0].(*msg.Answer).Text != "renewed 0 of 1 old keys in se.yaml" || x.file(ProjectFile) != got {
		t.Errorf("the second run changes the file: %v %v", again, err)
	}
	if _, err := x.h.Ask(RenewName, &msg.Request{Kind: RenewName, Args: map[string]any{"scope": "project"}, Actor: "agent"}); err == nil {
		t.Error("an agent renewed the keys")
	}
}

// Two old keys of one rule: the first is renewed, and the other stays and says so.
func TestRenewKeepsTheSecondOfTwo(t *testing.T) {
	x := owner(t, map[string]string{ProjectFile: "project:\n  name: rig\nfinding.no-example: \"off\"\nrule.no-example.level: info\n"})
	x.serve(t)
	ms, err := x.h.Ask(RenewName, &msg.Request{Kind: RenewName, Args: map[string]any{"scope": "project"}, Actor: "person", Proof: "typed command"})
	if err != nil {
		t.Fatal(err)
	}
	if a, got := ms[0].(*msg.Answer), x.file(ProjectFile); !strings.Contains(got, "rule.chk-001.level: \"off\"\n") || !strings.Contains(got, "rule.no-example.level: info") ||
		!strings.Contains(strings.Join(a.Lines, "\n"), "rule.no-example.level stays: rule.chk-001.level is set too") {
		t.Errorf("%v\n%s", a, got)
	}
}

// The comments above an old key and beside its value go with it to its new place, once; those of the other keys keep theirs.
func TestRenewTakesTheCommentAlong(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n"} {
		in := strings.ReplaceAll("project:\n  name: demo\n# mine too\ny: 2\n# far\n\n# above\n# it\ntests.quiet: 9   # ours\nx: 1 # mine\n", "\n", eol)
		was := strings.Clone(in)
		b := []byte(in)
		out, done, _, err := Renewed(b)
		if err != nil || len(done) != 1 || strings.Count(string(out), "# ours") != 1 || strings.Count(string(out), "# above") != 1 ||
			!strings.Contains(string(out), "        # above"+eol+"        # it"+eol+"        tests.quiet: 9 # ours"+eol) ||
			!strings.Contains(string(out), "  name: demo"+eol+"# mine too"+eol+"y: 2"+eol+"# far"+eol) || !strings.Contains(string(out), "x: 1 # mine"+eol) {
			t.Errorf("%v %v\n%s", done, err, out)
		}
		if string(b) != was {
			t.Errorf("the text that came in changed: %q", b)
		}
	}
}

// The switch of a rule goes for its level: off held over a level beside it, and on says nothing more, in each place of the file.
func TestRenewTakesTheSwitchOfARule(t *testing.T) {
	for old, want := range map[string]string{
		"rule.chk-020.on: false\nrule.chk-020.level: warning\n":                          "rule.chk-020.level: off\n",
		"rule.chk-020.level: {value: warning, why: w}\nrule.chk-020.on: true\n":          "rule.chk-020.level: {value: warning, why: w}\n",
		"a: 1\ncomponents: {se: {config: {checks: {rule.chk-020.on: true}}}}\n":          "a: 1\n",
		"rule:\n  chk-020:\n    on: {value: false, why: w}\n    level: warning # mine\n": "rule:\n  chk-020:\n    level: {value: off, why: w} # mine\n",
	} {
		b, done, _, err := Renewed([]byte(old))
		if err != nil || string(b) != want || len(done) != 1 {
			t.Errorf("%q becomes %q (%q) %v; want %q", old, b, done, err, want)
		}
	}
}

// The comments go along too where the setting leaves a map for one that is there already: here, the file itself.
func TestRenewTakesTheCommentIntoAMapThatIsThere(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n"} {
		in := strings.ReplaceAll("project:\n  name: demo\nfinding:\n  # above\n  # it\n  links.missing: warn   # ours\nx: 1 # mine\n", "\n", eol)
		out, done, _, err := Renewed([]byte(in))
		if err != nil || len(done) == 0 || !strings.Contains(string(out), "# above"+eol+"# it"+eol+"rule.chk-002.level: warning # ours"+eol) ||
			!strings.Contains(string(out), "x: 1 # mine"+eol) || strings.Count(string(out), "#") != 4 {
			t.Errorf("%v %v\n%q", done, err, out)
		}
	}
}
