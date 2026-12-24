package testsel

// mutaterun.go is `se test --mutate`: it breaks the functions that a change touches, or the named ones, one break at a
// time, runs only the tests that reach the break, and names each break that no test sees. A break can do anything to
// the files around it, so the tests build and run in a copy of the tree in .se/, never in the working tree. The tries
// are kept by the content that they build from, so a second call goes on where the first one stopped.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testsel/breaks"
	"se/internal/testsel/words"
)

const (
	// mutateVersion is part of the key of each kept try: a change of the breaks or of the driver makes it a new one.
	mutateVersion = "mutate/4"
	mutateDir     = resultsDir + "breaks/"
	// mutateWork holds the files of the run that goes; a run that was stopped leaves them, and the next one takes them.
	mutateWork = mutateDir + "work/"
	mutateTree = mutateWork + "tree/" // the copy of the tree
	// mutateLimit is the time after which no new break is tried; the next call goes on from there. The driver ends each
	// run after 3 minutes at most, so a call ends.
	mutateLimit = 5 * time.Minute
	// mutateRebuilds is how often a build is tried again without the breaks that do not build.
	mutateRebuilds = 8
)

// mutateTest is what is known of one test: its time, whether it passes with no break, whether it skips itself, whether
// it passes only when no other test runs (it takes a fixed port, say), and the numbers of the breaks it reaches.
type mutateTest struct {
	Ms      int64
	Passes  bool
	Skips   bool  `json:",omitempty"`
	Alone   bool  `json:",omitempty"`
	Reaches []int `json:",omitempty"`
}

// mutatePlan is what the driver gets: the tests not yet seen with no break, the breaks to try, what is known of the
// other tests, the time after which it starts nothing more, and the folder above the copy of the tree.
type mutatePlan struct {
	Unseen []string
	Try    []int
	Known  map[string]mutateTest
	Until  int64
	Above  string
}

// mutateRan is what the driver answers: the tests still not seen, the others, and per tried break the test that failed
// ("" for none). It tries no break before it has seen every test.
type mutateRan struct {
	Unseen []string
	Known  map[string]mutateTest
	Tried  map[string]string
}

// mutateKept is what .se/results/breaks/ keeps of the tests of one package on the breaks of another: valid for Inputs,
// the hash of all that the test binary builds from. Unbuilt are the breaks that do not build, by id.
type mutateKept struct {
	Inputs  string
	Unbuilt []string `json:",omitempty"`
	mutateRan
}

// Survivor is a break that no test sees. Reached is the number of tests that reach it.
type Survivor struct {
	breaks.Break
	Reached int
}

// Mutation is one run of breaks. Later counts the breaks the time did not allow, Unbuilt those that do not build.
type Mutation struct {
	Funcs, Breaks, Caught, Later, Unbuilt int
	Survivors                             []Survivor
	NotAsked                              map[string]bool // the tests that can see a survivor and did not say: suite-only, or skipped by themselves
	Notes                                 []cli.Note
	Took                                  time.Duration
}

// Mutate breaks the functions that the ask names, or for an ask with no name those that differ from HEAD (all of them
// with Every), and gives the breaks that no test sees. One run at a time: a second one waits for the lock of the work
// folder, and after its limit the files door names it.
func Mutate(x sio.IO, ask Ask, changed []string) (out Mutation, err error) {
	err = x.Files.Update(mutateDir+"lock", owner, func([]byte) ([]byte, error) {
		defer func() {
			tidy(x.Files, mutateWork, nil)
			_ = x.Files.Remove(path.Clean(mutateWork), owner)
		}()
		var err error
		out, err = mutate(x, ask, changed)
		return nil, err
	})
	return out, err
}

func mutate(x sio.IO, ask Ask, changed []string) (Mutation, error) {
	out := Mutation{NotAsked: map[string]bool{}}
	start := x.Clock.Now()
	mods, err := goModules(x, changed)
	if err != nil {
		return out, err
	}
	for _, m := range mods {
		w, err := mutateWorldOf(x, m, changed)
		if err != nil {
			return out, err
		}
		for _, ip := range slices.Sorted(maps.Keys(w.plain)) {
			if err := w.breakPackage(ip, ask, start.Add(mutateLimit), &out); err != nil {
				return out, err
			}
		}
	}
	out.Took = x.Clock.Now().Sub(start)
	return out, nil
}

