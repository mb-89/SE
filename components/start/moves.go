package start

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"se/components/template"
)

// The refresh (docs/start.md "Start and refresh"), `se refresh`: it checks now, then moves every
// item that is due within its range, each the way it is installed, after the new version passed
// its trial; one item failing leaves the others moving.

// ClaudeTimeout bounds one call of Claude Code's command line.
const ClaudeTimeout = 600 * time.Second

// claude runs Claude Code's command line; a machine without it answers as a failed command.
func claude(ctx context.Context, w World, args ...string) (int, string, string) {
	return within(ctx, w.Run, "", append([]string{"claude"}, args...), ClaudeTimeout)
}

// pluginEntries is what `claude plugin list --json` names, each entry with its install path.
func pluginEntries(ctx context.Context, w World) []Object {
	code, out, _ := claude(ctx, w, "plugin", "list", "--json")
	if code != 0 {
		return nil
	}
	d := json.NewDecoder(strings.NewReader(out))
	d.UseNumber()
	var entries []any
	if d.Decode(&entries) != nil {
		return nil
	}
	var found []Object
	for _, e := range entries {
		if entry, ok := e.(map[string]any); ok {
			if _, ok := entry["installPath"].(string); ok {
				found = append(found, entry)
			}
		}
	}
	return found
}

// InstalledPlugin is the Claude Code plugin installed at se, as `claude plugin list --json` names
// it; nil where none is.
func InstalledPlugin(ctx context.Context, w World, se string) Object {
	for _, entry := range pluginEntries(ctx, w) {
		if same(entry["installPath"].(string), se) {
			return entry
		}
	}
	return nil
}

// pluginRegistry is Claude Code's record of the installed plugins, which `claude plugin update`
// rewrites.
func pluginRegistry(env func(string) string) string {
	return filepath.Join(claudeDir(env), "plugins", "installed_plugins.json")
}

// claudeTail is what a failed call of Claude Code said, its last 300 characters.
func claudeTail(code int, out, errs string) string {
	said := strings.TrimSpace(errs)
	if said == "" {
		said = strings.TrimSpace(out)
	}
	if len(said) > 300 {
		said = said[len(said)-300:]
	}
	if said == "" {
		return fmt.Sprintf("exit code %d", code)
	}
	return said
}

