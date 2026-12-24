package install

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/filerules"
	"se/internal/msg"
	"se/internal/resolve"
)

// This file is the editable mode (ST1.7, F11.j): one project uses a component from a folder on this machine. The folder's
// own RUNME.cmd makes it ready, and the record in the project's .se/modules/ tells the hub what to start for this project
// alone. Only the setup builds, never a session, and only for a tag that a person typed into se.local.yaml.

// Tags is what the setup asks about the editable tags of the clone, which the settings keep. Its caller brings it, for the
// setup runs with no hub that it could ask.
type Tags struct {
	Read    func(x sio.Clone) (map[string]string, []*msg.Refusal)                         // each tagged component, with its folder as written
	Folders func(x sio.Clone, root string) ([]Folder, []*msg.Refusal)                     // those that the project uses, sorted by name
	Set     func(x sio.Clone, root, path, written string) (name string, r *msg.Refusal)   // tags the component in the folder path
	Drop    func(x sio.Clone, name string) (had bool, r *msg.Refusal)                     // takes the tag away
	Run     func(x sio.Clone, dir string) (words []string, ok bool, refused *msg.Refusal) // the program that starts the component in dir
	On      func(x sio.Clone, name string) bool                                           // the setting component.<name>
}

// clone gives the clone that the setup runs in.
func clone(x doorset.IO) sio.Clone { return sio.Clone{Files: x.Files, Git: x.VCS} }

// Folder is an editable component and the folder it comes from, absolute.
type Folder struct{ Name, Path string }

// recordPath is the project's own install record, in the form of the machine's one (hub.Record).
const recordPath = hub.OwnModules + "/" + hub.RecordFile

// editableWord is the version of an editable component before the hash of its folder.
const editableWord = "editable"

// root gives the absolute top folder of the project that the setup runs in.
func root(x doorset.IO) string {
	dir := filepath.ToSlash(x.Path("."))
	if rel, err := x.Files.Rel(dir); err == nil && rel != "." {
		dir = strings.TrimSuffix(dir, "/"+rel)
	}
	return dir
}

// builds is what build did: the lines of the report, and what a person must look at.
type builds struct {
	lines []string
	notes []cli.Note
}

func (b builds) on(a cli.Answer) cli.Answer {
	for _, n := range b.notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return a
}

func (b *builds) say(r *msg.Refusal) {
	b.notes = append(b.notes, cli.Note{Cause: r.Cause, Remedy: r.Remedy})
}

// build makes each editable component of the project ready, and writes the record of them. One that fails keeps the build
// that it had. A component with no tag any more goes from the record, and with none left the project runs the machine's
// builds. With no tag and no record it does nothing.
func (s *setup) build() (out builds, err error) {
	x := s.x
	if x.Files == nil || x.Dir == "" {
		return out, nil
	}
	old, had, err := readRecord(x)
	if err != nil {
		out.notes = append(out.notes, cli.Note{Cause: recordPath + " cannot be read, so every editable component is built again (" + err.Error() + ")", Remedy: "none needed"})
	}
	tags, _ := s.tags.Read(clone(x))
	if len(tags) == 0 && !had {
		out.notes = append(out.notes, missing(x, old)...)
		return out, nil
	}
	folders, refused := s.tags.Folders(clone(x), root(x))
	for _, p := range refused {
		out.say(p)
	}
	was := map[string]hub.Component{}
	for _, c := range old.Components {
		was[c.Name] = c
	}
	var now hub.Record
	for _, it := range folders { // sorted by name
		if it.Name == "se" { // one SE serves the machine: its RUNME.cmd installs it
			continue
		}
		before, there := was[it.Name]
		c, bad := s.ready(it)
		if bad != nil {
			if there {
				bad.Cause += "; the build " + before.Version + " stays in use"
				now.Components = append(now.Components, before)
			}
			out.say(bad)
			continue
		}
		now.Components = append(now.Components, c)
		if c.Program != "" && !c.Hub {
			out.notes = append(out.notes, cli.Note{Cause: it.Name + " " + idle, Remedy: "se help add component says what it needs; a tool file needs none of it"})
		}
		if !there || before.Version != c.Version {
			out.lines = append(out.lines, it.Name+" "+c.Version+", from "+it.Path)
		}
	}
	out.notes = append(out.notes, missing(x, now)...)
	return out, writeRecord(x, now)
}

