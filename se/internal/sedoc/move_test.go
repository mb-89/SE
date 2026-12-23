package sedoc

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/std"
)

// shipped is the version of the template pugh of this SE.
var shipped = func() string {
	b, err := fs.ReadFile(std.FS, "pugh/content.cue")
	if err != nil {
		panic(err)
	}
	return regexp.MustCompile(`version: "([^"]+)"`).FindStringSubmatch(string(b))[1]
}()

// other is se-std where the template pugh has the version, with each text of change in the place of the one before it.
func other(t *testing.T, version string, change ...string) fs.FS {
	t.Helper()
	out := copyStd(t)
	c := out["pugh/content.cue"]
	for i, old := range append([]string{`version: "` + shipped + `"`}, change...) {
		now := `version: "` + version + `"`
		if i > 0 {
			if i%2 == 0 {
				continue
			}
			now = change[i]
		}
		if !strings.Contains(string(c.Data), old) {
			t.Fatalf("pugh/content.cue has no %s", old)
		}
		c.Data = []byte(strings.Replace(string(c.Data), old, now, 1))
	}
	return out
}

// The changes of the template: a rule that every matrix meets, a field that none has, and one that no matrix meets.
var (
	wider    = []string{`weight!: int & >=1 & <=5`, `weight!: int & >=1 & <=9`}
	asks     = []string{`weight!: int & >=1 & <=5`, "weight!: int & >=1 & <=5\n\t\tsource!: string"}
	narrower = []string{`weight!: int & >=1 & <=5`, `weight!: "low" | "high"`}
)

// moves gives the answer to doc/move for the paths, one line each.
func moves(t *testing.T, s *Service, write bool, paths ...string) string {
	t.Helper()
	a, err := s.Move(req(MoveName, map[string]any{"paths": paths, "write": write}))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range a.Lines {
		var m Move
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatal(err)
		}
		why, _, _ := strings.Cut(m.Why, " (")
		out = append(out, strings.TrimSpace(fmt.Sprintf("%s %s>%s %s %s", m.Path, strings.TrimPrefix(m.From, "se-std/"), strings.TrimPrefix(m.To, "se-std/"), m.Result, why)))
	}
	return strings.Join(out, "\n")
}

// after is the same project on another SE, whose se-std is data.
func after(s *Service, data fs.FS) *Service {
	return &Service{Files: s.Files, Clock: s.Clock, Std: data}
}

func text(t *testing.T, fs *files.Fake, p string) string {
	t.Helper()
	b, err := fs.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Q6: a document of an older SE comes to the template of now. Its answers stay, a new question makes it a draft, and an answer
// that is not allowed any more leaves every byte.
func TestADocumentMoves(t *testing.T) {
	for name, c := range map[string]struct {
		change      []string
		want, state string
	}{
		"every answer fits":      {wider, matrix + " pugh@" + shipped + ">pugh@1.99.0 whole", "state: complete"},
		"a new question":         {asks, matrix + " pugh@" + shipped + ">pugh@1.99.0 draft criteria.0.source is missing", "state: draft"},
		"an answer does not fit": {narrower, matrix + " pugh@" + shipped + ">pugh@1.99.0 stays criteria.0.weight is ", "state: complete"},
	} {
		s, fs := service(t)
		create(t, s, "pugh", matrix, transport(t))
		_ = fs.Seed("README.md", []byte("# No document\n"))
		_ = fs.Seed("docs/note.md", []byte("---\ntemplate: note\n---\n\nA note.\n"))
		before, history := text(t, fs, matrix), text(t, fs, HistoryPath(matrix))
		if got := moves(t, s, true, matrix, "README.md", "docs/note.md", "docs/gone.md"); got != "" {
			t.Errorf("%s: on the same SE %q moves", name, got)
		}
		n := after(s, other(t, "1.99.0", c.change...))
		if got := moves(t, n, false, matrix, "README.md", "docs/note.md"); !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: listed %q; want %q", name, got, c.want)
		}
		if text(t, fs, matrix) != before || text(t, fs, HistoryPath(matrix)) != history {
			t.Errorf("%s: the list changed a file", name)
		}
		moves(t, n, true, matrix)
		now := text(t, fs, matrix)
		if !strings.Contains(now, c.state) || !strings.Contains(text(t, fs, HistoryPath(matrix)), history) {
			t.Errorf("%s: the document is\n%s", name, now)
		}
		if stays := strings.Contains(c.want, " stays "); stays != (now == before) || stays == strings.Contains(now, "pugh@1.99.0") {
			t.Errorf("%s: the document is\n%s", name, now)
		}
		if got := moves(t, n, true, matrix); (got == "") == strings.Contains(c.want, " stays ") {
			t.Errorf("%s: the second time %q", name, got)
		}
	}
}

