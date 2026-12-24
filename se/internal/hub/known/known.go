// Package known is what other modules know of the hub without asking it: how it names a workspace, how much a workspace may
// log, and the install record from which it starts the modules. A change of how the hub works reaches none of them.
package known

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// StreamMax is the size of the log stream of a workspace: 1 GB (LOG1.4 L1).
const StreamMax = 1 << 30

var notInName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// OnePart gives name as one part of a subject or of an account, with sep for the signs that it may not hold.
func OnePart(name, sep string) string { return notInName.ReplaceAllString(name, sep) }

// Workspace gives the workspace of the project whose top folder is top: its base name, as letters, digits, - and
// _, and 8 hex digits of the SHA-256 of the full path, so that two projects of one folder name stay apart.
func Workspace(top string) string {
	base := strings.Trim(OnePart(filepath.Base(top), "-"), "-")
	if base == "" {
		base = "project"
	}
	sum := sha256.Sum256([]byte(top))
	return base + "-" + hex.EncodeToString(sum[:4])
}

// RecordFile is the install record of the components (S3), which the installer (IN1.8) writes.
const RecordFile = "components.json"

// OwnModules is the folder of a project with the record of the modules that it has from folders of this machine (ST1.7).
// The hub looks there itself for each workspace whose top folder it knows.
const OwnModules = ".se/modules"

// Component is one entry of the install record.
type Component struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"` // the declared version, a plus and 8 hex of the program's SHA-256 (S4)
	Program      string   `json:"program"`
	Args         []string `json:"args,omitempty"` // the program's arguments: the module host's parts (MOD1.9.2)
	Hub          bool     `json:"hub"`            // the hub starts it; a side tool has false (S5)
	Names        []string `json:"names"`
	Dependencies []string `json:"dependencies"`
	Enabled      bool     `json:"enabled"`

	Parts []string `json:"-"` // the modules whose parts the program runs: the hub forwards their operations (forward)
	// Most is the longest wait before the next start after many ends; 0: that of a program that no call needs.
	Most time.Duration `json:"-"`
}

// Key names the module version: one process runs for it.
func (c Component) Key() string { return c.Name + "@" + c.Version }

// Record is the install record components.json.
type Record struct {
	Components []Component `json:"components"`
}

// ReadRecord decodes an install record strictly: an unknown field is an error.
func ReadRecord(b []byte) (Record, error) {
	var r Record
	if err := Decode(b, &r); err != nil {
		return Record{}, fmt.Errorf("%s: %w", RecordFile, err)
	}
	return r, nil
}

// Decode decodes b into v and refuses an unknown field.
func Decode(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
