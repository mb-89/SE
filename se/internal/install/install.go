// Package install is E1 Installer: `RUNME setup` (C21) installs, lists, upgrades, repairs and removes SE and its
// components. It keeps the installed files and their lockfile (C01), registers SE in the harnesses (C23), gets the
// packages through the OS door (C44) and SE's releases from the release source (C22).
package install

import (
	"cmp"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/io/statedir"
)

// release holds the files of the SE release: what the se component and each package component install (a package
// component's files are in components/<name>/; Git has none). SE has no Git hook (CR-13 #828).
//
//go:embed release
var release embed.FS

// harnesses are the harness programs SE installs for (C23), in the order of the report.
func harnesses() []string { return []string{"claude", "copilot"} }

// packages are the components SE installs through the system package manager, in the order of the report: Git only
// (CR-13 #828, #829: SE checks its prose rules itself and has no Git hook).
func packages() []string { return []string{"git"} }

// components are the packages and the optional components, in the order of the report.
func components() []string { return append(packages(), optional()...) }

// usedBy names the elements that use each package, and what a removal breaks (C21).
func usedBy() map[string]string {
	return map[string]string{
		"git": "every element (SE keeps its state in Git)",
		obs:   "the pages of SE (the documentation, the process, a review copy, the report of a retro)",
	}
}

const (
	lockName = "apm.lock"
	again    = "RUNME setup install, once the cause is fixed"
	repair   = "RUNME setup repair"
)

// TestedOn gives the operating systems the suites of the installed release ran on (C01 use 4): SE is built and
// tested on Linux (C44).
func TestedOn() []string { return []string{"linux"} }

// Found lists the harnesses that answer `<name> --version` on this machine.
func Found(p sio.Programs) []string {
	var out []string
	for _, h := range harnesses() {
		if r, err := p.Run(h, []string{"--version"}, ""); err == nil && r.Exit == 0 {
			out = append(out, h)
		}
	}
	return out
}

// component is one package SE installed, or found on the machine before (a removal keeps that one).
type component struct {
	Version string `json:"version"`
	Source  string `json:"source"`
	Before  bool   `json:"before,omitempty"`
}

// lock is the lockfile of the installation (C01): the SE release, the harnesses SE is registered in, the packages,
// and one SHA-256 per installed file.
type lock struct {
	Format     string               `json:"format"`
	SE         string               `json:"se,omitempty"`
	From       string               `json:"from,omitempty"`   // the folder of the RUNME that installed SE (update.go)
	Commit     string               `json:"commit,omitempty"` // the commit of that folder then
	Date       string               `json:"date,omitempty"`   // its day, for people
	Harnesses  []string             `json:"harnesses,omitempty"`
	TestedOn   []string             `json:"tested_on,omitempty"`
	Components map[string]component `json:"components"`
	Files      map[string]string    `json:"files"`
}

func readLock(x sio.IO) (lock, error) {
	l := lock{Format: "apm-lock/1", Components: map[string]component{}, Files: map[string]string{}}
	if x.Install == "" { // no installation known: nothing installed
		return l, nil
	}
	b, err := x.Files.Read(x.Install + "/" + lockName)
	if errors.Is(err, sio.ErrNotFound) {
		return l, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &l)
	}
	return l, err
}

// writeLock writes the lockfile; with nothing installed it removes it.
func writeLock(x sio.IO, l lock) error {
	p := x.Install + "/" + lockName
	if l.SE == "" && len(l.Components) == 0 {
		return x.Files.Remove(p, files.Installer)
	}
	b, _ := json.MarshalIndent(l, "", " ")
	return x.Files.Write(p, append(b, '\n'), files.Installer)
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// owned gives the release files of a component: the se component has every file but those of components/.
func owned(x sio.IO, name string) []string {
	var out []string
	_ = fs.WalkDir(release, "release", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel := strings.TrimPrefix(p, "release/")
			comp, _, _ := strings.Cut(strings.TrimPrefix(rel, "components/"), "/")
			if !strings.HasPrefix(rel, "components/") {
				comp = "se"
			}
			if comp == name {
				out = append(out, rel)
			}
		}
		return nil
	})
	if name == "se" {
		for _, n := range programNames() {
			out = append(out, Program(x, n))
		}
		tools, _ := sideTools(x) // put says why the clone cannot be read
		out = append(out, tools...)
	}
	return out
}

// toolsDir holds the source of the side tools, in the clone of SE and in the installation: se tool builds a tool there on
// its first call.
const toolsDir = "tools/"

