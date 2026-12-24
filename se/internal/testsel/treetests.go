package testsel

import (
	"errors"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/doorset"
)

// A test that walks a folder outside its own package reads files that no build names, so its result can change when a file
// comes or goes there. The code of its package says which folder: a path that climbs out of the package.

// walksFolder is a sign in a test's code that it reads whatever a folder holds. A door on the tree (files.Real) is none,
// on purpose: such a test names the files that it reads. TestCases of se/tests is one: it runs for minutes, and it reads only
// its own tables, which its package holds.
var walksFolder = regexp.MustCompile(`\bWalkDir\(|\bfilepath\.Walk\(|\bCopyFS\(|\bGlob\(|\bReadDir\(|"ls-files"`)

// climbs is a path in the code that leads out of its folder: "../../stories", or the parts of a Join: "..", "..", "stories".
var climbs = regexp.MustCompile("[\"`]\\.\\.(?:/[^\"`\n]*)?[\"`](?:\\s*,\\s*[\"`][^\"`\n]*[\"`])*")

var aText = regexp.MustCompile("[\"`]([^\"`\n]*)[\"`]")

// outside gives the folders outside its own, and the patterns of files, that the code b of the file p names, from the top of the
// repository; "." is the whole tree.
func outside(p string, b []byte) []string {
	var out []string
	for _, l := range climbs.FindAllString(string(b), -1) {
		var parts []string
		for _, m := range aText.FindAllStringSubmatch(l, -1) {
			parts = append(parts, m[1])
		}
		to := parts[0]
		if to == ".." {
			to = path.Join(parts...)
		}
		if to = path.Join(path.Dir(p), to); to != ".." && !strings.HasPrefix(to, "../") && !slices.Contains(out, to) {
			out = append(out, to)
		}
	}
	return out
}

// aTest is a test in a Go file.
var aTest = regexp.MustCompile(`(?m)^func Test`)

// foldersRead gives for each test file of a package that walks a folder what it can walk. The files of a package share their
// names: one holds the walk and another the path. So a file that walks can walk each folder that the package names, and where
// a file with no test walks, each test of the package can.
func foldersRead(pkg map[string][]byte) map[string][]string {
	var folders []string
	shared := false
	for _, p := range slices.Sorted(maps.Keys(pkg)) {
		for _, d := range outside(p, pkg[p]) {
			if !slices.Contains(folders, d) {
				folders = append(folders, d)
			}
		}
		shared = shared || walksFolder.Match(pkg[p]) && !aTest.Match(pkg[p])
	}
	out := map[string][]string{}
	for p, b := range pkg {
		if len(folders) > 0 && aTest.Match(b) && (shared || walksFolder.Match(b)) {
			out[p] = folders
		}
	}
	return out
}

// cameOrWent gives those of the changed files that the commit base does not have, or that are gone since.
func cameOrWent(x doorset.IO, base string, changed []string) ([]string, error) {
	if len(changed) == 0 {
		return nil, nil
	}
	had, err := x.VCS.Files(base)
	if err != nil {
		return nil, err
	}
	was := map[string]bool{}
	for _, p := range had {
		was[p] = true
	}
	return slices.DeleteFunc(slices.Clone(changed), func(p string) bool {
		_, err := x.Files.Read(p)
		return was[p] && err == nil
	}), nil
}

// walked gives the Go test files that the changed files reach though no build says so: those that walk a folder in which one came
// or went, and those that the list of the project names.
func walked(x doorset.IO, base string, changed []string) (map[string]bool, error) {
	moved, err := cameOrWent(x, base, changed)
	if err != nil {
		return nil, err
	}
	out, err := treeTests(x, moved)
	if err != nil {
		return nil, err
	}
	maps.Copy(out, readers(x, changed))
	return out, nil
}

// treeTests gives the Go test files that walk a folder in which one of the files came or went.
func treeTests(x doorset.IO, moved []string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(moved) == 0 {
		return out, nil
	}
	files, err := x.VCS.Files("HEAD")
	if err != nil {
		return nil, err
	}
	pkgs := map[string]map[string][]byte{}
	for _, p := range slices.Concat(files, moved) {
		if !strings.HasSuffix(p, "_test.go") || slices.Contains(strings.Split(p, "/"), "testdata") {
			continue
		}
		b, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		d := path.Dir(p)
		if pkgs[d] == nil {
			pkgs[d] = map[string][]byte{}
		}
		pkgs[d][p] = b
	}
	for _, pkg := range pkgs {
		for p, folders := range foldersRead(pkg) {
			if slices.ContainsFunc(folders, func(dir string) bool {
				return slices.ContainsFunc(moved, func(m string) bool {
					like, _ := path.Match(dir, m)
					return dir == "." || like || strings.HasPrefix(m, dir+"/")
				})
			}) {
				out[p] = true
			}
		}
	}
	return out, nil
}
