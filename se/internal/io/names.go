package io

import "se/internal/io/port"

// Who takes IO finds the names of the other contracts here too: one import, and one name for each door.
type (
	Answer     = port.Answer
	AskedIssue = port.AskedIssue
	Asker      = port.Asker
	Caller     = port.Caller
	Change     = port.Change
	Checkout   = port.Checkout
	Clock      = port.Clock
	Commit     = port.Commit
	Event      = port.Event
	Files      = port.Files
	Harness    = port.Harness
	Holder     = port.Holder
	Hub        = port.Hub
	HubPort    = port.HubPort
	Late       = port.Late
	Lines      = port.Lines
	Moved      = port.Moved
	OS         = port.OS
	Programs   = port.Programs
	Refused    = port.Refused
	Releases   = port.Releases
	Remote     = port.Remote
	Result     = port.Result
	Tag        = port.Tag
	Text       = port.Text
	Trailer    = port.Trailer
	Trailers   = port.Trailers
	Value      = port.Value
	Watcher    = port.Watcher
)

const (
	FlowTool    = port.FlowTool
	Foreign     = port.Foreign
	GetObs      = port.GetObs
	HubDirEnv   = port.HubDirEnv
	LocalFile   = port.LocalFile
	Marked      = port.Marked
	ProjectFile = port.ProjectFile
	ScratchDir  = port.ScratchDir
	ScriptsDir  = port.ScriptsDir
	Unmarked    = port.Unmarked
)

var (
	ErrNoPlace        = port.ErrNoPlace
	ErrNotFound       = port.ErrNotFound
	ErrNotImplemented = port.ErrNotImplemented
	ErrNotInstalled   = port.ErrNotInstalled
	ErrNotMerged      = port.ErrNotMerged
	AddKeys           = port.AddKeys
	Below             = port.Below
	Drive             = port.Drive
	Forget            = port.Forget
	HasFlow           = port.HasFlow
	Home              = port.Home
	HomeOn            = port.HomeOn
	IsProject         = port.IsProject
	MarkOf            = port.MarkOf
	ObsStyle          = port.ObsStyle
	Origin            = port.Origin
	ProjectsBelow     = port.ProjectsBelow
	RepoOf            = port.RepoOf
	Still             = port.Still
	Temp              = port.Temp
	WingetID          = port.WingetID
	WithTrailer       = port.WithTrailer
)
