// Package vcs is the version control door (C37, DEC-U67); Git is the product behind it. Real drives the git
// program; it is the only code in SE that runs git.
// Fake keeps commits, refs, trailers and bare remotes in memory, over a files fake as its working tree.
package vcs

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
)

// ErrNoRepo: the folder is not a git repository (C13 decides what that means).
var ErrNoRepo = errors.New("no git repository here")

// Real runs git in Dir. Env is added to the process environment (a test sets the author there). It keeps one git
// process for the object reads (kept.go), so it is used by its pointer and closed when SE stops.
type Real struct {
	Dir string
	Env []string
	// Local are the machine-local paths of the modules' owns: (MOD1.5): Git never takes them (C41).
	Local []string
	// Memory is the memory of the process, when it has one: each Real of the same folder shares what git said (shared.go).
	Memory *files.Memory
	// Hurry says that the caller has little time, as a hook of a tool call: r takes what another part knows, and never waits
	// for the git of another part.
	Hurry bool
	alone bool      // a variable that binds git to another repository does not count (Bound)
	kept  kept      // the kept process of the object reads (kept.go)
	once  sync.Once // makes own
	homes string    // where Keep keeps what git says of a repository, when Memory is not there yet
	own   *facts    // what git said of the repository, by facts()
	late  bool      // git did not tell At in time where the repository is
	hooks struct {  // the hooks that r set (SetHooks)
		sync.Mutex
		set map[string]hook
	}
	limit time.Duration // the longest that a read may take, in place of limitOf; 0: none
}

// ErrLate: git did not end in time, and SE ended it.
var ErrLate = errors.New("git did not end in time, so SE ended it")

// limitOf gives the longest that git may take for the command name: a git that never ends would hold the callers that wait
// for the same answer, for as long as the daemon lives. A question that git answers from a few files is quick, also where
// each start of a program is slow; a compare of the working tree, or a read of the history, can take minutes there. 0: no
// limit, for a command that writes, or that waits for a remote or a hook.
func (r *Real) limitOf(name string) time.Duration {
	switch name {
	case "rev-parse", "config", "cat-file", "symbolic-ref":
		return cmp.Or(r.limit, 20*time.Second)
	case "diff", "log", "ls-files", "status", "for-each-ref", "cherry", "merge-base", "merge-tree":
		return cmp.Or(r.limit, 10*time.Minute)
	}
	return 0
}

// within ends the program of c when what the caller does until done takes longer than limit; done says whether it did.
func within(limit time.Duration, c *exec.Cmd) (done func() (late bool)) {
	if limit == 0 {
		return func() bool { return false }
	}
	t := time.AfterFunc(limit, func() { _ = c.Process.Kill() })
	return func() bool { return !t.Stop() }
}

// Bound are the variables that bind git to one repository, or to the call that set them (git rev-parse
// --local-env-vars). git gives them to its hooks. A program that serves many repositories must not keep them.
func Bound() []string {
	return []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY",
		"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_PREFIX", "GIT_GRAFT_FILE", "GIT_SHALLOW_FILE", "GIT_CONFIG_PARAMETERS"}
}

// The folders of this door in the temp folder: a copy of the index, and a commit of a remote.
const (
	indexTemp = "se-index-"
	showTemp  = "se-show-"
)

// Sweep removes the folders of this door in the temp folder that are older than an hour: a program that was ended
// during a call left them.
func Sweep(now time.Time) {
	for _, name := range []string{indexTemp, showTemp} {
		dirs, _ := filepath.Glob(filepath.Join(os.TempDir(), name+"*"))
		for _, d := range dirs {
			if st, err := os.Stat(d); err == nil && now.Sub(st.ModTime()) > time.Hour {
				_ = os.RemoveAll(d)
			}
		}
	}
}

func (r *Real) git(stdin string, args ...string) (string, error) {
	return r.gitWith(nil, stdin, args...)
}

// causeFirst gives git's error text without its warnings of line ends, where it says more: with core.autocrlf, as Git
// for Windows sets it, one stands for each file before the cause.
func causeFirst(text string) string {
	ls := slices.DeleteFunc(strings.Split(text, "\n"), func(l string) bool {
		return strings.HasPrefix(l, "warning: ") && strings.Contains(l, " will be replaced by ")
	})
	if rest := strings.TrimSpace(strings.Join(ls, "\n")); rest != "" {
		return rest
	}
	return text
}

// settings are the settings that each git command of SE gets. Those of the person or of the repository change what git
// writes and what it takes, and SE reads the one and gives the other: they do not count here.
func settings() []string {
	return []string{
		"color.ui=false",             // no pager: git starts one for a terminal only
		"color.transport=false",      // of a refused push: color.ui does not reach it
		"log.showSignature=false",    // it writes what gpg says before each commit
		"log.showRoot=true",          // the files of the first commit
		"diff.orderFile=/dev/null",   // so on Windows, too
		"diff.autoRefreshIndex=true", // else a file that was only touched is a change
		"status.showUntrackedFiles=normal",
		"trailer.separators=:",
		"i18n.logOutputEncoding=UTF-8", "i18n.commitEncoding=UTF-8",
		"commit.cleanup=whitespace", // a line that begins with # stays
		"merge.log=false",           // it writes a list after the trailers, which then are none
		// Git tidies the repository after its own commands of the person. After SE's it would start two programs each time.
		"maintenance.auto=false", "gc.auto=0",
	}
}

// quiet are more settings for a command that reads the working tree: git writes the index again then, and starts no
// program that the repository names. The clean filters of the person stay: without them each of their files is changed.
func quiet() []string { return []string{"core.fsmonitor=false", "core.hooksPath=/dev/null"} }

// command is the git program with the settings and the language that SE reads, and with env more in the environment. at
// are the flags that name the repository; args begins with the name of the command.
func (r *Real) command(env, at []string, args ...string) *exec.Cmd {
	set := settings()
	if slices.Contains([]string{"cat-file", "diff", "ls-files", "status", "update-index"}, args[0]) {
		set = append(set, quiet()...)
	}
	for _, s := range set {
		at = append(at, "-c", s)
	}
	c := exec.Command("git", append(at, args...)...)
	here := c.Environ()
	if r.alone {
		here = slices.DeleteFunc(here, func(kv string) bool {
			name, _, _ := strings.Cut(kv, "=")
			return slices.Contains(Bound(), name)
		})
	}
	if args[0] == "push" { // SE has checked what it pushes: the hook pre-push lets it pass (PS3.3)
		env = append(slices.Clone(env), "SE_PUSH=1")
	}
	// SE knows a refusal by its words, and SE's own Git is no act of the agent whose shell SE runs in (SetHooks).
	c.Env = slices.Concat(here, []string{"LANGUAGE=C"}, r.Env, env, []string{AgentVar + "="})
	return c
}

