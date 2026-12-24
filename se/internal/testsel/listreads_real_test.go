package testsel

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/testkit/real"
)

// goWorldOnDisk is a project with one of each thing that go list reads: tests of both kinds, cgo with a C file, a build line, embedded files also below
// testdata and in a group, a package in testdata, a module in a folder of its own that go.mod names, and files that Git ignores.
func goWorldOnDisk() map[string]string {
	return map[string]string{
		".gitignore":   "gen/\nmade.go\n/b/web/built\n",
		"go.mod":       "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ./local\n",
		"local/go.mod": "module l\n\ngo 1.24\n", "local/l.go": "package l\n",
		"a/a.go":      "package a\n\nimport _ \"m/c\"\n\nfunc A() {}\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n", "a/x_test.go": "package a_test\n\nimport (\n\t\"testing\"\n\n\t_ \"m/a/testdata/gen\"\n)\n\nfunc TestX(t *testing.T) {}\n",
		"a/testdata/gen/g.go": "package gen\n",
		"b/b.go":              "package b\n\nimport \"embed\"\n\nvar (\n\t//go:embed web all:hid testdata/*.txt\n\tF embed.FS\n)\n",
		"b/web/x.html":        "x", "b/hid/x": "x", "b/testdata/1.txt": "1",
		"c/c.go": "package c\n\nimport _ \"l\"\n", "cc/cc.go": "package cc\n\n// int f(void);\nimport \"C\"\n\nfunc F() { C.f() }\n", "cc/f.c": "int f(void) { return 1; }\n", "cc/plain.go": "//" + "go:build !never\n\npackage cc\n",
		"gen/made.go": "package gen\n", "docs/a.md": "Text.\n",
	}
}

// goDisk is a project on the disk with the real go.
type goDisk struct {
	t     *testing.T
	top   string
	env   []string
	x     sio.IO
	goenv string // the file of go env -w
}

func newGoDisk(t *testing.T) *goDisk {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real go: set SE_REAL=1")
	}
	home := t.TempDir()
	d := &goDisk{t: t, top: vcs.Top(t.TempDir()), goenv: filepath.Join(home, "goenv")}
	keep := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "GOFLAGS=") || strings.HasPrefix(kv, "GOENV=") || strings.HasPrefix(kv, "HOME=")
	})
	for _, k := range []string{"GOCACHE", "GOMODCACHE"} { // a warm cache
		out, err := exec.Command("go", "env", k).Output()
		if err != nil {
			t.Fatal(err)
		}
		keep = append(keep, k+"="+strings.TrimSpace(string(out)))
	}
	d.env = append(keep, "HOME="+home, "GOENV="+d.goenv, "GOFLAGS=", "GOTELEMETRY=off", "GOPROXY=off", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
	d.fresh()
	return d
}

func (d *goDisk) set(kvs ...string) { d.env = append(slices.Clone(d.env), kvs...); d.open() }

func (d *goDisk) open() {
	d.x = sio.IO{Files: files.Real{Root: d.top}, VCS: &vcs.Real{Dir: d.top, Env: d.env}, Programs: programs.Real{Dir: d.top, Env: d.env}}
}

// fresh makes the project anew, in a commit.
func (d *goDisk) fresh() {
	d.t.Helper()
	old, err := os.ReadDir(d.top)
	if err != nil {
		d.t.Fatal(err)
	}
	for _, e := range old {
		if err := os.RemoveAll(filepath.Join(d.top, e.Name())); err != nil {
			d.t.Fatal(err)
		}
	}
	for p, s := range goWorldOnDisk() {
		d.put(p, s)
	}
	d.run("git", "init", "-q", "-b", "main")
	d.run("git", "add", "-A")
	d.run("git", "commit", "-qm", "start")
	d.open()
}

func (d *goDisk) at(p string) string { return filepath.Join(d.top, filepath.FromSlash(p)) }

func (d *goDisk) put(p, s string) {
	d.t.Helper()
	if err := os.MkdirAll(filepath.Dir(d.at(p)), 0o700); err != nil {
		d.t.Fatal(err)
	}
	if err := os.WriteFile(d.at(p), []byte(s), 0o600); err != nil {
		d.t.Fatal(err)
	}
}

func (d *goDisk) gone(p string) {
	d.t.Helper()
	if err := os.RemoveAll(d.at(p)); err != nil {
		d.t.Fatal(err)
	}
}

