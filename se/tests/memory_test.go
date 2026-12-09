package tests

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"se/internal/app"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/runme"
)

// The in-memory world: SE's main function called directly with the fakes. No spawned binary, no disk, no git.
const (
	memRoot = "/fake/repo"    // the repository: the cwd a hook event names
	memEnv  = "/fake/harness" // the folder of the harness's env files, outside the repository
)

// memory is one case's world of fakes.
type memory struct {
	files   *files.Fake
	git     *git.Fake
	progs   *programs.Fake
	harness *harness.Fake
	clock   *clock.Fake
	// os and releases are what the case names for the OS door's fake (C44) and the fake release source (C22):
	// kept for those fakes; none is built yet.
	os          string
	osFail      []string
	osInstalled map[string]any
	osManager   string
	releases    map[string]any
	// home holds the files a case writes in the scratch home ({home}, such as the harness settings): kept for
	// the harness fake, which reads none yet
	home map[string]string
}

func newMemory(t *testing.T) *memory {
	fs := files.NewFake(files.Rules{Owners: files.Default(), Install: "/fake/se", Temp: "/fake/tmp", Repo: memRoot})
	m := &memory{
		files:   fs,
		git:     git.NewFake(fs),
		progs:   programs.NewFake(),
		harness: harness.NewFake(events.Recorded),
		clock:   clock.NewFake(time.Date(2026, 12, 8, 19, 27, 20, 0, time.UTC)),
	}
	m.git.Clock = m.clock
	return m
}

// io hands the fakes to SE, with the case's environment; an agent's run also has the variables of its chat.
func (m *memory) io(c *Case, by string) sio.IO {
	env := map[string]string{}
	for k, v := range c.extra {
		env[k] = v
	}
	if by == "agent" {
		for k, v := range c.agent {
			env[k] = v
		}
	}
	return sio.IO{Files: m.files, Git: m.git, Programs: m.progs, Harness: m.harness, Clock: m.clock, Env: env}
}

func (m *memory) setup(c *Case, step string, v any) error {
	switch step {
	case "repo", "se_project":
		branch := "main"
		if s, ok := v.(string); ok && s != "" {
			branch = s
		}
		m.git.Init(branch)
		if _, err := m.git.CommitAll("start", true); err != nil {
			return err
		}
		if step == "se_project" {
			if err := m.files.Seed("se.toml", []byte("format = \"settings/1\"\n")); err != nil {
				return err
			}
			_, err := m.git.CommitAll("se project", false)
			return err
		}
	case "file":
		f, _ := v.(map[string]any)
		return m.files.Seed(fmt.Sprint(f["path"]), []byte(fmt.Sprint(f["text"])))
	case "commit":
		// git add -A but the local paths of C41, as the .gitignore of se new leaves them out
		_, err := m.git.Commit(fmt.Sprint(v), nil, []string{"."})
		if err != nil && strings.Contains(err.Error(), "nothing to commit") {
			_, err = m.git.CommitEmpty(fmt.Sprint(v), nil)
		}
		return err
	case "env":
		e, _ := v.(map[string]any)
		for k, x := range e {
			c.extra[k] = fmt.Sprint(x)
		}
	case "chat":
		id, set := chatStep(v)
		envFile := memEnv + "/" + id + ".sh"
		args, stdin, err := sessionStart(id, memRoot)
		if err != nil {
			return err
		}
		start := *c
		start.extra = map[string]string{"CLAUDE_ENV_FILE": envFile}
		for k, v := range c.extra {
			start.extra[k] = v
		}
		if r := m.se(&start, "harness", stdin, args); r.exit != 0 {
			return fmt.Errorf("session start: exit %d %s", r.exit, r.stderr)
		}
		if c.agent, err = envVars(m.harness.EnvFiles[envFile]); err != nil {
			return err
		}
		c.chat = id
		if len(set) > 0 {
			p, text, line := chatFiles(id, set, m.clock.Now())
			if err := m.files.Seed(p, []byte(text)); err != nil {
				return err
			}
			return m.appendFile(".se/op.log", line)
		}
	case "transcript":
		chat, lines := transcriptStep(v)
		m.harness.Chats[chat] = lines
	case "fake":
		// The harness program: it answers every call with exit 0 and records it in .fake/<name>.log, as
		// tests/fake does on the disk.
		name, version := fakeStep(v)
		m.progs.TeachProgram(name, func(args []string, stdin string) sio.Result {
			if version != "" && len(args) == 1 && args[0] == "--version" {
				return sio.Result{Stdout: version + "\n"}
			}
			_ = m.appendFile(".fake/"+name+".log", strings.Join(args, " ")+"\t"+strings.ReplaceAll(stdin, "\n", `\n`)+"\n")
			return sio.Result{}
		})
	case "sh":
		return m.sh(fmt.Sprint(v))
	case "home_file":
		return fmt.Errorf("%w: no fake for a file in the scratch home", errRealOnly)
	case "os":
		m.os, m.osFail = osStep(v)
		m.osInstalled, m.osManager = osMachine(v)
	case "releases":
		m.releases, _ = v.(map[string]any)
	default:
		return fmt.Errorf("unknown setup step %q", step)
	}
	return nil
}

