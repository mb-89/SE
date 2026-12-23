package app

import (
	"fmt"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/state"
)

// showcasePrompt is the first prompt of the showcase (CR-13 #842): a small fixed goal. The goal may change later;
// the command stays.
const showcasePrompt = "The project: a tool that renames photos by the date they were taken. What do we do next?"

// showcase is `se showcase` (`RUNME showcase`, C21 use 14): it makes a scratch project in a new folder under the
// system temp folder, as `se new` makes one, and prints the folder. Then it starts the first harness found with the
// SE agent there, on the fixed first prompt, and hands it the terminal (C38 use 6). With no harness found it refuses
// (C21 error 4). Where the caller hands no temp folder or no modules of another folder (x.Temp, x.At), the project
// is made in the working folder.
func showcase(x sio.IO, _ []string, t cli.Term) cli.Answer {
	found := install.Found(x.Programs)
	if len(found) == 0 {
		return cli.Refuse(errid.AppShowcaseAgent, "the showcase needs an agent", "install Claude Code or Copilot, then RUNME setup install")
	}
	name := "se-showcase-" + x.Clock.Now().Format("20060102-150405")
	here, folder := x, name
	if x.Temp != "" && x.At != nil && x.OS != nil {
		var err error
		if folder, err = x.OS.Join(x.Temp, name); err != nil {
			return cli.Fail(errid.AppShowcaseFolder, "cannot name the folder of the showcase ("+err.Error()+")", "se showcase again")
		}
		here = at(x, x.Temp)
	}
	if a := state.Make(here, name, false); a.Kind != cli.Done {
		return a
	}
	fmt.Fprintln(t.Out, "showcase project: "+folder)
	if x.At != nil && folder != name {
		here = at(x, folder)
	}
	agent := install.Agent(found[0])
	args := []string{"--agent", agent, showcasePrompt}
	if found[0] == "copilot" {
		args = []string{"--agent", agent, "-i", showcasePrompt} // copilot takes a first prompt of a session with -i
	}
	exit, err := here.Programs.Interactive(found[0], args, t.In, t.Out, t.Err)
	if err != nil {
		return cli.Result("").Warn("cannot start "+found[0]+" ("+err.Error()+")", "cd "+folder+", then "+found[0]+" --agent "+agent)
	}
	return cli.Answer{Exit: exit} // the agent had the terminal: its exit code is the command's (C38 use 6)
}

// at gives the modules of the folder dir, with the calls of x.
func at(x sio.IO, dir string) sio.IO {
	y := x.At(dir)
	y.Calls = x.Calls
	return y
}
