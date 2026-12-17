// Package files is the files I/O module (C36): the real module on the disk and a fake that is a map.
// Both check the same rules: the owned paths of 6.2 (C02), the three areas SE may touch (Q16), and the read-only
// installation (C01).
package files

import (
	"fmt"
	"path"
	"strings"

	sio "se/internal/io"
)

// Owners maps an owned path to the element that owns it. A key that ends in "/" is a folder.
type Owners map[string]string

// Default gives the owned paths of the designs (6.2, designs.json "owns"), `.gitignore` included, which E2 writes at
// the project start (C41 use 3). The folders of SE's own code (designs.json "code": cli/, checks/, ...) are no paths
// of the person's project, so they are not here: a file there is the person's (CR-9 K4). `se` main hands the table to
// the module; a new table each call, so no caller changes another's.
func Default() Owners {
	return Owners{
		"process/": "E2 Session and state", "se.yaml": "E2 Session and state", ".se/sessions/": "E2 Session and state",
		"docs/changes/": "E2 Session and state", "docs/handover.md": "E2 Session and state", ".gitignore": "E2 Session and state",
		"AGENTS.md": "E3 Guidance", "docs/decisions/": "E3 Guidance", ".se/corrections.yaml": "E3 Guidance",
		".se/load-ledger": "E3 Guidance",
		"registry/":       "E4 Registry and CLI",
		".se/findings":    "E6 Checks", "modules.yaml": "E6 Checks", // .se/findings names the lock of the findings set: no file
		"se.lock":      "ST1 Settings",
		".se/results/": "E7 Test selection", ".se/io-suites.yaml": "E7 Test selection",
		"cliff.toml": "E8 Land and release", ".se/releases/": "E8 Land and release",
		".se/op.log": "E9 Learning", ".se/bench/": "E9 Learning",
		"docs/raid.md": "E9 Learning", "docs/retros/": "E9 Learning",
		".se/status.json": "Agent binding",
	}
}

// Local gives the machine-local paths of C41's table of stored formats: ignored by Git and never committed, whether
// a .gitignore lists them or not. A path that ends in "/" is a folder.
func Local() []string {
	return []string{".se/sessions/", ".se/op.log", ".se/results/",
		".se/load-ledger", ".se/bench/", ".se/status.json", "se.local.yaml"}
}

// IsLocal says whether p is one of the Local paths.
func IsLocal(p string) bool {
	for _, l := range Local() {
		if p == l || (strings.HasSuffix(l, "/") && strings.HasPrefix(p, l)) {
			return true
		}
	}
	return false
}

// Installer is the one element that writes the installation (C01).
const Installer = "E1 Installer"

// Owner names the element that owns p, or "" if no element does.
// Root is the key of the owner of every path that no other key names: the shortest prefix (SET1.1, documents).
const Root = "/"

func (o Owners) Owner(p string) string {
	best, owner := "", ""
	for k, v := range o {
		ok := p == k || k == Root || (strings.HasSuffix(k, "/") && strings.HasPrefix(p, k))
		if ok && len(k) > len(best) {
			best, owner = k, v
		}
	}
	return owner
}

// Rules are the checks both modules share.
type Rules struct {
	Owners  Owners
	Install string // absolute path of the installation; "" for none
	Home    string // absolute path of the person's home folder, where E1 writes the harness files (C23); "" for none
	Temp    string // absolute path of the temp folder; "" for none
	Repo    string // absolute path of the repository: an absolute path in it is a path of the repository
	// real gives the real path of an absolute path: every symbolic link resolved, as far as the path exists
	// (the E6 design: targets are resolved through symbolic links). nil: the path as it is.
	real func(p string) string
}

type area int

const (
	repo area = iota
	install
	temp
	home
)

// where cleans p and says which area it is in. A relative path is in the repository, and so is an absolute path
// in Repo; it is made relative. An absolute path and the areas are compared as real paths, so a path through a
// symbolic link (macOS /tmp and /var, a linked home folder) is in the area it leads to.
func (r Rules) where(p string) (string, area, error) {
	q := clean(p)
	out := &sio.Refused{Msg: p + " is outside the repository, the installation and the temp folder"}
	if !path.IsAbs(q) {
		if q == ".." || strings.HasPrefix(q, "../") {
			return "", 0, out
		}
		return q, repo, nil
	}
	q = r.realPath(q)
	// the most specific area wins: run from the home folder, the repository holds the installation (~/.se) and the
	// harness files (~/.claude). On a tie (the repository is the home folder) the other area wins (gate 8 r2, error 1)
	rel, inRepo := r.under(q, r.Repo)
	best, bestRel, found := area(0), "", false
	for _, a := range []struct {
		root string
		area area
	}{{r.Install, install}, {r.Temp, temp}, {r.Home, home}} {
		if sub, ok := r.under(q, a.root); ok && (!inRepo || len(sub) <= len(rel)) {
			if !found || len(sub) < len(bestRel) {
				best, bestRel, found = a.area, sub, true
			}
		}
	}
	switch {
	case found:
		return q, best, nil
	case inRepo:
		return rel, repo, nil
	}
	return "", 0, out
}

// realPath gives the real path of the absolute path p.
func (r Rules) realPath(p string) string {
	if r.real == nil {
		return p
	}
	return r.real(p)
}

// under gives the real path q relative to the folder root, when q is in root ("" is no folder).
func (r Rules) under(q, root string) (string, bool) {
	if root == "" {
		return "", false
	}
	root = r.realPath(clean(root))
	if q == root {
		return ".", true
	}
	return strings.CutPrefix(q, strings.TrimSuffix(root, "/")+"/")
}

// within says whether the absolute path p is in the temp folder or in one of dirs (sio.Files.Within).
func (r Rules) within(p string, dirs []string) bool {
	q := clean(p)
	if !path.IsAbs(q) {
		return false
	}
	q = r.realPath(q)
	for _, d := range append([]string{r.Temp}, dirs...) {
		if _, ok := r.under(q, d); ok {
			return true
		}
	}
	return false
}

// clean cleans a path with "/" for every separator.
func clean(p string) string { return path.Clean(strings.ReplaceAll(p, "\\", "/")) }

// rel gives p as a path of the repository (sio.Files.Rel).
func (r Rules) rel(p string) (string, error) {
	q, a, err := r.where(p)
	if err != nil || a != repo {
		return "", &sio.Refused{Msg: p + " is outside the repository"}
	}
	return q, nil
}

// oneLine checks the line of an append: one line, with no line break in it.
func oneLine(p, line string) error {
	if strings.ContainsAny(line, "\r\n") {
		return &sio.Refused{Msg: "an append to " + p + " is one line"}
	}
	return nil
}

// canWrite checks a write of p by the element by.
func (r Rules) canWrite(p, by string) (string, error) {
	q, a, err := r.where(p)
	if err != nil {
		return "", err
	}
	switch a {
	case install, home:
		if by != Installer {
			return "", &sio.Refused{Msg: fmt.Sprintf("%s is in the installation; only %s writes there", p, Installer)}
		}
	case repo:
		if o := r.Owners.Owner(q); o != by {
			if o == "" {
				o = "no element"
			}
			return "", &sio.Refused{Msg: fmt.Sprintf("%s is owned by %s", q, o)}
		}
	}
	return q, nil
}
