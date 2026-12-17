package files

import (
	"io/fs"
	"testing"
)

// lockedDisk is a disk in memory where a running program's file cannot be replaced, as on Windows: a rename over a
// running file is refused; a rename of the running file itself is allowed (HUB1.12).
type lockedDisk struct {
	files   map[string]string
	running map[string]bool
}

func (d *lockedDisk) rename(from, to string) error {
	if d.running[to] {
		return &fs.PathError{Op: "rename", Path: to, Err: fs.ErrPermission}
	}
	d.files[to] = d.files[from]
	delete(d.files, from)
	if d.running[from] {
		d.running[to], d.running[from] = true, false
	}
	return nil
}

// HUB1.12 S1: the new program takes the place of a running one: the running file moves aside to se.exe.old, then
// the new file is renamed in. A second install moves the next running file to se.exe.old1, as .old still runs.
func TestSwapPastARunningProgram(t *testing.T) {
	d := &lockedDisk{files: map[string]string{"se.exe": "build A", ".tmp": "build B"}, running: map[string]bool{"se.exe": true}}
	if err := swap(".tmp", "se.exe", d.rename); err != nil || d.files["se.exe"] != "build B" || d.files["se.exe.old"] != "build A" {
		t.Fatalf("swap: %v, files %v; want se.exe build B and se.exe.old build A", err, d.files)
	}
	d.running["se.exe"] = true // build B runs now; build A still runs from se.exe.old
	d.files[".tmp"] = "build C"
	if err := swap(".tmp", "se.exe", d.rename); err != nil || d.files["se.exe"] != "build C" || d.files["se.exe.old1"] != "build B" {
		t.Fatalf("second swap: %v, files %v; want se.exe build C and se.exe.old1 build B", err, d.files)
	}
}

// HUB1.12 S2: a file that nobody runs is replaced at once, with no file moved aside.
func TestSwapWithNothingRunning(t *testing.T) {
	d := &lockedDisk{files: map[string]string{"se.exe": "build A", ".tmp": "build B"}, running: map[string]bool{}}
	if err := swap(".tmp", "se.exe", d.rename); err != nil || d.files["se.exe"] != "build B" || len(d.files) != 1 {
		t.Fatalf("swap: %v, files %v; want only se.exe build B", err, d.files)
	}
}
