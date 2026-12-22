// Command mutate names the faults that no test sees. SE's makers run it in the folder se; it is no part of SE.
//
//	go run ./tools/mutate [-with <package folder>]... [<file, folder or file::Func>...]
//
// It breaks each named function, or with no name each one that differs from HEAD, one break at a time, in a copy of
// the tree: a break of a guard can write and delete files. It runs only the tests that reach the break: those of the
// function's own package, and of each package that -with names.
package main

import (
	"errors"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

func main() {
	here, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "mutate:", err)
		os.Exit(1)
	}
	here = filepath.ToSlash(here)
	top := here // the folder of the repository: Git names each file from there
	for top != path.Dir(top) {
		if names, _ := (files.Real{Root: top}).List("."); slices.Contains(names, ".git") {
			break
		}
		top = path.Dir(top)
	}
	named := func(s string) string { return path.Join(strings.TrimPrefix(here[len(top):], "/"), filepath.ToSlash(s)) }
	var with, names []string
	flag.Func("with", "a package folder whose tests run on each break too", func(s string) error { with = append(with, named(s)); return nil })
	flag.Parse()
	for _, n := range flag.Args() {
		names = append(names, named(n))
	}
	if err := newWorld(top, filepath.ToSlash(os.TempDir()), func(l string) { fmt.Println(l) }).mutate(names, with); err != nil {
		fmt.Fprintln(os.Stderr, "mutate:", err)
		os.Exit(1)
	}
}

// world is what a run reads and writes: the repository, and a work folder with the copy of its tree in tree/.
type world struct {
	src   sio.Files
	git   sio.VersionControl
	clock sio.Clock
	temp  sio.Files
	name  string    // the work folder in temp
	work  sio.Files // the files of the work folder
	dir   string    // the work folder, absolute
	say   func(string)
}

func newWorld(top, temp string, say func(string)) *world {
	w := &world{src: files.Real{Root: top}, git: &vcs.Real{Dir: top}, clock: clock.Real{}, say: say}
	w.name = "se-mutate-" + strconv.FormatInt(w.clock.Now().UnixNano(), 36)
	w.dir = path.Join(temp, w.name)
	w.temp = files.Real{Root: temp, Rules: files.Rules{Owners: files.Owners{w.name: "mutate", w.name + "/": "mutate"}}}
	w.work = files.Real{Root: w.dir, Rules: files.Rules{Owners: files.Owners{"tree/": "mutate"}}}
	return w
}

// run gives the output of a program in a folder of the work folder, and its error with the end of that output.
func (w *world) run(dir, program string, args ...string) (string, error) {
	door := programs.Real{List: []string{program}, Dir: filepath.FromSlash(path.Join(w.dir, dir))}
	r, err := door.Run(program, args, "")
	out := r.Stdout + r.Stderr
	if err == nil && r.Exit != 0 {
		err = fmt.Errorf("%s %s: exit %d\n%s", path.Base(filepath.ToSlash(program)), strings.Join(args, " "), r.Exit, out[max(0, len(out)-2000):])
	}
	return out, err
}

func (w *world) write(p string, b []byte) error {
	return w.work.Write(path.Join("tree", p), b, "mutate")
}

// remove removes the folder p with all in it; it does not follow a link.
func remove(f sio.Files, p string) {
	if f.Remove(p, "mutate") == nil {
		return
	}
	names, _ := f.List(p)
	for _, n := range names {
		remove(f, path.Join(p, n))
	}
	_ = f.Remove(p, "mutate")
}

// suite is the test binary of one package, in the copy of the tree.
type suite struct {
	dir, bin string
	tests    map[string]time.Duration // those that pass alone, with their time
	reach    map[int][]string         // break -> the tests that get to it
}

