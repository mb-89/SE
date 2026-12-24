// Package files is the files I/O module (C36): the real module on the disk and a fake that is a map.
// Both check the same rules: the owned paths of 6.2 (C02), the three areas SE may touch (Q16), and the read-only
// installation (C01).
package files

import (
	"se/internal/io/files/fake"
	"se/internal/io/files/owns"
)

// The rules stand in package owns, and the double that is a map in package fake: a module that needs these alone imports no disk.
// The owners and the local paths come from the modules' owns: (MOD1.5): se main merges them (resolve.Owns) and hands them to the
// door in Rules. The door keeps no table of its own.
type (
	Owners = owns.Owners
	Rules  = owns.Rules
	Fake   = fake.Files
)

const (
	Installer = owns.Installer
	Root      = owns.Root
	tempMark  = owns.TempMark
)

func NewFake(r Rules) *Fake { return fake.New(r) }