// ready lets the RUNME.cmd of the component's folder get it ready, and gives its entry for the record.
func (s *setup) ready(it Folder) (hub.Component, *msg.Refusal) {
	x := s.x
	c := hub.Component{Name: it.Name, Names: []string{}, Dependencies: []string{}, Enabled: s.tags.On(clone(x), it.Name)}
	refuse := func(cause, expects, remedy string) (hub.Component, *msg.Refusal) {
		return c, msg.Refuse(errid.InstallEditable, it.Name+", editable from "+it.Path+": "+cause, expects, remedy)
	}
	words, runs, bad := s.tags.Run(clone(x), it.Path)
	if bad != nil {
		return c, bad
	}
	c.Dependencies = append(c.Dependencies, needs(x, it.Path)...)
	if runs {
		var r sio.Result
		err := s.slow("get "+it.Name+" ready", func() (err error) {
			r, err = x.Programs.Run("sh", []string{it.Path + "/RUNME.cmd", "install"}, "")
			return err
		})
		if err != nil {
			return refuse("its RUNME.cmd does not start ("+err.Error()+")", "a folder with RUNME.cmd at its top", "put RUNME.cmd there, then "+buildAgain)
		}
		if r.Exit != 0 {
			return refuse("its RUNME.cmd failed: "+lastLines(r, 3), "a component that its own RUNME.cmd gets ready", "make "+it.Path+"/RUNME.cmd install pass, then "+buildAgain)
		}
		var ok bool
		if c.Program, ok = program(x, words[0]); !ok {
			return refuse("its program "+words[0]+" is not there", "the program that run: names, once RUNME.cmd is done",
				"open a new terminal when it was installed just now; else correct run: in its se.yaml; then "+buildAgain)
		}
		c.Args = words[1:]
	}
	if b, err := x.Files.Read(it.Path + "/module.yaml"); err == nil {
		if c.Names, err = resolve.Answers(it.Name+"/module.yaml", b); err != nil && runs {
			return refuse("its module.yaml does not read ("+firstOf(err.Error())+")", "a module.yaml as SE reads it", "correct it, then "+buildAgain)
		}
	}
	if c.Names == nil {
		c.Names = []string{}
	}
	c.Hub = c.Program != "" && len(c.Names) > 0
	sum, err := contentOf(x, it.Path)
	if err != nil {
		return refuse("its files cannot be read ("+err.Error()+")", "a folder that SE can read", "check the rights of the folder, then "+buildAgain)
	}
	c.Version = editableWord + "+" + sum[:8]
	return c, nil
}

// idle says why the hub starts no program of a component: it starts what answers a request.
const idle = "does not run: its module.yaml names no request that it answers"

// buildAgain is the command that gets the editable components of the project ready again.
const buildAgain = "RUNME setup install"

// program gives the absolute path of the program word of a line run:. A program of the folder has .exe on Windows, which
// run: leaves out. A bare name is on the PATH, or in ~/.local/bin, where RUNME.cmd looks too.
func program(x doorset.IO, word string) (string, bool) {
	there := func(p string) bool { _, err := x.Files.Read(p); return err == nil }
	if strings.Contains(word, "/") {
		for _, p := range []string{path.Join(path.Dir(word), x.Programs.File(path.Base(word))), word} {
			if there(p) {
				return p, true
			}
		}
		return "", false
	}
	if p, ok := x.Programs.Where(word); ok {
		return p, true
	}
	p := path.Join(filepath.ToSlash(x.Home), ".local/bin", x.Programs.File(word))
	return p, x.Home != "" && there(p)
}

