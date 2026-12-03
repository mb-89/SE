package publiccheck

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// cleanStore is the blobs a check of a tree found no content hit in, kept in the repository's
// git directory per key of what decides a hit (cleanKey), so a later check of a tree neither reads
// nor matches a blob it has seen clean. Only "no content hit" is kept: a blob with a hit is read
// and matched every time, and file-name labels and allow entries are judged every time.
type cleanStore struct {
	path  string
	known map[string]bool
	added []string
}

// cleanFolder holds one file of blob ids per key, under the repository's common git directory.
const cleanFolder = "se-verdicts/public-check-clean"

// sources is this package's own code, which compiles the patterns and accepts their matches.
//
//go:embed *.go
var sources embed.FS

// codeDigest digests the code that decides a content hit: this package's sources and the version
// of every module the binary is built with, so a binary rebuilt for any other change keeps the
// store and one whose check changed starts a new one.
var codeDigest = sync.OnceValue(func() string {
	h := sha256.New()
	names, _ := fs.Glob(sources, "*.go")
	for _, name := range names {
		data, _ := sources.ReadFile(name)
		fmt.Fprintf(h, "%s\x00%d\x00", name, len(data))
		h.Write(data)
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		fmt.Fprintf(h, "%s\x00", info.GoVersion)
		for _, dep := range info.Deps {
			fmt.Fprintf(h, "%s\x00%s\x00%s\x00", dep.Path, dep.Version, dep.Sum)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
})

// cleanKey digests what decides whether a text has a content hit: the patterns, each label and
// expression, and the code that compiles them and accepts their matches (codeDigest).
func cleanKey(patterns []Pattern) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00", codeDigest())
	for _, p := range patterns {
		hint := ""
		if p.Hint != nil {
			hint = p.Hint.String()
		}
		fmt.Fprintf(h, "%s\x00%s\x00%s\x00", p.Label, p.Regex.String(), hint)
	}
	return hex.EncodeToString(h.Sum(nil))[:24]
}

// ownLineFolder holds, per set of LineMarkers, the commits whose tree carries one, and those whose
// tree does not marked by notOwn: OwnLine's answers, which never change for a commit.
const ownLineFolder = "se-verdicts/public-check-own-line"

const notOwn = "!"

// ownLineStore is OwnLine's store in repo's common git directory; nil where it has none.
func ownLineStore(repo Repo) *cleanStore {
	common, err := repo.CommonDir()
	if err != nil || common == "" {
		return nil
	}
	key := sha256.Sum256([]byte(strings.Join(LineMarkers, "\x00")))
	return loadClean(filepath.Join(common, filepath.FromSlash(ownLineFolder), hex.EncodeToString(key[:])[:24]))
}

// openClean is the store of repo's common git directory for patterns; nil where it has none.
func openClean(repo Repo, patterns []Pattern) *cleanStore {
	key := cleanKey(patterns)
	common, err := repo.CommonDir()
	if err != nil || common == "" {
		return nil
	}
	return loadClean(filepath.Join(common, filepath.FromSlash(cleanFolder), key))
}

// loadClean is the store kept in the file path, empty where it has none.
func loadClean(path string) *cleanStore {
	store := &cleanStore{path: path, known: map[string]bool{}}
	if data, err := os.ReadFile(store.path); err == nil {
		for _, sha := range strings.Fields(string(data)) {
			store.known[sha] = true
		}
	}
	return store
}

// clean is whether the blob sha is known to hold no content hit.
func (s *cleanStore) clean(sha string) bool { return s != nil && sha != "" && s.known[sha] }

// add notes the blob sha as holding no content hit.
func (s *cleanStore) add(sha string) {
	if s != nil && sha != "" && !s.known[sha] {
		s.known[sha] = true
		s.added = append(s.added, sha)
	}
}

// save appends the blobs this run found clean; a store that cannot be written is only slower. A
// new key's file removes the keys unused for a week.
func (s *cleanStore) save() {
	if s == nil || len(s.added) == 0 {
		return
	}
	folder := filepath.Dir(s.path)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return
	}
	if _, err := os.Stat(s.path); err != nil {
		if entries, err := os.ReadDir(folder); err == nil {
			for _, entry := range entries {
				if info, err := entry.Info(); err == nil && time.Since(info.ModTime()) > 7*24*time.Hour {
					os.Remove(filepath.Join(folder, entry.Name()))
				}
			}
		}
	}
	file, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer file.Close()
	file.WriteString(strings.Join(s.added, "\n") + "\n")
}
