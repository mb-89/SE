package obs

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// fake is a door whose programs are answered by answer, each call recorded, with obs's machine
// folder a temporary one.
type fake struct {
	door   *Door
	calls  []Call
	answer func(Call) Result
	errs   *bytes.Buffer
	waits  []time.Duration
	folder string
}

func newFake(t *testing.T, answer func(Call) Result) *fake {
	t.Helper()
	f := &fake{answer: answer, errs: &bytes.Buffer{}, folder: t.TempDir()}
	se := t.TempDir()
	f.door = &Door{SE: se, Env: []string{"OBS_LOCAL_FOLDER=" + f.folder, "PATH=/bin"}, Stderr: f.errs,
		Run: func(_ context.Context, c Call) Result {
			f.calls = append(f.calls, c)
			return f.answer(c)
		},
		Sleep: func(d time.Duration) { f.waits = append(f.waits, d) }}
	return f
}

const style = "obs-html-style-generic"

// lock writes SE's se.lock and obs-html's se.toml, which requires its style.
func (f *fake) lock(t *testing.T, versions map[string]string) {
	t.Helper()
	var lock strings.Builder
	for _, name := range []string{Adapter, style} {
		lock.WriteString("[components." + name + "]\nversion = \"" + versions[name] + "\"\nref = \"" + strings.Repeat("a", 40) + "\"\n\n")
	}
	write(t, filepath.Join(f.door.SE, "se.lock"), lock.String())
	write(t, filepath.Join(f.door.SE, ".se", "modules", Adapter, "se.toml"),
		"[components."+style+"]\nversion = \"^1.0\"\n[components.extra]\noptional = true\n")
}

