package checks

import (
	"fmt"
	"testing"
)

// The person finds in the open findings that a settings file changed while a command of the agent ran. It stands through a check, and
// goes when the change is committed or taken back. The file of a chat gives an information, which stops no release.
func TestAChangedSettingsFileStaysToldUntilItIsCommitted(t *testing.T) {
	for _, how := range []string{"committed", "taken back"} {
		x := ruleWorld(t, nil)
		write := func(text string) {
			t.Helper()
			if err := x.Files.Write("se.yaml", []byte(text), "settings"); err != nil {
				t.Fatal(err)
			}
		}
		open := func() string {
			t.Helper()
			if a := Check(x, []string{"--all"}); a.Kind != 0 {
				t.Fatalf("%+v", a)
			}
			o, err := openAt(x, changedRule)
			if err != nil {
				t.Fatal(err)
			}
			var out []string
			for _, f := range o.Findings {
				out = append(out, f.Path+" "+f.Severity)
			}
			return fmt.Sprint(out)
		}
		write("rule.chk-011.level: \"info\"\n")
		if got := open(); got != "[]" {
			t.Errorf("a change that nobody told: %s", got)
		}
		if err := x.Files.Write(".se/sessions/c1.yaml", []byte("{}\n"), "settings"); err != nil {
			t.Fatal(err)
		}
		SettingsChanged(x, []string{"se.yaml", ".se/sessions/c1.yaml"})
		for range 2 {
			if got, want := open(), "[.se/sessions/c1.yaml info se.yaml warning]"; got != want {
				t.Errorf("after the call: %s, want %s", got, want)
			}
		}
		if how == "taken back" {
			write("{}\n")
		} else if _, err := x.VCS.Commit("settings", nil, []string{"se.yaml"}); err != nil {
			t.Fatal(err)
		}
		if got := open(); got != "[.se/sessions/c1.yaml info]" {
			t.Errorf("%s: %s", how, got)
		}
	}
}
