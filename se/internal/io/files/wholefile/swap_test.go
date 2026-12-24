package wholefile

import (
	"errors"
	"io/fs"
	"testing"
	"time"
)

// lockedDisk is a disk in memory where a running program's file cannot be replaced, as on Windows: a rename over a
// running file is refused; a rename of the running file itself is allowed (HUB1.12).
type lockedDisk struct {
	files   map[string]string
	running map[string]bool
	scanned bool          // another program holds the new file, .tmp, as a virus scanner does
	pinned  string        // another program holds this file, so it cannot move, as a scanner does with one that just started
	lives   bool          // the program that runs does not end
	held    time.Duration // how long another program holds .tmp, pinned, or a file that is no program
	waited  time.Duration
}

func (d *lockedDisk) rename(from, to string) error {
	if d.running[to] || d.scanned && from == ".tmp" || from == d.pinned {
		return &fs.PathError{Op: "rename", Path: to, Err: fs.ErrPermission}
	}
	if _, there := d.files[from]; !there {
		return &fs.PathError{Op: "rename", Path: from, Err: fs.ErrNotExist}
	}
	d.files[to] = d.files[from]
	delete(d.files, from)
	if d.running[from] {
		d.running[to], d.running[from] = true, false
	}
	return nil
}

func (d *lockedDisk) disk() disk {
	return disk{d.rename, func(err error) bool { return errors.Is(err, fs.ErrPermission) }, func(w time.Duration) {
		if d.waited += w; d.waited >= d.held { // the reader lets go
			if !d.lives {
				clear(d.running)
			}
			d.scanned, d.pinned = false, ""
		}
	}}
}

// HUB1.12 S1: the new program takes the place of a running one: the running file moves aside to se.exe.old, then
// the new file is renamed in. A second install moves the next running file to se.exe.old1, as .old still runs.
func TestSwapPastARunningProgram(t *testing.T) {
	d := &lockedDisk{files: map[string]string{"se.exe": "build A", ".tmp": "build B"}, running: map[string]bool{"se.exe": true}}
	if err := d.disk().swap(".tmp", "se.exe"); err != nil || d.files["se.exe"] != "build B" || d.files["se.exe.old"] != "build A" {
		t.Fatalf("swap: %v, files %v; want se.exe build B and se.exe.old build A", err, d.files)
	}
	d.running["se.exe"] = true // build B runs now; build A still runs from se.exe.old
	d.files[".tmp"] = "build C"
	if err := d.disk().swap(".tmp", "se.exe"); err != nil || d.files["se.exe"] != "build C" || d.files["se.exe.old1"] != "build B" {
		t.Fatalf("second swap: %v, files %v; want se.exe build C and se.exe.old1 build B", err, d.files)
	}
}

// A scanner holds the program that runs for a moment, so it cannot move aside at once: the swap goes on until it can. To
// wait for the end of the program would not help.
func TestSwapPastARunningProgramThatIsHeld(t *testing.T) {
	d := &lockedDisk{files: map[string]string{"se.exe": "build A", ".tmp": "build B"}, running: map[string]bool{"se.exe": true},
		pinned: "se.exe", lives: true, held: 30 * time.Millisecond}
	if err := d.disk().swap(".tmp", "se.exe"); err != nil || d.files["se.exe"] != "build B" || d.files["se.exe.old"] != "build A" {
		t.Errorf("swap: %v after %v, files %v; want se.exe build B and se.exe.old build A", err, d.waited, d.files)
	}
}

// HUB1.12 S2: a file that nobody runs is replaced at once, with no file moved aside.
func TestSwapWithNothingRunning(t *testing.T) {
	d := &lockedDisk{files: map[string]string{"se.exe": "build A", ".tmp": "build B"}, running: map[string]bool{}}
	if err := d.disk().swap(".tmp", "se.exe"); err != nil || d.files["se.exe"] != "build B" || len(d.files) != 1 {
		t.Fatalf("swap: %v, files %v; want only se.exe build B", err, d.files)
	}
}

// A file that another program reads, as on Windows: the write waits until the reader lets go, and moves nothing
// aside. A file that is held on and on gives the error of the system.
func TestSwapWaitsForAReader(t *testing.T) {
	for held, whole := range map[time.Duration]bool{30 * time.Millisecond: true, time.Hour: false} {
		d := &lockedDisk{files: map[string]string{"a.yaml": "old", ".tmp": "new"}, running: map[string]bool{"a.yaml": true}, held: held}
		err := d.disk().swap(".tmp", "a.yaml")
		if whole && (err != nil || d.files["a.yaml"] != "new" || len(d.files) != 1) {
			t.Errorf("held for %v: %v, files %v; want a.yaml new, and no other file", held, err, d.files)
		}
		if !whole && (!errors.Is(err, fs.ErrPermission) || d.files["a.yaml"] != "old" || len(d.files) != 2 || d.waited > 2*patience) {
			t.Errorf("held for %v: %v after %v, files %v; want the refusal of the system within %v", held, err, d.waited, d.files, 2*patience)
		}
	}
}

// A scanner that holds the new program for a moment delays the swap. One that holds it on and on ends it, and the old
// program is in its place again, whether it runs or not.
func TestSwapKeepsAProgram(t *testing.T) {
	for held, want := range map[time.Duration]string{30 * time.Millisecond: "build B", time.Hour: "build A"} {
		for _, runs := range []bool{false, true} {
			d := &lockedDisk{files: map[string]string{"se.exe": "build A", ".tmp": "build B"}, running: map[string]bool{"se.exe": runs},
				scanned: true, held: held}
			err := d.disk().swap(".tmp", "se.exe")
			if d.files["se.exe"] != want || (err == nil) != (want == "build B") || d.waited > 2*patience {
				t.Errorf("held for %v, runs %v: %v after %v, files %v; want se.exe %s", held, runs, err, d.waited, d.files, want)
			}
		}
	}
	d := &lockedDisk{files: map[string]string{".tmp": "build A"}, running: map[string]bool{}, scanned: true, held: 30 * time.Millisecond}
	if err := d.disk().swap(".tmp", "se.exe"); err != nil || d.files["se.exe"] != "build A" { // the first install
		t.Errorf("no program yet: %v, files %v; want se.exe build A", err, d.files)
	}
}