// mutate says each break that no test sees, then the counts.
func (w *world) mutate(names, with []string) error {
	committed, err := w.git.Files("HEAD")
	if err != nil {
		return err
	}
	changed, err := w.git.Changed("HEAD")
	if err != nil {
		return err
	}
	defer remove(w.temp, w.name)
	packages := map[string]map[string][]byte{} // folder -> its Go files that are no tests
	for p := range set(committed, changed) {
		b, err := w.src.Read(p)
		if err != nil {
			continue // gone, or a link to a folder
		}
		if err := w.write(p, b); err != nil {
			return err
		}
		if d := path.Dir(p); strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") && !strings.Contains("/"+p, "/testdata/") {
			if packages[d] == nil {
				packages[d] = map[string][]byte{}
			}
			packages[d][p] = b
		}
	}
	count := map[string]int{}
	for _, dir := range sorted(packages) {
		if err := w.breakPackage(dir, packages[dir], w.wants(packages[dir], names, changed), with, count); err != nil {
			return err
		}
	}
	if count["breaks"] == 0 {
		return errors.New("no function to break: name a file, a folder or <file>::<Func>, or change one")
	}
	w.say(fmt.Sprintf("%d breaks: %d caught, %d survived, %d reached by no test, %d not tried",
		count["breaks"], count["caught"], count["survived"], count["unreached"], count["not tried"]))
	return nil
}

func set(lists ...[]string) map[string]bool {
	out := map[string]bool{}
	for _, l := range lists {
		for _, s := range l {
			out[s] = true
		}
	}
	return out
}

// wants gives the function that says whether a break is asked for: by a name, or by a change since HEAD.
func (w *world) wants(files map[string][]byte, names, changed []string) func(Break) bool {
	touched := map[string]bool{}
	for p, now := range files {
		if len(names) == 0 && slices.Contains(changed, p) {
			before, _ := w.git.Show("HEAD", p) // a new file has none: all its functions are new
			for f := range touchedFuncs(p, before, now) {
				touched[f] = true
			}
		}
	}
	return func(b Break) bool {
		id := b.File + "::" + b.Func
		return touched[id] || slices.ContainsFunc(names, func(n string) bool {
			return n == "." || n == b.File || n == id || strings.HasPrefix(b.File, n+"/")
		})
	}
}

// breakPackage tries the wanted breaks of the package in the folder dir.
func (w *world) breakPackage(dir string, files map[string][]byte, wanted func(Break) bool, with []string, count map[string]int) error {
	all, _, err := breaksOf(files, nil)
	if err != nil {
		return err
	}
	leaveOut, todo := map[string]bool{}, map[int]Break{}
	for _, b := range all {
		leaveOut[b.id] = !wanted(b)
		if wanted(b) {
			todo[b.n] = b
		}
	}
	if len(todo) == 0 {
		return nil
	}
	count["breaks"] += len(todo)
	defer func() { // the next package tests the code as it is
		_ = w.work.Remove(path.Join("tree", dir, "se_breaks.go"), "mutate")
		for p, b := range files {
			_ = w.write(p, b)
		}
	}()
	var suites []*suite
	for _, d := range slices.Compact(append([]string{dir}, with...)) {
		s, err := w.build(d, dir, files, all, leaveOut)
		if err != nil {
			return err
		}
		if s != nil {
			suites = append(suites, s)
		}
	}
	verdicts := map[int]string{}
	var mu sync.Mutex
	each(sorted(todo), func(n int) {
		v := w.try(suites, n)
		if leaveOut[todo[n].id] {
			v = "not tried" // it does not build
		}
		mu.Lock()
		defer mu.Unlock()
		verdicts[n] = v
	})
	for _, n := range sorted(todo) {
		b := todo[n]
		if count[verdicts[n]]++; verdicts[n] == "survived" || verdicts[n] == "unreached" {
			w.say(fmt.Sprintf("%s:%d %s: %s (%s)", b.File, b.Line, b.Func, b.What, map[string]string{
				"survived": "tests get there, and pass", "unreached": "no test gets there"}[verdicts[n]]))
		}
	}
	return nil
}

