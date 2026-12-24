package install

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/io/doorset"
	"se/internal/io/files/filerules"
)

// A component brings a skill as skills/<skill>/SKILL.md in its folder of the installation, with more files beside it. SE's
// plugin holds the skills of every installed component, so they reach the agent on each host that SE sets up (MOD1.17).
// The folder says which skills there are: no code of SE names one.

// skillName is a name that Claude Code takes for /se:<name>.
var skillName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const componentsDir = "components/"

// skills are the skills that the components of a lock bring: their files by the path in the plugin, their names by
// component, and a warning for each that is left out.
type skills struct {
	files  map[string][]byte
	of     map[string][]string
	warned []cli.Note
}

// skillsOf reads the skills of the components in the lock l. taken holds the files of the plugin that SE itself makes: a
// command of SE keeps its name.
func skillsOf(x doorset.IO, l lock, taken map[string][]byte) skills {
	out := skills{files: map[string][]byte{}, of: map[string][]string{}}
	in := map[[2]string][]string{} // by component and skill: the paths of its files in the installation
	for _, p := range slices.Sorted(maps.Keys(l.Files)) {
		f := strings.SplitN(p, "/", 5) // components/<name>/skills/<skill>/<file>
		if len(f) == 5 && f[0]+"/" == componentsDir && f[2] == "skills" {
			in[[2]string{f[1], f[3]}] = append(in[[2]string{f[1], f[3]}], p)
		}
	}
	owner := map[string]string{} // by skill: the component whose skill is in the plugin
	for _, k := range slices.SortedFunc(maps.Keys(in), func(a, b [2]string) int { return strings.Compare(a[0]+"/"+a[1], b[0]+"/"+b[1]) }) {
		comp, skill := k[0], k[1]
		from, to := componentsDir+comp+"/skills/"+skill+"/", "skills/"+skill+"/"
		leave := func(cause, remedy string) {
			out.warned = append(out.warned, cli.Note{Cause: "the skill " + skill + " of " + comp + " is left out: " + cause, Remedy: remedy})
		}
		mine := false
		for p := range taken {
			mine = mine || strings.HasPrefix(p, to)
		}
		switch {
		case mine:
			leave("/se:"+skill+" is a command of SE", "give the skill another name in "+comp)
			continue
		case owner[skill] != "":
			leave(owner[skill]+" brings one of that name", "remove one of the two components, or give the skill another name")
			continue
		case !skillName.MatchString(skill):
			leave("its name is not lowercase words joined by -", "give the skill another name in "+comp)
			continue
		case !slices.Contains(in[k], from+"SKILL.md"):
			leave("it has no SKILL.md", "add "+from+"SKILL.md in "+comp)
			continue
		}
		read, bad := map[string][]byte{}, ""
		for _, p := range in[k] {
			b, err := x.Files.Read(x.Install + "/" + p)
			if err != nil {
				bad = p + " cannot be read (" + err.Error() + ")"
			} else if sum(b) != l.Files[p] {
				bad = p + " differs from the lockfile"
			}
			read[to+strings.TrimPrefix(p, from)] = b
		}
		if bad != "" {
			leave(bad, "remove "+comp+" and install it again")
			continue
		}
		maps.Copy(out.files, read)
		owner[skill] = comp
		out.of[comp] = append(out.of[comp], skill)
	}
	return out
}

// skillsNow gives the skills of the installed components, as the plugin holds them.
func (s *setup) skillsNow() (skills, error) {
	own, err := own(s.x, s.l.SE)
	if err != nil {
		return skills{}, err
	}
	return skillsOf(s.x, s.l, own), nil
}

// refresh writes the registration in each harness again, after a component came or went.
func (s *setup) refresh() error {
	if s.l.SE == "" {
		return nil
	}
	for _, h := range s.l.Harnesses {
		if err := register(s.x, h, s.l); err != nil {
			return fmt.Errorf("%s: %w", h, err)
		}
	}
	return nil
}

// tell adds the warnings of the skills that are left out to the answer, when a harness has the plugin.
func (s *setup) tell(a cli.Answer) cli.Answer {
	if !slices.Contains(s.l.Harnesses, "claude") {
		return a
	}
	k, err := s.skillsNow()
	if err != nil {
		return a
	}
	for _, n := range k.warned {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return a
}

// foreign says whether the file p of the installation is one of a component that SE's release does not hold: SE cannot write
// it again.
func foreign(x doorset.IO, p string) bool {
	_, err := content(x, p)
	return strings.HasPrefix(p, componentsDir) && errors.Is(err, fs.ErrNotExist)
}

// emptied removes the folder of each skill in the plugin dir that no file of want is in. gone are the files that went.
func emptied(x doorset.IO, dir string, gone []string, want map[string][]byte) error {
	for _, p := range gone {
		f := strings.SplitN(p, "/", 3)
		if len(f) < 3 || f[0] != "skills" {
			continue
		}
		top, used := f[0]+"/"+f[1]+"/", false
		for w := range want {
			used = used || strings.HasPrefix(w, top)
		}
		if !used {
			if err := x.Files.RemoveAll(dir+strings.TrimSuffix(top, "/"), filerules.Installer); err != nil {
				return err
			}
		}
	}
	return nil
}
