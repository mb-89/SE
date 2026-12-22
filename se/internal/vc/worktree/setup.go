// Package worktree makes a fresh Git worktree ready for a worker in one step (WE1.1, DEC-U29): its own branch from
// a base, the project's own hooks, a Git identity that commits, the dependencies installed, and an environment
// with nothing that binds to another project. Ready, or nothing left behind.
package worktree

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/msg"
)

// Options are what Setup needs.
type Options struct {
	VCS      sio.VersionControl // the repository's port, on its main checkout
	Identity sio.Identity       // the identity door: Setup reads it and never sets it (VC1 D4)
	Repo     string             // the folder of the main checkout
	Dir      string             // the folder of the new worktree: Folder(state, Branch)
	Branch   string             // the new branch
	Base     string             // the ref the branch starts at
	Env      []string           // the caller's environment, "KEY=value"
	// Programs gives the programs port that runs in the folder dir with the environment env (the real one is
	// programs.Real{Dir: dir, Env: env}).
	Programs func(dir string, env []string) sio.Programs
	// Venv says whether a folder of PATH is the program folder of a virtual environment (a bin or Scripts folder
	// with a pyvenv.cfg beside it). nil: only the folders below VIRTUAL_ENV and CONDA_PREFIX count.
	Venv func(dir string) bool
}

// Ready is a worktree a worker can start in: its folder, its branch, the environment to start the worker with,
// and the steps done, in order.
type Ready struct {
	Dir, Branch string
	Env         []string
	Steps       []string
}

// Folder gives the folder of a branch's worktree: <state>/worktrees/<branch with / as ->, in the state folder of
// the workspace (statedir.Root), never in the repository (W3).
func Folder(state, branch string) string {
	return filepath.Join(state, "worktrees", strings.ReplaceAll(branch, "/", "-"))
}

func refuse(cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{Cause: cause, Expectation: expectation, Remedy: remedy}
}

// Setup makes the worktree ready in one step. It checks everything it can before it changes anything; a step
// that fails after the worktree is made removes the worktree and its branch again (W8).
func Setup(o Options) (Ready, error) {
	if o.VCS == nil || o.Identity == nil || o.Programs == nil || o.Branch == "" || o.Base == "" || o.Dir == "" || o.Repo == "" {
		return Ready{}, refuse("the worktree setup is missing an option", "a port, the repository, the folder, the branch and the base",
			"give each option of worktree.Options")
	}
	if err := statedir.Outside(o.Dir, o.Repo, "the worktree folder"); err != nil {
		return Ready{}, refuse(fmt.Sprintf("the worktree folder %s is inside the repository %s", o.Dir, o.Repo),
			"a worktree folder in SE's state folder, outside the repository", "use worktree.Folder with the state folder")
	}
	name, email, err := o.Identity.Identity()
	if err != nil {
		return Ready{}, err
	}
	if name == "" || email == "" {
		return Ready{}, refuse("Git has no identity: a worker in this worktree could not commit",
			"a Git name and email set by the person; SE never makes one up",
			`run git config --global user.name "<your name>" and git config --global user.email "<your email>", then start again`)
	}
	branches, err := o.VCS.Branches()
	if err != nil {
		return Ready{}, err
	}
	if slices.Contains(branches, o.Branch) {
		return Ready{}, refuse("the branch "+o.Branch+" is there already", "a new branch for each worker: it may hold another worker's state",
			"give a new branch name, or remove the old worktree and its branch first")
	}
	tracked, err := o.VCS.Files(o.Base)
	if err != nil {
		return Ready{}, refuse("the base "+o.Base+" cannot be read: "+err.Error(), "a base ref the repository has",
			"give a branch, tag or commit of the repository")
	}
	steps := deps(tracked)

	if err := o.VCS.AddWorktree(o.Dir, o.Branch, o.Base); err != nil {
		return Ready{}, refuse("the worktree cannot be made: "+err.Error(), "a folder and a branch that are not there yet",
			"remove the folder "+o.Dir+", or give a new branch name")
	}
	r := Ready{Dir: o.Dir, Branch: o.Branch, Env: Environment(o.Env, o.Venv)}
	r.Steps = append(r.Steps, fmt.Sprintf("worktree %s on %s from %s", o.Dir, o.Branch, o.Base))
	undo := func(err error) (Ready, error) {
		if e := o.VCS.RemoveWorktree(o.Dir); e != nil {
			return Ready{}, errors.Join(err, fmt.Errorf("the worktree %s is left: %w", o.Dir, e))
		}
		if e := o.VCS.BranchDelete(o.Branch); e != nil {
			return Ready{}, errors.Join(err, fmt.Errorf("the branch %s is left: %w", o.Branch, e))
		}
		return Ready{}, err
	}

	hooks, what := "", "hooks: none (the project tracks no .githooks folder)"
	if slices.ContainsFunc(tracked, func(p string) bool { return strings.HasPrefix(p, ".githooks/") }) {
		hooks = filepath.Join(o.Dir, ".githooks")
		what = "hooks: " + hooks
	}
	if err := o.VCS.WorktreeHooks(o.Dir, hooks); err != nil {
		return undo(refuse("the worktree's hooks cannot be set: "+err.Error(), "the project's own hooks, for this worktree only",
			"check that Git can write the repository's settings"))
	}
	r.Steps = append(r.Steps, what)

	for _, s := range steps {
		dir := filepath.Join(o.Dir, filepath.FromSlash(s.folder))
		line := strings.Join(append([]string{s.program}, s.args...), " ")
		res, err := o.Programs(dir, r.Env).Run(s.program, s.args, "")
		switch {
		case err != nil:
			return undo(refuse(line+" cannot run: "+err.Error(), s.program+" installed, for the "+s.marker+" of the project",
				"install "+s.program+" with RUNME setup repair, then start again"))
		case res.Exit != 0:
			out := strings.TrimSpace(res.Stderr + "\n" + res.Stdout)
			return undo(refuse(fmt.Sprintf("%s failed in %s (exit %d): %s", line, dir, res.Exit, out),
				"the dependencies of "+s.marker+" install from the lock file", "fix the cause in the project, then start again"))
		}
		r.Steps = append(r.Steps, line+" in "+dir)
	}
	return r, nil
}

