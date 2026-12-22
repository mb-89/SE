package main

import (
	"se/internal/app"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/sedoc"
	"se/internal/testsel/part"
	"se/internal/work"
)

// parts are the parts of the resident, in the order of their start: the sentinel first, so no hook passes before it.
func parts(env map[string]string) []hub.NamedPart {
	return []hub.NamedPart{
		{Name: "sentinel", Run: sentinel(env)}, {Name: "steps", Run: stepsPart(env)}, {Name: "vc", Run: vcPart(env)},
		{Name: "band", Run: band(env)}, {Name: "sedoc", Run: sedoc.Run}, {Name: "answers", Run: answers(env)},
		{Name: "checks", Run: part.Run}, {Name: "work", Run: work.Run},
	}
}

// answers is the part that answers the requests of the Work queue and of the cockpit, over the real modules of each
// project.
func answers(env map[string]string) module.Part {
	return app.Answers(func(top string) (sio.IO, func()) {
		var opened []*vcs.Real
		x := modules(top, env, &opened, hub.NewStatic(clock.Real{}))
		return x, func() {
			for _, g := range opened {
				_ = g.Close()
			}
		}
	})
}
