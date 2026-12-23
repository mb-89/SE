// Package releases is the source of SE's releases and of the packages they require (C22): the real source (SE's
// releases on GitHub, the package indexes) and a fake that offers what a test names.
package releases

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
)

//go:embed VERSION
var version string

// This is the SE release this build carries. The file VERSION is the one place of the number: se push --bump raises it.
func This() string { return strings.TrimSpace(version) }

// Real is the release this build carries, and the minimum version of each package it requires. Other releases
// (GitHub) are not offered yet.
type Real struct{}

func (Real) SE() ([]string, error) { return []string{This()}, nil }

func (Real) Package(name string) (string, error) {
	if v, ok := map[string]string{"git": "2.43"}[name]; ok {
		return v, nil
	}
	return "", fmt.Errorf("%s: %w", name, sio.ErrNotFound)
}

// Program reads the program name (se, se-hub, se-hook) next to the running program: RUNME and these are built side by side.
func (Real) Program(name string) ([]byte, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(filepath.Dir(self), name+map[bool]string{true: ".exe"}[runtime.GOOS == "windows"]))
}

// tools is the folder of the side tools of the clone that the running program was built in, <clone>/.build/runme. The clone can
// stand anywhere on the machine.
func tools() (string, error) {
	self, err := os.Executable()
	return filepath.Join(filepath.Dir(filepath.Dir(self)), "tools"), err
}

// Tools gives the files of each folder of tools/ that has a go.mod.
func (Real) Tools() ([]string, error) {
	top, err := tools()
	if err != nil {
		return nil, err
	}
	mods, err := filepath.Glob(filepath.Join(top, "*", "go.mod"))
	var out []string
	for _, m := range mods {
		err = errors.Join(err, filepath.WalkDir(filepath.Dir(m), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				rel, _ := filepath.Rel(top, p)
				out = append(out, filepath.ToSlash(rel))
			}
			return err
		}))
	}
	slices.Sort(out)
	return out, err
}

func (Real) Tool(p string) ([]byte, error) {
	top, err := tools()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(top, filepath.FromSlash(p)))
}

// Fake offers the SE releases and the package versions a test names (C22 fake). With none named it offers
// the release of this build and one version of each package SE installs.
type Fake struct {
	Releases []string            // SE releases
	Packages map[string][]string // package versions
	Build    string              // a mark in the programs' bytes: another build of the same release
	Side     map[string]string   // the files of the side tools
}

// NewFake gives the fake with what a test names; nil keeps the defaults.
func NewFake(se []string, packages map[string][]string) *Fake {
	f := &Fake{Releases: []string{This()}, Packages: map[string][]string{"git": {"2.43"}}}
	if len(se) > 0 {
		f.Releases = se
	}
	for k, v := range packages {
		f.Packages[k] = v
	}
	slices.SortFunc(f.Releases, Compare)
	return f
}

func (f *Fake) SE() ([]string, error) { return f.Releases, nil }

// Program gives a stub of the program.
func (f *Fake) Program(name string) ([]byte, error) {
	return []byte("#!/bin/sh\n# the " + name + " program (fake)" + f.Build + "\n"), nil
}

// Tools gives the files of Side.
func (f *Fake) Tools() ([]string, error) { return slices.Sorted(maps.Keys(f.Side)), nil }

func (f *Fake) Tool(p string) ([]byte, error) {
	if b, ok := f.Side[p]; ok {
		return []byte(b), nil
	}
	return nil, fmt.Errorf("%s: %w", p, sio.ErrNotFound)
}

// Package gives the newest version on offer: the one each SE release requires.
func (f *Fake) Package(name string) (string, error) {
	v := slices.Clone(f.Packages[name])
	if len(v) == 0 {
		return "", fmt.Errorf("%s: %w", name, sio.ErrNotFound)
	}
	slices.SortFunc(v, Compare)
	return v[len(v)-1], nil
}

// Compare compares two versions part by part as numbers ("3.9" < "3.10").
func Compare(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x - y
		}
	}
	return 0
}
