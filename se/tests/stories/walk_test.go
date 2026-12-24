package stories

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/install"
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
	Told   *int   `json:"told,omitempty"` // what the person reads of SE in a turn: the answer to a typed command, or of a tool
	Answer string `json:"answer,omitempty"`
	Turn   int    `json:"turn,omitempty"` // Answer looks at each such call of this turn, and not at the first of all
	// Ran is what the command of a turn printed; Started how it started the agent (the stand-in records it).
	Ran     *int `json:"ran,omitempty"`
	Started *int `json:"started,omitempty"`
	// Until repeats Cmd until its output holds the text, for 10 s at most: what SE works out beside the person's work.
	Until string `json:"until,omitempty"`
}

// Sight is the run of a case of a story: what it looks at, and when: before the first turn ("start"), after a turn ("1"),
// or, with none, after the end of the session. Setup: the run of the README line with these words, in place of a walk.
type Sight struct {
	Story string `json:"story"`
	At    string `json:"at"`
	Look  []Look `json:"look"`
}

// Cases reads the cases of the story table (cases/i2/<table>.yaml) that look at a walk.
func Cases(t testing.TB, table string) []runner.Case {
	t.Helper()
	b, err := os.ReadFile("../cases/i2/" + table + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	var cs []runner.Case
	if err := runner.Decode(runner.Filled(b), &cs); err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(cs, func(c runner.Case) bool { return c.Run == nil }) // a line that Go tests hold has no run
}

// Walk walks the story of the table once with an agent in the folder dir, and judges each case of the table.
func Walk(t *testing.T, m *Machine, dir, table string) Agent {
	t.Helper()
	return walkOf(t, m, dir, table, table)
}

// walkOf is Walk for a story with more than one walk: it judges the cases of the table that name this walk. The walk with the
// name of the table also names the cases that look at no walk.
func walkOf(t *testing.T, m *Machine, dir, walk, table string) Agent {
	t.Helper()
	b, err := os.ReadFile("walks/" + walk + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	var turns []Turn
	if err := runner.Decode(runner.Filled(b), &turns); err != nil {
		t.Fatal(err)
	}
	cases := slices.DeleteFunc(Cases(t, table), func(c runner.Case) bool {
		var s Sight
		_ = json.Unmarshal(c.Run, &s)
		return cmp.Or(s.Story, table) != walk
	})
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
	switch {
	case !slices.ContainsFunc(turns, func(x Turn) bool { return x.Run == "" }):
		a = &commands{}
	case m.Real:
		a = &beside{Agent: &real{m: m, dir: dir}}
	default:
		a = &beside{Agent: newStandIn(t, m, dir, turns)}
	}
	look("start")
	for i, turn := range turns {
		if c, ok := a.(*commands); ok {
			if turn.Older != "" {
				m.older(t, turn.Older)
			}
			if turn.Newer {
				m.newer(t)
			}
			if turn.Run == "session" {
				c.session(t, m, dir, i+1)
			} else {
				c.run(t, m, dir, i+1, turn.Run, turn.Refused)
			}
		} else if turn.Run != "" { // between two turns of the agent the person works in a shell
			out, code := m.Run(t, dir, "", "sh", "-c", turn.Run)
			if code != 0 {
				t.Fatalf("%s: %d\n%s", turn.Run, code, out)
			}
			b := a.(*beside)
			b.ran = append(b.ran, Event{i + 1, "ran", out})
		} else {
			if turn.In != "" {
				a.Open(t, i+1, filepath.Join(dir, turn.In))
			}
			a.Say(t, i+1, turn.Person)
		}
		look(string(rune('1' + i)))
	}
	a.End(t)
	look("")
	if d := os.Getenv("SE_TRANSCRIPTS"); d != "" { // for a person who wants to read the whole walk
		var b strings.Builder
		for _, e := range a.Log() {
			fmt.Fprintf(&b, "%d %s: %s\n", e.Turn, e.Kind, e.Text)
		}
		if err := os.WriteFile(filepath.Join(d, walk+".txt"), []byte(b.String()), 0o600); err != nil {
			t.Error(err)
		}
	}
	name := Name(a.Log())
	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			var s Sight
			if err := json.Unmarshal(c.Run, &s); err != nil {
				t.Fatal(err)
			}
			if s.Story == "" {
				t.Skip("the case looks at no walk: the runner of the tables runs it")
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
		out, code := m.Run(t, dir, "", strings.Fields(l.Cmd)...)
		for end := time.Now().Add(10 * time.Second); !strings.Contains(out, l.Until) && time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
			out, code = m.Run(t, dir, "", strings.Fields(l.Cmd)...)
		}
		return out, code
	case l.Files != "":
		return texts(t, filepath.Join(dir, filepath.FromSlash(l.Files))), 0
	case l.Says != nil:
		return of("says", l.Says), 0
	case l.Calls != nil:
		return of("call", l.Calls), 0
	case l.Ran != nil:
		return of("ran", l.Ran), 0
	case l.Started != nil:
		project := showcase.FindStringSubmatch(of("ran", l.Started))
		if project == nil {
			return "no showcase project", 1
		}
		b, err := os.ReadFile(filepath.Join(strings.TrimSpace(project[1]), ".fake", "claude.log"))
		if err != nil {
			return err.Error(), 1
		}
		return string(b), 0
	case l.Told != nil:
		return of("answer", l.Told), 0
	case l.Given != nil:
		return of("given", l.Given), 0
	case l.Answer != "":
		log := a.Log()
		var out []string
		for i, e := range log {
			if e.Kind != "call" || l.Turn != 0 && l.Turn != e.Turn || !strings.Contains(strings.ReplaceAll(e.Text, l.Answer+" --help", ""), l.Answer) {
				continue
			}
			if n := slices.IndexFunc(log[i:], func(e Event) bool { return e.Kind == "answer" }); n >= 0 {
				out = append(out, log[i+n].Text)
			}
			if l.Turn == 0 {
				break
			}
		}
		return strings.Join(out, "\n"), 0
	}
	t.Fatalf("a look with nothing to look at: %+v", l)
	return "", 0
}

// showcase finds the folder that RUNME showcase names.
var showcase = regexp.MustCompile(`showcase project: (.*)`)

// beside is an agent, and what the lines printed that the person ran in a shell between its turns.
type beside struct {
	Agent
	ran []Event
}

func (b *beside) Log() []Event { return slices.Concat(b.Agent.Log(), b.ran) }

// commands is a walk with no agent: the person runs commands.
type commands struct{ log []Event }

func (c *commands) Log() []Event                 { return c.log }
func (c *commands) Say(testing.TB, int, string)  {}
func (c *commands) Open(testing.TB, int, string) {}
func (c *commands) End(testing.TB)               {}
func (c *commands) run(t testing.TB, m *Machine, dir string, turn int, line string, refused bool) {
	t.Helper()
	words := strings.Fields(line)
	var out string
	var code int
	for i, w := range words {
		if name, ok := strings.CutPrefix(w, "$"); ok {
			words[i] = m.env(name)
		}
	}
	switch {
	case words[0] == "RUNME":
		out, code = m.Runme(t, words[1:]...)
	case strings.ContainsAny(line, "|;&>"):
		out, code = m.Run(t, dir, "", "sh", "-c", line)
	default:
		out, code = m.Run(t, dir, "", words...)
	}
	if refused != (code == 2) || !refused && code != 0 {
		t.Errorf("%s: %d\n%s", line, code, out)
	}
	c.log = append(c.log, Event{turn, "ran", out})
}

// session makes a project in a new folder and opens an agent session there. Its log gets what the status bar reads of
// the updates, once it is there or after 20 s.
func (c *commands) session(t testing.TB, m *Machine, dir string, turn int) {
	t.Helper()
	dir = filepath.Join(dir, "later")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, code := m.Run(t, dir, "", "se", "new", "later"); code != 0 {
		t.Fatalf("se new: %d %s", code, out)
	}
	a := newStandIn(t, m, dir, nil)
	defer a.End(t)
	var b []byte
	for end := time.Now().Add(20 * time.Second); len(b) == 0 && time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		b, _ = os.ReadFile(filepath.Join(m.Home, ".se", install.UpdatesFile))
	}
	c.log = append(c.log, Event{turn, "ran", "the bar reads: " + string(b)})
}