// gitWith is git with more variables of the environment for this one call.
func (r *Real) gitWith(env []string, stdin string, args ...string) (string, error) {
	return r.gitAt(env, nil, stdin, args...)
}

// gitAt is gitWith with more flags before the name of the command.
func (r *Real) gitAt(env, at []string, stdin string, args ...string) (string, error) {
	return r.gitTo(&capped{}, env, at, stdin, args...)
}

// gitTo is gitAt with the buffer o for what git writes.
func (r *Real) gitTo(o *capped, env, at []string, stdin string, args ...string) (string, error) {
	c := r.command(env, append([]string{"-C", r.Dir}, at...), args...)
	c.Stdin = strings.NewReader(stdin)
	var e bytes.Buffer
	c.Stdout, c.Stderr = o, &e
	limit := r.limitOf(args[0])
	if limit > 0 { // else what git itself started holds the caller
		c.WaitDelay = time.Second
	}
	err := c.Start()
	if err == nil {
		late := within(limit, c)
		if err = c.Wait(); late() {
			return "", fmt.Errorf("git %s: %w", args[0], ErrLate)
		}
	}
	if err != nil {
		msg := causeFirst(strings.TrimSpace(e.String()))
		if strings.Contains(msg, "not a git repository") {
			return "", ErrNoRepo
		}
		if msg == "" {
			msg = strings.TrimSpace(o.String())
		}
		if msg == "" { // the exit code alone is the answer, as of merge-base
			return o.String(), err
		}
		return o.String(), errors.New(msg)
	}
	return o.String(), nil
}

// run runs git as git does and gives its error only.
func (r *Real) run(stdin string, args ...string) error {
	_, err := r.git(stdin, args...)
	return err
}

// None says that there is no repository to ask, or no git on the machine: such an error is an answer, and any other is none.
func None(err error) bool { return errors.Is(err, ErrNoRepo) || errors.Is(err, exec.ErrNotFound) }

// saysNo says whether git ended with 1 and no word: there is none, as of merge-base and of grep.
func saysNo(err error) bool {
	e := (*exec.ExitError)(nil)
	return errors.As(err, &e) && e.ExitCode() == 1
}

// Top gives the folder in which r works: for one of At, the top folder.
func (r *Real) Top() string { return r.Dir }

// Top gives the top folder of the work tree that holds the folder dir, or dir when none does (C13: foreign).
func Top(dir string) string {
	return At(dir).Dir
}

// Known says whether git told At where the repository is, or that there is none: false when it did not in time.
func (r *Real) Known() bool { return !r.late }

// Line is the line of git's message that says what happened, as SE answers in one line (C43): for a refused push
// the remote's reason (C37), its first "remote:" line or else its "! [rejected]" line; for anything else the first
// line that is not blank, a hint, a warning or the "To <url>" line of a push, with the first name of a list below it.
// The module's errors keep git's text.
func Line(err error) string {
	ls := lines(err.Error())
	for _, prefix := range []string{"remote: ", "! ["} {
		for _, l := range ls {
			if strings.HasPrefix(l, prefix) {
				return l
			}
		}
	}
	for i, l := range ls {
		if !strings.HasPrefix(l, "hint:") && !strings.HasPrefix(l, "warning:") && !strings.HasPrefix(l, "To ") {
			if strings.HasSuffix(l, ":") && i+1 < len(ls) { // the names stand below it
				l += " " + ls[i+1]
			}
			return l
		}
	}
	if len(ls) > 0 {
		return ls[0]
	}
	return ""
}

var (
	// breaks are the characters that end a line for a reader of a commit.
	breaks = regexp.MustCompile(`[\r\n\v\f\x{85}\x{2028}\x{2029}]+`)
	// ownLine is a line of a text that Git would read as a record of SE.
	ownLine = regexp.MustCompile(`(?m)^[ \t]*SE-[A-Za-z-]+[ \t]*:`)
)

// Message joins a message and its trailers, in their order, the way both modules write them. Only the trailers become records
// of SE. A value is one line, and a line of the message that looks like a record is quoted: else a reason with a line
// break would write a trailer of its own, such as a yes that nobody gave.
func Message(message string, trailers sio.Trailers) string {
	msg := ownLine.ReplaceAllString(strings.TrimSpace(message), "> $0")
	if len(trailers) == 0 {
		return msg
	}
	var b strings.Builder
	b.WriteString(msg + "\n")
	for _, t := range trailers {
		fmt.Fprintf(&b, "\n%s: %s", t.Key, strings.TrimSpace(breaks.ReplaceAllString(t.Value, " ")))
	}
	return b.String()
}

// all is the pathspec of the whole working tree but the local paths (C41).
func (r *Real) all() []string { return r.pathspec([]string{"."}) }

// pathspec is the pathspec of the paths but the local paths (C41), after "--". A local path is excluded only when
// a folder of the paths holds it: with any exclude, git adds no file of a new folder that is named by itself.
func (r *Real) pathspec(paths []string) []string {
	out := []string{"--"}
	for _, p := range paths {
		if !files.IsLocal(r.Local, p) {
			out = append(out, p)
		}
	}
	if len(out) == 1 {
		return nil
	}
	for _, l := range r.Local {
		if slices.ContainsFunc(out[1:], func(p string) bool {
			d := strings.TrimSuffix(path.Clean(p), "/") + "/"
			return p == "." || strings.HasPrefix(l, d)
		}) {
			out = append(out, ":(exclude)"+l)
		}
	}
	return out
}

// Commit adds the named paths (new, changed and deleted files) and commits them alone ("git commit --only"):
// what else is staged stays staged and uncommitted.
func (r *Real) Commit(message string, trailers sio.Trailers, paths []string) (string, error) {
	spec := r.pathspec(paths)
	st := ""
	if spec != nil {
		var err error
		if st, err = r.git("", append([]string{"status", "--porcelain"}, spec...)...); err != nil {
			return "", err
		}
	}
	if strings.TrimSpace(st) == "" {
		return "", errors.New("nothing to commit, working tree clean")
	}
	there, err := r.git("", append([]string{"ls-files", "-z", "--cached", "--others", "--exclude-standard"}, spec...)...)
	if err != nil {
		return "", err
	}
	fs := names(there)
	// a deletion that is staged leaves nothing to add, and git add refuses a path that is nowhere
	add := r.pathspec(slices.DeleteFunc(slices.Clone(paths), func(p string) bool {
		p = path.Clean(p)
		return p != "." && !slices.ContainsFunc(fs, func(f string) bool { return f == p || strings.HasPrefix(f, p+"/") })
	}))
	if add != nil { // git add -A with no path takes the whole tree
		if _, err := r.git("", append([]string{"add", "-A"}, add...)...); err != nil {
			return "", err
		}
	}
	if _, err := r.git(Message(message, trailers), append([]string{"commit", "-q", "-F", "-"}, spec...)...); err != nil {
		return "", err
	}
	return r.id("HEAD")
}