func (d *goDisk) swap(p, old, by string) {
	d.t.Helper()
	b, err := os.ReadFile(d.at(p))
	if err != nil || !strings.Contains(string(b), old) {
		d.t.Fatalf("%s has no %q: %v", p, old, err)
	}
	d.put(p, strings.Replace(string(b), old, by, 1))
}

func (d *goDisk) run(name string, args ...string) {
	d.t.Helper()
	c := exec.Command(name, args...)
	c.Dir, c.Env = d.top, d.env
	if out, err := c.CombinedOutput(); err != nil {
		d.t.Fatalf("%s %v: %v %s", name, args, err, out)
	}
}

// says gives what go list says now, and the key of what it read as a push has it.
func (d *goDisk) says() (list, key string) {
	d.t.Helper()
	x := d.x
	x.Files = sio.Still(d.x.Files)
	_, _, tree, _, err := treeHashes(x)
	if err != nil {
		d.t.Fatal(err)
	}
	w, blind := watch(x, ".", tree), watch(x, ".", nil)
	if (w.reads == nil) != (blind.reads == nil) || w.reads != nil && w.reads.key != blind.reads.key {
		d.t.Fatal("with no word of Git the key is another one")
	}
	l, err := goPackages(x, ".")
	if err != nil {
		return "no list", ""
	}
	read, set := w.saw(x, l) // "": go is asked
	return plainJSON(d.t, l.toKeep()), read + set
}

// Each change here goes into the answer of the real go, and each has another key: a push asks go. The faults stand for one input each: an input that the key
// misses makes its case red.
func TestRealNoFaultPassesTheKeyOfAPush(t *testing.T) {
	d := newGoDisk(t)
	env := d.env
	list, key := d.says()
	if key == "" || list == "no list" {
		t.Fatal("nothing can be kept of the project itself")
	}
	for name, do := range map[string]func(){
		"an import":                                func() { d.swap("a/a.go", "m/c", "m/b") },
		"an import of a test":                      func() { d.swap("a/a_test.go", "import \"testing\"", "import (\n\t_ \"m/b\"\n\t\"testing\"\n)") },
		"an import of an outer test":               func() { d.swap("a/x_test.go", "m/a/testdata/gen", "m/b") },
		"an import in a package of testdata":       func() { d.swap("a/testdata/gen/g.go", "package gen\n", "package gen\n\nimport _ \"m/b\"\n") },
		"an import where Git was told not to look": func() { d.run("git", "update-index", "--skip-worktree", "c/c.go"); d.swap("c/c.go", "\"l\"", "\"os\"") },
		"an import in the module beside":           func() { d.put("local/l.go", "package l\n\nimport _ \"os\"\n") },
		"the name of a package":                    func() { d.put("c/c.go", "package z\n\nimport _ \"l\"\n") },
		"a build line":                             func() { d.swap("cc/plain.go", "!never", "windows") },
		"a new Go file":                            func() { d.put("c/n.go", "package c\n") },
		"a new Go file of another system":          func() { d.put("c/n_windows.go", "package c\n") },
		"a new Go file that Git ignores":           func() { d.put("c/made.go", "package c\n") },
		"a Go file goes":                           func() { d.gone("a/a_test.go") },
		"a new package":                            func() { d.put("n/n.go", "package n\n") },
		"a new package that Git ignores":           func() { d.put("gen/deep/n.go", "package deep\n") },
		"a package that Git ignores goes":          func() { d.gone("gen") },
		"a folder becomes a module":                func() { d.put("gen/go.mod", "module other\n\ngo 1.24\n") },
		"a package of the name of a test folder":   func() { d.put("cc/deep_test/n.go", "package n\n") },
		"a C file comes":                           func() { d.put("cc/n.c", "int n;\n") },
		"a header comes":                           func() { d.put("cc/n.h", "int n;\n") },
		"a build line of a C file":                 func() { d.swap("cc/f.c", "int", "//"+"go:build windows\n\nint") },
		"no C any more":                            func() { d.put("cc/cc.go", "package cc\n"); d.gone("cc/f.c") },
		"a new embedded file below testdata":       func() { d.put("b/testdata/2.txt", "2") },
		"a new embedded file that Git ignores":     func() { d.put("b/web/built/y.html", "y") },
		"a new hidden file that is embedded":       func() { d.put("b/hid/.y", "y") },
		"an embedded file goes":                    func() { d.put("b/web/y.html", "y"); d.gone("b/web/x.html") },
		"a folder of an embedded one is a module":  func() { d.put("b/web/sub/y.html", "y") },
		"an embed line in a group":                 func() { d.swap("b/b.go", " all:hid", "") },
		"an embed line is a comment now": func() {
			d.swap("b/b.go", "var (", "/*\nvar (")
			d.swap("b/b.go", "\tF embed.FS\n)\n", "\tF embed.FS\n)\n*/\n\nvar F embed.FS\n")
		},
		"go.mod names another module": func() { d.swap("go.mod", "module m", "module k") },
		"go.mod leaves a folder out":  func() { d.swap("go.mod", "go 1.24\n", "go 1.25\n\nignore ./gen\n") },
		"a go.work with another folder of l": func() {
			d.put("l2/go.mod", "module l\n\ngo 1.24\n")
			d.put("l2/l.go", "package l\n\nimport _ \"os\"\n")
			d.put("go.work", "go 1.24\n\nuse (\n\t.\n\t./l2\n)\n")
		},
		"vendored modules": func() {
			d.put("vendor/modules.txt", "# l v0.0.0 => ./local\n## explicit; go 1.24\nl\n# l => ./local\n")
			d.put("vendor/l/l.go", "package l\n\nimport _ \"os\"\n")
		},
		"the target of a link": func() {
			d.put("docs/t.txt", "package c\n\nimport _ \"m/b\"\n")
			d.gone("c/c.go")
			_ = os.Symlink("../docs/t.txt", d.at("c/c.go"))
		},
		"a tag in the environment": func() { d.set("GOFLAGS=-tags=never") },
		"another system":           func() { d.set("GOOS=windows") },
		"a setting of go env -w":   func() { d.run("go", "env", "-w", "GOOS=windows"); d.open() },
		"no C compiler":            func() { d.set("PATH="+onlyGo(t), "CC=") },
	} {
		d.env = env
		d.fresh()
		do()
		got, now := d.says()
		if got == list {
			t.Errorf("%s: go says the same as before, so this proves nothing", name)
		}
		if now == key {
			t.Errorf("%s: a push takes the list of before, and go says another one", name)
		}
		_ = os.Remove(d.goenv) // of go env -w
	}
}