// sideTools gives the source files of the side tools in the clone whose RUNME.cmd runs: each folder of tools/ with a go.mod.
// A clone with no tools/ has none.
func sideTools(x sio.IO) ([]string, error) {
	here := x.Env["here"]
	if here == "" {
		return nil, nil
	}
	names, err := x.Files.List(here + "/" + toolsDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	var out []string
	for _, n := range names {
		dir := toolsDir + strings.TrimSuffix(n, "/") + "/"
		if _, err := x.Files.Read(here + "/" + dir + "go.mod"); err != nil {
			continue
		}
		ps, err := below(x, here+"/"+dir)
		if err != nil {
			return nil, err
		}
		for _, p := range ps {
			out = append(out, dir+p)
		}
	}
	return out, nil
}

// binaries are the programs in the installation: se (CR-13 #812), the hub se-hub (MOD2) and the hook client se-hook
// (AB1.2), side by side.
// The release source gives them. It maps each path to the program's name; the file name is the system's (CI1.2).
func binaries(x sio.IO) map[string]string {
	out := map[string]string{}
	for _, n := range programNames() {
		out[Program(x, n)] = n
	}
	return out
}

// programNames are the names of the installed programs.
func programNames() []string { return []string{"se-hub", "se", "se-hook"} }

// Program gives the path in the installation of the program name: bin/<name>, with .exe on Windows (CI1.2).
func Program(x sio.IO, name string) string {
	if x.Programs == nil {
		return "bin/" + name
	}
	return "bin/" + x.Programs.File(name)
}

// content gives the text of a release file: a program from the release source, the others embedded.
func content(x sio.IO, p string) ([]byte, error) {
	if n, ok := binaries(x)[p]; ok {
		return x.Releases.Program(n)
	}
	if strings.HasPrefix(p, toolsDir) {
		return x.Files.Read(x.Env["here"] + "/" + p)
	}
	return release.ReadFile("release/" + p)
}

// write writes a release file into the installation; the programs are executable.
func write(x sio.IO, p string) ([]byte, error) {
	b, err := content(x, p)
	if err == nil {
		err = x.Files.Write(x.Install+"/"+p, b, files.Installer)
	}
	if _, bin := binaries(x)[p]; err == nil && bin {
		err = x.OS.Mode(x.Install+"/"+p, 0o755)
	}
	return b, err
}

// put writes the release files of a component into the installation and records them in the lock.
func put(x sio.IO, l *lock, name string) error {
	ps := owned(x, name)
	if name == "se" { // a file that a side tool has no more would be built with it
		if _, err := sideTools(x); err != nil {
			return err
		}
		if x.Env["here"] != "" { // an install that knows no clone keeps the tools
			if err := dropTools(x, l, ps); err != nil {
				return err
			}
		}
	}
	for _, p := range ps {
		b, err := write(x, p)
		if err != nil {
			return err
		}
		l.Files[p] = sum(b)
	}
	return nil
}

// rebuilt gives the files of SE whose release content differs from the lock, and those that a side tool has no more: another
// build of the same release.
func rebuilt(x sio.IO, l lock) ([]string, error) {
	var out []string
	ps := owned(x, "se")
	for _, p := range ps {
		b, err := content(x, p)
		if err != nil {
			return nil, err
		}
		if l.Files[p] != sum(b) {
			out = append(out, p)
		}
	}
	if _, err := sideTools(x); err != nil || x.Env["here"] == "" { // no clone says what a side tool has
		return out, nil
	}
	return append(out, gone(l, ps)...), nil
}

// gone gives the installed files of the side tools that are not in keep.
func gone(l lock, keep []string) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(l.Files)), func(p string) bool { return !strings.HasPrefix(p, toolsDir) || slices.Contains(keep, p) })
}

// dropTools removes the installed files of the side tools but those of keep.
func dropTools(x sio.IO, l *lock, keep []string) error {
	for _, p := range gone(*l, keep) {
		if err := x.Files.Remove(x.Install+"/"+p, files.Installer); err != nil {
			return err
		}
		delete(l.Files, p)
	}
	return nil
}

// drop removes the files of a component from the installation and the lock.
func drop(x sio.IO, l *lock, name string) error {
	for _, p := range owned(x, name) {
		if err := x.Files.Remove(x.Install+"/"+p, files.Installer); err != nil {
			return err
		}
		delete(l.Files, p)
	}
	for _, p := range slices.Sorted(maps.Keys(l.Files)) { // what the component brought itself, which no release of SE holds
		if !strings.HasPrefix(p, componentsDir+name+"/") {
			continue
		}
		if err := x.Files.Remove(x.Install+"/"+p, files.Installer); err != nil && !errors.Is(err, sio.ErrNotFound) {
			return err
		}
		delete(l.Files, p)
	}
	if name == "se" {
		return dropTools(x, l, nil)
	}
	return nil
}

// setup is one run of `RUNME setup`: the modules, the terminal and the stream for progress lines.
type setup struct {
	x        sio.IO
	t        cli.Term
	progress io.Writer
	l        lock
	tags     Tags
	source   string // the package manager: apt or winget
	name     string // the Git identity given on the command line (--git-name, --git-email)
	email    string
	newPort  bool // --new-port: the local door takes another port (AB1.5)
}

// Ready installs SE with no session at the end, for a command that starts one itself (RUNME showcase). A machine that has
// SE keeps it as it is, and nothing is said.
func Ready(x sio.IO, t cli.Term, progress io.Writer, tags Tags) cli.Answer {
	if l, err := readLock(x); err == nil && l.SE != "" {
		return cli.Result("")
	}
	return Setup(x, []string{"upgrade"}, t, progress, tags)
}

