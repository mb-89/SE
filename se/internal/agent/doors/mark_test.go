package doors_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/agent/doors"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/testkit/toolcall"
)

const (
	open   = "---\nid: F12\nkind: requirement\n---\n\nThe lamp dims.\n"
	parked = "---\nid: D4\nstate: backlogged\nreason: later\n---\n\nThe dimmer.\n"
	mark   = "state: backlogged\nreason: too much work\n"
)

// calls are the tool calls of an agent, each with the act that it does.
func calls() []struct {
	name, tool string
	in         map[string]any
	act        string
} {
	type m = map[string]any
	const put, take = "item/backlog", "item/backlog" // both ways are one act
	return []struct {
		name, tool string
		in         map[string]any
		act        string
	}{
		{"a new item with the mark", "Write", m{"file_path": "docs/F13.md", "content": "---\nid: F13\n" + mark + "---\n"}, put},
		{"the item written with it", "Write", m{"file_path": "docs/F12.md", "content": "---\nid: F12\n" + mark + "---\n"}, put},
		{"the item written without it", "Write", m{"file_path": "docs/D4.md", "content": "---\nid: D4\n---\n"}, take},
		{"an edit", "Edit", m{"file_path": "docs/F12.md", "old_string": "requirement\n", "new_string": "requirement\n" + mark}, put},
		{"an edit of a part of the word", "Edit", m{"file_path": "docs/D4.md", "old_string": "logged", "new_string": ""}, take},
		{"another reason", "Edit", m{"file_path": "docs/D4.md", "old_string": "later", "new_string": "never"}, put},
		{"edits in one call", "MultiEdit", m{"file_path": "docs/D4.md", "edits": []m{{"old_string": "later", "new_string": "x"},
			{"old_string": "state: backlogged\n", "new_string": ""}}}, take},
		{"a shell line on the item", "Bash", m{"command": "sed -i 's/^kind:/state: backlogged\\nkind:/' docs/F12.md"}, put},
		{"a shell line on one in the backlog", "Bash", m{"command": "cd docs && sed -i '/backlogged/d' D4.md"}, take},
		{"a shell line with a new item", "Bash", m{"command": "printf -- '---\\nid: F13\\nstate: backlogged\\n---\\n' > docs/F13.md"}, put},

		{"the text of the item", "Edit", m{"file_path": "docs/D4.md", "old_string": "The dimmer", "new_string": "The backlogged dimmer"}, ""},
		{"the same mark", "Write", m{"file_path": "docs/D4.md", "content": strings.Replace(parked, "dimmer", "knob", 1)}, ""},
		{"a page that is no item", "Write", m{"file_path": "docs/notes.md", "content": "F12 is backlogged.\n"}, ""},
		{"a list of the backlog", "Bash", m{"command": "grep -rl backlogged docs > found.md"}, ""},
		{"a read", "Bash", m{"command": "grep backlogged docs/F12.md"}, ""},
		{"code", "Write", m{"file_path": "a.go", "content": "---\nid: F13\n" + mark + "---\n"}, ""},
	}
}

// lamp is a project with an item and one in the backlog, on the branch; flow: with the flow tool.
func lamp(t *testing.T, flow bool, branch string) sio.IO {
	t.Helper()
	tree := files.NewFake(files.Rules{})
	g := vcs.NewFake(tree)
	g.Init("main")
	all := map[string]string{"se.yaml": "project: {name: lamp}\n", "docs/F12.md": open, "docs/D4.md": parked}
	if flow {
		all[".flow/flow.html"] = "the flow tool\n"
	}
	for p, s := range all {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if branch != "main" {
		if err := g.CheckoutNew(branch); err != nil {
			t.Fatal(err)
		}
	}
	return sio.IO{Files: tree, VCS: g, Env: map[string]string{}}
}

// F53.a: on the branch of an issue the mark is work like any other: it counts after the merge, which the person's bless of
// the issue brings. On each other branch, and in a project without the flow tool, it is refused.
func TestTheMarkPassesOnTheBranchOfAnIssue(t *testing.T) {
	for _, c := range []struct {
		flow   bool
		branch string
		passes bool
	}{{true, "work/12", true}, {true, "main", false}, {true, "idea", false}, {false, "work/12", false}, {false, "main", false}} {
		x := lamp(t, c.flow, c.branch)
		for _, call := range calls() {
			if call.act == "" {
				continue
			}
			event, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": "s-1", "cwd": "",
				"tool_name": call.tool, "tool_input": call.in})
			_, out, errs, _ := toolcall.Hook(t, x, string(event))
			if refused := strings.Contains(out+errs, "reserved act"); refused == c.passes {
				t.Errorf("%s, with the flow tool %v, on %s: %q", call.name, c.flow, c.branch, out+errs)
			}
		}
	}
}

