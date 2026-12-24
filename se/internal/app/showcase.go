package app

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/harness/chatwords"
	"se/internal/io/localdoor/talk"
	"se/internal/io/programs/quote"
	"se/internal/io/releases"
	"se/internal/learn"
	"se/internal/state/session"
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
	here, folder, no := scratch(x, name)
	for n := 2; no != nil && no.Note.ID == errid.StateNewTaken && n < 10; n++ { // another one started in the same second
		here, folder, no = scratch(x, fmt.Sprintf("%s-%d", name, n))
	}
	if no != nil {
		return *no
	}
	fmt.Fprintln(t.Out, "showcase project: "+folder)
	agent := chatwords.Agent(found[0])
	args := []string{"--agent", agent, showcasePrompt}
	if found[0] == "copilot" {
		args = []string{"--agent", agent, "-i", showcasePrompt} // copilot takes a first prompt of a session with -i
	}
	exit, err := here.Programs.Interactive(found[0], args, t.In, t.Out, t.Err)
	if err != nil {
		return cli.Result("").Warn("cannot start "+found[0]+" ("+err.Error()+")", "cd "+quote.PathWord(folder)+", then "+found[0]+" --agent "+agent)
	}
	return cli.Answer{Exit: exit} // the agent had the terminal: its exit code is the command's (C38 use 6)
}

// scratch makes a new SE project of the name in the temp folder, with the files of the starters in its first commit, and gives its
// modules and its folder. With no temp folder it stands in the working folder, and folder is its name alone.
func scratch(x sio.IO, name string, starters ...session.Starter) (here sio.IO, folder string, no *cli.Answer) {
	here, folder = x, name
	if x.Temp != "" && x.At != nil && x.OS != nil {
		var err error
		if folder, err = x.OS.Join(x.Temp, name); err != nil {
			a := cli.Fail(errid.AppShowcaseFolder, "cannot name the folder of the scratch project ("+err.Error()+")", "run the command again")
			return here, "", &a
		}
		here = at(x, x.Temp)
	}
	if a := session.Make(here, name, false, "", starters...); a.Kind != cli.Done {
		return here, "", &a
	}
	if x.At != nil && folder != name {
		here = at(x, folder)
	}
	return here, folder, nil
}

// liveAsk gives what the live tests of an overhaul need: a scratch project in the temp folder, and what a start of SE says of
// this SE. With no temp folder they do not run: a project inside the person's would load the rules of that one.
func liveAsk(x sio.IO) learn.LiveAsk {
	ask := learn.LiveAsk{Version: releases.This(), Never: []string{talk.NoAnswer, "retro due"}}
	if x.Temp == "" || x.At == nil || x.OS == nil {
		return ask
	}
	ask.Scratch = func(name string, files map[string]string) (sio.IO, string, error) {
		here, folder, no := scratch(x, name, func(f sio.Files) ([]string, error) {
			paths := slices.Sorted(maps.Keys(files))
			for _, p := range paths {
				if err := f.Write(p, []byte(files[p]), ""); err != nil {
					return nil, err
				}
			}
			return paths, nil
		})
		if no != nil {
			return here, folder, errors.New(no.Note.Cause)
		}
		return here, folder, nil
	}
	return ask
}

// at gives the modules of the folder dir, with the calls of x.
func at(x sio.IO, dir string) sio.IO {
	y := x.At(dir)
	y.Calls = x.Calls
	return y
}
