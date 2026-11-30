package start_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/components/start"
	"se/components/template"
)

// The boot, `se boot` (docs/boot.md "The boot"): the checkout current, every dependency listed,
// upgraded on --upgrade; on the git simulation, SE's finder the programs' fake.

const projectRemote = "https://git.example.org/team/project.git"

// checkout is an origin with one commit on main and a clone of it.
func checkout(t *testing.T) (*sim, *simRepo, *simRepo) {
	s := newSim(t)
	origin := s.repo(projectRemote)
	s.commit(origin, map[string]string{"a.txt": "one\n"})
	clone := s.clone(projectRemote, filepath.Join(t.TempDir(), "clone"))
	return s, origin, clone
}

func bring(t *testing.T, clone *simRepo) (string, bool) {
	return start.CurrentCheckout(ctx, clone.dir, "main", time.Minute)
}

func TestTheBootFastForwardsTheIntegrationBranchAndSaysWhenItIsCurrent(t *testing.T) {
	s, origin, clone := checkout(t)
	before := clone.head
	line, stopped := bring(t, clone)
	equal(t, [2]any{line, stopped}, [2]any{"Checkout: main at " + before[:7] + ", current with origin/main", false})
	tip := s.commit(origin, map[string]string{"b.txt": "two\n"})
	line, stopped = bring(t, clone)
	equal(t, [2]any{line, stopped}, [2]any{"Checkout: main " + before[:7] + " -> " + tip[:7] + " (fast-forward to origin/main)", false})
	equal(t, clone.head, tip)
}

func TestTheBootMergesTheIntegrationBranchIntoAWorkBranch(t *testing.T) {
	s, origin, clone := checkout(t)
	clone.branch = "work"
	mine := s.commit(clone, map[string]string{"mine.txt": "mine\n"})
	tip := s.commit(origin, map[string]string{"b.txt": "two\n"})
	line, stopped := bring(t, clone)
	if stopped || !strings.HasPrefix(line, "Checkout: work "+mine[:7]+" -> ") || !strings.HasSuffix(line, "(merged origin/main)") {
		t.Fatal(line)
	}
	if !s.ancestor(tip, clone.head) || s.commits[clone.head].files["mine.txt"] != "mine\n" {
		t.Fatal("the merge holds both")
	}
}

func TestTheBootStopsWhereAMergeNeedsACleanTreeOrConflictsAndDiscardsNothing(t *testing.T) {
	s, origin, clone := checkout(t)
	clone.branch = "work"
	s.commit(clone, map[string]string{"a.txt": "mine\n"})
	s.commit(origin, map[string]string{"a.txt": "theirs\n"})
	clone.dirty = true // a staged change: a merge would need a clean tree
	line, stopped := bring(t, clone)
	equal(t, [2]any{line, stopped}, [2]any{"Checkout: work needs a merge of origin/main and has local changes, the boot stops; commit them, then boot again", true})
	clone.dirty = false
	head := clone.head
	line, stopped = bring(t, clone)
	if !stopped || !strings.HasPrefix(line, "Checkout: merging origin/main into work does not merge cleanly, the boot stops; the merge was aborted, nothing was discarded: ") {
		t.Fatal(line)
	}
	equal(t, clone.head, head)
	if !has(s.calls, "merge --abort") {
		t.Fatal(s.calls)
	}
}

func TestTheBootMovesADetachedHeadItsIntegrationBranchLeadsOnFrom(t *testing.T) {
	s, origin, clone := checkout(t)
	before := clone.head
	clone.branch = ""
	tip := s.commit(origin, map[string]string{"b.txt": "two\n"})
	line, stopped := bring(t, clone)
	equal(t, [2]any{line, stopped}, [2]any{"Checkout: detached " + before[:7] + " -> " + tip[:7] + " (origin/main)", false})
	s.commit(clone, map[string]string{"c.txt": "own\n"}) // its own commit: nothing to lead on from
	line, stopped = bring(t, clone)
	if stopped || !strings.HasSuffix(line, "which origin/main does not lead on from; left as it is") {
		t.Fatal(line)
	}
}

func TestTheBootStopsWhereOriginCannotBeFetched(t *testing.T) {
	s, _, clone := checkout(t)
	s.fail["fetch --quiet origin"] = "fatal: unable to access 'https://git.example.org/team/project.git/': Could not resolve host"
	line, stopped := bring(t, clone)
	if !stopped || !strings.HasPrefix(line, "Checkout: fetching origin failed, the boot stops: fatal: unable to access") {
		t.Fatal(line)
	}
}

func TestACheckoutWithoutGitOrOriginHasNothingToBringCurrent(t *testing.T) {
	s, _, clone := checkout(t)
	delete(clone.remotes, "origin")
	line, stopped := bring(t, clone)
	equal(t, [2]any{line, stopped}, [2]any{"Checkout: " + filepath.ToSlash(clone.dir) + " has no origin; nothing to fetch", false})
	delete(s.repos, clone.dir)
	line, _ = bring(t, clone)
	equal(t, line, "Checkout: "+filepath.ToSlash(clone.dir)+" is no git checkout; nothing to bring current")
}

