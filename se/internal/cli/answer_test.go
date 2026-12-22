package cli

import (
	"strings"
	"testing"

	"se/internal/errid"
)

// Finding 12 of the wave 1 review: every answer line is one line, also when the cause holds git's text.
func TestOneLine(t *testing.T) {
	for _, c := range []struct{ cause, want string }{
		{"cannot check out main (error: Your local changes to the following files would be overwritten by checkout:\n\tch6/contracts.json\nPlease commit your changes or stash them before you switch branches.\nAborting)",
			"cannot check out main (error: Your local changes to the following files would be overwritten by checkout:)"},
		// CR-13 #845: a parenthesis that the cut leaves open is closed, so the line is whole
		{"cannot commit in p (no identity\n\n*** Please tell me who you are.\n)", "cannot commit in p (no identity)"},
		{"a (b (c\nd))", "a (b (c))"},
		{"\n \nfatal: no branch\nmore\n", "fatal: no branch"},
		{"one line", "one line"},
	} {
		for _, a := range []Answer{Refuse(errid.ID{}, c.cause, "r\nmore"), Fail(errid.ID{}, c.cause, "r\nmore"), Result("ok").Warn(c.cause, "r\nmore")} {
			var out, errs strings.Builder
			a.Write("x", &out, &errs)
			if e := errs.String(); e != "se: "+[]string{"", "refused", "critical"}[a.Kind]+": "+c.want+"; remedy: r\n" && a.Kind != Done ||
				a.Kind == Done && e != "se: warning: "+c.want+"; remedy: r\n" {
				t.Errorf("%q", e)
			}
		}
	}
}

// A commit without an identity of Git: the remedy gives one first, once, and then says how to go on.
func TestNoIdentityHasItsRemedy(t *testing.T) {
	for _, cause := range []string{"cannot merge work (Committer identity unknown\n\n*** Please)", "no commit (fatal: unable to auto-detect email address (got 'a@b.(none)'))",
		"no commit (fatal: empty ident name (for <a@b>) not allowed)"} {
		if got := Fail(errid.ID{}, cause, "se push again").Note.Remedy; got != IdentityRemedy+"; then se push again" {
			t.Errorf("%s: %q", cause, got)
		}
	}
	if got := Fail(errid.ID{}, "Author identity unknown", IdentityRemedy).Note.Remedy; got != IdentityRemedy {
		t.Errorf("twice: %q", got)
	}
}

// ER1.0 T7, new 6.5 sentence: cli.Refuse with an ID prints the ID first on the line and in the hook's reason.
func TestRefusalLineHasID(t *testing.T) {
	for _, c := range []struct {
		a    Answer
		line string
	}{
		{Refuse(errid.ToolsNoGo, "c", "r"), "se: refused: tools.no-go: c; remedy: r\n"},
		{Fail(errid.ToolsNoGo, "c", "r"), "se: critical: tools.no-go: c; remedy: r\n"},
		{Refuse(errid.ID{}, "c", "r"), "se: refused: c; remedy: r\n"},
		{RefuseAll(errid.LandPushBlocked, "stop it", "r", []Note{{ID: errid.ToolsNoGo, Cause: "c", Remedy: "r"}}), "se: refused: tools.no-go: c; remedy: r\n"},
		{RefuseAll(errid.LandPushBlocked, "stop it", "r", []Note{{ID: errid.ToolsNoGo, Cause: "c", Remedy: "r"}, {Cause: "d", Remedy: "s"}}),
			"se: refused: land.push.blocked: 2 errors stop it; remedy: r\n  1. tools.no-go: c; remedy: r\n  2. d; remedy: s\n"},
	} {
		var out, errs strings.Builder
		if c.a.Write("x", &out, &errs); errs.String() != c.line {
			t.Errorf("%q; want %q", errs.String(), c.line)
		}
	}
	if e := Refuse(errid.ToolsNoGo, "c", "r").Event("pre-tool"); e.Reason != "se: refused: tools.no-go: c" || e.Remedy != "r" {
		t.Errorf("the reason of the hook: %+v", e)
	}
}

// Finding 58 of the prose review: a close name is named, a far one is not.
func TestNear(t *testing.T) {
	names := []string{".gitignore", "goals.md", "se.yaml"}
	for name, want := range map[string]string{"goal.md": "goals.md", "se.yam": "se.yaml", "nofile.md": "", "x": ""} {
		if got := strings.Join(Near(name, names), " "); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

// C43 use 7: the stand-in before the build answers "se: not implemented: <command>", exit 3 (chapter 7).
func TestStub(t *testing.T) {
	var out, errb strings.Builder
	code := Stub().Write("push dev", &out, &errb)
	if code != 3 || out.String() != "" || errb.String() != "se: not implemented: push dev\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errb.String())
	}
}

// CR-13 #846: two questions in a row each read their own line.
func TestAskTwice(t *testing.T) {
	var out strings.Builder
	term := Term{In: strings.NewReader("Ada Lovelace\n ada@example.com \ny\n"), Out: &out}
	if a, b, c := term.Ask("Name?"), term.Ask("Email?"), term.Confirm("Go on?"); a != "Ada Lovelace" ||
		b != "ada@example.com" || !c {
		t.Fatalf("%q %q %v", a, b, c)
	}
	if out.String() != "Name? Email? Go on? [y/N] " {
		t.Fatalf("%q", out.String())
	}
	if (Term{Out: &out}).Ask("x") != "" {
		t.Fatal("no answer is empty")
	}
}
