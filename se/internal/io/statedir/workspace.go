package statedir

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"regexp"
	"strings"
)

// notInFolder is what a workspace does not take from the name of its folder.
var notInFolder = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// Workspace gives the workspace of the project whose top folder is top: its base name, as letters, digits, - and
// _, and 8 hex digits of the SHA-256 of the full path, so that two projects of one folder name stay apart.
func Workspace(top string) string {
	base := strings.Trim(notInFolder.ReplaceAllString(filepath.Base(top), "-"), "-")
	if base == "" {
		base = "project"
	}
	sum := sha256.Sum256([]byte(top))
	return base + "-" + hex.EncodeToString(sum[:4])
}
