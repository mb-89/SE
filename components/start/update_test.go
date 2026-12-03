package start_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"se/components/start"
	"se/components/template"
)

// The update, `se update` and /se:update (docs/boot.md "The update"): every newer release, across a
// major too, then the guide; on the git simulation, SE's finder and upgrade guide the programs'
// fake.

func readFile(t *testing.T, path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

var heading = regexp.MustCompile(`(?m)^## (\S+) (\d+(?:\.\d+)?)[ \t]*$`)

// guide answers `upgrade_guide.py show --json` from the guide's `## <name> <version>` headings.
func guide(argv []string) string {
	text, _ := os.ReadFile(after(argv, "--guide"))
	from, _ := start.ParseVersion(after(argv, "--from"))
	to, _ := start.ParseVersion(after(argv, "--to"))
	parse := func(v string) start.Version {
		parts := strings.Split(v+".0.0", ".")
		var out start.Version
		for i := range out {
			out[i], _ = strconv.Atoi(parts[i])
		}
		return out
	}
	less := func(a, b start.Version) bool {
		for i := range a {
			if a[i] != b[i] {
				return a[i] < b[i]
			}
		}
		return false
	}
	found := []map[string]string{}
	at := heading.FindAllSubmatchIndex(text, -1)
	for i, m := range at {
		end := len(text)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		name, v := string(text[m[2]:m[3]]), parse(string(text[m[4]:m[5]]))
		if strings.EqualFold(name, after(argv, "--name")) && less(from, v) && !less(to, v) {
			found = append(found, map[string]string{"title": name + " " + string(text[m[4]:m[5]]), "text": strings.TrimRight(string(text[m[0]:end]), "\n") + "\n"})
		}
	}
	return jsonOf(found)
}

// liveTree is the project's tree as SE's finder reads it from the project's se.toml and the
// remotes' tags: each range's newest release, the newest it admits, and whether the newest lies
// beyond it; a local path none; then nested, a component's own pins.
func (r *repos) liveTree(nested ...map[string]any) string {
	modules, _ := template.Components(r.project)
	var pins []any
	for _, m := range modules {
		if m.Name == "mine" {
			pins = append(pins, map[string]any{"path": []any{"project"}, "name": "mine", "version": m.Version, "base": "0.1.0",
				"newest": nil, "admitted": nil, "reasons": []any{"origin: no repository mine"}, "beyond": false, "breaking": false,
				"pin": m.Version, "line": "project pins mine " + m.Version + ", newest none found", "arrow": "project -> mine"})
			continue
		}
		low, high, _ := template.VersionBounds(m.Name, m.Version)
		var tags []start.Version
		for tag := range r.git.urls["https://git.example.org/team/"+m.Name+".git"].tags {
			v, _ := start.ParseVersion(strings.TrimPrefix(tag, "v"))
			tags = append(tags, v)
		}
		sort.Slice(tags, func(i, j int) bool { return tags[i].String() < tags[j].String() })
		newest, admitted := tags[len(tags)-1], ""
		for _, v := range tags {
			if !(v[0] < low[0] || (v[0] == low[0] && v[1] < low[1])) && v[0] < high[0] {
				admitted = v.String()
			}
		}
		beyond := newest[0] >= high[0]
		pins = append(pins, map[string]any{"path": []any{"project"}, "name": m.Name, "version": m.Version, "base": strconv.Itoa(low[0]) + "." + strconv.Itoa(low[1]) + "." + strconv.Itoa(low[2]),
			"newest": newest.String(), "admitted": admitted, "reasons": []any{}, "beyond": beyond, "breaking": beyond && newest[0] > low[0],
			"pin": m.Version, "line": "project pins " + m.Name + " " + m.Version + ", newest " + newest.String(), "arrow": "project -> " + m.Name})
	}
	for _, n := range nested {
		pins = append(pins, n)
	}
	return jsonOf(map[string]any{"pins": pins, "notes": []any{}})
}

// updating is booted with the finder's tree read live, and SE's remote at 3.0.0 holding a guide.
func updating(t *testing.T, nested ...map[string]any) *repos {
	r := booted(t)
	r.git.mark(r.project)
	released := pins("3.0.0", "2.0.0")
	released["docs/upgrading.md"] = "# Upgrading\n\n## SE 2\n\nStep two.\n\n## SE 3\n\nStep three.\n\n## lib 2\n\nLib step.\n"
	r.git.release(r.upstream, "3.0.0", released)
	write(t, filepath.Join(r.base, "home", ".se", "bin", "se-2.0.0"+exe), "the se binary 2.0.0\n") // the binary 3.0.0 pins, placed
	r.programs.finder = func(dir string, argv []string) (string, string, int) {
		switch {
		case holds(argv, "breaking"):
			return r.liveTree(nested...), "", 0
		case holds(argv, "sync") && holds(argv, "--quiet") && !holds(argv, "--unlock"):
			r.atLock++ // places what the local cache se.lock records, changing no tracked file
			return "", "", 0
		case holds(argv, "sync"):
			modules, _ := template.Components(r.project)
			locked, _ := template.Lock(r.project)
			for _, m := range modules {
				remote := r.git.urls["https://git.example.org/team/"+m.Name+".git"]
				if remote == nil || !holds(argv, m.Name) {
					continue
				}
				_, high, _ := template.VersionBounds(m.Name, m.Version)
				best := ""
				for tag := range remote.tags {
					if v, _ := start.ParseVersion(strings.TrimPrefix(tag, "v")); v[0] < high[0] && strings.TrimPrefix(tag, "v") > best {
						best = strings.TrimPrefix(tag, "v")
					}
				}
				locked[m.Name] = [2]string{best, remote.tags["v"+best]}
			}
			writeLock(r.t, r.project, locked)
			return "", "", 0
		case strings.Contains(strings.Join(argv, " "), "upgrade_guide.py"):
			return guide(argv), "", 0
		}
		return "", "unexpected", 1
	}
	return r
}

// pins is an SE tree at version whose se binary is pinned at binary, as SE's own: se.toml [binary]
// naming components/release.toml.
func pins(version, binary string) map[string]string {
	return map[string]string{
		"se.toml":                 "[project]\nversion = \"" + version + "\"\n\n[binary]\nrelease = \"components/release.toml\"\n",
		"components/release.toml": "version = \"" + binary + "\"\nbinary = \"se\"\ndownload = \"releases/download/se-v{version}\"\npackage = \"./cmd/se\"\n",
	}
}

// exe is the extension of a binary on this platform: .exe on Windows, as a start places it.
var exe = map[bool]string{true: ".exe"}[runtime.GOOS == "windows"]

// placed puts the se binary at version into the test home's ~/.se/bin, as a start places it.
func placed(t *testing.T, version string) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, ".se", "bin", "se-"+version+exe)
	write(t, path, "")
	return path
}

