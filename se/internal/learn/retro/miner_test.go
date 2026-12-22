package retro

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// E9: a tool call is its verb. A shell line is named by the program that takes its time, not by the first word.
func TestVerb(t *testing.T) {
	for cmd, want := range map[string]string{
		"go vet ./...":                           "go vet",
		"git status":                             "git status",
		"cd /tmp/x && GOFLAGS=-v go vet":         "go vet",
		"cp ch6/a.md /tmp/b":                     "cp",
		"make|tee log":                           "make",
		"./run.sh --fast":                        "run.sh",
		"sh /tmp/x/run.sh":                       "sh <path>",
		"sed -i 's/a(b); c/d/' f; se test se":    "se test",
		"go vet ./...; cd ..; se test se/a":      "se test",
		"grep -n \"x|y\" f | head":               "grep",
		"ls 2>&1 >out.txt":                       "ls",
		"cat > a.sh <<'E'\nrm -rf x\nE\nsh a.sh": "sh <path>",
		"for n in 1 2; do gh api repos/$n; done": "gh api",
		"":                                       "shell",
		"cd /":                                   "shell",
	} {
		in, _ := json.Marshal(map[string]string{"command": cmd})
		if got, _ := verb("Bash", in); got != want {
			t.Errorf("%q: %q, want %q", cmd, got, want)
		}
	}
	if got, _ := verb("mcp__board__db_list", nil); got != "db_list" {
		t.Errorf("MCP: %q", got)
	}
	if got, _ := verb("Read", json.RawMessage(`{"file_path":"/x"}`)); got != "Read" {
		t.Errorf("Read: %q", got)
	}
}

// The person reads the one command that takes the time of its line, in full.
func TestVerbText(t *testing.T) {
	for cmd, want := range map[string]string{
		"cd /home/x/SE; S=/tmp/y\ngo vet  ./a | tail -3": "go vet ./a",
		"cat > f <<'E'\nse test no\nE\nse test 'a b'":    "se test a b",
		"grep -n x f; cat g":                             "grep -n x f",
	} {
		in, _ := json.Marshal(map[string]string{"command": cmd})
		if _, got := verb("Bash", in); got != want {
			t.Errorf("%q: %q, want %q", cmd, got, want)
		}
	}
	if _, got := verb("Read", json.RawMessage(`{"file_path":"/x/y.md"}`)); got != "Read y.md" {
		t.Errorf("Read: %q", got)
	}
}

// F23: a sequence of 3 to 5 verbs seen twice is a repeated sequence; a part of a longer sequence seen as often is
// left out; sequences do not cross chats; a verb repeated is no sequence.
func TestMine(t *testing.T) {
	abc := strings.Fields("A B C A B C A B C")
	got := mine([][]string{abc})
	var names []string
	for _, s := range got {
		names = append(names, strings.Join(s.Verbs, "")+":"+string(rune('0'+s.Count)))
	}
	if want := []string{"ABC:3", "ABCAB:2", "BCABC:2"}; !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	if got := mine([][]string{strings.Fields("A B C"), strings.Fields("A B C")}); len(got) != 1 || got[0].Count != 2 {
		t.Fatalf("two chats: %+v", got)
	}
	if got := mine([][]string{strings.Fields("A B"), strings.Fields("C A B C")}); len(got) != 0 {
		t.Fatalf("across chats: %+v", got)
	}
	if got := mine([][]string{strings.Fields("A A A A A A A A A")}); len(got) != 0 {
		t.Fatalf("one verb: %+v", got)
	}
}
