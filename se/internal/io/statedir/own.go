package statedir

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"se/internal/io/files"
)

// The runtime folders of the programs that are not the installed SE, and in each one the file with the path of its program.
const (
	ownFolders = "at"
	ownFile    = "program"
)

// Own gives the runtime folder of the program at path, which is not the installed SE, under the runtime folder run.
func Own(run, path string) string {
	sum := sha256.Sum256([]byte(path))
	return filepath.Join(run, ownFolders, hex.EncodeToString(sum[:8]))
}

// Claim names the program at path in its folder own, for the element owner, and removes the folders of programs that are
// gone.
func Claim(own, path, owner string) error {
	err := files.Private(own, map[string]string{ownFile: owner}).Write(ownFile, []byte(path), owner)
	all, _ := filepath.Glob(filepath.Join(filepath.Dir(own), "*", ownFile))
	for _, f := range all {
		if b, no := os.ReadFile(f); no == nil {
			_ = Leave(filepath.Dir(f), string(b))
		}
	}
	return err
}

// Leave removes the folder own of the program at path when that program is gone.
func Leave(own, path string) error {
	if !files.Gone(path) {
		return nil
	}
	return os.RemoveAll(own)
}
