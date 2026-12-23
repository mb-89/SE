package main

import (
	"path/filepath"
	"slices"
	"time"

	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/module"
	"se/internal/toolfile"
	side "se/internal/tools"
)

// toolIdle is how long the process of a tool file stays with no ask.
const toolIdle = 5 * time.Minute

// toolFiles is the part of the module toolfile (TF2).
func toolFiles() module.Part {
	copyDir := files.Real{Root: seCopy()}
	return toolfile.Part(func(name string) bool { return side.Has(copyDir, name) },
		func(h module.Host, top string) toolfile.Door { return toolDoor{h.Memory, h.Env, top} })
}

// toolDoor is the real door to the tool files of the project at top.
type toolDoor struct {
	mem *files.Memory
	env map[string]string
	top string
}

func (d toolDoor) Files() sio.Files { return disk(d.mem, d.env, d.top) }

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
	x := installed(d.env)
	x.Home, x.Env = sio.Home(d.env), d.env
	_ = install.ToolSkill(x, tool) // without it the shell and the agent still have the tool
}
