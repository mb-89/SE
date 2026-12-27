package testsel

import (
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
)

// part is a module of the project with its contract (F29.c). The rows of modules.yaml tell of them; in a project without
// one, such as SE, each folder with a module.yaml of the format manifest/1 is a module.
type part struct {
	name, folder string
	suites       []string // the test files of the contract: while their tests pass, the contract holds
	contract     []string // the files of the contract: its suites, and in a module with a manifest that file and examples.cue
	io           bool     // its suite reaches git and the network, so it runs unsealed
	manifest     bool     // a module.yaml tells of it
}

// manifestName is the file that makes a folder a module; manifestMark is its line that names the format.
const manifestName = "module.yaml"

var manifestMark = regexp.MustCompile(`(?m)^template: *manifest/1\s*$`)

// contractTests says whether a test file of the name, in the folder of a module.yaml, is of the contract of the module.
func contractTests(name string) bool {
	return name == "contract_test.go" || name == "suite_test.go" || strings.HasSuffix(name, "_contract_test.go")
}

// partsOf gives the modules of the project, the inner one before the one around it. A module that has a manifest and no
// test of a contract has no suite: no result says that its contract holds, so its code counts for its users.
func partsOf(x sio.IO, changed []string) ([]part, error) {
	var out []part
	ms, err := checks.Modules(x.Files)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	for _, m := range ms {
		p := part{name: m.Name, folder: strings.TrimSuffix(m.Folder, "/"), io: m.IO}
		if m.Suite != "" {
			p.suites, p.contract = []string{m.Suite}, []string{m.Suite}
		}
		out = append(out, p)
	}
	if err == nil {
		return out, nil
	}
	files, _ := x.VCS.Files("HEAD")
	for _, f := range slices.Compact(slices.Sorted(slices.Values(slices.Concat(files, changed)))) {
		if path.Base(f) != manifestName || slices.Contains(strings.Split(f, "/"), "testdata") {
			continue
		}
		if b, err := x.Files.Read(f); err != nil || !manifestMark.Match(b) {
			continue
		}
		dir := path.Dir(f)
		p := part{name: dir, folder: dir, contract: []string{f, path.Join(dir, "examples.cue")}, manifest: true}
		names, _ := x.Files.List(dir)
		for _, c := range changed { // one that is gone was of the contract
			if path.Dir(c) == dir {
				names = append(names, path.Base(c))
			}
		}
		for _, n := range slices.Compact(slices.Sorted(slices.Values(names))) {
			if contractTests(n) {
				p.suites, p.contract = append(p.suites, path.Join(dir, n)), append(p.contract, path.Join(dir, n))
			}
		}
		out = append(out, p)
	}
	slices.SortStableFunc(out, func(a, b part) int { return len(b.folder) - len(a.folder) })
	return out, nil
}

// expects says whether the file f can hold what a test expects: a test file, or a file that is no code. A manifest is none:
// it is the contract of its own module only.
func expects(f string) bool {
	return strings.HasSuffix(f, "_test.go") || path.Ext(f) != ".go" && path.Base(f) != manifestName
}

// partOf gives the module whose folder holds the path p.
func partOf(parts []part, p string) (part, bool) {
	for _, m := range parts {
		if strings.HasPrefix(p, m.folder+"/") || m.folder == "." {
			return m, true
		}
	}
	return part{}, false
}

// holds says whether each test of the suites of p has a result that keeps the contract: ok says it of a test. A module
// with no such test keeps none.
func (p part) holds(known map[string][]goTest, ok func(ip string, t goTest) bool) bool {
	n := 0
	for ip, ts := range known {
		for _, t := range ts {
			if slices.Contains(p.suites, t.file) {
				if n++; !ok(ip, t) {
					return false
				}
			}
		}
	}
	return n > 0
}
