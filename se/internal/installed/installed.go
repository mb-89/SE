// Package installed is how SE reads the installation area (~/.se) that the installer outside SE writes (MOD1.11):
// the lockfile apm.lock, the installed module folders (resolve.Installed) and the harness files the lock names.
// SE only reads; the installer's own module writes. SE never imports the installer.
package installed

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/releases"
)

// LockName is the name of the lockfile in the installation folder (C01).
const LockName = "apm.lock"

// Component is one package the installer installed, or found on the machine before (a removal keeps that one).
type Component struct {
	Version string `json:"version"`
	Source  string `json:"source"`
	Before  bool   `json:"before,omitempty"`
}

// Registration is what the installer wrote for one harness: each file with its SHA-256. Dir is set where the files
// are a folder of their own (Claude Code's plugin): no other file may be below it.
type Registration struct {
	Dir   string            `json:"dir,omitempty"`
	Files map[string]string `json:"files"`
}

// Lock is the lockfile of the installation (C01): the SE release, the harnesses SE is registered in with their files,
// the packages, and one SHA-256 per installed file.
type Lock struct {
	Format     string                  `json:"format"`
	SE         string                  `json:"se,omitempty"`
	Harnesses  []string                `json:"harnesses,omitempty"`
	Registered map[string]Registration `json:"registered,omitempty"`
	TestedOn   []string                `json:"tested_on,omitempty"`
	Components map[string]Component    `json:"components"`
	Files      map[string]string       `json:"files"`
}

// Sum is the SHA-256 of b in hex, as the lockfile writes it.
func Sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Read reads the lockfile of x's installation. No installation known, or no lockfile: an empty lock.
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

// TestedOn gives the operating systems the suites of the installed release ran on (C01 use 4): the lock names them;
// with no lock, SE is built and tested on Linux (C44).
func TestedOn(x sio.IO) []string {
	if l, err := Read(x); err == nil && len(l.TestedOn) > 0 {
		return l.TestedOn
	}
	return []string{"linux"}
}

// Upgrades gives the pending upgrades of the installation ("se 7.2.0 -> 7.3.0"), as RUNME setup list names them
// (C21 use 9: the session start shows them). None with no installation or no release source.
func Upgrades(x sio.IO) []string {
	l, err := Read(x)
	if err != nil {
		return nil
	}
	return UpgradesOf(x, l)
}

// UpgradesOf gives the pending upgrades of the installation that l describes.
func UpgradesOf(x sio.IO, l Lock) []string {
	if x.Releases == nil {
		return nil
	}
	var ups []string
	if l.SE != "" {
		if offered, err := x.Releases.SE(); err == nil && len(offered) > 0 && releases.Compare(offered[len(offered)-1], l.SE) > 0 {
			ups = append(ups, "se "+l.SE+" -> "+offered[len(offered)-1])
		}
	}
	for _, p := range slices.Sorted(maps.Keys(l.Components)) {
		if want, err := x.Releases.Package(p); err == nil && releases.Compare(l.Components[p].Version, want) < 0 {
			ups = append(ups, p+" "+l.Components[p].Version+" -> "+want)
		}
	}
	return ups
}

// Verify gives what of the installation is not in force (C01 installed.verify, C25 use 3): the installed files
// that differ from the lockfile, and each harness where the files of SE are not as the installer wrote them. None
// with no installation.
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
		if !InForce(x, l.Registered[h]) {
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

// InForce says whether the files of a harness are as the installer wrote them: each one there with its sum, and
// below Dir (where it is set) no other file. An empty registration is not in force.
func InForce(x sio.IO, r Registration) bool {
	if len(r.Files) == 0 {
		return false
	}
	for p, s := range r.Files {
		if b, err := x.Files.Read(p); err != nil || Sum(b) != s {
			return false
		}
	}
	if r.Dir == "" {
		return true
	}
	for _, p := range Below(x, r.Dir) {
		if _, ok := r.Files[r.Dir+p]; !ok {
			return false
		}
	}
	return true
}

// Below gives the files below dir, relative to it; none for no folder.
func Below(x sio.IO, dir string) []string {
	var out []string
	var walk func(rel string)
	walk = func(rel string) {
		names, err := x.Files.List(dir + rel)
		if err != nil {
			return
		}
		for _, n := range names {
			if _, err := x.Files.Read(dir + rel + n); err == nil {
				out = append(out, rel+n)
			} else {
				walk(rel + n + "/")
			}
		}
	}
	walk("")
	return out
}
