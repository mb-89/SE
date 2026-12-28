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

// harnessHow says how the person gets Claude Code (code.claude.com/docs/en/setup). SE does not install it: it needs their account.
func harnessHow(source string) string {
	if source == "winget" {
		return "winget install Anthropic.ClaudeCode, and open a new terminal"
	}
	return "https://code.claude.com/docs/en/setup"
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
		tools, _ := sideTools(x) // a clone that cannot be read brings none, and those that are there stay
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

// binaries are the programs in the installation: se (CR-13 #812) and the hook client se-hook (AB1.2), side by side.
// The release source gives them. It maps each path to the program's name; the file name is the system's (CI1.2).
func binaries(x sio.IO) map[string]string {
	out := map[string]string{}
	for _, n := range programNames() {
		out[Program(x, n)] = n
	}
	return out
}

// programNames are the names of the installed programs.
func programNames() []string { return []string{"se", "se-hook"} }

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
	// a file that a side tool has no more would be built with it; an install that knows no clone, or cannot read it, keeps all
	if _, err := sideTools(x); name == "se" && err == nil && x.Env["here"] != "" {
		if err := dropTools(x, l, ps); err != nil {
			return err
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
	source   string // the package manager: apt or winget
	deps     []dep  // what SE needs on this system
	name     string // the Git identity given on the command line (--git-name, --git-email)
	email    string
	newPort  bool // --new-port: the local door takes another port (AB1.5)
}

// Ready installs SE with no session at the end, for a command that starts one itself (RUNME showcase). A machine that has
// SE keeps it as it is, and nothing is said.
func Ready(x sio.IO, t cli.Term, progress io.Writer) cli.Answer {
	if l, err := readLock(x); err == nil && l.SE != "" {
		return cli.Result("")
	}
	return Setup(x, []string{"upgrade"}, t, progress)
}

// help is the answer of `RUNME setup -h`: each setup command with what it does.
const help = `usage: RUNME setup <command>
install or remove SE and its components
commands:
  install [--version <release>] [<component>]  install SE, or one component; it asks before an upgrade
  upgrade [--version <release>] [<component>]  bring SE and its components to a release, the latest by default
  list                                         show SE and each installed component with its version
  repair                                       put back the files of SE that are missing or changed
  remove [--yes] [<component>]                 remove SE with its settings, logs and notes, or one component; it asks first
inputs of install and upgrade:
  --git-name <name> --git-email <email>  the identity Git gets, when it has none
  --new-port                             let the local door of SE take another port`

// Setup is `RUNME setup <install|upgrade|list|repair|remove>` (C21), or its help.
func Setup(x sio.IO, args []string, t cli.Term, progress io.Writer) cli.Answer {
	if len(args) == 0 || slices.Contains(args, "-h") || slices.Contains(args, "--help") { // before the lock: help works on a broken one
		return cli.Result(help)
	}
	l, err := readLock(x)
	if err != nil {
		return cli.Fail(errid.InstallRecord, "cannot read "+x.Install+"/"+lockName+" ("+err.Error()+")", repair)
	}
	s := &setup{x: x, t: t, progress: progress, l: l, source: manager(x), deps: deps(x)}
	verb, rest := "", []string(nil)
	if len(args) > 0 {
		verb, rest = args[0], args[1:]
	}
	switch verb {
	case "install", "upgrade":
		version, only, err := s.installArgs(rest)
		if err != nil {
			return cli.Refuse(errid.CliUsage, err.Error(), "RUNME setup install [--version <release>] [--git-name <name> --git-email <email>] [--new-port] [<component>]")
		}
		return s.install(version, only, verb == "install")
	case "list":
		return s.list()
	case "repair":
		return s.repair()
	case "remove":
		if len(rest) > 1 {
			return cli.Refuse(errid.CliUsage, "RUNME setup remove takes one component at most", "RUNME setup remove")
		}
		if len(rest) == 0 || rest[0] == "--yes" || rest[0] == "--all" {
			return s.removeAll(len(rest) > 0)
		}
		return s.remove(rest[0])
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

// component gives the dependency of the name.
func (s *setup) component(name string) (dep, bool) {
	i := slices.IndexFunc(s.deps, func(d dep) bool { return d.name == name })
	if i < 0 {
		return dep{}, false
	}
	return s.deps[i], true
}

// installPackage installs the newest version of a dependency, looks at what came, and records it. It names no version: winget
// and apt take only a whole one.
func (s *setup) installPackage(d dep) cli.Answer {
	name := d.name
	fmt.Fprintf(s.progress, "installing %s: %s\n", d.title, d.line(s.source))
	err := s.slow("install "+name, func() error { return s.x.OS.Install(d.id(s.source)) })
	if r := (*sio.Refused)(nil); errors.As(err, &r) {
		cause, remedy, _ := strings.Cut(r.Msg, "; remedy: ")
		return cli.Refuse(errid.InstallPackageRefused, cause, remedy)
	}
	if err != nil {
		return cli.Fail(errid.InstallPackageFailed, "could not install "+name+": "+err.Error(), again)
	}
	version, err := present(s.x, d)
	switch {
	case err != nil:
		return cli.Fail(errid.InstallPackages, "cannot list the packages of this machine ("+err.Error()+")", again)
	case version == "":
		return cli.Fail(errid.InstallPackageFailed, s.source+" installed "+name+", and it does not answer", "open a new terminal, then RUNME setup install")
	case releases.Compare(version, d.min) < 0:
		return cli.Fail(errid.InstallPackageFailed, name+" "+version+" is older than "+d.min+", the lowest version that does", d.upgrade(s.source)+", then RUNME setup install")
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
			return cli.Refuse(errid.InstallReleaseUnknown, version+" is not a release of SE", "one of: "+strings.Join(offered, ", "))
		}
		target = version
	}
	var lines, ups []string
	moveSE := s.l.SE == "" || version != "" && version != s.l.SE
	if version != "" && s.l.SE != "" && releases.Compare(version, s.l.SE) < 0 {
		moveSE = s.t.Confirm(version + " is older than " + s.l.SE + ": a fallback from a broken newer release. Go on?")
	}
	if version == "" && s.l.SE != "" && !start { // RUNME setup upgrade: the person asked for it
		moveSE = moveSE || target != s.l.SE
	} else if version == "" && s.l.SE != "" {
		target = s.l.SE
		if releases.Compare(offered[len(offered)-1], s.l.SE) > 0 {
			ups = append(ups, "se "+s.l.SE+" -> "+offered[len(offered)-1])
		}
	}
	var missing, older []dep
	for _, d := range s.deps {
		p := d.name
		want, err := wanted(s.x, d)
		if err != nil {
			return cli.Fail(errid.InstallSource, "cannot find "+p+" in the release source ("+err.Error()+")", again)
		}
		have, err := present(s.x, d)
		if err != nil {
			return cli.Fail(errid.InstallPackages, "cannot list the packages of this machine ("+err.Error()+")", again)
		}
		switch {
		case have == "":
			missing = append(missing, d)
		case releases.Compare(have, want) < 0:
			older = append(older, d)
			ups = append(ups, p+" "+have+" -> "+want)
			fallthrough
		default:
			c, mine := s.l.Components[p]
			if !mine {
				c = component{Source: s.source, Before: true}
			}
			c.Version = have // the person can have updated it alone
			s.l.Components[p] = c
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
	var without []cli.Note
	for _, d := range missing {
		p := d.name
		a := s.installPackage(d)
		if a.Kind != cli.Done && d.page != "" {
			without = append(without, cli.Note{Cause: "SE goes on without " + d.title + ": " + a.Note.Cause,
				Remedy: "install version " + d.min + " or later (" + d.page + "), then RUNME setup install in a new terminal"})
			continue
		}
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
		if err := register(s.x, h, s.l.SE); err != nil {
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
	withWarn := func(a cli.Answer) cli.Answer {
		if warn != nil {
			a = a.Warn(warn.Cause, warn.Remedy)
		}
		for _, n := range without {
			a = a.Warn(n.Cause, n.Remedy)
		}
		return a
	}
	if len(found) == 0 {
		return withWarn(cli.Result(strings.Join(append(lines, "SE "+s.l.SE+" installed; no harness found: SE is not "+
			"registered in an agent (install Claude Code: "+harnessHow(s.source)+"; or Copilot; then run RUNME setup install again)"), "\n")))
	}
	report := strings.Join(append(lines, "SE "+s.l.SE+" installed for "+strings.Join(found, ", ")), "\n")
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
	d, known := s.component(name)
	if !known {
		return cli.Refuse(errid.InstallComponentUnknown, "unknown component: "+name, "one of: "+strings.Join(names(s.deps), ", "))
	}
	if _, ok := s.l.Components[name]; ok {
		return cli.Result("")
	}
	want, err := wanted(s.x, d)
	if err != nil {
		return cli.Fail(errid.InstallSource, "cannot find "+name+" in the release source ("+err.Error()+")", again)
	}
	have, err := present(s.x, d)
	if err != nil {
		return cli.Fail(errid.InstallPackages, "cannot list the packages of this machine ("+err.Error()+")", again)
	}
	if have != "" { // on the machine: taken as it is, as the install line does
		s.l.Components[name] = component{Version: have, Source: s.source, Before: true}
		if releases.Compare(have, want) >= 0 {
			return s.done(name)
		}
	}
	a := s.installPackage(d)
	if a.Kind == cli.Done {
		if d := s.done(name); d.Kind != cli.Done {
			return d
		}
	}
	return a
}

// done writes the files of the component name and the lockfile.
func (s *setup) done(name string) cli.Answer {
	if err := put(s.x, &s.l, name); err != nil {
		return cli.Fail(errid.InstallWrite, "cannot write the files of "+name+" ("+err.Error()+")", again)
	}
	if err := s.save(); err != nil {
		return cli.Fail(errid.InstallWrite, err.Error(), again)
	}
	return cli.Result("")
}

// list is `RUNME setup list`: each installed component with its version and source, and what RUNME update would take.
func (s *setup) list() cli.Answer {
	if s.l.SE == "" && len(s.l.Components) == 0 {
		return cli.Result("no SE component installed")
	}
	var lines []string
	if s.l.SE != "" {
		b, _ := s.x.Files.Read(s.x.Install + "/" + lockName)
		in := cmp.Or(strings.Join(s.l.Harnesses, ", "), "no harness") // CR-13 #831: SE installed in no agent
		lines = append(lines, fmt.Sprintf("se %s (%s %s..; %s); tested on: %s", s.l.SE, lockName, sum(b)[:4],
			in, strings.Join(s.l.TestedOn, ", ")))
	}
	for _, p := range names(s.deps) {
		if c, ok := s.l.Components[p]; ok {
			lines = append(lines, p+" "+c.Version+" ("+c.Source+")")
		}
	}
	return cli.Result(strings.Join(append(lines, Updates(s.x)...), "\n"))
}

// repair writes again each installed file that differs from the lockfile, and the harness registration (C21).
func (s *setup) repair() cli.Answer {
	if s.l.SE == "" {
		return cli.Refuse(errid.InstallNone, "SE is not installed", "RUNME setup install")
	}
	fixed := differs(s.x, s.l)
	for _, p := range fixed {
		b, err := write(s.x, p)
		if err != nil {
			return cli.Fail(errid.InstallWrite, "cannot write "+p+" ("+err.Error()+")", repair)
		}
		s.l.Files[p] = sum(b)
	}
	for _, h := range s.l.Harnesses {
		if !registered(s.x, h, s.l.SE) {
			if h == "claude" {
				if err := ensureDoor(s.x, false); err != nil {
					return cli.Fail(errid.InstallDoor, "cannot write the local door's hook.json ("+err.Error()+")", repair)
				}
			}
			if err := register(s.x, h, s.l.SE); err != nil {
				return cli.Fail(errid.InstallRegister, "cannot register SE in "+h+" ("+err.Error()+")", repair)
			}
			fixed = append(fixed, "the registration in "+h)
		}
	}
	if err := s.save(); err != nil {
		return cli.Fail(errid.InstallWrite, err.Error(), repair)
	}
	if len(fixed) == 0 {
		return cli.Result("nothing to repair")
	}
	return cli.Result("repaired: " + strings.Join(fixed, ", "))
}

// removePackage removes a package SE installed; one that was there before stays.
func (s *setup) removePackage(name string) error {
	if !s.l.Components[name].Before {
		d, _ := s.component(name)
		if err := s.slow("remove "+name, func() error { return s.x.OS.Remove(d.id(s.source)) }); err != nil {
			return err
		}
	}
	if err := drop(s.x, &s.l, name); err != nil {
		return err
	}
	delete(s.l.Components, name)
	return s.save()
}

// remove is `RUNME setup remove <component>`: it names what used the component (C21).
func (s *setup) remove(name string) cli.Answer {
	d, known := s.component(name)
	if !known {
		return cli.Refuse(errid.InstallComponentUnknown, "unknown component: "+name, "one of: "+strings.Join(names(s.deps), ", ")+"; RUNME setup remove removes all of SE")
	}
	if _, ok := s.l.Components[name]; !ok {
		return cli.Refuse(errid.InstallComponentNone, name+" is not installed", "RUNME setup list")
	}
	if err := s.removePackage(name); err != nil {
		return cli.Fail(errid.InstallRemove, "could not remove "+name+": "+err.Error(), s.byHand(name))
	}
	return cli.Result("removed " + name + "; used by: " + d.used)
}

// byHand is the command that removes a package by hand.
func (s *setup) byHand(name string) string {
	d, _ := s.component(name)
	if s.source == "winget" {
		return "winget uninstall --id " + d.winget
	}
	return "apt remove " + d.apt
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
	var shared []string
	for _, d := range s.deps {
		p := d.name
		c, ok := s.l.Components[p]
		if !ok {
			continue
		}
		if c.Before {
			kept = append(kept, p)
		} else if d.shared && (yes || !s.t.Confirm("SE brought "+d.title+", and other programs can use it by now. Remove it too?")) {
			shared = append(shared, "kept: "+p+" (other programs can use it; "+s.byHand(p)+" removes it)")
			c.Before = true // so it stays
			s.l.Components[p] = c
		}
		if err := s.removePackage(p); err != nil {
			left = append(left, p)
			a = a.Warn("could not remove "+p+": "+err.Error(), s.byHand(p))
		}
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
	if none {
		a.Result = "SE is not installed; nothing of it is left"
		return a
	}
	what := "removed every SE component"
	if len(left) > 0 {
		what += " but " + strings.Join(left, ", ")
	}
	lines := []string{what + ", with SE's settings, logs and notes; your project files are unchanged"}
	if len(kept) > 0 {
		lines = append(lines, "kept: "+strings.Join(kept, ", ")+" (installed before SE)")
	}
	lines = append(lines, shared...)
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
	door, ok := x.OS.(interface {
		TryLock(path string) (unlock func(), held bool, err error)
	})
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
		if !registered(x, h, l.SE) {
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