// booted is the repos project as a checkout of its own origin, current with it, and SE's finder
// answering its tree: lib and tool pinned ^1 with their newest releases, mine a local path.
func booted(t *testing.T) *repos {
	r := newRepos(t)
	origin := r.git.repo(projectRemote)
	r.git.commit(origin, map[string]string{"README.md": "project\n"})
	project := r.git.repo(r.project)
	project.remotes["origin"] = projectRemote
	r.git.fetchAll(project, origin)
	project.head, project.heads["main"] = origin.head, origin.head
	r.programs.finder = r.finder
	return r
}

// tree is SE's finder's listing of the project's tree, `se_modules.py breaking --json`.
func (r *repos) tree() string {
	pin := func(name, base, newest, admitted string, beyond, breaking bool) map[string]any {
		var n, a any = newest, admitted
		if newest == "" {
			n = nil
		}
		if admitted == "" {
			a = nil
		}
		line := "project pins " + name + " ^1, newest " + newest
		reasons := []any{}
		if name == "mine" {
			line, reasons = "project pins mine ^0.1, newest none found", []any{"origin: no repository mine"}
		}
		version := "^1"
		if name == "mine" {
			version = "^0.1"
		}
		return map[string]any{"path": []any{"project"}, "name": name, "version": version, "go": nil, "ref": "",
			"base": base, "newest": n, "admitted": a, "reasons": reasons, "beyond": beyond, "breaking": breaking,
			"pin": version, "line": line, "arrow": "project -> " + name}
	}
	return jsonOf(map[string]any{"pins": []any{pin("lib", "1.0.0", "2.0.0", "1.1.0", true, true),
		pin("tool", "1.0.0", "1.0.0", "1.0.0", false, false), pin("mine", "0.1.0", "", "", false, false)}, "notes": []any{}})
}

// finder answers SE's finder: the tree, and a sync that locks each unlocked range at the newest
// release its pin admits; upgrade_guide.py's sections from the guide's headings.
func (r *repos) finder(dir string, argv []string) (string, string, int) {
	switch {
	case holds(argv, "breaking"):
		return r.tree(), "", 0
	case holds(argv, "sync"):
		var tree struct{ Pins []start.Pin }
		json.Unmarshal([]byte(r.tree()), &tree)
		locked, _ := template.Lock(r.project)
		for _, p := range tree.Pins {
			if p.Admitted != "" && holds(argv, p.Name) {
				remote := r.git.urls["https://git.example.org/team/"+p.Name+".git"]
				locked[p.Name] = [2]string{p.Admitted, remote.tags["v"+p.Admitted]}
			}
		}
		writeLock(r.t, r.project, locked)
		return "", "", 0
	case strings.Contains(strings.Join(argv, " "), "upgrade_guide.py"):
		return guide(argv), "", 0
	}
	return "", "unexpected " + strings.Join(argv, " "), 1
}

func (r *repos) boot(upgrade bool) ([]string, bool) {
	req := r.request()
	req.Upgrade = upgrade
	return start.Boot(ctx, r.world(), req)
}

func TestTheBootListsSEAndEveryPinWithPinnedLockedAndNewestVersion(t *testing.T) {
	r := booted(t)
	lines, ok := r.boot(false)
	if !ok {
		t.Fatal(lines)
	}
	root, se := filepath.ToSlash(r.project), filepath.ToSlash(r.se)
	equal(t, lines[:3], []string{"SE boot of " + root + ", checking", "Checkout: main at " + r.git.repos[r.project].head[:7] + ", current with origin/main",
		"SE: installed 1.0.0, newest 2.0.0: the upgrade takes 2.0.0"})
	lineWith(t, lines, `  project pins lib ^1, locked 1.0.0, newest 2.0.0: the upgrade takes 1.1.0; breaking release 2.0.0 beyond the pin, not taken; to take it: set version = "^2.0" in [components.lib] of `+
		// windows-parity: the line names the path with slashes, as the boot writes it (filepath.ToSlash)
		root+"/se.toml, then run: se boot --se "+se+" --upgrade")
	lineWith(t, lines, "  project pins tool ^1, locked 1.0.0, newest 1.0.0: current")
	lineWith(t, lines, "  project pins mine ^0.1, locked none, newest none found: a local path, the boot never touches it")
	equal(t, lines[len(lines)-2:], []string{"Upgrade: 2 items to take within the pins; run: se boot --se " + se + " --upgrade",
		"Left: 1 release beyond a pin, 1 of them breaking"})
	equal(t, r.lock()["lib"][0], "1.0.0") // the check moves nothing
	equal(t, version(t, r.se), "1.0.0")
}

