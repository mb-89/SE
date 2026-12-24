package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"se/internal/resolve"
	"se/internal/sentinel"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/hubkit"
	"se/internal/testkit/itemindex"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"se/internal/api"
	"se/internal/app"
	"se/internal/checks"
	"se/internal/help"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/pages"
	"se/internal/pages/data"
	"se/internal/runme"
	"se/internal/settings"
	sestate "se/internal/state"
	testselpart "se/internal/testsel/part"
	"se/tests/sandbox"
)

// The in-memory world: SE's main function called directly with the fakes. No spawned binary, no disk, no git.
const (
	memRoot    = "/fake/repo" // the repository: the cwd a hook event names
	memInstall = "/fake/se"   // the installed SE (C01): {install}
	memHome    = "/fake/home" // the scratch home: {home}
	// sandboxURL is the sandbox of the sandbox step in memory (SB1); no real repository has it
	sandboxURL = "https://github.com/se-test/sandbox"
)

// memory is one case's world of fakes.
type memory struct {
	files   *files.Fake
	git     *vcs.Fake
	progs   *programs.Fake
	harness *harness.Fake
	clock   *clock.Fake
	// os is the OS door's fake (C44): the system the case names, Linux unless it names one
	os *osdoor.Fake
	// releases is the fake release source (C22): what the case names, else its defaults
	releases *releases.Fake
	// hub is the hub on a local machine: each command closes its bus, the values stay (HUB1.5, CK1.5)
	hub *hub.Lazy
	// settings is the owner of settings/effective, on a bus that stays open as the daemon's does
	settings *settings.Service
	// daemon is that bus, and stops ends the answers that run on it: they follow the variables of each command
	daemon *hub.Bus
	stops  []func()
}

