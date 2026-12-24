package state

import (
	"strings"
	"testing"
)

// A key below a key of the person has the name of one of SE's: it is not read as SE's.
func TestAKeyOfThePersonIsNoKeyOfSE(t *testing.T) {
	if k, _ := FrontMatter([]byte("---\nmine:\n  state: my own\nid: CR-1\nstate: open\nmore:\n  id: also mine\n---\n\nAn idea.\n")); k["state"] != "open" || k["id"] != "CR-1" {
		t.Errorf("the keys are %v", k)
	}
}

// Each form in which a person writes a list of ids gives the ids.
func TestTheIDsOfAList(t *testing.T) {
	for line, want := range map[string]string{"[F1, F2]": "F1 F2", "[[F1]]": "F1", "[F1, [F2, F3]]": "F1 F2 F3", "['F1', \"F2\"] # both": "F1 F2", "\n  - F1\n  - F2": "F1 F2",
		"[F1: x, F2]": "F1: x F2", "F1": "F1", "[]": "", "": ""} {
		k, _ := FrontMatter([]byte("---\nid: A\ntraces: " + line + "\n---\n"))
		if got := strings.Join(List(k["traces"]), " "); got != want {
			t.Errorf("traces: %s: %q; want %q", line, got, want)
		}
	}
	k, _ := FrontMatter([]byte("---\none: &a F1\nmany: &b [F2, F3]\ntraces: [*a, *b]\nx: *b\ny: *a\n---\n"))
	if k["traces"] != "[*a, *b]" || k["x"] != "*b" || k["y"] != "*a" {
		t.Errorf("aliases: %v", k)
	}
	if k, _ := FrontMatter([]byte("---\nid: A\ntraces: &x [F1, *x]\n---\n")); k["traces"] != "[F1, *x]" {
		t.Errorf("a list that holds itself: %v", k)
	}
}
