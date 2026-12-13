package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Result is one measured call of one adapter on one size.
type Result struct {
	Size, Adapter, Op string
	N                 int
	MedianMs, P95Ms   float64
	ProcsPerCall      float64
	Note              string `json:",omitempty"`
}

// Usage:
//
//	gitbench -make large -dir D           make the repository once
//	gitbench -size large -dir D -adapter kept|exec|gogit   measure one adapter, JSON lines on stdout
func main() {
	mk := flag.String("make", "", "make a repository of this size in dir")
	size := flag.String("size", "small", "size of the repository in dir")
	dir := flag.String("dir", "", "folder of the repository")
	ad := flag.String("adapter", "exec", "exec, kept or gogit")
	iters := flag.Int("iters", 20, "runs of each call")
	flag.Parse()
	sizes := map[string]Size{"small": Small, "large": Large}
	if *mk != "" {
		t := time.Now()
		if _, _, err := Setup(*dir, sizes[*mk]); err != nil {
			fail(err)
		}
		fmt.Fprintf(os.Stderr, "made %s in %v\n", *mk, time.Since(t).Round(time.Millisecond))
		return
	}
	if err := run(sizes[*size], *dir, *ad, *iters); err != nil {
		fail(err)
	}
}

func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }

func emit(r Result) { json.NewEncoder(os.Stdout).Encode(r) }

// measure runs f n times and emits the median and the 95th percentile.
func measure(s Size, ad, op string, n int, note string, f func() error) error {
	return measureP(s, ad, op, n, note, nil, f)
}

