package obs

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	toml "github.com/pelletier/go-toml/v2"

	"se/components/template"
)

// Owner is where obs documents its components, which its refusals name.
const Owner = "obs's README"

// Installed is Adapter as obs's machine folder lists it: its manifest (adapter.json), the folder
// its commands run from, the components it requires that are not installed (such as its default
// style), and the version of each installed component.
type Installed struct {
	Manifest map[string]any
	Folder   string
	Missing  []string
	Versions map[string]string
}

// Name is the manifest's name.
func (i *Installed) Name() string { name, _ := i.Manifest["name"].(string); return name }

// installedList is obs's machine folder's components.json: each installed component by name, with
// its kind and version.
func (d *Door) installedList() (map[string]map[string]string, error) {
	path := filepath.Join(d.LocalFolder(), "components.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return map[string]map[string]string{}, nil
	}
	var list struct {
		Components []map[string]any `json:"components"`
	}
	if err == nil {
		err = json.Unmarshal(data, &list)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: components: cannot be read (%v). Remove the file and install the components again; see %s (Installed components)", path, err, Owner)
	}
	found := map[string]map[string]string{}
	for _, entry := range list.Components {
		item := map[string]string{}
		for _, key := range []string{"name", "kind", "version", "commit"} {
			item[key] = fmt.Sprint(entry[key])
		}
		found[item["name"]] = item
	}
	return found, nil
}

// requirements are the components the installed tree of a component requires, by name: each
// entry of its se.toml's [components] but those marked optional, in the file's order.
func requirements(tree string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(tree, "se.toml"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Components map[string]map[string]any `toml:"components"`
	}
	if err := toml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("%s: se.toml: cannot be read (%v)", tree, err)
	}
	var names []string
	for _, match := range tableHeader.FindAllStringSubmatch(string(data), -1) {
		entry, ok := manifest.Components[match[1]]
		if !ok || entry["optional"] == true || contains(names, strings.ToLower(match[1])) {
			continue
		}
		names = append(names, strings.ToLower(match[1]))
	}
	return names, nil
}

func contains(list []string, item string) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}
	return false
}

// InstalledAdapter is Adapter as obs finds it among the machine's installed components; nil and
// the refusal obs gives, which names AdapterRemedy, where it is missing or of another kind.
func (d *Door) InstalledAdapter() (*Installed, string) {
	list, err := d.installedList()
	if err != nil {
		return nil, err.Error()
	}
	entry, ok := list[Adapter]
	if !ok {
		return nil, fmt.Sprintf("--adapter: %s: no adapter component '%s' is installed. Run %s; see %s (Naming a component).", Adapter, Adapter, AdapterRemedy, Owner)
	}
	if entry["kind"] != "adapter" {
		return nil, fmt.Sprintf("--adapter: %s: the installed component '%s' is a %s, not an adapter. Name an installed adapter; see %s (Naming a component).", Adapter, Adapter, entry["kind"], Owner)
	}
	folder := filepath.Join(d.LocalFolder(), "components", Adapter)
	data, err := os.ReadFile(filepath.Join(folder, "adapter.json"))
	var manifest map[string]any
	if err == nil {
		err = json.Unmarshal(data, &manifest)
	}
	if err != nil {
		return nil, fmt.Sprintf("Invalid adapter manifest %s: %v", filepath.Join(folder, "adapter.json"), err)
	}
	if manifest["name"] != Adapter {
		return nil, fmt.Sprintf("Adapter manifest %s declares '%v', not '%s'.", filepath.Join(folder, "adapter.json"), manifest["name"], Adapter)
	}
	required, err := requirements(folder)
	if err != nil {
		return nil, err.Error()
	}
	adapter := &Installed{Manifest: manifest, Folder: folder, Versions: map[string]string{}, Missing: []string{}}
	for _, name := range required {
		if _, ok := list[name]; !ok {
			adapter.Missing = append(adapter.Missing, name)
		}
	}
	sortStrings(adapter.Missing)
	for name, item := range list {
		adapter.Versions[name] = item["version"]
	}
	return adapter, ""
}

// Locked is one component an install takes: its name and the version se.lock locks.
type Locked struct{ Name, Version string }

