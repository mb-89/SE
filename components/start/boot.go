package start

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"kern/git"
	"se/components/template"
)

// The boot (docs/boot.md "The boot"), `se boot`: the checkout current, then SE and every pin of the
// project's component tree with its pinned, locked and newest version, then, with --upgrade, SE
// and every lock moved to the newest release its pin admits; one report, decided from versions
// alone. The tree's pins and the move of its locks are SE's finder's (`se_modules.py breaking
// --json`, `sync --unlock`), until kern's components verb ports it.

// BootFetchTimeout bounds the boot's fetch of origin, and of SE's tag.
const BootFetchTimeout = 60 * time.Second

// IntegrationBranch is se.toml `[project] integration_branch` of root, main where it names none
// (work_tickets.py `integration_branch`).
func IntegrationBranch(root string) (string, error) {
	path := filepath.Join(root, "se.toml")
	if !isFile(path) {
		return "main", nil
	}
	data, err := readTOML(path)
	if err != nil {
		return "", fmt.Errorf("Cannot read the project config %s: %v", path, strings.TrimPrefix(err.Error(), path+": "))
	}
	p, _ := data["project"].(map[string]any)
	value, has := p["integration_branch"]
	if !has {
		return "main", nil
	}
	if branch, ok := value.(string); ok && strings.TrimSpace(branch) != "" {
		return strings.TrimSpace(branch), nil
	}
	return "", fmt.Errorf("project.integration_branch in %s must be a non-empty branch name; fix it or remove it to use main", path)
}

