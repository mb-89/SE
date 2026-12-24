package localdoor

import (
	"se/internal/io/inprocess"
	sio "se/internal/io/port"

	"se/internal/io/localdoor/talk"
)

// The words of package talk, for who opens the door or posts to it, and so reads this package too.
type (
	Config    = talk.Config
	InProcess = inprocess.Server
)

const (
	First            = talk.First
	Last             = talk.Last
	MaxBody          = talk.MaxBody
	HubDirEnv        = sio.HubDirEnv
	Remedy           = talk.Remedy
	HookWait         = talk.HookWait
	RoleHeader       = talk.RoleHeader
	PackageHeader    = talk.PackageHeader
	EntrypointHeader = talk.EntrypointHeader
	AgentHeader      = talk.AgentHeader
	PathHeader       = talk.PathHeader
	Nobody           = talk.Nobody
)

var (
	Decode     = talk.Decode
	ConfigPath = talk.ConfigPath
	StartAt    = talk.StartAt
	Choose     = talk.Choose
	Wait       = talk.Wait
	Headers    = talk.Headers
	Event      = talk.Event
	Unescape   = talk.Unescape
	PathOf     = talk.PathOf
	URIOf      = talk.URIOf
)
