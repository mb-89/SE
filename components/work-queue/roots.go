// se:template se/go-package 1.0.0

package workqueue

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
	"kern/v4/home"
)

// The sources a root of the work root comes from, in the order they are asked.
const (
	FromHost     = "host"     // the host's working directories: the project and the folders added to it
	FromCloud    = "cloud"    // a cloud session's sources, checked out side by side
	FromOverride = "override" // the work root's se.toml [work] repositories, for a host without roots
)

// Root is one repository of the work root: <owner>/<repository>, the folder it was found in ("" for
// the override) and the source that named it.
type Root struct {
	Repo   string `json:"repo"`
	Path   string `json:"path,omitempty"`
	Source string `json:"source"`
}

// Env reads one environment variable; a test replaces it.
var Env = os.Getenv

// Origin answers the <owner>/<repository> the checkout at dir's origin names, "" where it names
// none or dir is no checkout; a test replaces it.
var Origin = func(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return ""
	}
	h, err := home.Of(context.Background(), dir)
	if err != nil {
		return ""
	}
	return h.Tracker()
}

// Settings is what the work root's se.toml says to the queue: the override of the repositories,
// the worker limits and the integration branch.
type Settings struct {
	Repositories []string `toml:"repositories"`
}

type manifest struct {
	Work    Settings `toml:"work"`
	Workers struct {
		Local *int `toml:"local"`
		Cloud *int `toml:"cloud"`
	} `toml:"workers"`
}

// LocalWorkers is the worker limit on a local device where se.toml [workers] local is unset
// (work_tickets.py LOCAL_WORKERS).
const LocalWorkers = 4

// readManifest reads the se.toml at dir, the zero value where there is none.
func readManifest(dir string) (manifest, error) {
	var m manifest
	data, err := os.ReadFile(filepath.Join(dir, "se.toml"))
	if os.IsNotExist(err) {
		return m, nil
	}
	if err != nil {
		return m, err
	}
	if err := toml.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("%s: %v", filepath.Join(dir, "se.toml"), err)
	}
	return m, nil
}

// Cloud is whether the queue runs in a Claude Code cloud session.
func Cloud() bool { return Env("CLAUDE_CODE_REMOTE") == "true" }

// Limit is the worker limit se.toml at dir sets for here: [workers] cloud in the cloud (below 0
// where unset: no limit), [workers] local elsewhere (LocalWorkers where unset).
func Limit(dir string) (int, error) {
	m, err := readManifest(dir)
	if err != nil {
		return 0, err
	}
	if Cloud() {
		if m.Workers.Cloud == nil {
			return -1, nil
		}
		return *m.Workers.Cloud, nil
	}
	if m.Workers.Local == nil {
		return LocalWorkers, nil
	}
	return *m.Workers.Local, nil
}

// Roots derives the work root of the checkout at dir: the repositories the host opened, not a
// stored list. Under Claude Code they are its working directories, the project and the folders
// added to it (CLAUDE_ADDITIONAL_DIRECTORIES); in a cloud session also the sources checked out side
// by side with the project; each folder resolves to the repository its origin names. A clone made
// only to read lies in no root, so it is no work. Where the host names no root, se.toml [work]
// repositories is the override; a bare name lies beside the home dir's origin names. Without
// either it refuses, naming why.
func Roots(dir string) ([]Root, error) {
	var out []Root
	seen := map[string]bool{}
	add := func(path, source string) {
		repo := Origin(path)
		if repo == "" || seen[strings.ToLower(repo)] {
			return
		}
		seen[strings.ToLower(repo)] = true
		out = append(out, Root{Repo: repo, Path: path, Source: source})
	}
	if Env("CLAUDECODE") != "" || Env("CLAUDE_PROJECT_DIR") != "" {
		project := Env("CLAUDE_PROJECT_DIR")
		if project == "" {
			project = dir
		}
		add(project, FromHost)
		for _, extra := range filepath.SplitList(Env("CLAUDE_ADDITIONAL_DIRECTORIES")) {
			if extra != "" {
				add(extra, FromHost)
			}
		}
		if Cloud() {
			siblings, _ := os.ReadDir(filepath.Dir(project))
			names := make([]string, 0, len(siblings))
			for _, s := range siblings {
				if s.IsDir() {
					names = append(names, s.Name())
				}
			}
			sort.Strings(names)
			for _, name := range names {
				add(filepath.Join(filepath.Dir(project), name), FromCloud)
			}
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	m, err := readManifest(dir)
	if err != nil {
		return nil, err
	}
	if len(m.Work.Repositories) == 0 {
		return nil, fmt.Errorf("no work root: the host opened no repository here and %s names no [work] repositories; "+
			"open the repositories being worked on, or set [work] repositories", filepath.Join(dir, "se.toml"))
	}
	owner := ""
	for _, name := range m.Work.Repositories {
		if !strings.Contains(name, "/") && owner == "" {
			full := Origin(dir)
			if full == "" {
				return nil, fmt.Errorf("[work] repositories in %s names %s bare, and %s's origin names no owner it lies beside",
					filepath.Join(dir, "se.toml"), name, dir)
			}
			owner, _, _ = strings.Cut(full, "/")
		}
		repo := name
		if !strings.Contains(name, "/") {
			repo = owner + "/" + name
		}
		if !seen[strings.ToLower(repo)] {
			seen[strings.ToLower(repo)] = true
			out = append(out, Root{Repo: repo, Source: FromOverride})
		}
	}
	return out, nil
}

// RootsText is the work root as `se work-queue --roots` prints it: one repository a line with
// its source and its folder.
func RootsText(roots []Root) string {
	var b strings.Builder
	for _, r := range roots {
		line := r.Repo + " (" + r.Source
		if r.Path != "" {
			line += ", " + r.Path
		}
		b.WriteString(line + ")\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// rootsJSON is the roots as JSON, for the component's output and --roots --json.
func rootsJSON(roots []Root) string {
	data, _ := json.MarshalIndent(roots, "", "  ")
	return string(data)
}
