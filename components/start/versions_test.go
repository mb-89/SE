package start_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"se/components/start"
)

// The report's versions and self-tests (docs/boot.md "Versions and self-tests"): each part's
// version with its source, whether they agree, and whether the hooks hold and kern runs
// (status_test.go holds the fixture, hook_test.go bareKern).

// ownBinary: the installed SE builds its own binary `se` at version (components/release.toml).
func ownBinary(t *testing.T, se, version string) {
	data, _ := os.ReadFile(filepath.Join(se, "se.toml"))
	write(t, filepath.Join(se, "se.toml"), string(data)+"\n[binary]\nrelease = \"components/release.toml\"\n")
	write(t, filepath.Join(se, "components", "release.toml"), "version = \""+version+"\"\ndownload = \"releases/download/se-v{version}\"\nbinary = \"se\"\npackage = \"./cmd/se\"\n")
}

var runningCore = map[string]any{"state": "running", "health": map[string]any{"pid": 7}}

// startReport is the report the hook shows the person, with bootstrap.sh's arguments args, kern
// answering answer, the project a git checkout and the host's variables env.
func (f *fixture) startReport(answer any, env map[string]string, args ...string) []string {
	f.t.Helper()
	write(f.t, filepath.Join(f.project, ".git", "HEAD"), "")
	f.loaders.answer = func(string) any { return answer }
	for name, value := range env {
		f.env[name] = value
	}
	data := f.hook(args...)
	if shown, ok := data["systemMessage"].(string); ok {
		return strings.Split(shown, "\n")
	}
	return strings.Split(context_(data), "\n") // Copilot's one field
}

// section is the lines under heading, down to the next empty line.
func section(t *testing.T, lines []string, heading string) []string {
	t.Helper()
	for i, line := range lines {
		if line == heading {
			for j := i + 1; j < len(lines); j++ {
				if lines[j] == "" {
					return lines[i+1 : j]
				}
			}
			return lines[i+1:]
		}
	}
	t.Fatalf("no %q in %q", heading, lines)
	return nil
}

func TestTheReportShowsAMismatchWhenTheBinaryAndSEDisagree(t *testing.T) {
	f := setup(t)
	bareKern(t, f.se)
	ownBinary(t, f.se, "0.2.0")
	lines := f.startReport(runningCore, map[string]string{"CLAUDE_CODE_VERSION": "2.1.42"}, "--kern-bin", "/k/se-0.1.0")
	equal(t, section(t, lines, "Versions:"), []string{
		"- SE: 1.2.0, from <se>/se.toml",
		"- se binary, running: 0.1.0, from the file name of the binary the start ran, se-0.1.0",
		"- se binary, pinned: 0.2.0, from <se>/components/release.toml",
		"- kern core: unknown, from <se>/se.lock",
		"- host: Claude Code 2.1.42, from the host's CLAUDE_CODE_VERSION",
		"Mismatch: the se binary runs 0.1.0, SE 1.2.0 pins 0.2.0 (<se>/components/release.toml); restart the " +
			"session, whose start places and runs the pinned binary."})
	if text := strings.Join(lines, "\n"); strings.Contains(text, filepath.ToSlash(f.se)) || strings.Contains(text, f.se) {
		t.Fatal("a path under SE's root is named as <se>:", text)
	}
}

func TestVersionsThatAgreeSaySoAndTheBareKernReadsItsPin(t *testing.T) {
	f := setup(t)
	bareKern(t, f.se)
	versions := section(t, f.startReport(runningCore, map[string]string{"CLAUDE_CODE_VERSION": "2.1.42"}, "--kern-bin", "/k/kern-0.2.0"), "Versions:")
	equal(t, versions[1:4], []string{"- kern binary, running: 0.2.0, from the file name of the binary the start ran, kern-0.2.0",
		"- kern binary, pinned: 0.2.0, from <se>/se.toml",
		"- kern core: 0.2.0, from <se>/se.toml [components.kern]"})
	equal(t, versions[len(versions)-1], "Every version agrees.")
}

func TestAVersionNotReadIsNamedAndNeverCalledAgreement(t *testing.T) {
	for _, c := range []struct {
		args       []string
		env        map[string]string
		host, last string
	}{
		{nil, nil, "- host: Claude Code, version unknown, from the host names no version to SE",
			"Not read: kern binary, running; whether they agree is unknown."},
		{[]string{"--kern-bin", "/k/built", "--host", "copilot"}, map[string]string{"CLAUDE_CODE_VERSION": "2.1.42"},
			"- host: Copilot, version unknown, from the host names no version to SE",
			"Not read: kern binary, running; whether they agree is unknown."},
	} {
		f := setup(t)
		bareKern(t, f.se)
		versions := section(t, f.startReport(runningCore, c.env, c.args...), "Versions:")
		equal(t, versions[len(versions)-2:], []string{c.host, c.last})
	}
}

