package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"se/internal/resolve"
)

// A command that SE had is refused with what to do in its place, whatever words come with it. One that is back is no longer
// asked for here, and a word that only begins like it is an unknown one.
func TestACommandThatIsGoneSaysWhatToDo(t *testing.T) {
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	line := Line{Tools: reg}
	if !slices.IsSortedFunc(Gone(), func(a, b GoneCommand) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("the list is not in the order of the names")
	}
	for _, g := range Gone() {
		if _, back := reg.Get(g.Name); back {
			continue
		}
		for _, rest := range [][]string{nil, {"add", "x"}, {"-h"}} {
			var out, errs bytes.Buffer
			code, ok := line.Run(append(strings.Fields(g.Name), rest...), &out, &errs)
			if !ok || code != 2 || !strings.HasPrefix(errs.String(), "se: refused: cli-006: se "+g.Name+" is gone; ") || !strings.Contains(errs.String(), "; remedy: "+g.Do) {
				t.Errorf("se %s %v: %d %v %q %q", g.Name, rest, code, ok, out.String(), errs.String())
			}
		}
	}
	if code, ok := line.Run([]string{"raiders"}, &bytes.Buffer{}, &bytes.Buffer{}); ok {
		t.Errorf("se raiders: %d; want an unknown command", code)
	}
}
