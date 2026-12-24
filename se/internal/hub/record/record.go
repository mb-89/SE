// Package record is the install record of the components: the setup writes it, and the hub starts what it names. It stands
// apart from the hub, for the setup needs no hub to write a file.
package record

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// File is the install record of the components (S3), which the installer (IN1.8) writes.
const File = "components.json"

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

	Parts []string `json:"-"` // the modules whose parts the program runs: the hub forwards their operations, and no file says it
}

// Key names the module version: one process runs for it.
func (c Component) Key() string { return c.Name + "@" + c.Version }

// Record is the install record components.json.
type Record struct {
	Components []Component `json:"components"`
}

// Read decodes an install record strictly: an unknown field is an error.
func Read(b []byte) (Record, error) {
	var r Record
	if err := Strict(b, &r); err != nil {
		return Record{}, fmt.Errorf("%s: %w", File, err)
	}
	return r, nil
}

// Strict decodes b into v and refuses an unknown field.
func Strict(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
