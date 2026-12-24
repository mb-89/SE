package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/agent/statusbar"
)

// aboveRig is a rig with a folder above proj, rig (both of SE), theirs (of the flow alone) and other (of nobody here).
func aboveRig(t *testing.T) (r *faultRig, folder string) {
	t.Helper()
	r = newFaultRig(t)
	folder = filepath.Dir(r.proj)
	for p, text := range map[string]string{"rig/se.yaml": "project:\n  name: rig\n", "theirs/.flow/flow.html": "x", "other/a.md": "x"} {
		p = filepath.Join(folder, filepath.FromSlash(p))
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"rig", "theirs", "other"} {
		if out, err := exec.Command("git", "init", "-q", filepath.Join(folder, n)).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
	}
	return r, folder
}

// folders gives the feeds of the folders above projects.
func (r *faultRig) folders() map[string]statusbar.Feed {
	b, _ := os.ReadFile(filepath.Join(filepath.Dir(r.proj), "home", ".se", statusbar.FoldersFile))
	all := map[string]statusbar.Feed{}
	_ = json.Unmarshal(b, &all)
	return all
}

// SE_REAL=1, F1.b and IF4.a: a session starts in an empty folder, and the agent makes a project one folder down. The end of
// that tool call is enough for the bar to show it, also when the shell went into it. So it is for a second project, whose
// call ends in it. No message of the person comes in between.
func TestRealTheBandSeesANewProject(t *testing.T) {
	r := newFaultRig(t)
	for _, inside := range []bool{false, true} {
		up := filepath.Join(filepath.Dir(r.proj), fmt.Sprintf("up-%v", inside))
		if err := os.MkdirAll(up, 0o700); err != nil {
			t.Fatal(err)
		}
		r.post(up, "SessionStart", "", nil)
		r.post(up, "PostToolUse", "Bash", map[string]any{"command": "ls"}) // it finds none, as the look at the start did
		time.Sleep(time.Second)
		for i, name := range []string{"rig", "second"} {
			top := filepath.Join(up, name)
			if i == 0 && !inside { // the folder first, with one call, and the project in it with the next
				if err := errors.Join(os.MkdirAll(top, 0o700), os.MkdirAll(filepath.Join(up, "theirs", "src"), 0o700)); err != nil {
					t.Fatal(err)
				}
				r.post(up, "PostToolUse", "Bash", map[string]any{"command": "mkdir " + name})
				time.Sleep(time.Second)
			}
			if err := errors.Join(os.MkdirAll(top, 0o700), os.WriteFile(filepath.Join(top, "se.yaml"), []byte("project:\n  name: "+name+"\n"), 0o600)); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("git", "init", "-q", top).CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
			cwd := up
			if inside || i > 0 {
				cwd = top
			}
			r.post(cwd, "PostToolUse", "Bash", map[string]any{"command": "se new " + name})
			r.until("the bar shows "+name, 10*time.Second, func() bool {
				ps := r.folders()[up].Projects
				return len(ps) == i+1 && ps[i].Name == name
			})
		}
	}
}

