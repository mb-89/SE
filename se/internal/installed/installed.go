// Package installed is how SE reads its installation (~/.se): the lock file apm.lock that the installer writes, the
// upgrades that wait, and what is not in force. It only reads, and it knows no installer: another program may write the
// lock file (C01).
package installed

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"

	"se/internal/agent/register"
	sio "se/internal/io"
	"se/internal/io/releases"
)

// LockName is the name of the lock file in the installation folder (C01).
const LockName = "apm.lock"

// Packages are the components SE installs through the system package manager, in the order of the report: Git only
// (CR-13 #828, #829: SE checks its prose rules itself and has no Git hook).
func Packages() []string { return []string{"git"} }

// TestedOn gives the operating systems the suites of the installed release ran on (C01 use 4): SE is built and
// tested on Linux (C44).
func TestedOn() []string { return []string{"linux"} }

// Component is one package SE installed, or found on the machine before (a removal keeps that one).
type Component struct {
	Version string `json:"version"`
	Source  string `json:"source"`
	Before  bool   `json:"before,omitempty"`
}

// Lock is the lockfile of the installation (C01): the SE release, the harnesses SE is registered in, the packages,
// and one SHA-256 per installed file.
type Lock struct {
	Format     string               `json:"format"`
	SE         string               `json:"se,omitempty"`
	Harnesses  []string             `json:"harnesses,omitempty"`
	TestedOn   []string             `json:"tested_on,omitempty"`
	Components map[string]Component `json:"components"`
	Files      map[string]string    `json:"files"`
}

// Read reads the lock file of the installation of x; with no installation, or none yet, it gives an empty lock.
func Read(x sio.IO) (Lock, error) {
	l := Lock{Format: "apm-lock/1", Components: map[string]Component{}, Files: map[string]string{}}
	if x.Install == "" { // no installation known: nothing installed
		return l, nil
	}
	b, err := x.Files.Read(x.Install + "/" + LockName)
	if errors.Is(err, sio.ErrNotFound) {
		return l, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &l)
	}
	return l, err
}

// Sum is the SHA-256 of b in hex, as the lock file has it.
func Sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Upgrades gives the pending upgrades of the installation ("se 7.2.0 -> 7.3.0"), as RUNME setup list names them
// (C21 use 9: the session start shows them). None with no installation or no release source.
func Upgrades(x sio.IO) []string {
	l, err := Read(x)
	if err != nil {
		return nil
	}
	return Pending(x, l)
}

// Pending gives the upgrades that the release source has for the lock l.
func Pending(x sio.IO, l Lock) []string {
	if x.Releases == nil {
		return nil
	}
	var ups []string
	if l.SE != "" {
		if offered, err := x.Releases.SE(); err == nil && len(offered) > 0 && releases.Compare(offered[len(offered)-1], l.SE) > 0 {
			ups = append(ups, "se "+l.SE+" -> "+offered[len(offered)-1])
		}
	}
	for _, p := range Packages() {
		if c, ok := l.Components[p]; ok {
			if want, err := x.Releases.Package(p); err == nil && releases.Compare(c.Version, want) < 0 {
				ups = append(ups, p+" "+c.Version+" -> "+want)
			}
		}
	}
	return ups
}

// Verify gives what of the installation is not in force (C01 installed.verify, C25 use 3): the installed files
// that differ from the lockfile, and each harness where the shell door is not registered. None with no
// installation.
func Verify(x sio.IO) []string {
	l, err := Read(x)
	if err != nil {
		return []string{"cannot read the lockfile (" + err.Error() + ")"}
	}
	if l.SE == "" {
		return nil
	}
	var out []string
	if d := Differs(x, l); len(d) > 0 {
		out = append(out, "installed SE differs from its lockfile ("+strings.Join(d, ", ")+")")
	}
	for _, h := range l.Harnesses {
		if !register.InForce(x, h, l.SE) {
			out = append(out, "SE is not registered in "+h)
		}
	}
	return out
}

// Differs gives the installed files that are missing or differ from the lockfile, sorted.
func Differs(x sio.IO, l Lock) []string {
	var out []string
	for _, p := range slices.Sorted(maps.Keys(l.Files)) {
		if b, err := x.Files.Read(x.Install + "/" + p); err != nil || Sum(b) != l.Files[p] {
			out = append(out, p)
		}
	}
	return out
}
