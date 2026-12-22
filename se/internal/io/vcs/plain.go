package vcs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"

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

// memo keeps the answers of git for the life of the program, by what was asked and in which environment.
type memo struct{ homes, configs sync.Map }

var known memo

// errAsk: the files do not say it plainly, so git must.
var errAsk = errors.New("ask git")

// key tells a folder in one environment of git from another.
func (r *Real) key() string {
	env := slices.DeleteFunc(r.command(nil, nil, "rev-parse").Env, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return !strings.HasPrefix(name, "GIT_") && name != "HOME" && name != "XDG_CONFIG_HOME"
	})
	return r.Dir + "\x00" + strings.Join(env, "\x00")
}

// home asks git for the repository of r.Dir, the first time and when the repository is another one than before. A
// refusal of git is asked again each time.
func (r *Real) home() (home, error) {
	key := r.key()
	if v, ok := known.homes.Load(key); ok {
		if h := v.(home); h.at.same(placeOf(r.Dir)) && h.tree.same(placeOf(h.top)) {
			return h, nil
		}
	}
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
	known.homes.Store(key, h)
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
	h, err := r.home()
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
	h, err := r.home()
	if err != nil {
		return config{}, err
	}
	key := r.key()
	if v, ok := known.configs.Load(key); ok {
		c := v.(config)
		same := true
		for p, was := range c.files {
			same = same && stamp(p) == was
		}
		if same {
			return c, nil
		}
	}
	env := map[string]string{}
	for _, kv := range r.command(nil, nil, "config").Env {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	person := env["HOME"]
	if person == "" {
		person = env["USERPROFILE"]
	}
	c := config{values: map[string][]string{}, files: map[string]string{}}
	for _, p := range []string{filepath.Join(h.common, "config"), filepath.Join(h.dir, "config.worktree"), env["GIT_CONFIG_GLOBAL"], env["GIT_CONFIG_SYSTEM"],
		filepath.Join(person, ".gitconfig"), filepath.Join(person, ".config", "git", "config"), filepath.Join(env["XDG_CONFIG_HOME"], "git", "config")} {
		if p != "" {
			c.files[p] = stamp(p) // also one that is not there: it can come
		}
	}
	out, err := r.git("", "config", "--list", "--show-origin", "-z")
	if err != nil {
		return config{}, err
	}
	parts := strings.Split(out, "\x00")
	for i := 0; i+1 < len(parts); i += 2 { // <origin> NUL <name> LF <value> NUL
		if p, ok := strings.CutPrefix(parts[i], "file:"); ok {
			if p = filepath.FromSlash(p); !filepath.IsAbs(p) {
				p = filepath.Join(r.Dir, p)
			}
			if _, was := c.files[p]; !was {
				c.files[p] = stamp(p)
			}
		}
		name, value, _ := strings.Cut(parts[i+1], "\n")
		c.values[name] = append(c.values[name], value)
	}
	known.configs.Store(key, c)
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