func TestTheBootNamesARemoteWhoseReleaseOriginLacksAndTheUpdateItNeeds(t *testing.T) {
	// SE's origin is a mirror that lags another remote: the boot says so at once, with the one
	// command after the sync, rather than calling SE current.
	r := booted(t)
	public := r.git.repo("https://git.example.org/team/se-public.git")
	r.git.release(public, "3.0.0", nil)
	r.git.repos[r.se].remotes["public"] = "https://git.example.org/team/se-public.git"
	lines, _ := r.boot(false)
	equal(t, lines[2], "SE: installed 1.0.0, newest 2.0.0: the upgrade takes 2.0.0; but remote public holds 3.0.0: origin is a mirror behind it, so sync origin from public first, then run `se update --se "+filepath.ToSlash(r.se)+"`")
}

func TestTheUpgradeMovesSEAndEachLockWithinItsPinAndTakesNoBreakingRelease(t *testing.T) {
	r := booted(t)
	lines, ok := r.boot(true)
	if !ok {
		t.Fatal(lines)
	}
	equal(t, lines[2], "SE: installed 1.0.0, newest 2.0.0: SE: 1.0.0 ("+r.upstream.tags["v1.0.0"][:7]+") -> 2.0.0")
	equal(t, version(t, r.se), "2.0.0")
	lineWith(t, lines, "  project pins lib ^1, locked 1.1.0, newest 2.0.0: moved 1.0.0 -> 1.1.0 (se.lock, a local cache); breaking release 2.0.0 beyond the pin, not taken")
	lock := r.lock()
	equal(t, lock["lib"], [2]string{"1.1.0", r.lib.tags["v1.1.0"]})
	equal(t, lock["tool"][0], "1.0.0")
	equal(t, lines[len(lines)-2:], []string{"Moved: 2 items", "Left: 1 release beyond a pin, 1 of them breaking"})
	again, ok := r.boot(true)
	if !ok || again[2] != "SE: installed 2.0.0, newest 2.0.0: current" || !holds(again, "Moved: 0 items") {
		t.Fatal(again)
	}
	equal(t, r.lock(), lock)
}

func TestAProjectPinOfSEHoldsSENotBack(t *testing.T) {
	// A project holds no se pin (docs/method.md "The pin"): the boot takes SE's newest release
	// where the project's se.toml still holds one; the start's components step names its removal
	// (TestAProjectPinOfSEIsNamedWithItsRemovalAndTheReportStillAppears).
	r := booted(t)
	path := filepath.Join(r.project, "se.toml")
	write(t, path, readFile(t, path)+"\n[components.se]\nversion = \"^1\"\n")
	lines, _ := r.boot(false)
	equal(t, lines[2], "SE: installed 1.0.0, newest 2.0.0: the upgrade takes 2.0.0")
}

func TestTheBootStopsAfterACheckoutItCannotBringCurrent(t *testing.T) {
	r := booted(t)
	r.git.fail["fetch --quiet origin"] = "fatal: could not read from remote repository"
	lines, ok := r.boot(true)
	if ok {
		t.Fatal(lines)
	}
	equal(t, lines[1:], []string{"Checkout: fetching origin failed, the boot stops: fatal: could not read from remote repository"})
	equal(t, version(t, r.se), "1.0.0")
}

func TestALockOutsideItsPinIsOneTheUpgradeMovesIntoIt(t *testing.T) {
	r := booted(t)
	lock := r.lock()
	lock["lib"] = [2]string{"2.0.0", r.lib.tags["v2.0.0"]}
	writeLock(t, r.project, lock)
	lines, _ := r.boot(false)
	lineWith(t, lines, "  project pins lib ^1, locked 2.0.0, newest 2.0.0: the upgrade takes 1.1.0")
}

func TestABootWithoutAProjectListsSEAlone(t *testing.T) {
	r := booted(t)
	req := r.request()
	req.Root = ""
	lines, ok := start.Boot(ctx, r.world(), req)
	if !ok {
		t.Fatal(lines)
	}
	equal(t, lines, []string{"SE boot of no project, checking", "SE: installed 1.0.0, newest 2.0.0: the upgrade takes 2.0.0", "Dependencies: the project has no se.toml"})
}

func TestTheIntegrationBranchIsTheProjectsSettingElseMain(t *testing.T) {
	dir := t.TempDir()
	branch, err := start.IntegrationBranch(dir)
	equal(t, [2]any{branch, err}, [2]any{"main", error(nil)})
	write(t, filepath.Join(dir, "se.toml"), "[project]\nintegration_branch = \"develop\"\n")
	branch, _ = start.IntegrationBranch(dir)
	equal(t, branch, "develop")
	write(t, filepath.Join(dir, "se.toml"), "[project]\nintegration_branch = \" \"\n")
	_, err = start.IntegrationBranch(dir)
	equal(t, err.Error(), "project.integration_branch in "+filepath.Join(dir, "se.toml")+" must be a non-empty branch name; fix it or remove it to use main")
}
