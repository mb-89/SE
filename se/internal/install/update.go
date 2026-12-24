package install

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files/owns"
	"se/internal/io/releases"
)

// The updates of SE. RUNME, the start file of the folder that SE was installed from, knows what is new and takes it: SE
// only asks it and calls it. What counts as new is on the branch that this folder follows.

// UpdatesFile holds, in the installation, what RUNME would take now, one line each. The band reads it in every folder.
const UpdatesFile = "updates"

// Look asks RUNME what it would take, and writes that down for the band. No answer is no update.
func Look(x sio.IO) error {
	l, err := readLock(x)
	if err != nil {
		return err
	}
	said := ""
	if l.From != "" {
		ask := []string{l.From + "/RUNME.cmd", "update", "--dry-run"}
		if l.Commit != "" { // that clone can be newer than SE: somebody pulled it by hand
			ask = append(ask, l.Commit)
		}
		if r, err := x.Programs.Run("sh", ask, ""); err == nil && r.Exit == 0 {
			said = r.Stdout
		}
	}
	if strings.TrimSpace(said) == "" {
		return x.Files.Remove(x.Install+"/"+UpdatesFile, owns.Installer)
	}
	return x.Files.Write(x.Install+"/"+UpdatesFile, []byte(said), owns.Installer)
}

// Installed says whether this machine has an installed SE.
func Installed(x sio.IO) bool {
	l, _ := readLock(x)
	return l.SE != ""
}

// Date gives the day (UTC) of the commit that the installed SE is of; "" where it is not known.
func Date(x sio.IO) string {
	l, _ := readLock(x)
	return l.Date
}

// Updates gives what the last Look wrote down.
func Updates(x sio.IO) []string {
	b, _ := x.Files.Read(x.Install + "/" + UpdatesFile)
	return slices.DeleteFunc(strings.Split(string(b), "\n"), func(l string) bool { return strings.TrimSpace(l) == "" })
}

// Removal says how SE goes from this machine: the start file that installed it removes it, for a program cannot take itself away
// on each system. A clone that is gone is made again.
func Removal(x sio.IO) string {
	const again = "clone SE's repository again, then run RUNME.cmd setup remove in it"
	if here := x.Env["here"]; here != "" { // RUNME.cmd runs this and says its folder
		return "run in a terminal: " + inShell(here+"/RUNME.cmd") + " setup remove"
	}
	l, err := readLock(x)
	if err != nil || l.From == "" || x.Folder == nil {
		return again
	}
	if _, err := x.Folder(l.From).Read("RUNME.cmd"); err != nil {
		return again + "; it is no longer in " + l.From
	}
	return "run in a terminal: " + inShell(l.From+"/RUNME.cmd") + " setup remove"
}

// inShell gives the program p as cmd, PowerShell and sh all start it. With a blank in it no one form does: cmd and sh take it
// in quotes, and PowerShell takes that for a text, unless & stands before it.
func inShell(p string) string {
	if !strings.Contains(p, " ") {
		return p
	}
	return "(in PowerShell with & before it) \"" + p + "\""
}

// Commands are the commands of se that this module answers, beside the setup of RUNME.
func Commands() map[string]func(x sio.IO, words []string, t cli.Term) cli.Answer {
	return map[string]func(x sio.IO, words []string, t cli.Term) cli.Answer{
		"update":  func(x sio.IO, words []string, t cli.Term) cli.Answer { return Update(x, words, t.Err) },
		"version": func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return cli.Result(version(x)) },
	}
}

// version is `se version`: the release, and the day of the commit that the installed SE is of (Date).
func version(x sio.IO) string {
	if d := Date(x); d != "" {
		return releases.This() + ", " + d
	}
	return releases.This()
}

// Update is `se update`: it calls RUNME's update, which builds the new version and installs it, or goes back. A session
// that is open works with the new one; only the agent text is one that the harness read at its start.
func Update(x sio.IO, args []string, progress io.Writer) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse(errid.CliUsage, "se update takes no arguments", "se update")
	}
	l, err := readLock(x)
	if err != nil {
		return cli.Fail(errid.InstallRecord, "cannot read "+x.Install+"/"+lockName+" ("+err.Error()+")", repair)
	}
	if l.From == "" {
		return cli.Refuse(errid.InstallUpdateFolder, "SE does not know the RUNME.cmd that installed it",
			"run RUNME.cmd install in a clone of SE")
	}
	fmt.Fprintln(progress, "SE builds its new version; this can take some minutes")
	var r sio.Result
	err = cli.Slow(x.Clock, progress, x.Clock.Now(), "the new version of SE", func() (err error) {
		r, err = x.Programs.Run("sh", []string{l.From + "/RUNME.cmd", "update"}, "")
		return err
	})
	if err != nil {
		return cli.Fail(errid.InstallUpdateFailed, "RUNME does not start in "+l.From+" ("+err.Error()+")", "run RUNME.cmd install in a clone of SE")
	}
	said := strings.Split(strings.TrimSpace(r.Stderr), "\n")
	last := said[len(said)-1]
	if r.Exit != 0 {
		cause, remedy, _ := strings.Cut(strings.TrimPrefix(last, "RUNME: refused: "), "; remedy: ")
		fmt.Fprintln(progress, strings.Join(said[max(0, len(said)-12):len(said)-1], "\n")) // what git or the build said
		return cli.Fail(errid.InstallUpdateFailed, "SE stays as it is. In "+l.From+": "+cause, cmp.Or(remedy, "run RUNME.cmd install in a clone of SE"))
	}
	if slices.Contains(l.Harnesses, "claude") {
		last += "\nThis session works with it now. Read " + pluginDir(x) + "agents/se.md: it holds in place of the text on SE that this session began with."
	}
	return cli.Result(last)
}