// Q6: a step back to the older SE. A document that the newer SE moved stays on the version that came along with it; with that
// version gone, it moves back.
func TestADocumentMovesBack(t *testing.T) {
	s, fs := service(t)
	create(t, s, "pugh", matrix, transport(t))
	first := text(t, fs, matrix)
	n := after(s, other(t, "1.99.0", wider...))
	moves(t, n, true, matrix)
	old := after(s, copyStd(t))
	if got := moves(t, old, true, matrix); got != "" {
		t.Errorf("the version is kept, and %q moves", got)
	}
	if _, err := old.Get(req(GetName, map[string]any{"path": matrix})); err != nil {
		t.Errorf("the older SE does not read the document: %v", err)
	}
	for p := range fs.Snapshot() {
		if strings.HasPrefix(p, FrozenDir+"/") {
			fs.Delete(p)
		}
	}
	old = after(s, copyStd(t))
	if _, err := old.Get(req(GetName, map[string]any{"path": matrix})); err == nil || !strings.Contains(err.Error(), "update SE") {
		t.Errorf("the document of a newer SE: %v; want the remedy to update SE", err)
	}
	if got := moves(t, old, true, matrix); got != matrix+" pugh@1.99.0>pugh@"+shipped+" whole" || text(t, fs, matrix) != first {
		t.Errorf("back: %q\n%s", got, text(t, fs, matrix))
	}
}

// Q6: a template that changed and kept its version is found by the answers that it does not take any more. A wrong value that a
// person wrote is no such change.
func TestATemplateThatKeptItsVersion(t *testing.T) {
	s, fs := service(t)
	create(t, s, "pugh", matrix, transport(t))
	n := after(s, other(t, shipped, asks...))
	if got := moves(t, n, true, matrix); !strings.HasPrefix(got, matrix+" pugh@"+shipped+">pugh@"+shipped+" draft criteria.0.source is missing") || !strings.Contains(text(t, fs, matrix), "state: draft") {
		t.Errorf("%q\n%s", got, text(t, fs, matrix))
	}
	s, fs = service(t)
	create(t, s, "pugh", matrix, transport(t))
	_ = fs.Seed(matrix, []byte(strings.Replace(text(t, fs, matrix), "weight: ", "weight: 7", 1)))
	if got := moves(t, s, true, matrix); got != "" {
		t.Errorf("a wrong value by hand: %q", got)
	}
}

// Q6: what a person wrote by hand since the last write of SE is in the history before the document moves.
func TestTheHistoryHasTheTextBeforeTheMove(t *testing.T) {
	s, fs := service(t)
	create(t, s, "pugh", matrix, transport(t))
	b := text(t, fs, matrix)
	i := strings.Index(b, "title: ")
	_ = fs.Seed(matrix, []byte(b[:i]+"title: By hand\n"+b[i+strings.Index(b[i:], "\n")+1:]))
	moves(t, after(s, other(t, "1.99.0", wider...)), true, matrix)
	lines := strings.Split(strings.TrimSpace(text(t, fs, HistoryPath(matrix))), "\n")
	if len(lines) != 3 || !strings.Contains(lines[1], "By hand") || !strings.Contains(lines[1], "pugh@"+shipped) || !strings.Contains(lines[2], `"cause":"move"`) || !strings.Contains(lines[2], "pugh@1.99.0") {
		t.Errorf("the history has %d lines:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}

// Q6: a document that holds more than its template keeps stays as it is, and SE names what it holds: a key of the person's own, a
// text beside the block, a comment. A move would take it away, and the history has the answers alone.
func TestTheTextOfAPersonStays(t *testing.T) {
	for name, c := range map[string]struct{ old, now, want string }{
		"a key of their own":    {"---\nse:\n", "---\nowner: Kim\nse:\n", "owner"},
		"a key below se":        {"  state: complete\n", "  state: complete\n  since: May\n", "since"},
		"a comment on top":      {"---\nse:\n", "---\n# ask Kim first\nse:\n", "# ask Kim first"},
		"a text below":          {"", "\nWe asked the drivers too.\n", "We asked the drivers too."},
		"a text above":          {"```se:pugh\n", "Read this first.\n\n```se:pugh\n", "Read this first."},
		"a comment in the data": {"criteria:\n", "# from the workshop\ncriteria:\n", "# from the workshop"},
		"other line ends":       {"\n", "\r\n", ""},
	} {
		s, fs := service(t)
		create(t, s, "pugh", matrix, transport(t))
		b := text(t, fs, matrix)
		if c.old == "" {
			b += c.now
		} else if name == "other line ends" {
			b = strings.ReplaceAll(b, c.old, c.now)
		} else {
			b = strings.Replace(b, c.old, c.now, 1)
		}
		_ = fs.Seed(matrix, []byte(b))
		history := text(t, fs, HistoryPath(matrix))
		n := after(s, other(t, "1.99.0", wider...))
		for _, write := range []bool{false, true} {
			got := moves(t, n, write, matrix)
			if want := " whole"; c.want == "" && !strings.HasSuffix(got, want) || c.want != "" && !strings.Contains(got, " stays it holds ") || !strings.Contains(got, c.want) {
				t.Errorf("%s: %q; want %q", name, got, c.want)
			}
		}
		if c.want != "" && (text(t, fs, matrix) != b || text(t, fs, HistoryPath(matrix)) != history) {
			t.Errorf("%s: the document is\n%s", name, text(t, fs, matrix))
		}
	}
}
