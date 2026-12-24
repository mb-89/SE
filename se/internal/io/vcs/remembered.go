package vcs

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
)

// This file keeps answers of git over the end of a program: where a repository is, its settings, and what the history says of
// commits that are named by their IDs. Each command of SE, each session and each new daemon asks these first, and a start of
// git is slow on many machines. Where a repository is holds while the folders are the same ones, of the same person, with
// the same settings; Git's word on whose repository it is rests on nothing else. What it says of an ID never changes.

const (
	keptHomes   = "git answers"  // the name of the folder in a Memory
	keptVersion = 1              // of a kept answer
	keptFor     = 24 * time.Hour // then git is asked again: a new git can say something else
)

// Keep makes each Real of the memory mem keep in the folder dir where its repository is. dir is SE's own, for this user.
func Keep(mem *files.Memory, dir string) { mem.Beside(keptHomes, func() any { return dir }) }

// keptHead says when git gave an answer, in the file that keeps it, and in which form it stands there.
type keptHead struct {
	Version int
	Asked   time.Time
}

func (h *keptHead) head() *keptHead { return h }

// recall reads the answer of the file into k; false for one of another form, or one that is too old.
func recall(file string, k interface{ head() *keptHead }) bool {
	b, err := os.ReadFile(file)
	if err != nil || json.Unmarshal(b, k) != nil || k.head().Version != keptVersion {
		return false
	}
	age := time.Since(k.head().Asked)
	return age >= 0 && age <= keptFor
}

// keptHome is one answer of git, in a file of its own.
type keptHome struct {
	keptHead
	Dir              string // the folder asked for
	Top, Git, Common string // home
	At, Tree         keptPlace
	Settings         map[string]string // the files of the person's settings, each as it was
}

// keptPlace is a place without the open file system: the number of the folder on the disk.
type keptPlace struct {
	Folder, Owner uint64
	Config        string
}

// keptPlaces gives the two places of h; false where the system tells no number, or a folder is not there.
func keptPlaces(h home) (at, tree keptPlace, ok bool) {
	if h.at.dir == nil || h.tree.dir == nil {
		return at, tree, false
	}
	at = keptPlace{files.Number(h.at.dir), h.at.owner, h.at.config}
	tree = keptPlace{files.Number(h.tree.dir), h.tree.owner, h.tree.config}
	return at, tree, at.Folder != 0 && tree.Folder != 0
}

// keptFile gives the file of the answer for r; "" where nothing is kept, or where a variable tells git another repository.
// Variables with settings are in its name: with others the answer is another one.
func (r *Real) keptFile() string {
	dir := r.homes
	if r.Memory != nil {
		dir, _ = r.Memory.Beside(keptHomes, nil).(string)
	}
	if dir == "" || !filepath.IsAbs(r.Dir) {
		return ""
	}
	is := []string{r.Dir}
	env := r.environment()
	for _, name := range slices.Sorted(maps.Keys(env)) {
		switch {
		case slices.Contains(append(Bound(), "GIT_CEILING_DIRECTORIES", "GIT_DISCOVERY_ACROSS_FILESYSTEM"), name):
			return ""
		case strings.HasPrefix(name, "GIT_CONFIG"):
			is = append(is, name+"="+env[name])
		}
	}
	sum := sha256.Sum256([]byte(strings.Join(is, "\x00")))
	return filepath.Join(dir, hex.EncodeToString(sum[:8])+".json")
}

// between says whether no folder from dir up to top, which it leaves out, holds a repository of its own.
func between(dir, top string) bool {
	for d := filepath.Clean(dir); d != filepath.Clean(top); d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil || d == filepath.Dir(d) {
			return false
		}
	}
	return true
}

// personal gives the files of the person's settings, and the state of each.
func (r *Real) personal() map[string]string {
	out := map[string]string{}
	for _, p := range r.settingsFiles() {
		out[p] = stamp(p)
	}
	return out
}