// build makes the test binary of the package d with the breaks of the package dir in, and sees which breaks each of
// its tests reaches; nil when d has no test. A break that does not build is added to leaveOut.
func (w *world) build(d, dir string, files map[string][]byte, all []Break, leaveOut map[string]bool) (*suite, error) {
	s := &suite{dir: path.Join("tree", d), bin: strings.ReplaceAll(d, "/", "_") + ".test.exe", tests: map[string]time.Duration{}, reach: map[int][]string{}}
	m := d // the folder of the Go module that holds d
	for m != "." {
		if _, err := w.src.Read(path.Join(m, "go.mod")); err == nil {
			break
		}
		m = path.Dir(m)
	}
	rel := strings.TrimPrefix(strings.TrimPrefix(d, strings.TrimPrefix(m, ".")), "/")
	for {
		_, broken, err := breaksOf(files, leaveOut)
		if err != nil {
			return nil, err
		}
		pkg := ""
		for p, b := range broken {
			f, err := parser.ParseFile(token.NewFileSet(), p, b, parser.PackageClauseOnly)
			if err != nil {
				return nil, err
			}
			pkg = f.Name.Name
			if err := w.write(p, b); err != nil {
				return nil, err
			}
		}
		if err := w.write(path.Join(dir, "se_breaks.go"), breakSwitch(pkg, len(all))); err != nil {
			return nil, err
		}
		out, err := w.run(path.Join("tree", m), "go", "test", "-c", "-gcflags=-e", "-o", path.Join(w.dir, s.bin), "./"+rel)
		if err == nil {
			break
		}
		if !unbuildable(out, all, leaveOut) {
			return nil, err
		}
	}
	if names, _ := w.work.List("."); !slices.Contains(names, s.bin) {
		return nil, nil // no test files
	}
	list, err := w.run(s.dir, filepath.FromSlash(path.Join(w.dir, s.bin)), "-test.list", "^Test")
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	each(strings.Fields(list), func(t string) {
		note := s.bin + "." + t
		start := w.clock.Now()
		err := w.test(s, []string{t}, 2*time.Minute, reachedArg+path.Join(w.dir, note))
		took := w.clock.Now().Sub(start)
		b, _ := w.work.Read(note)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			w.say(fmt.Sprintf("%s::%s fails with no break, and is left out", d, t))
			return
		}
		s.tests[t] = took
		for _, l := range strings.Fields(string(b)) {
			n, _ := strconv.Atoi(l)
			s.reach[n] = append(s.reach[n], t)
		}
	})
	return s, nil
}

// test runs the tests of the suite; more is an argument that the breaks read.
func (w *world) test(s *suite, tests []string, limit time.Duration, more ...string) error {
	_, err := w.run(s.dir, filepath.FromSlash(path.Join(w.dir, s.bin)), append([]string{"-test.failfast",
		"-test.timeout", limit.String(), "-test.run", "^(" + strings.Join(tests, "|") + ")$"}, more...)...)
	return err
}

// slowTest is the time from which a test runs only on a break that the quick ones do not see.
const slowTest = time.Second

// try gives what the tests that reach the break n say of it, the quick ones first. A break is caught when they fail
// with it and pass again without it: else something else failed them.
func (w *world) try(suites []*suite, n int) string {
	verdict := "unreached"
	for _, slow := range []bool{false, true} {
		for _, s := range suites {
			limit := 10 * time.Second // a break can make a test wait for ever
			var tests []string
			for _, t := range s.reach[n] {
				if s.tests[t] >= slowTest == slow {
					tests, limit = append(tests, t), limit+5*s.tests[t]
				}
			}
			if len(tests) == 0 {
				continue
			}
			verdict = "survived"
			if err := w.test(s, tests, limit, breakArg+strconv.Itoa(n)); err != nil {
				if err := w.test(s, tests, limit); err != nil {
					return "not tried"
				}
				return "caught"
			}
		}
	}
	return verdict
}

// each calls do for each item, as many at once as the machine has processors.
func each[T any](items []T, do func(T)) {
	free := make(chan struct{}, runtime.GOMAXPROCS(0))
	var all sync.WaitGroup
	for _, i := range items {
		free <- struct{}{}
		all.Go(func() { defer func() { <-free }(); do(i) })
	}
	all.Wait()
}

// buildError finds the file and the line in an error of the compiler.
var buildError = regexp.MustCompile(`(?m)^(\S+\.go):(\d+):\d+: `)

// unbuildable leaves out the breaks on the lines that the compiler names; false when that leaves out no other one.
func unbuildable(out string, all []Break, leaveOut map[string]bool) bool {
	more := false
	for _, m := range buildError.FindAllStringSubmatch(out, -1) {
		line, _ := strconv.Atoi(m[2])
		for _, b := range all {
			if b.Line == line && path.Base(b.File) == path.Base(m[1]) && !leaveOut[b.id] {
				leaveOut[b.id], more = true, true
			}
		}
	}
	return more
}

func sorted[K interface{ ~int | ~string }, V any](m map[K]V) []K { return slices.Sorted(maps.Keys(m)) }