func (r *repos) update() ([]string, bool) {
	return start.Update(ctx, r.world(), r.request())
}

// updatePins is the update of the issue that owns a pin, `se update --pins`.
func (r *repos) updatePins() ([]string, bool) {
	req := r.request()
	req.Pins = true
	return start.Update(ctx, r.world(), req)
}

// worktree is every file of the checkout at root but git's and SE's local folders (.git, .se),
// the files `git status` compares, by slash path.
func worktree(t *testing.T, root string) map[string]string {
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == ".se") {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(root, path)
			files[filepath.ToSlash(rel)] = readFile(t, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestTheUpdateOfAWorkersSessionMovesSEAndLeavesEveryTrackedFileAsItIs(t *testing.T) {
	// The workers of two issues ran /se:update in their checkouts and so moved kern in their
	// branches, a move another issue owned: an update without --pins changes the session, never the
	// branch, and names what the owning issue moves.
	r := updating(t)
	project := r.git.repos[r.project]
	project.branch, project.heads["work-branch"] = "work-branch", project.head
	r.git.commit(project, worktree(t, r.project))
	head, committed := project.head, r.git.commits[project.head].files
	lines, ok := r.update()
	if !ok {
		t.Fatal(lines)
	}
	equal(t, worktree(t, r.project), committed) // git status: clean
	equal(t, project.head, head)                // and nothing committed in its place
	// The line names the version it moved from, and its commit.
	equal(t, lines[2], "SE: 1.0.0 ("+r.upstream.tags["v1.0.0"][:7]+") -> 3.0.0")
	if version(t, r.se) != "3.0.0" || r.atLock != 1 {
		t.Fatal(lines, r.atLock)
	}
	lineWith(t, lines, "Pins: this update moves SE and the components placed for the session and leaves every tracked "+
		"file as it is; the issue that owns a pin moves it, run: se update --se "+filepath.ToSlash(r.se)+" --pins")
	lineWith(t, lines, "project pins lib ^1, newest 2.0.0: the pin stays")
	lineWith(t, lines, "lib: se.lock 1.0.0, the pin admits 1.1.0; the lock stays")
	for _, line := range lines {
		if strings.Contains(line, "commit it") || strings.Contains(line, "## lib 2") {
			t.Fatal(lines)
		}
	}
}

func TestTheUpdateOfTheIssueThatOwnsAPinTakesSEAcrossItsMajorMovesEveryOwnPinAndLockAndHandsOverTheGuide(t *testing.T) {
	r := updating(t)
	lines, ok := r.updatePins()
	if !ok {
		t.Fatal(lines)
	}
	equal(t, lines[:2], []string{"SE update of " + filepath.ToSlash(r.project), "Checkout: main at " + r.git.repos[r.project].head[:7] + ", current with origin/main"})
	if lines[2] != "SE: 1.0.0 ("+r.upstream.tags["v1.0.0"][:7]+") -> 3.0.0" || version(t, r.se) != "3.0.0" {
		t.Fatal(lines)
	}
	lineWith(t, lines, "lib: pin ^1 -> ^2.0.0 (se.toml; commit it)")
	if !strings.Contains(readFile(t, filepath.Join(r.project, "se.toml")), "version = \"^2.0.0\"") {
		t.Fatal("the pin moved in se.toml")
	}
	equal(t, r.lock()["lib"], [2]string{"2.0.0", r.lib.tags["v2.0.0"]})
	lineWith(t, lines, "lib: 1.0.0 -> 2.0.0 (se.lock, a local cache)")
	text := strings.Join(lines, "\n")
	at := func(s string) int {
		i := strings.Index(text, s)
		if i < 0 {
			t.Fatalf("no %q in %s", s, text)
		}
		return i
	}
	if !(at("Upgrade guide: follow 3 sections in this order, every step and then its check, and commit after each:") < at("## SE 2") &&
		at("## SE 2") < at("## SE 3") && at("## SE 3") < at("## lib 2") && at("## lib 2") < at("Lib step.")) {
		t.Fatal(text)
	}
	lineWith(t, lines, "<!-- SE 2, from "+filepath.ToSlash(filepath.Join(r.se, "docs", "upgrading.md"))+" -->")
	again, ok := r.updatePins()
	if !ok {
		t.Fatal(again)
	}
	equal(t, again[2:], []string{"SE: 3.0.0, newest 3.0.0: current", "Upgrade guide: no section lies between the versions; the update is done"})
}

func TestTheUpdateMovesNoPinAComponentHoldsAndNamesTheRepositoryThatDoes(t *testing.T) {
	r := updating(t, map[string]any{"path": []any{"project", "lib"}, "name": "tool", "version": "^1", "base": "1.0.0", "newest": "2.0.0",
		"admitted": "1.0.0", "reasons": []any{}, "beyond": true, "breaking": true, "pin": "^1",
		"line": "lib pins tool ^1, newest 2.0.0 (project -> lib -> tool)", "arrow": "project -> lib -> tool"})
	lines, _ := r.update()
	lineWith(t, lines, "lib pins tool ^1, newest 2.0.0 (project -> lib -> tool): lib moves it in its own repository (a ticket there)")
	equal(t, readFile(t, filepath.Join(r.project, "se.toml")) != "", true)
	if strings.Contains(readFile(t, filepath.Join(r.project, "se.toml")), "[components.tool]\nversion = \"^2") {
		t.Fatal("a component's own pin is its repository's to move")
	}
}

// cores is the fake of kern's own commands in the restart: each answered as answers holds it by
// its verb; it records each command with its folder and what it was fed.
type cores struct {
	answers map[string][3]any // verb -> exit code, stdout, stderr
	ran     [][3]any          // argv after the binary, folder, stdin
	bins    []string          // the binary of each run, in order
}

func (c *cores) run(_ context.Context, dir string, argv []string) (string, string, int, error) {
	c.ran = append(c.ran, [3]any{strings.Join(argv[1:], " "), dir, ""})
	c.bins = append(c.bins, argv[0])
	a := c.answers[argv[1]]
	return a[1].(string), a[2].(string), a[0].(int), nil
}

func (c *cores) feed(ctx context.Context, dir string, argv []string, stdin string) (string, string, int, error) {
	c.ran = append(c.ran, [3]any{strings.Join(argv[1:], " "), dir, stdin})
	return "", "", 0, nil
}

func TestTheUpdateRestartsTheCoreOnceItMovesSEAndNotWhenSEStays(t *testing.T) {
	// The core is stopped with the binary it runs and started with the one the moved SE pins, never
	// the older binary an earlier start named (the core of SE 23.0.2's rollout died on it), even
	// where an older se comes first on PATH.
	r := updating(t)
	pinned := placed(t, "2.0.0")
	old := filepath.Join(r.base, "bin", "se-1.0.0")
	write(t, filepath.Join(r.base, "path", "se"), "")
	t.Setenv("PATH", filepath.Join(r.base, "path")+string(os.PathListSeparator)+os.Getenv("PATH"))
	runtime := filepath.Join(r.project, ".se", ".runtime")
	write(t, filepath.Join(runtime, "kern.path"), old+"\n")
	write(t, filepath.Join(runtime, "standing.json"), "{}")
	c := &cores{answers: map[string][3]any{"stop": {0, "se: stopped pid 5\n", ""}, "start": {0, "se: started\n", ""}}}
	moved := r.programs.run
	w := r.world()
	w.Run = func(ctx context.Context, dir string, argv []string) (string, string, int, error) {
		if argv[0] == old || argv[0] == pinned {
			return c.run(ctx, dir, argv)
		}
		return moved(ctx, dir, argv)
	}
	w.Feed = c.feed
	lines, ok := start.Update(ctx, w, r.request())
	if !ok {
		t.Fatal(lines)
	}
	lineWith(t, lines, "kern: restarted the core of "+filepath.ToSlash(r.project)+" with se-2.0.0"+exe+", so its components load the moved SE")
	equal(t, c.bins, []string{old, pinned})
	equal(t, readFile(t, filepath.Join(runtime, "kern.path")), pinned+"\n")
	again, _ := start.Update(ctx, w, r.request())
	equal(t, len(c.ran), 2) // SE stayed: nothing restarted
	equal(t, again[2], "SE: 3.0.0, newest 3.0.0: current")
}

func TestTheRestartStopsAndStartsEachStandingCoreAndHandsItTheSessionsStart(t *testing.T) {
	// Each core that stands for the session's checkout or SE's root is stopped and started again
	// with the binary bootstrap.sh named, then handed the session's start; a root where none
	// stands is left alone, and a core that does not stop or start again fails the update, naming
	// why.
	base := t.TempDir()
	se, project := filepath.Join(base, "se"), filepath.Join(base, "project")
	write(t, filepath.Join(project, ".git", "HEAD"), "")
	os.MkdirAll(se, 0o755)
	for name, text := range pins("2.0.0", "1.0.0") {
		write(t, filepath.Join(se, filepath.FromSlash(name)), text)
	}
	binary := placed(t, "1.0.0")
	runtime := filepath.Join(project, ".se", ".runtime")
	write(t, filepath.Join(runtime, "kern.path"), binary+"\n")
	write(t, filepath.Join(runtime, "standing.json"), "{}")
	write(t, filepath.Join(runtime, "kern-session-start.json"), `{"session_id": "s"}`)
	c := &cores{answers: map[string][3]any{"stop": {0, "se: stopped pid 5 in " + project + "\n", ""}, "start": {0, "se: started in " + project + "\n", ""}}}
	w := start.World{Run: c.run, Feed: c.feed}
	lines, failed := start.RestartCores(ctx, w, se, project)
	if failed {
		t.Fatal(lines)
	}
	equal(t, lines, []string{"kern: restarted the core of " + filepath.ToSlash(project) + " with se-1.0.0" + exe + ", so its components load the moved SE"})
	equal(t, c.ran, [][3]any{{"stop --root " + project, project, ""}, {"start --root " + project + " --home " + se, project, ""},
		{"hook SessionStart --root " + project, project, filepath.Join(runtime, "kern-session-start.json")}})

	c.ran = nil
	c.answers["stop"] = [3]any{0, "se: not running in " + project + "\n", ""}
	lines, failed = start.RestartCores(ctx, w, se, project)
	equal(t, [2]any{len(lines), failed}, [2]any{0, false}) // none ran: none started
	equal(t, len(c.ran), 1)

	c.answers["stop"] = [3]any{2, "", "the core did not exit\n"}
	lines, failed = start.RestartCores(ctx, w, se, project)
	equal(t, [2]any{lines, failed}, [2]any{[]string{"kern: the core of " + filepath.ToSlash(project) + " did not stop, so its components may still run the code they loaded: the core did not exit"}, true})
	c.answers["stop"], c.answers["start"] = [3]any{0, "se: stopped pid 5\n", ""}, [3]any{2, "", "no bus\n"}
	lines, failed = start.RestartCores(ctx, w, se, project)
	if !failed || !strings.HasPrefix(lines[0], "kern: the core of "+filepath.ToSlash(project)+" stopped and did not start again: no bus; see ") {
		t.Fatal(lines)
	}
}

func TestSetRangeMovesOnlyItsComponentsVersionLine(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "se.toml"), "[components.lib]\nversion = \"^1\" # the lib\n\n[components.tool]\nversion = \"^1\"\n")
	old, err := start.SetRange(root, "lib", start.Version{2, 0, 0})
	equal(t, [2]any{old, err}, [2]any{"^1", error(nil)})
	equal(t, readFile(t, filepath.Join(root, "se.toml")), "[components.lib]\nversion = \"^2.0.0\" # the lib\n\n[components.tool]\nversion = \"^1\"\n")
	_, err = start.SetRange(root, "none", start.Version{2, 0, 0})
	equal(t, err.Error(), filepath.ToSlash(filepath.Join(root, "se.toml"))+": [components.none] has no version line to move")
}

