package start

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"kern/v4/git"
)

// The update check (docs/start.md "Start and refresh"), `se start-check`: every remote SE and the
// project's components use read once, in parallel, and, where gh reaches GitHub, what is due in
// the work, and the project's component listing where it sets one; kept in the cache the greeting
// reads. The work check is SE's Python (`work_tickets.py work-check`), as its reads are.

// ComponentsTimeout bounds the project's component listing.
const ComponentsTimeout = 60 * time.Second

// WorkTimeout bounds the work check's GitHub reads.
const WorkTimeout = 300 * time.Second

// Request is what start-check, refresh, boot and update are asked: SE's root, the project, the
// machine-local configuration and the cache; Upgrade is boot's --upgrade.
type Request struct {
	SE, Root, Local, Cache string
	Upgrade                bool
	Pins                   bool // the update's --pins: the issue that owns a pin moves it
}

// command is how a remedy names a verb of the se binary on SE's root: `se` is the binary the start
// places, on the session's PATH (~/.se/bin).
func command(se, verb string) string {
	return "se " + verb + " --se " + filepath.ToSlash(se)
}

// ScriptRun is how a session runs one of SE's scripts, wherever it runs from: in no project's
// environment, so uv neither syncs the project of the working directory nor writes its lock file or
// `.venv` there. It is the form scripts/se_script.py RUN names; hygiene's check run-form holds
// every text to it.
const ScriptRun = "uv run --no-project python"

// scriptLine is the command line a session types to run script at se with words.
func scriptLine(se, script string, words ...string) string {
	return strings.Join(append([]string{ScriptRun, filepath.ToSlash(se) + "/scripts/" + script}, words...), " ")
}

// python is the argv of one of SE's scripts at se, run as the start runs them.
func python(se, script string, args ...string) []string {
	return append([]string{"uv", "run", "--no-project", "--python", ">=" + PythonVersion, "python",
		filepath.ToSlash(filepath.Join(se, "scripts", script))}, args...)
}

// within runs argv through run within timeout: its exit code, stdout and stderr; one that does not
// start or takes too long answers 127 and why.
func within(ctx context.Context, run Run, dir string, argv []string, timeout time.Duration) (int, string, string) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, errs, code, err := run(ctx, dir, argv)
	if ctx.Err() != nil {
		return 127, "", fmt.Sprintf("%s took more than %g s", argv[0], timeout.Seconds())
	}
	if err != nil {
		return 127, "", argv[0] + " does not start: " + err.Error()
	}
	return code, out, errs
}

// refused is what one of SE's scripts said where it failed: its `error:` message, from that line
// on, else its last line.
func refused(out, errs string, code int) string {
	said := lines(errs)
	for i, line := range said {
		if text, ok := strings.CutPrefix(line, "error: "); ok {
			return strings.Join(append([]string{text}, said[i+1:]...), "\n")
		}
	}
	return last(out, errs, code)
}

// remoteRead is one remote's answer as the cache keeps it: its versions, or its error.
func remoteRead(ctx context.Context, se, url string) Object {
	versions, err := RemoteTags(ctx, se, url)
	if err != nil {
		return Object{"error": err.Error()}
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i].less(versions[j]) })
	list := []any{}
	for _, v := range versions {
		list = append(list, []any{json.Number(strconv.Itoa(v[0])), json.Number(strconv.Itoa(v[1])), json.Number(strconv.Itoa(v[2]))})
	}
	return Object{"versions": list}
}

// readRemotes reads every url once, in parallel.
func readRemotes(ctx context.Context, se string, urls []string) Object {
	found := Object{}
	unique := map[string]bool{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, url := range urls {
		if unique[url] {
			continue
		}
		unique[url] = true
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			answer := remoteRead(ctx, se, url)
			mu.Lock()
			found[url] = answer
			mu.Unlock()
		}(url)
	}
	wg.Wait()
	return found
}

// WorkCheck is what is due in the work of the project at root, as `work_tickets.py work-check`
// answers it; nil without a project checkout or without gh.
func WorkCheck(ctx context.Context, run Run, se, root string) Object {
	if root == "" || !exists(filepath.Join(root, ".git")) {
		return nil
	}
	code, out, errs := within(ctx, run, root, python(se, "work_tickets.py", "work-check", "--worktree", root), WorkTimeout)
	if code == 0 {
		d := json.NewDecoder(strings.NewReader(out))
		d.UseNumber()
		var found any
		if d.Decode(&found) == nil {
			if found == nil {
				return nil
			}
			if work, ok := found.(map[string]any); ok {
				return work
			}
		}
	}
	why := "work_tickets.py work-check answered no JSON: " + last(out, errs, code)
	if code != 0 {
		why = "work_tickets.py work-check failed: " + refused(out, errs, code)
	}
	return Object{"retro": Object{"error": why}, "fleet": Object{"error": why}}
}

// componentsHeader is the header of the project's component listing (obs-components).
var componentsHeader = []string{"component", "kind", "installed", "newest", "repository"}

var columns = regexp.MustCompile(`\s{2,}`)