// step is one dependency step: a program run in a folder of the worktree for a marker file.
type step struct {
	folder, marker, program string
	args                    []string
}

// markers gives the marker files and their steps, in order (W6).
func markers() []step {
	return []step{
		{marker: "go.mod", program: "go", args: []string{"mod", "download"}},
		{marker: "uv.lock", program: "uv", args: []string{"sync", "--frozen"}},
		{marker: "package-lock.json", program: "npm", args: []string{"ci"}},
	}
}

// deps gives one step per marker file at the top or in a top-level folder: the top first, then the folders by name.
func deps(tracked []string) []step {
	var out []step
	for _, p := range tracked {
		folder, base := path.Split(p)
		folder = strings.TrimSuffix(folder, "/")
		if strings.Contains(folder, "/") {
			continue
		}
		for _, m := range markers() {
			if m.marker == base {
				m.folder = folder
				out = append(out, m)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b step) int {
		if a.folder != b.folder {
			return strings.Compare(a.folder, b.folder)
		}
		return index(a.marker) - index(b.marker)
	})
	return out
}

func index(marker string) int {
	return slices.IndexFunc(markers(), func(m step) bool { return m.marker == marker })
}

// bound says whether a variable binds a program to another project (W7); GIT_CONFIG* is a prefix.
func bound(key string) bool {
	return slices.Contains([]string{"VIRTUAL_ENV", "CONDA_PREFIX", "PYTHONPATH", "PYTHONHOME", "NODE_PATH"}, key) ||
		slices.Contains(vcs.Bound(), key) || strings.HasPrefix(key, "GIT_CONFIG")
}

// Environment gives the worker's environment: env without the variables that bind to another project, and with
// no PATH folder of another virtual environment. The rest stays, in its order.
func Environment(env []string, venv func(dir string) bool) []string {
	var roots []string
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		if (k == "VIRTUAL_ENV" || k == "CONDA_PREFIX") && v != "" {
			roots = append(roots, filepath.Clean(v))
		}
	}
	inVenv := func(dir string) bool {
		d := filepath.Clean(dir)
		for _, r := range roots {
			if d == r || strings.HasPrefix(d, r+string(filepath.Separator)) {
				return true
			}
		}
		return venv != nil && venv(dir)
	}
	out := []string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k) // Windows names are not case-sensitive
		if bound(up) {
			continue
		}
		if up == "PATH" {
			var keep []string
			for _, d := range filepath.SplitList(v) {
				if d != "" && !inVenv(d) {
					keep = append(keep, d)
				}
			}
			kv = k + "=" + strings.Join(keep, string(filepath.ListSeparator))
		}
		out = append(out, kv)
	}
	return out
}