func TestSetRequireMovesTheGoPinsRequireIncompatibleAboveMajorOne(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "se.toml"), "[components.kern]\ngo = \"components/go.mod\"\n")
	write(t, filepath.Join(root, "components", "go.mod"), "module se/components\n\nrequire (\n\tgolang.org/x/sys v0.41.0\n\tkern v3.0.0+incompatible\n)\n")
	old, err := start.SetRequire(root, "kern", "components/go.mod", start.Version{3, 3, 0})
	equal(t, [2]any{old, err}, [2]any{"3.0.0", error(nil)})
	equal(t, readFile(t, filepath.Join(root, "components", "go.mod")), "module se/components\n\nrequire (\n\tgolang.org/x/sys v0.41.0\n\tkern v3.3.0+incompatible\n)\n")
}

func TestSetRequireMovesARequireWhosePathCarriesItsMajorToTheNewMajorPlain(t *testing.T) {
	// kern from 4 on is kern/v<major> (se_modules.py `go_version`): no +incompatible, and a new
	// major moves the path, whose imports kern's upgrade guide rewrites.
	root := t.TempDir()
	write(t, filepath.Join(root, "se.toml"), "[components.kern]\ngo = \"components/go.mod\"\n")
	write(t, filepath.Join(root, "components", "go.mod"), "module se/components\n\nrequire (\n\tkern/v4 v4.0.0\n)\n")
	old, err := start.SetRequire(root, "kern", "components/go.mod", start.Version{4, 3, 0})
	equal(t, [2]any{old, err}, [2]any{"4.0.0", error(nil)})
	equal(t, readFile(t, filepath.Join(root, "components", "go.mod")), "module se/components\n\nrequire (\n\tkern/v4 v4.3.0\n)\n")
	_, err = start.SetRequire(root, "kern", "components/go.mod", start.Version{5, 0, 0})
	equal(t, err, error(nil))
	equal(t, readFile(t, filepath.Join(root, "components", "go.mod")), "module se/components\n\nrequire (\n\tkern/v5 v5.0.0\n)\n")
}