func TestTheHooksSelfTestHoldsTheCheckoutToSEsHooks(t *testing.T) {
	// Its registry is `<se>/.githooks`: every file there must be in the folder core.hooksPath names.
	for _, c := range []struct {
		hooks string // "": unset
		files map[string]bool
		line  string
	}{
		{".githooks", map[string]bool{"pre-commit": true, "pre-push": true},
			"- hooks: pass, core.hooksPath names .githooks, which holds se's 2 hook files"},
		{"", map[string]bool{"pre-commit": true},
			"- hooks: fail, core.hooksPath is unset, so no commit runs se's checks; run: sh <se>/scripts/setup.sh <project>"},
		{".githooks", map[string]bool{"pre-commit": true, "pre-push": false},
			"- hooks: fail, core.hooksPath names .githooks, which lacks se's pre-push; run: sh <se>/scripts/setup.sh <project>"},
	} {
		f := setup(t)
		for name, present := range c.files {
			write(t, filepath.Join(f.se, ".githooks", name), "#!/bin/sh\n")
			if present {
				write(t, filepath.Join(f.project, ".githooks", name), "#!/bin/sh\n")
			}
		}
		if c.hooks != "" {
			f.hooks[f.project] = c.hooks
		}
		equal(t, section(t, f.startReport(runningCore, nil), "Self-tests:")[0], c.line)
	}
}

func TestTheHooksSelfTestNamesAHookThatCannotRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("every file can run on Windows, as Python's os.access answers there")
	}
	f := setup(t)
	write(t, filepath.Join(f.se, ".githooks", "pre-commit"), "#!/bin/sh\n")
	idle := write(t, filepath.Join(f.project, ".githooks", "pre-commit"), "#!/bin/sh\n")
	if err := os.Chmod(idle, 0o644); err != nil {
		t.Fatal(err)
	}
	f.hooks[f.project] = ".githooks"
	equal(t, section(t, f.startReport(runningCore, nil), "Self-tests:")[0],
		"- hooks: fail, pre-commit in .githooks cannot run; run: sh <se>/scripts/setup.sh <project>")
}

func TestTheHooksSelfTestRunsOnlyInACheckout(t *testing.T) {
	equal(t, start.HooksTest(ctx, t.TempDir(), ""), start.SelfTest{Name: "hooks", Result: "not run", Detail: "the session runs in no git checkout"})
	equal(t, start.HooksTest(ctx, t.TempDir(), t.TempDir()), start.SelfTest{Name: "hooks", Result: "not run", Detail: "the session runs in no git checkout"})
}

func TestTheKernSelfTestSaysWhetherItsCoreRuns(t *testing.T) {
	for _, c := range []struct {
		loaded []start.Loaded
		line   string
	}{
		{[]start.Loaded{{Name: "kern", Version: "0.2.0"}}, "pass, its core answers running, kern 0.2.0"},
		{[]start.Loaded{{Name: "kern", Cause: "/k its status does not answer"}}, "fail, /k its status does not answer"},
		{[]start.Loaded{{Name: "kern", Version: "off", Note: "kern is not loaded: off by choice"}}, "not run, kern is not loaded: off by choice"},
		{nil, "not run, the start asked no core"},
	} {
		test := start.KernTest(c.loaded)
		equal(t, test.Result+", "+test.Detail, c.line)
	}
}

func TestTheCISelfTestShowsTheSessionsProbe(t *testing.T) {
	for _, c := range []struct {
		part any
		line string
	}{
		{map[string]any{"ci": true, "result": "cloud", "detail": "run r/1: job check ran on GitHub Actions 2"},
			"- CI: cloud, run r/1: job check ran on GitHub Actions 2"},
		{map[string]any{"ci": false, "result": "none on github.com", "detail": "landing on the local suite verdict (run r/1: no job got a runner)"},
			"- CI: none on github.com, landing on the local suite verdict (run r/1: no job got a runner)"},
		{nil, "- CI: not run, the work check probes it in the background; the next start shows it"},
	} {
		test := start.CITest(start.Object{"ci": c.part})
		equal(t, "- "+test.Name+": "+test.Result+", "+test.Detail, c.line)
	}
}

func TestTheReportRunsItsSelfTestsInItsLastPart(t *testing.T) {
	f := setup(t)
	bareKern(t, f.se)
	lines := f.startReport(runningCore, nil, "--kern-bin", "/k/kern-0.2.0")
	tests := section(t, lines, "Self-tests:")
	equal(t, []string{strings.Split(tests[0], ":")[0], strings.Split(tests[1], ":")[0], strings.Split(tests[2], ":")[0]},
		[]string{"- hooks", "- kern", "- CI"})
	equal(t, tests[1], "- kern: pass, its core answers running, kern 0.2.0")
	equal(t, lines[len(lines)-len(tests)-1:], append([]string{"Self-tests:"}, tests...))
}

func TestTheFullStatusReadsNoVersionAndRunsNoSelfTest(t *testing.T) {
	// Without --greeting or --hook only the report's first line shows; its fields stay filled.
	f := setup(t)
	lines := strings.Split(f.status(f.request("")), "\n")
	equal(t, lines[0], "SE 1.2.0 started")
	if len(filtered(lines, "Versions:", "Self-tests:", "- hooks:")) > 0 {
		t.Fatal(lines)
	}
}