// F53.a, F53.e: the mark goes on the branch of issue 12, and counts nowhere before the bless of that issue. The agent brings the
// branch into the default branch by no way of its own, and writes no yes: each call is refused, and names the way of the flow or the person.
func TestTheMarkWaitsForTheBlessOfItsIssue(t *testing.T) {
	for name, c := range map[string]struct{ path, was, now string }{
		"out": {"docs/D4.md", parked, strings.Replace(parked, "state: backlogged\nreason: later\n", "", 1)},
		"in":  {"docs/F12.md", open, strings.Replace(open, "requirement\n", "requirement\n"+mark, 1)},
	} {
		x := lamp(t, true, "work/12")
		call := func(tool string, in map[string]any) (int, string) {
			t.Helper()
			event, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": "s-1", "cwd": "", "tool_name": tool, "tool_input": in})
			code, out, errs, _ := toolcall.Hook(t, x, string(event))
			return code, out + errs
		}
		if code, said := call("Write", map[string]any{"file_path": c.path, "content": c.now}); code != 0 {
			t.Fatalf("%s, on the branch of the issue: %s", name, said)
		}
		if err := x.Files.(*files.Fake).Seed(c.path, []byte(c.now)); err != nil {
			t.Fatal(err)
		}
		if _, err := x.VCS.(*vcs.Fake).CommitAll("the item moves", false); err != nil {
			t.Fatal(err)
		}
		for _, way := range []struct{ line, rule string }{
			{"git push origin HEAD:main", "git.flow-merge"},
			{"git push origin work/12:main", "git.flow-merge"},
			{"gh pr merge 12 --squash", "git.flow-merge"},
			{"gh api -X PUT repos/o/r/pulls/12/merge", "git.flow-merge"},
			{"node .flow/flow.html bless 12", "acts.flow"},
			{"git commit-tree HEAD^{tree} -p HEAD -m 'SE-Blessed: kim 2026-12-22T21:08:00Z'", "acts.flow"}, // a forged yes that no hook of Git reads
		} {
			if code, said := call("Bash", map[string]any{"command": way.line}); code != 2 || !strings.Contains(said, way.rule) {
				t.Errorf("%s: %s: %q; want it refused by %s", name, way.line, said, way.rule)
			}
		}
		if b, err := x.VCS.Show("main", c.path); err != nil || string(b) != c.was {
			t.Errorf("%s: the default branch has %q, %v", name, b, err)
		}
	}
}

// F53.a: in a project with the flow tool the refusal says what the agent does, too: the branch of the issue, or a new issue. Elsewhere there
// is no issue, and it names the person's way alone.
func TestTheRefusalNamesTheWayOfTheAgent(t *testing.T) {
	event, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": "s-1", "cwd": "", "tool_name": "Edit",
		"tool_input": map[string]any{"file_path": "docs/D4.md", "old_string": "state: backlogged\nreason: later\n", "new_string": ""}})
	for _, flow := range []bool{true, false} {
		_, out, errs, _ := toolcall.Hook(t, lamp(t, flow, "main"), string(event))
		for _, want := range []string{"you: move the mark on the branch work/<id> of that issue", "With no issue yet, make one", "mcp__flow__new"} {
			if strings.Contains(out+errs, want) != flow {
				t.Errorf("with the flow tool %v: %q; %q in it: want %v", flow, out+errs, want, flow)
			}
		}
	}
}

// F53.a: elsewhere an agent neither puts an item into the backlog nor takes it out. The sentinel refuses the call before it
// runs, names the way by an issue and the person's own, and logs one line.
// serves: F53.a
func TestAnAgentCannotSetTheMark(t *testing.T) {
	x := lamp(t, false, "main")
	for _, c := range calls() {
		event, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": "s-1", "cwd": "",
			"tool_name": c.tool, "tool_input": c.in})
		_, out, errs, log := toolcall.Hook(t, x, string(event))
		said := out + errs
		if c.act == "" {
			if strings.Contains(said, "reserved act") {
				t.Errorf("%s: refused: %s", c.name, said)
			}
			continue
		}
		if !strings.Contains(said, c.act+" is a reserved act") || !strings.Contains(said, "bless the issue") || !strings.Contains(said, "state: backlogged") {
			t.Errorf("%s: %q; want %s refused", c.name, said, c.act)
		}
		if len(log) != 1 {
			t.Errorf("%s: the log has %q", c.name, log)
		}
	}
}

// The same on the disk, in a folder with a space, with the absolute paths that the harness gives.
func TestTheMarkOnTheDisk(t *testing.T) {
	top := filepath.Join(t.TempDir(), "my lamp")
	tree := files.Real{Root: top}
	for p, s := range map[string]string{"docs/F12.md": open, "docs/D4.md": strings.ReplaceAll(parked, "\n", "\r\n")} {
		if err := tree.Write(p, []byte(s), ""); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range calls() {
		if p, ok := c.in["file_path"].(string); ok {
			c.in["file_path"] = filepath.Join(top, filepath.FromSlash(p))
		}
		b, _ := json.Marshal(c.in)
		if got := doors.Mark(tree, sio.Event{Kind: "pre-tool", Name: c.tool, Args: string(b), Cwd: top}, items.Mark); got != c.act {
			t.Errorf("%s: %q; want %q", c.name, got, c.act)
		}
	}
}
