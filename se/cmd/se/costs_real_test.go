package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// most is the budget of an act: the programs that start, the files that are read, the files that are written, and how
// often the system is asked for a file or a folder by its name.
type most struct{ starts, reads, writes, asks int }

// On a machine whose virus scanner looks at each start of a program and at each open of a file, both cost about a hundred
// times more than here. So each act of a normal day has a budget of them, in a project of 200 texts and 200 packages
// (SE_REAL=1). An act over its budget: SE_COST_OUT=<folder> writes what it started and what it touched, per act. Take it
// out, or say in the commit why the budget must grow. The budgets hold some room, for the parts of the daemon race: what it
// does after a commit, at the turn of a minute, can fall into the commit, the push or the next prompt.
//
// SE_COST_PROJECT=<repository> measures a clone of that project too, with no budget.
func TestRealCostOfADay(t *testing.T) {
	t.Parallel()
	costOfADay(t, "", map[string]most{
		// Git reads each file of a fresh clone at each look, until SE told it that none changed: once more
		// in the first check, when that is first.
		"a session start, no hub, new machine": {16, 4000, 32, 11660},
		"a session start":                      {3, 25, 5, 420},
		"a second session in the project":      {3, 25, 5, 340},
		"ten seconds with no work":             {0, 5, 2, 170},
		"the first prompt":                     {0, 10, 2, 190},
		"the first shell call":                 {0, 5, 2, 80},
		"the first edit of a text":             {0, 10, 2, 250},
		"the first edit of a Go file":          {3, 955, 7, 16990},
		"the first se status":                  {2, 15, 2, 110},
		"the first se check of a file":         {2, 20, 4, 140},
		"the first se check --all":             {5, 530, 5, 2600},
		"the first se test":                    {17, 860, 20, 22210},
		"the first git commit":                 {7, 120, 9, 2050},
		"the first se push":                    {17, 500, 40, 11270},
		"the second prompt":                    {8, 145, 11, 2250},
		"the second shell call":                {0, 5, 2, 80},
		"the second edit of a text":            {0, 10, 2, 260},
		"the second edit of a Go file":         {2, 35, 4, 650},
		"the second se status":                 {2, 15, 2, 110},
		"the second se check of a file":        {2, 20, 4, 140},
		"the second se check --all":            {4, 70, 4, 1420},
		"the second se test":                   {16, 880, 19, 22240},
		"the second git commit":                {7, 120, 11, 2060},
		"the second se push":                   {16, 545, 39, 10040},
		"a session start, no hub":              {15, 560, 22, 9130},
	})
}

func TestRealCostOfADayElsewhere(t *testing.T) {
	from := os.Getenv("SE_COST_PROJECT")
	if from == "" {
		t.Skip("no project to measure: SE_COST_PROJECT=<repository>")
	}
	t.Parallel()
	costOfADay(t, from, nil)
}