// help is the answer of `RUNME setup -h`: each setup command with what it does.
const help = `usage: RUNME setup <command>
install or remove SE and its components
commands:
  install [<component>]                        install SE, or one component; it asks before an upgrade
  upgrade [<component>]                        bring SE and its components to the newest release here
  list                                         show SE and each installed component with its version
  repair                                       put back the files of SE that are missing or changed
  remove [--yes]                               remove SE with its settings, logs and notes; it asks first
  remove <component>                           remove one component; it asks nothing
  install --editable <folder>                  let this project alone use a component from its folder on this machine
inputs of install and upgrade:
  --git-name <name> --git-email <email>  the identity Git gets, when it has none
  --new-port                             let the local door of SE take another port`

// Setup is `RUNME setup <install|upgrade|list|repair|remove>` (C21), or its help.
func Setup(x sio.IO, args []string, t cli.Term, progress io.Writer, tags Tags) cli.Answer {
	if len(args) == 0 || slices.Contains(args, "-h") || slices.Contains(args, "--help") { // before the lock: help works on a broken one
		return cli.Result(help)
	}
	l, err := readLock(x)
	if err != nil {
		return cli.Fail(errid.InstallRecord, "cannot read "+x.Install+"/"+lockName+" ("+err.Error()+")", repair)
	}
	osName, _, _ := x.OS.Name()
	s := &setup{x: x, t: t, progress: progress, l: l, tags: tags, source: map[string]string{"windows": "winget"}[osName]}
	if s.source == "" {
		s.source = "apt"
	}
	if i := slices.Index(args, "--editable"); i >= 0 {
		if args[0] != "install" || len(args) != 3 || i != 1 {
			return cli.Refuse(errid.CliUsage, "--editable goes with install and one folder", "RUNME setup install --editable <folder>")
		}
		return s.editable(args[2])
	}
	verb, rest := "", []string(nil)
	if len(args) > 0 {
		verb, rest = args[0], args[1:]
	}
	switch verb {
	case "install", "upgrade":
		version, only, err := s.installArgs(rest)
		if err != nil {
			return cli.Refuse(errid.CliUsage, err.Error(), "RUNME setup install [--git-name <name> --git-email <email>] [--new-port] [<component>]")
		}
		return s.install(version, only, verb == "install")
	case "list":
		return s.list()
	case "repair":
		return s.repair()
	case "remove":
		yes := func(w string) bool { return w == "--yes" || w == "--all" }
		names := slices.DeleteFunc(slices.Clone(rest), yes)
		switch len(names) {
		case 0:
			return s.removeAll(len(rest) > 0)
		case 1:
			return s.remove(names[0])
		}
		return cli.Refuse(errid.CliUsage, "RUNME setup remove takes one component at most", "RUNME setup remove")
	}
	return cli.Refuse(errid.CliUsage, "unknown setup command: "+strings.Join(args, " "), "RUNME setup install, upgrade, list, repair or remove")
}

func (s *setup) installArgs(args []string) (version, only string, err error) {
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--version" && i+1 < len(args):
			version, i = args[i+1], i+1
		case args[i] == "--git-name" && i+1 < len(args):
			s.name, i = args[i+1], i+1
		case args[i] == "--git-email" && i+1 < len(args):
			s.email, i = args[i+1], i+1
		case args[i] == "--new-port":
			s.newPort = true
		case !strings.HasPrefix(args[i], "-") && only == "":
			only = args[i]
		default:
			return "", "", fmt.Errorf("unknown argument: %s", args[i])
		}
	}
	return version, only, nil
}

// slow runs a package operation and prints a progress line each minute until it ends (Q15, C43 use 8).
func (s *setup) slow(what string, op func() error) error {
	return cli.Slow(s.x.Clock, s.progress, s.x.Clock.Now(), what, op)
}

// installPackage installs a package at a version and records it.
func (s *setup) installPackage(name, version string) cli.Answer {
	err := s.slow("install "+name, func() error { return s.x.OS.Install(name + "=" + version) })
	if r := (*sio.Refused)(nil); errors.As(err, &r) {
		cause, remedy, _ := strings.Cut(r.Msg, "; remedy: ")
		return cli.Refuse(errid.InstallPackageRefused, cause, remedy)
	}
	if err != nil {
		return cli.Fail(errid.InstallPackageFailed, "could not install "+name+": "+err.Error(), again)
	}
	s.l.Components[name] = component{Version: version, Source: s.source, Before: s.l.Components[name].Before}
	if err := s.save(); err != nil {
		return cli.Fail(errid.InstallWrite, err.Error(), again)
	}
	return cli.Result("installed " + name + " " + version + " (" + s.source + ")")
}

func (s *setup) save() error {
	if err := writeLock(s.x, s.l); err != nil {
		return fmt.Errorf("cannot write the lockfile (%v)", err)
	}
	return nil
}