// LockedComponents are name and the components it requires, its se.toml's [components] but the
// optional ones and theirs in turn, each at the version lock locks, requirements first: the set an
// install takes, so a build never runs on a release SE's lock has not taken (docs/modules.md
// "Lock-only installs"). manifest answers a component's se.toml text, "" where it has none.
func LockedComponents(lock map[string][2]string, manifest func(string) string, name string) ([]Locked, error) {
	var order []Locked
	var visit func(component string, chain []string) error
	visit = func(component string, chain []string) error {
		for _, seen := range order {
			if seen.Name == component {
				return nil
			}
		}
		if contains(chain, component) {
			return nil
		}
		text := manifest(component)
		var names []string
		if text != "" {
			var parsed struct {
				Components map[string]any `toml:"components"`
			}
			if err := toml.Unmarshal([]byte(text), &parsed); err == nil {
				for _, match := range tableHeader.FindAllStringSubmatch(text, -1) {
					entry, _ := parsed.Components[match[1]].(map[string]any)
					if entry != nil && entry["optional"] == true {
						continue
					}
					names = append(names, strings.ToLower(match[1]))
				}
			}
		}
		next := append(append([]string{}, chain...), component)
		for _, required := range names {
			if err := visit(required, next); err != nil {
				return err
			}
		}
		locked, ok := lock[component]
		if !ok {
			return fmt.Errorf("se.lock locks no release of %s: run se_modules.py sync and commit se.lock", strings.Join(next, " -> "))
		}
		order = append(order, Locked{component, locked[0]})
		return nil
	}
	return order, visit(name, nil)
}

// LockSet is LockedComponents of SE's own lock and clones (.se/modules/<name>/se.toml).
func (d *Door) LockSet() ([]Locked, error) {
	lock, err := template.Lock(d.SE)
	if err != nil {
		return nil, err
	}
	return LockedComponents(lock, func(name string) string {
		data, err := os.ReadFile(filepath.Join(d.SE, ".se", "modules", name, "se.toml"))
		if err != nil {
			return ""
		}
		return string(data)
	}, Adapter)
}

// InstallWaits are the waits before each retry of an install github.com refused: its rate limits
// on listing an owner's repositories lift within a minute.
var InstallWaits = []int{20, 60}

// refused is an HTTP answer obs warns of when github.com refuses to list its components' repositories.
var refused = regexp.MustCompile(`\bHTTP (403|429)\b`)

// Install installs components from obs in their order, each at its version (`obs-components
// install <name> <version>`): its exit code and the last line obs said, stopping at the first
// install that fails.
func (d *Door) Install(ctx context.Context, obs string, components []Locked) (int, string) {
	code, last := 0, "nothing to install"
	for _, c := range components {
		code, last = d.installOne(ctx, obs, []string{"obs-components", "install", c.Name, c.Version})
		if code != 0 {
			break
		}
	}
	return code, last
}

// installOne runs one obs-components command from obs: its exit code and the last line it said.
// Where obs warned that github.com refused it (HTTP 403 or 429, a rate limit), it is tried again
// after each of InstallWaits; a lasting refusal's last line names that HTTP answer.
func (d *Door) installOne(ctx context.Context, obs string, command []string) (int, string) {
	for attempt := 0; ; attempt++ {
		said := d.Run(ctx, Call{Dir: d.SE, Env: d.ChildEnvironment(),
			Argv: append([]string{"uv", "run", "--quiet", "--project", obs}, command...)})
		lines := strings.Split(strings.TrimSpace(said.Stdout+said.Stderr), "\n")
		last := strings.TrimSpace(lines[len(lines)-1])
		if last == "" {
			last = fmt.Sprintf("exit code %d", said.Code)
		}
		if said.Err != nil {
			return 127, said.Err.Error()
		}
		var refusals []string
		for _, line := range lines {
			if refused.MatchString(line) {
				refusals = append(refusals, strings.TrimSpace(line))
			}
		}
		if said.Code == 0 || len(refusals) == 0 {
			return said.Code, last
		}
		if !refused.MatchString(last) {
			last = fmt.Sprintf("%s; github.com refused it: %s", last, refusals[len(refusals)-1])
		}
		if attempt == len(InstallWaits) {
			return said.Code, last
		}
		wait := InstallWaits[attempt]
		fmt.Fprintf(d.Stderr, "render: `%s` failed, github.com refused it (%s); trying again in %d s (attempt %d of %d)\n",
			strings.Join(command, " "), refusals[len(refusals)-1], wait, attempt+2, len(InstallWaits)+1)
		d.Sleep(secondsDuration(wait))
	}
}

