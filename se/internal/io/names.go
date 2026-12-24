package io

import "se/internal/io/port"

// Who takes IO finds the other contracts, which stand in port, under this name too: one import, and one word for each door.
type (
	Added      = port.Added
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
	Sent       = port.Sent
	Tag        = port.Tag
	Text       = port.Text
	Trailer    = port.Trailer
	Trailers   = port.Trailers
	Value      = port.Value
	Watcher    = port.Watcher
)

const (
	ErrNoPlace        = port.ErrNoPlace
	ErrNoTranscript   = port.ErrNoTranscript
	ErrNotFound       = port.ErrNotFound
	ErrNotImplemented = port.ErrNotImplemented
	ErrNotInstalled   = port.ErrNotInstalled
	ErrNotMerged      = port.ErrNotMerged
	FlowTool          = port.FlowTool
	Foreign           = port.Foreign
	GetObs            = port.GetObs
	HubDirEnv         = port.HubDirEnv
	LocalFile         = port.LocalFile
	Marked            = port.Marked
	ProjectFile       = port.ProjectFile
	ScratchDir        = port.ScratchDir
	ScriptsDir        = port.ScriptsDir
)

func AddKeys(old []byte, lines string) ([]byte, error)                  { return port.AddKeys(old, lines) }
func Drive(p string) bool                                               { return port.Drive(p) }
func Forget(f Files, ps ...string)                                      { port.Forget(f, ps...) }
func HasFlow(f Files) bool                                              { return port.HasFlow(f) }
func Home(env map[string]string) string                                 { return port.Home(env) }
func HomeOn(goos string, env map[string]string) string                  { return port.HomeOn(goos, env) }
func IsProject(f port.Reader) bool                                      { return port.IsProject(f) }
func MarkOf(data []byte) port.Mark                                      { return port.MarkOf(data) }
func NoIdentity(text string) bool                                       { return port.NoIdentity(text) }
func ObsStyle(env map[string]string) string                             { return port.ObsStyle(env) }
func ProjectsBelow(f Files) []Checkout                                  { return port.ProjectsBelow(f) }
func RepoOf(url string) (string, bool)                                  { return port.RepoOf(url) }
func Still(f Files) Files                                               { return port.Still(f) }
func Temp(env map[string]string) string                                 { return port.Temp(env) }
func WingetID(pkg string) string                                        { return port.WingetID(pkg) }
func Below(f port.Lister, is func(dir string) bool) []string            { return port.Below(f, is) }
func Origin(g interface{ Remotes() ([]Remote, error) }) (string, error) { return port.Origin(g) }
func WithTrailer(g VersionControl, ref, key string, most int) ([]Commit, error) {
	return port.WithTrailer(g, ref, key, most)
}
