// se:template se/go-package 1.0.0

package delivery_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"kern/v4/git"
	"se/components/delivery"
)

// identityToml is the project identity every fixture's se.toml carries.
const identityToml = "[project]\nidentity = \"alice <alice@example.com>\"\n"

// fixture is a clone of a bare origin on main, the integration branch, on the git sim, with its own
// home and a fake for every program a command runs.
type fixture struct {
	t        *testing.T
	sim      *gitSim
	origin   string
	root     string
	checkout *simRepo
	runs     *fakeRunner
}

func newFixture(t *testing.T, seToml string) *fixture {
	t.Helper()
	ownHome(t)
	sim := newGitSim(t)
	base := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(base); err == nil {
		base = resolved
	}
	origin := filepath.Join(base, "origin.git")
	sim.repo(origin, true)
	root := filepath.Join(base, "main")
	r := sim.clone(origin, root)
	r.config["user.name"], r.config["user.email"] = "alice", "alice@example.com"
	f := &fixture{t: t, sim: sim, origin: origin, root: root, checkout: r, runs: newFakeRunner(t)}
	if seToml == "" {
		seToml = identityToml
	}
	f.commit(map[string]string{"se.toml": seToml, "base.txt": "base"}, "Base")
	f.git("push", "-q", "origin", "main")
	return f
}

// git runs a git command in the checkout through the door, failing the test where it fails.
func (f *fixture) git(args ...string) string {
	f.t.Helper()
	out, err := git.Run(context.Background(), f.root, args...)
	if err != nil {
		f.t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(out)
}

// commit commits files beside the branch's, as a test's setup does: its id.
func (f *fixture) commit(files map[string]string, message string) string {
	return f.sim.commitFiles(f.checkout, message, files)
}

// record records check's verdict on commit's tree as scripts/verdicts.py records it.
func (f *fixture) record(check, commit string, passed bool) {
	f.t.Helper()
	tree := f.git("rev-parse", commit+"^{tree}")
	path := filepath.Join(f.checkout.gitDir, "se-verdicts", check, tree+".json")
	data, _ := json.Marshal(map[string]any{"check": check, "passed": passed, "commit": f.git("rev-parse", commit), "seconds": nil})
	write(f.t, path, string(data)+"\n")
}

// accepted records the passing suite and public check verdicts on commit's tree every push needs.
func (f *fixture) accepted(commit string) {
	f.record(delivery.SuiteVerdict, commit, true)
	f.record(delivery.PublicCheckVerdict, commit, true)
}

// run runs `se delivery <args>` with the fixture's programs: its exit code, stdout and stderr.
func (f *fixture) run(args ...string) (int, string, string) {
	f.t.Helper()
	return run(f.t, args...)
}

// fakeRunner answers the programs a command runs by the first handler whose program matches.
type fakeRunner struct {
	t        *testing.T
	mu       sync.Mutex
	handlers []handler
	calls    []delivery.Program
}

type handler struct {
	match  func(p delivery.Program) bool
	answer func(p delivery.Program) delivery.Done
}

func newFakeRunner(t *testing.T) *fakeRunner {
	f := &fakeRunner{t: t}
	t.Cleanup(delivery.Use(f.run))
	return f
}

func (f *fakeRunner) run(_ context.Context, p delivery.Program) delivery.Done {
	f.mu.Lock()
	f.calls = append(f.calls, p)
	handlers := append([]handler(nil), f.handlers...)
	f.mu.Unlock()
	for i := len(handlers) - 1; i >= 0; i-- {
		if handlers[i].match(p) {
			done := handlers[i].answer(p)
			if p.Stdout != nil && done.Stdout != "" {
				_, _ = p.Stdout.Write([]byte(done.Stdout))
			}
			if p.Stderr != nil && done.Stderr != "" {
				_, _ = p.Stderr.Write([]byte(done.Stderr))
			}
			return done
		}
	}
	f.t.Errorf("no fake answers %v", p.Argv)
	return delivery.Done{Code: 127, Stderr: "no fake answers it"}
}

// on answers each program match takes with answer; a later handler wins.
func (f *fakeRunner) on(match func(p delivery.Program) bool, answer func(p delivery.Program) delivery.Done) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handlers = append(f.handlers, handler{match, answer})
}

// ran is every call whose program match takes.
func (f *fakeRunner) ran(match func(p delivery.Program) bool) []delivery.Program {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []delivery.Program
	for _, p := range f.calls {
		if match(p) {
			out = append(out, p)
		}
	}
	return out
}

// seScript matches a run of SE's Python script name with its first argument lead ("" any).
func seScript(name, lead string) func(p delivery.Program) bool {
	return func(p delivery.Program) bool {
		for i, a := range p.Argv {
			if strings.HasSuffix(a, "/scripts/"+name) {
				return lead == "" || (i+1 < len(p.Argv) && p.Argv[i+1] == lead)
			}
		}
		return false
	}
}

// gh matches a gh call whose arguments start with words.
func gh(words ...string) func(p delivery.Program) bool {
	return func(p delivery.Program) bool {
		if len(p.Argv) == 0 || ghName(filepath.Base(p.Argv[0])) != "gh" || len(p.Argv)-1 < len(words) {
			return false
		}
		for i, w := range words {
			if p.Argv[i+1] != w {
				return false
			}
		}
		return true
	}
}

// ghName is an executable's name without the extension Windows gives it.
func ghName(base string) string {
	if runtime.GOOS == "windows" {
		return strings.TrimSuffix(strings.ToLower(base), ".exe")
	}
	return base
}

// fakeGh writes an empty executable gh into a new directory and puts only that directory on
// PATH: gh.exe on Windows, where a lookup finds only a name with an executable extension.
func fakeGh(t *testing.T) {
	t.Helper()
	name := "gh"
	if runtime.GOOS == "windows" {
		name = "gh.exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	write(t, bin, "")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(bin))
}

// signedIn puts a gh on PATH that `gh auth status` answers signed in.
func (f *fixture) signedIn() {
	fakeGh(f.t)
	delivery.ForgetGh()
	f.t.Cleanup(delivery.ForgetGh)
	f.runs.on(gh("auth", "status"), func(delivery.Program) delivery.Done { return delivery.Done{} })
}

// answered is a program's answer of stdout.
func answered(stdout string) delivery.Done { return delivery.Done{Stdout: stdout} }

// apiPath is the path a `gh api -X <method> <path>` call names.
func apiPath(p delivery.Program) string {
	for i := 1; i < len(p.Argv); i++ {
		if p.Argv[i] == "-X" {
			i++
			continue
		}
		if p.Argv[i] != "api" && !strings.HasPrefix(p.Argv[i], "-") {
			return p.Argv[i]
		}
	}
	return ""
}