// offLock is each locked component the machine holds at another version than se.lock's, as
// `<name> <installed> (locked <version>)`; one not installed is Missing's.
func offLock(adapter *Installed, locked []Locked) []string {
	var found []string
	for _, l := range locked {
		if v, ok := adapter.Versions[l.Name]; ok && v != l.Version {
			found = append(found, fmt.Sprintf("%s %s (locked %s)", l.Name, v, l.Version))
		}
	}
	return found
}

// Ready is Adapter with every component it requires, as obs finds them, installed first where one
// is missing or off the lock: its manifest with its folder and ""; or nil and why, naming the
// command and obs's refusal, before any build. A door asks obs once per obs folder.
func (d *Door) Ready(ctx context.Context, obs string) (*Installed, string) {
	d.mu.Lock()
	if adapter, ok := d.ready[obs]; ok {
		d.mu.Unlock()
		return adapter, ""
	}
	d.mu.Unlock()
	adapter, refusal := d.InstalledAdapter()
	locked, err := d.LockSet()
	if err != nil {
		return nil, err.Error()
	}
	if adapter == nil || len(adapter.Missing) > 0 || len(offLock(adapter, locked)) > 0 {
		_, said := d.Install(ctx, obs, locked)
		before := adapter
		adapter, refusal = d.InstalledAdapter()
		if adapter == nil {
			return nil, fmt.Sprintf("obs finds no adapter component %s (%s), and `%s` from %s installed none (%s). "+
				"Install it there, where obs's remotes reach a repository that offers it", Adapter, refusal, AdapterRemedy, obs, said)
		}
		if moved := offLock(adapter, locked); len(moved) > 0 {
			return nil, fmt.Sprintf("obs finds %s after `obs-components install` of the versions se.lock locks from %s (%s). "+
				"Run it there, where obs's remotes reach those releases", strings.Join(moved, ", "), obs, said)
		}
		if len(adapter.Missing) > 0 {
			var commands []string
			for _, name := range adapter.Missing {
				commands = append(commands, "`obs-components install "+name+"`")
			}
			return nil, fmt.Sprintf("obs finds %s without the components it requires, %s, and `%s` from %s installed none (%s). "+
				"Run %s there, where obs's remotes reach a repository that offers it", Adapter, strings.Join(adapter.Missing, ", "),
				AdapterRemedy, obs, said, strings.Join(commands, ", "))
		}
		switch moved := offLockOf(before, locked); {
		case before == nil:
			fmt.Fprintf(d.Stderr, "render: installed obs's adapter component %s at %s\n", Adapter, adapter.Folder)
		case len(moved) > 0:
			fmt.Fprintf(d.Stderr, "render: installed the versions se.lock locks in place of %s\n", strings.Join(moved, ", "))
		default:
			fmt.Fprintf(d.Stderr, "render: installed the components %s requires, %s\n", Adapter, strings.Join(before.Missing, ", "))
		}
	}
	d.mu.Lock()
	if d.ready == nil {
		d.ready = map[string]*Installed{}
	}
	d.ready[obs] = adapter
	d.mu.Unlock()
	return adapter, ""
}

func offLockOf(adapter *Installed, locked []Locked) []string {
	if adapter == nil {
		return nil
	}
	return offLock(adapter, locked)
}

// InstallHTML installs Adapter where it is missing (Ready): 0 once obs finds it, saying where on
// out; 1 where none can be installed, naming the command.
func (d *Door) InstallHTML(ctx context.Context, obs string, out func(string)) int {
	adapter, refusal := d.Ready(ctx, obs)
	if adapter == nil {
		fmt.Fprintf(d.Stderr, "render: %s\n", refusal)
		return 1
	}
	out(fmt.Sprintf("render: obs builds with %s at %s\n", Adapter, adapter.Folder))
	return 0
}