// install installs SE and the missing packages, offers the upgrades, registers SE in the harnesses and starts a
// session of the first one (start); with only, it installs that one component (Q17).
func (s *setup) install(version, only string, start bool) cli.Answer {
	if only != "" {
		return s.installOne(only)
	}
	found := Found(s.x.Programs) // none: SE is installed all the same, in no agent (CR-13 #831)
	offered, err := s.x.Releases.SE()
	if err != nil || len(offered) == 0 {
		return cli.Fail(errid.InstallSource, fmt.Sprintf("cannot read SE's releases (%v)", err), again)
	}
	target := offered[len(offered)-1]
	if version != "" {
		if !slices.Contains(offered, version) {
			return cli.Refuse(errid.InstallReleaseUnknown, "this folder holds SE "+strings.Join(offered, ", ")+", not "+version,
				"take that version in the clone of SE: git switch --detach v"+version+", then RUNME setup install in a terminal; git switch - goes back")
		}
		target = version
	}
	var lines, ups []string
	moveSE := s.l.SE == "" || version != "" && version != s.l.SE
	if version != "" && s.l.SE != "" && releases.Compare(version, s.l.SE) < 0 {
		moveSE = s.t.Confirm(version + " is older than " + s.l.SE + ": a fallback from a broken newer release. Go on?")
	}
	if newest := offered[len(offered)-1]; version == "" && s.l.SE != "" && releases.Compare(newest, s.l.SE) < 0 { // this folder stands on an older SE
		if !s.t.Confirm("This folder has SE " + newest + ", older than the installed " + s.l.SE + ": a fallback from a broken newer release. Go on?") {
			return cli.Result("SE "+s.l.SE+" stays; nothing changed").Warn("this folder has the older SE "+newest, "RUNME.cmd update takes the newest one; to go back to "+newest+", run RUNME setup install in a terminal and answer yes")
		}
		target, moveSE = newest, true
	} else if version == "" && s.l.SE != "" && !start { // RUNME setup upgrade: the person asked for it
		moveSE = moveSE || target != s.l.SE
	} else if version == "" && s.l.SE != "" {
		target = s.l.SE
		if releases.Compare(offered[len(offered)-1], s.l.SE) > 0 {
			ups = append(ups, "se "+s.l.SE+" -> "+offered[len(offered)-1])
		}
	}
	machine, err := s.x.OS.Packages()
	if err != nil {
		return cli.Fail(errid.InstallPackages, "cannot list the packages of this machine ("+err.Error()+")", again)
	}
	var missing, older []string
	for _, p := range packages() {
		want, err := s.x.Releases.Package(p)
		if err != nil {
			return cli.Fail(errid.InstallSource, "cannot find "+p+" in the release source ("+err.Error()+")", again)
		}
		have, ok := machine[p]
		switch {
		case !ok:
			missing = append(missing, p)
		case releases.Compare(have, want) < 0:
			older = append(older, p)
			ups = append(ups, p+" "+have+" -> "+want)
			fallthrough
		default:
			if _, mine := s.l.Components[p]; !mine {
				s.l.Components[p] = component{Version: have, Source: s.source, Before: true}
			}
		}
	}
	if len(ups) > 0 {
		word := map[bool]string{true: "upgrade", false: "upgrades"}[len(ups) == 1]
		if s.t.Confirm(fmt.Sprintf("%d %s: %s. Go on?", len(ups), word, strings.Join(ups, ", "))) {
			missing = append(missing, older...)
			if version == "" && s.l.SE != "" {
				target, moveSE = offered[len(offered)-1], true
			}
		}
	}
	for _, p := range missing {
		want, _ := s.x.Releases.Package(p)
		a := s.installPackage(p, want)
		if a.Kind != cli.Done {
			return a
		}
		lines = append(lines, a.Result)
		if err := put(s.x, &s.l, p); err != nil {
			return cli.Fail(errid.InstallWrite, "cannot write the files of "+p+" ("+err.Error()+")", again)
		}
	}
	if !moveSE && target == s.l.SE {
		changed, err := rebuilt(s.x, s.l)
		if err != nil {
			return cli.Fail(errid.InstallSource, "cannot read SE's programs ("+err.Error()+")", again)
		}
		if len(changed) > 0 { // another build of the installed release, such as another branch (MS1.4 R1)
			moveSE = true
			lines = append(lines, "se "+target+": another build; replaced "+strings.Join(changed, ", "))
		}
	}
	if moveSE {
		if err := put(s.x, &s.l, "se"); err != nil {
			return cli.Fail(errid.InstallWrite, "cannot write the installation ("+err.Error()+")", again)
		}
		s.l.SE, s.l.TestedOn = target, TestedOn()
	}
	own, err := s.build() // the editable components of the project
	if err != nil {
		return unkept(err)
	}
	lines = append(lines, own.lines...)
	saved, warn := s.identity()
	if saved != "" {
		lines = append(lines, saved)
	}
	if isolated(s.x) { // a test or development SE takes no harness of the person (H4)
		found = nil
	} else if slices.Contains(found, "claude") {
		if err := ensureDoor(s.x, s.newPort); err != nil {
			return cli.Fail(errid.InstallDoor, "cannot write the local door's hook.json ("+err.Error()+")", "RUNME setup install --new-port")
		}
	}
	for _, h := range found {
		if err := register(s.x, h, s.l); err != nil {
			return cli.Fail(errid.InstallRegister, "cannot register SE in "+h+" ("+err.Error()+")", repair)
		}
	}
	s.l.Harnesses = found
	s.l.From = cmp.Or(s.x.Env["here"], s.l.From) // RUNME.cmd says its folder
	s.l.Commit, s.l.Date = "", ""
	if s.x.At != nil && s.l.From != "" {
		if c, err := s.x.At(s.l.From).VCS.Head("HEAD"); err == nil { // else that folder is no clone
			s.l.Commit, s.l.Date = c.ID, c.Date.UTC().Format(time.DateOnly)
		}
	}
	err = s.x.Files.Remove(s.x.Install+"/"+UpdatesFile, files.Installer) // of the SE before this one
	if err := errors.Join(err, s.save()); err != nil {
		return cli.Fail(errid.InstallWrite, err.Error(), again)
	}
	// Last, for SE is whole without it: a machine with no network gets its SE, and a warning.
	var obsErr error
	if !isolated(s.x) {
		var line string
		if line, obsErr = s.obsBeside(start); obsErr == nil {
			obsErr = s.save()
		}
		if line != "" {
			lines = append(lines, line)
		}
	}
	withWarn := func(a cli.Answer) cli.Answer {
		if warn != nil {
			a = a.Warn(warn.Cause, warn.Remedy)
		}
		if obsErr != nil {
			a = a.Warn(noObs(obsErr))
		}
		return own.on(s.tell(a))
	}
	if len(found) == 0 {
		return withWarn(cli.Result(strings.Join(append(lines, "SE "+s.l.SE+" installed; no harness found: SE is not "+
			"registered in an agent (install Claude Code or Copilot, then run RUNME setup install again)"), "\n")))
	}
	lines = append(lines, "SE "+s.l.SE+" installed for "+strings.Join(found, ", "))
	if l := offPath(s.x); l != "" {
		lines = append(lines, l)
	}
	report := strings.Join(lines, "\n")
	if !start {
		return withWarn(cli.Result(report))
	}
	if !s.x.Programs.Terminal(s.t.In) { // headless: no session can take the terminal; the install is done
		return withWarn(cli.Result(report + "\nno terminal: no session started; start one with: " + found[0] + " --agent " + Agent(found[0])))
	}
	// The report comes first; then the session gets the terminal, and its exit code is the command's (C38 use 6).
	fmt.Fprintln(s.t.Out, report)
	exit, err := s.x.Programs.Interactive(found[0], []string{"--agent", Agent(found[0])}, s.t.In, s.t.Out, s.progress)
	if err != nil {
		return withWarn(cli.Result("").Warn("cannot start "+found[0]+" ("+err.Error()+")", found[0]+" --agent "+Agent(found[0])))
	}
	return withWarn(cli.Answer{Exit: exit})
}

