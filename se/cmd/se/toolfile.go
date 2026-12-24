package main

import (
	"io/fs"
	"path/filepath"
	"slices"
	"time"

	"se/internal/gate"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/toolfile"
	side "se/internal/tools"
)

// toolIdle is how long the process of a tool file stays with no ask.
const toolIdle = 5 * time.Minute

// toolFiles is the part of the module toolfile (TF2).
func toolFiles() module.Part {
	return toolfile.Part(seHas,
		func(h module.Host, top string) toolfile.Door { return toolDoor{h.Memory, h.Env, top, h.Refused} })
}

// seHas says whether this SE has a side tool with the name.
func seHas(name string) bool { return side.Has(files.Real{Root: seCopy()}, name) }

// toolDoor is the real door to the tool files of the project at top.
type toolDoor struct {
	mem  filerules.Memory
	env  map[string]string
	top  string
	told func(error)
}

func (d toolDoor) Files() sio.Files { return disk(toolfile.ModuleName, d.mem, d.env, d.top, d.told) }

func (d toolDoor) Modules() fs.FS { return world.Modules(d.env) }

func (d toolDoor) Stamp(p string) string {
	return programs.StampOf(filepath.Join(d.top, filepath.FromSlash(p)))
}

func (d toolDoor) Serve(source, session string) sio.Lines {
	var env []string
	for k, v := range harness.AgentEnv(d.env, session) {
		env = append(env, k+"="+v)
	}
	slices.Sort(env)
	return &programs.Lines{Real: programs.Real{Dir: d.top, Env: env}, File: source, Args: []string{"serve"}, Idle: toolIdle}
}

func (d toolDoor) Skill(tool string) {
	x := world.Installation(d.env)
	x.Env, x.Refused = d.env, d.told
	x = gate.For(toolfile.ModuleName, x)
	_ = install.ToolSkill(x, tool) // without it the shell and the agent still have the tool
}