// ParseListing is the rows of the listing's table: `component kind installed newest repository`,
// two spaces or more between columns, `(update)` after an update's repository.
func ParseListing(text string) ([]any, error) {
	var rows [][]string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) != "" {
			rows = append(rows, columns.Split(strings.TrimSpace(line), -1))
		}
	}
	headed := len(rows) > 0 && len(rows[0]) >= len(componentsHeader)
	for i := 0; headed && i < len(componentsHeader); i++ {
		headed = strings.ToLower(rows[0][i]) == componentsHeader[i]
	}
	if !headed {
		return nil, errors.New("its output holds no table headed " + strings.Join(componentsHeader, "  "))
	}
	offers := []any{}
	for _, row := range rows[1:] {
		if len(row) < 5 {
			return nil, fmt.Errorf("a row has %d columns, not 5: %s", len(row), strings.Join(row, "  "))
		}
		offers = append(offers, Object{"name": row[0], "kind": row[1], "installed": row[2], "newest": row[3]})
	}
	return offers, nil
}

// ListComponents runs the project's component listing in its checkout, read-only (the command with
// no subcommand lists, never installs), within timeout: its rows, or its error.
func ListComponents(ctx context.Context, run Run, root string, argv []string, timeout time.Duration) Object {
	shown := strings.Join(argv, " ")
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, errs, code, err := run(ctx, root, argv)
	switch {
	case ctx.Err() != nil:
		return Object{"error": fmt.Sprintf("%s took longer than %g s", shown, timeout.Seconds())}
	case err != nil:
		return Object{"error": shown + " did not start: " + err.Error()}
	case code != 0:
		why := fmt.Sprintf("%s failed with exit code %d", shown, code)
		said := lines(strings.TrimSpace(errs))
		if len(said) == 0 {
			said = lines(strings.TrimSpace(out))
		}
		if len(said) > 0 {
			why += ": " + said[len(said)-1]
		}
		return Object{"error": why}
	}
	offers, perr := ParseListing(out)
	if perr != nil {
		return Object{"error": shown + ": " + perr.Error()}
	}
	return Object{"offers": offers}
}

// urlsOf is the url of every item SE and the project use, SE's required components included.
func urlsOf(local Local) []string {
	var urls []string
	for _, item := range append(append([]Item(nil), local.Items...), local.Required...) {
		if item.URL != "" {
			urls = append(urls, item.URL)
		}
	}
	sort.Strings(urls)
	return urls
}

// RunCheck reads every remote now and, with work, the work and the project's component listing,
// and keeps them in the cache; without work the cached work and listing stay. The report of the
// items with what the check found.
func RunCheck(ctx context.Context, w World, se, root, localConfig, cachePath string, work bool) Report {
	local := ReadLocal(ctx, se, root, localConfig, w.Env)
	remotes := readRemotes(ctx, se, urlsOf(local))
	key := listingKey(root)
	var found, listing Object
	if work {
		found = WorkCheck(ctx, w.Run, se, root)
		if key != nil {
			listing = Object{}
			for k, v := range key {
				listing[k] = v
			}
			command, _ := componentsCommand(root)
			for k, v := range ListComponents(ctx, w.Run, root, command, ComponentsTimeout) {
				listing[k] = v
			}
		}
	} else {
		cached := ReadCache(cachePath)
		found, listing = cached.Work, cached.Components
	}
	now := w.Now()
	Cache{CheckedAt: &now, Remotes: remotes, Work: found, Components: listing}.Write(cachePath)
	states := make([]State, len(local.Items))
	for i, item := range local.Items {
		states[i] = Assess(item, remotes)
	}
	return Report{Local: local, States: states, CheckedAt: &now, Now: now, Work: found, Root: root,
		Components: componentsOf(Cache{Components: listing}, key)}
}

// resolvedRequest is req with SE's root and the project resolved, and the cache's default.
func resolvedRequest(w World, req Request) Request {
	req.SE = resolved(req.SE)
	if req.Root != "" {
		req.Root = resolved(req.Root)
	}
	if req.Cache == "" {
		req.Cache = DefaultCache(w.Env)
	}
	req.Cache = expand(req.Cache)
	return req
}

// Check is `se start-check`: the check run now, then every item with its version in use, the
// latest version and whether an update is due; ok false where a read failed.
func Check(ctx context.Context, w World, req Request) ([]string, bool, error) {
	req = resolvedRequest(w, req)
	report := RunCheck(ctx, w, req.SE, req.Root, req.Local, req.Cache, true)
	out, err := Full(report, req.SE, w.Env)
	return out, len(report.Errors()) == 0, err
}

// gitDo runs one git command in dir, its output trimmed; its failure as se_modules.py `git` names it.
func gitDo(ctx context.Context, dir string, args ...string) (string, error) {
	out, err := git.Run(ctx, dir, args...)
	if err != nil {
		detail := err.Error()
		var failed *git.Error
		if errors.As(err, &failed) {
			detail = strings.TrimSpace(failed.Stderr)
		}
		return "", fmt.Errorf("git %s failed in %s: %s", strings.Join(args, " "), dir, detail)
	}
	return strings.TrimSpace(out), nil
}
