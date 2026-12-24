package io

import "se/internal/io/port"

// The names of package port, for who reads both packages: a file names one of the two, and not both.
type (
	Added       = port.Added
	Answer      = port.Answer
	AskedIssue  = port.AskedIssue
	Asker       = port.Asker
	Bucket      = port.Bucket
	Caller      = port.Caller
	Change      = port.Change
	Checkout    = port.Checkout
	Clock       = port.Clock
	Commit      = port.Commit
	Event       = port.Event
	Files       = port.Files
	Holder      = port.Holder
	Hub         = port.Hub
	HubPort     = port.HubPort
	InRepo      = port.InRepo
	Late        = port.Late
	Lines       = port.Lines
	Mark        = port.Mark
	Moved       = port.Moved
	OS          = port.OS
	Proc        = port.Proc
	Process     = port.Process
	Procs       = port.Procs
	Programs    = port.Programs
	RecordNames = port.RecordNames
	Recorder    = port.Recorder
	Refused     = port.Refused
	Remote      = port.Remote
	Repo        = port.Repo
	Result      = port.Result
	Sent        = port.Sent
	Stream      = port.Stream
	Tag         = port.Tag
	Text        = port.Text
	Trailer     = port.Trailer
	Trailers    = port.Trailers
	Value       = port.Value
	Watcher     = port.Watcher
)

const (
	FlowTool        = port.FlowTool
	Foreign         = port.Foreign
	GetObs          = port.GetObs
	HubDirEnv       = port.HubDirEnv
	HubTokenEnv     = port.HubTokenEnv
	HubWorkspaceEnv = port.HubWorkspaceEnv
	LocalFile       = port.LocalFile
	MarkLine        = port.MarkLine
	Marked          = port.Marked
	ObsStyleBranch  = port.ObsStyleBranch
	ProjectFile     = port.ProjectFile
	ScratchDir      = port.ScratchDir
	ScriptsDir      = port.ScriptsDir
	Unmarked        = port.Unmarked
)

var (
	AddKeys           = port.AddKeys
	Below             = port.Below
	Drive             = port.Drive
	ErrNoEnvFile      = port.ErrNoEnvFile
	ErrNoKey          = port.ErrNoKey
	ErrNoPlace        = port.ErrNoPlace
	ErrNoRewrite      = port.ErrNoRewrite
	ErrNotFound       = port.ErrNotFound
	ErrNotImplemented = port.ErrNotImplemented
	ErrNotInstalled   = port.ErrNotInstalled
	ErrNotMerged      = port.ErrNotMerged
	ErrTooMuch        = port.ErrTooMuch
	Forget            = port.Forget
	From              = port.From
	HasFlow           = port.HasFlow
	Home              = port.Home
	HomeOn            = port.HomeOn
	IsProject         = port.IsProject
	MarkOf            = port.MarkOf
	NoIdentity        = port.NoIdentity
	ObsStyle          = port.ObsStyle
	ProjectsBelow     = port.ProjectsBelow
	Still             = port.Still
	Temp              = port.Temp
	WingetID          = port.WingetID
	WithTrailer       = port.WithTrailer
)
