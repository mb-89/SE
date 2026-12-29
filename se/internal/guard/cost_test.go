package guard

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/files"
	"se/internal/resolve"
	"se/internal/testkit/cost"
)

// longest gives the lines that cost the check most, each longer than an agent sends one: a file of a megabyte in the line, thousands
// of commands, and a removal of 40,000 files. The bounds of the readers (bound_test.go) end the lines that grow.
func longest() map[string]string {
	var files strings.Builder
	for i := range 40_000 {
		if i%1900 == 0 {
			files.WriteString("; rm ")
		}
		fmt.Fprintf(&files, "d%d/e%d.go ", i%1900, i)
	}
	return map[string]string{
		"a file of 1 MB":  "cat > a.py <<'E'\n" + strings.Repeat("def f(a): return g(a, 'b') # x\n", 33_000) + "E\npython3 a.py",
		"900 commands":    strings.Repeat("git -C a status; ", 900) + "ls",
		"files by number": "ls" + files.String(),
	}
}

// The person on #3030: "No timeout. But tool calls should be quick". A call waits for its check, so the check has a number to hold: with
// the rules of SE and the files on the disk, 5 ms for a usual line, and a second for the longest one (the target is two). It is counted
// in instructions (DEC-U38), so that a slow machine makes no red test. What Git does for a commit or a push is not in it.
func TestTheCheckOfACallIsQuick(t *testing.T) {
	t.Parallel()
	x := newTable(t, "work")
	x.place.Unhooked = true
	table := resolve.BuiltinTable()
	x.place.Dir = t.TempDir()
	disk := files.Real{Root: x.place.Dir, Rules: files.Rules{Owners: files.Owners(table.Owners), Local: table.Local, Install: "/home/p/.se", Home: "/home/p", Temp: "/tmp"}}
	op := func(name, line string) cost.Op {
		return cost.Op{Name: name, Run: func() {
			x.place.Files = disk.Glance()
			a := action("agent", "hook", "bash", line)
			Where(a, x.place.Env) // the hook asks which projects the line works in
			x.verdict(t, a)
		}}
	}
	usual := "cd se && go build ./... && git diff --stat | head -20; grep -rn 'func Test' internal | wc -l"
	x.verdict(t, action("agent", "hook", "bash", usual)) // the first call reads the manifests
	cost.AtMost(t, "a usual line", 5*time.Millisecond, op("", usual).Run)
	t.Run("the longest", func(t *testing.T) {
		var ops []cost.Op
		lines := longest()
		for _, name := range slices.Sorted(maps.Keys(lines)) {
			ops = append(ops, op(name, lines[name]))
		}
		cost.EachAtMost(t, time.Second, ops...)
	})
}
