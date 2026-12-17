package worktree

import (
	_ "embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	sio "se/internal/io"
	"se/internal/msg"
)

// The rules of the check, in CUE (the person's rule: where CUE provides the logic, use CUE). Go only collects the
// facts through the ports.
//
//go:embed ready.cue
var readyRules string

// CheckOptions are what Check needs. They follow Options of Setup.
type CheckOptions struct {
	Git      sio.VersionControl // the repository's port, on its main checkout
	Identity sio.Identity       // the identity door: Check reads it and never sets it
	Dir      string             // the worktree's folder
	Branch   string             // the worktree's branch
	Env      []string           // the environment the worker runs with, "KEY=value"
	// Programs gives the programs port that runs in the folder dir with the environment env (as in Options).
	Programs func(dir string, env []string) sio.Programs
	// Venv says whether a folder of PATH is the program folder of a virtual environment (as in Options).
	Venv func(dir string) bool
}

// The facts Check collects; ready.cue's #Facts is their shape.
type facts struct {
	Dir      string    `json:"dir"`
	Identity identity  `json:"identity"`
	Hooks    hookFacts `json:"hooks"`
	Deps     []depFact `json:"deps"`
	Env      envFacts  `json:"env"`
}

type identity struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type hookFacts struct {
	Have    string `json:"have"`
	Tracked bool   `json:"tracked"`
	Own     string `json:"own"`
	None    string `json:"none"`
}

type depFact struct {
	Path    string `json:"path"`
	Folder  string `json:"folder"`
	Program string `json:"program"`
	Ask     string `json:"ask"`
	Install string `json:"install"`
	Started bool   `json:"started"`
	Exit    int    `json:"exit"`
	Output  string `json:"output"`
}

type envFacts struct {
	Dropped []string `json:"dropped"`
}

// refusal is a Q5 refusal with its ID in detail.id (DEC-U81; #Refusal has no ID field yet).
func refusal(id, cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{Cause: cause, Expectation: expectation, Remedy: remedy, Link: link(),
		Detail: map[string]any{"id": id}}
}

func link() string { return "ch7/i2/packages/WE1.2.md" }

// ask gives the offline question for a marker file: the program, its arguments, and the variables it adds. None
// installs or downloads anything (R4).
func ask(marker string) (string, []string, []string) {
	switch marker {
	case "go.mod":
		return "go", []string{"mod", "download"}, []string{"GOPROXY=off"}
	case "uv.lock":
		return "uv", []string{"sync", "--locked", "--check", "--offline"}, nil
	case "package-lock.json":
		return "npm", []string{"ls", "--offline"}, nil
	}
	return "", nil, nil
}

// Check names each missing part of the worktree in o.Dir (WE1.2): dependencies not installed, hooks that are not
// its own, no Git identity, and an environment inherited from another project. No finding: ready. It changes
// nothing. A port that fails gives a refusal (worktree.check.port).
func Check(o CheckOptions) ([]msg.Finding, error) {
	if o.Git == nil || o.Identity == nil || o.Programs == nil || o.Dir == "" || o.Branch == "" {
		return nil, refusal("worktree.check.options", "the readiness check is missing an option",
			"a port, the worktree's folder and its branch", "give each option of worktree.CheckOptions")
	}
	port := func(what string, err error) error {
		return refusal("worktree.check.port", fmt.Sprintf("the readiness check cannot read %s of %s: %v", what, o.Dir, err),
			"a worktree of the repository that Git can read", "make the worktree with worktree.Setup, then check again")
	}
	f := facts{Dir: o.Dir, Deps: []depFact{}, Env: envFacts{Dropped: dropped(o.Env, o.Venv)}}
	var err error
	if f.Identity.Name, f.Identity.Email, err = o.Identity.Identity(); err != nil {
		return nil, port("the Git identity", err)
	}
	if f.Hooks.Have, err = o.Git.WorktreeHooksPath(o.Dir); err != nil {
		return nil, port("the hook path", err)
	}
	tracked, err := o.Git.Files(o.Branch)
	if err != nil {
		return nil, port("the files of "+o.Branch, err)
	}
	f.Hooks.Tracked = slices.ContainsFunc(tracked, func(p string) bool { return strings.HasPrefix(p, ".githooks/") })
	f.Hooks.Own, f.Hooks.None = filepath.Join(o.Dir, ".githooks"), os.DevNull
	for _, s := range deps(tracked) {
		program, args, extra := ask(s.marker)
		dir := filepath.Join(o.Dir, filepath.FromSlash(s.folder))
		d := depFact{Path: path.Join(s.folder, s.marker), Folder: dir, Program: program,
			Ask:     strings.Join(append([]string{program}, args...), " "),
			Install: strings.Join(append([]string{s.program}, s.args...), " ")}
		res, err := o.Programs(dir, append(slices.Clone(o.Env), extra...)).Run(program, args, "")
		d.Started, d.Exit, d.Output = err == nil, res.Exit, strings.TrimSpace(res.Stderr+"\n"+res.Stdout)
		if err != nil {
			d.Output = err.Error()
		}
		f.Deps = append(f.Deps, d)
	}
	return findings(f)
}