func (m *memory) appendFile(p, s string) error {
	old, _ := m.files.Read(p)
	return m.files.Seed(p, append(old, s...))
}

// sh maps the shell lines the tables use onto the fakes. A line with any other command has no fake: the case is
// real-mode only.
func (m *memory) sh(line string) error {
	for _, part := range strings.Split(line, "&&") {
		var a []string
		for _, w := range splitArgs(strings.TrimSpace(part)) {
			if w != "-q" {
				a = append(a, w)
			}
		}
		is := func(words ...string) bool {
			if len(a) != len(words)+1 {
				return false
			}
			for i, w := range words {
				if a[i] != w {
					return false
				}
			}
			return true
		}
		last := ""
		if len(a) > 0 {
			last = a[len(a)-1]
		}
		hook := strings.TrimSuffix(last, "/hooks/pre-receive")
		var err error
		switch {
		case is("git", "checkout", "-b"):
			err = m.git.CheckoutNew(last)
		case is("git", "checkout"):
			err = m.git.Checkout(last)
		case is("mkdir", "-p"):
			err = m.files.Mkdir(last)
		case is("git", "init", "-b"):
			m.git.Init(last) // a repository with no commits yet
		case is("git", "init", "--bare"):
			m.git.InitBare(last)
		case len(a) == 5 && a[0] == "git" && a[1] == "remote" && a[2] == "add":
			err = m.git.AddRemote(a[3], a[4])
		case len(a) == 4 && a[0] == "printf" && a[2] == ">" && hook != last && m.git.Bare(hook) != nil:
			if !strings.Contains(a[1], "exit 0") {
				m.git.Bare(hook).Refuse("") // a pre-receive hook that does not exit 0 refuses every push
			}
		case is("chmod", "+x") && hook != last && m.git.Bare(hook) != nil:
		default:
			return fmt.Errorf("%w: no fake for the sh step %q", errRealOnly, strings.TrimSpace(part))
		}
		if err != nil {
			return fmt.Errorf("sh %q: %w", strings.TrimSpace(part), err)
		}
	}
	return nil
}

func (m *memory) run(t *testing.T, c *Case, r Run) result {
	switch {
	case len(r.Steps) > 0:
		var last result
		for _, s := range r.Steps {
			if last = m.run(t, c, s); last.notImplemented() {
				return last // the later steps need what this one did not build: red for the right reason
			}
		}
		return last
	case r.Cmd != "":
		if prog, args := program(t, r.Cmd); prog == "RUNME" {
			var o, e bytes.Buffer
			code := runme.Run(args, strings.NewReader(r.Stdin), &o, &e, m.io(c, r.by()))
			return result{exit: code, stdout: o.String(), stderr: e.String()}
		}
		return m.se(c, r.by(), r.Stdin, seArgs(t, r.Cmd))
	case r.Prompt != "":
		args, stdin := hookStdin(t, c, r, memRoot)
		return m.se(c, "person", stdin, args)
	case r.Hook != "":
		args, stdin := hookStdin(t, c, r, memRoot)
		return m.se(c, "harness", stdin, args)
	case r.Suite != "":
		return runSuite(r.Suite, r.Test, false)
	case r.Call != "":
		v, err := app.Call(m.io(c, r.by()), r.Call, r.Args)
		return result{value: v, err: err}
	case r.Agent != "":
		t.Skip("agent run: real mode only")
	case r.File != nil && strings.HasPrefix(fmt.Sprint(r.File["path"]), "{home}/"):
		if m.home == nil {
			m.home = map[string]string{}
		}
		p, text := fileStep(r.File, "", "")
		m.home[p] = text
		return result{}
	case r.Shell != "" || r.Dir != "":
		t.Fatalf("a shell run step or a cmd in a folder needs real mode: mark the case real_only")
	case r.File != nil && deletes(r.File):
		p, _ := fileStep(r.File, "/fake/se", "/fake/home")
		m.files.Delete(p)
		return result{}
	case r.File != nil:
		p, text := fileStep(r.File, "/fake/se", "/fake/home")
		if err := m.files.Seed(p, []byte(text)); err != nil {
			t.Fatalf("file %s: %v", p, err)
		}
		return result{}
	}
	t.Fatalf("run has no cmd, prompt, hook, call, suite, agent, file, shell or steps")
	return result{}
}

