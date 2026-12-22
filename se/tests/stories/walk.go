package stories

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/tests/runner"
)

// Look is one thing that a case looks at: a command of the person in the project's folder, the files of a folder, what
// the agent says or calls in a turn, what SE gives the agent in a turn, or the answer to the first call that starts with
// some words. All: a turn of 0 is every turn.
type Look struct {
	Cmd    string `json:"cmd,omitempty"`
	Files  string `json:"files,omitempty"`
	Says   *int   `json:"says,omitempty"`
	Calls  *int   `json:"calls,omitempty"`
	Given  *int   `json:"given,omitempty"`
	Answer string `json:"answer,omitempty"`
}

// Sight is the run of a case of a story: what it looks at, and when: before the first turn ("start"), after a turn ("1"),
// or, with none, after the end of the session. Setup: the run of the README line with these words, in place of a walk.
type Sight struct {
	Story string `json:"story"`
	At    string `json:"at"`
	Look  []Look `json:"look"`
}

// Cases reads the cases of the story table (cases/i2/<table>.json) that look at a walk.
func Cases(t testing.TB, table string) []runner.Case {
	t.Helper()
	b, err := os.ReadFile("../cases/i2/" + table + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var cs []runner.Case
	if err := json.Unmarshal(b, &cs); err != nil {
		t.Fatal(err)
	}
	return cs
}

// Walk walks the story of the table once with an agent in the folder dir, and judges each case of the table.
func Walk(t *testing.T, m *Machine, dir, table string) Agent {
	t.Helper()
	b, err := os.ReadFile("walks/" + table + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var turns []Turn
	if err := json.Unmarshal(b, &turns); err != nil {
		t.Fatal(err)
	}
	cases := Cases(t, table)
	seen := map[string]string{} // a case -> what it sees
	exits := map[string]int{}
	var a Agent
	look := func(at string) {
		for _, c := range cases {
			var s Sight
			if json.Unmarshal(c.Run, &s) != nil || s.Story == "" || s.At != at {
				continue
			}
			var out []string
			for _, l := range s.Look {
				text, code := sight(t, m, dir, a, l)
				if out = append(out, text); code != 0 && exits[c.ID] == 0 {
					exits[c.ID] = code
				}
			}
			seen[c.ID] = strings.Join(out, "\n")
		}
	}
	if m.Real {
		a = &real{m: m, dir: dir}
	} else {
		a = newStandIn(t, m, dir, turns)
	}
	look("start")
	for i, turn := range turns {
		a.Say(t, i+1, turn.Person)
		look(string(rune('1' + i)))
	}
	a.End(t)
	look("")
	name := Name(a.Log())
	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			var s Sight
			if err := json.Unmarshal(c.Run, &s); err != nil {
				t.Fatal(err)
			}
			if s.Story == "" {
				t.Skip("pending: the case has no run yet")
			}
			out, ok := seen[c.ID]
			if !ok {
				t.Fatalf("the walk has no moment %q", s.At)
			}
			want, _ := json.Marshal(c.Want)
			c.Want = nil
			if err := json.Unmarshal([]byte(strings.ReplaceAll(string(want), "{name}", name)), &c.Want); err != nil {
				t.Fatal(err)
			}
			if _, ok := c.Want["exit"]; !ok {
				c.Want["exit"] = float64(0)
			}
			st := runner.NewState()
			if fails := runner.Check(c, st, st, runner.Result{Exit: exits[c.ID], Stdout: out}); len(fails) > 0 {
				t.Errorf("%s\n  %s\nit sees:\n%s", c.Text, strings.Join(fails, "\n  "), out)
			}
			// The want can fail: it does not hold when SE shows nothing.
			if len(runner.Check(c, st, st, runner.Result{})) == 0 {
				t.Error("the want holds also when SE shows nothing")
			}
		})
	}
	return a
}

// named finds the name that the agent gave the project.
var named = regexp.MustCompile(`\bse new ([a-z0-9][a-z0-9-]*)`)

// Name gives the name of the project of a walk: the one of the call se new; "" when there is none.
func Name(log []Event) string {
	for _, e := range log {
		if m := named.FindStringSubmatch(e.Text); e.Kind == "call" && m != nil {
			return m[1]
		}
	}
	return ""
}

// sight gives what a look sees now, and the exit code of its command.
func sight(t testing.TB, m *Machine, dir string, a Agent, l Look) (string, int) {
	t.Helper()
	of := func(kind string, turn *int) string {
		var out []string
		for _, e := range a.Log() {
			if e.Kind == kind && (*turn == 0 || e.Turn == *turn) {
				out = append(out, e.Text)
			}
		}
		return strings.Join(out, "\n")
	}
	switch {
	case l.Cmd != "":
		return m.Run(t, dir, "", strings.Fields(l.Cmd)...)
	case l.Files != "":
		return texts(t, filepath.Join(dir, filepath.FromSlash(l.Files))), 0
	case l.Says != nil:
		return of("says", l.Says), 0
	case l.Calls != nil:
		return of("call", l.Calls), 0
	case l.Given != nil:
		return of("given", l.Given), 0
	case l.Answer != "":
		log := a.Log()
		i := slices.IndexFunc(log, func(e Event) bool { return e.Kind == "call" && strings.Contains(e.Text, l.Answer) })
		for i >= 0 && i+1 < len(log) {
			if i++; log[i].Kind == "answer" {
				return log[i].Text, 0
			}
		}
		return "", 0
	}
	t.Fatalf("a look with nothing to look at: %+v", l)
	return "", 0
}

// texts gives the text of each file at or below p, with its path.
func texts(t testing.TB, p string) string {
	t.Helper()
	var out strings.Builder
	err := filepath.WalkDir(p, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		out.WriteString("== " + filepath.Base(p) + "\n" + string(b))
		return err
	})
	if err != nil {
		t.Log(err)
	}
	return out.String()
}