// onlyGo gives a folder with go and git, and no C compiler.
func onlyGo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range []string{"go", "git"} {
		p, err := exec.LookPath(n)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(p, filepath.Join(dir, n)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// After any changes the same key has the same answer of go, whenever it comes back, and an edit in a function keeps the key.
func TestRealTheSameKeyIsTheSameList(t *testing.T) {
	d := newGoDisk(t)
	seed := uint64(time.Now().UnixNano()) //nolint:gosec // any seed is good
	r := rand.New(rand.NewPCG(seed, 2))
	seen := map[string]string{}
	taken, others := 0, map[string]bool{}
	pick := func(of ...string) string { return of[r.IntN(len(of))] }
	for step := range 150 {
		var did []string
		for range 1 + r.IntN(3) {
			dir := pick("a", "b", "c", "cc", "gen", "a/testdata/gen", "n", "local", "b/web")
			p, s := "", ""
			switch r.IntN(12) {
			case 0, 1:
				p, s = "a/a.go", "package a\n\nimport _ \"m/"+pick("b", "c")+"\"\n\n// "+fmt.Sprint(step)+"\nfunc A() {}\n"
			case 2:
				p, s = "c/c.go", "package c\n\nimport _ \""+pick("l", "os", "io")+"\"\n"+pick("", "\nfunc C() {}\n")
			case 3:
				p, s = dir+"/"+pick("y.go", "y_test.go", "y_windows.go", "made.go", "_y.go", ".y.go"), pick("", "//"+"go:build windows\n\n")+"package "+path.Base(dir)+"\n"
			case 4:
				p, s = dir+"/"+pick("y.c", "y.h", "y.s", "y.syso", "y.txt", ".y"), pick("", "//"+"go:build windows\n\n")+"\n"
			case 5:
				p, s = "b/"+pick("web/", "hid/", "testdata/", "web/built/", "")+pick("1.txt", ".2.txt", "_3"), fmt.Sprint(step)
			case 6:
				p, s = "b/b.go", "package b\n\nimport \"embed\"\n\n"+pick("/*", "")+"\n//go:embed "+pick("web", "all:web", "web hid", "testdata/*", "*", "\"web\"", "`hid`")+"\nvar F embed.FS\n"+pick("//*/\n", "")
			case 7:
				p, s = "go.mod", goWorldOnDisk()["go.mod"]+pick("", "\n// more\n", "\nignore ./n\n")
			case 8:
				p, s = pick("gen", "n", "b/web", "b/hid")+"/go.mod", "module "+pick("x", "y")+"\n"
			case 9:
				p = pick("a/y.go", "c/y.go", "n", "gen/go.mod", "b/web/go.mod", "b/hid/go.mod", "n/go.mod", "b/y.go", "b/y_test.go", "cc/y.c", "gen/made.go")
			case 10:
				p, s = "docs/"+pick("a", "b")+".md", fmt.Sprint(step)
			case 11:
				p, s = "a/x_test.go", "package a_test\n\nimport (\n\t\"testing\"\n\n\t_ \""+pick("m/a/testdata/gen", "m/b", "m/gen")+"\"\n)\n\nfunc TestX(t *testing.T) {}\n"
			}
			did = append(did, p)
			if s == "" {
				d.gone(p)
			} else {
				d.put(p, s)
			}
		}
		if r.IntN(12) == 0 {
			d.fresh()
			did = append(did, "all anew")
		}
		list, key := d.says()
		others[list] = true
		if key == "" {
			continue
		}
		if was, ok := seen[key]; ok {
			if taken++; was != list {
				t.Fatalf("seed %d, step %d, %q: a push takes\n%s\ngo says\n%s", seed, step, did, was, list)
			}
		}
		seen[key] = list
	}
	if taken < 15 || len(others) < 15 {
		t.Errorf("seed %d: %d answers were taken again, and go had %d different ones: this proves little", seed, taken, len(others))
	}
}

// What go reads in a hidden folder is in no key, and what changed while go looked may be back when it is done. No push takes such an answer. The go
// here is a program first in PATH, which does the change and then starts the real one.
func TestRealNoPushTakesWhatNobodyLookedAt(t *testing.T) {
	d := newGoDisk(t)
	env := d.env
	goes, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	const mod, back = "module l\n\ngo 1.24\n", "module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ./.local\n"
	for name, c := range map[string]struct {
		do            func()
		before, after string // what the program does around go list
		kept          bool
	}{
		"nothing": {func() {}, "", "", true},
		"a module in a hidden folder": {func() {
			d.put("go.mod", back)
			d.put(".local/go.mod", mod)
			d.put(".local/l.go", "package l\n")
		}, "", "", false},
		"a go.work with a hidden folder": {func() {
			d.put("go.work", "go 1.24\n\nuse (\n\t.\n\t./.tools\n)\n")
			d.put(".tools/go.mod", "module tools\n\ngo 1.24\n")
			d.put(".tools/x.go", "package tools\n")
		}, "", "", false},
		"a test imports a hidden folder below testdata": {func() {
			d.put("a/testdata/.h/h.go", "package h\n")
			d.swap("a/x_test.go", "m/a/testdata/gen", "m/a/testdata/.h")
		}, "", "", false},
		"a folder that goes and comes back":        {func() {}, "mv b b.away", "mv b.away b", false},
		"a build line that comes and goes":         {func() {}, "cp -p a/a_test.go .git/was; { echo '//" + "go:build ignore'; echo; cat .git/was; } > a/a_test.go", "cp -p .git/was a/a_test.go", false},
		"a file that comes and goes, by one write": {func() {}, "echo 'package c' > c/n.go", "rm c/n.go", false},
	} {
		d.env = env
		d.fresh()
		c.do()
		bin := t.TempDir()
		script := fmt.Sprintf("#!/bin/sh\ncase \" $* \" in *' list '*' -deps '*) ;; *) exec %q \"$@\";; esac\ncd %q && {\n%s\n}\n%q \"$@\"\nr=$?\n%s\nexit $r\n", goes, d.top, cmp.Or(c.before, ":"), goes, c.after)
		if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o700); err != nil { //nolint:gosec // a program
			t.Fatal(err)
		}
		d.env = slices.DeleteFunc(slices.Clone(env), func(kv string) bool { return strings.HasPrefix(kv, "PATH=") })
		d.set("PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"))
		if list, key := d.says(); (key != "") != c.kept || list == "no list" {
			t.Errorf("%s: a push can take the answer: %v; want %v", name, key != "", c.kept)
		}
	}
	// a module in a hidden folder, asked for itself
	d.env = env
	d.fresh()
	d.put(".tools/go.mod", "module tools\n\ngo 1.24\n")
	d.put(".tools/x.go", "package tools\n")
	w := watch(d.x, ".tools", nil)
	l, err := goPackages(d.x, ".tools")
	if err != nil {
		t.Fatal(err)
	}
	if read, _ := w.saw(d.x, l); read != "" {
		t.Error("a push can take the answer for the module in .tools")
	}
}