// identity asks for the person's name and email once when Git has no identity, and saves them in Git's global
// settings (CR-13 #846, the person's decision of 10 Dec): SE commits from its first step on (se new). It gives the
// line of the report, or the warning when Git keeps no identity.
func (s *setup) identity() (string, *cli.Note) {
	if s.x.Identity == nil {
		return "", nil
	}
	name, email, err := s.x.Identity.Identity()
	switch {
	case err != nil:
		return "", &cli.Note{Cause: "cannot read Git's identity (" + err.Error() + ")", Remedy: cli.IdentityRemedy}
	case name != "" && email != "":
		return "", nil
	}
	// Given on the command line, else in Git's own variables: no question (headless, a benchmark).
	name, email = cmp.Or(s.name, s.x.Env["GIT_AUTHOR_NAME"]), cmp.Or(s.email, s.x.Env["GIT_AUTHOR_EMAIL"])
	if (name == "" || email == "") && s.x.Programs.Terminal(s.t.In) {
		fmt.Fprint(s.t.Out, "Git has no identity yet: SE commits with it.")
		name = s.t.Ask(" Your name:")
		email = s.t.Ask("Your email:")
		fmt.Fprintln(s.t.Out)
	}
	if name == "" || email == "" {
		return "", &cli.Note{Cause: "Git has no identity: SE cannot commit", Remedy: cli.IdentityRemedy +
			"; or RUNME setup install --git-name <name> --git-email <email>"}
	}
	if err := s.x.Identity.SetIdentity(name, email); err != nil {
		return "", &cli.Note{Cause: "cannot save Git's identity (" + err.Error() + ")", Remedy: cli.IdentityRemedy}
	}
	return "Git identity saved: " + name + " <" + email + "> (git config --global)", nil
}