func TestACoreWhosePinnedBinaryCannotBePlacedKeepsRunningAndTheUpdateSaysWhy(t *testing.T) {
	base := t.TempDir()
	se, project := filepath.Join(base, "se"), filepath.Join(base, "project")
	write(t, filepath.Join(project, ".git", "HEAD"), "")
	for name, text := range pins("2.0.0", "1.1.0") {
		write(t, filepath.Join(se, filepath.FromSlash(name)), text)
	}
	old := placed(t, "1.0.0")
	write(t, filepath.Join(project, ".se", ".runtime", "kern.path"), old+"\n")
	write(t, filepath.Join(project, ".se", ".runtime", "standing.json"), "{}")
	c := &cores{answers: map[string][3]any{}}
	lines, failed := start.RestartCores(ctx, start.World{Run: c.run, Feed: c.feed}, se, project)
	if !failed || len(c.ran) != 0 || !strings.HasPrefix(lines[0], "kern: the core of "+filepath.ToSlash(project)+
		" keeps running se-1.0.0"+exe+", as its pinned binary is not in place: the pinned se 1.1.0 is not in place at ") {
		t.Fatal(lines, c.ran)
	}
}

// placing answers `bootstrap.sh --release-binary` of the moved SE as its start does: the pinned
// binary put in place, linked nowhere; its calls in order, with the cores' own.
func placing(t *testing.T, r *repos, c *cores, binaries ...string) (start.World, *[]string) {
	os.Remove(filepath.Join(r.base, "home", ".se", "bin", "se-2.0.0"+exe)) // the release's binary, not placed yet
	write(t, filepath.Join(r.se, "scripts", "bootstrap.sh"), "# SE's start up to an interpreter\n")
	order := &[]string{}
	moved := r.programs.run
	w := r.world()
	w.Run = func(ctx context.Context, dir string, argv []string) (string, string, int, error) {
		if argv[0] == "bash" && holds(argv, "--release-binary") {
			*order = append(*order, "place")
			pinned := filepath.Join(r.base, "home", ".se", "bin", "se-2.0.0"+exe)
			write(t, pinned, "the se binary 2.0.0\n")
			os.Chmod(pinned, 0o755)
			return pinned + "\n", "", 0, nil
		}
		for _, binary := range binaries {
			if argv[0] == binary {
				*order = append(*order, argv[1])
				return c.run(ctx, dir, argv)
			}
		}
		return moved(ctx, dir, argv)
	}
	w.Feed = c.feed
	return w, order
}

