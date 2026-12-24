// Command parts is what the jobs of .github/workflows/check.yml call, in the folder of go.mod. Package parts decides; this reads, runs and writes.
//
//	parts paths                                   the folders whose tests ask for the real modules, for se test --leg
//	parts plan <plan> <times> [windows]           writes the plan, and gives the parts as the matrix of a job
//	parts run <plan> <name> <results> <limit>     runs one part, with the time limit of a package, and writes its results
//	parts judge <plan> <folder> <times>           compares the results in the folder with the plan, and writes the times
//	parts slow <jobs>                             says when the run took longer than a battery may; <jobs> is what GitHub says of its jobs
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"se/internal/io/programs"
	"se/internal/testkit/parts"
	"se/internal/testkit/real/named"
)

func main() {
	if err := do(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func do(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "paths":
		files, err := code()
		if err != nil {
			return err
		}
		pkgs, err := named.Of(files)
		for _, p := range pkgs {
			fmt.Println("se/" + p.Dir)
		}
		return err
	case len(args) >= 3 && args[0] == "plan":
		return plan(args[1], args[2], slices.Contains(args[3:], "windows"))
	case len(args) == 5 && args[0] == "run":
		return run(args[1], args[2], args[3], args[4])
	case len(args) == 4 && args[0] == "judge":
		return judge(args[1], args[2], args[3])
	case len(args) == 2 && args[0] == "slow":
		var said struct{ Jobs []parts.Job }
		if err := read(args[1], &said); err != nil {
			return err
		}
		if s := parts.Slow(said.Jobs); s != "" {
			fmt.Printf("::warning::%s. Remedy: split its slowest tests, or make them faster\n", s)
		}
		return nil
	}
	return errors.New("usage: parts paths, plan, run, judge or slow; see the top of main.go")
}

// code gives the Go files below the working folder.
func code() (map[string][]byte, error) {
	files, tree := map[string][]byte{}, os.DirFS(".")
	return files, fs.WalkDir(tree, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && d.Name() == "testdata" {
			return fs.SkipDir
		}
		if err == nil && strings.HasSuffix(p, ".go") {
			files[p], err = fs.ReadFile(tree, p)
		}
		return err
	})
}

func read(p string, into any) error {
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, into)
}

func write(p string, x any) error {
	b, err := json.Marshal(x)
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o600)
}

func plan(to, from string, windows bool) error {
	files, err := code()
	if err != nil {
		return err
	}
	var times map[string]float64
	if err := read(from, &times); err != nil { // the balance is worse then, and every test still runs
		fmt.Fprintln(os.Stderr, "no times of an earlier run:", err)
	}
	p, err := parts.Make(files, times, windows)
	if err != nil {
		return err
	}
	type job struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
		OS   string `json:"os"`
	}
	var jobs []job
	for _, x := range p.Parts {
		jobs = append(jobs, job{x.Name, x.Kind, map[bool]string{false: "ubuntu-latest", true: "windows-latest"}[x.Kind == parts.Windows]})
	}
	if err := json.NewEncoder(os.Stdout).Encode(jobs); err != nil {
		return err
	}
	return write(to, p)
}

func run(from, name, to, limit string) error {
	var p parts.Plan
	if err := read(from, &p); err != nil {
		return err
	}
	i := slices.IndexFunc(p.Parts, func(x parts.Part) bool { return x.Name == name })
	if i < 0 {
		return errors.New("the plan has no part " + name)
	}
	x := p.Parts[i]
	var results []parts.Result
	var bad []string
	var one sync.Mutex
	var all sync.WaitGroup
	slots := make(chan struct{}, max(x.AtOnce, 1))
	for _, u := range x.Units {
		slots <- struct{}{}
		all.Go(func() {
			defer func() { <-slots }()
			r, err := programs.Real{}.Run("go", u.Args(limit), "")
			got, why := u.Read(x.Kind, r.Stdout)
			one.Lock()
			defer one.Unlock()
			results = append(results, got...)
			seconds, tests := 0.0, 0
			for _, g := range got {
				if !strings.Contains(g.Test, "/") { // else a case that was skipped
					seconds, tests = seconds+g.Seconds, tests+1
				}
			}
			word := "ok  "
			if err != nil || r.Exit != 0 || why != "" {
				word = "FAIL"
				bad = append(bad, u.Dir)
			}
			fmt.Printf("%s %s: %d of %d tests have a result, %.0f s\n", word, u.Dir, tests, len(u.Tests), seconds)
			if word == "FAIL" {
				fmt.Printf("::group::%s\n%s%s\n::endgroup::\n", u.Dir, why, r.Stderr)
				if err != nil {
					fmt.Println(err)
				}
			}
		})
	}
	all.Wait()
	if err := write(to, results); err != nil {
		return err
	}
	if len(bad) > 0 {
		return errors.New("failed: " + strings.Join(bad, ", "))
	}
	return nil
}

func judge(from, folder, times string) error {
	var p parts.Plan
	if err := read(from, &p); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(folder, "results *", "*.json"))
	if err != nil {
		return err
	}
	var results []parts.Result
	for _, f := range files {
		var r []parts.Result
		if err := read(f, &r); err != nil { // its tests have no result, and Judge says so
			fmt.Printf("::error::%s: %v\n", f, err)
		}
		results = append(results, r...)
	}
	ended, err := filepath.Glob(filepath.Join(folder, "passed *", "passed"))
	if err != nil {
		return err
	}
	for i, f := range ended {
		ended[i] = strings.TrimPrefix(filepath.Base(filepath.Dir(f)), "passed ")
	}
	v := p.Judge(results, ended)
	list := func(title string, of []string) {
		if len(of) > 0 {
			fmt.Printf("### %s: %d\n\n- %s\n\n", title, len(of), strings.Join(of, "\n- "))
		}
	}
	fmt.Printf("%d tests have a result, from %d machines.\n\n", v.Ran, len(files))
	list("Red", v.Red)
	list("Red on Windows, which holds up no merge", v.Beside)
	list("Not run, though asked for", v.Skipped)
	list("Passed with and without the real modules: does it do the same twice?", v.Twice)
	if err := write(times, v.Times); err != nil {
		return err
	}
	if len(v.Red) > 0 {
		return fmt.Errorf("the check is red for %d reasons; the first: %s", len(v.Red), v.Red[0])
	}
	return nil
}