// contentOf gives the hash of the files of the folder dir: those that Git tracks there or would track. So the output of a
// build, which Git ignores, changes no version. A folder with no Git has all its files, but for .git.
func contentOf(x doorset.IO, dir string) (string, error) {
	if x.At != nil {
		y := x.At(dir)
		if ps, ok := tracked(y, dir); ok {
			return filerules.TreeHash(y.Files.Read, ps)
		}
	}
	ps, err := below(x, dir+"/")
	if err != nil {
		return "", err
	}
	ps = slices.DeleteFunc(ps, func(p string) bool { return strings.HasPrefix(p, ".git/") })
	slices.Sort(ps)
	return filerules.TreeHash(func(p string) ([]byte, error) { return x.Files.Read(dir + "/" + p) }, ps)
}

// tracked gives the files of the folder dir that Git tracks or would track, as the repository of y names them; false with
// no repository.
func tracked(y doorset.IO, dir string) ([]string, bool) {
	ps, err := y.VCS.Files("HEAD")
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, false
	}
	more, err := y.VCS.Changed("HEAD")
	if err != nil {
		if more, err = y.VCS.Untracked(); err != nil {
			return nil, false
		}
	}
	at, err := y.Files.Rel(dir)
	if err != nil {
		return nil, false
	}
	ps = append(ps, more...)
	slices.Sort(ps)
	return slices.DeleteFunc(slices.Compact(ps), func(p string) bool {
		if at != "." && !strings.HasPrefix(p, at+"/") {
			return true
		}
		_, err := y.Files.Read(p)
		return errors.Is(err, sio.ErrNotFound) || strings.HasSuffix(p, "/")
	}), true
}

// needs gives the components that the se.yaml of the folder dir ("" for the project's own) asks for, sorted, without those
// for its development alone and without what brings its own source: modules of templates and tool files.
func needs(x doorset.IO, dir string) []string {
	b, err := x.Files.Read(path.Join(dir, sio.ProjectFile))
	var doc struct {
		Components map[string]struct {
			Dev      bool   `yaml:"dev"`
			Optional bool   `yaml:"optional"`
			Remote   string `yaml:"remote"`
			Path     string `yaml:"path"`
			File     string `yaml:"sha256"`
		} `yaml:"components"`
	}
	if err != nil || yaml.Unmarshal(b, &doc) != nil {
		return nil
	}
	var out []string
	for _, n := range slices.Sorted(maps.Keys(doc.Components)) {
		if c := doc.Components[n]; n != "se" && !c.Dev && !c.Optional && c.Remote == "" && c.Path == "" && c.File == "" {
			out = append(out, n)
		}
	}
	return out
}

// toolFiles names the tool files that the project uses, each with its version, for the list. The module of the tool files reads them.
func toolFiles(x doorset.IO) []string {
	if x.Files == nil {
		return nil
	}
	b, err := x.Files.Read(sio.ProjectFile)
	var doc struct {
		Components map[string]struct {
			Source  string `yaml:"source"`
			Version string `yaml:"version"`
			File    string `yaml:"sha256"`
		} `yaml:"components"`
	}
	if err != nil || yaml.Unmarshal(b, &doc) != nil {
		return nil
	}
	var out []string
	for _, n := range slices.Sorted(maps.Keys(doc.Components)) {
		if c := doc.Components[n]; c.File != "" {
			out = append(out, strings.TrimSpace(n+" "+c.Version)+", a tool file of this project ("+c.Source+")")
		}
	}
	return out
}

// missing names each component that the project or one of its editable ones asks for and that is not here, with the one that
// needs it (Q17.c). SE installs no released component yet, so the way out is a folder.
func missing(x doorset.IO, rec hub.Record) []cli.Note {
	have := func(n string) bool {
		return slices.ContainsFunc(rec.Components, func(c hub.Component) bool { return c.Name == n })
	}
	users := map[string][]string{}
	for _, n := range needs(x, "") {
		users[n] = append(users[n], "this project")
	}
	for _, c := range rec.Components {
		for _, n := range c.Dependencies {
			users[n] = append(users[n], c.Name)
		}
	}
	var out []cli.Note
	for _, n := range slices.Sorted(maps.Keys(users)) {
		if !have(n) {
			out = append(out, cli.Note{Cause: n + " is missing, and " + strings.Join(users[n], " and ") + " needs it",
				Remedy: "RUNME setup install --editable <the folder of " + n + ">; SE cannot fetch a released component yet"})
		}
	}
	return out
}

