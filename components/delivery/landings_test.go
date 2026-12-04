// se:template se/go-package 1.0.0

package delivery_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"se/components/delivery"
	"se/components/start"
)

// tests/test_landings_se.py's test_each_command_refuses_an_se_older_than_the_newest_release_naming_both_and_the_install_line,
// its deliver and field-report --check cases (push's stays Python's): each asks the comparison
// for the SE that runs and the checkout, and refuses where that SE is older than the newest
// release, naming both and the line that brings it current, before any program runs.
func TestDeliverAndTheFieldReportCheckRefuseAnSEOlderThanTheNewestRelease(t *testing.T) {
	installed, newest := start.Version{13, 2, 0}, start.Version{24, 0, 0}
	remedy := "run: git -C <se> fetch --depth 1 origin tag v24.0.0 && git -C <se> checkout v24.0.0 && bash <se>/scripts/bootstrap.sh --binary"
	var asked []string
	t.Cleanup(delivery.UseLanding(func(_ context.Context, se, root string) start.Landing {
		asked = append(asked, se+"|"+root)
		return start.Landing{Installed: &installed, Newest: &newest, Remedy: remedy}
	}))
	f := newFixture(t, "")
	f.accepted("HEAD")
	for name, words := range map[string][]string{
		"deliver":              {"deliver"},
		"field-report --check": {"field-report", "--check", filepath.Join(f.root, "report.md")},
	} {
		asked = nil
		code, _, errs := f.run(append(words, "--worktree", f.root)...)
		want := name + ": SE 13.2.0 runs here, older than 24.0.0, the newest release, which every landing checks with; " +
			"what passes here can be refused at review, so bring it current first: " + remedy
		if code != 1 || !strings.Contains(errs, want) {
			t.Fatalf("%s exits %d: %s", name, code, errs)
		}
		if len(asked) != 1 || asked[0] != delivery.SE()+"|"+f.root {
			t.Fatalf("%s asked the comparison %q", name, asked)
		}
	}
	if ran := f.runs.ran(func(delivery.Program) bool { return true }); len(ran) != 0 {
		t.Fatalf("a refused command ran %v", ran)
	}
}

func TestDeliverChecksSuiteBeforeLandingVersion(t *testing.T) {
	f := newFixture(t, "")
	asked := false
	t.Cleanup(delivery.UseLanding(func(context.Context, string, string) start.Landing {
		asked = true
		return start.Landing{}
	}))
	code, _, errs := f.run("deliver", "--worktree", f.root)
	if code != 1 || !strings.Contains(errs, "deliver runs no suite") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	if asked {
		t.Fatal("deliver checked the landing version before refusing the missing suite verdict")
	}
}

// tests/test_landings_se.py's test_with_the_se_current_the_command_goes_on_past_the_comparison,
// and where the newest release cannot be read: the check says so on stderr, refuses nothing and
// goes on.
func TestWithTheSECurrentOrNotComparedTheCheckGoesOnPastTheComparison(t *testing.T) {
	current := start.Version{24, 0, 0}
	f := newFixture(t, "")
	missing := filepath.Join(f.root, "missing.md")
	for _, c := range []struct {
		landing start.Landing
		note    string
	}{
		{start.Landing{Installed: &current, Newest: &current}, ""},
		{start.Landing{Installed: &current, Unread: "no release found at git.example/owner/se"}, "field-report --check: SE 24.0.0 runs here; the newest release, which landings check with, could not be read (no release found at git.example/owner/se), so it is not compared\n"},
	} {
		restore := delivery.UseLanding(func(context.Context, string, string) start.Landing { return c.landing })
		code, _, errs := f.run("field-report", "--check", missing, "--worktree", f.root)
		restore()
		if code != 1 || !strings.Contains(errs, "missing.md") || strings.Contains(errs, "older than") {
			t.Fatalf("the check exits %d: %s", code, errs)
		}
		if (c.note == "") == strings.Contains(errs, "not compared") || (c.note != "" && !strings.Contains(errs, c.note)) {
			t.Fatalf("the note is %q in %s", c.note, errs)
		}
	}
}
