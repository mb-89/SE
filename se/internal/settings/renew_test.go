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
	x.s.Elsewhere = func(key string) bool { return strings.HasPrefix(key, "rule.chk-") && strings.HasSuffix(key, ".on") } // as se has it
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
		"rule.chk-007.on: false\n", "rule.chk-016.level: info\n",
		"rule.chk-009.level: {value: error, why: a page for customers, by: person}\n",
		"rule.chk-011.level: {value: error, why: a page for customers, by: person}\n",
		"rule.chk-031.level: {value: error, why: a page for customers, by: person}\n", "my.own: 3 # nobody knows it\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("se.yaml has no %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "finding") {
		t.Errorf("an old key stays:\n%s", got)
	}
	if a.Text != "renewed 8 of 9 old keys in se.yaml" || a.Lines[len(a.Lines)-1] != "my.own stays: SE has no key for it" {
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
	if _, err := x.h.Ask(RenewName, &msg.Request{Kind: RenewName, Args: map[string]any{"scope": "project"}, Actor: "worker"}); err == nil {
		t.Error("somebody who is no person and no agent renewed the keys")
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
		x := owner(t, map[string]string{ProjectFile: strings.ReplaceAll(
			"project:\n  name: rig\n# far\n\n# mine too\ny: 2\nfinding:\n  # above\n  # it\n  links.missing: warn   # ours\nx: 1 # mine\n", "\n", eol)})
		x.serve(t)
		if _, err := x.h.Ask(RenewName, &msg.Request{Kind: RenewName, Args: map[string]any{"scope": "project"}, Actor: "person", Proof: "typed command"}); err != nil {
			t.Fatal(err)
		}
		got := x.file(ProjectFile)
		if !strings.Contains(got, "# above"+eol+"# it"+eol+"rule.chk-002.level: warning # ours"+eol) || !strings.Contains(got, "  name: rig"+eol+"# far"+eol+eol+"# mine too"+eol+"y: 2"+eol) ||
			!strings.Contains(got, "x: 1 # mine"+eol) || strings.Count(got, "#") != 6 || strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") && eol != "\n" {
			t.Errorf("%q", got)
		}
	}
}

// An agent renews the old keys too. A wall that had no effect at its old place stays there: only the person puts it into force.
func TestAnAgentRenewsNoWall(t *testing.T) {
	x := owner(t, map[string]string{ProjectFile: "guard.no-example: {value: \"off\", why: a spike}\nguard.git.force-push: {value: \"off\", why: a spike}\n"})
	x.serve(t)
	ms, err := x.h.Ask(RenewName, &msg.Request{Kind: RenewName, Args: map[string]any{"scope": "project"}, Actor: "agent", Session: "s-1"})
	if err != nil {
		t.Fatal(err)
	}
	a, got := ms[0].(*msg.Answer), x.file(ProjectFile)
	if a.Text != "renewed 1 of 2 old keys in se.yaml" || !strings.Contains(strings.Join(a.Lines, "\n"), "guard.git.force-push stays: only the person") ||
		!strings.HasPrefix(got, "guard.git.force-push:") || !strings.Contains(got, "        guard.no-example:") {
		t.Errorf("%q %q\n%s", a.Text, a.Lines, got)
	}
	in, err := InForce(x.h.Read(Name), "")
	if err != nil || in["guard.git.force-push"].Value != "block" || in["guard.no-example"].Value != "off" {
		t.Errorf("in force: %+v %+v %v", in["guard.git.force-push"], in["guard.no-example"], err)
	}
}
