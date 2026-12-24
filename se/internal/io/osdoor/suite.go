package osdoor

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	sio "se/internal/io/port"
)

// SuitePackage is the package the suite installs: a tool SE installs anyway, so the install changes nothing. Git is
// the one package SE installs (CR-13 #828, #829).
const SuitePackage = "git"

// Suite runs each operation of the OS door once against door (C44 use 9): the check SE makes at session start on
// an operating system the installed release was not tested on (F40). It gives each failed use of C44 as
// "C44.u<n>: <cause>"; none when all pass.
func Suite(door sio.OS) []string {
	var failed []string
	fail := func(use int, err error) {
		if err != nil {
			failed = append(failed, fmt.Sprintf("C44.u%d: %v", use, err))
		}
	}
	name, version, err := door.Name()
	if err == nil && (name == "" || version == "") {
		err = fmt.Errorf("no name or version: %q %q", name, version)
	}
	fail(1, err)
	fail(2, func() error {
		p, err := door.Join("docs", "a.md")
		if err != nil {
			return err
		}
		a, err := door.Abs(p)
		if err == nil && (a == p || !strings.HasSuffix(a, p)) {
			err = fmt.Errorf("abs of %q is %q", p, a)
		}
		return err
	}())
	fail(3, func() error {
		sh, flag := sys(name).shell()
		r, err := door.Start(sh, []string{flag, "echo se"}, nil, "")
		if err == nil && (r.Exit != 0 || strings.TrimSpace(r.Stdout) != "se") {
			err = fmt.Errorf("%s answers exit %d, %q", sh, r.Exit, r.Stdout)
		}
		return err
	}())
	fail(4, func() error {
		if _, ok, err := door.Env("SE_SUITE_NEVER_SET"); err != nil || ok {
			return fmt.Errorf("a variable never set is set (%v)", err)
		}
		return nil
	}())
	fail(5, lockAndMode(door))
	fail(6, func() error {
		l, err := door.Lines([]byte("a" + map[bool]string{true: "\r\n", false: "\n"}[name == "windows"] + "b"))
		if err == nil && !slices.Equal(l, []string{"a", "b"}) {
			err = fmt.Errorf("lines %q", l)
		}
		return err
	}())
	fail(7, door.Install(SuitePackage))
	return failed
}

// lockAndMode locks, unlocks and sets the mode of a new temporary file.
func lockAndMode(door sio.OS) error {
	dir, err := os.MkdirTemp("", "se-os-suite-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	p := filepath.Join(dir, "lock")
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		return err
	}
	unlock, err := door.Lock(p)
	if err != nil {
		return err
	}
	unlock()
	return door.Mode(p, 0o600)
}
