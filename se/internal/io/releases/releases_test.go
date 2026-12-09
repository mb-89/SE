package releases

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	sio "se/internal/io"
)

func TestFake(t *testing.T) {
	var f sio.Releases = NewFake([]string{"7.2.0", "7.1.0"}, map[string][]string{"vale": {"3.10", "3.9"}})
	var _ sio.Releases = Real{}
	if se, _ := f.SE(); !slices.Equal(se, []string{"7.1.0", "7.2.0"}) {
		t.Fatalf("se %v", se)
	}
	if v, err := f.Package("vale"); err != nil || v != "3.10" {
		t.Fatalf("vale %q %v", v, err)
	}
	if v, err := f.Package("lefthook"); err != nil || v == "" {
		t.Fatalf("a default package %q %v", v, err)
	}
	if _, err := f.Package("nothing"); err == nil {
		t.Fatal("a package not on offer")
	}
}

// The real source offers the release of this build and the minimum version of each package it requires.
func TestReal(t *testing.T) {
	r := Real{}
	if se, err := r.SE(); err != nil || !slices.Equal(se, []string{This}) {
		t.Fatalf("se %v %v", se, err)
	}
	for p, want := range map[string]string{"git": "2.43", "vale": "3.9", "lefthook": "1.11"} {
		if v, err := r.Package(p); err != nil || v != want {
			t.Fatalf("%s %q %v", p, v, err)
		}
	}
	if _, err := r.Package("nothing"); !errors.Is(err, sio.ErrNotFound) {
		t.Fatalf("a package not on offer: %v", err)
	}
}

// Program gives the se file next to the running program (CR-13 #812); the fake gives a stub.
func TestProgram(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(filepath.Dir(self), "se")
	if err := os.WriteFile(p, []byte("the se of this build"), 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(p)
	if b, err := (Real{}).Program(); err != nil || string(b) != "the se of this build" {
		t.Fatalf("real %q %v", b, err)
	}
	if b, err := NewFake(nil, nil).Program(); err != nil || len(b) == 0 {
		t.Fatalf("fake %q %v", b, err)
	}
}