// CommitEmpty commits nothing but the message ("git commit --allow-empty --only" with no paths).
func (r *Real) CommitEmpty(message string, trailers sio.Trailers) (string, error) {
	if _, err := r.git(Message(message, trailers), "commit", "-q", "--allow-empty", "--only", "-F", "-"); err != nil {
		return "", err
	}
	return r.id("HEAD")
}

// format is the log format of a commit: id, date, author, message and trailers, each closed by \x1f.
const format = "%H%x1f%aI%x1f%an <%ae>%x1f%B%x1f%(trailers:only,unfold)%x1f"

// recordAt is where git log begins a commit: a message can hold these marks too, and then no ID stands between them.
var recordAt = regexp.MustCompile("(?:^|[\\n\\x00])\\x1e(?:[0-9a-f]{64}|[0-9a-f]{40})\\x1f")

// recordsOf cuts an answer of git log whose commits each begin with \x1e.
func recordsOf(out string) (rs []string) {
	at := recordAt.FindAllStringIndex(out, -1)
	for i, a := range at {
		end := len(out)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		rs = append(rs, out[a[0]+strings.IndexByte(out[a[0]:], '\x1e')+1:end])
	}
	return rs
}

// fieldsOf cuts a commit of format at \x1f: the message is what stands between the first three fields and the last two.
func fieldsOf(part string) []string {
	f := strings.Split(part, "\x1f")
	if n := len(f); n > 6 {
		f = []string{f[0], f[1], f[2], strings.Join(f[3:n-2], "\x1f"), f[n-2], f[n-1]}
	}
	return f
}

// commitOf reads the fields of format, the id first.
func commitOf(f []string) (sio.Commit, error) {
	date, err := time.Parse(time.RFC3339, f[1])
	if err != nil {
		return sio.Commit{}, err
	}
	return sio.Commit{ID: strings.TrimSpace(f[0]), Date: date, Author: f[2], Message: strings.TrimSpace(f[3]),
		Trailers: trailers(f[4])}, nil
}

func (r *Real) Log(ref string) ([]sio.Commit, error) { return r.LogSince(ref, time.Time{}) }

// LogSince gives the commits of ref made at since or later (git log --since).
func (r *Real) LogSince(ref string, since time.Time) ([]sio.Commit, error) {
	if ref == "" {
		ref = "HEAD"
	}
	args := []string{"log", "--format=%x1e" + format, "--raw", "--no-abbrev", "--no-renames", "-z"}
	if !since.IsZero() {
		args = append(args, "--since="+since.UTC().Format(time.RFC3339))
	}
	cs, err := r.commits(ref, args...)
	if err != nil {
		return nil, err
	}
	cuts, err := r.cuts()
	for i := range cs {
		cs[i].Cut = cuts[cs[i].ID]
	}
	return cs, err
}

