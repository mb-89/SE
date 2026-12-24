package releases

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	sio "se/internal/io/port"
	"se/internal/io/programs"
)

func TestFake(t *testing.T) {
	var f sio.Releases = NewFake([]string{"7.2.0", "7.1.0"}, map[string][]string{"git": {"2.50", "2.43"}})
	var _ sio.Releases = Real{}
	if se, _ := f.SE(); !slices.Equal(se, []string{"7.1.0", "7.2.0"}) {
		t.Fatalf("se %v", se)
	}
	if v, err := f.Package("git"); err != nil || v != "2.50" {
		t.Fatalf("git %q %v", v, err)
	}
	if v, err := NewFake(nil, nil).Package("git"); err != nil || v != "2.43" {
		t.Fatalf("the default package %q %v", v, err)
	}
	for _, p := range []string{"vale", "lefthook"} { // CR-13 #828, #829: SE installs Git only
		if _, err := NewFake(nil, nil).Package(p); err == nil {
			t.Fatalf("%s is on offer", p)
		}
	}
	if _, err := f.Package("nothing"); err == nil {
		t.Fatal("a package not on offer")
	}
}

// The real source offers the release of this build and the minimum version of each package it requires.
func TestReal(t *testing.T) {
	r := Real{}
	if se, err := r.SE(); err != nil || !slices.Equal(se, []string{This()}) {
		t.Fatalf("se %v %v", se, err)
	}
	if v, err := r.Package("git"); err != nil || v != "2.43" {
		t.Fatalf("git %q %v", v, err)
	}
	for _, p := range []string{"nothing", "vale", "lefthook"} { // CR-13 #828, #829: SE requires Git only
		if _, err := r.Package(p); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("%s: a package not on offer: %v", p, err)
		}
	}
}

// Program gives the se file next to the running program (CR-13 #812); the fake gives a stub.
func TestProgram(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(filepath.Dir(self), programs.Real{}.File("se"))
	if err := os.WriteFile(p, []byte("the se of this build"), 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(p)
	if b, err := (Real{}).Program("se"); err != nil || string(b) != "the se of this build" {
		t.Fatalf("real %q %v", b, err)
	}
	if b, err := NewFake(nil, nil).Program("se-hook"); err != nil || len(b) == 0 {
		t.Fatalf("fake %q %v", b, err)
	}
}