// refreshPlugin updates the installed plugin through Claude Code, checks that the new install
// starts, and puts the old install back in Claude Code's record when it does not; with sameMajor,
// an install outside old's major counts as failed too (the boot passes false: SE moves to its
// newest).
func refreshPlugin(ctx context.Context, w World, se, root string, entry Object, old, due Version, sameMajor bool) (string, error) {
	id := pyStr(entry["id"])
	registry := pluginRegistry(w.Env)
	saved, readErr := os.ReadFile(registry)
	args := []string{"plugin", "update", id}
	if scope, _ := entry["scope"].(string); scope == "user" || scope == "project" || scope == "local" || scope == "managed" {
		args = append(args, "--scope", scope)
	}
	if code, out, errs := claude(ctx, w, append(args, "--json")...); code != 0 {
		return "", fmt.Errorf("claude plugin update %s failed: %s", id, claudeTail(code, out, errs))
	}
	newRoot := ""
	for _, e := range pluginEntries(ctx, w) {
		if pyStr(e["id"]) == id && jsonEqual(e["scope"], entry["scope"]) {
			newRoot = e["installPath"].(string)
			break
		}
	}
	found, err := func() (*Version, error) {
		if newRoot == "" {
			return nil, fmt.Errorf("claude plugin list no longer names %s", id)
		}
		var found *Version
		if isFile(filepath.Join(newRoot, "se.toml")) {
			v, ok, err := CheckoutVersion(newRoot)
			if err != nil {
				return nil, err
			}
			if ok {
				found = &v
			}
		}
		if found == nil || found.less(due) || (sameMajor && found[0] != old[0]) {
			within := ""
			if sameMajor {
				within = fmt.Sprintf(" within major %d", old[0])
			}
			return nil, fmt.Errorf("claude plugin update %s installed version %s, not v%s or newer%s", id, vtext(found), due, within)
		}
		scratch, err := os.MkdirTemp("", "se-start-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(scratch)
		return found, starts(ctx, newRoot, root, scratch, *found, w.Run)
	}()
	if err != nil {
		switch {
		case readErr != nil:
			return "", fmt.Errorf("%v; the old install could not be put back: Claude Code's record %s was not readable before the update", err, registry)
		case newRoot != "" && same(newRoot, se):
			return "", err
		case !isFile(filepath.Join(se, "se.toml")):
			return "", fmt.Errorf("%v; the old install at %s is gone, so it cannot be put back: reinstall with claude plugin install %s", err, se, id)
		}
		if werr := os.WriteFile(registry, saved, 0o644); werr != nil {
			return "", werr
		}
		return "", fmt.Errorf("%v; the old install at %s is back in %s", err, se, registry)
	}
	return fmt.Sprintf("SE: %s -> %s (claude plugin update %s; restart Claude Code to load it)", old, found, id), nil
}

// refreshCopy is a copy that is neither a git checkout nor a Claude Code plugin: a Copilot copy,
// which only VS Code updates.
func refreshCopy(se string, item Item, due Version) string {
	return fmt.Sprintf("SE: %s -> %s is due, but %s is a copy that is neither a git checkout nor a Claude Code plugin "+
		"(a GitHub Copilot copy), which only VS Code can update and it has no command line for it; run in VS Code: "+
		"Chat: Install Plugin from Source with %s", vtext(item.Version), due, se, item.URL)
}

// ensureClone makes or reuses the component's clone, its origin url (se_modules.py `ensure_clone`).
func ensureClone(ctx context.Context, clone, url, name string) error {
	if exists(filepath.Join(clone, ".git")) {
		if url != "" {
			if have, err := gitDo(ctx, clone, "remote", "get-url", "origin"); err != nil {
				return err
			} else if have != url {
				_, err := gitDo(ctx, clone, "remote", "set-url", "origin", url)
				return err
			}
		}
		return nil
	}
	if entries, err := os.ReadDir(clone); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s exists and is not a git clone; remove it", clone)
	}
	if url == "" {
		return fmt.Errorf("component %s: no address found to clone it from", name)
	}
	if err := os.MkdirAll(filepath.Dir(clone), 0o755); err != nil {
		return err
	}
	_, err := gitDo(ctx, filepath.Dir(clone), "clone", "--quiet", "--no-checkout", url, clone)
	return err
}

// populated says whether a clone made with --no-checkout had its first checkout.
func populated(clone string) bool { return exists(filepath.Join(clone, ".git", "index")) }