func (m *memory) se(c *Case, by, stdin string, args []string) result {
	var o, e bytes.Buffer
	code := app.Run(args, strings.NewReader(stdin), &o, &e, m.io(c, by))
	return result{exit: code, stdout: o.String(), stderr: e.String()}
}

// state reads the fakes: the work tree of the files fake (paths in the repository only, no .git), the refs of
// the git fake, HEAD, and the branches of each remote's bare repository.
func (m *memory) state() *state {
	st := newState()
	for p, b := range m.files.Snapshot() {
		if !strings.HasPrefix(p, "/") && p != ".git" && !strings.HasPrefix(p, ".git/") {
			st.files[p] = string(b)
		}
	}
	for p, text := range m.home {
		st.home[p] = text
	}
	read := func(id string) (ref, bool) {
		l, err := m.git.Log(id)
		if err != nil || len(l) == 0 {
			return ref{}, false
		}
		r := ref{id: l[0].ID, msg: l[0].Message, ids: map[string]bool{}}
		var b strings.Builder
		for _, c := range l {
			b.WriteString(c.Message + "\n\n")
			r.ids[c.ID] = true
		}
		r.log = b.String()
		return r, true
	}
	for n, id := range m.git.Refs() {
		if r, ok := read(id); ok {
			st.refs[n] = r
		}
	}
	if r, ok := read("HEAD"); ok {
		st.refs["HEAD"] = r
	}
	if b, err := m.git.Branch(); err == nil {
		st.head = b
	} else if _, ok := st.refs["HEAD"]; ok {
		st.head = "HEAD"
	}
	names, _ := m.git.Remotes()
	for _, n := range names {
		url, _ := m.git.RemoteURL(n)
		if bare := m.git.Bare(url); bare != nil {
			for branch, id := range bare.Refs {
				if r, ok := read(id); ok {
					st.remote[n+"/"+branch] = r
				}
			}
		}
	}
	return st
}

// TestMemoryWorld checks the in-memory world itself: the setup steps build what the disk would hold.
func TestMemoryWorld(t *testing.T) {
	m := newMemory(t)
	c := &Case{extra: map[string]string{}}
	steps := []struct {
		k string
		v any
	}{
		{"se_project", map[string]any{}},
		{"sh", "git checkout -q -b work"},
		{"file", map[string]any{"path": "notes/a.md", "text": "A"}},
		{"commit", "work change"},
		{"sh", "git checkout -q main"},
		{"sh", "git init -q --bare .git/remote.git && printf '#!/bin/sh\\nexit 1\\n' > .git/remote.git/hooks/pre-receive && chmod +x .git/remote.git/hooks/pre-receive && git remote add origin .git/remote.git"},
		{"chat", map[string]any{"id": "c1", "set": map[string]any{"rule.tst-002.level": "warning"}}},
		{"sh", "mkdir -p .se/op.log.d"},
	}
	for _, s := range steps {
		if err := m.setup(c, s.k, s.v); err != nil {
			t.Fatalf("%s: %v", s.k, err)
		}
	}
	st := m.state()
	if _, ok := st.files["notes/a.md"]; ok {
		t.Error("checkout of main kept a file of work")
	}
	if b, _ := m.git.Branch(); b != "main" {
		t.Errorf("branch %q", b)
	}
	if err := m.git.Push("origin", "main"); err == nil || !strings.Contains(err.Error(), "pre-receive hook declined") {
		t.Errorf("push: %v", err)
	}
	if s, ok := st.files[".se/sessions/c1.toml"]; !ok || s != "rule.tst-002.level = \"warning\"\n" {
		t.Errorf("chat file %q", s)
	}
	if s := st.files[".se/op.log"]; !strings.Contains(s, "/se-config set rule.tst-002.level warning") || !strings.Contains(s, "sha256=") {
		t.Errorf("op log %q", s)
	}
	if c.chat != "c1" || c.agent["SE_CHAT_ID"] != "c1" || c.extra["SE_CHAT_ID"] != "" {
		t.Errorf("chat %q, agent %v, env %v", c.chat, c.agent, c.extra)
	}
	if err := m.setup(c, "sh", "for i in 1 2; do echo x; done"); !errors.Is(err, errRealOnly) {
		t.Errorf("unmapped sh: %v", err)
	}
	if err := m.setup(c, "fake", "claude"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.progs.Run("claude", []string{"-p", "hi"}, "in"); err != nil {
		t.Fatal(err)
	}
	st = m.state()
	if s := st.files[".fake/claude.log"]; s != "-p hi\tin\n" {
		t.Errorf("fake log %q", s)
	}
	if !strings.Contains(st.refs["HEAD"].log, "se project") || st.head != "main" {
		t.Errorf("git log %q, head %q", st.refs["HEAD"].log, st.head)
	}
	if !strings.Contains(st.refs["refs/heads/work"].msg, "work change") {
		t.Errorf("refs %v", st.refs)
	}
}