// installed lists components in obs's machine folder, the adapter's manifest and se.toml beside.
func (f *fake) installed(t *testing.T, versions map[string]string, kinds map[string]string) {
	t.Helper()
	var entries []map[string]string
	for _, name := range []string{Adapter, style} {
		if version, ok := versions[name]; ok {
			kind := kinds[name]
			if kind == "" {
				kind = map[string]string{Adapter: "adapter", style: "style"}[name]
			}
			entries = append(entries, map[string]string{"name": name, "kind": kind, "version": version, "commit": strings.Repeat("0", 40)})
		}
	}
	data, _ := json.Marshal(map[string]any{"components": entries})
	write(t, filepath.Join(f.folder, "components.json"), string(data))
	folder := filepath.Join(f.folder, "components", Adapter)
	write(t, filepath.Join(folder, "adapter.json"), `{"name": "obs-html", "serve": ["uv", "run", "obs-html", "serve"]}`)
	write(t, filepath.Join(folder, "se.toml"), "[components."+style+"]\nversion = \"^1.0\"\n")
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

var locked = map[string]string{Adapter: "0.6.1", style: "1.0.0"}

func TestObsFindsTheInstalledAdapterAndItsServeCommand(t *testing.T) {
	f := newFake(t, nil)
	f.installed(t, locked, nil)
	adapter, refusal := f.door.InstalledAdapter()
	if refusal != "" || adapter.Name() != "obs-html" || adapter.Manifest["serve"] == nil || len(adapter.Missing) != 0 {
		t.Fatalf("adapter %+v, refusal %q", adapter, refusal)
	}
	if adapter.Folder != filepath.Join(f.folder, "components", Adapter) {
		t.Fatalf("folder %s", adapter.Folder)
	}
}

func TestAnAdapterInstalledAsAnotherKindIsRefusedAsObsRefusesIt(t *testing.T) {
	f := newFake(t, nil)
	f.installed(t, map[string]string{Adapter: "1.0.0"}, map[string]string{Adapter: "style"})
	adapter, refusal := f.door.InstalledAdapter()
	if adapter != nil || !strings.Contains(refusal, "--adapter: obs-html") || !strings.Contains(refusal, "not an adapter") {
		t.Fatalf("adapter %+v, refusal %q", adapter, refusal)
	}
}

func TestTheLockedSetIsTheAdapterAndItsRequiredComponentsRequirementsFirst(t *testing.T) {
	manifests := map[string]string{Adapter: "[components." + style + "]\nversion = \"^1.0\"\n[components.extra]\noptional = true\n"}
	lock := map[string][2]string{Adapter: {"0.6.1", ""}, style: {"1.0.0", ""}, "kern": {"3.0.0", ""}}
	got, err := LockedComponents(lock, func(name string) string { return manifests[name] }, Adapter)
	if err != nil || !reflect.DeepEqual(got, []Locked{{style, "1.0.0"}, {Adapter, "0.6.1"}}) {
		t.Fatalf("%v %v", got, err)
	}
	_, err = LockedComponents(map[string][2]string{Adapter: {"0.6.1", ""}}, func(name string) string { return manifests[name] }, Adapter)
	if err == nil || err.Error() != "se.lock locks no release of obs-html -> "+style+": run se_modules.py sync and commit se.lock" {
		t.Fatalf("%v", err)
	}
}

// installs answers obs-components install by listing each component it installs, as obs 10.3.2
// installs obs-html with the components it requires; every other call fails.
func installs(f *fake, t *testing.T, listing map[string]string, add map[string]string) func(Call) Result {
	return func(c Call) Result {
		if len(c.Argv) > 6 && c.Argv[5] == "obs-components" {
			if len(add) == 0 {
				return Result{Stderr: "no release offers obs-html\n", Code: 1}
			}
			for name, version := range add {
				listing[name] = version
			}
			f.installed(t, listing, nil)
			return Result{Stdout: "installed " + c.Argv[7] + "\n"}
		}
		return Result{Code: 1, Stderr: "unexpected " + strings.Join(c.Argv, " ")}
	}
}

func TestABuildInstallsTheAdapterWithItsStyleOnAnEmptyMachineFolder(t *testing.T) {
	f := newFake(t, nil)
	f.lock(t, locked)
	listing := map[string]string{}
	f.answer = installs(f, t, listing, locked)
	adapter, refusal := f.door.Ready(context.Background(), "/obs")
	if refusal != "" || adapter.Name() != Adapter {
		t.Fatalf("%v %q", adapter, refusal)
	}
	if !strings.Contains(f.errs.String(), "installed obs's adapter component obs-html at ") {
		t.Fatalf("said %q", f.errs.String())
	}
	asked := len(f.calls)
	if again, _ := f.door.Ready(context.Background(), "/obs"); again != adapter || len(f.calls) != asked {
		t.Fatal("asked again within one door")
	}
	var words [][]string
	for _, c := range f.calls {
		words = append(words, c.Argv[5:])
	}
	if !reflect.DeepEqual(words, [][]string{{"obs-components", "install", style, "1.0.0"}, {"obs-components", "install", Adapter, "0.6.1"}}) {
		t.Fatalf("installed %v", words)
	}
}

func TestAFoundAdapterWithoutItsStyleInstallsTheStyle(t *testing.T) {
	f := newFake(t, nil)
	f.lock(t, locked)
	listing := map[string]string{Adapter: "0.6.1"}
	f.installed(t, listing, nil)
	f.answer = installs(f, t, listing, map[string]string{style: "1.0.0"})
	var out string
	if code := f.door.InstallHTML(context.Background(), "/obs", func(s string) { out += s }); code != 0 {
		t.Fatalf("code %d: %s", code, f.errs)
	}
	if !strings.Contains(f.errs.String(), "installed the components obs-html requires, "+style) || !strings.Contains(out, "obs builds with obs-html at ") {
		t.Fatalf("said %q, %q", f.errs, out)
	}
}

func TestAFoundAdapterWithItsStyleIsNotInstalledAgain(t *testing.T) {
	f := newFake(t, func(c Call) Result { t.Fatalf("started %v", c.Argv); return Result{} })
	f.lock(t, locked)
	f.installed(t, locked, nil)
	var out string
	if code := f.door.InstallHTML(context.Background(), "/obs", func(s string) { out += s }); code != 0 || len(f.calls) != 0 {
		t.Fatalf("code %d, calls %v", code, f.calls)
	}
	if out != "render: obs builds with obs-html at "+filepath.Join(f.folder, "components", Adapter)+"\n" {
		t.Fatalf("out %q", out)
	}
}

func TestABuildThatCannotInstallTheAdapterFailsNamingTheCommandBeforeAnyBuild(t *testing.T) {
	f := newFake(t, nil)
	f.lock(t, locked)
	f.answer = installs(f, t, map[string]string{}, nil)
	if code := f.door.InstallHTML(context.Background(), "/obs", func(string) {}); code != 1 {
		t.Fatalf("code %d", code)
	}
	if said := f.errs.String(); !strings.Contains(said, "`obs-components install obs-html`") || !strings.Contains(said, "no release offers obs-html") {
		t.Fatalf("said %q", said)
	}
	f.errs.Reset()
	if code := f.door.Document(context.Background(), "/obs", []string{"--source", "unread.md"}, Options{Tool: "deck"}); code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(f.errs.String(), "deck: obs finds no adapter component obs-html") {
		t.Fatalf("said %q", f.errs)
	}
	for _, c := range f.calls {
		if c.Argv[5] != "obs-components" {
			t.Fatalf("a build ran: %v", c.Argv)
		}
	}
}

func TestAMissingDefaultStyleFailsNamingItsInstall(t *testing.T) {
	f := newFake(t, nil)
	f.lock(t, locked)
	listing := map[string]string{Adapter: "0.6.1"}
	f.installed(t, listing, nil)
	f.answer = installs(f, t, listing, nil)
	if code := f.door.InstallHTML(context.Background(), "/obs", func(string) {}); code != 1 {
		t.Fatalf("code %d", code)
	}
	if said := f.errs.String(); !strings.Contains(said, "`obs-components install "+style+"`") || !strings.Contains(said, "without the components it requires, "+style) {
		t.Fatalf("said %q", said)
	}
}

func TestAnInstalledComponentAtAnotherVersionThanTheLockIsReplaced(t *testing.T) {
	f := newFake(t, nil)
	f.lock(t, locked)
	listing := map[string]string{Adapter: "0.5.0", style: "1.0.0"}
	f.installed(t, listing, nil)
	f.answer = installs(f, t, listing, locked)
	if _, refusal := f.door.Ready(context.Background(), "/obs"); refusal != "" {
		t.Fatal(refusal)
	}
	if !strings.Contains(f.errs.String(), "installed the versions se.lock locks in place of obs-html 0.5.0 (locked 0.6.1)") {
		t.Fatalf("said %q", f.errs)
	}
	g := newFake(t, nil)
	g.lock(t, locked)
	stale := map[string]string{Adapter: "0.5.0", style: "1.0.0"}
	g.installed(t, stale, nil)
	g.answer = func(Call) Result { return Result{Stdout: "installed\n"} }
	if adapter, refusal := g.door.Ready(context.Background(), "/obs"); adapter != nil ||
		!strings.Contains(refusal, "obs finds obs-html 0.5.0 (locked 0.6.1) after `obs-components install`") {
		t.Fatalf("%v %q", adapter, refusal)
	}
}

const rateLimit = "obs-components: warning: remote origin: host github.com cannot list owner alice: HTTP 403: " +
	"API rate limit exceeded; reading its own repository only"

func TestAnInstallGithubRefusedIsTriedAgainThenNamesTheHTTPAnswer(t *testing.T) {
	refusedOnce := []Result{{Stderr: rateLimit + "\nobs-components: install: obs-html: no repository offers this component\n", Code: 1},
		{Stdout: "installed obs-html 0.6.1 (adapter)\n"}}
	f := newFake(t, nil)
	f.answer = func(Call) Result {
		answer := refusedOnce[0]
		if len(refusedOnce) > 1 {
			refusedOnce = refusedOnce[1:]
		}
		return answer
	}
	code, said := f.door.Install(context.Background(), "/obs", []Locked{{Adapter, "0.6.1"}})
	if code != 0 || said != "installed obs-html 0.6.1 (adapter)" || len(f.calls) != 2 || !reflect.DeepEqual(f.waits, []time.Duration{20 * time.Second}) {
		t.Fatalf("%d %q, %d calls, waits %v", code, said, len(f.calls), f.waits)
	}
	if !strings.Contains(f.errs.String(), "github.com refused it (") {
		t.Fatalf("said %q", f.errs)
	}
	g := newFake(t, func(Call) Result {
		return Result{Stderr: rateLimit + "\nobs-components: install: obs-html: no repository offers this component\n", Code: 1}
	})
	code, said = g.door.Install(context.Background(), "/obs", []Locked{{Adapter, "0.6.1"}})
	if code != 1 || !strings.Contains(said, "no repository offers this component; github.com refused it: ") ||
		!strings.Contains(said, "HTTP 403: API rate limit exceeded") || !reflect.DeepEqual(g.waits, []time.Duration{20 * time.Second, 60 * time.Second}) {
		t.Fatalf("%d %q, waits %v", code, said, g.waits)
	}
}

func TestAnInstallThatFailsForAnotherReasonIsNotTriedAgain(t *testing.T) {
	f := newFake(t, func(Call) Result { return Result{Stderr: "no repository offers it\n", Code: 1} })
	code, said := f.door.Install(context.Background(), "/obs", []Locked{{Adapter, "0.6.1"}, {style, "1.0.0"}})
	if code != 1 || said != "no repository offers it" || len(f.calls) != 1 || len(f.waits) != 0 {
		t.Fatalf("%d %q %d %v", code, said, len(f.calls), f.waits)
	}
}

func TestTheAdaptersUnnamedCommitFailsNoBuildAndEveryOtherWarningDoes(t *testing.T) {
	output := "obs-html: Warning: obs-html (src/obs_html/render.py): generation provenance: cannot resolve the " +
		"generator commit, target version, or target commit. Build from a Git checkout\n" +
		"obs-document: warning: one.md:3: long paragraph\nbuilt one.html\n"
	if got := Warnings(output); !reflect.DeepEqual(got, []string{"obs-document: warning: one.md:3: long paragraph"}) {
		t.Fatalf("%v", got)
	}
	if got := Warnings(strings.Replace(output, "long paragraph", "long paragraph (7 lines)", 1), Quoted...); len(got) != 0 {
		t.Fatalf("quoted %v", got)
	}
}

func TestObsChildEnvironmentIgnoresTheCallersProjectEnvironment(t *testing.T) {
	caller := []string{"VIRTUAL_ENV", "UV_PROJECT_ENVIRONMENT", "UV_NO_SYNC", "UV_NO_PROJECT", "UV_PROJECT",
		"UV_WORKING_DIR", "UV_ISOLATED", "UV_ENV_FILE"}
	var env []string
	for _, name := range caller {
		env = append(env, name+"=caller")
	}
	door := &Door{Env: append(env, "UV_NATIVE_TLS=1", "UV_LOCKED=1", "OBS_LOCAL_FOLDER=machine")}
	got := strings.Join(door.ChildEnvironment(), "\n")
	for _, name := range caller {
		if strings.Contains(got, name+"=") {
			t.Fatalf("%s kept: %s", name, got)
		}
	}
	if got != "UV_LOCKED=1\nOBS_LOCAL_FOLDER=machine\nUV_SYSTEM_CERTS=1" {
		t.Fatalf("%q", got)
	}
}

func TestObsRunsWithSEsOwnFolderUnlessTheMachineNamesOne(t *testing.T) {
	door := &Door{SE: "/se", Env: []string{"PATH=/bin"}}
	if got := strings.Join(door.ChildEnvironment(), "\n"); got != "PATH=/bin\nOBS_LOCAL_FOLDER="+filepath.Join("/se", ".se", "obs-local") ||
		door.LocalFolder() != filepath.Join("/se", ".se", "obs-local") {
		t.Fatalf("%q, %s", got, door.LocalFolder())
	}
	door.Env = append(door.Env, "OBS_LOCAL_FOLDER=machine")
	if got := strings.Join(door.ChildEnvironment(), "\n"); got != "PATH=/bin\nOBS_LOCAL_FOLDER=machine" || door.LocalFolder() != "machine" {
		t.Fatalf("%q", got)
	}
}

func TestObsDocumentRunsOnObsEnvironmentsPythonNotThroughUvRun(t *testing.T) {
	python := "/obs/.venv/bin/python3"
	f := newFake(t, func(c Call) Result {
		if c.Argv[0] == "uv" {
			return Result{Stdout: python + "\n"}
		}
		return Result{Stdout: "built\n"}
	})
	f.door.Output(context.Background(), "/obs", []string{"--source", "x"}, false)
	f.door.Output(context.Background(), "/obs", []string{"--source", "y"}, false)
	if len(f.calls) != 3 {
		t.Fatalf("calls %v", f.calls)
	}
	asked := f.calls[0].Argv
	if !reflect.DeepEqual(asked[:6], []string{"uv", "run", "--quiet", "--project", "/obs", "python"}) || !strings.Contains(asked[7], "sys.executable") {
		t.Fatalf("asked %v", asked)
	}
	if got := f.calls[2].Argv; !reflect.DeepEqual(got, []string{python, "-m", "obs.document", "--source", "y"}) {
		t.Fatalf("ran %v", got)
	}
}

func TestDocumentFailsOnAWarningAndNamesTheSourcesFiles(t *testing.T) {
	f := newFake(t, func(c Call) Result {
		if c.Argv[0] == "uv" {
			return Result{Stdout: "py\n"}
		}
		return Result{Stderr: "obs-document: warning: /copy/one.md:3: long paragraph (7 lines)\n"}
	})
	code := f.door.Document(context.Background(), "/obs", nil, Options{Tool: "deck", NoAdapter: true, Renamed: [2]string{"/copy", "/notes"}})
	if code != 1 || !strings.Contains(f.errs.String(), "/notes/one.md:3") || !strings.Contains(f.errs.String(), "deck: 1 obs warning(s)") {
		t.Fatalf("%d %q", code, f.errs)
	}
	f.errs.Reset()
	if code := f.door.Document(context.Background(), "/obs", nil, Options{Tool: "deck", NoAdapter: true, Allowed: Quoted}); code != 0 || f.errs.Len() != 0 {
		t.Fatalf("quoted: %d %q", code, f.errs)
	}
}

func TestDirNamesTheSyncedModuleOrTheOneTheVariableNames(t *testing.T) {
	f := newFake(t, func(c Call) Result {
		if strings.Contains(strings.Join(c.Argv, " "), "se_modules.py path obs") {
			return Result{Stdout: "obs at its pin\n/modules/obs\n"}
		}
		return Result{}
	})
	if dir, err := f.door.Dir(context.Background()); err != nil || dir != "/modules/obs" || len(f.calls) != 2 {
		t.Fatalf("%q %v %v", dir, err, f.calls)
	}
	f.door.Env = append(f.door.Env, Variable+"=/placed")
	if dir, _ := f.door.Dir(context.Background()); dir != "/placed" || len(f.calls) != 2 {
		t.Fatalf("%q", dir)
	}
	g := newFake(t, func(Call) Result { return Result{Code: 1, Stderr: "no clone\n"} })
	if _, err := g.door.Dir(context.Background()); err == nil || !strings.Contains(err.Error(), "se_modules.py sync obs obs-html failed:\nno clone") {
		t.Fatalf("%v", err)
	}
}