// seenFiles notes what is read and listed.
type seenFiles struct {
	sio.Files
	mu          sync.Mutex
	read, lists map[string]bool
}

func (s *seenFiles) Read(p string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.read[path.Clean(p)] = true
	return s.Files.Read(p)
}

func (s *seenFiles) List(p string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lists[path.Clean(p)] = true
	return s.Files.List(p)
}

// Every file that the real go list opens in the project, and every folder that it lists, is in the key: strace tells them. A new version of go that reads more fails
// here, and one that this SE does not know makes a push ask go (goKnown).
func TestRealWhatGoListReads(t *testing.T) {
	d := newGoDisk(t)
	if _, err := goSettings(d.x, "."); err != nil {
		t.Fatalf("look what this go list reads, then raise goKnown: %v", err)
	}
	for name, more := range map[string]func(){
		"the project":  func() {},
		"with go.work": func() { d.put("go.work", "go 1.24\n\nuse .\n") },
		"with go.sum":  func() { d.put("go.sum", "") },
		"with a vendor/": func() {
			d.put("vendor/modules.txt", "# l v0.0.0 => ./local\n## explicit; go 1.24\nl\n# l => ./local\n")
			d.put("vendor/l/l.go", "package l\n")
		},
		"with a link":     func() { _ = os.Symlink("../docs", d.at("a/docs")) },
		"with a file _go": func() { d.put("a/_x.go", "package x\n") },
	} {
		d.fresh()
		more()
		a := real.NewActs(t, d.top)
		if out, ok := a.Run(d.top, d.env, "", "go", goListArgs()...); !ok {
			t.Fatalf("%s: %s", name, out)
		}
		c, s := a.Take(), &seenFiles{Files: d.x.Files, read: map[string]bool{}, lists: map[string]bool{}}
		x := d.x
		x.Files = s
		if _, err := listReads(x, ".", nil); err != nil {
			t.Fatal(name, err)
		}
		if len(c.Opens) < 8 || len(c.Lists) < 8 {
			t.Fatalf("%s: strace saw %d files and %d folders", name, len(c.Opens), len(c.Lists))
		}
		in := func(p string) string {
			return path.Clean("./" + strings.TrimPrefix(filepath.ToSlash(p), filepath.Base(d.top)))
		}
		for _, p := range slices.Sorted(maps.Keys(c.Opens)) {
			if !s.read[in(p)] {
				t.Errorf("%s: go list opens %s, and the key does not hold it", name, in(p))
			}
		}
		for _, p := range slices.Sorted(maps.Keys(c.Lists)) {
			if !s.lists[in(p)] {
				t.Errorf("%s: go list lists the folder %s, and the key does not hold it", name, in(p))
			}
		}
		for _, p := range slices.Sorted(maps.Keys(c.Stats)) { // a name that it asks for is in the list of its folder
			q := in(p)
			dir := path.Dir(q)
			for ; !d.x.Files.Folder(d.at(dir)); dir = path.Dir(dir) { // below a folder that is not there
			}
			if q != "." && !s.lists[dir] {
				t.Errorf("%s: go list asks for %s, and the key does not hold its folder", name, q)
			}
		}
	}
}

