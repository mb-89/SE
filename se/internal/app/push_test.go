package app

import (
	"strings"
	"testing"
)

// se push is one command with two doors: the person's in the shell and the agent's tool se_push. Both do the same.
func TestPushHasTwoDoors(t *testing.T) {
	x, tree := world(t, true)
	daemon(t, x)
	if err := x.VCS.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/a.md", []byte("# A\n"))
	if _, err := x.VCS.Commit("docs: a", nil, []string{"docs"}); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "push"); code != 2 || !strings.Contains(errs, "no remote") || !strings.Contains(errs, "se push --into main") {
		t.Errorf("se push: %d %q; want a refusal, for the branch has nowhere to go", code, errs)
	}
	if _, err := x.VCS.Show("main", "docs/a.md"); err == nil {
		t.Error("se push moved main, and nobody named it")
	}
	code, out, errs := run(x, "", "push", "--into", "main")
	if code != 0 || !strings.Contains(out, "main") {
		t.Errorf("se push --into main: %d %q %q; want the work on main", code, out, errs)
	}
	if b, err := x.VCS.Show("main", "docs/a.md"); err != nil || string(b) != "# A\n" {
		t.Errorf("main holds docs/a.md: %q %v", b, err)
	}
	if text, isErr := callTool(t, x, "se_push", `{"into": "main"}`); !isErr || !strings.Contains(text, "nothing to push") {
		t.Errorf("se_push after it: %q; want the same command, with nothing left to push", text)
	}
	if code, _, errs := run(x, "", "push", "dev"); code != 2 || !strings.Contains(errs, "remedy: ") {
		t.Errorf("the old words se push dev: %d %q; want a refusal with its remedy", code, errs)
	}
}
