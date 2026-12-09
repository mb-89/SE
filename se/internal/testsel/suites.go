package testsel

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
)

// ioSuitesPath keeps, per I/O module, the hash of its files at the last pass of its suite against the real module
// (C41 io-suites/1: `[<module>] hash = "<sha256>"`).
const ioSuitesPath = ".se/io-suites.toml"

// IOStale says whether the I/O module's files (its folder: code, contract suite) differ from the hash of its last
// real pass (F39). With no pass kept, or a file SE cannot read, it is not stale.
func IOStale(x sio.IO, module, folder string) bool {
	b, err := x.Files.Read(ioSuitesPath)
	if err != nil {
		return false
	}
	section, last := "", ""
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if s, ok := strings.CutPrefix(l, "["); ok {
			section = strings.TrimSuffix(s, "]")
		} else if k, v, ok := strings.Cut(l, "="); ok && section == module && strings.TrimSpace(k) == "hash" {
			last, _ = strconv.Unquote(strings.TrimSpace(v))
		}
	}
	now, err := moduleHash(x, folder)
	return last != "" && err == nil && now != last
}

// moduleHash is the hash of the files of the folder in the work tree, each by its path and bytes.
func moduleHash(x sio.IO, folder string) (string, error) {
	committed, err := x.Git.Files("HEAD")
	if err != nil {
		return "", err
	}
	changed, err := x.Git.Changed("HEAD")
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
