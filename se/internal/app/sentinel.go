package app

import (
	"sync"

	"se/internal/checks"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/release"
	"se/internal/state"
)

// Sentinel gives the sentinel (PS3.1) on port, the one guard of a tool call. at gives the I/O parts of the project of a
// call (its files, git, the harness and the environment), with the folder cwd of the call, and their close. The
// levels of the rules are the settings guard.<rule> of the chat and of se.yaml.
func Sentinel(port sio.HubPort, at func(cwd string) (sio.IO, func())) (*guard.Element, error) {
	e, err := guard.New(port, guard.Instance) // the log session of the element is its instance (LOG1.1)
	if err != nil {
		return nil, err
	}
	keys := schema()
	return e.In(func(a *msg.Action) (guard.Place, func()) {
		x, done := at(a.Cwd)
		// Most calls meet no rule, so the settings are read when a rule asks for its level.
		read := sync.OnceValue(func() state.Layers { return state.Read(x, keys, a.Session) })
		// value gives the value of the key, and whether a settings file sets it.
		value := func(key string) (string, bool) {
			v, _ := read().Get(key)
			s, _ := v.Value.(string)
			return s, v.Scope != "default"
		}
		return guard.Place{IO: x,
			Release: func() string {
				branch, _ := value(release.BranchKey)
				return branch
			},
			Level: func(rule string) string {
				if s, ok := value("guard." + rule); ok {
					return s
				}
				return ""
			},
			Handover: func() string {
				ps, err := checks.Handovers(x, "", "HEAD")
				if err != nil || len(ps) == 0 {
					return ""
				}
				cause, _ := checks.HandoverRefusal(ps)
				return cause
			}}, done
	}), nil
}
