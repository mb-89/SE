package localdoor

import (
	"time"

	"se/internal/io/localdoor/talk"
	sio "se/internal/io/port"
)

// The words of package talk, for who opens the door or posts to it, and so reads this package too.
type Config = talk.Config

const (
	First            = talk.First
	Last             = talk.Last
	MaxBody          = talk.MaxBody
	HubDirEnv        = sio.HubDirEnv
	HookWait         = talk.HookWait
	RoleHeader       = talk.RoleHeader
	PackageHeader    = talk.PackageHeader
	EntrypointHeader = talk.EntrypointHeader
	AgentHeader      = talk.AgentHeader
	PathHeader       = talk.PathHeader
	Nobody           = talk.Nobody
)

func Decode(b []byte) (Config, error)                    { return talk.Decode(b) }
func Wait(event string) time.Duration                    { return talk.Wait(event) }
func Headers() map[string]string                         { return talk.Headers() }
func Event(in []byte) string                             { return talk.Event(in) }
func Choose(from int, taken func(int) bool) (int, error) { return talk.Choose(from, taken) }
func ConfigPath(env map[string]string, goos, home string) string {
	return talk.ConfigPath(env, goos, home)
}