func readRecord(x doorset.IO) (r hub.Record, there bool, err error) {
	b, err := x.Files.Read(recordPath)
	if errors.Is(err, sio.ErrNotFound) {
		return r, false, nil
	}
	if err == nil {
		r, err = hub.ReadRecord(b)
	}
	return r, true, err
}

// writeRecord writes the record of the project, or takes it away when it names nothing. The same record is not written.
func writeRecord(x doorset.IO, r hub.Record) error {
	old, err := x.Files.Read(recordPath)
	if len(r.Components) == 0 {
		if errors.Is(err, sio.ErrNotFound) {
			return nil
		}
		return x.Files.Remove(recordPath, filerules.Installer)
	}
	b, _ := json.MarshalIndent(r, "", " ")
	if b = append(b, '\n'); err == nil && bytes.Equal(old, b) {
		return nil
	}
	return x.Files.Write(recordPath, b, filerules.Installer)
}

// editable is `RUNME setup install --editable <folder>`: it tags the component of the folder and gets it ready.
func (s *setup) editable(typed string) cli.Answer {
	x := s.x
	const usage = "RUNME setup install --editable <folder of the component>"
	if x.Dir == "" {
		return cli.Refuse(errid.CliUsage, "no project folder", usage)
	}
	top, abs := root(x), filepath.ToSlash(filepath.Clean(x.Path(typed)))
	written := abs
	if !filepath.IsAbs(filepath.FromSlash(typed)) && !path.IsAbs(typed) { // a relative path stays one, from the top of the project
		if rel, err := filepath.Rel(filepath.FromSlash(top), filepath.FromSlash(abs)); err == nil {
			written = filepath.ToSlash(rel)
		}
	}
	name, bad := s.tags.Set(clone(x), top, abs, written)
	if bad != nil {
		return cli.Refuse(bad.ID, bad.Cause, bad.Remedy)
	}
	if name == "se" {
		return s.editableSE(abs, written)
	}
	b, err := s.build()
	if err != nil {
		return unkept(err)
	}
	rec, _, _ := readRecord(x)
	if !slices.ContainsFunc(rec.Components, func(c hub.Component) bool { return c.Name == name }) { // its first build failed
		_, _ = s.tags.Drop(clone(x), name)
		_, _ = s.build()
		return cli.Refuse(errid.InstallEditable, b.notes[0].Cause, b.notes[0].Remedy)
	}
	return b.on(cli.Result(strings.Join(append(b.lines, "this project uses "+name+" from "+written+"; after a change there: "+buildAgain), "\n")))
}

// editableSE installs the SE that its own RUNME.cmd has just built, for the whole machine: one SE serves all projects.
func (s *setup) editableSE(abs, written string) cli.Answer {
	if here := s.x.Env["here"]; here != "" && filepath.ToSlash(filepath.Clean(here)) != abs {
		_, _ = s.tags.Drop(clone(s.x), "se")
		return cli.Refuse(errid.InstallEditable, "this RUNME.cmd is of the SE in "+here+", and it installs only that one",
			"in "+abs+": RUNME.cmd setup install --editable .")
	}
	a := s.install("", "", false)
	if a.Kind != cli.Done {
		_, _ = s.tags.Drop(clone(s.x), "se")
		return a
	}
	a.Result += "\nSE is editable, from " + written + ", for every project of this machine; after a change there: RUNME.cmd setup install"
	return a
}