// measureP runs prep untimed and uncounted before each run of f.
func measureP(s Size, ad, op string, n int, note string, prep, f func() error) error {
	var ds []float64
	count := 0
	for range n {
		if prep != nil {
			if err := prep(); err != nil {
				return fmt.Errorf("%s %s prep: %w", ad, op, err)
			}
		}
		procs = 0
		t := time.Now()
		if err := f(); err != nil {
			return fmt.Errorf("%s %s: %w", ad, op, err)
		}
		ds = append(ds, float64(time.Since(t).Microseconds())/1000)
		count += procs
	}
	procs = count
	sort.Float64s(ds)
	emit(Result{Size: s.Name, Adapter: ad, Op: op, N: n, MedianMs: ds[len(ds)/2], P95Ms: ds[(len(ds)*95)/100-boolInt(len(ds) >= 20)],
		ProcsPerCall: float64(procs) / float64(n), Note: note})
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func open(ad, repo string) (VC, error) {
	switch ad {
	case "kept":
		return OpenKept(repo)
	case "gogit":
		return OpenGoGit(repo)
	}
	return &Exec{Dir: repo}, nil
}

func run(s Size, dir, ad string, iters int) error {
	src := filepath.Join(dir, "repo")
	// each run works on its own copy: the writes change it
	work := filepath.Join(dir, "work-"+ad)
	os.RemoveAll(work)
	if out, err := exec.Command("cp", "-a", src, work).CombinedOutput(); err != nil {
		return fmt.Errorf("copy: %v %s", err, out)
	}
	defer os.RemoveAll(work)
	remote := filepath.Join(dir, "remote-"+ad+".git")
	os.RemoveAll(remote)
	if out, err := exec.Command("cp", "-a", filepath.Join(dir, "remote.git"), remote).CombinedOutput(); err != nil {
		return fmt.Errorf("copy: %v %s", err, out)
	}
	defer os.RemoveAll(remote)
	if _, err := git(work, nil, "remote", "set-url", "origin", remote); err != nil {
		return err
	}
	files, err := (&Exec{Dir: work}).Files("main")
	if err != nil {
		return err
	}

	// open: from nothing to the first answer
	var v VC
	if err := measure(s, ad, "open and first Head", 1, "", func() error {
		var err error
		if v, err = open(ad, work); err != nil {
			return err
		}
		_, err = v.Head("HEAD")
		return err
	}); err != nil {
		return err
	}
	defer v.Close()

	// reads on a clean tree
	reads := []struct {
		op string
		f  func() error
	}{
		{"Branch", func() error { _, err := v.Branch(); return err }},
		{"Head", func() error { _, err := v.Head("feature"); return err }},
		{"Show", func() error { _, err := v.Show("main", files[len(files)/2]); return err }},
		{"Branches", func() error { _, err := v.Branches(); return err }},
		{"Log (all)", func() error { _, err := v.Log("main"); return err }},
		{"Files", func() error { _, err := v.Files("main"); return err }},
		{"Changed (clean tree)", func() error { _, err := v.Changed(); return err }},
	}
	for _, r := range reads {
		n := iters
		if s.Name == "large" && strings.HasPrefix(r.op, "Changed") && ad == "gogit" {
			n = 3
		}
		if err := measure(s, ad, r.op, n, "", r.f); err != nil {
			return err
		}
	}

	// the warm index's start: read every file at HEAD (IT1.1, vc/read)
	all := files
	note := ""
	if ad == "exec" && len(files) > 1000 {
		all = files[:1000]
		note = fmt.Sprintf("measured on 1,000 of %d files; total scaled", len(files))
	}
	t := time.Now()
	procs = 0
	for _, p := range all {
		if _, err := v.Show("HEAD", p); err != nil {
			return err
		}
	}
	ms := float64(time.Since(t).Microseconds()) / 1000 * float64(len(files)) / float64(len(all))
	emit(Result{Size: s.Name, Adapter: ad, Op: "Show every file at HEAD", N: 1, MedianMs: ms, P95Ms: ms,
		ProcsPerCall: float64(procs) / float64(len(all)) * float64(len(files)), Note: note})

	// writes
	x := &Exec{Dir: work}
	i := 0
	if err := measure(s, ad, "Commit one file", iters, "", func() error {
		i++
		p := files[i]
		if err := os.WriteFile(filepath.Join(work, p), []byte(fmt.Sprintf("commit %d\n", i)), 0o644); err != nil {
			return err
		}
		_, err := v.Commit("c"+strconv.Itoa(i), []string{p})
		return err
	}); err != nil {
		return err
	}
	if err := measure(s, ad, "Checkout (to feature and back)", min(iters, 5), "", func() error {
		if err := v.Checkout("feature"); err != nil {
			return err
		}
		return v.Checkout("main")
	}); err != nil {
		return err
	}
	var seen string
	if err := measureP(s, ad, "Push with lease", iters, "local bare remote", func() error {
		var err error
		if _, err = git(work, nil, "fetch", "-q", "origin"); err != nil {
			return err
		}
		if seen, err = x.Head("origin/main"); err != nil {
			return err
		}
		i++
		p := files[i]
		os.WriteFile(filepath.Join(work, p), []byte(fmt.Sprintf("push %d\n", i)), 0o644)
		_, err = x.Commit("p", []string{p})
		return err
	}, func() error { return v.PushWithLease("origin", "main", seen) }); err != nil {
		return err
	}
	if err := measure(s, ad, "Fetch (nothing new)", iters, "local bare remote", func() error { return v.Fetch("origin") }); err != nil {
		return err
	}
	// fast-forward main to a new branch tip one commit ahead
	if err := measureP(s, ad, "Fast-forward", min(iters, 5), "", func() error {
		i++
		git(work, nil, "branch", "-f", "ahead", "main")
		git(work, nil, "checkout", "-q", "ahead")
		os.WriteFile(filepath.Join(work, files[i]), []byte("ahead\n"), 0o644)
		x.Commit("a", []string{files[i]})
		_, err := git(work, nil, "checkout", "-q", "main")
		return err
	}, func() error { return v.FastForward("ahead") }); err != nil {
		return err
	}
	if ad != "gogit" {
		start, _ := x.Head("main")
		if err := measureP(s, ad, "Merge (no fast-forward)", min(iters, 5), "", func() error {
			_, err := git(work, nil, "reset", "-q", "--hard", start)
			return err
		}, func() error { return v.Merge("feature") }); err != nil {
			return err
		}
	}

	// changed tree
	if err := Plant(work, s); err != nil {
		return err
	}
	n := iters
	if s.Name == "large" && ad == "gogit" {
		n = 3
	}
	if err := measure(s, ad, "Changed (6 changes)", n, "", func() error { _, err := v.Changed(); return err }); err != nil {
		return err
	}

	// memory
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	note = fmt.Sprintf("bench peak RSS %s MB; Go heap in use %d MB", vm(os.Getpid(), "VmHWM"), m.HeapInuse>>20)
	if k, ok := v.(*Kept); ok {
		note += fmt.Sprintf("; kept git process RSS %s MB", vm(k.Pid(), "VmRSS"))
	}
	emit(Result{Size: s.Name, Adapter: ad, Op: "memory", Note: note})
	return nil
}

// vm reads a memory line of /proc/<pid>/status, in MB.
func vm(pid int, key string) string {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return "?"
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, key+":") {
			kb, _ := strconv.Atoi(strings.Fields(l)[1])
			return strconv.Itoa(kb / 1024)
		}
	}
	return "?"
}