// tidy removes what is below the folder dir, but the files that keep holds. It removes a link to a folder and does not
// follow it. What cannot go stays: it costs space, and copyTree writes each file that a run needs.
func tidy(f sio.Files, dir string, keep map[string][]byte) {
	names, _ := f.List(dir)
	for _, n := range names {
		p := path.Join(dir, n)
		if _, ok := keep[p]; ok || f.Remove(p, owner) == nil {
			continue
		}
		tidy(f, p, keep) // a folder with files in it
		_ = f.Remove(p, owner)
	}
}

// frozen is the files door with each file as at its first read: the keys and the copy of the tree hold one content,
// whatever is edited meanwhile.
type frozen struct {
	sio.Files
	read map[string][]byte
}

func (f frozen) Read(p string) ([]byte, error) {
	if b, ok := f.read[p]; ok {
		return b, nil
	}
	b, err := f.Files.Read(p)
	if err == nil {
		f.read[p] = b
	}
	return b, err
}

// mutateWorld is what a run knows of one Go module of the repository.
type mutateWorld struct {
	x           sio.IO    // its files are frozen
	disk        sio.Files // the files as they are
	m, root     string    // the module's folder in the repository; the repository's folder, absolute, with "/"
	changed     []string
	copied      map[string][]byte // the copy of the tree: each path in .se/ with its content
	loose       string            // the hash of the files that are not Go's: only built code holds a break
	plain       map[string]goPackage
	dirs        map[string]string
	deps, built map[string][]string // per package with tests
	tests, only map[string][]goTest // the tests, and the suite-only ones, which do not run
	modules     []checks.Module
}

