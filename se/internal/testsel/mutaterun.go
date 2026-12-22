package testsel

// mutaterun.go is `se test --mutate`: it breaks the functions that a change touches, or the named ones, one break at a
// time, runs only the tests that reach the break, and names each break that no test sees. The build takes the broken
// files from .se/ (go's -overlay): no file of the working tree changes. The tries are kept by the content that they
// build from, so a second call goes on where the first one stopped.

import (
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
	sio "se/internal/io"
	"se/internal/state"
)

const (
	mutateDir = resultsDir + "breaks/"
	// mutateLimit is the time after which no new break is tried; the next call goes on from there.
	mutateLimit = 5 * time.Minute
	// mutateRebuilds is how often a build is tried again without the breaks that do not build.
	mutateRebuilds = 8
)

// mutateTest is what is known of one test: its time alone, whether it passes alone with no break, and the numbers of
// the breaks it reaches.
type mutateTest struct {
	Ms      int64
	Passes  bool
	Reaches []int `json:",omitempty"`
}

// mutatePlan is what the driver gets: the tests, the breaks to try, what is known of the tests (nil: find it out), and
// the time after which it starts nothing more.
type mutatePlan struct {
	Tests []string
	Try   []int
	Known map[string]mutateTest
	Until int64
}

// mutateRan is what the driver answers: the tests, whether each was seen alone, and per tried break the test that
// failed ("" for none).
type mutateRan struct {
	Done  bool
	Known map[string]mutateTest
	Tried map[string]string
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
	Break
	Reached int
}

// Mutation is one run of breaks. Later counts the breaks the time did not allow, Unbuilt those that do not build.
type Mutation struct {
	Funcs, Breaks, Caught, Later, Unbuilt int
	Survivors                             []Survivor
	Notes                                 []cli.Note
	Took                                  time.Duration
}

