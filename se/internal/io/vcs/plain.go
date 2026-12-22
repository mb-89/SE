package vcs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files"
)

// This file answers from Git's own files what needs no git program: where the repository is, the branch, the commit of a
// ref, and the settings. On a machine where each program start is slow, a hook must not wait for one. Git says once where
// the repository is and whether this person may use it, and what files hold the settings; SE reads the files from then on.
// What these files do not say plainly, git answers (errAsk).

// home is where Git keeps the repository of a folder, as git says it.
type home struct {
	top    string // the top folder of the working tree; "" for a bare repository
	dir    string // the files of this working tree: HEAD, the index
	common string // the files that all working trees share: the refs, the settings
	at     place  // the folder asked for, when git answered
	tree   place  // the top folder, when git answered
}

// errAsk: the files do not say it plainly, so git must.
var errAsk = errors.New("ask git")

// At gives the git of the repository that holds the folder dir, in its top folder; in dir where there is none.
func At(dir string) *Real { return In(nil, dir) }

// where asks git for the repository of r.Dir, the first time and when the repository is another one than before. A
// refusal of git is asked again each time.
func (r *Real) where() (home, error) {
	k := r.facts()
	holds := func(h home) bool { return h.dir != "" && h.at.same(placeOf(r.Dir)) && h.tree.same(placeOf(h.top)) }
	k.mu.Lock()
	h := k.home
	k.mu.Unlock()
	if holds(h) {
		return h, nil
	}
	h, err := shared(r, "home", r.whereNow)
	if err == nil && !holds(h) { // the answer to another part, from before the folder was another one
		h, err = r.whereNow()
	}
	return h, err
}

// whereNow is where with no answer of before.
func (r *Real) whereNow() (home, error) {
	h := home{at: placeOf(r.Dir)}
	out, err := r.git("", "rev-parse", "--absolute-git-dir", "--git-common-dir", "--show-toplevel")
	ls := strings.SplitN(out, "\n", 3)
	if len(ls) < 3 || err != nil && ls[2] != "" { // a bare repository has the first two lines and an error for the third
		if err == nil {
			err = fmt.Errorf("git rev-parse gave %q", out)
		}
		return home{}, err
	}
	h.dir, h.common, h.top = filepath.FromSlash(ls[0]), filepath.FromSlash(ls[1]), filepath.FromSlash(strings.TrimRight(ls[2], "\r\n"))
	if !filepath.IsAbs(h.common) {
		h.common = filepath.Join(r.Dir, h.common)
	}
	h.tree = placeOf(h.top)
	k := r.facts()
	k.mu.Lock()
	k.home = h
	k.mu.Unlock()
	return h, nil
}

// owner gives the user that a file belongs to: git refuses the repository of another one. Windows has no such number.
func owner(fi os.FileInfo) uint64 {
	if v := reflect.Indirect(reflect.ValueOf(fi.Sys())); v.Kind() == reflect.Struct {
		if u := v.FieldByName("Uid"); u.IsValid() {
			return u.Uint()
		}
	}
	return 0
}

// isID says whether s is the whole ID of a commit.
func isID(s string) bool {
	return (len(s) == 40 || len(s) == 64) && strings.Trim(s, "0123456789abcdef") == ""
}

