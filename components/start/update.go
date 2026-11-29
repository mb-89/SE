package start

import (
	"context"
	"encoding/json"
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

// goVersion is version as a go.mod's require spells it for a module path without /v<major>:
// v<version>, +incompatible above major 1 (se_modules.py `go_version`).
func goVersion(v Version) string {
	if v[0] > 1 {
		return "v" + v.String() + "+incompatible"
	}
	return "v" + v.String()
}

// goSpelling is the require of name at version in the form its current path has (se_modules.py
// `go_spelling`): name/v<major> v<version> where the path carries its major, else name and goVersion.
func goSpelling(path, name string, v Version) string {
	if path != name {
		if v[0] > 1 {
			return fmt.Sprintf("%s/v%d v%s", name, v[0], v.String())
		}
		return name + " v" + v.String()
	}
	return name + " " + goVersion(v)
}

// SetRequire sets the require of name in the go.mod its go pin names to version; the old version.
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
	pattern := regexp.MustCompile(`(?m)^(\s*(?:require\s+)?)(` + regexp.QuoteMeta(name) + `(?:/v[0-9]+)?)\s+v\S+`)
	at := pattern.FindSubmatchIndex(data)
	if at == nil {
		return "", fmt.Errorf("%s: no require %s to move", filepath.ToSlash(path), name)
	}
	moved := string(data[:at[3]]) + goSpelling(string(data[at[4]:at[5]]), name, version) + string(data[at[1]:])
	return old, os.WriteFile(path, []byte(moved), 0o644)
}

// movePins moves each of the project's own pins whose newest release lies beyond it to that
// release: a range to `^<newest>` in se.toml, a go pin's require in its go.mod. The lines of what
// moved, and of what only another repository moves (a component's own pin) or no pin moves (a
// commit pin).
func movePins(root string, pins []Pin) ([]string, []string, error) {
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
	var moved, left []string
	for _, key := range order {
		p := last[key]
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
			left = append(left, fmt.Sprintf("%s: pinned by commit; uv run python <se>/scripts/se_modules.py update %s --to v%s moves it", p.Line, p.Name, newest))
		}
	}
	return moved, left, nil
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
// too, the project's `[components.se]` pin moved with it; each of the project's own pins whose
// newest release lies beyond it moved to that release; every lock to the newest release its pin
// admits; then the sections of the upgrade guides between the old and the new versions, of SE and
// of each component, for the agent to follow in order. The lines, and ok false where a step
// failed. The session's start calls it in-process.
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
		if s.Pin != "" && !admits("se", s.Pin, *s.Newest) {
			if old, err := SetRange(root, "se", *s.Newest); err != nil {
				failed = true
				out = append(out, "se: pin not moved: "+err.Error())
			} else {
				out = append(out, fmt.Sprintf("se: pin %s -> ^%s (se.toml; commit it)", old, s.Newest))
			}
		}
		moved, broke := upgradeSE(ctx, w, se, root, SEState{Item: s.Item, Newest: s.Newest, Due: s.Newest, Pin: s.Pin})
		failed = failed || broke
		out = append(out, moved)
		if !broke {
			newSE = s.Newest
			restarted, broke := RestartCores(ctx, w, se, root)
			out = append(out, restarted...)
			failed = failed || broke
		}
	default:
		verdict := "current"
		if s.Stays != "" && s.Newest != nil && versionOr(oldSE).less(*s.Newest) {
			verdict = s.Stays
		}
		out = append(out, "SE: "+vtext(oldSE)+", "+verdict)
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

// updateComponents moves the project's own pins and every lock, and names each lock that moved
// and the guides' sections between; ok false where a step failed, sections nil and ok false where
// the update stops.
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
		out = append(out, name+": "+shown+" -> "+version+" (se.lock; commit it)")
		sections = append(sections, between(ctx, w, se, ownGuide(ctx, w, se, root, name), name, parseVersion(was), parseVersion(version))...)
	}
	out = append(out, left...)
	localPaths := localPathsOf(tree.Pins, root, paths)
	ok := true
	for _, p := range tree.unread() {
		if localPaths[p.Name] {
			continue
		}
		reasons := strings.Join(p.Reasons, "; ")
		if reasons == "" {
			reasons = "no remote offers it"
		}
		out = append(out, p.Line+": its releases could not be read: "+reasons)
		ok = false
	}
	return out, sections, ok
}
