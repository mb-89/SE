package help

import (
	"io/fs"
	"strings"
	"testing"

	processfiles "se/process"
)

// Each method card is found by its name, with its text.
func TestEachMethodIsFound(t *testing.T) {
	files, err := fs.Glob(processfiles.Guidance, methodsDir+"/*.md")
	more, _ := fs.Glob(processfiles.Cards, "cards/*.md")
	es := MethodEntries()
	if err != nil || len(es) == 0 || len(es) != len(files)+len(more) {
		t.Fatalf("%d entries of %d files, %v", len(es), len(files), err)
	}
	all := append(builtin(t), es...)
	for _, l := range Answer(all, "structure of decisions").Lines { // a list has one line for each
		if strings.Contains(l, "\n") {
			t.Errorf("a line of a list: %q", l)
		}
	}
	for _, e := range es {
		a := Answer(all, e.Topic)
		if got := a.Text; !strings.Contains(got, strings.TrimSpace(strings.Split(e.Text, "\n")[1])) {
			t.Errorf("se help %s: %q", e.Topic, got)
		}
	}
}