func unkept(err error) cli.Answer {
	return cli.Fail(errid.InstallWrite, "cannot write "+recordPath+" ("+err.Error()+")", buildAgain)
}

// released is `RUNME setup install <name>` for a component with a tag: the tag goes, and with it the build of the folder.
// ok is false when the project has no such tag.
func (s *setup) released(name string) (a cli.Answer, ok bool) {
	if s.x.Dir == "" {
		return a, false
	}
	had, bad := s.tags.Drop(clone(s.x), name)
	if bad != nil {
		return cli.Refuse(bad.ID, bad.Cause, bad.Remedy), true
	}
	if !had {
		return a, false
	}
	if name == "se" {
		return s.install("", "", false), true
	}
	b, err := s.build()
	if err != nil {
		return unkept(err), true
	}
	return b.on(cli.Result(strings.Join(append(b.lines, name+" is not editable any more"), "\n"))), true
}

// removeEditable is `RUNME setup remove <name>` for an editable component: it names who needs it (Q17.c).
func (s *setup) removeEditable(name string) (cli.Answer, bool) {
	if s.x.Dir == "" {
		return cli.Answer{}, false
	}
	rec, _, _ := readRecord(s.x)
	var users []string
	if slices.Contains(needs(s.x, ""), name) {
		users = append(users, "this project")
	}
	for _, c := range rec.Components {
		if slices.Contains(c.Dependencies, name) {
			users = append(users, c.Name)
		}
	}
	had, bad := s.tags.Drop(clone(s.x), name)
	if bad != nil {
		return cli.Refuse(bad.ID, bad.Cause, bad.Remedy), true
	}
	if !had {
		return cli.Answer{}, false
	}
	rec.Components = slices.DeleteFunc(rec.Components, func(c hub.Component) bool { return c.Name == name })
	if err := writeRecord(s.x, rec); err != nil {
		return unkept(err), true
	}
	a := cli.Result("removed " + name + "; its folder stays as it is")
	if len(users) > 0 {
		a = a.Warn(name+" is missing now, and "+strings.Join(users, " and ")+" needs it", "RUNME setup install --editable <the folder of "+name+">, or take "+name+" out of the components of who needs it")
	}
	return a, true
}

// editables gives a line for each editable component of the project, and what of them is missing.
func (s *setup) editables() (lines []string, notes []cli.Note) {
	x := s.x
	if x.Dir == "" {
		return nil, nil
	}
	tags, bad := s.tags.Read(clone(x))
	for _, b := range bad {
		notes = append(notes, cli.Note{Cause: b.Cause, Remedy: b.Remedy})
	}
	rec, _, _ := readRecord(x)
	for _, n := range slices.Sorted(maps.Keys(tags)) {
		l := n + " editable, from " + tags[n]
		i := slices.IndexFunc(rec.Components, func(c hub.Component) bool { return c.Name == n })
		switch {
		case n == "se":
			l += " (for every project of this machine)"
		case i < 0:
			l += " (not built: " + buildAgain + ")"
		default:
			l += " (" + rec.Components[i].Version + ")"
			if c := rec.Components[i]; !s.tags.On(clone(x), n) {
				l += ": off (component." + n + ")"
				if c.Enabled {
					l += ", from the next " + buildAgain + " on"
				}
			} else if c.Program != "" && !c.Hub {
				l += ": " + idle
			}
		}
		lines = append(lines, l)
	}
	return lines, append(notes, missing(x, rec)...)
}

// lastLines gives the last n lines that r wrote, in one line.
func lastLines(r sio.Result, n int) string {
	ls := slices.DeleteFunc(strings.Split(strings.TrimSpace(r.Stderr+"\n"+r.Stdout), "\n"), func(l string) bool { return strings.TrimSpace(l) == "" })
	if len(ls) == 0 {
		return fmt.Sprintf("exit code %d", r.Exit)
	}
	return strings.Join(ls[max(0, len(ls)-n):], " / ")
}

func firstOf(s string) string { l, _, _ := strings.Cut(strings.TrimSpace(s), "\n"); return l }