// installOne installs one component and its files; the files of the others do not change (Q17). A package on the
// machine at the version SE requires is taken as it is, with no line, as the install line does.
func (s *setup) installOne(name string) cli.Answer {
	if a, ok := s.released(name); ok {
		return a
	}
	if name == obs {
		return s.installObs()
	}
	if !slices.Contains(packages(), name) {

		return cli.Refuse(errid.InstallComponentUnknown, "unknown component: "+name, "one of: "+strings.Join(components(), ", ")+"; RUNME setup list says what else there is")
	}
	if _, ok := s.l.Components[name]; ok {
		return cli.Result("")
	}
	want, err := s.x.Releases.Package(name)
	if err != nil {
		return cli.Fail(errid.InstallSource, "cannot find "+name+" in the release source ("+err.Error()+")", again)
	}
	machine, err := s.x.OS.Packages()
	if err != nil {
		return cli.Fail(errid.InstallPackages, "cannot list the packages of this machine ("+err.Error()+")", again)
	}
	if have, ok := machine[name]; ok { // on the machine: taken as it is, as the install line does
		s.l.Components[name] = component{Version: have, Source: s.source, Before: true}
		if releases.Compare(have, want) >= 0 {
			return s.done(name)
		}
	}
	a := s.installPackage(name, want)
	if a.Kind == cli.Done {
		d := s.done(name)
		if d.Kind != cli.Done {
			return d
		}
		a.Warnings = append(a.Warnings, d.Warnings...)
	}
	return a
}

// done writes the files of the component name and the lockfile.
func (s *setup) done(name string) cli.Answer {
	if err := put(s.x, &s.l, name); err != nil {
		return cli.Fail(errid.InstallWrite, "cannot write the files of "+name+" ("+err.Error()+")", again)
	}
	if err := s.refresh(); err != nil {
		return cli.Fail(errid.InstallRegister, "cannot bring the skills of "+name+" to the agent ("+err.Error()+")", repair)
	}
	if err := s.save(); err != nil {
		return cli.Fail(errid.InstallWrite, err.Error(), again)
	}
	return s.tell(cli.Result(""))
}

// list is `RUNME setup list`: each installed component with its version and source, and what RUNME update would take.
func (s *setup) list() cli.Answer {
	own, notes := s.editables()
	if s.l.SE == "" && len(s.l.Components) == 0 && len(own) == 0 {
		return cli.Result("no SE component installed")
	}
	var lines []string
	if s.l.SE != "" {
		b, _ := s.x.Files.Read(s.x.Install + "/" + lockName)
		in := cmp.Or(strings.Join(s.l.Harnesses, ", "), "no harness") // CR-13 #831: SE installed in no agent
		lines = append(lines, fmt.Sprintf("se %s (%s %s..; %s); tested on: %s", s.l.SE, lockName, sum(b)[:4],
			in, strings.Join(s.l.TestedOn, ", ")))
	}
	brought, _ := s.skillsNow() // a plugin that cannot be made has no skills to name
	for _, p := range slices.Sorted(maps.Keys(s.l.Components)) {
		c := s.l.Components[p]
		line := p + " " + c.Version + " (" + c.Source + ")"
		if names := brought.of[p]; len(names) > 0 {
			line += "; skills: " + strings.Join(names, ", ")
		}
		lines = append(lines, line)
	}
	lines = append(append(lines, own...), toolFiles(s.x)...)
	if s.l.SE != "" {
		lines = append(lines, s.addable()...)
	}
	return builds{notes: notes}.on(cli.Result(strings.Join(append(lines, Updates(s.x)...), "\n")))
}

// addable says which components there are beside the installed ones, and how each is added.
func (s *setup) addable() []string {
	var out []string
	for _, p := range components() {
		if _, ok := s.l.Components[p]; !ok {
			out = append(out, "to add: "+p+" (RUNME setup install "+p+")")
		}
	}
	return append(out, "to add to a project: a tool file (se help tool file), or a folder of your own (se help add component)")
}