// refreshModule locks the range component name at the tag v<version> after its checkout passed in
// a trial worktree; se.lock is SE's finder's (`se_modules.py lock`).
func refreshModule(ctx context.Context, w World, se, root, localConfig, name string, version Version) (string, error) {
	modules, err := template.Components(root)
	if err != nil {
		return "", err
	}
	var module template.Declared
	for _, m := range modules {
		if m.Name == name {
			module = m
		}
	}
	clone := filepath.Join(root, ".se", "modules", name)
	if populated(clone) {
		if changed, err := dirty(ctx, clone); err != nil || changed {
			return "", fmt.Errorf("%s has local changes; commit them in a local path or discard them", clone)
		}
	}
	if err := ensureClone(ctx, clone, origin(ctx, clone), name); err != nil {
		return "", err
	}
	if _, err := gitDo(ctx, clone, "fetch", "--quiet", "--force", "--prune", "--tags", "origin"); err != nil {
		return "", err
	}
	tag := "v" + version.String()
	sha, err := gitDo(ctx, clone, "rev-parse", "--verify", "refs/tags/"+tag+"^{commit}")
	if err != nil {
		return "", err
	}
	err = inTrial(ctx, clone, sha, func(at, _ string) error {
		what := "module " + name + " " + tag
		if err := expectVersion(at, version, what); err != nil {
			return err
		}
		if module.Path != "" && !isDir(filepath.Join(at, filepath.FromSlash(module.Path))) {
			return fmt.Errorf("%s: path %s does not exist there", what, module.Path)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	locked, err := template.Lock(root)
	if err != nil {
		return "", err
	}
	old := locked[name][0]
	if old == "" {
		old = "none"
	}
	previous := ""
	if populated(clone) {
		if previous, err = gitDo(ctx, clone, "rev-parse", "HEAD"); err != nil {
			return "", err
		}
	}
	if _, err := gitDo(ctx, clone, "-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", sha); err != nil {
		return "", err
	}
	argv := python(se, "se_modules.py", "--root", root)
	if localConfig != "" {
		argv = append(argv, "--local", localConfig)
	}
	if code, out, errs := within(ctx, w.Run, root, append(argv, "lock", name, version.String(), sha), LoadTimeout); code != 0 {
		if previous != "" {
			gitDo(ctx, clone, "-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", previous)
		}
		return "", errors.New(refused(out, errs, code))
	}
	return fmt.Sprintf("%s: %s -> %s (se.lock, a local cache)", name, old, version), nil
}

// takeOutsideLine is the line of a version outside an item's range, never applied.
func takeOutsideLine(s State, root, se string) string {
	return fmt.Sprintf("%s: %s is outside %s; not applied; %s", s.Item.Name, s.Outside, rangeOf(s.Item), takeOutside(s, root, se))
}

// Refresh is `se refresh`: it checks now (keeping the cached work), then moves every item that is
// due; ok false where a move or a read failed. A refresh that moved everything checks again, so
// the greeting after it shows the new state.
func Refresh(ctx context.Context, w World, req Request) ([]string, bool) {
	req = resolvedRequest(w, req)
	se, root := req.SE, req.Root
	report := RunCheck(ctx, w, se, root, req.Local, req.Cache, false)
	var out []string
	failed, due := false, false
	for _, s := range report.States {
		item := s.Item
		if s.Outside != nil {
			out = append(out, takeOutsideLine(s, root, se))
		}
		if s.Due == nil {
			continue
		}
		due = true
		var line string
		var err error
		switch {
		case item.Kind == "se" && exists(filepath.Join(se, ".git")):
			line, err = movedSE(ctx, se, root, *s.Due, w.Run, 0)
		case item.Kind == "se":
			if entry := InstalledPlugin(ctx, w, se); entry != nil {
				line, err = refreshPlugin(ctx, w, se, root, entry, *item.Version, *s.Due, true)
			} else {
				line = refreshCopy(se, item, *s.Due)
			}
		default:
			line, err = refreshModule(ctx, w, se, root, req.Local, item.Name, *s.Due)
		}
		if err != nil {
			failed = true
			line = fmt.Sprintf("%s: not refreshed, %s stays in use: %v", item.Name, vtext(item.Version), err)
		}
		out = append(out, line)
	}
	for _, s := range report.States {
		if s.Item.Kind == "local" {
			out = append(out, s.Item.Name+": local, not touched")
		}
	}
	errs := report.Errors()
	if len(errs) > 0 {
		failed = true
		for _, e := range errs {
			out = append(out, "not checked: "+e)
		}
	}
	if !due && len(errs) == 0 {
		out = append([]string{"Everything is up to date; nothing moved."}, out...)
	}
	if failed {
		out = append(out, "Try again with: "+command(se, "refresh"))
	} else {
		RunCheck(ctx, w, se, root, req.Local, req.Cache, false)
	}
	return out, !failed
}

// movedSE brings the se checkout to v<version> (RefreshSE) and names the move from the version
// and the commit before, `SE: <old> (<commit>) -> <version>`, so a start report says which SE the
// session came up on, such as a cloud snapshot's (docs/install.md "Cloud sessions").
func movedSE(ctx context.Context, se, root string, version Version, run Run, fetch time.Duration) (string, error) {
	commit, err := gitDo(ctx, se, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", err
	}
	old := "of no version"
	if v, ok, err := CheckoutVersion(se); err == nil && ok {
		old = v.String()
	}
	if err := RefreshSE(ctx, se, root, version, run, fetch); err != nil {
		return "", err
	}
	return "SE: " + old + " (" + commit + ") -> " + version.String(), nil
}
