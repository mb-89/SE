package testsel

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	sio "se/internal/io"
)

// ioSuitesPath keeps, per I/O module, the hash of its files at the last pass of its suite against the real module
// (C41 io-suites/1, ST1.9: `suite: {<module>: {hash: <sha256>}}`).
const (
	ioSuitesPath   = ".se/io-suites.yaml"
	ioSuitesFormat = "io-suites/1"
)

// IOStale says whether the I/O module's files (its folder: code, contract suite) differ from the hash of its last
// real pass (F39). With no pass kept, or a file SE cannot read, it is not stale.
func IOStale(x sio.IO, module, folder string) bool {
	b, err := x.Files.Read(ioSuitesPath)
	if err != nil {
		return false
	}
	var file struct {
		Format string `yaml:"format"`
		Suite  map[string]struct {
			Hash string `yaml:"hash"`
		} `yaml:"suite"`
	}
	if api.YAML(ioSuitesPath, ioSuitesFormat, b, &file) != nil {
		return false
	}
	last := file.Suite[module].Hash
	now, err := moduleHash(x, folder)
	return last != "" && err == nil && now != last
}

// moduleHash is the hash of the files of the folder in the work tree, each by its path and bytes.
func moduleHash(x sio.IO, folder string) (string, error) {
	committed, err := x.VCS.Files("HEAD")
	if err != nil {
		return "", err
	}
	changed, err := x.VCS.Changed("HEAD")
	if err != nil {
		return "", err
	}
	prefix := strings.TrimSuffix(folder, "/") + "/"
	var b strings.Builder
	for _, p := range slices.Compact(slices.Sorted(slices.Values(append(committed, changed...)))) {
		if data, err := x.Files.Read(p); err == nil && strings.HasPrefix(p, prefix) {
			fmt.Fprintf(&b, "%s\x00%s\x00", p, hash(data))
		}
	}
	return hash([]byte(b.String())), nil
}

// IOStaleCall is the call E7.io_stale {module, folder} -> true or false (F39).
func IOStaleCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Module, Folder string }
	if err := json.Unmarshal(args, &a); err != nil || a.Module == "" || a.Folder == "" {
		return nil, fmt.Errorf("io_stale needs a module and its folder")
	}
	return IOStale(x, a.Module, a.Folder), nil
}
