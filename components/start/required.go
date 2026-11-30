package start

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"se/components/template"
)

// SE's required components (docs/boot.md "Required components"): every start loads each from SE's
// root, wherever the session starts, and the report shows the version that answered; kern's line
// says the core's state.

// Kern is what bootstrap.sh said of kern at the session's start: the binary it started, why it
// failed, or why the machine switched the core off.
type Kern struct{ Binary, Failed, Off string }

// kernWait is how long `<binary> status` waits for a core that is still starting.
const kernWait = 10 * time.Second

// LoadTimeout bounds a loader's command: a first start installs its environment.
const LoadTimeout = 300 * time.Second

// withoutKern says SE runs without its core, under Copilot after a kern line that failed.
const withoutKern = "SE runs without kern: every step goes through SE's scripts and gh."

// KernStatus is `<binary> status --json` of the core in the checkout at root, as kern answers it,
// or nil where the binary does not answer.
func KernStatus(ctx context.Context, run Run, binary, root string) Object {
	ctx, cancel := context.WithTimeout(ctx, kernWait+5*time.Second)
	defer cancel()
	out, _, _, err := run(ctx, root, []string{binary, "status", "--root", root, "--wait", "10s", "--json"})
	if err != nil {
		return nil
	}
	d := json.NewDecoder(strings.NewReader(out))
	d.UseNumber()
	var answer Object
	if d.Decode(&answer) != nil {
		return nil
	}
	return answer
}

// asker asks each binary once for each checkout: kern's line and its row read one answer.
type asker struct {
	run     Run
	answers map[[2]string]Object
}

func (a *asker) ask(ctx context.Context, binary, root string) Object {
	key := [2]string{binary, root}
	if answer, ok := a.answers[key]; ok {
		return answer
	}
	a.answers[key] = KernStatus(ctx, a.run, binary, root)
	return a.answers[key]
}

// kernRoot is the checkout the core runs for: the project where it lies inside a git checkout,
// as bootstrap.sh starts it there, else SE's root.
func kernRoot(se, root string) string {
	if root == "" {
		return se
	}
	for dir := root; ; {
		if exists(filepath.Join(dir, ".git")) {
			return root
		}
		up := filepath.Dir(dir)
		if up == dir {
			return se
		}
		dir = up
	}
}