// SE_REAL=1: a session starts in the folder above its checkouts, as in the cloud with several repositories. The feed of
// that folder has the projects below it, and SE writes nothing in the folder.
func TestRealTheBandAboveProjects(t *testing.T) {
	r, folder := aboveRig(t)
	for name, n := range map[string]int{"rig": 3, "theirs": 4} { // as the tool of the flow writes it
		p := filepath.Join(folder, "home", ".cache", "se-flow", "acme__"+name+".waiting.json")
		cards := strings.TrimSuffix(strings.Repeat(`{"card": "acme/x#1", "state": "wait-output"},`, n), ",")
		text := fmt.Sprintf(`{"read": %q, "waiting": [%s]}`, time.Now().UTC().Format(time.RFC3339), cards)
		if out, err := exec.Command("git", "-C", filepath.Join(folder, name), "remote", "add", "origin", "https://github.com/acme/"+name).CombinedOutput(); err != nil {
			t.Fatalf("git remote add: %v\n%s", err, out)
		}
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	r.post(folder, "SessionStart", "", nil)
	var f statusbar.Feed
	defer func() { t.Logf("the feed: %+v", f) }()
	r.until("the feed has the three projects", 30*time.Second, func() bool {
		f = r.folders()[folder]
		return len(f.Projects) == 3 && len(f.Projects[0].Counts) > 5 && f.Counts["Q"] == 7 && len(f.Projects[1].Counts) > 5
	})
	if p := f.Projects; p[0].Name != "proj" || p[1].Name != "rig" || p[2].Name != "theirs" || p[2].Step != statusbar.Flow || f.Counts["I"] != p[0].Counts["I"]+p[1].Counts["I"] {
		t.Error("the feed is not the sum of its projects")
	}
	link := filepath.Join(folder, "run", "up") // the person's name of the folder is not the one that git gives
	if os.Symlink(folder, link) == nil {       // Windows may refuse it
		r.post(link, "SessionStart", "", nil)
		r.until("the feed under the other name has the same counts", 30*time.Second, func() bool {
			all := r.folders()
			return all[link].Counts["Q"] == 7 && all[folder].Counts["Q"] == 7
		})
	}
	if _, err := os.Stat(filepath.Join(folder, ".se")); err == nil {
		t.Error("SE wrote in the folder above the projects")
	}
}

// bashName gives the name that Git Bash has for a folder: /c/a for C:\a. On another system it is the same.
func bashName(dir string) string {
	if v := filepath.VolumeName(dir); len(v) == 2 {
		dir = "/" + strings.ToLower(v[:1]) + dir[2:]
	}
	return filepath.ToSlash(dir)
}

// SE_REAL=1: in a session above the projects each call is of the project whose folder it works in or writes to: that
// project's sentinel judges it, and its checks answer an edit. A call that touches none of them has no rule of SE.
func TestRealACallAboveProjectsIsOfItsProject(t *testing.T) {
	r, folder := aboveRig(t)
	rig := filepath.Join(folder, "rig")
	bash := func(cwd, line string) string {
		return r.post(cwd, "PreToolUse", "Bash", map[string]any{"command": line})
	}
	for _, c := range []struct {
		cwd, line string
		denied    bool
	}{
		{folder, "cd proj && git push --force origin main", true},
		{folder, "git -C proj push --force origin main", true},
		{folder, `cd "` + rig + `"; git push --force origin main`, true}, // with the slashes of the system
		{folder, "cd '" + rig + "' && git push --force origin main", true},
		{folder, `cd "` + filepath.ToSlash(rig) + `"; git push --force origin main`, true},
		{folder, `cd "` + bashName(rig) + `"; git push --force origin main`, true},
		{folder, `git -C "` + rig + `" push --force origin main`, true},
		{folder, `pushd "` + bashName(rig) + `" && git push --force origin main`, true},
		{r.proj, "cd ../rig && git push --force origin main", true},
		{folder, "cd theirs && git push --force origin main", false},
		{folder, "git push --force origin main", false},
		{folder, "ls proj", false},
	} {
		if got := bash(c.cwd, c.line); strings.Contains(got, "deny") != c.denied {
			t.Errorf("in %s, %s: %s; want denied %v", c.cwd, c.line, got, c.denied)
		}
	}
	for cwd, gone := range map[string]string{folder: "REQ-CCCCC", r.proj: "REQ-DDDDD"} { // a chat hears the same finding once
		p := filepath.Join(folder, "rig", "b.md")
		if err := os.WriteFile(p, []byte("---\nid: REQ-BBBBB\nkind: requirement\ntraces: "+gone+"\n---\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := r.post(cwd, "PostToolUse", "Write", map[string]any{"file_path": p, "content": "x"}); !strings.Contains(got, gone) {
			t.Errorf("a session in %s writes a file of rig with an error: %s; want its finding", cwd, got)
		}
	}
}

// SE_REAL=1: in the folder above the projects se status, se check and se findings answer for each of them, with its name on
// each line. One project of its own answers as before.
func TestRealTheStatusAboveProjects(t *testing.T) {
	r, folder := aboveRig(t)
	in := func(dir string, args ...string) string {
		c := exec.Command(r.se, args...)
		c.Dir, c.Env = dir, r.env
		out, _ := c.CombinedOutput()
		return string(out)
	}
	if err := os.WriteFile(filepath.Join(folder, "rig", "b.md"), []byte("---\nid: REQ-BBBBB\nkind: requirement\ntraces: REQ-CCCCC\n---\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"status"}, {"--chat", "s-1", "status"}, {"status", "E"}, {"check", "--all"}, {"findings", "--open"}} {
		got := in(folder, args...)
		if !strings.Contains(got, "rig: ") || args[0] != "findings" && !strings.Contains(got, "proj: ") {
			t.Errorf("se %v: %s; want the lines of proj and rig", args, got)
		}
		for _, l := range strings.Split(strings.TrimSpace(got), "\n") {
			flow := strings.HasPrefix(l, "theirs: ") && slices.Contains(args, "status") // the one that only se-flow manages
			if !strings.HasPrefix(l, "rig: ") && !strings.HasPrefix(l, "proj: ") && !flow {
				t.Errorf("se %v: the line %q names no project", args, l)
			}
		}
	}
	if got := in(r.proj, "status"); strings.HasPrefix(got, "proj: proj") || !strings.HasPrefix(got, "proj") {
		t.Errorf("in the project: %s", got)
	}
}

// SE_REAL=1: a session in the folder above its projects works on the one that it is in: the hook decides which, the guard of
// that project judges the call, and se in the shell and the agent's tools do what the hook wrote into the call. Before any
// work each asks by the names. An agent cannot switch a guard of a project off from there.
func TestRealAnActAboveProjects(t *testing.T) {
	r, folder := aboveRig(t)
	in := func(stdin, line string) string { // as the shell of the agent runs it
		c := exec.Command("sh", "-c", line)
		c.Dir, c.Env, c.Stdin = folder, append(slices.Clone(r.env), "CLAUDE_CODE_SESSION_ID=s-1", "PATH="+filepath.Dir(r.se)+string(os.PathListSeparator)+os.Getenv("PATH")), strings.NewReader(stdin)
		out, _ := c.CombinedOutput()
		return string(out)
	}
	call := func(tool, key string, input map[string]any) (string, bool) { // the input that the hook sends the tool with
		got := r.post(folder, "PreToolUse", tool, input)
		var a struct {
			Spec struct {
				Input map[string]any `json:"updatedInput"`
			} `json:"hookSpecificOutput"`
		}
		if _ = json.Unmarshal([]byte(got), &a); a.Spec.Input != nil {
			input = a.Spec.Input
		}
		s, _ := input[key].(string)
		return s, got != "deny"
	}
	bash := func(line string) string {
		sent, ok := call("Bash", "command", map[string]any{"command": line})
		if !ok {
			return "deny"
		}
		return in("", sent)
	}
	tool := func() string {
		project, _ := call("mcp__plugin_se_se__se_next", "project", map[string]any{})
		return in(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"se_next","arguments":{"project":"`+project+`"}}}`+"\n", "se mcp")
	}
	const names, off = "proj, rig, theirs", "se cfg set guard.git.force-push off --project --why "
	r.post(folder, "PreToolUse", "Bash", map[string]any{"command": "cd other && ls"}) // the rig worked in proj; other is no project
	for what, got := range map[string]string{"se next": bash("se next"), "the tool se_next": tool()} {
		if !strings.Contains(got, "se-flow manages these checkouts in this folder: theirs") {
			t.Errorf("%s with no project known: %s; want the word of the flow", what, got)
		}
	}
	for _, line := range []string{off + "proj", "se note a gap"} {
		if got := bash(line); !strings.Contains(got, names) {
			t.Errorf("%s with no project known: %s; want the choices", line, got)
		}
	}
	bash("cd rig && ls")
	for what, got := range map[string]string{"se next": bash("se next"), "the tool se_next": tool()} {
		if !strings.Contains(got, "in rig") || strings.Contains(got, "refused") {
			t.Errorf("%s after work in rig: %s", what, got)
		}
	}
	for _, line := range []string{off + "proj", "se --in proj cfg set guard.git.force-push off --project --why x", "sh -c '" + off + "rig'"} {
		if got := bash(line); got != "deny" && !strings.Contains(got, names) {
			t.Errorf("%s: %s; want a refusal", line, got)
		}
	}
	for _, n := range []string{"proj", "rig"} {
		if b, _ := os.ReadFile(filepath.Join(folder, n, "se.yaml")); strings.Contains(string(b), "force-push") {
			t.Errorf("a guard of %s is off: %s", n, b)
		}
	}
	r.until("the prompt has the step of rig", 20*time.Second, func() bool {
		bash("cd rig && ls")
		return strings.Contains(r.post(folder, "UserPromptSubmit", "", nil), "the project rig")
	})
	if err := os.WriteFile(filepath.Join(r.proj, "b.md"), []byte("---\nid: REQ-BBBBB\nkind: requirement\ntraces: REQ-CCCCC\n---\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := bash("se check proj/b.md"); !strings.Contains(got, "REQ-CCCCC") {
		t.Errorf("se check of a file of proj: %s; want its finding", got)
	}
	bash("se doc create pugh proj/docs/x.md")
	if _, err := os.Stat(filepath.Join(r.proj, "proj")); err == nil {
		t.Error("a document of proj stands in proj/proj")
	}
	if got := in("", "se status"); !strings.Contains(got, "theirs: se-flow manages it") {
		t.Errorf("se status: %s; want a line of theirs", got)
	}
	if _, err := os.Stat(filepath.Join(folder, ".se")); err == nil {
		t.Error("SE wrote in the folder above the projects")
	}
}
