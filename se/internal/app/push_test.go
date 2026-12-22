package app

import (
	"strings"
	"testing"
)

// The name push has two doors: se push dev and se push release are the person's in the shell, and se_push is the
// agent's tool. Each place gets its own.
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
	if code, _, errs := run(x, "", "push", "dev"); code != 2 || !strings.Contains(errs, "run se check --all") {
		t.Errorf("se push dev before a check: %d %q; want the refusal that names se check --all", code, errs)
	}
	run(x, "", "check", "--all")
	code, out, errs := run(x, "", "push", "dev")
	if code != 0 || !strings.Contains(out, "main") {
		t.Errorf("se push dev after the check: %d %q %q; want the work on main", code, out, errs)
	}
	if b, err := x.VCS.Show("main", "docs/a.md"); err != nil || string(b) != "# A\n" {
		t.Errorf("main holds docs/a.md: %q %v", b, err)
	}
	if _, _, errs := run(x, "", "push", "release"); strings.Contains(errs, "not a shell command") {
		t.Errorf("se push release: %q", errs)
	}
	if text, _ := callTool(t, x, "se_push", `{}`); strings.Contains(text, "dev branch") {
		t.Errorf("se_push: %q; want the agent's own tool", text)
	}
}
