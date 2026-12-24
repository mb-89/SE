package part

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"se/internal/sedoc"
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
	b, err := fs.ReadFile(std.FS, "pugh/content.cue")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for i, old := range append([]string{`version: "` + shipped + `"`}, change...) {
		now := `version: "` + version + `"`
		if i > 0 {
			if i%2 == 0 {
				continue
			}
			now = change[i]
		}
		if !strings.Contains(text, old) {
			t.Fatalf("pugh/content.cue has no %s", old)
		}
		text = strings.Replace(text, old, now, 1)
	}
	return edition{std.FS, "pugh/content.cue", text}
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
	a, err := s.Move(req(sedoc.MoveName, map[string]any{"paths": paths, "write": write}))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range a.Lines {
		var m sedoc.Move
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
	return &Service{Service: sedoc.Service{Files: s.Files, Std: data}, Clock: s.Clock}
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
		before, history := text(t, fs, matrix), text(t, fs, sedoc.HistoryPath(matrix))
		if got := moves(t, s, true, matrix, "README.md", "docs/note.md", "docs/gone.md"); got != "" {
			t.Errorf("%s: on the same SE %q moves", name, got)
		}
		n := after(s, other(t, "1.99.0", c.change...))
		if got := moves(t, n, false, matrix, "README.md", "docs/note.md"); !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: listed %q; want %q", name, got, c.want)
		}
		if text(t, fs, matrix) != before || text(t, fs, sedoc.HistoryPath(matrix)) != history {
			t.Errorf("%s: the list changed a file", name)
		}
		moves(t, n, true, matrix)
		now := text(t, fs, matrix)
		if !strings.Contains(now, c.state) || !strings.Contains(text(t, fs, sedoc.HistoryPath(matrix)), history) {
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
	old := after(s, std.FS)
	if got := moves(t, old, true, matrix); got != "" {
		t.Errorf("the version is kept, and %q moves", got)
	}
	if _, err := old.Get(req(sedoc.GetName, map[string]any{"path": matrix})); err != nil {
		t.Errorf("the older SE does not read the document: %v", err)
	}
	for p := range fs.Snapshot() {
		if strings.HasPrefix(p, sedoc.FrozenDir+"/") {
			fs.Delete(p)
		}
	}
	old = after(s, std.FS)
	if _, err := old.Get(req(sedoc.GetName, map[string]any{"path": matrix})); err == nil || !strings.Contains(err.Error(), "update SE") {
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
	lines := strings.Split(strings.TrimSpace(text(t, fs, sedoc.HistoryPath(matrix))), "\n")
	if len(lines) != 3 || !strings.Contains(lines[1], "By hand") || !strings.Contains(lines[1], "pugh@"+shipped) || !strings.Contains(lines[2], `"cause":"move"`) || !strings.Contains(lines[2], "pugh@1.99.0") {
		t.Errorf("the history has %d lines:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}

// Q6: what a person wrote before, between and behind the answers, such as a key of their own, a comment or a paragraph, stays byte
// for byte when the document moves: the version of its template is all that changes. Where that cannot be, the document stays.
func TestTheTextOfAPersonStays(t *testing.T) {
	line := func(old, now string) func(string) string {
		return func(b string) string { return strings.Replace(b, old, now, 1) }
	}
	for name, c := range map[string]struct {
		edit func(string) string
		want string
	}{
		"a key of their own":    {line("---\nse:\n", "---\nowner: us # asks first\nse:\n"), " whole"},
		"a comment on top":      {line("---\nse:\n", "---\n# ask us first\nse:\n"), " whole"},
		"a text above":          {line("```se:pugh\n", "Read this first.\n\n```se:pugh\n"), " whole"},
		"a text below":          {func(b string) string { return b + "\nWe asked the drivers too.\n\n## More\n\n- one\n" }, " whole"},
		"a comment in the data": {line("criteria:\n", "# from the workshop\ncriteria:\n\n"), " whole"},
		"other line ends":       {func(b string) string { return strings.ReplaceAll(b+"\nMine.\n", "\n", "\r\n") }, " whole"},
		"a new question":        {func(b string) string { return b + "\nMine.\n" }, " draft criteria.0.source is missing"},
	} {
		s, fs := service(t)
		create(t, s, "pugh", matrix, transport(t))
		b := c.edit(text(t, fs, matrix))
		_ = fs.Seed(matrix, []byte(b))
		want, change := strings.Replace(b, "pugh@"+shipped, "pugh@1.99.0", 1), wider
		if strings.Contains(c.want, "draft") {
			want, change = strings.Replace(want, "state: complete", "state: draft", 1), asks
		}
		n := after(s, other(t, "1.99.0", change...))
		if got := moves(t, n, false, matrix); !strings.Contains(got, c.want) || text(t, fs, matrix) != b {
			t.Errorf("%s: listed %q; want %q, and no change", name, got, c.want)
		}
		if got := moves(t, n, true, matrix); !strings.Contains(got, c.want) || text(t, fs, matrix) != want {
			t.Errorf("%s: %q, and the document is\n%q\nwant\n%q", name, got, text(t, fs, matrix), want)
		}
	}
}

// Q6: a document that does not read is told, and stays: nobody knows whether it fits. Another file that does not read is none of SE's.
func TestADocumentThatDoesNotRead(t *testing.T) {
	s, fs := service(t)
	create(t, s, "pugh", matrix, transport(t))
	broken := strings.Replace(text(t, fs, matrix), "title: ", "title: [", 1)
	_ = fs.Seed(matrix, []byte(broken))
	_ = fs.Seed("docs/own.md", []byte("---\ntemplate: [car\n---\n\nx\n"))
	if got := moves(t, s, true, matrix, "docs/own.md"); !strings.HasPrefix(got, matrix+" > stays ") || strings.Contains(got, "own.md") || text(t, fs, matrix) != broken {
		t.Errorf("listed %q", got)
	}
}
