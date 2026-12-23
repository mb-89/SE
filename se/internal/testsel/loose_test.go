package testsel

import (
	"testing"

	sio "se/internal/io"
)

// looks counts how often a run asks Git what differs from HEAD.
type looks struct {
	sio.VersionControl
	n int
}

func (l *looks) Changed(base string) ([]string, error) {
	if base == "HEAD" {
		l.n++
	}
	return l.VersionControl.Changed(base)
}

// A caller that has just asked Git what differs from HEAD gives it to the run, which asks only after the tests. A file that
// came since the caller asked, before the tests or by them, takes the mark from the pass: it proves nothing of this tree.
func TestSelectTakesWhatTheCallerKnows(t *testing.T) {
	for _, c := range []struct {
		name          string
		loose         []string
		before, while bool // a new file comes before the run, or while the tests run
		asks          int  // before the tests run
		marked        bool
	}{
		{"the run asks", nil, true, false, 1, true},
		{"the caller knows of no file", []string{}, false, false, 0, true},
		{"the caller knows the file", []string{"new.txt"}, true, false, 0, true},
		{"a file came since", []string{}, true, false, 0, false},
		{"a test writes", []string{}, false, true, 0, false},
	} {
		x, tree, p, _ := goWorld(t)
		base, err := x.VCS.Head("HEAD") // a push compares with a commit
		if err != nil {
			t.Fatal(err)
		}
		g, asked := &looks{VersionControl: x.VCS}, 0
		x.VCS = g
		p.TeachProgram("go", func([]string, string) sio.Result {
			asked = g.n
			if c.while {
				_ = tree.Seed("new.txt", []byte("n\n"))
			}
			return sio.Result{Stdout: `{"Action":"pass","Package":"m/b","Test":"TestB"}` + "\n"}
		})
		if c.before {
			_ = tree.Seed("new.txt", []byte("n\n"))
		}
		o, err := Select(x, base.ID, []string{"b/b.go"}, "t1", c.loose)
		if err != nil || len(o.Tests) == 0 {
			t.Fatalf("%s: %+v %v", c.name, o, err)
		}
		for _, r := range o.Tests {
			if asked != c.asks || (r.Rest != "") != c.marked {
				t.Errorf("%s: asked %d times, want %d; mark %q of %s, want one: %v", c.name, asked, c.asks, r.Rest, r.ID, c.marked)
			}
		}
	}
}