// Mutate breaks the functions that the ask names, or for an ask with no name those that differ from HEAD (all of them
// with Every), and gives the breaks that no test sees.
func Mutate(x sio.IO, ask Ask, changed []string) (Mutation, error) {
	var out Mutation
	start := x.Clock.Now()
	for _, m := range goModules(x, changed) {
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

// mutateWorld is what a run knows of one Go module of the repository.
type mutateWorld struct {
	x           sio.IO
	m, root     string // the module's folder in the repository; the repository's folder, absolute, with "/"
	changed     []string
	plain       map[string]goPackage
	dirs        map[string]string
	deps, built map[string][]string // per package with tests
	tests       map[string][]goTest
	rest        map[string]string // per package with tests: the hash of the other files its tests can read
	modules     []checks.Module
}

func mutateWorldOf(x sio.IO, m string, changed []string) (*mutateWorld, error) {
	plain, mains, dirs, err := goPackages(x, m)
	if err != nil {
		return nil, err
	}
	modules, err := checks.Modules(x.Files)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	w := &mutateWorld{x: x, m: m, changed: changed, plain: plain, dirs: dirs, modules: modules,
		deps: map[string][]string{}, built: map[string][]string{}, tests: map[string][]goTest{}, rest: map[string]string{}}
	data := testdata(x, selection{changed: changed}, dirs)
	loose, whole := treeHashes(x, changed)
	for ip, p := range plain {
		abs := strings.ReplaceAll(p.Dir, `\`, "/")
		w.root = strings.TrimSuffix(strings.TrimSuffix(abs, dirs[ip]), "/")
		if dirs[ip] == "." {
			w.root = abs
		}
		tests, leaves, err := goTestNames(x, ip, dirs[ip], slices.Concat(p.TestGoFiles, p.XTestGoFiles))
		if err != nil {
			return nil, err
		}
		tests = slices.DeleteFunc(tests, func(t goTest) bool { return t.suiteOnly })
		if len(tests) > 0 {
			w.deps[ip] = goDeps(plain, mains, ip)
			w.built[ip], w.tests[ip], w.rest[ip] = buildFiles(plain, dirs, w.deps[ip], data[ip]), tests, loose
			if leaves {
				w.rest[ip] = whole
			}
		}
	}
	return w, nil
}

// chosen gives the breaks that the ask names; with no name, those in a function that differs from HEAD.
func (w *mutateWorld) chosen(all []Break, files map[string][]byte, ask Ask) []Break {
	if len(ask.Names) > 0 || ask.Every {
		return slices.DeleteFunc(slices.Clone(all), func(b Break) bool { return !ask.Wants(b.File + "::" + b.Func) })
	}
	touched := map[string]bool{}
	for p, now := range files {
		if slices.Contains(w.changed, p) {
			before, _ := w.x.VCS.Show("HEAD", p) // a new file has none: all its functions are new
			maps.Copy(touched, touchedFuncs(p, before, now))
		}
	}
	return slices.DeleteFunc(slices.Clone(all), func(b Break) bool { return !touched[b.File+"::"+b.Func] })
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
	all, _, err := breaksOf(files, nil)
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
	for _, u := range users {
		if len(todo) == 0 {
			break
		}
		kept, err := w.try(ip, u, files, all, todo, until)
		if err != nil {
			out.Notes = append(out.Notes, cli.Note{Cause: "the breaks of " + ip + " not tried on the tests of " + u + ": " + err.Error(),
				Remedy: "se test " + w.dirs[u] + ", then se test --mutate " + w.dirs[ip]})
			for _, b := range todo {
				later[b.n] = true
			}
			continue
		}
		var alone []string
		for n, t := range kept.Known {
			if !t.Passes {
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
			out.Notes = append(out.Notes, cli.Note{Cause: fmt.Sprintf("%d %s of %s left out, for they do not pass alone with no break: %s",
				len(alone), plural(len(alone), "test"), u, Brief(alone)), Remedy: "se test " + w.dirs[u]})
		}
		todo = slices.DeleteFunc(todo, func(b Break) bool {
			if slices.Contains(kept.Unbuilt, b.id) {
				out.Unbuilt++
				return true
			}
			caught, tried := kept.Tried[strconv.Itoa(b.n)]
			if caught != "" {
				out.Caught++
				return true
			}
			later[b.n] = later[b.n] || !tried
			return false
		})
	}
	for _, b := range todo {
		if later[b.n] {
			out.Later++
		} else {
			out.Survivors = append(out.Survivors, Survivor{b, reached[b.n]})
		}
	}
	return nil
}

// try runs the breaks todo of the package ip on the tests of the package u, but those with a kept try, and keeps what
// it finds.
func (w *mutateWorld) try(ip, u string, files map[string][]byte, all, todo []Break, until time.Time) (mutateKept, error) {
	sum, _, err := goInputs(w.x, w.m, w.dirs[u], w.built[u], nil, nil)
	if err != nil {
		return mutateKept{}, err
	}
	sum = hash([]byte(mutateVersion + " " + ip + " " + sum + " " + w.rest[u]))
	at := mutateDir + hash([]byte(ip + " " + u))[:16] + ".json"
	kept := mutateKept{Inputs: sum}
	if b, err := w.x.Files.Read(at); err == nil {
		var old mutateKept
		if json.Unmarshal(b, &old) == nil && old.Inputs == sum {
			kept = old
		}
	}
	if kept.Tried == nil {
		kept.Tried = map[string]string{}
	}
	hit := map[int]bool{}
	for _, t := range kept.Known {
		for _, n := range t.Reaches {
			hit[n] = hit[n] || t.Passes
		}
	}
	var numbers []int
	for _, b := range todo {
		n := strconv.Itoa(b.n)
		if _, done := kept.Tried[n]; done || slices.Contains(kept.Unbuilt, b.id) {
			continue
		}
		if kept.Known != nil && !hit[b.n] { // no test of u reaches it
			kept.Tried[n] = ""
			continue
		}
		numbers = append(numbers, b.n)
	}
	if len(numbers) == 0 || !w.x.Clock.Now().Before(until) {
		return kept, nil
	}
	plan := mutatePlan{Try: numbers, Known: kept.Known, Until: until.UnixMilli()}
	for _, t := range w.tests[u] {
		plan.Tests = append(plan.Tests, t.name)
	}
	ran, unbuilt, err := w.drive(ip, u, files, all, kept.Unbuilt, plan)
	if err != nil {
		return kept, err
	}
	kept.Unbuilt = unbuilt
	if ran.Done { // else the time ended before each test was seen alone
		kept.Known = ran.Known
		maps.Copy(kept.Tried, ran.Tried)
	}
	b, err := json.Marshal(kept)
	if err != nil {
		return kept, err
	}
	return kept, w.x.Files.Write(at, append(b, '\n'), owner)
}

// drive builds the tests of the package u with the breaks of the package ip in, and runs the driver with the plan. A
// break that does not build is left out, and the build is tried again. Its files lie in .se/ and go at the end.
func (w *mutateWorld) drive(ip, u string, files map[string][]byte, all []Break, unbuilt []string, plan mutatePlan) (
	ran mutateRan, left []string, err error) {
	work := mutateDir + "work-" + hash([]byte(ip + " " + u))[:16] + "/"
	replace, n := map[string]string{}, 0
	put := func(place string, text []byte) error {
		p, known := replace[place]
		if !known {
			p = work + strconv.Itoa(n) + ".txt"
			n++
			replace[place] = p
		}
		return w.x.Files.Write(p, text, owner)
	}
	defer func() {
		for _, p := range replace {
			err = errors.Join(err, w.x.Files.Remove(p, owner))
		}
		err = errors.Join(err, w.x.Files.Remove(work+"overlay.json", owner), w.x.Files.Remove(strings.TrimSuffix(work, "/"), owner))
	}()
	name, first := "", w.tests[u][0].file
	for p, b := range files {
		if name, err = packageName(p, b); err != nil {
			return ran, nil, err
		}
	}
	src, err := w.x.Files.Read(first)
	if err != nil {
		return ran, nil, err
	}
	testName, err := packageName(first, src)
	if err != nil {
		return ran, nil, err
	}
	text, err := json.Marshal(plan)
	if err != nil {
		return ran, nil, err
	}
	if err = errors.Join(put(switchFile(w.dirs[ip]), mutateSwitch(name, len(all))), put(driverFile(w.dirs[u]), mutateDriver(testName, text))); err != nil {
		return ran, nil, err
	}
	leaveOut := map[string]bool{}
	for _, id := range unbuilt {
		leaveOut[id] = true
	}
	var r sio.Result
	for range mutateRebuilds {
		_, broken, err := breaksOf(files, leaveOut)
		if err != nil {
			return ran, nil, err
		}
		for p, b := range broken {
			if err := put(p, b); err != nil {
				return ran, nil, err
			}
		}
		if err := w.overlay(work, replace); err != nil {
			return ran, nil, err
		}
		if r, err = w.goTest(u, work); err != nil {
			return ran, nil, err
		}
		if _, answer, ok := strings.Cut(r.Stdout, "\n"+mutateMark); ok {
			answer, _, _ = strings.Cut(answer, "\n")
			return ran, slices.Sorted(maps.Keys(leaveOut)), json.Unmarshal([]byte(answer), &ran)
		}
		said := r.Stdout + "\n" + r.Stderr
		for place, p := range replace { // the compiler names the file in .se/
			said = strings.ReplaceAll(strings.ReplaceAll(said, `\`, "/"), p, place)
		}
		if !unbuildable(said, all, leaveOut) {
			break
		}
	}
	return ran, nil, errors.New(strings.Join(strings.Fields(strings.Join(tail(r.Stdout+"\n"+r.Stderr), " ")), " "))
}

// overlay writes the file that tells go which file of .se/ stands for which file of the tree.
func (w *mutateWorld) overlay(work string, replace map[string]string) error {
	abs := map[string]string{}
	for place, p := range replace {
		abs[w.root+"/"+place] = w.root + "/" + p
	}
	b, err := json.Marshal(map[string]any{"Replace": abs})
	if err != nil {
		return err
	}
	return w.x.Files.Write(work+"overlay.json", b, owner)
}

// goTest runs the driver in the test binary of the package u: sealed, but for the suite of an I/O module (goRun).
func (w *mutateWorld) goTest(u, work string) (sio.Result, error) {
	run := w.x.Programs.Sealed
	g := goPkg{tests: w.tests[u]}
	if w.x.Env[RealVar] == "1" || slices.ContainsFunc(w.modules, func(md checks.Module) bool { return md.IO && g.runs(md.Suite) }) {
		run = w.x.Programs.Run
	}
	return run("go", inModule(w.m, []string{"test", "-overlay", w.root + "/" + work + "overlay.json", "-vet=off", "-count=1", "-v",
		"-timeout=" + (mutateLimit + 3*time.Minute).String(), "-run", "^" + driverTest + "$", u}), "")
}

// buildError is a place that the compiler names.
var buildError = regexp.MustCompile(`(?m)^(?:vet: )?(\S+\.go):(\d+):\d+: `)

// unbuildable adds to leaveOut the breaks on the lines that the compiler names; false when there is no new one.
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

// mutateAnswer is the answer of `se test --mutate`.
func mutateAnswer(x sio.IO, ask Ask, update bool, changed []string, progress io.Writer) cli.Answer {
	if update {
		return cli.Refuse("--mutate and --update do not go together", Usage)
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
		return cli.Fail("cannot try the breaks ("+err.Error()+")", "se test, then se test --mutate")
	case o.Breaks == 0 && len(ask.Names) > 0:
		return cli.Refuse("no Go function to break matches "+ask.String(), "name a Go file, a folder, or <file>::<Func> by its path from the top of the repository")
	case o.Breaks == 0:
		return cli.Result("0 breaks: no Go function differs from HEAD; se test --mutate <file or folder> names others")
	}
	a := cli.Result(strings.Join(o.lines(), "\n"))
	for _, n := range o.Notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	if o.Later > 0 {
		a = a.Warn(fmt.Sprintf("%d %s not tried to the end in the time of one call", o.Later, plural(o.Later, "break")),
			"the same command again: it goes on from here")
	}
	return a
}

// lines gives the counts, then what no test sees, the most telling first: a break that tests reach, a function no test
// calls, and per function the places that no test gets to.
func (o Mutation) lines() []string {
	head := fmt.Sprintf("%d %s in %d %s: %d caught, %d survived", o.Breaks, plural(o.Breaks, "break"), o.Funcs,
		plural(o.Funcs, "function"), o.Caught, len(o.Survivors))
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
		case s.id == s.File+" "+s.Func+" nothing 1":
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
	return out
}

// unreachedLine names the places of one function that no test gets to: the lines whose condition is true, or false, in
// no test, and the lines of the calls that no test makes.
func unreachedLine(ss []Survivor) string {
	lines := map[string][]string{}
	for _, s := range ss {
		kind := strings.Fields(strings.TrimPrefix(s.id, s.File+" "+s.Func+" "))[0]
		if l := strconv.Itoa(s.Line); !slices.Contains(lines[kind], l) {
			lines[kind] = append(lines[kind], l)
		}
	}
	var parts []string
	for _, k := range [][2]string{{"never", "true in no test"}, {"always", "false in no test"}, {"call", "called in no test"}} {
		if ls := lines[k[0]]; len(ls) > 0 {
			parts = append(parts, k[1]+": "+plural(len(ls), "line")+" "+strings.Join(ls, ", "))
		}
	}
	return fmt.Sprintf("%s:%d %s: %s", ss[0].File, ss[0].Line, ss[0].Func, strings.Join(parts, "; "))
}