// costOfADay runs a day of work on a new machine and holds each act against its budget; nil: it only measures.
func costOfADay(t *testing.T, from string, budget map[string]most) {
	r := newFaultRig(t)
	real.Build(t, filepath.Dir(r.se), "se-hook", "se/cmd/se-hook")
	real.StopHub(r.pid())
	tmp := filepath.Dir(r.proj)
	put := func(full, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	in := func(p string) string { return filepath.Join(r.proj, filepath.FromSlash(p)) }
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = r.proj, r.env
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	for _, d := range []string{"xdg", "home"} { // what the rig left: this machine is new
		if err := os.RemoveAll(filepath.Join(tmp, d)); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(tmp, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(tmp, "home", ".gitconfig"), "[user]\n\tname = t\n\temail = t@example.com\n")
	r.env = slices.DeleteFunc(r.env, func(kv string) bool { return strings.HasPrefix(kv, "GIT_") }) // of the machine of this test
	r.env = append(r.env, "GOFLAGS=", "GOTELEMETRY=off")
	for _, k := range []string{"GOCACHE", "GOMODCACHE"} { // a person's cache is warm
		r.env = append(r.env, k+"="+strings.TrimSpace(output(t, "go", "env", k)))
	}
	code, text := "a/a.go", "docs/d003.md"
	if from != "" {
		if err := os.RemoveAll(r.proj); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("git", "clone", "-q", from, r.proj).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		git("checkout", "-qB", "main")
		git("remote", "remove", "origin")
		code, text = "se/internal/items/watch.go", "STORY.md"
	} else {
		put(in(".gitignore"), "/.se/\n")
		put(in("go.mod"), "module p\n\ngo 1.24\n")
		put(in(code), "// traces: a\npackage a\n\nfunc A() int { return 1 }\n")
		put(in("a/a_test.go"), "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A() != 1 {\n\t\tt.Fatal(\"A\")\n\t}\n}\n")
		for i := range 200 {
			put(in(fmt.Sprintf("docs/d%03d.md", i)), fmt.Sprintf("# Doc\n\nSee [the next](d%03d.md).\n", (i+1)%200))
			put(in(fmt.Sprintf("src/p%03d/x.go", i)), fmt.Sprintf("// Package p%03d is small.\npackage p%03d\n", i, i))
		}
		git("add", "-A")
		git("commit", "-qm", "start")
		git("branch", "-M", "main")
		git("gc", "-q")
	}
	far := filepath.Join(tmp, "far.git")
	git("init", "-q", "--bare", "-b", "main", far)
	git("--git-dir="+far, "config", "receive.shallowUpdate", "true")
	git("remote", "add", "origin", served(t, far)) // what the remote starts is not on the person's machine
	git("push", "-q", "-u", "origin", "main")
	git("checkout", "-qb", "work")

	a := real.NewActs(t, r.proj, filepath.Join(tmp, "xdg"), filepath.Join(tmp, "cfg"), filepath.Join(tmp, "home"), tmp)
	out, err := os.Create(filepath.Join(max(os.Getenv("SE_COST_OUT"), t.TempDir()), t.Name()+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	act := func(what string, do func()) {
		t.Helper()
		a.Quiet(time.Second)
		a.Take()
		do()
		a.Quiet(time.Second)
		c := a.Take()
		n := c.Row()
		t.Logf("%-40s %4d starts %5d reads %4d writes %6d asks", what, n[0], n[1], n[2], n[3])
		fmt.Fprintf(out, "## %-40s %4d starts %5d reads %4d writes %6d asks\n%s", what, n[0], n[1], n[2], n[3], c)
		if m, ok := budget[what]; budget != nil && (!ok || n[0] > m.starts || n[1] > m.reads || n[2] > m.writes || n[3] > m.asks) {
			t.Errorf("%s: %d starts, %d reads, %d writes, %d asks; want %+v at most. SE_COST_OUT=<folder> tells of what", what, n[0], n[1], n[2], n[3], m)
		}
	}
	run := func(want string, args ...string) func() {
		return func() {
			t.Helper()
			if said, _ := a.Run(r.proj, r.env, "", r.se, args...); from == "" && !strings.Contains(said, want) {
				t.Fatalf("se %v: %s; want %q", args, said, want)
			}
		}
	}
	session := func(id string) func() {
		return func() {
			t.Helper()
			ev := `{"session_id":"` + id + `","cwd":` + real.JSON(r.proj) + `,"hook_event_name":"SessionStart","source":"startup"}`
			if said, ok := a.Run(r.proj, r.env, ev, filepath.Join(tmp, "se-hook"), "--harness", "claude"); !ok || said == "" {
				t.Fatalf("the hook of the session: %s", said)
			}
			ask := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}` + "\n" + `{"jsonrpc":"2.0","id":2,"method":"tools/list"}` + "\n"
			if said, ok := a.Run(r.proj, r.env, ask, r.se, "mcp"); !ok || !strings.Contains(said, `"se_help"`) {
				t.Fatalf("the tools of the session: %.300s", said)
			}
		}
	}
	prompt := func() { r.post(r.proj, "UserPromptSubmit", "", nil) }
	shell := func() { r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": "ls a"}) }
	edit := func(p, more string) func() {
		return func() {
			t.Helper()
			b, err := os.ReadFile(in(p))
			if err != nil {
				t.Fatal(err)
			}
			ask := map[string]any{"file_path": in(p), "old_string": "x", "new_string": more}
			r.post(r.proj, "PreToolUse", "Edit", ask)
			put(in(p), string(b)+more)
			r.post(r.proj, "PostToolUse", "Edit", ask)
		}
	}
	act("a session start, no hub, new machine", session("s-1"))
	act("a session start", session("s-1"))
	act("a second session in the project", session("s-2"))
	time.Sleep(6 * time.Second) // SE keeps what it knows once it is quiet
	act("ten seconds with no work", func() { time.Sleep(10 * time.Second) })
	for _, n := range []string{"first", "second"} {
		act("the "+n+" prompt", prompt)
		act("the "+n+" shell call", shell)
		act("the "+n+" edit of a text", edit(text, "\nMore, the "+n+".\n"))
		act("the "+n+" edit of a Go file", edit(code, "\n// More, the "+n+".\n"))
		act("the "+n+" se status", run("Q ", "status"))
		act("the "+n+" se check of a file", run("findings", "check", text))
		act("the "+n+" se check --all", run("checked ", "check", "--all"))
		if from == "" { // the tests of another project can take long, and cost what they cost
			act("the "+n+" se test", run("selected", "test"))
		}
		act("the "+n+" git commit", func() { git("add", "-A"); git("commit", "-qm", "more") })
		act("the "+n+" se push", run("holds every commit", "push"))
	}
	real.StopHub(r.pid())
	act("a session start, no hub", session("s-3"))
}

// served gives the address of the bare repository dir at a git server of its own, which ends with the test.
func served(t *testing.T, dir string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	_ = l.Close()
	// the program itself: git daemon starts it as a child, which a kill of git leaves behind
	c := exec.Command(filepath.Join(strings.TrimSpace(output(t, "git", "--exec-path")), "git-daemon"), "--export-all", "--enable=receive-pack", "--listen=127.0.0.1", "--port="+port,
		"--base-path="+filepath.Dir(dir), dir)
	if err := c.Start(); err != nil {
		t.Skipf("no git daemon here: %v", err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		x, err := net.Dial("tcp", "127.0.0.1:"+port)
		if err == nil {
			_ = x.Close()
			return "git://127.0.0.1:" + port + "/" + filepath.Base(dir)
		}
		if time.Now().After(end) {
			t.Skipf("no git daemon here: %v", err)
		}
	}
}
