package start

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"kern/v4/git"
	"kern/v4/home"
	"se/components/template"
)

// The start's status, the session's greeting (docs/start.md "Start and refresh", docs/boot.md
// "The start report"): it answers from what is on disk and the cached update check, never from
// the network, and starts the check in the background when the cache is stale: this binary's
// `start-check` (check.go), which status starts through Spawn; obs's probe and its component
// installs are obs's Python, run through Run.

// MaxAge is how long, in seconds, a cached update check stays fresh.
const MaxAge = 3600

// RunningFor is how long, in seconds, a started background check counts as running.
const RunningFor = 120

// CacheEnv names the update check's cache where it is set (default ~/.se/start-check.json).
const CacheEnv = "SE_START_CACHE"

// pluginManifest is Claude Code's plugin manifest in a checkout or an installed copy.
const pluginManifest = ".claude-plugin/plugin.json"

// cloudEnv is "true" in a Claude Code cloud session.
const cloudEnv = "CLAUDE_CODE_REMOTE"

const cloudPlugins = `docs/install.md "Claude Code cloud"`

// checkRemedy is what a check that failed names, SE's root in it.
func checkRemedy(se string) string {
	return "run it by hand to see the cause: " + command(se, "start-check")
}

// World is the outside the start reaches: the clock, the start of the background check, the
// programs it runs (kern's status and restart, obs's probe and installs, SE's finder and work
// check, Claude Code's command line, the project's component listing), the names the core holds
// live, the environment. Tests replace each; a real one is Real.
type World struct {
	Now   func() float64                                // seconds since the epoch
	Spawn func(dir string, argv []string) error         // a detached start of the background check
	Run   Run                                           // a program, waited for
	Feed  Feed                                          // a program, waited for, a file on its standard input
	Live  func(ctx context.Context, root string) Object // the names the core holds, or nil
	Env   func(string) string                           // the environment
	Self  string                                        // the running se binary
	Probe func() []Probe                                // the start's battery; nil: none
}

// Feed runs a program in dir as Run does, the file at stdin on its standard input.
type Feed func(ctx context.Context, dir string, argv []string, stdin string) (stdout, stderr string, code int, err error)

// Object is a JSON object as the cache and the core hold it, its numbers json.Number.
type Object = map[string]any

// StatusRequest is what `se start-status` was asked: SE's root, the project, the machine-local
// configuration and the cache, the mode, and what bootstrap.sh said.
type StatusRequest struct {
	SE, Root, Local, Cache       string
	Greeting, Hook, Offline      bool
	Full                         bool // with Greeting or Hook: the details below the report's header
	Host                         string
	Notes                        []string
	KernBin, KernFailed, KernOff string
}

// Item is one thing SE uses: SE itself or a component of the project.
type Item struct {
	Name, Kind string   // kind: se, range, local, commit, nested
	Version    *Version // in use
	URL        string   // where newer versions are looked up; "": not looked up
	Range      string
	Note       string // in use, where no version says it (a local path, a commit pin)
}

func (i Item) bounds() (Version, Version, bool) {
	switch {
	case i.Kind == "range":
		low, high, err := template.VersionBounds(i.Name, i.Range)
		return low, high, err == nil
	case i.Kind == "se" && i.Version != nil:
		return *i.Version, Version{i.Version[0] + 1, 0, 0}, true
	}
	return Version{}, Version{}, false
}

// Counts is what the plugin loads: its skills, the rules in force, its sub-agents.
type Counts struct{ Skills, Rules, Subagents int }

// Local is everything the status reads from disk.
type Local struct {
	SEVersion   *Version
	DocsURL     string
	Counts      Counts
	Items       []Item
	Errors      []string
	Lacking     []Lack
	SkillsError string
	Required    []Item
}

// State is an item with what its update check found.
type State struct {
	Item                 Item
	Latest, Due, Outside *Version
	Error                string
	Unchecked            bool
}

// Loaded is one of SE's required components as the start found it.
type Loaded struct{ Name, Version, Cause, Note string }

// Report is what status answers.
type Report struct {
	Local          Local
	States         []State
	CheckedAt      *float64
	Running        bool
	Now            float64
	Work           Object
	Root           string
	Components     Object
	Required       []Loaded
	RequiredStates []State
	Versions       []Part       // each part's version and its source (Versions)
	Agreement      Agreement    // the case the versions make
	Hooks          *SelfTest    // the hooks' self-test; nil where none ran
	Capabilities   []Capability // what the start's battery found (Battery)
}

