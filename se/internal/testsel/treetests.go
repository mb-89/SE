package testsel

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
)

// A test that walks a folder outside its own package reads files that no build names, so its result can change when a file
// comes or goes there. The code of the test says which folder: a path that climbs out of the package.

// walksFolder is a sign in a test's code that it reads whatever a folder holds. A door on the tree (files.Real) is none: such a
// test names the files that it reads, and among them is the longest run of SE.
var walksFolder = regexp.MustCompile(`\bWalkDir\(|\bfilepath\.Walk\(|\bCopyFS\(|\bGlob\(|\bReadDir\(|"ls-files"`)

// climbs is a path in the code that leads out of its folder: "../../stories", or the parts of a Join: "..", "..", "stories".
var climbs = regexp.MustCompile("[\"`]\\.\\.(?:/[^\"`\n]*)?[\"`](?:\\s*,\\s*[\"`][^\"`\n]*[\"`])*")

var aText = regexp.MustCompile("[\"`]([^\"`\n]*)[\"`]")

// foldersRead gives the folders outside its own, and the patterns of files, that the test file p with the code b walks, from
// the top of the repository; "." is the whole tree.
func foldersRead(p string, b []byte) []string {
	if !walksFolder.Match(b) {
		return nil
	}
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

// cameOrWent gives those of the changed files that the commit base does not have, or that are gone since.
func cameOrWent(x sio.IO, base string, changed []string) []string {
	if len(changed) == 0 {
		return nil
	}
	had, err := x.VCS.Files(base)
	if err != nil {
		return nil
	}
	was := map[string]bool{}
	for _, p := range had {
		was[p] = true
	}
	return slices.DeleteFunc(slices.Clone(changed), func(p string) bool {
		_, err := x.Files.Read(p)
		return was[p] && err == nil
	})
}

// treeTests gives the Go test files that walk a folder in which one of the files came or went.
func treeTests(x sio.IO, moved []string) map[string]bool {
	out := map[string]bool{}
	if len(moved) == 0 {
		return out
	}
	files, err := x.VCS.Files("HEAD")
	if err != nil {
		return out
	}
	for _, p := range slices.Concat(files, moved) {
		if !strings.HasSuffix(p, "_test.go") || slices.Contains(strings.Split(p, "/"), "testdata") {
			continue
		}
		b, err := x.Files.Read(p)
		if err != nil {
			continue
		}
		out[p] = slices.ContainsFunc(foldersRead(p, b), func(dir string) bool {
			return slices.ContainsFunc(moved, func(m string) bool {
				like, _ := path.Match(dir, m)
				return dir == "." || like || strings.HasPrefix(m, dir+"/")
			})
		})
		if !out[p] {
			delete(out, p)
		}
	}
	return out
}
