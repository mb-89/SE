package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/resolve"
	"se/internal/testkit/real"
)

// startsLog names the file that gets a line for each start of a program that SE knows outside itself. Such a program is
// this test binary under the name of the program: it writes its line, then runs the real one, whose path is in the
// variable startsReal and the name.
const (
	startsLog  = "STARTS_LOG"
	startsReal = "STARTS_REAL_"
	startsSlow = "STARTS_SLOW" // names a file with the time that each start waits, while it is there (slowGit)
)

func TestMain(m *testing.M) {
	name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	program := os.Getenv(startsReal + name)
	if program == "" {
		os.Exit(m.Run())
	}
	if f, err := os.OpenFile(os.Getenv(startsLog), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		line := strconv.Itoa(os.Getppid()) + " " + name
		for i := 1; i < len(os.Args); i++ {
			if name == "git" && strings.EqualFold(os.Args[i], "-c") { // the folder and the settings, which each call of git has
				i++
				continue
			}
			line += " " + strings.ReplaceAll(os.Args[i], "\n", " ")
		}
		_, _ = f.WriteString(line + "\n")
		_ = f.Close()
	}
	if b, err := os.ReadFile(os.Getenv(startsSlow)); err == nil {
		wait, _ := time.ParseDuration(string(b))
		time.Sleep(wait)
	}
	c := exec.Command(program, os.Args[1:]...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil && c.ProcessState == nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(c.ProcessState.ExitCode())
}

// A start of a program is slow on many machines, so each action of a session has a budget of starts (SE_REAL=1): the
// daemon, its module host and one git process stay, and answer from what they know. The count is of the commands of the
// hook rows and of each git, go and claude that SE starts, also in the daemon. A start more than the budget names the
// programs: take it out, or say here why it must be.
func TestRealProgramStarts(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the built se and its daemon: SE_REAL=1")
	}
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	t.Parallel() // the two budget tests mostly wait, and a package has ten minutes
	tmp := t.TempDir()
	home, proj, run, bin, shims := filepath.Join(tmp, "home"), filepath.Join(tmp, "proj"), filepath.Join(tmp, "run"), filepath.Join(tmp, "bin"), filepath.Join(tmp, "shims")
	for _, d := range []string{home, filepath.Join(proj, "a"), filepath.Join(proj, "tests"), run, bin, shims} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se := real.BuildSE(t, bin)
	real.Build(t, bin, "se-hook", "se/cmd/se-hook")
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return strings.HasPrefix(k, "XDG_") || strings.HasPrefix(k, "GIT_") || strings.HasPrefix(k, "SE_") || strings.HasPrefix(k, "CLAUDE") || strings.EqualFold(k, "PATH")
	})
	log := filepath.Join(tmp, "starts.log")
	env = append(env, "HOME="+home, "USERPROFILE="+home, hub.DirEnv+"="+run, startsLog+"="+log, "CLAUDE_ENV_FILE="+filepath.Join(tmp, "env.sh"),
		"PATH="+shims+string(os.PathListSeparator)+os.Getenv("PATH"))
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	me, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"git", "go", "claude"} {
		p, err := exec.LookPath(name)
		if name == "claude" { // a start of it counts, and the real one stays out
			p = se
		} else if err != nil {
			t.Skip("no " + name + " here")
		}
		if name == "go" { // go finds its folder by the path of the program
			env = append(env, "GOROOT="+strings.TrimSpace(output(t, p, "env", "GOROOT")), "GOCACHE="+strings.TrimSpace(output(t, p, "env", "GOCACHE")), "GOFLAGS=")
		}
		env = append(env, startsReal+name+"="+p)
		if err := os.WriteFile(filepath.Join(shims, programs.Real{}.File(name)), me, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	daemon := hub.Real{Dir: run, Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
	t.Cleanup(func() { // the daemon of this test only
		if st, err := daemon.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	})
	sh := func(in, name string, args ...string) string {
		c := exec.Command(name, args...)
		c.Dir, c.Env, c.Stdin = proj, env, strings.NewReader(in)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v: %s", name, args, err, out)
		}
		return string(out)
	}
	write := func(p, s string) {
		if err := os.WriteFile(filepath.Join(proj, p), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[user]\n\tname = t\n\temail = t@example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	write("se.yaml", "{}\n")
	write(".gitignore", "/.se/\n/tests/now\n")
	write("go.mod", "module p\n\ngo 1.24\n")
	write("a/a.go", "// traces: a\npackage a\n\nfunc A() int { return 1 }\n")
	write("a/a_test.go", "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A() != 1 {\n\t\tt.Fatal(\"A\")\n\t}\n}\n")
	write("notes.md", "# Notes\n\nShort.\n")
	far := filepath.Join(tmp, "far.git")
	git := func(args ...string) { sh("", "git", args...) }
	git("init", "-q", "--bare", "-b", "main", far)
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-qm", "start")
	git("remote", "add", "origin", far)
	git("push", "-q", "-u", "origin", "main")
	git("checkout", "-qb", "work")

	// count runs the action do and gives the programs that it started, once the daemon is quiet. It is quiet from the end of one action to the
	// begin of the next, so a start that comes later still counts, for the next one.
	before := 0
	count := func(do func() (commands int)) (int, []string) {
		read := func() []string {
			b, _ := os.ReadFile(log)
			return strings.Split(strings.TrimSpace(string(b)), "\n")
		}
		quiet := func() []string {
			ls := read()
			for still := 0; still < 40; still++ {
				time.Sleep(50 * time.Millisecond)
				if now := read(); len(now) != len(ls) {
					ls, still = now, 0
				}
			}
			return ls
		}
		if before == 0 {
			before = len(quiet())
		}
		n := do()
		all := quiet()
		ls := all[before:]
		before = len(all)
		return n + len(ls), ls
	}
	event := func(name, tool string, fields string) func() int {
		return func() (commands int) {
			in := `{"session_id":"s-1","cwd":` + real.JSON(proj) + `,"hook_event_name":"` + name + `"` + fields + `}`
			for _, row := range resolve.BuiltinTable().Hooks {
				if row.Event != name || row.Matcher != "" && !slices.Contains(strings.Split(row.Matcher, "|"), tool) {
					continue
				}
				if !row.Door {
					args := strings.Fields(strings.ReplaceAll(row.Command, "{install}/bin", filepath.ToSlash(bin)))
					sh(in, args[0], args[1:]...)
					commands++
					continue
				}
				post(t, run, in)
			}
			return commands
		}
	}
	call := func(name, tool, file, more string) func() int {
		return event(name, tool, `,"tool_name":"`+tool+`","tool_input":{"file_path":`+real.JSON(filepath.Join(proj, file))+more+`}`)
	}
	edit := func(file, text string) func() int {
		return func() int {
			n := call("PreToolUse", "Write", file, `,"content":"x"`)()
			write(file, text)
			return n + call("PostToolUse", "Write", file, `,"content":"x"`)()
		}
	}
	bash := func(line string) func() int {
		return event("PreToolUse", "Bash", `,"tool_name":"Bash","tool_input":{"command":"`+line+`"}`)
	}
	// commit makes a commit. It changes where the steps stand, which SE works out at the turn of a minute, or at once when a
	// file of a step changes. The change here makes it come in the row of the commit, and in no other.
	commit := func(text string) func() int {
		return func() int {
			if s := time.Now().Second(); s > 50 {
				time.Sleep(time.Duration(61-s) * time.Second)
			}
			git("add", "-A")
			git("commit", "--allow-empty", "-qm", text)
			write("tests/now", text)
			return 0
		}
	}
	command := func(args ...string) func() int { return func() int { sh("", se, args...); return 1 } }

	host := func() int {
		st, err := daemon.Standing()
		if err != nil {
			t.Fatal(err)
		}
		return real.ChildWith(st.Pid, "se", "sentinel")
	}
	const long = "This sentence goes on and on and on and on and on and on and on and on and on and on and on and on until it ends.\n"
	type row struct {
		what   string
		do     func() int
		budget int
	}
	check := func(rows ...row) {
		for _, c := range rows {
			n, started := count(c.do)
			t.Logf("%s: %d", c.what, n)
			if n > c.budget {
				t.Errorf("%s starts %d programs; want %d at most. Beside the command it is:\n%s", c.what, n, c.budget, strings.Join(started, "\n"))
			}
		}
	}
	// The hook starts the daemon and the module host. Each of the two asks git where the project is, what its settings
	// are, for its history, and how the tree is.
	check(row{"the first session start, which starts the daemon", event("SessionStart", "", `,"source":"startup"`), 17})
	was := host()
	check([]row{
		{"a session start", event("SessionStart", "", `,"source":"startup"`), 1},
		// The parts of the daemon look at each minute, for a new release, a due retro and the queue.
		{"a minute with no work", func() int { time.Sleep(40 * time.Second); return 0 }, 0},
		{"a prompt", event("UserPromptSubmit", "", `,"prompt":"go on"`), 0},
		{"a tool call", bash("git status"), 0},
		// The sentinel has 1.8 s for each: a git that it waits for can let the call through as not checked.
		// One git tells where the push goes. For a public host two more read what it sends: its tag, and its commits.
		// The git that reads the commits ends after a minute with no ask. On a slow machine that minute is over here, and it starts again.
		{"the sentinel of a push", bash("git push origin main"), 2},
		{"the sentinel of a commit and a push", bash("git commit -am x && git push"), 2}, // where it goes, and which files the commit takes
		{"the first edit of a text", edit("notes.md", "# Notes\n\n"+long), 0},
		{"an edit of a text", edit("notes.md", "# Notes\n\nFine.\n"), 0},
		{"the first edit of a Go file", edit("a/a.go", "// traces: a\npackage a\n\n// A gives one.\nfunc A() int { return 1 }\n"), 3}, // the one reader of Git starts (what the last commit holds, for chk-003), go lists the packages, and git says for the kept list which files differ: the next start of SE asks no go. The hook does not wait for git
		{"an edit of a Go file", edit("a/a.go", "// traces: a\npackage a\n\n// A gives 1.\nfunc A() int { return 1 }\n"), 0},
		// What SE knows does not hold for these: go lists the packages again, and git says whether it knows the new file.
		{"an edit with a new import", edit("a/a.go", "// traces: a\npackage a\n\nimport \"strings\"\n\n// A gives 1.\nfunc A() int { return len(strings.TrimSpace(\"x\")) }\n"), 2},
		{"a new Go file", edit("a/b.go", "// traces: a\npackage a\n\nfunc B() int { return 1 }\n"), 2},
		{"an edit of it", edit("a/b.go", "// traces: a\npackage a\n\nfunc B() int { return 2 }\n"), 0},
		{"a new text", edit("more.md", "# More\n\nShort.\n"), 2},
		{"an edit of the new text", edit("more.md", "# More\n\nFine.\n"), 0},
		{"a prompt after these edits", event("UserPromptSubmit", "", `,"prompt":"go on"`), 0},
		// A test names a requirement: with the prompt SE tells what a change of the text opens. Git compares the texts after
		// the edit, so the prompt waits for nothing.
		{"a requirement and its test", func() int {
			return edit("req.md", "# Requirements\n\n- R1: a day costs at most 15 euros\n")() +
				edit("a/r_test.go", "package a\n\nimport \"testing\"\n\n// serves: R1\nfunc TestR(t *testing.T) {}\n")()
		}, 8},
		{"a prompt after a change of a text", event("UserPromptSubmit", "", `,"prompt":"go on"`), 0},
		{"an edit of the test", edit("a/r_test.go", "package a\n\nimport \"testing\"\n\n// serves: R1\nfunc TestR(t *testing.T) { _ = 1 }\n"), 2},
		{"a prompt after an edit of the test", event("UserPromptSubmit", "", `,"prompt":"go on"`), 0},
		// The state of the project is what changed since the checkpoints: git compares the files with the commits.
		{"before a compaction", event("PreCompact", "", `,"trigger":"auto"`), 5},
		{"a session start after it", event("SessionStart", "", `,"source":"compact"`), 3},
		{"se status", command("status"), 2},
		{"se check --all", command("check", "--all"), 4},
		{"a commit", commit("the work"), 12},
		{"se push", command("push"), 36},
		{"the end of a session", event("SessionEnd", "clear", `,"reason":"clear"`), 11},
		// After a commit SE asks git once what is in it, and what is left. Most of it is no hook's work, so nothing waits.
		{"the next commit", commit("more"), 12},
		{"a prompt and two edits after a commit", func() int {
			return event("UserPromptSubmit", "", `,"prompt":"go on"`)() +
				edit("a/b.go", "// traces: a\npackage a\n\nfunc B() int { return 3 }\n")() + edit("more.md", "# More\n\nGood.\n")()
		}, 5},
	}...)
	if now := host(); now != was {
		t.Errorf("the module host is process %d now and was %d; want one for the whole session", now, was)
	}
	check(row{"se next", command("next"), 6}, // it looks at the tree of now
		row{"the session start after a clear", event("SessionStart", "", `,"source":"clear"`), 5},
		row{"a prompt after a restart of the daemon", func() int {
			st, err := daemon.Standing()
			if err != nil {
				t.Fatal(err)
			}
			real.StopHub(st.Pid)
			return command("status")() + event("UserPromptSubmit", "", `,"prompt":"go on"`)()
		}, 34})
}

// output gives what the program p says.
func output(t *testing.T, p string, args ...string) string {
	t.Helper()
	b, err := exec.Command(p, args...).Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// post sends the hook event in to the door of the daemon with the runtime folder run, as Claude Code does.
func post(t *testing.T, run, in string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(run, "hook.json"))
	if err != nil {
		t.Fatal(err)
	}
	door, err := localdoor.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:"+strconv.Itoa(door.Port)+"/hook/claude", bytes.NewReader([]byte(in)))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Authorization", "Bearer "+door.Token)
	r.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: time.Minute, Transport: &http.Transport{}}).Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if b, _ := io.ReadAll(res.Body); res.StatusCode != http.StatusOK {
		t.Fatalf("HTTP %d: %s", res.StatusCode, b)
	}
}
