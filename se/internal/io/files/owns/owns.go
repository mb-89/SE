// Package owns says who owns which path, and what a write may touch: the rules that the files on the disk and the fake check alike
// (package files). It also reads a folder as a whole. A module that opens no file itself needs no more.
package owns

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"se/internal/io/port"
)

// Owners maps an owned path to the element that owns it. A key that ends in "/" is a folder.
type Owners map[string]string

// Installer is the one module that writes the installation (C01).
const Installer = "install"

// Root is the key of the owner of every path that no other key names: the shortest prefix (SET1.1, documents).
const Root = "/"

// Owner names the element that owns p, or "" if no element does.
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

// TempMark is in the name of each temp file that a write of this door makes: .<file>.tmp-<number>. Git never adds a file
// with such a name (exclude).
const TempMark = ".tmp-"

// Folder gives the folder dir of this machine as a read-only file system, for a reader that takes an fs.FS (such
// as the benchmark's recording folder).
func Folder(dir string) fs.FS { return os.DirFS(dir) }

// TreeHash gives the SHA-256 of files as hex: over each of the paths in their order, as its path, its size and its bytes.
func TreeHash(read func(p string) ([]byte, error), paths []string) (string, error) {
	h := sha256.New()
	for _, p := range paths {
		b, err := read(p)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", p, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Below gives the files below the folder dir, which ends in /, relative to it; none for no folder. A name that is neither a file nor a
// folder that can be read, such as a link to nothing, is an error, or skip passes over it.
func Below(f port.Tree, dir string, skip bool) (out []string, err error) {
	var walk func(rel string) error
	walk = func(rel string) error {
		names, err := f.List(dir + rel)
		if err != nil {
			return err
		}
		for _, n := range names {
			_, file := f.Read(dir + rel + n)
			if file == nil {
				out = append(out, rel+n)
				continue
			}
			switch folder := walk(rel + n + "/"); {
			case folder == nil || skip && errors.Is(folder, port.ErrNotFound):
			case skip:
				return folder
			default:
				return fmt.Errorf("%w; %w", file, folder)
			}
		}
		return nil
	}
	_, err = f.List(dir)
	if errors.Is(err, port.ErrNotFound) {
		return nil, nil
	}
	if err == nil {
		err = walk("")
	}
	return out, err
}