func newMemory(t *testing.T) *memory {
	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Install: memInstall, Temp: "/fake/tmp", Repo: memRoot, Home: memHome})
	m := &memory{
		files:   fs,
		git:     vcs.NewFake(fs),
		progs:   programs.NewFake(),
		harness: harness.NewFake(events.Recorded),
		clock:   clock.NewFake(time.Date(2026, 12, 8, 19, 27, 20, 0, time.UTC)),
	}
	m.git.Clock = m.clock
	m.setOS(osdoor.NewFake("linux"))
	m.releases = releases.NewFake(nil, nil)
	machine := hubkit.Machine(t, m.clock)
	m.hub = hub.NewLazy(func() (*hub.Bus, error) {
		return hubkit.Open(t, machine, m.clock)
	})
	t.Cleanup(m.hub.Close)
	daemon, err := machine.Own(m.clock, "test", hubkit.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(daemon.Close)
	port, err := daemon.Port(settings.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	m.settings, m.daemon = &settings.Service{Port: port, Files: m.files}, daemon
	t.Cleanup(m.quiet)
	itemindex.Serve(t, daemon, m.files, m.git)
	return m
}

// hubFindings is the name under which a case reads the open findings of the hub: a files want
// "{hub}/findings/sentinel" checks their JSON (CK1.5).
const hubFindings = "{hub}/findings/sentinel"

// seeder is the case folder as a setup step writes it: by the case's author, not by an element of SE, so the owner
// table of the files fake does not apply (as for the file step; SB1 S11).
type seeder struct{ *files.Fake }

func (s seeder) Write(p string, data []byte, _ string) error { return s.Seed(p, data) }

func (s seeder) Remove(p, _ string) error {
	s.Delete(p)
	return nil
}

// setOS puts the OS door's fake in place: its package operations take fake time.
func (m *memory) setOS(f *osdoor.Fake) {
	f.Clock = m.clock
	m.os = f
}

// io hands the fakes to SE, with the case's environment and the variables of a call (the door's rewrite).
func (m *memory) io(c *Case, vars map[string]string) sio.IO {
	env := map[string]string{}
	for k, v := range c.Extra {
		env[k] = v
	}
	for k, v := range vars {
		env[k] = v
	}
	_ = m.settings.Follow() // as the daemon does; what it cannot write, the command reads as missing
	x := sio.IO{Files: m.files, VCS: m.git, Identity: m.git, Programs: m.progs, Harness: m.harness, Clock: m.clock, OS: m.os,
		Releases: m.releases, Home: memHome, Install: memInstall, Env: env, Hub: m.hub, Modules: m.installed(), Calls: testselpart.Calls()}
	m.answer(x)
	return x
}

// installed gives the folder of the installed modules, {install}/modules, or nil where the case installs none.
func (m *memory) installed() fs.FS {
	out := fstest.MapFS{}
	for p, b := range m.files.Snapshot() {
		if in, ok := strings.CutPrefix(p, memInstall+"/"+resolve.ModulesFolder+"/"); ok {
			out[in] = &fstest.MapFile{Data: b}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// answer runs the answers that the daemon runs in a workspace (app.Answerers), over the modules of x.
func (m *memory) answer(x sio.IO) {
	m.quiet()
	x.Hub = hub.Kept(m.daemon)
	for _, a := range append(app.Answerers(), // and those that the daemon adds
		app.On(settings.ModuleName, func(_ sio.HubPort, x sio.IO) (func(), error) { return m.settings.Serve(x.Clock) }),
		app.On(pages.ModuleName, func(p sio.HubPort, x sio.IO) (func(), error) { return data.ServeCockpit(p, x.VCS) }),
		app.On(help.ModuleName, func(p sio.HubPort, x sio.IO) (func(), error) { return help.Serve(p, x.Files) })) {
		if a.Module == sentinel.ModuleName { // the daemon's first check of a project: a case counts the findings of its own run
			continue
		}
		if stop, err := a.Serve(x); err == nil {
			m.stops = append(m.stops, stop)
		}
	}
}

// quiet ends them.
func (m *memory) quiet() {
	for _, s := range m.stops {
		s()
	}
	m.stops = nil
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
			_ = m.files.Seed(fivesteps.Path, []byte(fivesteps.CUE)) // the cases name its steps
			if err := m.files.Seed("se.yaml", []byte("project: {se: "+releases.This()+"}\n")); err != nil {
				return err
			}
			_, err := m.git.Commit("se project", sio.Trailers{{Key: sestate.LookLine, Value: sestate.Here}}, []string{"."}) // as se new says it
			return err
		}
	case "file":
		f, _ := v.(map[string]any)
		return m.files.Seed(fmt.Sprint(f["path"]), []byte(fmt.Sprint(f["text"])))
	case "commit":
		// git add -A but the local paths of C41, as the .gitignore of se new leaves them out
		text, records := recordsOf(fmt.Sprint(v))
		_, err := m.git.Commit(text, records, []string{"."})
		if err != nil && strings.Contains(err.Error(), "nothing to commit") {
			_, err = m.git.CommitEmpty(text, records)
		}
		return err
	case "sandbox":
		// a clone of the SB1 sandbox at its seed, on main (AT1.1 A5): the reset of SB1 on the git fake
		m.git.Init("main")
		m.git.InitBare(sandboxURL)
		if err := m.git.AddRemote("origin", sandboxURL); err != nil {
			return err
		}
		_, err := sandbox.Reset(sandbox.Options{URL: sandboxURL, VCS: m.git, Tree: seeder{m.files}})
		return err
	case "env":
		e, _ := v.(map[string]any)
		for k, x := range e {
			c.Extra[k] = fmt.Sprint(x)
		}
	case "chat":
		id, set := chatStep(v)
		args, stdin, err := sessionStart(id, memRoot)
		if err != nil {
			return err
		}
		if r := m.se(c, nil, stdin, args); r.Exit != 0 && !r.NotImplemented() {
			return fmt.Errorf("session start: exit %d %s", r.Exit, r.Stderr)
		}
		c.Chat = id
		if len(set) > 0 {
			p, text := chatFile(id, set)
			return m.files.Seed(p, []byte(text))
		}
	case "transcript":
		chat, lines := transcriptStep(v)
		m.harness.Chats[chat] = lines
	case "fake":
		// The harness program: it answers every call with exit 0 and records it in .fake/<name>.log, as
		// tests/fake does on the disk; a version question is answered, not recorded (no session).
		name, version := fakeStep(v)
		m.progs.TeachProgram(name, func(args []string, stdin string) sio.Result {
			if len(args) == 1 && args[0] == "--version" {
				if version == "" {
					return sio.Result{}
				}
				return sio.Result{Stdout: version + "\n"}
			}
			_ = m.appendFile(".fake/"+name+".log", strings.Join(args, " ")+"\t"+strings.ReplaceAll(stdin, "\n", `\n`)+"\n")
			return sio.Result{}
		})
	case "sh":
		return m.sh(fmt.Sprint(v))
	case "sh_test":
		// the programs fake answers `sh -c "test -f <path>"` (also -e, -d) from the fake files: the RAID check
		// lines (F22, CR-13 #836); any other line is not taught
		m.progs.TeachProgram("sh", func(args []string, _ string) sio.Result {
			f := []string{}
			if len(args) == 2 && args[0] == "-c" {
				f = strings.Fields(args[1])
			}
			if len(f) != 3 || f[0] != "test" || !slices.Contains([]string{"-f", "-e", "-d"}, f[1]) {
				return sio.Result{Exit: 127, Stderr: "fake sh: not taught: " + strings.Join(args, " ")}
			}
			if _, err := m.files.Read(f[2]); err == nil && f[1] != "-d" {
				return sio.Result{}
			}
			if l, err := m.files.List(f[2] + "/"); err == nil && len(l) > 0 && f[1] != "-f" {
				return sio.Result{}
			}
			return sio.Result{Exit: 1}
		})
	case "go":
		var spec goSpec
		b, _ := json.Marshal(v)
		if err := json.Unmarshal(b, &spec); err != nil {
			return fmt.Errorf("go step: %v", err)
		}
		m.teachGo(spec)
	case "home_file":
		return fmt.Errorf("%w: no fake for a file in the scratch home", errRealOnly)
	case "os":
		name, fail := osStep(v)
		installed, manager := osMachine(v)
		f := osdoor.NewFake(name)
		f.Fail, f.FailOut, f.NoManager = fail, osFailOutput(v), manager == "none"
		for k, x := range installed {
			f.Installed[k] = fmt.Sprint(x)
		}
		for k, x := range osTakes(v) {
			n, _ := x.(float64)
			f.Takes[k] = int(n)
		}
		m.setOS(f)
	case "missing":
		m.progs.Missing(fmt.Sprint(v)) // the program is not on the fake machine
	case "terminal":
		m.progs.Headless = v == false // false: RUNME runs with no terminal (headless, a benchmark)
	case "git_identity":
		m.git.NoIdentity() // null: Git has no user.name and user.email
	case "releases":
		r, _ := v.(map[string]any)
		pkgs := map[string][]string{}
		for k, x := range r {
			if k != "se" && k != "bad_hash" && k != "builds" {
				pkgs[k] = strs(x)
			}
		}
		m.releases = releases.NewFake(strs(r["se"]), pkgs)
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
		var stepFails []string
		for i, s := range r.Steps {
			start := time.Now()
			if last = m.run(t, c, s); last.NotImplemented() {
				return last // the later steps need what this one did not build: red for the right reason
			}
			last.Elapsed = time.Since(start) // want "within" times the last step: the steps before prepare it
			if i < len(r.Steps)-1 {
				if f := stepExit(i, s, last); f != "" {
					stepFails = append(stepFails, f)
				}
			}
		}
		last.StepFails = stepFails
		return last
	case r.Cmd != "" && r.ByWhom() == "agent":
		return agentCmd(c, r.Cmd, func(d Run) result { return m.run(t, c, d) }, func(cmd string, vars map[string]string) result {
			return m.cmd(t, c, cmd, r.Stdin, vars)
		})
	case r.Cmd != "":
		return m.cmd(t, c, r.Cmd, r.Stdin, nil)
	case r.Prompt != "":
		return daemonHook(t, m.io(c, nil), hookStdin(t, c, r, memRoot))
	case r.Hook != "":
		stdin := hookStdin(t, c, r, memRoot)
		if r.Hook == "PreToolUse" {
			return daemonHook(t, m.io(c, nil), stdin)
		}
		return m.se(c, nil, stdin, []string{"hook", r.Hook})
	case r.Suite != "":
		return runSuite(r.Suite, r.Test, false)
	case r.Call != "":
		var vars map[string]string
		if r.ByWhom() == "agent" { // an element's call inside an agent's se call: the variables the door gives that call
			agentCmd(c, "se state", func(d Run) result { return m.run(t, c, d) }, func(_ string, v map[string]string) result {
				vars = v
				return result{}
			})
		}
		v, err := api.Call(app.WithCalls(m.io(c, vars)), r.Call, r.Args)
		return result{Value: v, Err: err}
	case r.Agent != "":
		t.Skip("agent run: real mode only")
	case r.Shell != "":
		t.Fatalf("a shell run step needs real mode: mark the case real_only")
	case r.File != nil && deletes(r.File):
		p, _ := fileStep(r.File, memInstall, memHome)
		m.files.Delete(p)
		return result{}
	case r.File != nil:
		p, text := fileStep(r.File, memInstall, memHome)
		if err := m.files.Seed(p, []byte(text)); err != nil {
			t.Fatalf("file %s: %v", p, err)
		}
		return result{}
	}
	t.Fatalf("run has no cmd, prompt, hook, call, suite, agent, file, shell or steps")
	return result{}
}

// cmd runs a command line that starts with se or RUNME, with the variables of the call.
func (m *memory) cmd(t *testing.T, c *Case, line, stdin string, vars map[string]string) result {
	prog, args := program(t, line)
	if prog == "RUNME" {
		var o, e bytes.Buffer
		x := m.io(c, vars)
		x.Dir = memRoot // the program gives the setup the folder that the person stands in
		code := runme.Run(args, strings.NewReader(stdin), &o, &e, x, testselpart.Tests{})
		return result{Exit: code, Stdout: o.String(), Stderr: e.String()}
	}
	return m.se(c, vars, stdin, args)
}

func (m *memory) se(c *Case, vars map[string]string, stdin string, args []string) result {
	var o, e bytes.Buffer
	code := app.Run(args, strings.NewReader(stdin), &o, &e, m.io(c, vars), testselpart.Tests{})
	return result{Exit: code, Stdout: o.String(), Stderr: e.String()}
}

// state reads the fakes: the work tree of the files fake (paths in the repository only, no .git), the refs of
// the git fake, HEAD, and the branches of each remote's bare repository.
func (m *memory) state() *state {
	st := newState()
	for p, b := range m.files.Snapshot() {
		if h, ok := strings.CutPrefix(p, memHome+"/"); ok {
			st.Home[h] = string(b)
		} else if h, ok := strings.CutPrefix(p, memInstall+"/"); ok {
			st.Inst[h] = string(b)
		} else if !strings.HasPrefix(p, "/") && p != ".git" && !strings.HasPrefix(p, ".git/") {
			st.Files[p] = string(b)
		}
	}
	if o, err := checks.Open(sio.IO{Hub: m.hub}); err == nil && (o.Known || len(o.Findings) > 0) {
		b, _ := json.Marshal(o.Findings)
		st.Files[hubFindings] = string(b)
	}
	for dir, branch := range m.git.Made { // a repository New made holds .git/HEAD, which the fake does not keep
		st.Files[dir+"/.git/HEAD"] = "ref: refs/heads/" + branch + "\n"
	}
	read := func(id string) (ref, bool) {
		l, err := m.git.Log(id)
		if err != nil || len(l) == 0 {
			return ref{}, false
		}
		r := ref{ID: l[0].ID, Msg: l[0].Message, IDs: map[string]bool{}, Tree: map[string]string{}}
		fs, _ := m.git.Files(l[0].ID)
		for _, p := range fs {
			b, _ := m.git.Show(l[0].ID, p)
			r.Tree[p] = string(b)
		}
		var b strings.Builder
		for _, c := range l {
			b.WriteString(c.Message + "\n\n")
			r.IDs[c.ID] = true
		}
		r.Log = b.String()
		return r, true
	}
	for n, id := range m.git.Refs() {
		if r, ok := read(id); ok {
			st.Refs[n] = r
		}
	}
	if r, ok := read("HEAD"); ok {
		st.Refs["HEAD"] = r
	}
	if b, err := m.git.Branch(); err == nil {
		st.Head = b
	} else if _, ok := st.Refs["HEAD"]; ok {
		st.Head = "HEAD"
	}
	remotes, _ := m.git.Remotes()
	for _, rm := range remotes {
		n := rm.Name
		if bare := m.git.Bare(rm.URL); bare != nil {
			for branch, id := range bare.Refs {
				if r, ok := read(id); ok {
					st.Remote[n+"/"+branch] = r
				}
			}
			for tag, id := range bare.Tags {
				if r, ok := read(id); ok {
					st.RTags[n+"/"+tag] = r
				}
			}
		}
	}
	return st
}

// TestMemoryWorld checks the in-memory world itself: the setup steps build what the disk would hold.
func TestMemoryWorld(t *testing.T) {
	m := newMemory(t)
	c := &Case{Extra: map[string]string{}}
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
		{"chat", map[string]any{"id": "c1", "set": map[string]any{"rule.chk-035.level": "warning"}}},
		{"sh", "mkdir -p .se/op.log.d"},
	}
	for _, s := range steps {
		if err := m.setup(c, s.k, s.v); err != nil {
			t.Fatalf("%s: %v", s.k, err)
		}
	}
	st := m.state()
	if _, ok := st.Files["notes/a.md"]; ok {
		t.Error("checkout of main kept a file of work")
	}
	if b, _ := m.git.Branch(); b != "main" {
		t.Errorf("branch %q", b)
	}
	if err := m.git.Push("origin", "main"); err == nil || !strings.Contains(err.Error(), "pre-receive hook declined") {
		t.Errorf("push: %v", err)
	}
	if s, ok := st.Files[".se/sessions/c1.yaml"]; !ok || s != "rule.chk-035.level: warning\n" {
		t.Errorf("chat file %q", s)
	}
	if c.Chat != "c1" || len(c.Extra) != 0 {
		t.Errorf("chat %q, env %v", c.Chat, c.Extra)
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
	if s := st.Files[".fake/claude.log"]; s != "-p hi\tin\n" {
		t.Errorf("fake log %q", s)
	}
	if !strings.Contains(st.Refs["HEAD"].Log, "se project") || st.Head != "main" {
		t.Errorf("git log %q, head %q", st.Refs["HEAD"].Log, st.Head)
	}
	if !strings.Contains(st.Refs["refs/heads/work"].Msg, "work change") {
		t.Errorf("refs %v", st.Refs)
	}
}

// CR-13 #836: each case runs in one mode. A case that needs the outside (real_only, or an agent run) runs only in
// real mode; every other case runs only in memory.
func TestOneMode(t *testing.T) {
	agent := Run{Steps: []Run{{Cmd: "se state"}, {Agent: "hi"}}}
	for _, c := range []struct {
		realOnly bool
		run      Run
		real     bool
	}{
		{false, Run{Cmd: "se state"}, false},
		{true, Run{Cmd: "se test"}, true},
		{false, Run{Agent: "hi"}, true},
		{false, agent, true},
	} {
		if got := realCase(&Case{RealOnly: c.realOnly}, c.run); got != c.real {
			t.Errorf("%+v: real %v, want %v", c, got, c.real)
		}
	}
}

// CR-13 #837: a case's tier. Timed tests run at overhauls (SE_OVERHAUL=1); agent runs and judged tests at releases
// (SE_SUITE=1); every other case is a work test.
func TestTiers(t *testing.T) {
	for _, c := range []struct {
		c    Case
		run  Run
		want string
	}{
		{Case{}, Run{Cmd: "se state"}, "work"},
		{Case{Suite: true}, Run{Cmd: "se test --all"}, "overhaul"},
		{Case{Status: "judged"}, Run{Cmd: "se state"}, "release"},
		{Case{}, Run{Agent: "hi"}, "release"},
	} {
		if got := tier(&c.c, c.run); got != c.want {
			t.Errorf("%+v: %s, want %s", c, got, c.want)
		}
	}
}

// CR-13 #837: each tier runs alone. SE_SUITE=1 runs only the release tier, SE_OVERHAUL=1 only the overhaul tier,
// and neither variable only the work tests.
func TestTierRuns(t *testing.T) {
	for _, c := range []struct {
		tier            string
		suite, overhaul bool
		want            bool
	}{
		{"work", false, false, true}, {"work", true, false, false}, {"work", false, true, false},
		{"release", true, false, true}, {"release", false, false, false}, {"release", false, true, false},
		{"overhaul", false, true, true}, {"overhaul", true, false, false},
	} {
		if got := tierRuns(c.tier, c.suite, c.overhaul); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

// T11 (AT1.1 A5): the sandbox step gives a clone of the SB1 sandbox at its seed: the seed files on main, origin at
// the sandbox, and the sandbox's main at the reset commit.
func TestSandboxStep(t *testing.T) {
	m := newMemory(t)
	c := &Case{Extra: map[string]string{}}
	if err := m.setup(c, "sandbox", map[string]any{}); err != nil {
		t.Fatalf("sandbox: %v", err)
	}
	checkSandbox(t, m.state())
	if u, _ := m.git.RemoteURL("origin"); u != sandboxURL {
		t.Errorf("origin %q; want %q", u, sandboxURL)
	}
}

// checkSandbox checks a state after the sandbox step against the seed of SB1.
func checkSandbox(t *testing.T, st *state) {
	t.Helper()
	seed := sandbox.Seed()
	for p, b := range seed {
		if got, ok := st.Files[p]; !ok || got != string(b) {
			t.Errorf("%s: %q, %v; want the seed's text", p, got, ok)
		}
	}
	if len(st.Files) != len(seed) {
		t.Errorf("the work tree holds %q; want the %d files of the seed", st.Files, len(seed))
	}
	if st.Head != "main" {
		t.Errorf("head %q; want main", st.Head)
	}
	if r, ok := st.Remote["origin/main"]; !ok || !strings.Contains(r.Log, sandbox.Message) {
		t.Errorf("the sandbox's main: %+v, %v; want the reset commit", r, ok)
	}
}

// recordsOf cuts the records of SE off the message of a commit that a case makes: a text alone writes none.
func recordsOf(message string) (text string, records sio.Trailers) {
	text, last, ok := strings.Cut(message, "\n\nSE-")
	if !ok {
		return message, nil
	}
	for _, l := range strings.Split(strings.TrimSpace("SE-"+last), "\n") {
		k, v, _ := strings.Cut(l, ": ")
		records = append(records, sio.Trailer{Key: k, Value: v})
	}
	return text, records
}