func mutateWorldOf(x sio.IO, m string, changed []string) (*mutateWorld, error) {
	disk := x.Files
	x.Files = frozen{disk, map[string][]byte{}}
	l, err := goPackages(x, m)
	if err != nil {
		return nil, err
	}
	plain, mains, dirs := l.plain, l.mains, l.dirs
	modules, err := checks.Modules(x.Files)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	w := &mutateWorld{x: x, m: m, changed: changed, plain: plain, dirs: dirs, modules: modules,
		disk: disk, deps: map[string][]string{}, built: map[string][]string{}, tests: map[string][]goTest{}, only: map[string][]goTest{},
		copied: map[string][]byte{}}
	data, err := testdata(x, selection{changed: changed}, dirs)
	if err != nil {
		return nil, err
	}
	if w.loose, _, _, _, err = treeHashes(x); err != nil {
		return nil, err
	}
	files, err := inTree(x, changed)
	if err != nil {
		return nil, err
	}
	inTree := slices.Concat(files, moduleFiles(m))
	for ip, p := range plain {
		abs := strings.ReplaceAll(p.Dir, `\`, "/")
		w.root = strings.TrimSuffix(strings.TrimSuffix(abs, dirs[ip]), "/")
		if dirs[ip] == "." {
			w.root = abs
		}
		all, _, err := goTestNames(x, ip, dirs[ip], slices.Concat(p.TestGoFiles, p.XTestGoFiles))
		if err != nil {
			return nil, err
		}
		for _, t := range all {
			if t.suiteOnly {
				w.only[ip] = append(w.only[ip], t)
			} else {
				w.tests[ip] = append(w.tests[ip], t)
			}
		}
		if len(all) > 0 {
			w.deps[ip] = goDeps(plain, mains, ip)
			w.built[ip] = buildFiles(plain, dirs, w.deps[ip], data[ip])
			inTree = append(inTree, w.built[ip]...)
		}
	}
	for _, p := range inTree {
		if b, err := x.Files.Read(p); err == nil && !strings.HasPrefix(p, ".se/") { // else it is gone, or a link to a folder
			w.copied[mutateTree+p] = b
		}
	}
	return w, nil
}

// copyTree makes the copy of the tree as the tree was at the start: what the tests before did to it goes.
func (w *mutateWorld) copyTree() error {
	tidy(w.disk, mutateTree, w.copied)
	for p, b := range w.copied {
		if now, err := w.disk.Read(p); err == nil && bytes.Equal(now, b) {
			continue
		}
		if err := w.disk.Write(p, b, owner); err != nil {
			return err
		}
	}
	return nil
}

// chosen gives the breaks that the ask names; with no name, those in a function that differs from HEAD.
func (w *mutateWorld) chosen(all []breaks.Break, files map[string][]byte, ask Ask) []breaks.Break {
	if len(ask.Names) > 0 || ask.Every {
		return slices.DeleteFunc(slices.Clone(all), func(b breaks.Break) bool { return !ask.Wants(b.File + "::" + b.Func) })
	}
	touched := map[string]bool{}
	for p, now := range files {
		if slices.Contains(w.changed, p) {
			before, _ := w.x.VCS.Show("HEAD", p) // a new file has none: all its functions are new
			maps.Copy(touched, breaks.Touched(p, before, now))
		}
	}
	return slices.DeleteFunc(slices.Clone(all), func(b breaks.Break) bool { return !touched[b.File+"::"+b.Func] })
}

// breakPackage tries the chosen breaks of the package ip on the tests of each package that builds from it, the
// nearest first: its own, then those that build from the fewest packages.
func (w *mutateWorld) breakPackage(ip string, ask Ask, until time.Time, out *Mutation) error {
	files := map[string][]byte{}
	for _, f := range w.plain[ip].GoFiles {
		p := path.Join(w.dirs[ip], f)
		b, err := w.x.Files.Read(p)
		if err != nil {
			return err
		}
		files[p] = b
	}
	all, _, err := breaks.Of(files, nil)
	if err != nil {
		return err
	}
	todo := w.chosen(all, files, ask)
	if len(todo) == 0 {
		return nil
	}
	funcs := map[string]bool{}
	for _, b := range todo {
		funcs[b.File+"::"+b.Func] = true
	}
	out.Funcs, out.Breaks = out.Funcs+len(funcs), out.Breaks+len(todo)
	var users []string
	for u, deps := range w.deps {
		if slices.Contains(deps, ip) {
			users = append(users, u)
		}
	}
	slices.SortFunc(users, func(a, b string) int {
		rank := func(u string) int {
			if u == ip {
				return 0
			}
			return len(w.deps[u])
		}
		if c := rank(a) - rank(b); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	reached, later := map[int]int{}, map[int]bool{}
	notAsked := map[string]bool{}
	for _, u := range users {
		if len(todo) == 0 {
			break
		}
		for _, t := range w.only[u] {
			notAsked[w.dirs[u]+"::"+t.name] = true
		}
		if len(w.tests[u]) == 0 {
			continue
		}
		kept, err := w.try(ip, u, files, all, todo, until)
		if err != nil {
			out.Notes = append(out.Notes, cli.Note{Cause: "the breaks of " + ip + " not tried on the tests of " + u + ": " + err.Error(),
				Remedy: "se test " + w.dirs[u] + ", then se test --mutate " + w.dirs[ip]})
			for _, b := range todo {
				later[b.N] = true
			}
			continue
		}
		var alone []string
		for n, t := range kept.Known {
			switch {
			case t.Skips:
				notAsked[w.dirs[u]+"::"+n] = true
			case !t.Passes:
				alone = append(alone, n)
			}
			for _, b := range t.Reaches {
				if t.Passes {
					reached[b]++
				}
			}
		}
		if len(alone) > 0 {
			slices.Sort(alone)
			out.Notes = append(out.Notes, cli.Note{Cause: fmt.Sprintf("%d %s of %s left out, for they do not pass with no break in a copy of the tree (it keeps no file modes): %s",
				len(alone), words.Plural(len(alone), "test"), u, words.Brief(alone)), Remedy: "se test " + w.dirs[u]})
		}
		todo = slices.DeleteFunc(todo, func(b breaks.Break) bool {
			if slices.Contains(kept.Unbuilt, b.ID) {
				out.Unbuilt++
				return true
			}
			caught, tried := kept.Tried[strconv.Itoa(b.N)]
			if caught != "" {
				out.Caught++
				return true
			}
			later[b.N] = later[b.N] || !tried
			return false
		})
	}
	for _, b := range todo {
		if later[b.N] {
			out.Later++
		} else {
			out.Survivors = append(out.Survivors, Survivor{b, reached[b.N]})
			maps.Copy(out.NotAsked, notAsked)
		}
	}
	return nil
}

// try runs the breaks todo of the package ip on the tests of the package u, but those with a kept try, and keeps what
// it finds.
func (w *mutateWorld) try(ip, u string, files map[string][]byte, all, todo []breaks.Break, until time.Time) (mutateKept, error) {
	sum, _, err := goInputs(w.x, w.m, w.dirs[u], w.built[u], nil, nil)
	if err != nil {
		return mutateKept{}, err
	}
	sum = hash([]byte(mutateVersion + " " + ip + " " + sum + " " + w.loose))
	at := mutateDir + hash([]byte(ip + " " + u))[:16] + ".json"
	kept := mutateKept{Inputs: sum}
	if b, err := w.disk.Read(at); err == nil {
		var old mutateKept
		if json.Unmarshal(b, &old) == nil && old.Inputs == sum {
			kept = old
		}
	}
	if kept.Tried == nil {
		kept.Tried = map[string]string{}
	}
	seen, hit := kept.Known != nil && len(kept.Unseen) == 0, map[int]bool{}
	for _, t := range kept.Known {
		for _, n := range t.Reaches {
			hit[n] = hit[n] || t.Passes
		}
	}
	var numbers []int
	for _, b := range todo {
		n := strconv.Itoa(b.N)
		if _, done := kept.Tried[n]; done || slices.Contains(kept.Unbuilt, b.ID) {
			continue
		}
		if seen && !hit[b.N] { // no test of u reaches it
			kept.Tried[n] = ""
			continue
		}
		numbers = append(numbers, b.N)
	}
	if len(numbers) == 0 || !w.x.Clock.Now().Before(until) {
		return kept, nil
	}
	plan := mutatePlan{Unseen: kept.Unseen, Try: numbers, Known: kept.Known, Until: until.UnixMilli(), Above: w.root + "/" + path.Clean(mutateWork)}
	if kept.Known == nil {
		for _, t := range w.tests[u] {
			plan.Unseen = append(plan.Unseen, t.name)
		}
	}
	ran, unbuilt, err := w.drive(ip, u, files, all, kept.Unbuilt, plan)
	if err != nil {
		return kept, err
	}
	kept.Unbuilt, kept.Unseen, kept.Known = unbuilt, ran.Unseen, ran.Known
	maps.Copy(kept.Tried, ran.Tried)
	b, err := json.Marshal(kept)
	if err != nil {
		return kept, err
	}
	return kept, w.disk.Write(at, append(b, '\n'), owner)
}

// drive builds the tests of the package u with the breaks of the package ip in, and runs the driver with the plan, in a
// fresh copy of the tree. A break that does not build is left out, and the build is tried again. The broken files lie
// beside the copy (go's -overlay), so a test that reads the sources finds them as they are.
func (w *mutateWorld) drive(ip, u string, files map[string][]byte, all []breaks.Break, unbuilt []string, plan mutatePlan) (
	ran mutateRan, left []string, err error) {
	if err := w.copyTree(); err != nil {
		return ran, nil, err
	}
	replace := map[string]string{}
	put := func(place string, text []byte) error {
		if replace[place] == "" { // the compiler names this file: its last word is the word of the place
			replace[place] = mutateWork + strconv.Itoa(len(replace)) + "/" + path.Base(place)
		}
		return w.disk.Write(replace[place], text, owner)
	}
	name, first := "", w.tests[u][0].file
	for p, b := range files {
		if name, err = breaks.PackageName(p, b); err != nil {
			return ran, nil, err
		}
	}
	src, err := w.x.Files.Read(first)
	if err != nil {
		return ran, nil, err
	}
	testName, err := breaks.PackageName(first, src)
	if err != nil {
		return ran, nil, err
	}
	text, err := json.Marshal(plan)
	if err != nil {
		return ran, nil, err
	}
	if err = errors.Join(put(breaks.SwitchFile(w.dirs[ip]), breaks.Switch(name, len(all))), put(breaks.DriverFile(w.dirs[u]), breaks.Driver(testName, text))); err != nil {
		return ran, nil, err
	}
	leaveOut := map[string]bool{}
	for _, id := range unbuilt {
		leaveOut[id] = true
	}
	var r sio.Result
	for range mutateRebuilds {
		_, broken, err := breaks.Of(files, leaveOut)
		if err != nil {
			return ran, nil, err
		}
		for p, b := range broken {
			if err := put(p, b); err != nil {
				return ran, nil, err
			}
		}
		if err := w.overlay(replace); err != nil {
			return ran, nil, err
		}
		if r, err = w.goTest(u); err != nil {
			return ran, nil, err
		}
		if _, answer, ok := strings.Cut(r.Stdout, "\n"+breaks.Mark); ok {
			answer, _, _ = strings.Cut(answer, "\n")
			return ran, slices.Sorted(maps.Keys(leaveOut)), json.Unmarshal([]byte(answer), &ran)
		}
		if !unbuildable(strings.ReplaceAll(r.Stdout+"\n"+r.Stderr, `\`, "/"), all, leaveOut) {
			break
		}
	}
	return ran, nil, errors.New(strings.Join(strings.Fields(strings.Join(tail(r.Stdout+"\n"+r.Stderr), " ")), " "))
}

// overlay writes the file that tells go which file stands for which file of the copy of the tree.
func (w *mutateWorld) overlay(replace map[string]string) error {
	abs := map[string]string{}
	for place, p := range replace {
		abs[w.root+"/"+mutateTree+place] = w.root + "/" + p
	}
	b, err := json.Marshal(map[string]any{"Replace": abs})
	if err != nil {
		return err
	}
	return w.disk.Write(mutateWork+"overlay.json", b, owner)
}

// goTest runs the driver in the test binary of the package u: sealed, but for the suite of an I/O module (goRun). It
// has no limit of go's own, which would cost all results: the driver limits each run and starts none after its time.
func (w *mutateWorld) goTest(u string) (sio.Result, error) {
	run := w.x.Programs.Sealed
	g := goPkg{tests: w.tests[u]}
	if w.x.Env[RealVar] == "1" || slices.ContainsFunc(w.modules, func(md checks.Module) bool { return md.IO && g.runs(md.Suite) }) {
		run = w.x.Programs.Run
	}
	return run("go", inModule(path.Join(mutateTree, w.m), []string{"test", "-overlay", w.root + "/" + mutateWork + "overlay.json",
		"-vet=off", "-count=1", "-v", "-timeout=0", "-run", "^" + breaks.DriverTest + "$", u}), "")
}

// buildError is a place that the compiler names.
var buildError = regexp.MustCompile(`(?m)^(?:vet: )?(\S+\.go):(\d+):\d+: `)

// unbuildable adds to leaveOut the breaks on the lines that the compiler names; false when there is no new one.
func unbuildable(out string, all []breaks.Break, leaveOut map[string]bool) bool {
	more := false
	for _, m := range buildError.FindAllStringSubmatch(out, -1) {
		line, _ := strconv.Atoi(m[2])
		for _, b := range all {
			if b.Line == line && path.Base(b.File) == path.Base(m[1]) && !leaveOut[b.ID] {
				leaveOut[b.ID], more = true, true
			}
		}
	}
	return more
}

// mutateAnswer is the answer of `se test --mutate`.
func mutateAnswer(x sio.IO, ask Ask, update bool, changed []string, progress io.Writer) cli.Answer {
	if update {
		return cli.Refuse(errid.CliUsage, "--mutate and --update do not go together", Usage)
	}
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE keeps no files here, and --mutate needs some in .se/", "run the tests")
	}
	var o Mutation
	err := cli.Slow(x.Clock, progress, x.Clock.Now(), "breaks", func() (err error) {
		o, err = Mutate(x, ask, changed)
		return err
	})
	switch {
	case errors.Is(err, sio.ErrNotImplemented):
		return cli.Stub()
	case err != nil:
		return cli.Fail(errid.TestselFailed, "cannot try the breaks ("+err.Error()+")", "se test, then se test --mutate")
	case o.Breaks == 0 && len(ask.Names) > 0:
		return cli.Refuse(errid.TestselUnknown, "no Go function to break matches "+ask.String(), "name a Go file, a folder, or <file>::<Func> by its path from the top of the repository")
	case o.Breaks == 0:
		return cli.Result("0 breaks: no Go function differs from HEAD; se test --mutate <file or folder> names others")
	}
	a := cli.Result(strings.Join(o.lines(), "\n"))
	for _, n := range o.Notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	if o.Later > 0 {
		a = a.Warn(fmt.Sprintf("%d %s not tried to the end: the time of one call was over, or a test failed without the break too",
			o.Later, words.Plural(o.Later, "break")), "the same command again: it goes on from here")
	}
	return a
}

// lines gives the counts, then what no test sees, the most telling first: a break that tests reach, a function no test
// calls, and per function the places that no test gets to.
func (o Mutation) lines() []string {
	head := fmt.Sprintf("%d %s in %d %s: %d caught, %d survived", o.Breaks, words.Plural(o.Breaks, "break"), o.Funcs,
		words.Plural(o.Funcs, "function"), o.Caught, len(o.Survivors))
	if o.Later > 0 {
		head += fmt.Sprintf(", %d not tried", o.Later)
	}
	if o.Unbuilt > 0 {
		head += fmt.Sprintf(", %d do not build", o.Unbuilt)
	}
	out := []string{head + fmt.Sprintf(", in %.0f s", o.Took.Seconds())}
	var unseen, uncalled, order []string
	called := map[string]bool{}       // false: no test calls the function
	places := map[string][]Survivor{} // per function: the breaks no test reaches
	for _, s := range o.Survivors {
		at := s.File + "::" + s.Func
		if _, met := called[at]; !met {
			called[at] = true
		}
		switch {
		case s.Reached > 0:
			tests := "1 test gets there, and it passes"
			if s.Reached > 1 {
				tests = fmt.Sprintf("%d tests get there, and all pass", s.Reached)
			}
			unseen = append(unseen, fmt.Sprintf("%s:%d %s: %s; %s", s.File, s.Line, s.Func, s.What, tests))
		case s.ID == s.File+" "+s.Func+" nothing 1":
			called[at] = false
			uncalled = append(uncalled, fmt.Sprintf("%s:%d %s: no test calls it", s.File, s.Line, s.Func))
		default:
			if places[at] == nil {
				order = append(order, at)
			}
			places[at] = append(places[at], s)
		}
	}
	out = append(append(out, unseen...), uncalled...)
	for _, at := range order {
		if called[at] {
			out = append(out, unreachedLine(places[at]))
		}
	}
	if n := len(o.NotAsked); n > 0 {
		out = append(out, fmt.Sprintf("not asked, for it is suite-only or skips itself: %d %s (%s); a break that no other test sees is listed too",
			n, words.Plural(n, "test"), words.Brief(slices.Sorted(maps.Keys(o.NotAsked)))))
	}
	return out
}

// unreachedLine names the places of one function that no test gets to: the lines whose condition is true, or false, in
// no test, and the lines of the calls that no test makes.
func unreachedLine(ss []Survivor) string {
	lines := map[string][]string{}
	for _, s := range ss {
		kind := strings.Fields(strings.TrimPrefix(s.ID, s.File+" "+s.Func+" "))[0]
		if l := strconv.Itoa(s.Line); !slices.Contains(lines[kind], l) {
			lines[kind] = append(lines[kind], l)
		}
	}
	var parts []string
	for _, k := range [][2]string{{"never", "true in no test"}, {"always", "false in no test"}, {"call", "called in no test"}} {
		if ls := lines[k[0]]; len(ls) > 0 {
			parts = append(parts, k[1]+": "+words.Plural(len(ls), "line")+" "+strings.Join(ls, ", "))
		}
	}
	return fmt.Sprintf("%s:%d %s: %s", ss[0].File, ss[0].Line, ss[0].Func, strings.Join(parts, "; "))
}