// ref is the commit name names in root, "" where it names none.
func ref(ctx context.Context, root, name string) string {
	out, err := git.Run(ctx, root, "rev-parse", "--verify", "--quiet", name+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func contains_(ctx context.Context, root, ancestor, descendant string) bool {
	_, err := git.Run(ctx, root, "merge-base", "--is-ancestor", ancestor, descendant)
	return err == nil
}

// CurrentCheckout is the boot's first step: fetch origin and bring the checkout at root to the
// newest tip of its branch, `origin/<branch>` and, on a branch other than the integration branch,
// `origin/<integration>` too, each by a fast-forward where it can, else by a merge on a clean
// tree. A detached HEAD that the integration branch's tip contains moves to that tip. The line to
// show, and whether the boot stops: a fetch that fails, a fast-forward or merge git refuses, a
// merge needed over local changes. It never discards local work: a merge that conflicts is
// aborted on its clean tree.
func CurrentCheckout(ctx context.Context, root, integration string, timeout time.Duration) (string, bool) {
	where := filepath.ToSlash(root)
	if _, err := git.Run(ctx, root, "rev-parse", "--show-toplevel"); err != nil {
		return "Checkout: " + where + " is no git checkout; nothing to bring current", false
	}
	if _, err := git.Run(ctx, root, "remote", "get-url", "origin"); err != nil {
		return "Checkout: " + where + " has no origin; nothing to fetch", false
	}
	fetch, cancel := context.WithTimeout(ctx, timeout)
	_, err := git.RunEnv(fetch, root, noPrompt, "fetch", "--quiet", "origin")
	timedOut := fetch.Err() != nil
	cancel()
	if err != nil {
		if timedOut {
			return fmt.Sprintf("Checkout: fetching origin took over %g s; the boot stops", timeout.Seconds()), true
		}
		return "Checkout: fetching origin failed, the boot stops: " + tail(err), true
	}
	branch, err := gitDo(ctx, root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "Checkout: " + err.Error() + ", the boot stops", true
	}
	before, err := gitDo(ctx, root, "rev-parse", "HEAD")
	if err != nil {
		return "Checkout: " + err.Error() + ", the boot stops", true
	}
	tip := "origin/" + integration
	if branch == "HEAD" {
		target := ref(ctx, root, tip)
		if target == "" || target == before || !contains_(ctx, root, before, target) {
			return "Checkout: detached at " + before[:7] + ", which " + tip + " does not lead on from; left as it is", false
		}
		if _, err := git.Run(ctx, root, "-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", target); err != nil {
			return "Checkout: moving the detached HEAD to " + tip + " failed, the boot stops: " + tail(err), true
		}
		return "Checkout: detached " + before[:7] + " -> " + target[:7] + " (" + tip + ")", false
	}
	var targets, done []string
	candidates := []string{"origin/" + branch}
	if branch != integration {
		candidates = append(candidates, tip)
	}
	for _, r := range candidates {
		if ref(ctx, root, r) != "" {
			targets = append(targets, r)
		}
	}
	for _, r := range targets {
		head, err := gitDo(ctx, root, "rev-parse", "HEAD")
		if err != nil {
			return "Checkout: " + err.Error() + ", the boot stops", true
		}
		if contains_(ctx, root, r, head) {
			continue
		}
		if contains_(ctx, root, head, r) {
			if _, err := git.Run(ctx, root, "merge", "--quiet", "--ff-only", r); err != nil {
				return "Checkout: " + branch + " cannot fast-forward to " + r + ", the boot stops; nothing was discarded: " + tail(err), true
			}
			done = append(done, "fast-forward to "+r)
			continue
		}
		if changed, err := dirty(ctx, root); err != nil || changed {
			return "Checkout: " + branch + " needs a merge of " + r + " and has local changes, the boot stops; commit them, then boot again", true
		}
		if _, err := git.Run(ctx, root, "merge", "--quiet", "--no-edit", r); err != nil {
			git.Run(ctx, root, "merge", "--abort")
			return "Checkout: merging " + r + " into " + branch + " does not merge cleanly, the boot stops; the merge was aborted, nothing was discarded: " + tail(err), true
		}
		done = append(done, "merged "+r)
	}
	after, err := gitDo(ctx, root, "rev-parse", "HEAD")
	if err != nil {
		return "Checkout: " + err.Error() + ", the boot stops", true
	}
	if len(done) == 0 {
		with := strings.Join(targets, ", ")
		if with == "" {
			with = "no remote branch"
		}
		return "Checkout: " + branch + " at " + after[:7] + ", current with " + with, false
	}
	return "Checkout: " + branch + " " + before[:7] + " -> " + after[:7] + " (" + strings.Join(done, "; ") + ")", false
}

// Ahead is another remote of SE's checkout that holds a newer release than origin.
type Ahead struct {
	Remote  string
	Version Version
	Path    string // SE's root
}

// SEState is SE itself as the boot sees it: the version installed, the newest release, the newest
// the project's pin of se admits (every release where it pins none), and why it does not move.
type SEState struct {
	Item         Item
	Newest, Due  *Version
	Pin          string // the project's [components.se] version range
	Stays, Error string
	Ahead        *Ahead
}

// otherRemotes is each remote of SE's checkout but origin, with its url: a mirror's origin may lag
// one.
func otherRemotes(ctx context.Context, se string) [][2]string {
	if !exists(filepath.Join(se, ".git")) {
		return nil
	}
	names, err := git.Run(ctx, se, "remote")
	if err != nil {
		return nil
	}
	var found [][2]string
	for _, name := range strings.Fields(names) {
		if name == "origin" {
			continue
		}
		if url, err := git.Run(ctx, se, "remote", "get-url", name); err == nil && strings.TrimSpace(url) != "" {
			found = append(found, [2]string{name, strings.TrimSpace(url)})
		}
	}
	return found
}

func newestOf(versions []Version) *Version {
	var best *Version
	for i := range versions {
		if best == nil || best.less(versions[i]) {
			best = &versions[i]
		}
	}
	return best
}

// ahead is the remote of SE's checkout holding the newest release above origin's newest, where one
// does.
func ahead(ctx context.Context, se string, newest *Version) *Ahead {
	var best *Ahead
	for _, remote := range otherRemotes(ctx, se) {
		versions, err := RemoteTags(ctx, se, remote[1])
		if err != nil {
			continue
		}
		top := newestOf(versions)
		if top != nil && (newest == nil || newest.less(*top)) && (best == nil || best.Version.less(*top)) {
			best = &Ahead{remote[0], *top, filepath.ToSlash(se)}
		}
	}
	return best
}

// admits says whether the range pin of name admits v.
func admits(name, pin string, v Version) bool {
	low, high, err := template.VersionBounds(name, pin)
	return err == nil && !v.less(low) && v.less(high)
}

// seState is SE as the boot and the update see it.
func seState(ctx context.Context, w World, se, root string, paths map[string]string) SEState {
	version := parseVersion(project(se)["version"])
	item := seItem(ctx, se, version, paths, w.Env)
	if item.Kind == "local" {
		return SEState{Item: item, Stays: "a local path (" + filepath.ToSlash(se) + "), the boot never touches it"}
	}
	if item.URL == "" {
		return SEState{Item: item, Stays: item.Note}
	}
	pinned := ""
	if root != "" && isFile(filepath.Join(root, "se.toml")) {
		modules, err := template.Components(root)
		if err != nil {
			return SEState{Item: item, Error: "the project's pin of se cannot be read: " + err.Error()}
		}
		for _, m := range modules {
			if m.Name == "se" && m.Version != "" && m.Go == "" {
				pinned = m.Version
				break
			}
		}
	}
	versions, err := RemoteTags(ctx, se, item.URL)
	if err != nil {
		return SEState{Item: item, Pin: pinned, Error: "its releases could not be read: " + err.Error()}
	}
	var fits []Version
	for _, v := range versions {
		if pinned == "" || admits("se", pinned, v) {
			fits = append(fits, v)
		}
	}
	newest, best := newestOf(versions), newestOf(fits)
	var due *Version
	if best != nil && (version == nil || version.less(*best)) {
		due = best
	}
	stays := ""
	if due != nil && exists(filepath.Join(se, ".git")) && ((root != "" && same(root, se)) || Development(ctx, se)) {
		stays = "a development checkout, the boot leaves it"
	}
	return SEState{Item: item, Newest: newest, Due: due, Pin: pinned, Stays: stays, Ahead: ahead(ctx, se, newest)}
}

// seLine is the boot's line of SE, moved naming the move where the upgrade made one.
func seLine(s SEState, moved string) string {
	head := "SE: installed " + vtext(s.Item.Version)
	if s.Pin != "" {
		head += ", pinned " + s.Pin + " by the project"
	}
	if s.Error != "" {
		return head + ": " + s.Error
	}
	if s.Newest == nil {
		stays := s.Stays
		if stays == "" {
			stays = "no release found"
		}
		return head + ": " + stays
	}
	head += ", newest " + s.Newest.String()
	verdict := moved
	switch {
	case verdict != "":
	case s.Due != nil && s.Stays != "":
		verdict = s.Stays
	case s.Due != nil:
		verdict = "the upgrade takes " + s.Due.String()
	default:
		verdict = "current"
	}
	if s.Pin != "" && !admits("se", s.Pin, *s.Newest) {
		verdict += fmt.Sprintf(`; %s lies beyond the pin, not taken; to take it, set version = "^%d.%d" in [components.se] of the project's se.toml`,
			s.Newest, s.Newest[0], s.Newest[1])
	}
	if s.Ahead != nil {
		verdict += fmt.Sprintf("; but remote %s holds %s: origin is a mirror behind it, so sync origin from %s first, then run `%s`",
			s.Ahead.Remote, s.Ahead.Version, s.Ahead.Remote, command(s.Ahead.Path, "update"))
	}
	return head + ": " + verdict
}

// upgradeSE moves SE to s.Due: a git checkout to its tag, a Claude Code plugin through Claude
// Code, a copy only VS Code updates named. The outcome, and whether it failed.
func upgradeSE(ctx context.Context, w World, se, root string, s SEState) (string, bool) {
	var line string
	var err error
	if exists(filepath.Join(se, ".git")) {
		line, err = movedSE(ctx, se, root, *s.Due, w.Run, BootFetchTimeout)
	} else if entry := InstalledPlugin(ctx, w, se); entry != nil {
		line, err = refreshPlugin(ctx, w, se, root, entry, versionOr(s.Item.Version), *s.Due, false)
	} else {
		line = refreshCopy(se, s.Item, *s.Due)
	}
	if err != nil {
		return fmt.Sprintf("not moved, %s stays in use: %v", vtext(s.Item.Version), err), true
	}
	return line, false
}

func versionOr(v *Version) Version {
	if v == nil {
		return Version{}
	}
	return *v
}

// Pin is one pin of the project's component tree with the newest release of its component, as
// SE's finder reads it (`se_modules.py breaking --json`).
type Pin struct {
	Path     []string `json:"path"`
	Name     string   `json:"name"`
	Version  string   `json:"version"` // a range, or a go pin's exact version
	Go       string   `json:"go"`
	Ref      string   `json:"ref"`
	Base     string   `json:"base"` // "" where none (null)
	Newest   string   `json:"newest"`
	Admitted string   `json:"admitted"`
	Reasons  []string `json:"reasons"`
	Beyond   bool     `json:"beyond"`
	Breaking bool     `json:"breaking"`
	Text     string   `json:"pin"`  // the pin as the boot names it
	Line     string   `json:"line"` // `<holder> pins <name> <pin>, newest <version>`
	Arrow    string   `json:"arrow"`
}

func (p Pin) holder() string { return p.Path[len(p.Path)-1] }

// Tree is every pin of the project's component tree and what the finder said besides.
type Tree struct {
	Pins  []Pin    `json:"pins"`
	Notes []string `json:"notes"`
}

// unread is each pin whose component's releases no offer named.
func (t Tree) unread() []Pin {
	var found []Pin
	for _, p := range t.Pins {
		if p.Newest == "" {
			found = append(found, p)
		}
	}
	return found
}

// finder is the argv of SE's finder on root.
func finder(se, root, localConfig string, args ...string) []string {
	argv := python(se, "se_modules.py", "--root", root)
	if localConfig != "" {
		argv = append(argv, "--local", localConfig)
	}
	return append(argv, args...)
}

// readTree is the project's component tree as SE's finder lists it, or its refusal.
func readTree(ctx context.Context, w World, se, root, localConfig string) (Tree, error) {
	code, out, errs := within(ctx, w.Run, root, finder(se, root, localConfig, "breaking", "--json"), LoadTimeout)
	if code != 0 {
		return Tree{}, errors.New(refused(out, errs, code))
	}
	var tree Tree
	if err := json.Unmarshal([]byte(out), &tree); err != nil {
		return Tree{}, fmt.Errorf("se_modules.py breaking --json answered no JSON: %v", err)
	}
	return tree, nil
}

// placeNewest places the tree with every pin's component locked anew at the newest release its
// pin admits, or the finder's refusal.
func placeNewest(ctx context.Context, w World, se, root, localConfig string, pins []Pin) error {
	args := []string{"sync", "--quiet"}
	seen := map[string]bool{}
	for _, p := range pins {
		if !seen[p.Name] {
			seen[p.Name] = true
			args = append(args, "--unlock", p.Name)
		}
	}
	code, out, errs := within(ctx, w.Run, root, finder(se, root, localConfig, args...), LoadTimeout)
	if code != 0 {
		return errors.New(refused(out, errs, code))
	}
	return nil
}

// pinMove is what moving a pin to its component's newest release needs, from the pin's kind alone.
func pinMove(p Pin, root, se string) string {
	newest, _ := ParseVersion(p.Newest)
	s := filepath.ToSlash(se)
	if len(p.Path) > 1 {
		return p.holder() + " moves its pin in its own se.toml (a ticket for " + p.holder() + "'s repository)"
	}
	if p.Go != "" {
		return fmt.Sprintf("set require %s v%s in %s, then run: uv run python %s/scripts/se_modules.py sync %s",
			p.Name, newest, filepath.ToSlash(filepath.Join(root, filepath.FromSlash(p.Go))), s, p.Name)
	}
	if p.Version != "" {
		return fmt.Sprintf(`set version = "^%d.%d" in [components.%s] of %s, then run: %s`, newest[0], newest[1], p.Name,
			filepath.ToSlash(filepath.Join(root, "se.toml")), command(se, "boot")+" --upgrade")
	}
	return fmt.Sprintf("run: uv run python %s/scripts/se_modules.py update %s --to v%s", s, p.Name, newest)
}

// takes says whether the upgrade moves this pin's lock: a range locked at another release than the
// newest it admits, below it or outside the pin.
func takes(p Pin, locked map[string][2]string) bool {
	if p.Version == "" || p.Go != "" || p.Admitted == "" {
		return false
	}
	return locked[p.Name][0] != p.Admitted
}

// pinRow is `<holder> pins <name> <pin>, locked <v>, newest <v>: <verdict>`, nested holders' paths
// after.
func pinRow(p Pin, locked map[string][2]string, moved map[string]string, root, se string, localPaths map[string]bool) string {
	lock := locked[p.Name][0]
	if lock == "" {
		lock = "none"
		if p.Version == "" {
			lock = "-"
		}
	}
	path := ""
	if len(p.Path) > 1 {
		path = " (" + p.Arrow + ")"
	}
	newest := p.Newest
	if newest == "" {
		newest = "none found"
	}
	head := "  " + p.holder() + " pins " + p.Name + " " + p.Text + ", locked " + lock + ", newest " + newest + path
	switch {
	case localPaths[p.Name]:
		return head + ": a local path, the boot never touches it"
	case p.Newest == "":
		reasons := strings.Join(p.Reasons, "; ")
		if reasons == "" {
			reasons = "no remote offers it"
		}
		return head + ": its releases could not be read: " + reasons
	case p.Base == "":
		return head + ": not judged, no release at the pin"
	}
	verdict := "current"
	if m, ok := moved[p.Name]; ok {
		verdict = "moved " + m
	} else if takes(p, locked) {
		verdict = "the upgrade takes " + p.Admitted
	}
	if p.Beyond {
		kind := "newer release"
		if p.Breaking {
			kind = "breaking release"
		}
		verdict += "; " + kind + " " + p.Newest + " beyond the pin, not taken; to take it: " + pinMove(p, root, se)
	}
	return head + ": " + verdict
}

// localPathsOf is the name of each pin used from a local path of the machine.
func localPathsOf(pins []Pin, root string, paths map[string]string) map[string]bool {
	found := map[string]bool{}
	for _, p := range pins {
		if _, local := resolveComponent(root, p.Name, paths); local {
			found[p.Name] = true
		}
	}
	return found
}

// movedLocks is each lock that changed from before to after, as the boot and the update name it.
func movedLocks(before, after map[string][2]string) map[string]string {
	moved := map[string]string{}
	for name, entry := range after {
		if before[name][0] != entry[0] {
			was := before[name][0]
			if was == "" {
				was = "none"
			}
			moved[name] = was + " -> " + entry[0] + " (se.lock, a local cache)"
		}
	}
	return moved
}

// begin is the boot's and the update's first steps: the checkout current, the machine-local
// configuration read. The lines so far, the configuration's paths, and whether it stopped.
func begin(ctx context.Context, root, localConfig, what string, out []string) ([]string, map[string]string, bool) {
	if root != "" {
		integration, err := IntegrationBranch(root)
		if err != nil {
			return append(out, "Checkout: the integration branch cannot be read, the "+what+" stops: "+err.Error()), nil, true
		}
		line, stopped := CurrentCheckout(ctx, root, integration, BootFetchTimeout)
		out = append(out, strings.ReplaceAll(line, "the boot stops", "the "+what+" stops"))
		if stopped {
			return out, nil, true
		}
	}
	if localConfig == "" {
		localConfig = template.LocalConfig()
	}
	paths, err := template.LocalPathsAt(localConfig)
	if err != nil {
		return append(out, "Machine-local configuration: "+err.Error()), nil, true
	}
	return out, paths, false
}

func project_(root string) string {
	if root == "" {
		return "no project"
	}
	return filepath.ToSlash(root)
}

// Boot is `se boot`: SE's boot, each step mechanical (docs/boot.md "The boot"); ok false where the
// checkout could not be brought current (the boot stops there), a listing or a move failed.
func Boot(ctx context.Context, w World, req Request) ([]string, bool) {
	req = resolvedRequest(w, req)
	se, root := req.SE, req.Root
	mode := ", checking"
	if req.Upgrade {
		mode = ", upgrading"
	}
	out, paths, stopped := begin(ctx, root, req.Local, "boot", []string{"SE boot of " + project_(root) + mode})
	if stopped {
		return out, false
	}
	failed := false
	s := seState(ctx, w, se, root, paths)
	failed = failed || s.Error != ""
	seMoved := ""
	if req.Upgrade && s.Due != nil && s.Stays == "" {
		var broke bool
		seMoved, broke = upgradeSE(ctx, w, se, root, s)
		failed = failed || broke
	}
	out = append(out, seLine(s, seMoved))
	if root == "" || !isFile(filepath.Join(root, "se.toml")) {
		return append(out, "Dependencies: the project has no se.toml"), !failed
	}
	tree, err := readTree(ctx, w, se, root, req.Local)
	if err != nil {
		return append(out, "Dependencies: not listed: "+err.Error()), false
	}
	before, err := template.Lock(root)
	if err != nil {
		return append(out, "Dependencies: not listed: "+err.Error()), false
	}
	moved := map[string]string{}
	anyTakes := false
	for _, p := range tree.Pins {
		anyTakes = anyTakes || takes(p, before)
	}
	if req.Upgrade && anyTakes {
		if err := placeNewest(ctx, w, se, root, req.Local, tree.Pins); err != nil {
			failed = true
			out = append(out, "Upgrade of the locks failed, se.lock stays as it was: "+err.Error())
		}
		after, err := template.Lock(root)
		if err != nil {
			return append(out, "Dependencies: not listed: "+err.Error()), false
		}
		moved = movedLocks(before, after)
	}
	locked, err := template.Lock(root)
	if err != nil {
		return append(out, "Dependencies: not listed: "+err.Error()), false
	}
	localPaths := localPathsOf(tree.Pins, root, paths)
	out = append(out, "Dependencies ("+plural(json.Number(fmt.Sprint(len(tree.Pins))), "pin")+": pinned, locked, newest):")
	for _, p := range tree.Pins {
		out = append(out, pinRow(p, locked, moved, root, se, localPaths))
	}
	for _, note := range tree.Notes {
		out = append(out, "  "+note)
	}
	for _, p := range tree.unread() {
		failed = failed || !localPaths[p.Name]
	}
	byName, order := map[string]Pin{}, []string{}
	for _, p := range tree.Pins {
		if _, seen := byName[p.Name]; !seen {
			order = append(order, p.Name)
		}
		byName[p.Name] = p
	}
	count := 0
	for _, name := range order {
		if takes(byName[name], locked) {
			count++
		}
	}
	if s.Due != nil && s.Stays == "" && !req.Upgrade {
		count++
	}
	var beyond []Pin
	breaking := 0
	for _, p := range tree.Pins {
		if p.Beyond {
			beyond = append(beyond, p)
			if p.Breaking {
				breaking++
			}
		}
	}
	switch {
	case req.Upgrade:
		n := len(moved)
		if seMoved != "" && !strings.HasPrefix(seMoved, "not ") {
			n++
		}
		out = append(out, "Moved: "+plural(json.Number(fmt.Sprint(n)), "item"))
	case count > 0:
		out = append(out, "Upgrade: "+plural(json.Number(fmt.Sprint(count)), "item")+" to take within the pins; run: "+command(se, "boot")+" --upgrade")
	default:
		out = append(out, "Upgrade: nothing to take within the pins")
	}
	if len(beyond) > 0 {
		out = append(out, fmt.Sprintf("Left: %s beyond a pin, %d of them breaking", plural(json.Number(fmt.Sprint(len(beyond))), "release"), breaking))
	}
	return out, !failed
}