// linked is what `~/.se/bin/se` runs: the file its link names, else the binary beside it whose
// bytes its copy holds (a copy where the file system makes no link, as on Windows without the
// right to make one).
func linked(t *testing.T, r *repos) string {
	stable := filepath.Join(r.base, "home", ".se", "bin", "se"+exe)
	if target, err := os.Readlink(stable); err == nil {
		return target
	}
	copied := readFile(t, stable)
	entries, _ := os.ReadDir(filepath.Dir(stable))
	for _, e := range entries {
		if !e.IsDir() && e.Name() != filepath.Base(stable) && readFile(t, filepath.Join(filepath.Dir(stable), e.Name())) == copied {
			return e.Name()
		}
	}
	return copied
}

func TestTheUpdatePlacesTheMovedReleasesPinnedBinaryBeforeItRestartsTheCoreOnIt(t *testing.T) {
	// obs-html's update to SE 24.0.0 left the session's `se` on the old se-2.17.0, and `se boot`
	// failed until `bootstrap.sh --binary` placed the pinned se-4.2.2 (SE#2229): the update
	// places the moved release's pinned binary first, points ~/.se/bin/se at it, then restarts the
	// core on it.
	r := updating(t)
	pinned := filepath.Join(r.base, "home", ".se", "bin", "se-2.0.0"+exe)
	old := filepath.Join(r.base, "home", ".se", "bin", "se-1.0.0")
	write(t, old, "the se binary 1.0.0\n")
	runtime := filepath.Join(r.project, ".se", ".runtime")
	write(t, filepath.Join(runtime, "kern.path"), old+"\n")
	write(t, filepath.Join(runtime, "standing.json"), "{}")
	c := &cores{answers: map[string][3]any{"stop": {0, "se: stopped pid 5\n", ""}, "start": {0, "se: started\n", ""}}}
	w, order := placing(t, r, c, old, pinned)
	lines, ok := start.Update(ctx, w, r.request())
	if !ok {
		t.Fatal(lines)
	}
	equal(t, *order, []string{"place", "stop", "start"})
	equal(t, c.bins, []string{old, pinned})
	equal(t, linked(t, r), "se-2.0.0"+exe)
	lineWith(t, lines, "se: ~/.se/bin/se"+exe+" runs se-2.0.0"+exe+", the binary the moved SE pins")
	lineWith(t, lines, "kern: restarted the core of "+filepath.ToSlash(r.project)+" with se-2.0.0"+exe+", so its components load the moved SE")
}

func TestTheUpdateWithNoCoreStandingStillPlacesAndLinksTheMovedReleasesBinary(t *testing.T) {
	r := updating(t)
	c := &cores{answers: map[string][3]any{}}
	w, order := placing(t, r, c)
	lines, ok := start.Update(ctx, w, r.request())
	if !ok {
		t.Fatal(lines)
	}
	equal(t, *order, []string{"place"})
	equal(t, linked(t, r), "se-2.0.0"+exe)
}
