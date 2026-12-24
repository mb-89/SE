package io

import "se/internal/io/port"

// The names of package port, for who reads both packages: a file names one of the two, and not both.
type (
	Answer     = port.Answer
	AskedIssue = port.AskedIssue
	Asker      = port.Asker
	Caller     = port.Caller
	Checkout   = port.Checkout
	Clock      = port.Clock
	Commit     = port.Commit
	Err        = port.Err
	Event      = port.Event
	Files      = port.Files
	Holder     = port.Holder
	Hub        = port.Hub
	HubPort    = port.HubPort
	Mark       = port.Mark
	Moved      = port.Moved
	OS         = port.OS
	Programs   = port.Programs
	Refused    = port.Refused
	Remote     = port.Remote
	Repo       = port.Repo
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
	ErrNoTranscript   = port.ErrNoTranscript
	ErrNotFound       = port.ErrNotFound
	ErrNotImplemented = port.ErrNotImplemented
	ErrNotInstalled   = port.ErrNotInstalled
	ErrNotMerged      = port.ErrNotMerged
	ErrTooMuch        = port.ErrTooMuch
	FlowTool          = port.FlowTool
	Foreign           = port.Foreign
	GetObs            = port.GetObs
	HubDirEnv         = port.HubDirEnv
	LocalFile         = port.LocalFile
	Marked            = port.Marked
	ProjectFile       = port.ProjectFile
	ScratchDir        = port.ScratchDir
	ScriptsDir        = port.ScriptsDir
	Unmarked          = port.Unmarked
)

func AddKeys(old []byte, lines string) ([]byte, error)                  { return port.AddKeys(old, lines) }
func Drive(p string) bool                                               { return port.Drive(p) }
func Forget(f Files, ps ...string)                                      { port.Forget(f, ps...) }
func HasFlow(f Files) bool                                              { return port.HasFlow(f) }
func Home(env map[string]string) string                                 { return port.Home(env) }
func HomeOn(goos string, env map[string]string) string                  { return port.HomeOn(goos, env) }
func IsProject(f port.Reader) bool                                      { return port.IsProject(f) }
func MarkOf(data []byte) Mark                                           { return port.MarkOf(data) }
func NoIdentity(text string) bool                                       { return port.NoIdentity(text) }
func ObsStyle(env map[string]string) string                             { return port.ObsStyle(env) }
func Origin(g interface{ Remotes() ([]Remote, error) }) (string, error) { return port.Origin(g) }
func ProjectsBelow(f port.Tree) []Checkout                              { return port.ProjectsBelow(f) }
func RepoOf(url string) (string, bool)                                  { return port.RepoOf(url) }
func Still(f Files) Files                                               { return port.Still(f) }
func Temp(env map[string]string) string                                 { return port.Temp(env) }
func WithTrailer(g port.Searcher, ref, key string, most int) ([]Commit, error) {
	return port.WithTrailer(g, ref, key, most)
}
func Patient(f Files) Files { return port.Patient(f) }