// repair writes again each installed file that differs from the lockfile, and the harness registration (C21).
func (s *setup) repair() cli.Answer {
	if s.l.SE == "" {
		return cli.Refuse(errid.InstallNone, "SE is not installed", "RUNME setup install")
	}
	var fixed []string
	var left []cli.Note
	for _, p := range differs(s.x, s.l) {
		if foreign(s.x, p) { // SE has no copy of it, and the rest is repaired all the same
			comp, _, _ := strings.Cut(strings.TrimPrefix(p, componentsDir), "/")
			left = append(left, cli.Note{Cause: p + " differs from the lockfile, and SE's release does not hold it", Remedy: "remove the component " + comp + " and install it again"})
			continue
		}
		fixed = append(fixed, p)
		b, err := write(s.x, p)
		if err != nil {
			return cli.Fail(errid.InstallWrite, "cannot write "+p+" ("+err.Error()+")", repair)
		}
		s.l.Files[p] = sum(b)
	}
	if _, ok := s.l.Components[obs]; ok && !hasObs(s.x) {
		if _, err := s.putObs(); err != nil {
			cause, remedy := noObs(err)
			left = append(left, cli.Note{Cause: cause, Remedy: remedy})
		} else {
			fixed = append(fixed, obs)
		}
	}
	for _, h := range s.l.Harnesses {
		if !registered(s.x, h, s.l) {
			if h == "claude" {
				if err := ensureDoor(s.x, false); err != nil {
					return cli.Fail(errid.InstallDoor, "cannot write the local door's hook.json ("+err.Error()+")", repair)
				}
			}
			if err := register(s.x, h, s.l); err != nil {
				return cli.Fail(errid.InstallRegister, "cannot register SE in "+h+" ("+err.Error()+")", repair)
			}
			fixed = append(fixed, "the registration in "+h)
		}
	}
	if err := s.save(); err != nil {
		return cli.Fail(errid.InstallWrite, err.Error(), repair)
	}
	own, err := s.build() // an editable component whose build is gone
	if err != nil {
		return unkept(err)
	}
	fixed = append(fixed, own.lines...)
	a := cli.Result("repaired: " + strings.Join(fixed, ", "))
	if len(fixed) == 0 {
		a = cli.Result("nothing to repair")
	}
	for _, n := range left {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return own.on(s.tell(a))
}

// neededBy gives the other programs of the machine that the removal of the package name would take along, as far as the
// package manager says: they came after SE and need it now.
func (s *setup) neededBy(name string) []string {
	if s.l.Components[name].Before {
		return nil
	}
	users, _ := s.x.OS.Users(name) // no answer: the package manager itself decides
	return users
}

// removePackage removes a package SE installed; one that was there before, or that another program needs, stays.
func (s *setup) removePackage(name string) error {
	if !s.l.Components[name].Before && len(s.neededBy(name)) == 0 {
		if err := s.slow("remove "+name, func() error { return s.x.OS.Remove(name) }); err != nil {
			return err
		}
	}
	if err := drop(s.x, &s.l, name); err != nil {
		return err
	}
	delete(s.l.Components, name)
	return s.save()
}

// offPath says how a person gets se in a terminal whose PATH does not have it; "" where it has. The agents find SE without it, and
// SE changes no file of the person's shell.
func offPath(x sio.IO) string {
	bin, at := strings.ReplaceAll(x.Install, `\`, "/")+"/bin", strings.ReplaceAll(x.Env["PATH"], `\`, "/")
	if at == "" || strings.Contains(strings.ToLower(at+";"), strings.ToLower(bin)) {
		return ""
	}
	add := `export PATH="` + bin + `:$PATH"`
	if sio.Drive(x.Install) {
		add = `$env:Path = "` + bin + `;$env:Path"`
	}
	return "your agent finds SE; to type se in a terminal yourself, run there: " + add
}

// remove is `RUNME setup remove <component>`: it names what used the component (C21).
func (s *setup) remove(name string) cli.Answer {
	if a, ok := s.removeEditable(name); ok {
		return a
	}
	if name == obs {
		return s.removeObs()
	}
	if !slices.Contains(packages(), name) {
		return cli.Refuse(errid.InstallComponentUnknown, "unknown component: "+name, "one of: "+strings.Join(components(), ", ")+"; RUNME setup list names what is here")
	}
	if _, ok := s.l.Components[name]; !ok {
		return cli.Refuse(errid.InstallComponentNone, name+" is not installed", "RUNME setup list")
	}
	users := s.neededBy(name)
	if err := s.removePackage(name); err != nil {
		return cli.Fail(errid.InstallRemove, "could not remove "+name+": "+err.Error(), s.byHand(name))
	}
	if err := s.refresh(); err != nil {
		return cli.Fail(errid.InstallRegister, name+" is removed, and its skills are still in the agent ("+err.Error()+")", repair)
	}
	if len(users) > 0 {
		return cli.Result(name + " stays on this machine, for " + strings.Join(users, ", ") + " needs it; SE has it off its list")
	}
	return cli.Result("removed " + name + "; used by: " + usedBy()[name])
}

// byHand is the command that removes a package by hand.
func (s *setup) byHand(name string) string {
	if s.source == "winget" {
		return "winget uninstall --id " + sio.WingetID(name)
	}
	return "apt remove " + name
}

// removeAll is `RUNME setup remove` (F17): every component, the registration in each harness, the installed files, and SE's
// settings, logs and notes. The projects keep every file. A package that was on the machine before stays, and one that cannot be removed is named.
func (s *setup) removeAll(yes bool) cli.Answer {
	var kept, left []string
	var a cli.Answer
	none := s.l.SE == "" && len(s.l.Components) == 0
	if !yes && !none {
		what := s.goes()
		if !s.x.Programs.Terminal(s.t.In) {
			return cli.Refuse(errid.CliTerminal, "nothing is removed: "+what+", and nobody is at a terminal to say yes", "RUNME setup remove --yes")
		}
		if !s.t.Confirm("This " + what + ". Your projects keep every file. Remove SE?") {
			return cli.Result("nothing is removed")
		}
	}
	for _, p := range packages() {
		c, ok := s.l.Components[p]
		if !ok {
			continue
		}
		if users := s.neededBy(p); c.Before {
			kept = append(kept, p+" (installed before SE)")
		} else if len(users) > 0 {
			kept = append(kept, p+" ("+strings.Join(users, ", ")+" needs it)")
		}
		if err := s.removePackage(p); err != nil {
			left = append(left, p)
			a = a.Warn("could not remove "+p+": "+err.Error(), s.byHand(p))
		}
	}
	if err := s.dropObs(); err != nil {
		a = a.Warn("could not remove obs: "+err.Error(), "close the sessions of SE, then RUNME setup remove")
	}
	for _, h := range s.l.Harnesses {
		if err := unregister(s.x, h); err != nil {
			return cli.Fail(errid.InstallRemove, "cannot remove SE from "+h+" ("+err.Error()+")", "RUNME setup remove")
		}
	}
	// The program goes first: the hub that runs it ends then, and writes nothing more into SE's folders.
	if err := drop(s.x, &s.l, "se"); err != nil {
		return cli.Fail(errid.InstallRemove, "cannot remove the installation ("+err.Error()+")", "RUNME setup remove")
	}
	ended(s.x)
	folders := slices.Clone(s.x.Own)
	if len(left) == 0 {
		folders = append(folders, s.x.Install)
	} else { // the list still names what could not be removed
		s.l.SE, s.l.Harnesses, s.l.TestedOn = "", nil, nil
		if err := s.save(); err != nil {
			return cli.Fail(errid.InstallWrite, err.Error(), "RUNME setup remove")
		}
	}
	for _, dir := range folders {
		if err := s.x.Files.RemoveAll(dir, files.Installer); err != nil {
			a = a.Warn("could not remove "+dir+": "+err.Error(), "close the sessions of SE, then RUNME setup remove")
		}
	}
	var own []string // what the project of this folder keeps for itself
	for _, p := range []string{recordPath, sio.LocalFile} {
		if _, err := s.x.Files.Read(p); s.x.Dir != "" && !errors.Is(err, sio.ErrNotFound) {
			own = append(own, p)
		}
	}
	if none && len(own) == 0 && len(a.Warnings) == 0 {
		a.Result = "SE is not installed; nothing of it is left"
		return a
	}
	what := "removed every SE component"
	if len(left) > 0 {
		what += " but " + strings.Join(left, ", ")
	}
	lines := []string{what + ", with SE's settings, logs and notes; your project files are unchanged"}
	if none {
		lines[0] = "SE is not installed"
	}
	if len(kept) > 0 {
		lines = append(lines, "kept: "+strings.Join(kept, ", "))
	}
	if len(own) > 0 {
		lines = append(lines, "kept: "+strings.Join(own, " and ")+" of this project; delete by hand what you do not want")
	}
	a.Result = strings.Join(lines, "\n")
	return a
}

// goes says in one line what the removal deletes: the open notes of every project, by the numbers that the hub keeps in
// SE's state folder, and the folders.
func (s *setup) goes() string {
	notes := 0
	for _, dir := range s.x.Own {
		names, _ := s.x.Files.List(dir)
		for _, n := range names {
			if b, err := s.x.Files.Read(dir + "/" + n + "/" + statedir.OpenNotes); err == nil {
				k, _ := strconv.Atoi(strings.TrimSpace(string(b)))
				notes += k
			}
		}
	}
	word := map[bool]string{true: "note", false: "notes"}[notes == 1]
	folders := append([]string{s.x.Install, strings.TrimSuffix(pluginDir(s.x), "/")}, s.x.Own...)
	return fmt.Sprintf("deletes %d open %s and all in %s", notes, word, strings.Join(folders, ", "))
}

// hubWait is how long the removal waits for the hub to end: it looks at its program once a second.
const hubWait = 15 * time.Second

// ended waits until no hub holds the lock in its runtime folder.
func ended(x sio.IO) {
	door, ok := gate.As[interface {
		TryLock(path string) (unlock func(), held bool, err error)
	}](x.OS, gate.Call{Thing: "installation", Name: "TryLock"})
	if !ok {
		return
	}
	for _, dir := range x.Own {
		lock, err := x.OS.Join(dir, "hub.lock")
		if err != nil {
			continue
		}
		if _, err := x.Files.Read(lock); err != nil {
			continue
		}
		for end := x.Clock.Now().Add(hubWait); x.Clock.Now().Before(end); x.Clock.Sleep(100 * time.Millisecond) {
			unlock, held, err := door.TryLock(lock)
			if unlock != nil {
				unlock()
			}
			if !held || err != nil {
				break
			}
		}
	}
}

// Verify gives what of the installation is not in force (C01 installed.verify, C25 use 3): the installed files
// that differ from the lockfile, and each harness where the shell door is not registered. None with no
// installation.
func Verify(x sio.IO) []string {
	l, err := readLock(x)
	if err != nil {
		return []string{"cannot read the lockfile (" + err.Error() + ")"}
	}
	if l.SE == "" {
		return nil
	}
	var out []string
	if d := differs(x, l); len(d) > 0 {
		out = append(out, "installed SE differs from its lockfile ("+strings.Join(d, ", ")+")")
	}
	for _, h := range l.Harnesses {
		if !registered(x, h, l) {
			out = append(out, "SE is not registered in "+h)
		}
	}
	return out
}

// differs gives the installed files that are missing or differ from the lockfile, sorted.
func differs(x sio.IO, l lock) []string {
	var out []string
	for _, p := range slices.Sorted(maps.Keys(l.Files)) {
		if b, err := x.Files.Read(x.Install + "/" + p); err != nil || sum(b) != l.Files[p] {
			out = append(out, p)
		}
	}
	return out
}
