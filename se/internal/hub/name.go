package hub

import "se/internal/hub/known"

// ModuleName is the module's own name, the element of its module.yaml (MOD1.8). Its packages open their hub port by it
// and write as it; no other package names it.
const ModuleName = "hub"

// What the other modules know of the hub stands in the package known. A program that runs a hub has it here too.
type (
	Component = known.Component
	Record    = known.Record
)

const (
	RecordFile = known.RecordFile
	OwnModules = known.OwnModules
	StreamMax  = known.StreamMax
)

// Workspace gives the workspace of the project whose top folder is top.
func Workspace(top string) string { return known.Workspace(top) }

// ReadRecord decodes an install record strictly.
func ReadRecord(b []byte) (Record, error) { return known.ReadRecord(b) }
