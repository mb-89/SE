package cli

import (
	"strings"
	"testing"
)

// Finding 12 of the wave 1 review: every answer line is one line, also when the cause holds git's text.
func TestOneLine(t *testing.T) {
	for _, c := range []struct{ cause, want string }{
		{"cannot check out main (error: Your local changes to the following files would be overwritten by checkout:\n\tch6/contracts.json\nPlease commit your changes or stash them before you switch branches.\nAborting)",
			"cannot check out main (error: Your local changes to the following files would be overwritten by checkout:)"},
		// CR-13 #845: a parenthesis that the cut leaves open is closed, so the line is whole
		{"cannot commit in p (Author identity unknown\n\n*** Please tell me who you are.\n)", "cannot commit in p (Author identity unknown)"},
		{"a (b (c\nd))", "a (b (c))"},
		{"\n \nfatal: no branch\nmore\n", "fatal: no branch"},
		{"one line", "one line"},
	} {
		for _, a := range []Answer{Refuse(c.cause, "r\nmore"), Fail(c.cause, "r\nmore"), Result("ok").Warn(c.cause, "r\nmore")} {
			var out, errs strings.Builder
			a.Write("x", &out, &errs)
			if e := errs.String(); e != "se: "+[]string{"", "refused", "critical"}[a.Kind]+": "+c.want+"; remedy: r\n" && a.Kind != Done ||
				a.Kind == Done && e != "se: warning: "+c.want+"; remedy: r\n" {
				t.Errorf("%q", e)
			}
		}
	}
}

// Finding 58 of the prose review: a close name is named, a far one is not.
func TestNear(t *testing.T) {
	names := []string{".gitignore", "goals.md", "se.toml"}
	for name, want := range map[string]string{"goal.md": "goals.md", "se.tom": "se.toml", "nofile.md": "", "x": ""} {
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