// Errors are the reads that failed: the local ones and each item's check.
func (r Report) Errors() []string {
	out := append([]string(nil), r.Local.Errors...)
	for _, s := range r.States {
		if s.Error != "" {
			out = append(out, s.Error)
		}
	}
	return out
}

func vtext(v *Version) string {
	if v == nil {
		return "none"
	}
	return v.String()
}

func parseVersion(v any) *Version {
	text, ok := v.(string)
	if !ok {
		return nil
	}
	found, ok := ParseVersion(text)
	if !ok {
		return nil
	}
	return &found
}

// readTOML is a TOML file as a map; an error where it does not parse or read.
func readTOML(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	found := map[string]any{}
	if err := toml.Unmarshal(data, &found); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	return found, nil
}

// project is `[project]` of root's se.toml; none where it has none or does not read.
func project(root string) map[string]any {
	data, err := readTOML(filepath.Join(root, "se.toml"))
	if err != nil {
		return map[string]any{}
	}
	p, _ := data["project"].(map[string]any)
	if p == nil {
		return map[string]any{}
	}
	return p
}

// origin is the origin of the clone at dir where it is one, else "".
func origin(ctx context.Context, dir string) string {
	if !exists(filepath.Join(dir, ".git")) {
		return ""
	}
	out, err := git.Run(ctx, dir, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// docsURL is se.toml's docs_url where it sets one, else the docs of SE's home from its origin.
func docsURL(ctx context.Context, se string) string {
	if explicit, ok := project(se)["docs_url"].(string); ok && explicit != "" {
		return explicit
	}
	if h, ok := home.Parse(origin(ctx, se)); ok {
		return h.Docs()
	}
	return ""
}

// ReadLocal is SE's version, docs and counts, and each component's version in use; never the
// network.
func ReadLocal(ctx context.Context, se, root, localConfig string, env func(string) string) Local {
	var errs []string
	if localConfig == "" {
		localConfig = template.LocalConfig()
	}
	paths, err := template.LocalPathsAt(localConfig)
	if err != nil {
		errs = append(errs, "machine-local configuration: "+err.Error())
		paths = map[string]string{}
	}
	seVersion := parseVersion(project(se)["version"])
	items := []Item{seItem(ctx, se, seVersion, paths, env)}
	if root != "" && isFile(filepath.Join(root, "se.toml")) && len(errs) == 0 {
		extra, err := projectItems(ctx, root, paths)
		if err != nil {
			errs = append(errs, "modules of "+filepath.Join(root, "se.toml")+": "+err.Error())
		} else {
			items = append(items, extra...)
		}
	}
	missing, skillsError := Lacking(se, env)
	required, problem := requiredItems(ctx, se, paths)
	return Local{seVersion, docsURL(ctx, se), CountsOf(se), items, append(errs, problem...), missing, skillsError, required}
}

func projectItems(ctx context.Context, root string, paths map[string]string) ([]Item, error) {
	locked, err := template.Lock(root)
	if err != nil {
		return nil, err
	}
	modules, err := template.Components(root)
	if err != nil {
		return nil, err
	}
	var items []Item
	own := map[string]bool{}
	for _, m := range modules {
		items = append(items, moduleItem(ctx, root, m, paths, locked))
		own[strings.ToLower(m.Name)] = true
	}
	names := make([]string, 0, len(locked))
	for name := range locked {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !own[strings.ToLower(name)] {
			items = append(items, Item{Name: name, Kind: "nested", Version: parseVersion(locked[name][0]),
				URL: origin(ctx, filepath.Join(root, ".se", "modules", name)), Note: "held by a component of the tree"})
		}
	}
	return items, nil
}

// requiredItems is SE's own required components, each at SE's lock, and what could not be read.
func requiredItems(ctx context.Context, se string, paths map[string]string) ([]Item, []string) {
	if !isFile(filepath.Join(se, "se.toml")) {
		return nil, nil
	}
	fail := func(err error) []string {
		return []string{"SE's own components in " + filepath.Join(se, "se.toml") + ": " + err.Error()}
	}
	locked, err := template.Lock(se)
	if err != nil {
		return nil, fail(err)
	}
	modules, err := template.Components(se)
	if err != nil {
		return nil, fail(err)
	}
	var items []Item
	for _, m := range modules {
		if !m.Optional {
			items = append(items, moduleItem(ctx, se, m, paths, locked))
		}
	}
	return items, nil
}

// checkoutVersion is CheckoutVersion as a pointer, nil where it sets none or does not read.
func checkoutVersion(dir string) *Version {
	v, ok, err := CheckoutVersion(dir)
	if err != nil || !ok {
		return nil
	}
	return &v
}

// resolveComponent is se_modules.py `resolve`: the machine's local path where it is a folder,
// else the pinned clone; whether it is local.
func resolveComponent(root, name string, paths map[string]string) (string, bool) {
	if p, ok := paths[name]; ok && isDir(p) {
		return p, true
	}
	return filepath.Join(root, ".se", "modules", name), false
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func moduleItem(ctx context.Context, root string, m template.Declared, paths map[string]string, locked map[string][2]string) Item {
	checkout, local := resolveComponent(root, m.Name, paths)
	if local {
		return Item{Name: m.Name, Kind: "local", Version: checkoutVersion(checkout), Range: m.Version, Note: "local path " + checkout}
	}
	url := origin(ctx, checkout)
	if m.Version != "" {
		text := locked[m.Name][0]
		note := ""
		if text == "" {
			note = "not locked (run se_modules.py sync)"
		}
		return Item{Name: m.Name, Kind: "range", Version: parseVersion(text), URL: url, Range: m.Version, Note: note}
	}
	var version *Version
	if exists(filepath.Join(checkout, ".git", "index")) {
		version = checkoutVersion(checkout)
	}
	ref := m.Ref
	if len(ref) > 7 {
		ref = ref[:7]
	}
	return Item{Name: m.Name, Kind: "commit", Version: version, URL: url, Note: "pinned to commit " + ref}
}

// claudeDir is Claude Code's configuration folder.
func claudeDir(env func(string) string) string {
	if dir := env("CLAUDE_CONFIG_DIR"); dir != "" {
		return expand(dir)
	}
	return expand("~/.claude")
}

func expand(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, strings.TrimPrefix(path, "~"))
		}
	}
	return path
}

