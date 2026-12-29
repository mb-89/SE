package install

import (
	"errors"
	"regexp"
	"strings"

	sio "se/internal/io"
	"se/internal/io/releases"
)

// The programs that SE needs beside itself, in one table (IF2, Q7): each comes from the package manager of the system, by its
// id there. Go is none of them: RUNME brings it before it builds SE. Nor is the agent: it needs the person's account.

// dep is one dependency.
type dep struct {
	name, title string   // its name in the record of the installation, and for people
	winget, apt string   // its id at winget, and its package of apt; "" where this system does not need it
	probe       []string // the program with the words that make it say its version
	at          []string // where Windows has it: winget changes no PATH of a program that runs
	min         string   // the lowest version that does
	used        string   // what uses it, and so what a removal breaks (C21)
	shared      bool     // other programs of the person can use it by now, so it goes only on a yes of its own
	page        string   // SE runs without it, so its lack stops no installation; this page has the other ways to get it
}

func dependencies() []dep {
	return []dep{
		{name: "git", title: "Git", winget: "Git.Git", apt: "git", probe: []string{"git", "--version"}, at: []string{`%ProgramFiles%\Git\cmd\git.exe`},
			min: "2.43", used: "every element (SE keeps its state in Git)"},
		// The shell of the agent on Windows (DEC-U28). Since PowerShell 7.6 winget brings the MSIX package, whose program Windows
		// links in WindowsApps; before, and with an MSI, it stands in the program folder
		// (learn.microsoft.com/powershell/scripting/install/install-powershell-on-windows).
		{name: "pwsh", title: "PowerShell 7", winget: "Microsoft.PowerShell", probe: []string{"pwsh", "--version"},
			at:  []string{`%LOCALAPPDATA%\Microsoft\WindowsApps\pwsh.exe`, `%ProgramFiles%\PowerShell\7\pwsh.exe`},
			min: "7.3", used: "the shell of the agent on Windows", shared: true,
			page: "https://learn.microsoft.com/powershell/scripting/install/install-powershell-on-windows"},
	}
}

// id gives the name of the dependency at the package manager source; "" when that system does not need it.
func (d dep) id(source string) string {
	if source == "winget" {
		return d.winget
	}
	return d.apt
}

// line is the command that installs the dependency, as a person types it.
func (d dep) line(source string) string {
	if source == "winget" {
		return "winget install --id " + d.winget
	}
	return "apt install -y " + d.apt
}

// upgrade is the command that brings the newest version of it.
func (d dep) upgrade(source string) string {
	if source == "winget" {
		return "winget upgrade --id " + d.winget
	}
	return "sudo apt install --only-upgrade " + d.apt
}

// manager gives the package manager of the system.
func manager(x sio.IO) string {
	if name, _, _ := x.OS.Name(); name == "windows" {
		return "winget"
	}
	return "apt"
}

// deps gives the dependencies of the system that SE runs on.
func deps(x sio.IO) []dep {
	source := manager(x)
	var out []dep
	for _, d := range dependencies() {
		if d.id(source) != "" {
			out = append(out, d)
		}
	}
	return out
}

func names(ds []dep) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.name)
	}
	return out
}

var aVersion = regexp.MustCompile(`\d+\.\d+(\.\d+)?`)

// present gives the version of the dependency that is on the machine; "" for none: from the list of the packages, else from the
// program itself. It takes the newest of the one on the PATH and those where Windows has it: an old one on the PATH hides no new one.
func present(x sio.IO, d dep) (string, error) {
	machine, err := x.OS.Packages()
	if err != nil {
		return "", err
	}
	source := manager(x)
	for _, k := range []string{d.name, d.id(source)} {
		if v := machine[k]; v != "" {
			return v, nil
		}
	}
	places := []string{d.probe[0]}
	if source == "winget" {
		for _, p := range d.at {
			if at := expand(p, x.Env); at != "" {
				places = append(places, at)
			}
		}
	}
	newest := ""
	for _, p := range places {
		if r, err := x.OS.Start(p, d.probe[1:], nil, ""); err == nil && r.Exit == 0 {
			if v := aVersion.FindString(r.Stdout); v != "" && releases.Compare(v, newest) > 0 {
				newest = v
			}
		}
	}
	return newest, nil
}

var aVariable = regexp.MustCompile(`%(\w+)%`)

// expand puts the variables into a path of Windows; "" when one is not set. The case of a name does not count there: the bash
// of Git, which starts RUNME, writes PROGRAMFILES.
func expand(p string, env map[string]string) string {
	known := true
	out := aVariable.ReplaceAllStringFunc(p, func(v string) string {
		s := ""
		for k, has := range env {
			if strings.EqualFold(k, v[1:len(v)-1]) {
				s = has
			}
		}
		known = known && s != ""
		return s
	})
	if !known {
		return ""
	}
	return out
}

// wanted gives the version that SE wants: the one that the release names, else the lowest that does.
func wanted(x sio.IO, d dep) (string, error) {
	v, err := x.Releases.Package(d.name)
	if errors.Is(err, sio.ErrNotFound) {
		return d.min, nil
	}
	return v, err
}
