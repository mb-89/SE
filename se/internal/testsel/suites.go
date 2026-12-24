package testsel

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/io/doorset"
	"se/internal/io/notchecked"
)

// ioSuitesPath keeps, per I/O module, the hash of its files at the last pass of its suite against the real module
// (C41 io-suites/1, ST1.9: `suite: {<module>: {hash: <sha256>}}`).
const (
	ioSuitesPath   = checks.SuitesPath
	ioSuitesFormat = "io-suites/1"
)

// IOStale says whether the I/O module's files (its folder: code, contract suite) differ from the hash of its last
// real pass (F39). With no pass kept, nobody knows: notchecked.NotChecked.
func IOStale(x doorset.IO, module, folder string) (bool, error) {
	not := notchecked.NotChecked{Input: ioSuitesPath, Remedy: "run the suite of " + module + " against the real module, and keep its hash in " + ioSuitesPath}
	b, err := x.Files.Read(ioSuitesPath)
	if err != nil {
		not.Err = err
		return false, not
	}
	var file struct {
		Format string `yaml:"format"`
		Suite  map[string]struct {
			Hash string `yaml:"hash"`
		} `yaml:"suite"`
	}
	if not.Err = api.YAML(ioSuitesPath, ioSuitesFormat, b, &file); not.Err != nil {
		return false, not
	}
	last := file.Suite[module].Hash
	if last == "" {
		not.Input = "the pass of " + module + " in " + ioSuitesPath
		return false, not
	}
	now, err := moduleHash(x, folder)
	return err == nil && now != last, err
}

// moduleHash is the hash of the files of the folder in the work tree, each by its path and bytes.
func moduleHash(x doorset.IO, folder string) (string, error) {
	committed, err := x.VCS.Files("HEAD")
	if err != nil {
		return "", err
	}
	changed, err := x.VCS.Changed("HEAD")
	if err != nil {
		return "", err
	}
	prefix := strings.TrimSuffix(folder, "/") + "/"
	var paths []string
	for _, p := range slices.Compact(slices.Sorted(slices.Values(append(committed, changed...)))) {
		if _, err := x.Files.Read(p); err == nil && strings.HasPrefix(p, prefix) {
			paths = append(paths, p)
		}
	}
	return filesHash(x.Files, paths)
}

// IOStaleCall is the call E7.io_stale {module, folder} -> true or false (F39).
func IOStaleCall(x doorset.IO, args json.RawMessage) (any, error) {
	var a struct{ Module, Folder string }
	if err := json.Unmarshal(args, &a); err != nil || a.Module == "" || a.Folder == "" {
		return nil, fmt.Errorf("io_stale needs a module and its folder")
	}
	return IOStale(x, a.Module, a.Folder)
}