func readJSON(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

func jsonObject(path string) Object {
	v, _ := readJSON(path)
	o, _ := v.(map[string]any)
	if o == nil {
		return Object{}
	}
	return o
}

// pluginField is a string field of the plugin manifest in root, "" where it has none.
func pluginField(root, key string) string {
	text, _ := jsonObject(filepath.Join(root, pluginManifest))[key].(string)
	return text
}

// marketplaceRepository is the repository Claude Code installed the copy at se from, as its
// records name it.
func marketplaceRepository(se string, env func(string) string) string {
	plugins, _ := jsonObject(filepath.Join(claudeDir(env), "plugins", "installed_plugins.json"))["plugins"].(map[string]any)
	keys := make([]string, 0, len(plugins))
	for key := range plugins {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	marketplace := ""
	for _, key := range keys {
		entries, ok := plugins[key].([]any)
		if !ok {
			entries = []any{plugins[key]}
		}
		for _, entry := range entries {
			e, _ := entry.(map[string]any)
			if path, ok := e["installPath"].(string); ok && same(expand(path), se) {
				_, marketplace, _ = strings.Cut(key, "@")
				break
			}
		}
		if marketplace != "" {
			break
		}
	}
	if marketplace == "" {
		return ""
	}
	known, _ := jsonObject(filepath.Join(claudeDir(env), "plugins", "known_marketplaces.json"))[marketplace].(map[string]any)
	source, _ := known["source"].(map[string]any)
	if source["source"] == "github" {
		if repo, ok := source["repo"].(string); ok && repo != "" {
			return "https://github.com/" + repo
		}
	}
	if url, ok := source["url"].(string); ok && source["source"] == "git" && url != "" {
		return url
	}
	return ""
}

func seItem(ctx context.Context, se string, version *Version, paths map[string]string, env func(string) string) Item {
	if p, ok := paths["se"]; ok && same(p, se) {
		return Item{Name: "SE", Kind: "local", Version: version, Note: "local path " + se}
	}
	if url := origin(ctx, se); url != "" {
		return Item{Name: "SE", Kind: "se", Version: version, URL: url}
	}
	repository := pluginField(se, "repository")
	if repository == "" {
		repository = marketplaceRepository(se, env)
	}
	if repository != "" {
		return Item{Name: "SE", Kind: "se", Version: version, URL: repository, Note: "an installed copy"}
	}
	return Item{Name: "SE", Kind: "se", Version: version,
		Note: "an installed copy without a repository in " + pluginManifest + " or a marketplace record, not checked"}
}

// Assess is an item's state from the cached remotes; nil remotes: no check has run.
func Assess(item Item, remotes Object) State {
	if item.URL == "" {
		return State{Item: item}
	}
	entry, ok := remotes[item.URL].(map[string]any)
	if !ok {
		if _, has := remotes[item.URL]; !has {
			return State{Item: item, Unchecked: true}
		}
		entry = map[string]any{}
	}
	if e, has := entry["error"]; has {
		return State{Item: item, Error: item.Name + ": " + pyStr(e)}
	}
	var versions []Version
	list, _ := entry["versions"].([]any)
	for _, v := range list {
		parts, _ := v.([]any)
		if len(parts) != 3 {
			continue
		}
		var found Version
		for i, p := range parts {
			n, _ := p.(json.Number).Int64()
			found[i] = int(n)
		}
		versions = append(versions, found)
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i].less(versions[j]) })
	var latest *Version
	if len(versions) > 0 {
		latest = &versions[len(versions)-1]
	}
	low, high, ok := item.bounds()
	if !ok || item.Kind == "commit" {
		return State{Item: item, Latest: latest}
	}
	var best, above *Version
	for i := range versions {
		v := &versions[i]
		if !v.less(low) && v.less(high) && (best == nil || best.less(*v)) {
			best = v
		}
		if !v.less(high) && (above == nil || above.less(*v)) {
			above = v
		}
	}
	var due *Version
	if best != nil && (item.Version == nil || item.Version.less(*best)) {
		due = best
	}
	return State{Item: item, Latest: latest, Due: due, Outside: above}
}

