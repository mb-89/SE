package start

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"se/components/template"
)

// The update (docs/boot.md "The update"), `se update` and the skill /se:update: the one command
// the start report names, which takes every newer release, also across a breaking one, and hands
// over the upgrade guides' sections between. The guide's shape is SE's Python's
// (`upgrade_guide.py show --json`), the tree's pins and locks SE's finder's, as for the boot.

// RestartWait bounds one of kern's own commands in the restart: `stop` waits for the core's exit.
const RestartWait = 60 * time.Second

// guideFile is where a repository keeps its upgrade guide (upgrade_guide.py GUIDE).
const guideFile = "docs/upgrading.md"

// Section is one section of an upgrade guide: its title and its text, heading included.
type Section struct {
	Title string `json:"title"`
	Text  string `json:"text"`
	Guide string `json:"-"` // the guide it comes from
}

// guideSections is the sections of the guide at guide that lead name from old to new, as SE's
// upgrade_guide.py reads them; none where it cannot be read.
func guideSections(ctx context.Context, w World, se, guide, name string, old, new Version) []Section {
	argv := python(se, "upgrade_guide.py", "show", "--guide", guide, "--name", name, "--from", old.String(), "--to", new.String(), "--json")
	code, out, _ := within(ctx, w.Run, se, argv, LoadTimeout)
	var found []Section
	if code != 0 || json.Unmarshal([]byte(out), &found) != nil {
		return nil
	}
	for i := range found {
		found[i].Guide = guide
	}
	return found
}

// between is guideSections where old and new are versions and new lies above old.
func between(ctx context.Context, w World, se, guide, name string, old, new *Version) []Section {
	if old == nil || new == nil || !old.less(*new) || !isFile(guide) {
		return nil
	}
	return guideSections(ctx, w, se, guide, name, *old, *new)
}