// recalled gives the answer that is kept, when it still holds.
func (r *Real) recalled(file string) (home, bool) {
	var k keptHome
	if !recall(file, &k) || k.Dir != r.Dir {
		return home{}, false
	}
	h := home{top: k.Top, dir: k.Git, common: k.Common, at: placeOf(k.Dir), tree: placeOf(k.Top)}
	at, tree, ok := keptPlaces(h)
	if !ok || at != k.At || tree != k.Tree || !between(k.Dir, k.Top) || stamp(h.dir) == "" || stamp(h.common) == "" {
		return home{}, false
	}
	return h, len(k.Settings) > 0 && asTheyWere(k.Settings)
}

// remember keeps the answer h of git, for an SE project only: SE keeps nothing of a folder that is not its own. A failed
// write costs the next program its question.
func (r *Real) remember(file string, h home) {
	k := keptHome{keptHead: keptHead{keptVersion, time.Now()}, Dir: r.Dir, Top: h.top, Git: h.dir, Common: h.common, Settings: r.personal()}
	var ok bool
	k.At, k.Tree, ok = keptPlaces(h)
	if !ok || h.top == "" || !between(k.Dir, k.Top) || !sio.IsProject(files.Real{Root: h.top, Memory: r.Memory}) {
		return
	}
	if b, err := json.Marshal(k); err == nil {
		_ = files.WritePrivate(file, b)
	}
}

// configEnding is the ending of the file with the settings of a repository.
const configEnding = ".config"

// keptConfig are the settings, and each file that they rest on as it was.
type keptConfig struct {
	keptHead
	Values map[string][]string
	Files  map[string]string
}

func recalledConfig(file string) (config, bool) {
	var k keptConfig
	if !recall(file, &k) || len(k.Files) == 0 {
		return config{}, false
	}
	c := config{values: k.Values, files: k.Files}
	return c, c.holds()
}

// secret finds the settings that can hold a password: a header, or a name in a URL. SE makes no copy of one.
var secret = regexp.MustCompile(`(?i)extraheader|passw|token|secret|://[^/\s]*@`)

func (c config) remember(file string) {
	for name, vs := range c.values {
		if secret.MatchString(name) || slices.ContainsFunc(vs, secret.MatchString) {
			return
		}
	}
	if b, err := json.Marshal(keptConfig{keptHead{keptVersion, time.Now()}, c.values, c.files}); err == nil {
		_ = files.WritePrivate(file, b)
	}
}

// toldFile gives the file of the answer to asked (asking); "" where nothing is kept: with no memory, and of a folder that is
// no SE project.
func (r *Real) toldFile(asked string) string {
	if r.Memory == nil || !sio.IsProject(files.Real{Root: r.Dir, Memory: r.Memory}) {
		return ""
	}
	home := r.keptFile() // it is of this repository, and of the variables with settings
	if home == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(asked))
	return strings.TrimSuffix(home, ".json") + "-" + hex.EncodeToString(sum[:12]) + toldEnding
}

// toldEnding is the ending of the file of an answer on the history. The file holds the question first, then the answer.
const toldEnding = ".told"

// readTold gives the answer to asked that another program kept; the file "" keeps nothing.
func readTold(file, asked string) (said string, ok bool) {
	if file == "" {
		return "", false
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return "", false
	}
	sum := sha256.Sum256(b[min(len(b), sha256.Size):])
	if len(b) < sha256.Size || string(b[:sha256.Size]) != string(sum[:]) { // a disk that was full, a machine that went off
		return "", false
	}
	return strings.CutPrefix(string(b[sha256.Size:]), asked+"\x00\x00")
}

func writeTold(file, asked, said string) {
	if file == "" {
		return
	}
	text := asked + "\x00\x00" + said
	sum := sha256.Sum256([]byte(text))
	_ = files.WritePrivate(file, append(sum[:], text...)) // else the next program asks git
}

// Tidy removes the answers that Keep keeps for mem and that nobody wrote for some weeks.
func Tidy(mem *files.Memory, now time.Time) {
	dir, _ := mem.Beside(keptHomes, nil).(string)
	if dir == "" {
		return
	}
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if fi, err := e.Info(); err == nil && now.Sub(fi.ModTime()) > keptWeeks {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

const keptWeeks = 14 * 24 * time.Hour