// Cache is the last update check: per url its versions or its error, when it ran and when a
// check was started, what is due in the work and the project's component listing.
type Cache struct {
	CheckedAt, StartedAt *float64
	Remotes              Object
	Work, Components     Object
}

// DefaultCache is $SE_START_CACHE, else ~/.se/start-check.json.
func DefaultCache(env func(string) string) string {
	if path := env(CacheEnv); path != "" {
		return expand(path)
	}
	return expand("~/.se/start-check.json")
}

func number(v any) *float64 {
	n, ok := v.(json.Number)
	if !ok {
		return nil
	}
	f, err := n.Float64()
	if err != nil {
		return nil
	}
	return &f
}

// ReadCache reads the cache at path; an empty one where it does not read.
func ReadCache(path string) Cache {
	v, err := readJSON(path)
	data, ok := v.(map[string]any)
	if err != nil || !ok {
		return Cache{Remotes: Object{}}
	}
	c := Cache{CheckedAt: number(data["checked_at"]), StartedAt: number(data["started_at"]), Remotes: Object{}}
	if r, ok := data["remotes"].(map[string]any); ok {
		c.Remotes = r
	}
	c.Work, _ = data["work"].(map[string]any)
	c.Components, _ = data["components"].(map[string]any)
	return c
}

// Write writes the cache atomically: a status reading at the same time sees the old or the new.
func (c Cache) Write(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data := map[string]any{"checked_at": c.CheckedAt, "started_at": c.StartedAt, "remotes": c.Remotes,
		"work": c.Work, "components": c.Components}
	if c.Work == nil {
		data["work"] = nil
	}
	if c.Components == nil {
		data["components"] = nil
	}
	text, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "*.tmp")
	if err != nil {
		return err
	}
	_, err = f.Write(text)
	if closed := f.Close(); err == nil {
		err = closed
	}
	if err != nil {
		os.Remove(f.Name())
		return err
	}
	return os.Rename(f.Name(), path)
}

// fresh says whether the check ran within the hour, read every url and, where the project sets
// a component listing, ran it.
func (c Cache) fresh(urls []string, now float64, key Object) bool {
	if c.CheckedAt == nil || now-*c.CheckedAt >= MaxAge {
		return false
	}
	for _, url := range urls {
		if _, ok := c.Remotes[url]; !ok {
			return false
		}
	}
	return key == nil || componentsOf(c, key) != nil
}