// kernBinary is the binary bootstrap.sh started for the core: the one it handed over, else the
// one it named in the core's checkout.
func kernBinary(k Kern, coreRoot string) string {
	if k.Binary != "" {
		return k.Binary
	}
	data, err := os.ReadFile(filepath.Join(coreRoot, ".se", ".runtime", "kern.path"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// appRoot is the checkout whose release pins the session runs: the project where it is SE's own
// checkout (the same plugin and a [binary]), else SE's root (se_modules.py `app_root`).
func appRoot(se, root string) string {
	if root == "" || same(root, se) {
		return se
	}
	data, err := readTOML(filepath.Join(root, "se.toml"))
	_, binary := data["binary"].(map[string]any)
	name := pluginField(se, "name")
	if err == nil && binary && name != "" && pluginField(root, "name") == name {
		return root
	}
	return se
}

var binaryName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// appBinary is the name and version of the binary the checkout at root runs (se_modules.py
// `app_binary`): its [binary] release.toml's, else the bare kern its pinned clone releases.
func appBinary(root string) (string, string, error) {
	manifest := filepath.Join(root, "se.toml")
	data := map[string]any{}
	if isFile(manifest) {
		var err error
		if data, err = readTOML(manifest); err != nil {
			return "", "", err
		}
	}
	table, _ := data["binary"].(map[string]any)
	release := table["release"]
	if release == nil || release == "" || release == false {
		components, _ := data["components"].(map[string]any)
		kern, _ := components["kern"].(map[string]any)
		pin, has := kern["go"]
		if !has {
			return "", "", fmt.Errorf("no [components.kern] with go in %s: it pins no kern", manifest)
		}
		_, version, err := template.GoRequire(root, "kern", pin)
		if err != nil {
			return "", "", err
		}
		path := filepath.Join(root, ".se", "modules", "kern", "release.toml")
		if !isFile(path) {
			return "", "", fmt.Errorf("no %s: kern is not placed; run uv run python scripts/se_modules.py sync kern in %s", path, root)
		}
		doc, err := readTOML(path)
		if err != nil {
			return "", "", err
		}
		if download, _ := doc["download"].(string); download == "" {
			return "", "", fmt.Errorf(`%s: download names no URL (kern's README "Release")`, path)
		}
		return "kern", version, nil
	}
	text, ok := release.(string)
	if !ok {
		return "", "", fmt.Errorf("%s: [binary] release must be a path to a release.toml", manifest)
	}
	path := filepath.Join(root, filepath.FromSlash(text))
	if !isFile(path) {
		return "", "", fmt.Errorf("no %s in %s: se.toml [binary] names it but it is missing", text, root)
	}
	doc, err := readTOML(path)
	if err != nil {
		return "", "", err
	}
	version, _ := doc["version"].(string)
	name, _ := doc["binary"].(string)
	download, _ := doc["download"].(string)
	pkg, _ := doc["package"].(string)
	switch {
	case parseVersion(version) == nil:
		return "", "", fmt.Errorf(`%s: version must be MAJOR.MINOR.PATCH (kern's README "Release")`, path)
	case !binaryName.MatchString(name):
		return "", "", fmt.Errorf(`%s: binary must name the application's binary (e.g. "se")`, path)
	case download == "":
		return "", "", fmt.Errorf(`%s: download names no URL (kern's README "Release")`, path)
	case pkg == "":
		return "", "", fmt.Errorf(`%s: package names no Go package (e.g. "./cmd/se")`, path)
	}
	return name, version, nil
}

// KernLine is the greeting's line on kern: running, starting, or failed with the cause; none
// where bootstrap.sh said nothing of kern. coreRoot is the checkout the core runs for.
func KernLine(ctx context.Context, se, coreRoot string, k Kern, ask func(context.Context, string, string) Object) []string {
	if k.Binary == "" && k.Failed == "" {
		return nil
	}
	name := "kern ?"
	if binary, version, err := appBinary(appRoot(se, coreRoot)); err == nil {
		name = binary + " " + version
	}
	if k.Failed != "" {
		return []string{name + ": failed: " + k.Failed}
	}
	answer := ask(ctx, k.Binary, coreRoot)
	switch answer["state"] {
	case "running":
		return []string{name + ": running"}
	case "starting":
		return []string{name + ": starting"}
	}
	log := filepath.Join(coreRoot, ".se", ".runtime", "core.log")
	if died := answer["died"]; truthy(died) {
		out := []string{name + ": failed: the core ended at its start; it said:"}
		for _, line := range strings.Split(pyStr(died), "\n") {
			out = append(out, "  "+line)
		}
		return append(out, "  (all of it in "+log+")")
	}
	cause := "not running after its start"
	if answer == nil {
		cause = "its status does not answer"
	}
	return []string{name + ": failed: " + cause + "; see " + log}
}

// WithoutKern is the line that says SE runs without kern: under Copilot, after a kern line that
// failed; none elsewhere.
func WithoutKern(kern []string, host string) []string {
	if host == "copilot" && len(kern) > 0 && strings.Contains(kern[0], ": failed: ") {
		return []string{withoutKern}
	}
	return nil
}

// kernVersion is the kern version the session's binary is built on: the bare kern's own, else
// the version the application's lock holds for kern.
func kernVersion(se, root string) (string, error) {
	app := appRoot(se, root)
	name, version, err := appBinary(app)
	if err != nil {
		return "", err
	}
	if name == "kern" {
		return version, nil
	}
	locked, err := template.Lock(app)
	if err != nil {
		return "", err
	}
	return locked["kern"][0], nil
}

// loadKern: the binary bootstrap.sh placed and started answers `status` with a running core, the
// session's checkout's or, where that record's core is gone, SE's root's; else why not, the
// session's checkout's cause. A core the machine switched off is no failure.
func loadKern(ctx context.Context, se, root string, k Kern, ask func(context.Context, string, string) Object) Loaded {
	if k.Off != "" {
		return Loaded{Name: "kern", Version: "off", Note: "kern is not loaded: " + k.Off}
	}
	if k.Failed != "" {
		return Loaded{Name: "kern", Cause: k.Failed}
	}
	first := kernRoot(se, root)
	roots := []string{first}
	if se != first {
		roots = append(roots, se)
	}
	var causes []string
	running := false
	for _, coreRoot := range roots {
		told := Kern{}
		if coreRoot == first {
			told = k
		}
		binary := kernBinary(told, coreRoot)
		if binary == "" {
			causes = append(causes, "no binary is placed for "+coreRoot+"; the start's hook places and starts it: bash "+
				filepath.ToSlash(se)+"/scripts/bootstrap.sh --hook")
			continue
		}
		answer := ask(ctx, binary, coreRoot)
		state := answer["state"]
		if state == "running" {
			running = true
			break
		}
		why := "its status does not answer"
		switch {
		case answer == nil:
		case truthy(answer["died"]):
			why = "the core ended at its start"
		default:
			text, _ := state.(string)
			if text == "" {
				text = "not running"
			}
			why = "the core is " + text
		}
		causes = append(causes, binary+" "+why+"; see "+filepath.Join(coreRoot, ".se", ".runtime", "core.log"))
	}
	if !running {
		return Loaded{Name: "kern", Cause: causes[0]}
	}
	version, err := kernVersion(se, root)
	if err != nil {
		return Loaded{Name: "kern", Cause: "its version cannot be read: " + err.Error()}
	}
	if version == "" {
		version = "unknown"
	}
	return Loaded{Name: "kern", Version: version}
}

// ObsProbe is what obs answers once it imports, in its own environment: the version of the obs
// that imported and every component it has installed, an adapter with its folder and command.
const ObsProbe = `import json, tomllib
from pathlib import Path
import obs
from obs.adapter import adapter_location, load_adapter
from obs.components import installed
root = Path(obs.__file__).resolve().parents[2]
said = {"obs": tomllib.loads((root / "se.toml").read_text(encoding="utf-8"))["project"]["version"], "installed": {}}
for name, entry in installed().items():
    said["installed"][name] = {"version": entry["version"], "kind": entry["kind"]}
    if entry["kind"] == "adapter":
        said["installed"][name].update(folder=str(adapter_location(name).folder), command=load_adapter(name)["command"])
print(json.dumps(said))
`

// load runs a loader's command within LoadTimeout: its exit code, stdout and stderr; one that
// does not start or takes too long answers 127 and why.
func load(ctx context.Context, run Run, dir string, argv []string) (int, string, string) {
	ctx, cancel := context.WithTimeout(ctx, LoadTimeout)
	defer cancel()
	out, errs, code, err := run(ctx, dir, argv)
	if ctx.Err() != nil {
		return 127, "", fmt.Sprintf("%s took more than %g s", argv[0], LoadTimeout.Seconds())
	}
	if err != nil {
		return 127, "", argv[0] + " does not start: " + err.Error()
	}
	return code, out, errs
}

func last(out, errs string, code int) string {
	said := lines(strings.TrimSpace(errs))
	if len(said) == 0 {
		said = lines(strings.TrimSpace(out))
	}
	if len(said) == 0 {
		return fmt.Sprintf("exit code %d", code)
	}
	return said[len(said)-1]
}

// probeObs is what obs answers (ObsProbe) from its clone, or nil and why.
func probeObs(ctx context.Context, run Run, obs string) (Object, string) {
	code, out, errs := load(ctx, run, obs, []string{"uv", "run", "--quiet", "--project", obs, "python", "-c", ObsProbe})
	var said Object
	if said := lines(strings.TrimSpace(out)); code == 0 && len(said) > 0 {
		out := said[len(said)-1]
		d := json.NewDecoder(strings.NewReader(out))
		d.UseNumber()
		var v any
		if d.Decode(&v) == nil {
			found, _ := v.(map[string]any)
			if _, ok := found["installed"].(map[string]any); ok {
				return found, ""
			}
		}
	}
	return said, "obs does not import from " + obs + ": " + last(out, errs, code)
}

// loadObsComponent is a component obs installs (obs-html, its adapter): installed at SE's locked
// version where obs has another or none, then run where it is an adapter, its command with --help.
func loadObsComponent(ctx context.Context, run Run, name, locked, obs string, said Object) Loaded {
	entry, _ := said["installed"].(map[string]any)[name].(map[string]any)
	if entry == nil || entry["version"] != locked {
		code, out, errs := load(ctx, run, obs, []string{"uv", "run", "--quiet", "--project", obs, "obs-components", "install", name, locked})
		if code != 0 {
			return Loaded{Name: name, Cause: fmt.Sprintf("`obs-components install %s %s` from %s failed: %s", name, locked, obs, last(out, errs, code))}
		}
		again, why := probeObs(ctx, run, obs)
		if again == nil {
			return Loaded{Name: name, Cause: why}
		}
		entry, _ = again["installed"].(map[string]any)[name].(map[string]any)
		if entry == nil || entry["version"] != locked {
			found := "none"
			if entry != nil {
				found = pyStr(entry["version"])
			}
			return Loaded{Name: name, Cause: fmt.Sprintf("obs has %s %s installed after installing %s", name, found, locked)}
		}
	}
	if entry["kind"] == "adapter" {
		command, _ := entry["command"].([]any)
		folder := pyStr(entry["folder"])
		if len(command) == 0 || !truthy(entry["folder"]) {
			return Loaded{Name: name, Cause: "obs names no command for its adapter " + name}
		}
		argv := make([]string, len(command))
		for i, a := range command {
			argv[i] = pyStr(a)
		}
		code, out, errs := load(ctx, run, folder, append(argv, "--help"))
		if code != 0 {
			return Loaded{Name: name, Cause: fmt.Sprintf("%s --help in %s failed: %s", strings.Join(argv, " "), folder, last(out, errs, code))}
		}
	}
	return Loaded{Name: name, Version: pyStr(entry["version"])}
}

// ObsFolderVariable is the variable that names obs's machine folder, where it installs components.
const ObsFolderVariable = "OBS_LOCAL_FOLDER"

// ObsFolder is SE's own folder for the components obs installs for it, `<se>/.se/obs-local`, the
// one the suite uses: one machine folder shared by two SEs that lock different releases (an
// installed SE and its newer checkout) had each start reinstall the other's, fetch and build
// included, 30 to 119 s per start (SE#1991).
func ObsFolder(se string) string { return filepath.Join(se, ".se", "obs-local") }

// ObsContext is ctx with obs's machine folder SE's own (ObsFolder), unless the machine names one.
func ObsContext(ctx context.Context, se string, env func(string) string) context.Context {
	if env != nil && env(ObsFolderVariable) != "" {
		return ctx
	}
	return WithEnv(ctx, ObsFolderVariable+"="+ObsFolder(se))
}

// placeArgv is SE's finder placing SE's own tree at its lock, `se_modules.py sync --quiet`
// (Finder), with the machine-local configuration where one is named.
func placeArgv(se, localConfig string) []string {
	argv := []string{"uv", "run", "--no-project", "--python", ">=" + PythonVersion, "python",
		filepath.ToSlash(filepath.Join(se, "scripts", "se_modules.py")), "--root", se}
	if localConfig != "" {
		argv = append(argv, "--local", localConfig)
	}
	return append(argv, "sync", "--quiet")
}

// placeRefusal is the finder's refusal: its `error:` message, its first line and the rest.
func placeRefusal(out, errs string, code int) []string {
	said := lines(errs)
	for i, line := range said {
		if text, ok := strings.CutPrefix(line, "error: "); ok {
			return append([]string{text}, said[i+1:]...)
		}
	}
	return []string{last(out, errs, code)}
}

// LoadRequired loads SE's required components from SE's root, whatever the working directory:
// SE's tree placed at its lock (SE's Python finder, until kern's components verb ports it), then
// each answering, kern as loadKern, obs by importing, every other as a component obs installs.
// What loaded, and the stop lines naming each that did not.
func LoadRequired(ctx context.Context, w World, se, root, localConfig string, k Kern, ask func(context.Context, string, string) Object) ([]Loaded, []string) {
	if !isFile(filepath.Join(se, "se.toml")) {
		return nil, nil
	}
	config := localConfig
	if config == "" {
		config = template.LocalConfig()
	}
	paths, err := template.LocalPathsAt(config)
	var modules []template.Declared
	var locked map[string][2]string
	if err == nil {
		var all []template.Declared
		if all, err = template.Components(se); err == nil {
			for _, m := range all {
				if !m.Optional {
					modules = append(modules, m)
				}
			}
			locked, err = template.Lock(se)
		}
	}
	if err != nil {
		return nil, []string{Stop + ": SE's required components cannot be read: " + err.Error()}
	}
	if len(modules) == 0 {
		return nil, nil
	}
	var names []string
	for _, m := range modules {
		names = append(names, m.Name)
	}
	if code, out, errs := load(ctx, w.Run, se, placeArgv(se, localConfig)); code != 0 {
		said := placeRefusal(out, errs, code)
		var loaded []Loaded
		for _, name := range names {
			loaded = append(loaded, Loaded{Name: name, Cause: "not placed"})
		}
		return loaded, append([]string{fmt.Sprintf("%s: SE's required components (%s) cannot be placed in %s: %s", Stop, strings.Join(names, ", "), se, said[0])}, said[1:]...)
	}
	ctx = ObsContext(ctx, se, w.Env)
	var said Object
	why, obs := "", ""
	for _, m := range modules {
		if m.Name == "kern" {
			continue
		}
		found := false
		for _, o := range modules {
			if o.Name == "obs" {
				found = true
				obs, _ = resolveComponent(se, "obs", paths)
				said, why = probeObs(ctx, w.Run, obs)
			}
		}
		if !found {
			why = "SE's se.toml declares no obs, which loads them"
		}
		break
	}
	var loaded []Loaded
	for _, m := range modules {
		switch {
		case m.Name == "kern":
			loaded = append(loaded, loadKern(ctx, se, root, k, ask))
		case said == nil:
			loaded = append(loaded, Loaded{Name: m.Name, Cause: why})
		case m.Name == "obs":
			version := pyStr(said["obs"])
			if !truthy(said["obs"]) {
				version = "unknown"
			}
			loaded = append(loaded, Loaded{Name: "obs", Version: version})
		default:
			loaded = append(loaded, loadObsComponent(ctx, w.Run, m.Name, locked[m.Name][0], obs, said))
		}
	}
	var stops []string
	for _, l := range loaded {
		if l.Cause != "" {
			stops = append(stops, fmt.Sprintf("%s: the required component %s did not load: %s", Stop, l.Name, l.Cause))
		}
	}
	return loaded, stops
}

// Copilot's request guards (scripts/copilot_guards.py owns them, docs/copilot.md "What a
// session costs"): each guard's setting in the project's se.toml [copilot], its built-in value,
// and the behaviour each of its values causes under Copilot; false is the guard on.
var guards = []struct {
	name            string
	builtIn         bool
	ifFalse, ifTrue string
}{
	{"refuse_stop", false, "the Stop hook never refuses a stop; it says what is undelivered",
		"the Stop hook refuses a stop while the work is undelivered, [stop] refusals times in a row"},
}

// copilotSettings is each guard's setting in the project's se.toml [copilot], its built-in value
// where unset, as copilot_guards.py `settings` reads it: refused for a copilot that is no table, a
// setting that is not true or false, or an se.toml that does not parse.
func copilotSettings(root string) (map[string]bool, error) {
	values := map[string]bool{}
	err := func() error {
		table := map[string]any{}
		path := ""
		if root != "" {
			path = filepath.Join(root, "se.toml")
		}
		if path != "" && isFile(path) {
			data, err := readTOML(path)
			if err != nil {
				var syntax error = err
				if !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("cannot read %s: %v", path, strings.TrimPrefix(syntax.Error(), path+": "))
				}
			}
			raw, has := data["copilot"]
			if has {
				var ok bool
				if table, ok = raw.(map[string]any); !ok {
					return fmt.Errorf("copilot in %s must be a table; fix it or remove it for the built-in defaults", path)
				}
			}
		}
		for _, g := range guards {
			value, has := table[g.name]
			if !has {
				values[g.name] = g.builtIn
				continue
			}
			b, ok := value.(bool)
			if !ok {
				return fmt.Errorf("copilot.%s in %s must be true or false; fix it or remove it for the built-in %t", g.name, path, g.builtIn)
			}
			values[g.name] = b
		}
		return nil
	}()
	if err != nil {
		return nil, err
	}
	return values, nil
}

// CopilotGuarded says whether the guard name is on under Copilot, its setting false, as
// copilot_guards.py `guarded` says it: an unreadable setting keeps the guard on, so a typo never
// spends requests.
func CopilotGuarded(root, name string) bool {
	values, err := copilotSettings(root)
	return err != nil || !values[name]
}

// copilotState is one line per guard, as copilot_guards.py `state` writes it: its setting,
// whether that is the built-in value, and the behaviour it causes.
func copilotState(root string) []string {
	values, err := copilotSettings(root)
	broken := ""
	if err != nil {
		values = map[string]bool{}
		broken = " (" + err.Error() + "; every guard stays on)"
	}
	var out []string
	for _, g := range guards {
		value := values[g.name]
		line := fmt.Sprintf("[copilot] %s = %t", g.name, value)
		if value == g.builtIn && broken == "" {
			line += " (built in)"
		}
		behaviour := g.ifFalse
		if value {
			behaviour = g.ifTrue
		}
		out = append(out, line+": "+behaviour+broken)
	}
	return out
}

// CopilotGuards is the start context's line under Copilot that names what each guard makes SE
// do; none elsewhere.
func CopilotGuards(root, host string) []string {
	if host != "copilot" {
		return nil
	}
	return []string{"Copilot guards: " + strings.Join(copilotState(root), "; ") + `. docs/copilot.md "What a session costs" says what each costs.`}
}