// Newest: see sio.VersionControl. One git log -<n>, which reads no tree.
func (r *Real) Newest(ref string, n int) ([]sio.Commit, error) {
	if _, err := r.tip(ref); errors.Is(err, errMissing) {
		return nil, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	cs, err := r.commits(ref, "log", "-"+strconv.Itoa(n), "--format=%x1e"+format, "-z")
	if err != nil {
		return nil, noCommit(ref, err)
	}
	return cs, nil
}

// commits gives the commits of ref that the git log command args names: each starts with \x1e, has the fields of format,
// and then the names of its files, if the command asks for them.
func (r *Real) commits(ref string, args ...string) ([]sio.Commit, error) {
	out, err := r.history(ref, args...)
	if err != nil {
		return nil, err
	}
	var cs []sio.Commit
	for _, part := range recordsOf(out) {
		f := fieldsOf(part)
		if len(f) < 6 {
			continue
		}
		c, err := commitOf(f)
		if err != nil {
			return nil, err
		}
		ns := names(f[5])
		for i := 0; i+1 < len(ns); i += 2 { // ":100644 100644 <was> <is> M", then the name; a line break comes before the first
			m := strings.Fields(ns[i])
			if len(m) != 5 {
				return nil, fmt.Errorf("git log gave %q, no change of a file", ns[i])
			}
			c.Files = append(c.Files, ns[i+1])
			if c.Texts == nil {
				c.Texts = map[string]sio.Text{}
			}
			c.Texts[ns[i+1]] = sio.Text{Was: blob(m[2]), Is: blob(m[3])}
		}
		sort.Strings(c.Files)
		cs = append(cs, c)
	}
	return cs, nil
}

// blob gives the ID of a text as git log --raw names it: zeros alone are no file.
func blob(id string) string {
	if strings.Trim(id, "0") == "" {
		return ""
	}
	return id
}

// Meet: see sio.VersionControl. No program starts for a commit with itself or with its parent, and one git merge-base for others.
// A full ID is the one of a commit: Git is asked for it only when it has no answer, and when both are the same one.
func (r *Real) Meet(a, b string) (string, error) {
	named := func(ref string) (string, error) {
		if isID(ref) {
			return ref, nil
		}
		return r.Tip(ref)
	}
	x, err := named(a)
	if err != nil {
		return "", err
	}
	y, err := named(b)
	if err == nil && x == y && isID(a) && isID(b) { // nobody has read that it is there
		return r.Tip(x)
	}
	if err != nil || x == y {
		return x, err
	}
	ids, err := r.bases(x, y)
	if err != nil {
		for _, id := range []string{x, y} {
			if _, gone := r.Tip(id); gone != nil {
				return "", gone
			}
		}
		return "", err
	}
	if len(ids) == 0 {
		return "", fmt.Errorf("%s and %s: %w", a, b, sio.ErrNotFound)
	}
	return ids[0], nil
}

// childOf says whether the commit id has the parent up, as the commit itself says. Where it does not read, nobody knows.
func (r *Real) childOf(id, up string) bool {
	_, _, b, err := r.ask("contents", id)
	head, _, _ := strings.Cut(string(b), "\n\n")
	return err == nil && slices.Contains(strings.Split(head, "\n"), "parent "+up)
}

// bases gives the newest commits that all of ids go on from, the best one first; none where they share none. An answer is kept, so
// that the next act of a day reads no commit again: it changes only with the history that Git shows (seen).
func (r *Real) bases(ids ...string) ([]string, error) {
	cut, err := r.seen()
	if err != nil {
		return nil, err
	}
	if len(ids) == 2 { // for two the order says nothing, and for more it does
		ids = slices.Sorted(slices.Values(ids))
	}
	none := errors.New("they share none")
	said, err := r.remembered(asking([]string{"merge-base"}, strings.Join(ids, " "), cut, nil), func() (string, error) {
		switch {
		case len(ids) == 2 && r.childOf(ids[1], ids[0]):
			return ids[0], nil
		case len(ids) == 2 && r.childOf(ids[0], ids[1]):
			return ids[1], nil
		}
		said, err := r.git("", append([]string{"merge-base", "--all"}, ids...)...)
		if saysNo(err) { // a git that another program ended can say the same, so this answer is not kept
			return "", none
		}
		return said, err
	})
	if errors.Is(err, none) {
		return nil, nil
	}
	return strings.Fields(said), err
}

// Trailed: see sio.VersionControl. One git log, which reads the commits and no tree; --boundary adds the commits that a
// range builds on, each with the mark "-", and a commit with no parent is where a history begins.
func (r *Real) Trailed(ref, key string) (cs []sio.Commit, from []string, err error) {
	args := []string{"log", "--boundary", "--format=%m%H%x1f%P%x1f%aI%x1f%(trailers:only,unfold)%x1e"}
	if out, ok := r.within(ref, args); ok {
		if cs, from, err = trailed(out, ref, key); err == nil && len(cs) < 2 && len(from) < 2 { // their order is git's
			return cs, from, nil
		}
	}
	out, err := r.history(ref, args...)
	if err != nil {
		return nil, nil, err
	}
	return trailed(out, ref, key)
}

// within gives the answer of git for the range ref, "<a>..<b>", from its answer for the whole history of b, when that is
// known and holds a. The commits of the range are in the order of that answer, and the ones that it builds on come last.
func (r *Real) within(ref string, args []string) (string, bool) {
	ids, err := r.fixed(ref)
	a, b, isRange := strings.Cut(ids, "..")
	if err != nil || !isRange || a == b {
		return "", false
	}
	cut, err := r.seen()
	if err != nil {
		return "", false
	}
	all, ok := r.facts().answered(asking(args, b, cut, []string{"--"}))
	if !ok {
		return "", false
	}
	parts, line, parents := strings.Split(all, "\x1e"), map[string]string{}, map[string][]string{}
	for _, part := range parts {
		if f := rangeFields(part); f != nil {
			line[f[0][1:]], parents[f[0][1:]] = part, strings.Fields(f[1])
		}
	}
	if line[a] == "" {
		return "", false
	}
	behind := map[string]bool{} // a, and what it builds on
	for next := []string{a}; len(next) > 0; {
		id := next[len(next)-1]
		if next = next[:len(next)-1]; !behind[id] {
			behind[id], next = true, append(next, parents[id]...)
		}
	}
	var out, edge []string
	for _, part := range parts {
		f := rangeFields(part)
		if f == nil || behind[f[0][1:]] {
			continue
		}
		out = append(out, part)
		for _, p := range parents[f[0][1:]] {
			if behind[p] && !slices.Contains(edge, p) {
				edge = append(edge, p)
				if line[p] == "" { // a shallow clone names it, and does not have it
					return "", false
				}
			}
		}
	}
	for _, p := range edge {
		out = append(out, "-"+strings.TrimSpace(line[p])[1:])
	}
	return strings.Join(out, "\x1e"), true
}

// rangeFields gives the fields of one commit of the answer for Trailed: its mark and ID first; nil for what is no commit, such as the rest of
// a trailer that holds \x1e.
func rangeFields(part string) []string {
	f := strings.Split(strings.TrimSpace(part), "\x1f")
	if len(f) < 4 || f[0] == "" || !isID(f[0][1:]) {
		return nil
	}
	return f
}

// trailed reads the answer out of git for Trailed.
func trailed(out, ref, key string) (cs []sio.Commit, from []string, err error) {
	oldest := ""
	for _, part := range strings.Split(out, "\x1e") {
		f := rangeFields(part)
		if f == nil {
			continue
		}
		id, outside := f[0][1:], f[0][0] == '-'
		if outside || f[1] == "" { // the range goes on from it, or a history begins in it
			from = append(from, id)
		}
		if outside {
			continue
		}
		oldest = id
		if c := (sio.Commit{ID: id, Trailers: trailers(f[3])}); c.Trailers.Get(key) != "" {
			if c.Date, err = time.Parse(time.RFC3339, f[2]); err != nil {
				return nil, nil, err
			}
			cs = append(cs, c)
		}
	}
	if !strings.Contains(ref, "..") && oldest != "" {
		from = []string{oldest}
	}
	return cs, from, nil
}

// Head gives the newest commit of ref, with no file list: one git log -1 (VC1.5). While ref names the commit of the last
// call, or a branch that is not there, no process starts.
func (r *Real) Head(ref string) (sio.Commit, error) {
	if ref == "" {
		ref = "HEAD"
	}
	k := r.facts()
	id, err := r.tip(ref)
	if errors.Is(err, errMissing) {
		return sio.Commit{}, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	k.mu.Lock()
	last, was := k.heads[ref]
	k.mu.Unlock()
	if err != nil && was {
		id, err = r.id(ref)
	}
	if err == nil {
		if last.ID == id {
			return last, nil
		}
		return shared(r, "head "+id, func() (sio.Commit, error) {
			c, ok := k.headOf(id)
			if !ok {
				return r.head(ref, id)
			}
			k.mu.Lock()
			defer k.mu.Unlock()
			k.heads[ref] = c
			return c, nil
		})
	}
	return r.head(ref, ref)
}

// Tip: see sio.VersionControl.
func (r *Real) Tip(ref string) (string, error) {
	if ref == "" {
		ref = "HEAD"
	}
	id, err := r.id(ref)
	if errors.Is(err, errMissing) || errors.Is(err, ErrNoRepo) {
		return "", fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	return id, err
}

// head asks git for the commit that at names, and keeps it for ref.
func (r *Real) head(ref, at string) (sio.Commit, error) {
	if isID(at) {
		if o, err := r.object(at); err == nil && o.sure {
			o.Trailers = slices.Clone(o.Trailers)
			k := r.facts()
			k.mu.Lock()
			defer k.mu.Unlock()
			k.heads[ref] = o.Commit
			return o.Commit, nil
		}
	}
	out, err := r.said(at, []string{"log", "-1", "--format=" + format}, []string{"--"})
	if err != nil {
		return sio.Commit{}, noCommit(ref, err)
	}
	f := fieldsOf(out)
	if len(f) < 5 {
		return sio.Commit{}, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	c, err := commitOf(f)
	if err == nil {
		k := r.facts()
		k.mu.Lock()
		defer k.mu.Unlock()
		k.heads[ref] = c
	}
	return c, err
}

// noCommit gives ErrNotFound for the error of a git log that says that ref has no commit; any other error stays.
func noCommit(ref string, err error) error {
	if s := err.Error(); errors.Is(err, ErrNoRepo) || strings.Contains(s, "unknown revision") || strings.Contains(s, "bad revision") ||
		strings.Contains(s, "ambiguous argument") || strings.Contains(s, "does not have any commits") {
		return fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	return err
}

// trailers reads "Key: value" lines, in their order.
func trailers(s string) sio.Trailers {
	var out sio.Trailers
	for _, l := range strings.Split(s, "\n") {
		if k, v, ok := strings.Cut(l, ": "); ok && k != "" && !strings.ContainsAny(k, " \t") {
			out = append(out, sio.Trailer{Key: k, Value: strings.TrimSpace(v)})
		}
	}
	return out
}

// index gives the path of the index of this working tree; git refuses with no repository, or one of another user.
func (r *Real) index() (string, error) {
	h, err := r.where()
	if err != nil {
		return "", err
	}
	for _, kv := range r.command(nil, nil, "diff").Env { // a hook of git can work on an index of its own
		if p, ok := strings.CutPrefix(kv, "GIT_INDEX_FILE="); ok && p != "" {
			if !filepath.IsAbs(p) {
				p = filepath.Join(cmp.Or(h.top, r.Dir), p)
			}
			return p, nil
		}
	}
	return filepath.Join(h.dir, "index"), nil
}

// ownIndex gives git with a copy of the index, and the end of the copy. git diff writes the index again after an edit,
// also with GIT_OPTIONAL_LOCKS=0, and holds .git/index.lock for it. SE compares in the background, so a git add of the
// person or the agent at that moment would fail. The copy keeps the time of the index: git takes a file for unchanged
// when its entry is older than the index. With no copy (copied is false), git reads the index itself. The variable
// GIT_OPTIONAL_LOCKS=0 is for the git status that git diff starts in each submodule: that one reads the index of the
// submodule, and would write it again.
func (r *Real) ownIndex(index string) (git gitFunc, copied bool, done func()) {
	env, none := []string{"GIT_OPTIONAL_LOCKS=0"}, func() {}
	git = func(stdin string, args ...string) (string, error) { return r.gitWith(env, stdin, args...) }
	st, err := os.Stat(index) // before the read: a write between the two makes the copy older, so git reads more, not less
	if err != nil {
		return git, false, none
	}
	settled, from, at, tried := settledName(index, st), index, st.ModTime(), false
	if fi, err := os.Stat(settled); err == nil && fi.Size() > 0 {
		from, at = settled, fi.ModTime()
	} else if err == nil {
		tried = time.Since(fi.ModTime()) < time.Minute
	}
	b, err := os.ReadFile(from)
	if err != nil {
		return git, false, none
	}
	dir, err := os.MkdirTemp("", indexTemp)
	if err != nil {
		return git, false, none
	}
	done = func() { _ = os.RemoveAll(dir) }
	own := filepath.Join(dir, "index")
	if os.WriteFile(own, b, 0o600) != nil || os.Chtimes(own, at, at) != nil {
		done()
		return git, false, none
	}
	env = append(env, "GIT_INDEX_FILE="+own)
	exact := func(stdin string, args ...string) (string, error) { return r.gitAt(env, trusting(), stdin, args...) }
	if from == settled {
		return exact, true, done
	}
	// the copy must be of a later second than the index
	if now := time.Now(); !tried && now.Sub(at) > 2*time.Second && racy(b, at, now) > racyMost && settle(exact, own, index, settled) {
		return exact, true, done
	}
	return git, true, done
}

func (r *Real) Changed(base string) ([]string, error) {
	index, err := r.index()
	if err != nil {
		return nil, err // git diff itself would compare two files, with no repository
	}
	if from, to, ok := strings.Cut(base, ".."); ok {
		if r.sameTree(from, to) { // such as a merge and the work that it merged
			return nil, nil
		}
		d, err := r.said(base, []string{"diff", "--name-only", "--no-renames", "-z"}, r.all())
		return names(d), err
	}
	u, free := []string(nil), errAsk
	if head, no := r.tip("HEAD"); no == nil {
		n, err := r.look(index) // several parts ask this at the same time
		switch {
		case errors.Is(err, ErrLate):
			return nil, err
		case err == nil && n.sure && r.isHead(base):
			out := slices.Concat(n.changed, n.untracked)
			sort.Strings(out)
			return slices.Compact(out), nil
		case err == nil && n.sure && len(n.changed)+len(n.untracked) == 0:
			// The tree is as in HEAD, so the two commits say it, and what git says of them is kept (said).
			d, err := r.said(base+".."+head, []string{"diff", "--name-only", "--no-renames", "-z"}, r.all())
			if now, no := r.tip("HEAD"); err == nil && no == nil && now == head { // else HEAD moved meanwhile
				out := names(d)
				sort.Strings(out)
				return slices.Compact(out), nil
			}
		}
		u, free = n.untracked, err
	}
	// A new file goes from the untracked ones to the index and to HEAD, and somebody can add it between two starts of git. SE
	// asks in the same order: the untracked files, then the index, and Files after Changed. So no list misses it.
	if free != nil {
		if u, err = r.Untracked(); err != nil {
			return nil, err
		}
	}
	git, copied, done := r.ownIndex(index)
	defer done()
	diff := func() ([]string, error) {
		d, err := git("", append([]string{"diff", "--name-only", "--no-renames", "-z", base}, r.all()...)...)
		ps := names(d)
		sort.Strings(ps)
		return ps, err
	}
	d, err := diff()
	if err != nil {
		return nil, err
	}
	// git diff calls a file gone that the index does not hold. In the copy of the index it is there, so git compares it.
	both := func(p string) bool { _, ok := slices.BinarySearch(d, p); return ok }
	if back := slices.DeleteFunc(slices.Clone(u), func(p string) bool { return !both(p) }); copied && len(back) > 0 {
		in := strings.Join(back, "\x00") + "\x00"
		if _, err := git(in, "update-index", "--add", "--replace", "--info-only", "-z", "--stdin"); err == nil {
			u = slices.DeleteFunc(u, both)
			if d, err = diff(); err != nil {
				return nil, err
			}
		} // a file that git cannot read counts as changed
	}
	out := append(d, u...)
	sort.Strings(out)
	return slices.Compact(out), nil
}

// Tags: an annotated tag names the commit it points to (%(*objectname)), a lightweight one its own object.
func (r *Real) Tags() ([]sio.Tag, error) {
	if h, err := r.where(); err == nil && h.common != "" && h.none("refs/tags", r.read) {
		return nil, nil
	}
	out, err := r.git("", "for-each-ref", "refs/tags", "--format=%(refname:short)%09%(*objectname)%09%(objectname)")
	if err != nil {
		return nil, err
	}
	var tags []sio.Tag
	for _, l := range lines(out) {
		f := strings.Split(l, "\t")
		if len(f) != 3 {
			continue
		}
		id := f[1]
		if id == "" {
			id = f[2]
		}
		tags = append(tags, sio.Tag{Name: f[0], ID: id})
	}
	return tags, nil
}

func (r *Real) Tag(name, message string) error {
	return r.run(message, "tag", "-a", "-F", "-", name)
}

// Untracked: see sio.VersionControl.
func (r *Real) Untracked() ([]string, error) {
	args := []string{"ls-files", "-z", "--others", "--exclude-standard"}
	if _, err := r.tip("HEAD"); errors.Is(err, errMissing) {
		args = append(args, "--cached")
	}
	out, err := r.git("", append(args, r.all()...)...)
	u := names(out)
	sort.Strings(u) // with --cached git gives two lists
	return u, err
}

func (r *Real) Staged() ([]string, error) {
	index, err := r.index()
	if err != nil {
		return nil, err // git diff itself would read its arguments as files, with no repository
	}
	if n, err := r.look(index); err == nil && n.sure || errors.Is(err, ErrLate) {
		return n.staged, err
	}
	d, err := r.git("", append([]string{"diff", "--cached", "--name-only", "--no-renames", "-z"}, r.all()...)...)
	return names(d), err
}

func (r *Real) Unstage(paths []string) error {
	spec := r.pathspec(paths)
	if spec == nil {
		return nil
	}
	_, err := r.git("", append([]string{"reset", "-q"}, spec...)...)
	return err
}

func (r *Real) Unmerged() ([]string, error) {
	if _, err := r.where(); err != nil {
		return nil, err // git diff itself would compare two files, with no repository
	}
	u, err := r.git("", "diff", "--name-only", "-z", "--diff-filter=U")
	return names(u), err
}

// names are the paths of git's -z output: NUL after each, no quotes, every byte as it is (C37 porcelain).
func names(s string) []string {
	var out []string
	for _, n := range strings.Split(s, "\x00") {
		if n != "" && n != "\n" {
			out = append(out, n)
		}
	}
	return out
}

// lines are the lines of s that are not empty.
func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (r *Real) Branch() (string, error) {
	h, err := r.where()
	if err != nil {
		return "", err
	}
	if s, err := h.ref("HEAD", r.read); err == nil {
		if b, ok := strings.CutPrefix(s, "ref: refs/heads/"); ok {
			return b, nil
		} else if isID(s) {
			return "", errors.New("fatal: ref HEAD is not a symbolic ref") // git's words
		}
	}
	b, err := r.git("", "symbolic-ref", "--short", "HEAD")
	return strings.TrimSpace(b), err
}

// Shallow: see sio.VersionControl.
func (r *Real) Shallow() (bool, error) {
	cut, err := r.Cut()
	return cut != "", err
}

// Cut: see sio.VersionControl. Git keeps the commits at which the history is cut in the file shallow: in a linked
// worktree, of the main repository.
func (r *Real) Cut() (string, error) {
	h, err := r.where()
	if err != nil {
		return "", err
	}
	b, err := r.read(filepath.Join(h.common, "shallow"))
	if errors.Is(err, os.ErrNotExist) || err == nil && len(b) == 0 {
		return "", nil
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), err
}

// seen gives a mark of what makes Git show another history than its commits tell: where a shallow clone is cut, the objects
// that others stand for (git replace), and the older file of grafts. "" for a repository with none of them. What Git says of
// an ID stands only as long as the mark does.
func (r *Real) seen() (string, error) {
	h, err := r.where()
	if err != nil {
		return "", err
	}
	var is []string
	add := func(name string, b []byte, err error) error {
		if errors.Is(err, os.ErrNotExist) || err == nil && len(b) == 0 {
			return nil
		}
		is = append(is, name+" "+string(b))
		return err
	}
	for _, name := range []string{"shallow", "info/grafts", "reftable/tables.list"} { // the last one holds the refs, where no files do
		b, err := r.read(filepath.Join(h.common, filepath.FromSlash(name)))
		if err := add(name, b, err); err != nil {
			return "", err
		}
	}
	const replaced = "refs/replace/"
	es, _ := os.ReadDir(filepath.Join(h.common, filepath.FromSlash(replaced)))
	for _, e := range es {
		b, err := r.read(filepath.Join(h.common, filepath.FromSlash(replaced), e.Name()))
		if err := add(replaced+e.Name(), b, err); err != nil {
			return "", err
		}
	}
	packed, err := r.read(filepath.Join(h.common, "packed-refs"))
	if err == nil && bytes.Contains(packed, []byte(replaced)) {
		for line := range bytes.Lines(packed) {
			if bytes.Contains(line, []byte(replaced)) {
				is = append(is, string(line))
			}
		}
	}
	if len(is) == 0 {
		return "", nil
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(is, "\x00")))), nil
}

// DefaultBranch: see sio.VersionControl.
func (r *Real) DefaultBranch() (string, string, error) {
	h, err := r.where()
	if err != nil {
		return "", "", err
	}
	c, err := r.config()
	if err != nil {
		return "", "", err
	}
	exists := func(b string) bool {
		_, err := r.id("refs/heads/" + b)
		return b != "" && err == nil
	}
	const remotes = "refs/remotes/"
	far, err := h.ref(remotes+"origin/HEAD", r.read)
	if errors.Is(err, errAsk) {
		far, err = r.git("", "symbolic-ref", "-q", remotes+"origin/HEAD")
		far = "ref: " + strings.TrimSpace(far)
	}
	branch, init := "", c.get("init.defaultbranch")
	if b, ok := strings.CutPrefix(far, "ref: "+remotes); ok && err == nil {
		branch = strings.TrimPrefix(strings.TrimSpace(b), "origin/")
	} else if exists(init) {
		branch = init
	} else if i := slices.IndexFunc([]string{"main", "master"}, exists); i >= 0 {
		branch = []string{"main", "master"}[i]
	} else {
		return "", "", errors.New("no default branch: no origin/HEAD, no init.defaultBranch, no main or master")
	}
	remote := c.get("branch." + branch + ".remote")
	if rs := c.remotes(); remote == "" && len(rs) == 1 {
		remote = rs[0]
	}
	return branch, remote, nil
}

// PushRemote: see sio.VersionControl.
func (r *Real) PushRemote(b string) (string, error) {
	if _, err := r.where(); err != nil {
		return "", err
	}
	c, err := r.config()
	if err != nil {
		return "", err
	}
	return cmp.Or(c.get("branch."+b+".pushremote"), c.get("remote.pushdefault"), c.get("branch."+b+".remote")), nil
}

// New: see sio.VersionControl.
func (r *Real) New(dir string) (sio.VersionControl, error) {
	if err := folder(dir); err != nil {
		return nil, err
	}
	branch, err := r.git("", "config", "--get", "init.defaultBranch")
	if branch = strings.TrimSpace(branch); err != nil || branch == "" {
		branch = "main"
	}
	if _, err := r.git("", "init", "-q", "-b", branch, dir); err != nil {
		return nil, err
	}
	return r.on(filepath.Join(r.Dir, filepath.FromSlash(dir))), nil
}

// on is the port of the working tree dir, with the settings of r: what git said, and its programs, are of one tree and stay behind.
func (r *Real) on(dir string) *Real { return &Real{Dir: dir, Env: r.Env, Local: r.Local} }

// Init: see sio.VersionControl.
func (r *Real) Init(branch string) error {
	_, err := r.git("", "init", "-q", "-b", branch)
	return err
}

// AddRemote: see sio.VersionControl.
func (r *Real) AddRemote(name, url string) error {
	_, err := r.git("", "remote", "add", name, url)
	return err
}

// RealIdentity is the identity door (sio.Identity) on the git program. Env is added to the process environment.
//
// Dir is the folder whose Git settings count; "" is the working folder of this program.
type RealIdentity struct {
	Dir string
	Env []string
}

// Beside is the port of the folder dir, whose commits have the identity that counts in the folder top: a person can have set it
// for the one project alone. The ignore file and the line ends of the person's own Git do not count there: a commit takes each
// file as it is.
func Beside(top, dir string) *Real {
	r := &Real{Dir: dir, Env: []string{"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=core.autocrlf", "GIT_CONFIG_VALUE_0=false",
		"GIT_CONFIG_KEY_1=core.excludesFile", "GIT_CONFIG_VALUE_1=" + filepath.ToSlash(filepath.Join(dir, ".git", "no-ignore-file"))}}
	if name, mail, err := (RealIdentity{Dir: top}).Identity(); err == nil && name != "" {
		r.Env = append(r.Env, "GIT_AUTHOR_NAME="+name, "GIT_AUTHOR_EMAIL="+mail, "GIT_COMMITTER_NAME="+name, "GIT_COMMITTER_EMAIL="+mail)
	}
	return r
}

// Identity: see sio.Identity. `git var GIT_AUTHOR_IDENT` gives the identity a commit takes, from the settings or the
// variables: "Name <email> <time> <zone>". A Git with none fails with "Author identity unknown" or cannot
// auto-detect an email.
func (r RealIdentity) Identity() (string, string, error) {
	out, err := (&Real{Dir: cmp.Or(r.Dir, "."), Env: r.Env}).git("", "var", "GIT_AUTHOR_IDENT")
	if err != nil {
		if sio.NoIdentity(err.Error()) {
			return "", "", nil
		}
		return "", "", err
	}
	name, rest, ok := strings.Cut(strings.TrimSpace(out), " <")
	email, _, ok2 := strings.Cut(rest, ">")
	if !ok || !ok2 {
		return "", "", fmt.Errorf("git var GIT_AUTHOR_IDENT: cannot read %q", out)
	}
	return name, email, nil
}

// SetIdentity: see sio.Identity.
func (r RealIdentity) SetIdentity(name, email string) error {
	g := &Real{Dir: ".", Env: r.Env}
	if _, err := g.git("", "config", "--global", "user.name", name); err != nil {
		return err
	}
	_, err := g.git("", "config", "--global", "user.email", email)
	return err
}

// folder checks that dir names a folder below the working folder.
func folder(dir string) error {
	q := path.Clean(strings.ReplaceAll(dir, "\\", "/"))
	if path.IsAbs(q) || q == "." || q == ".." || strings.HasPrefix(q, "../") || filepath.IsAbs(dir) {
		return &sio.Refused{Msg: dir + " is not a folder below the working folder"}
	}
	return nil
}

// aside is the name of the entry that Stash makes: the working trees of a repository share one list, so it names the tree.
func (r *Real) aside() string { return "se: put aside in " + r.Dir }

// Stash: see sio.VersionControl. git stash push makes no entry when there is no change.
func (r *Real) Stash() error {
	return r.run("", append([]string{"stash", "push", "-q", "-m", r.aside()}, r.all()...)...)
}

// Unstash: see sio.VersionControl. --index gives back what was staged as staged. ErrNotFound: nothing is put aside. Any
// other error names the entry, which stays.
func (r *Real) Unstash() error {
	out, err := r.git("", "stash", "list", "-z", "--no-show-signature", "--format=%gd %gs")
	if err != nil {
		return err
	}
	for _, l := range names(out) {
		entry, name, _ := strings.Cut(l, " ")
		if !strings.HasSuffix(name, ": "+r.aside()) {
			continue
		}
		if err := r.run("", "stash", "pop", "-q", "--index", entry); err != nil {
			return fmt.Errorf("%s holds the changes: %w", entry, err)
		}
		return nil
	}
	return fmt.Errorf("no stash entry %q: %w", r.aside(), sio.ErrNotFound)
}

// Remotes: see sio.VersionControl. The settings name them; the first URL is the one of a fetch.
func (r *Real) Remotes() ([]sio.Remote, error) {
	c, err := r.config()
	if err != nil {
		return nil, err
	}
	rs := []sio.Remote{}
	for _, n := range c.remotes() {
		if urls := c.values["remote."+n+".url"]; len(urls) > 0 {
			rs = append(rs, sio.Remote{Name: n, URL: c.instead(urls[0])})
		}
	}
	return rs, nil
}

// Fetch: see sio.VersionControl.
func (r *Real) Fetch(remote, branch string) error {
	// Most of the time nobody pushed meanwhile. One question tells, and a fetch starts one or two programs more.
	if here, err := r.tip("refs/remotes/" + remote + "/" + branch); err == nil {
		out, err := r.git("", "ls-remote", remote, "refs/heads/"+branch)
		if id, name, _ := strings.Cut(strings.TrimSpace(out), "\t"); err == nil && id == here && name == "refs/heads/"+branch {
			return nil
		}
	}
	_, err := r.git("", "fetch", "-q", "--no-tags", remote, "+refs/heads/"+branch+":refs/remotes/"+remote+"/"+branch)
	if err != nil && strings.Contains(err.Error(), "couldn't find remote ref") {
		return fmt.Errorf("%w: %w", err, sio.ErrNotFound)
	}
	return err
}

func (r *Real) CheckoutNew(branch string) error {
	return r.run("", "checkout", "-q", "-b", branch)
}

func (r *Real) Checkout(ref string) error {
	return r.run("", "checkout", "-q", ref)
}

// Merge answers the conflicting paths of a merge that stops on a conflict, and undoes it.
func (r *Real) Merge(ref, message string, trailers sio.Trailers) (string, []string, error) {
	before, err := r.id("HEAD")
	if err != nil {
		return "", nil, err
	}
	if _, err := r.git("", "merge", "-q", "--no-ff", "--no-edit", "-m", Message(message, trailers), ref); err != nil {
		conflicts, _ := r.Unmerged()
		if len(conflicts) == 0 {
			return "", nil, err
		}
		if _, err := r.git("", "merge", "--abort"); err != nil {
			return "", nil, err
		}
		return "", conflicts, nil
	}
	id, err := r.id("HEAD")
	if err == nil && id == before {
		err = errors.New("already up to date")
	}
	return id, nil, err
}

// FastForward: see sio.VersionControl. When another working tree has the branch checked out, its files move too. A tree
// with changes that are not committed holds the branch, also when there is nothing to move: sio.Refused.
func (r *Real) FastForward(branch, id string) error {
	if b, _ := r.Branch(); b == branch {
		return fmt.Errorf("fatal: %s is checked out", branch)
	}
	other, err := r.treeOn(branch)
	if err != nil {
		return err
	}
	if other != nil {
		changed, err := other.git("", "status", "--porcelain", "-z", "--untracked-files=no")
		if err != nil {
			return err
		}
		if changed != "" {
			return &sio.Refused{Msg: branch + " is checked out in " + other.Dir + ", with changes that are not committed"}
		}
		if err := other.run("", "merge", "-q", "--ff-only", id); err != nil { // an untracked file is in the way
			return &sio.Refused{Msg: branch + " is checked out in " + other.Dir + ", which cannot move: " + Line(err)}
		}
		return nil
	}
	old, err := r.id("refs/heads/" + branch)
	switch {
	case err != nil: // a missing branch starts at id
		return r.run("", "update-ref", "refs/heads/"+branch, id, "")
	case old == id: // it is there
		return nil
	}
	if !r.parent(old, id) { // the merge of a push has the old commit as a parent
		_, err = r.git("", "merge-base", "--is-ancestor", old, id)
	} else {
		err = nil
	}
	if err != nil {
		return fmt.Errorf("not a fast-forward: %s is not an ancestor of %s", branch, id)
	}
	return r.run("", "update-ref", "refs/heads/"+branch, id, old)
}

// treeOn gives the other working tree that has the branch checked out; nil: none, or one whose folder is gone.
func (r *Real) treeOn(branch string) (*Real, error) {
	if h, err := r.where(); err != nil {
		return nil, err
	} else if _, err := os.Stat(filepath.Join(h.common, "worktrees")); errors.Is(err, os.ErrNotExist) {
		return nil, nil // Git keeps a folder there for each working tree but the first
	}
	out, err := r.git("", "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	for _, tree := range strings.Split(out, "\n\n") {
		ls := lines(tree)
		if len(ls) > 0 && slices.Contains(ls, "branch refs/heads/"+branch) &&
			!slices.ContainsFunc(ls, func(l string) bool { return strings.HasPrefix(l, "prunable") }) {
			return r.on(filepath.FromSlash(strings.TrimPrefix(ls[0], "worktree "))), nil
		}
	}
	return nil, nil
}

func (r *Real) BranchDelete(name string) error {
	return r.run("", "branch", "-q", "-D", name)
}

func (r *Real) Branches() ([]string, error) {
	out, err := r.git("", "for-each-ref", "--format=%(refname:short)", "--sort=refname", "refs/heads/")
	return lines(out), err
}

// Tips: see sio.VersionControl.
func (r *Real) Tips() (map[string]string, error) {
	out, err := r.git("", "for-each-ref", "--format=%(objectname) %(refname:short)", "refs/heads/")
	tips := map[string]string{}
	for _, l := range lines(out) {
		if id, b, ok := strings.Cut(l, " "); ok {
			tips[b] = id
		}
	}
	return tips, err
}

func (r *Real) Unpushed(base, branch string) ([]string, error) {
	out, err := r.git("", "cherry", base, branch)
	var ids []string
	for _, l := range lines(out) {
		if id, ok := strings.CutPrefix(l, "+ "); ok {
			ids = append(ids, id)
		}
	}
	return ids, err
}

// RemoteTags: see sio.VersionControl. An annotated tag is listed twice, the second time peeled (<tag>^{}): the
// peeled line names the commit and wins.
func (r *Real) RemoteTags(url string) ([]sio.Tag, error) {
	out, err := r.git("", "ls-remote", "--tags", "--", url)
	if err != nil {
		return nil, err
	}
	ids := map[string]string{}
	peeled := map[string]bool{}
	for _, l := range lines(out) {
		id, ref, ok := strings.Cut(l, "\t")
		name, isTag := strings.CutPrefix(ref, "refs/tags/")
		if !ok || !isTag {
			continue
		}
		if n, p := strings.CutSuffix(name, "^{}"); p {
			ids[n], peeled[n] = id, true
		} else if !peeled[name] {
			ids[name] = id
		}
	}
	return tagList(ids, []sio.Tag{}), nil
}

// ShowRemote: see sio.VersionControl. It fetches the one commit into a repository in the temp folder, reads the file
// there, and removes it: this repository gets no object, no ref and no shallow mark, also when a hook of git calls. It is
// not bare: git may be told to take no bare one (safe.bareRepository).
func (r *Real) ShowRemote(url, tag, p string) ([]byte, error) {
	if !filepath.IsAbs(url) && !strings.Contains(url, ":") { // a relative path is a path from this repository
		url = filepath.Join(r.Dir, url)
	}
	tmp, err := os.MkdirTemp("", showTemp)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	top, t := &Real{Dir: tmp, Env: r.Env, alone: true}, &Real{Env: r.Env, alone: true}
	for _, format := range []string{"sha1", "sha256"} { // git fetches only between two repositories of one format
		if _, err := top.git("", "init", "-q", "--object-format="+format, format); err != nil {
			return nil, err
		}
		t.Dir = filepath.Join(tmp, format)
		if _, err = t.git("", "fetch", "-q", "--depth", "1", "--no-tags", "--", url, "refs/tags/"+tag); err == nil ||
			!strings.Contains(err.Error(), "mismatched algorithms") {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	out, err := t.git("", "cat-file", "blob", "FETCH_HEAD:"+path.Clean(p))
	if err != nil {
		return nil, sio.ErrNotFound
	}
	return []byte(out), nil
}

// Tracked: see sio.VersionControl.
func (r *Real) Tracked(p string) (bool, error) {
	out, err := r.git("", "ls-files", "--", p)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}
