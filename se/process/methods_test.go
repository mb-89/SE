package processfiles_test

import (
	"regexp"
	"strings"
	"testing"

	"se/internal/process"
)

var (
	methodLine  = regexp.MustCompile(`^Methods?: ([^.]+)`)
	elsewhereIs = regexp.MustCompile(`(?i)method card|methods? page|quack|SE decision skill|\bdec-?[0-9]|\bC[0-9]+\b|\bF[0-9]{2}\b|\bstor(y|ies) [0-9]+\b|[\x60(](ch[0-9]/i2|ch8|prelim|spec)/`)
)

// A step names no method without its text: the note comes with the step. A step that asks the person says what to do when nobody
// answers.
func TestEachMethodHasItsText(t *testing.T) {
	r, fds := process.InstalledGuidance(process.Full)
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	named := map[string]bool{}
	for _, u := range r.Uses() {
		has := map[string]bool{}
		for _, n := range u.Notes {
			has[n.Name] = strings.TrimSpace(n.Text) != ""
		}
		asks := false
		for row, lines := range u.Model.Rows() {
			for _, l := range lines {
				asks = asks || strings.Contains(l, "The person") || strings.Contains(l, "Ask the person")
				if elsewhereIs.MatchString(l) && u.ID != "prose-7" { // its words are in its definition: a change opens it in each project
					t.Errorf("%s, %s: %q names a text that no project has", u.ID, row, l)
				}
				m := methodLine.FindStringSubmatch(l)
				if m == nil {
					continue
				}
				for _, name := range strings.Split(strings.ToLower(strings.Split(m[1], ", for ")[0]), ", ") {
					named[name] = true
					if !has[name] {
						t.Errorf("%s names the method %q and brings no text of it", u.ID, name)
					}
				}
			}
		}
		if asks != has["when nobody answers"] {
			t.Errorf("%s: asks the person %t, says what to do when nobody answers %t", u.ID, asks, has["when nobody answers"])
		}
		for _, n := range u.Notes {
			if strings.HasPrefix(n.Path, "methods/") && !named[n.Name] {
				t.Errorf("%s brings the method %q and does not name it", u.ID, n.Name)
			}
		}
	}
	if len(named) != 24 {
		t.Errorf("%d methods are named", len(named))
	}
}
