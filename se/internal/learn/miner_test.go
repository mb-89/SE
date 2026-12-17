package learn

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// E9: a tool call is its verb: the tool, and for a shell call the command and its first argument, paths masked,
// with a leading cd and variable assignments dropped.
func TestVerb(t *testing.T) {
	for cmd, want := range map[string]string{
		"go vet ./...":                   "Bash:go vet",
		"git status":                     "Bash:git status",
		"cd /tmp/x && GOFLAGS=-v go vet": "Bash:go vet",
		"cp ch6/a.md /tmp/b":             "Bash:cp <path>",
		"make|tee log":                   "Bash:make",
		"./run.sh --fast":                "Bash:<path> --fast",
		"":                               "Bash",
	} {
		in, _ := json.Marshal(map[string]string{"command": cmd})
		if got := verb("Bash", in); got != want {
			t.Errorf("%q: %q, want %q", cmd, got, want)
		}
	}
	if got := verb("mcp__board__db_list", nil); got != "db_list" {
		t.Errorf("MCP: %q", got)
	}
	if got := verb("Read", json.RawMessage(`{"file_path":"/x"}`)); got != "Read" {
		t.Errorf("Read: %q", got)
	}
}

// toolCall is a Claude Code transcript line with one tool call.
func toolCall(tool, command string) string {
	b, _ := json.Marshal(map[string]any{"type": "assistant", "timestamp": "2026-12-08T10:00:00Z", "message": map[string]any{
		"role": "assistant", "content": []any{map[string]any{"type": "tool_use", "name": tool, "input": map[string]string{"command": command}}}}})
	return string(b)
}

// F23: a sequence of 3 to 5 verbs seen 3 times is a tool proposal; seen twice it is a repeated sequence; a part of
// a longer sequence seen as often is left out; sequences do not cross chats; a verb repeated is no sequence.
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

// C31 use 1, F22, UC9 f1: the retro asks about each tool proposal on the terminal and reads one answer each; it
// counts the refusals of the op log since the last retro with a sample, names a transcript it cannot read and works
// from the rest, and ends with "Anything else?".
func TestRetroReport(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	h := harness.NewFake(nil)
	x := sio.IO{Files: tree, VCS: g, Harness: h, Env: map[string]string{}, Clock: clock.NewFake(time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC))}
	var calls []string
	for range 3 {
		calls = append(calls, toolCall("Bash", "go vet ./..."), toolCall("Bash", "git status"), toolCall("Read", ""))
	}
	for range 3 {
		calls = append(calls, toolCall("Bash", "ls"), toolCall("Bash", "make x"), toolCall("Edit", ""))
	}
	h.Chats["c1"] = calls
	h.Chats["c2"] = []string{"not JSON", `{"type":"user","timestamp":"2026-12-08T10:00:00Z"}`}
	for i := range 5 {
		if _, err := Log(x, "hook", "PreToolUse Bash rm -rf "+string(rune('a'+i)), "refused", "rule=se-009"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Log(x, "cli", "se state", "ok"); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	a := Retro(x, []string{"claude"}, 20, nil, cli.Term{In: strings.NewReader("n\ny\n"), Out: &out})
	if a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	asked := out.String()
	if !strings.HasPrefix(asked, "retro 1: most time: no step measured; ") || !strings.Contains(asked, ", 2 tool proposals, 0 rules to switch off; accept each?\n") ||
		!strings.Contains(asked, "proposal: go vet ./... -> git status -> Read (3 times). Accept? [y/N]") ||
		strings.Count(asked, "[y/N]") != 2 {
		t.Fatalf("asked %q", asked)
	}
	lines := strings.Split(a.Result, "\n")
	if !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "accepted: proposal: ls -> make x -> Edit (3 times)") }) ||
		!slices.Contains(lines, "  2026-12-08T09:00:00Z hook PreToolUse Bash rm -rf c rule=se-009") ||
		!strings.HasPrefix(lines[len(lines)-6], "refusals since the start: 5; a sample") || lines[len(lines)-2] != "Anything else?" {
		t.Fatalf("report %q", a.Result)
	}
	if !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
		return strings.HasPrefix(n.Cause, "the transcript of chat c2 cannot be read: 1 of 2 lines are not JSON")
	}) {
		t.Fatalf("warnings %+v", a.Warnings)
	}
	if b, _ := tree.Read(retrosDir + "/retro-1.md"); !strings.HasPrefix(string(b), "---\nformat: retro/1\n---\n\n# Retro 1\n") ||
		!strings.Contains(string(b), "\naccepted: proposal: ls -> make x -> Edit (3 times)") {
		t.Fatalf("report %q", b)
	}
}