// findings lets ready.cue turn the facts into findings, and gives each its stamp.
func findings(f facts) ([]msg.Finding, error) {
	v := cuecontext.New().CompileString(readyRules)
	if err := v.Err(); err != nil {
		return nil, refusal("worktree.check.rules", "the rules of the readiness check do not compile: "+err.Error(),
			"ready.cue as built into SE", "fix se/internal/vc/worktree/ready.cue")
	}
	v = v.FillPath(cue.ParsePath("facts"), f)
	if err := v.LookupPath(cue.ParsePath("facts")).Validate(cue.Concrete(true)); err != nil {
		return nil, refusal("worktree.check.facts", "the facts of the readiness check break their shape: "+err.Error(),
			"facts as #Facts in ready.cue defines them", "fix the collector in se/internal/vc/worktree/ready.go")
	}
	type finding struct {
		ID, Rule, Severity, Path, Cause, Expectation, Remedy, Link string
	}
	var got []finding
	fv := v.LookupPath(cue.ParsePath("findings"))
	if err := fv.Validate(cue.Concrete(true)); err != nil {
		return nil, refusal("worktree.check.rules", "the rules of the readiness check give no findings: "+err.Error(),
			"findings as #Finding in ready.cue defines them", "fix se/internal/vc/worktree/ready.cue")
	}
	if err := fv.Decode(&got); err != nil {
		return nil, refusal("worktree.check.rules", "the findings of the readiness check cannot be read: "+err.Error(),
			"findings as #Finding in ready.cue defines them", "fix se/internal/vc/worktree/ready.cue")
	}
	var out []msg.Finding
	for _, g := range got {
		m := msg.Finding{Stamp: msg.Stamp{Type: "finding", V: msg.Version("finding")}, ID: g.ID, Rule: g.Rule,
			Severity: g.Severity, Path: g.Path, Cause: g.Cause, Expectation: g.Expectation, Remedy: g.Remedy, Link: g.Link}
		if err := m.Check(); err != nil {
			return nil, refusal("worktree.check.rules", "a finding of the readiness check breaks its type: "+err.Error(),
				"each finding as #Finding in contracts.cue defines it", "fix se/internal/vc/worktree/ready.cue")
		}
		out = append(out, m)
	}
	return out, nil
}

// dropped gives what Environment drops from env: each variable by its name, and each PATH folder (R6).
func dropped(env []string, venv func(dir string) bool) []string {
	kept := Environment(env, venv)
	out := []string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		if strings.ToUpper(k) != "PATH" {
			if !slices.Contains(kept, kv) {
				out = append(out, k)
			}
			continue
		}
		var keep []string
		for _, kk := range kept {
			if kk2, kv2, _ := strings.Cut(kk, "="); kk2 == k {
				keep = filepath.SplitList(kv2)
			}
		}
		for _, d := range filepath.SplitList(v) {
			if d != "" && !slices.Contains(keep, d) {
				out = append(out, "the "+k+" folder "+d)
			}
		}
	}
	return out
}