func (c Cache) running(now float64) bool {
	return c.StartedAt != nil && now-*c.StartedAt < RunningFor
}

// componentsCommand is `[project] components` of root's se.toml as an argument array; nil and ""
// where unset, nil and the cause where it is no argument array.
func componentsCommand(root string) ([]string, string) {
	if root == "" {
		return nil, ""
	}
	manifest := filepath.ToSlash(filepath.Join(root, "se.toml"))
	data, err := readTOML(filepath.Join(root, "se.toml"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ""
		}
		return nil, manifest + ": " + err.Error()
	}
	p, _ := data["project"].(map[string]any)
	value, has := p["components"]
	if !has {
		return nil, ""
	}
	list, ok := value.([]any)
	var command []string
	for _, a := range list {
		if s, isText := a.(string); isText && s != "" {
			command = append(command, s)
		} else {
			ok = false
		}
	}
	if !ok || len(command) == 0 {
		return nil, "[project] components of " + manifest + ` is no argument array; set it as components = ["uv", "run", "obs-components"]`
	}
	return command, ""
}

// listingKey is what a cached listing answers for: the project and its command.
func listingKey(root string) Object {
	command, _ := componentsCommand(root)
	if command == nil || root == "" {
		return nil
	}
	args := make([]any, len(command))
	for i, a := range command {
		args[i] = a
	}
	return Object{"root": filepath.ToSlash(root), "command": args}
}

// componentsOf is the cached listing where it answers for key.
func componentsOf(c Cache, key Object) Object {
	found := c.Components
	if key == nil || len(found) == 0 {
		return nil
	}
	for k, v := range key {
		if !jsonEqual(found[k], v) {
			return nil
		}
	}
	return found
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

// checkArgv is the background check: the running se binary's `start-check`.
func checkArgv(self, se, root, localConfig, cache string) []string {
	argv := []string{self, "start-check", "--se", se, "--cache", cache}
	if root != "" {
		argv = append(argv, "--root", root)
	}
	if localConfig != "" {
		argv = append(argv, "--local", localConfig)
	}
	return argv
}

// ReadStatus answers from disk and the cache, and starts the update check in the background when
// the cache is stale.
func ReadStatus(ctx context.Context, w World, se, root, localConfig, cachePath string, offline bool) Report {
	local := ReadLocal(ctx, se, root, localConfig, w.Env)
	now := w.Now()
	cache := ReadCache(cachePath)
	var urls []string
	for _, item := range append(append([]Item(nil), local.Items...), local.Required...) {
		if item.URL != "" {
			urls = append(urls, item.URL)
		}
	}
	running := cache.running(now)
	key := listingKey(root)
	if !offline && !cache.fresh(urls, now, key) && !running {
		cache.StartedAt = &now
		cache.Write(cachePath)
		w.Spawn(se, checkArgv(w.Self, se, root, localConfig, cachePath))
		running = true
	}
	var remotes Object
	if cache.CheckedAt != nil {
		remotes = cache.Remotes
	}
	states := make([]State, len(local.Items))
	for i, item := range local.Items {
		states[i] = Assess(item, remotes)
	}
	required := make([]State, len(local.Required))
	for i, item := range local.Required {
		required[i] = Assess(item, remotes)
	}
	return Report{Local: local, States: states, CheckedAt: cache.CheckedAt, Running: running, Now: now,
		Work: liveOrCached(ctx, w, root, cache.Work), Root: root, Components: componentsOf(cache, key),
		RequiredStates: required}
}

// liveOrCached is what is due in the work: each part the core holds live over the cached one's.
func liveOrCached(ctx context.Context, w World, root string, cached Object) Object {
	var live Object
	if w.Live != nil {
		live = w.Live(ctx, root)
	}
	if live == nil {
		return cached
	}
	out := Object{}
	for k, v := range cached {
		out[k] = v
	}
	for k, v := range live {
		out[k] = v
	}
	return out
}

// pyStr is a JSON value as Python's str() writes it.
func pyStr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return fmt.Sprint(x)
	case int:
		return fmt.Sprint(x)
	}
	data, _ := json.Marshal(v)
	return string(data)
}

var tableHeader = regexp.MustCompile(`(?m)^[ \t]*\[[ \t]*roles[ \t]*\.[ \t]*"?([^\]"\s]+)"?[ \t]*\]`)
