package hub

// The installed modules of the machine: a folder per module in ~/.se/modules, with its module.yaml and its program.
// The daemon reads them once, at its start, and again only when a file of them changed. It sees a change by the size
// and the time of the files, looked at in its own beat: no ask and no command reads them.

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/msg"
	"se/internal/resolve"
)

// ModulesEnv sets the folder of the installed modules (tests, and a development hub); else it is ~/.se/modules.
const ModulesEnv = "SE_MODULES"

// ModulesDir gives the folder of the installed modules of the machine; "" when the home folder is not known.
func ModulesDir(env map[string]string) string {
	if d := env[ModulesEnv]; d != "" {
		return d
	}
	for _, k := range []string{"HOME", "USERPROFILE"} {
		if h := env[k]; h != "" {
			return filepath.Join(h, ".se", "modules")
		}
	}
	return ""
}

// shelf is the folder dir of installed modules, as the daemon knows it.
type shelf struct {
	dir   string
	open  func(dir string) fs.FS   // Doors.Modules
	stamp func(path string) string // Doors.Stamp
	taken map[string]string        // the requests that SE's own modules answer
	files []string                 // what a change is seen by
	read  string                   // the stamps at the last read
	last  string                   // the stamps at the last look
}

// load reads the folder: the program of each module that has one, and what is wrong with the others.
func (s *shelf) load() ([]Component, []*msg.Refusal) {
	if s.dir == "" || s.open == nil || s.stamp == nil {
		return nil, nil
	}
	fsys := s.open(s.dir)
	s.files = []string{s.dir}
	if entries, err := fs.ReadDir(fsys, "."); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				s.files = append(s.files, filepath.Join(s.dir, e.Name(), resolve.ModuleFile))
			}
		}
	}
	s.read = s.look() // before the read: what changes during it is a change
	s.last = s.read
	ms, bad := resolve.Installed(fsys, filepath.ToSlash(s.dir), s.taken)
	var out []Component
	for _, m := range ms {
		if m.Program == nil {
			continue
		}
		program := filepath.Join(s.dir, m.Element, m.Program.File)
		stamp := s.stamp(program)
		if stamp == "" {
			if stamp = s.stamp(program + ".exe"); stamp != "" {
				program += ".exe"
			}
		}
		s.files = append(s.files, program)
		if stamp == "" {
			bad = append(bad, refused("the module folder "+filepath.ToSlash(filepath.Dir(program))+" has no program "+m.Program.File,
				"a module's folder holds the program that its module.yaml names", "install "+m.Element+" again, or remove its folder"))
			continue
		}
		out = append(out, Component{Name: m.Element, Version: VersionOf(m.Program.Version, stamp), Program: program,
			Args: m.Program.Args, Names: m.Program.Names})
	}
	s.read = s.look()
	s.last = s.read
	return out, bad
}

// look gives the stamps of the files.
func (s *shelf) look() string {
	var b strings.Builder
	for _, f := range s.files {
		b.WriteString(s.stamp(f) + "\n")
	}
	return b.String()
}

// changed says whether a file changed since the last read. It waits for a second look that finds the same: until then
// an installer may still write.
func (s *shelf) changed() bool {
	if len(s.files) == 0 {
		return false
	}
	now := s.look()
	same := now == s.last
	s.last = now
	return same && now != s.read
}

// answeredBySE gives the requests that the modules built into SE answer.
func answeredBySE() map[string]string {
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		return nil // the contracts of the daemon do not load either, and say so
	}
	return resolve.Answers(ms)
}

// shelfFindings keeps the machine findings about module folders as they are now.
type shelfFindings struct {
	told map[string]bool
	host *partHost
}

// set makes fs the findings of the kind rule, and clears those of it that are over.
func (t *shelfFindings) set(rule string, fs []msg.Finding) {
	now := map[string]bool{}
	for _, f := range fs {
		now[f.ID] = true
		if !t.told[f.ID] {
			t.host.finding(f)
		}
	}
	for id := range t.told {
		if strings.HasPrefix(id, rule+"@") && !now[id] {
			t.host.clear(id)
			delete(t.told, id)
		}
	}
	for id := range now {
		t.told[id] = true
	}
}

// broken tells of the module folders that do not load.
func (t *shelfFindings) broken(bad []*msg.Refusal) {
	var fs []msg.Finding
	for _, r := range bad {
		f := faultFinding("hub.module.broken", r.Cause, "warning", r.Cause)
		f.Expectation, f.Remedy = r.Expectation, r.Remedy
		fs = append(fs, f)
	}
	t.set("hub.module.broken", fs)
}

// missing tells of the modules that a project names and nobody installed.
func (t *shelfFindings) missing(names []string) {
	var fs []msg.Finding
	for _, n := range slices.Compact(names) {
		f := faultFinding("hub.module.missing", n, "warning", "a project names the component "+n+", and no installed module has that name")
		f.Expectation = "each component of " + resolve.ProjectFile + " that has no path and no remote is an installed module, or is optional"
		f.Remedy = "install " + n + ", or take it out of the components of " + resolve.ProjectFile
		fs = append(fs, f)
	}
	t.set("hub.module.missing", fs)
}
