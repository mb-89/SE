package port

import (
	"errors"
	"testing"
)

type oneFile struct {
	text string
	err  error
}

func (f oneFile) Read(string) ([]byte, error) { return []byte(f.text), f.err }

// C13: the key project: marks an SE project. A se.yaml with only sections of other tools marks none; an older one, with
// no mark but with keys of SE, stays a project, so no check ends in silence.
func TestMarkOf(t *testing.T) {
	for _, c := range []struct {
		text string
		want Mark
	}{
		{"project:\n  name: demo\n", Marked},
		{"project.name: demo\n", Marked},
		{"project:\n", Marked},
		{"runme:\n  run: x\nproject:\n  name: demo\n", Marked},
		{"runme:\n  need: git\n  run: x\n", Foreign},
		{"components:\n  flow:\n    runner_budget_usd: 5\n", Foreign},
		{"components:\n  flow: {source: x, version: 1.0.0}\nrunme:\n  run: x\n", Foreign},
		{"other: 1\n", Foreign},
		{"", Unmarked},
		{"{}\n", Unmarked},
		{"# only a comment\n", Unmarked},
		{"steps: {}\n", Unmarked},
		{"rule.prc-016.level: {value: warning, why: x}\n", Unmarked},
		{"runme:\n  run: x\nlearn.retro_every: 10\n", Unmarked},
		{"components:\n  se: {config: {}}\n", Unmarked},
		{"components:\n  notes: {version: 1.2.0, dev: true}\n", Unmarked},
		{"project: [demo\n", Marked},
		{"steps: [x\n", Marked},
		{"runme:\n  run: [x\n", Foreign},
		{"runme:\n  run: [x\nproject:\n  name: demo\n", Marked},
	} {
		if got := MarkOf([]byte(c.text)); got != c.want {
			t.Errorf("%q: mark %d; want %d", c.text, got, c.want)
		}
		if got := IsProject(oneFile{text: c.text}); got != (c.want != Foreign) {
			t.Errorf("%q: IsProject %v", c.text, got)
		}
	}
	if IsProject(oneFile{err: ErrNotFound}) {
		t.Error("a repository with no se.yaml is a project")
	}
	if !IsProject(oneFile{err: errors.New("another program holds it")}) {
		t.Error("a se.yaml that cannot be read now ends the project")
	}
}

// Lines at the end of a se.yaml count only when a reader finds their keys, and the rest of the file stays (C13).
func TestAddKeys(t *testing.T) {
	const add = "ids.prefixes.QA: quality\n"
	for old, want := range map[string]string{
		"":                         add,
		"{}":                       add,
		"# mine\n{}\n":             "# mine\n" + add,
		"# mine\n{ } # none\n":     "# mine\n# none\n" + add,
		"---\r\n{}\r\n":            "---\r\n" + add,
		"a: {}\nb: |\n  {}":        "a: {}\nb: |\n  {}\n" + add,
		"a: [broken\n":             "a: [broken\n" + add,
		"{a: 1}\n":                 "",
		"--- {}\n":                 "",
		"a: 1\n...\n":              "",
		"ids.prefixes.QA: other\n": "",
	} {
		got, err := AddKeys([]byte(old), add)
		if string(got) != want || (err != nil) != (want == "") {
			t.Errorf("%q: %q, %v; want %q", old, got, err, want)
		}
	}
}