// go env has no setting but those that goEnvArgs names, and those here, which go list does not know: a new one of a new go needs a look.
func TestRealGoHasNoOtherSetting(t *testing.T) {
	d := newGoDisk(t)
	other := strings.Fields("AR CXX FC GCCGO PKG_CONFIG CGO_CFLAGS CGO_CPPFLAGS CGO_CXXFLAGS CGO_FFLAGS CGO_LDFLAGS GOGCCFLAGS GOEXE GOBIN GOTMPDIR GOTOOLDIR GOCACHE GOCACHEPROG " +
		"GOHOSTOS GOHOSTARCH GOPACKAGESDRIVER GOTELEMETRY GOTELEMETRYDIR GOAUTH GOPROXY GONOPROXY GOPRIVATE GOSUMDB GONOSUMDB GOINSECURE GOVCS")
	r, err := d.x.Programs.Run("go", []string{"env", "-json"}, "")
	var env map[string]string
	if err != nil || json.Unmarshal([]byte(r.Stdout), &env) != nil || len(env) < 20 {
		t.Fatalf("%v %+v", err, r)
	}
	for k := range env {
		if !slices.Contains(goEnvArgs(), k) && !slices.Contains(other, k) {
			t.Errorf("go has the setting %s: does go list read it?", k)
		}
	}
}