// newer puts a clone in the home as the one that SE was installed from. Its install is that of the SE under test, and its
// branch has a newer version. The next hub asks its RUNME what is new. No hub runs until then: the whole walk stands
// in the lock of kit.Setup.
func (m *Machine) newer(t testing.TB) {
	t.Helper()
	top, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(top, "RUNME.cmd"))
	if err != nil {
		t.Fatal(err)
	}
	src, clone := filepath.Join(m.Home, "origin"), filepath.Join(m.Home, "clone")
	section := "runme:\n  need: git\n  prepare: test -z \"$RUNME_WORD\" || " + filepath.ToSlash(filepath.Join(top, ".build", "runme"+exe)) + " setup upgrade\n  run: true\n"
	for p, text := range map[string]string{"RUNME.cmd": string(b), "se.yaml": section, "v": "1"} {
		if err := errors.Join(os.MkdirAll(src, 0o755), os.WriteFile(filepath.Join(src, p), []byte(text), 0o755)); err != nil {
			t.Fatal(err)
		}
	}
	git := func(dir string, args ...string) {
		if out, code := m.Run(t, dir, "", append([]string{"git", "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...); code != 0 {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	git(src, "init", "-q", "-b", "main")
	git(src, "add", ".")
	git(src, "commit", "-q", "-m", "1")
	git(m.Home, "clone", "-q", src, clone)
	git(src, "commit", "-q", "--allow-empty", "-m", "2")
	if out, code := m.Run(t, clone, "", withoutNetwork("sh", "RUNME.cmd", "install")...); code != 0 {
		t.Fatalf("RUNME install: %s", out)
	}
	m.stopHub()
}

// older makes the release the installed one, as the lock of the installation names it.
func (m *Machine) older(t testing.TB, release string) {
	t.Helper()
	p := filepath.Join(m.Home, ".se", "apm.lock")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	old := regexp.MustCompile(`"se": "[^"]*"`)
	if !old.Match(b) {
		t.Fatalf("the lock names no release:\n%s", b)
	}
	if err := os.WriteFile(p, old.ReplaceAll(b, []byte(`"se": "`+release+`"`)), 0o644); err != nil {
		t.Fatal(err)
	}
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