// ref gives what the ref name holds: an ID, or "ref: <name>" for one that names another. errMissing: there is none.
func (h home) ref(name string) (string, error) {
	dir := h.common
	if !strings.HasPrefix(name, "refs/") {
		dir = h.dir // HEAD: each working tree has its own
	}
	b, err := files.ReadWhole(filepath.Join(dir, filepath.FromSlash(name)))
	if err == nil {
		s := strings.TrimSpace(string(b))
		if s == "ref: refs/heads/.invalid" || !isID(s) && !strings.HasPrefix(s, "ref: ") { // another store of the refs holds it
			return "", errAsk
		}
		return s, nil
	}
	if fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err == nil && !fi.IsDir() {
		return "", errAsk // it is there, and cannot be read
	}
	if _, err := os.Stat(filepath.Join(h.common, "reftable")); err == nil {
		return "", errAsk
	}
	b, err = files.ReadWhole(filepath.Join(h.common, "packed-refs"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", errAsk
	}
	for l := range strings.Lines(string(b)) {
		if id, n, ok := strings.Cut(strings.TrimRight(l, "\r\n"), " "); ok && n == name && isID(id) {
			return id, nil
		}
	}
	return "", errMissing
}

// tip gives the ID of the commit that ref names, for HEAD and the full name of a branch, here or of a remote. errAsk: any
// other ref (a tag can name an object that names the commit).
func (r *Real) tip(ref string) (string, error) {
	if ref != "HEAD" && !strings.HasPrefix(ref, "refs/heads/") && !strings.HasPrefix(ref, "refs/remotes/") ||
		strings.ContainsAny(ref, "^~:@{?*[\\ ") || strings.Contains(ref, "..") {
		return "", errAsk
	}
	h, err := r.where()
	if err != nil {
		return "", err
	}
	for range 5 { // git follows as many
		s, err := h.ref(ref)
		if err != nil {
			return "", err
		}
		next, ok := strings.CutPrefix(s, "ref: ")
		if !ok {
			return s, nil
		}
		ref = strings.TrimSpace(next)
	}
	return "", errAsk
}

// config are the settings of git: each name as git lists it, with its values, the one that counts last.
type config struct {
	values map[string][]string
	files  map[string]string // each file that a setting came from or can come from, as it was then
}

// stamp tells one state of a file from another; "" for no file.
func stamp(p string) string {
	fi, err := os.Stat(p)
	if err != nil {
		return ""
	}
	return fmt.Sprint(fi.Size(), " ", fi.ModTime().UnixNano())
}

// config gives the settings of the repository: git lists them once, and again when one of their files changed.
func (r *Real) config() (config, error) {
	k := r.facts()
	holds := func(c config) bool {
		for p, was := range c.files {
			if stamp(p) != was {
				return false
			}
		}
		return c.files != nil
	}
	k.mu.Lock()
	c := k.config
	k.mu.Unlock()
	if holds(c) {
		return c, nil
	}
	c, err := shared(r, "config", r.configNow)
	if err == nil && !holds(c) { // the answer to another part, from before the change
		c, err = r.configNow()
	}
	return c, err
}

// configNow is config with no answer of before.
func (r *Real) configNow() (config, error) {
	env := map[string]string{}
	for _, kv := range r.command(nil, nil, "config").Env {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	person := sio.HomeOn("", env) // git takes HOME first, on each system
	c := config{values: map[string][]string{}, files: map[string]string{}}
	add := func(p, from string) string { // a file that is not there counts too: it can come
		if below, ok := strings.CutPrefix(p, "~/"); ok {
			p = filepath.Join(person, below)
		}
		if p = filepath.FromSlash(p); !filepath.IsAbs(p) {
			p = filepath.Join(from, p)
		}
		if _, was := c.files[p]; !was {
			c.files[p] = stamp(p)
		}
		return p
	}
	for _, p := range []string{env["GIT_CONFIG_GLOBAL"], env["GIT_CONFIG_SYSTEM"], "~/.gitconfig", "~/.config/git/config",
		filepath.Join(env["XDG_CONFIG_HOME"], "git", "config")} {
		if p != "" {
			add(p, r.Dir)
		}
	}
	out, err := r.git("", "config", "--list", "--show-origin", "-z")
	if err != nil {
		return config{}, err
	}
	parts := strings.Split(out, "\x00")
	own := false                           // a setting can count in one working tree or on one branch only
	for i := 0; i+1 < len(parts); i += 2 { // <origin> NUL <name> LF <value> NUL
		in := ""
		if p, ok := strings.CutPrefix(parts[i], "file:"); ok {
			in = add(p, r.Dir)
		}
		name, value, _ := strings.Cut(parts[i+1], "\n")
		c.values[name] = append(c.values[name], value)
		if strings.HasPrefix(name, "include") && strings.HasSuffix(name, ".path") {
			add(value, filepath.Dir(in))
			own = true
		}
		own = own || name == "extensions.worktreeconfig"
	}
	if own || c.values["core.repositoryformatversion"] == nil { // git lists the person's settings where it finds no repository
		h, err := r.where()
		if err != nil {
			return config{}, err
		}
		add("HEAD", h.dir)
		add("config.worktree", h.dir)
	}
	k := r.facts()
	k.mu.Lock()
	k.config = c
	k.mu.Unlock()
	return c, nil
}

// get gives the value of a setting that counts, or "". The name is written as git lists it: small letters, but for a name
// between two points.
func (c config) get(name string) string {
	if vs := c.values[name]; len(vs) > 0 {
		return strings.TrimSpace(vs[len(vs)-1])
	}
	return ""
}

// remotes gives the names of the remotes, sorted.
func (c config) remotes() []string {
	var out []string
	for k := range c.values {
		k, ok := strings.CutPrefix(k, "remote.")
		if i := strings.LastIndex(k, "."); ok && i > 0 {
			out = append(out, k[:i])
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// instead gives the URL that git takes for url: the setting url.<new>.insteadOf with the longest text at its begin
// changes that text to <new>.
func (c config) instead(url string) string {
	old, now := "", ""
	for k, vs := range c.values {
		base, isURL := strings.CutPrefix(k, "url.")
		base, isOld := strings.CutSuffix(base, ".insteadof")
		if !isURL || !isOld {
			continue
		}
		for _, v := range vs {
			if strings.HasPrefix(url, v) && (len(v) > len(old) || v == old && base < now) {
				old, now = v, base
			}
		}
	}
	return now + url[len(old):]
}