// SetRange sets `[components.<name>] version` of root's se.toml to `^<version>`; the old range.
func SetRange(root, name string, version Version) (string, error) {
	path := filepath.Join(root, "se.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	text := string(data)
	refuse := fmt.Errorf("%s: [components.%s] has no version line to move", filepath.ToSlash(path), name)
	header := regexp.MustCompile(`(?m)^\[components\.` + regexp.QuoteMeta(name) + `\][^\n]*\n`)
	at := header.FindStringIndex(text)
	if at == nil {
		return "", refuse
	}
	body := text[at[1]:]
	if next := regexp.MustCompile(`(?m)^\[`).FindStringIndex(body); next != nil {
		body = body[:next[0]]
	}
	line := regexp.MustCompile(`(?m)^(version\s*=\s*)"([^"]*)"`).FindStringSubmatchIndex(body)
	if line == nil {
		return "", refuse
	}
	start := at[1] + line[0]
	head, old := body[line[2]:line[3]], body[line[4]:line[5]]
	moved := text[:start] + head + `"^` + version.String() + `"` + text[at[1]+line[1]:]
	return old, os.WriteFile(path, []byte(moved), 0o644)
}

// majorSuffix is a Go module path's major, /v<major> from 2 on (se_modules.py `MAJOR_SUFFIX`).
var majorSuffix = regexp.MustCompile(`/v([2-9]|[1-9][0-9]+)$`)

// goVersion is version as a go.mod's require spells it (se_modules.py `go_version`): v<version>,
// with +incompatible above major 1 for a module path without /v<major>; a path that carries its
// major (kern/v4, kern from 4 on) takes it plain.
func goVersion(v Version, path string) string {
	if v[0] > 1 && !majorSuffix.MatchString(path) {
		return "v" + v.String() + "+incompatible"
	}
	return "v" + v.String()
}

// SetRequire sets the require of name in the go.mod its go pin names to version; the old version.
// A path that carries its major carries the new one, whose imports the component's upgrade guide
// rewrites.
func SetRequire(root, name, pin string, version Version) (string, error) {
	relative, old, err := template.GoRequire(root, name, pin)
	if err != nil {
		return "", err
	}
	path := filepath.Join(root, filepath.FromSlash(relative))
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	pattern := regexp.MustCompile(`(?m)^(\s*(?:require\s+)?)(` + regexp.QuoteMeta(name) + `(?:/v\d+)?)(\s+)v\S+`)
	at := pattern.FindSubmatchIndex(data)
	if at == nil {
		return "", fmt.Errorf("%s: no require %s to move", filepath.ToSlash(path), name)
	}
	module := string(data[at[4]:at[5]])
	if majorSuffix.MatchString(module) {
		module = majorSuffix.ReplaceAllString(module, fmt.Sprintf("/v%d", version[0]))
	}
	moved := string(data[:at[3]]) + module + string(data[at[5]:at[7]]) + goVersion(version, module) + string(data[at[1]:])
	return old, os.WriteFile(path, []byte(moved), 0o644)
}

// movePins moves each of the project's own pins whose newest release lies beyond it to that
// release: a range to `^<newest>` in se.toml, a go pin's require in its go.mod. The lines of what
// moved, and of what only another repository moves (a component's own pin) or no pin moves (a
// commit pin).
func movePins(root string, pins []Pin) ([]string, []string, error) {
	var moved, left []string
	for _, p := range beyondPins(pins) {
		newest, _ := ParseVersion(p.Newest)
		switch {
		case len(p.Path) > 1:
			left = append(left, p.Line+": "+p.holder()+" moves it in its own repository (a ticket there)")
		case p.Go != "":
			old, err := SetRequire(root, p.Name, p.Go, newest)
			if err != nil {
				return moved, left, err
			}
			moved = append(moved, fmt.Sprintf("%s: pin v%s -> v%s (%s; commit it)", p.Name, old, newest, p.Go))
		case p.Version != "":
			old, err := SetRange(root, p.Name, newest)
			if err != nil {
				return moved, left, err
			}
			moved = append(moved, fmt.Sprintf("%s: pin %s -> ^%s (se.toml; commit it)", p.Name, old, newest))
		default:
			left = append(left, fmt.Sprintf("%s: pinned by commit; %s moves it", p.Line, scriptLine("<se>", "se_modules.py", "update", p.Name, fmt.Sprintf("--to v%s", newest))))
		}
	}
	return moved, left, nil
}

// beyondPins is each pin whose newest release lies beyond it, once per holder and name, the last
// listing of it, in the order of first listing.
func beyondPins(pins []Pin) []Pin {
	var order []string
	last := map[string]Pin{}
	for _, p := range pins {
		if !p.Beyond {
			continue
		}
		key := strings.Join(p.Path, "\x00") + "\x01" + p.Name
		if _, seen := last[key]; !seen {
			order = append(order, key)
		}
		last[key] = p
	}
	found := make([]Pin, 0, len(order))
	for _, key := range order {
		found = append(found, last[key])
	}
	return found
}

// heldPins is what the session's update leaves to the issue that owns a pin
// (docs/boot.md "The update"): one line naming the owner's command, then each own pin whose newest
// release lies beyond it and each lock below the newest release its pin admits, each staying as
// it is; a component's own pin is its repository's, as movePins names it. None where nothing is held.
func heldPins(se string, pins []Pin, locked map[string][2]string) []string {
	var held []string
	for _, p := range beyondPins(pins) {
		switch {
		case len(p.Path) > 1:
			held = append(held, p.Line+": "+p.holder()+" moves it in its own repository (a ticket there)")
		case p.Go != "" || p.Version != "":
			held = append(held, p.Line+": the pin stays")
		default:
			held = append(held, p.Line+": pinned by commit; the pin stays")
		}
	}
	seen := map[string]bool{}
	for _, p := range pins {
		if !seen[p.Name] && takes(p, locked) {
			held = append(held, fmt.Sprintf("%s: se.lock %s, the pin admits %s; the lock stays", p.Name, locked[p.Name][0], p.Admitted))
		}
		seen[p.Name] = true
	}
	if len(held) == 0 {
		return nil
	}
	return append([]string{"Pins: this update moves SE and the components placed for the session and leaves every tracked " +
		"file as it is; the issue that owns a pin moves it, run: " + command(se, "update") + " --pins"}, held...)
}

// placeLocked places each component for the session at what the local cache se.lock records,
// where its pin still admits that release, and changes no tracked file: the finder's `sync`, as no
// repository commits the cache (docs/modules.md "The lock").
func placeLocked(ctx context.Context, w World, se, root, localConfig string) error {
	code, out, errs := within(ctx, w.Run, root, finder(se, root, localConfig, "sync", "--quiet"), LoadTimeout)
	if code != 0 {
		return errors.New(refused(out, errs, code))
	}
	return nil
}

// PinnedBinary is the binary a start of root runs, the one its pins name (se_modules.py
// `app_binary`, from the checkout appRoot picks): `~/.se/bin/<name>-<version>`. Where it is not in
// place, that checkout's own `bootstrap.sh --release-binary` places it (fetched from its release,
// else built), linking nothing. Never the installed `~/.se/bin/se` nor the binary an earlier start
// named, which an update leaves behind: an older binary reading a newer tree's wiring kills the core.
func PinnedBinary(ctx context.Context, w World, se, root string) (string, error) {
	app := appRoot(se, root)
	name, version, err := appBinary(app)
	if err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	placed := filepath.Join(home, ".se", "bin", name+"-"+version+suffix)
	if script := filepath.Join(app, "scripts", "bootstrap.sh"); !isFile(placed) && isFile(script) {
		within(ctx, w.Run, app, []string{"bash", filepath.ToSlash(script), "--release-binary"}, PlaceWait)
	}
	if !isFile(placed) {
		return "", fmt.Errorf("the pinned %s %s is not in place at %s; start the session again, or run: bash %s/scripts/bootstrap.sh --binary",
			name, version, filepath.ToSlash(placed), filepath.ToSlash(app))
	}
	return placed, nil
}

// PlaceSessionBinary puts the binary the moved SE pins for the session's checkout in place
// (PinnedBinary) and points `~/.se/bin/<name>`, the `se` the session's shells run, at it, as the
// start's core step does (se_bootstrap.py `link`), before any core restarts on it: an update that
// left the old binary there sent `se boot` to it (SE#2229). Its line, and whether it is in place.
func PlaceSessionBinary(ctx context.Context, w World, se, root string) (string, bool) {
	binary, err := PinnedBinary(ctx, w, se, kernRoot(se, root))
	if err != nil {
		return "se: the session's se and its core stay on the binary they run, as the moved SE's pinned binary is not in place: " + err.Error(), false
	}
	stable, err := LinkBinary(binary)
	if err != nil {
		return "se: " + filepath.Base(binary) + " is in place, but " + filepath.ToSlash(stable) + " could not name it: " + err.Error(), false
	}
	return "se: ~/.se/bin/" + filepath.Base(stable) + " runs " + filepath.Base(binary) + ", the binary the moved SE pins", true
}

// versionSuffix is where `<name>-<version>[.exe]` begins its version.
var versionSuffix = regexp.MustCompile(`-[0-9]`)

// LinkBinary points `<dir>/<name>[.exe]` at binary `<dir>/<name>-<version>[.exe]`: a relative link
// where the file system makes one, else a hard link (Windows without the symbolic link privilege),
// else a copy (se_bootstrap.py `link`). The stable path.
func LinkBinary(binary string) (string, error) {
	base := filepath.Base(binary)
	ext := ""
	if strings.HasSuffix(base, ".exe") {
		ext = ".exe"
	}
	name := base
	if at := versionSuffix.FindStringIndex(base); at != nil {
		name = base[:at[0]]
	}
	stable := filepath.Join(filepath.Dir(binary), name+ext)
	if stable == binary {
		return stable, fmt.Errorf("%s names no version", base)
	}
	if err := os.Remove(stable); err != nil && !errors.Is(err, os.ErrNotExist) {
		return stable, err
	}
	if os.Symlink(base, stable) == nil {
		return stable, nil
	}
	if os.Link(binary, stable) == nil {
		return stable, nil
	}
	data, err := os.ReadFile(binary)
	if err != nil {
		return stable, err
	}
	return stable, os.WriteFile(stable, data, 0o755)
}

// PlaceWait bounds the placement of a pinned binary: a fetch, else a build with go.
var PlaceWait = 5 * time.Minute

// RestartCores restarts, once the update moved SE, each core that runs SE's components, the
// session's and SE's root's, so no component answers with the code it loaded before the move
// (docs/boot.md "The update"). Each is stopped with the binary bootstrap.sh named in its checkout
// (`.se/.runtime/kern.path`), the one it runs, and started again with the binary the moved pins
// name (PinnedBinary), which kern.path then names, and handed the session's start it saved there,
// as bootstrap.sh hands it; a checkout where no core stands is left alone, and one whose pinned
// binary cannot be placed keeps running. One line per core, and whether a restart failed.
func RestartCores(ctx context.Context, w World, se, root string) ([]string, bool) {
	var out []string
	failed := false
	roots := []string{kernRoot(se, root)}
	if roots[0] != se {
		roots = append(roots, se)
	}
	for _, core := range roots {
		runtime := filepath.Join(core, ".se", ".runtime")
		running := kernBinary(Kern{}, core)
		if running == "" || !isFile(filepath.Join(runtime, "standing.json")) {
			continue
		}
		where := filepath.ToSlash(core)
		binary, err := PinnedBinary(ctx, w, se, core)
		if err != nil {
			out = append(out, "kern: the core of "+where+" keeps running "+filepath.Base(running)+", as its pinned binary is not in place: "+err.Error())
			failed = true
			continue
		}
		code, said, errs := within(ctx, w.Run, core, []string{running, "stop", "--root", core}, RestartWait)
		if code != 0 {
			out = append(out, "kern: the core of "+where+" did not stop, so its components may still run the code they loaded: "+last(said, errs, code))
			failed = true
			continue
		}
		if strings.Contains(said, "not running") {
			continue
		}
		code, said, errs = within(ctx, w.Run, core, []string{binary, "start", "--root", core, "--home", se}, RestartWait)
		if code != 0 {
			out = append(out, "kern: the core of "+where+" stopped and did not start again: "+last(said, errs, code)+
				"; see "+filepath.ToSlash(filepath.Join(runtime, "kern-start.err")))
			failed = true
			continue
		}
		os.WriteFile(filepath.Join(runtime, "kern.path"), []byte(binary+"\n"), 0o644)
		if start := filepath.Join(runtime, "kern-session-start.json"); isFile(start) && w.Feed != nil {
			fed, cancel := context.WithTimeout(ctx, RestartWait)
			w.Feed(fed, core, []string{binary, "hook", "SessionStart", "--root", core}, start)
			cancel()
		}
		out = append(out, "kern: restarted the core of "+where+" with "+filepath.Base(binary)+", so its components load the moved SE")
	}
	return out, failed
}

// ownGuide is the guide a component's sections come from: its clone's own where that holds a
// section of it, else SE's.
func ownGuide(ctx context.Context, w World, se, root, name string) string {
	own := filepath.Join(root, ".se", "modules", name, filepath.FromSlash(guideFile))
	if isFile(own) && len(guideSections(ctx, w, se, own, name, Version{}, Version{1_000_000, 0, 0})) > 0 {
		return own
	}
	return filepath.Join(se, filepath.FromSlash(guideFile))
}

// Update is `se update`, the update the start report names (docs/boot.md "The update"), each step
// decided from versions alone: the checkout current; SE to its newest release, across a major
// too (a project holds no se pin); the session's components placed at their locks, and each pin
// and lock a newer release waits for named, every tracked file left as it is; then the sections of
// the upgrade guides between the old and the new versions, of SE and of each component, for the
// agent to follow in order. With req.Pins, the issue that owns a pin, each of the project's own
// pins whose newest release lies beyond it moves to that release and every lock to the newest
// release its pin admits. The lines, and ok false where a step failed. The session's start calls
// it in-process, without req.Pins.
func Update(ctx context.Context, w World, req Request) ([]string, bool) {
	req = resolvedRequest(w, req)
	se, root := req.SE, req.Root
	out, paths, stopped := begin(ctx, root, req.Local, "update", []string{"SE update of " + project_(root)})
	if stopped {
		return out, false
	}
	failed := false
	s := seState(ctx, w, se, root, paths)
	oldSE := s.Item.Version
	newSE := oldSE
	switch {
	case s.Error != "":
		failed = true
		out = append(out, "SE: "+s.Error)
	case s.Newest != nil && (oldSE == nil || oldSE.less(*s.Newest)) && s.Stays == "":
		moved, broke := upgradeSE(ctx, w, se, root, SEState{Item: s.Item, Newest: s.Newest, Due: s.Newest})
		failed = failed || broke
		if broke {
			moved += landingNote(ctx, s, se, root)
		}
		out = append(out, moved)
		if !broke {
			newSE = s.Newest
			line, placed := PlaceSessionBinary(ctx, w, se, root)
			out = append(out, line)
			failed = failed || !placed
			if placed {
				restarted, broke := RestartCores(ctx, w, se, root)
				out = append(out, restarted...)
				failed = failed || broke
			}
		}
	default:
		line := "SE: " + vtext(oldSE) + ", current"
		if s.Newest != nil {
			line = "SE: " + vtext(oldSE) + ", newest " + s.Newest.String() + ": current"
			if s.Stays != "" && versionOr(oldSE).less(*s.Newest) {
				line = "SE: " + vtext(oldSE) + ", newest " + s.Newest.String() + ": " + s.Stays + s.Landing
			}
		}
		out = append(out, line)
	}
	guide := filepath.Join(se, filepath.FromSlash(guideFile))
	sections := between(ctx, w, se, guide, "SE", oldSE, newSE)
	if root != "" && isFile(filepath.Join(root, "se.toml")) {
		said, more, ok := updateComponents(ctx, w, req, paths)
		out = append(out, said...)
		if !ok && more == nil {
			return out, false
		}
		sections = append(sections, more...)
		failed = failed || !ok
	}
	if len(sections) == 0 {
		if failed {
			return append(out, "The update did not finish; run it again once the cause is fixed"), false
		}
		return append(out, "Upgrade guide: no section lies between the versions; the update is done"), true
	}
	out = append(out, "Upgrade guide: follow "+plural(json.Number(fmt.Sprint(len(sections))), "section")+
		" in this order, every step and then its check, and commit after each:")
	for _, section := range sections {
		out = append(out, "", "<!-- "+section.Title+", from "+filepath.ToSlash(section.Guide)+" -->", strings.TrimRight(section.Text, "\n"))
	}
	return out, !failed
}

// updateComponents places the session's components at their locks and names what the issue that
// owns a pin would move; with req.Pins it moves the project's own pins and every lock, and names
// each lock that moved and the guides' sections between. Ok false where a step failed, sections
// nil and ok false where the update stops.
func updateComponents(ctx context.Context, w World, req Request, paths map[string]string) ([]string, []Section, bool) {
	se, root := req.SE, req.Root
	var out []string
	stop := func(err error) ([]string, []Section, bool) {
		return append(out, "Components: not updated: "+err.Error()), nil, false
	}
	tree, err := readTree(ctx, w, se, root, req.Local)
	if err != nil {
		return stop(err)
	}
	before, err := template.Lock(root)
	if err != nil {
		return stop(err)
	}
	var own []Pin
	for _, p := range tree.Pins {
		if p.Name != "se" {
			own = append(own, p)
		}
	}
	if !req.Pins {
		if err := placeLocked(ctx, w, se, root, req.Local); err != nil {
			return stop(err)
		}
		out = append(out, heldPins(se, own, before)...)
		read, ok := readable(tree, root, paths)
		return append(out, read...), []Section{}, ok
	}
	moved, left, err := movePins(root, own)
	out = append(out, moved...)
	if err != nil {
		return stop(err)
	}
	if err := placeNewest(ctx, w, se, root, req.Local, tree.Pins); err != nil {
		return stop(err)
	}
	after, err := template.Lock(root)
	if err != nil {
		return stop(err)
	}
	names := make([]string, 0, len(after))
	for name := range after {
		names = append(names, name)
	}
	sort.Strings(names)
	sections := []Section{}
	for _, name := range names {
		was, version := before[name][0], after[name][0]
		if was == version {
			continue
		}
		shown := was
		if shown == "" {
			shown = "none"
		}
		out = append(out, name+": "+shown+" -> "+version+" (se.lock, a local cache)")
		sections = append(sections, between(ctx, w, se, ownGuide(ctx, w, se, root, name), name, parseVersion(was), parseVersion(version))...)
	}
	out = append(out, left...)
	read, ok := readable(tree, root, paths)
	return append(out, read...), sections, ok
}

// readable names each pin of the tree whose releases could not be read, a local path's aside; ok
// false where one is named.
func readable(tree Tree, root string, paths map[string]string) ([]string, bool) {
	var out []string
	localPaths := localPathsOf(tree.Pins, root, paths)
	for _, p := range tree.unread() {
		if localPaths[p.Name] {
			continue
		}
		reasons := strings.Join(p.Reasons, "; ")
		if reasons == "" {
			reasons = "no remote offers it"
		}
		out = append(out, p.Line+": its releases could not be read: "+reasons)
	}
	return out, len(out) == 0
}
