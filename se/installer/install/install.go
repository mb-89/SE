// Package install is E1 Installer: `RUNME setup` (C21) installs, lists, upgrades, repairs and removes SE and its
// components. It keeps the installed files and their lockfile (C01), registers SE in the harnesses (C23), gets the
// packages through the OS door (C44) and SE's releases from the release source (C22).
package install

import (
	"cmp"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"time"

	"se/internal/agent/plugin"
	"se/internal/cli"
	"se/internal/installed"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/resolve"
)

// release holds the files of the SE release that the installer brings itself. SE's own modules come beside them, as
// modules/<module>/ (moduleFiles). SE has no Git hook (CR-13 #828).
//
//go:embed release
var release embed.FS

// packages are the components SE installs through the system package manager, in the order of the report: Git only
// (CR-13 #828, #829: SE checks its prose rules itself and has no Git hook).
func packages() []string { return []string{"git"} }

// usedBy names the elements that use each package, and what a removal breaks (C21).
func usedBy() map[string]string {
	return map[string]string{
		"git": "every element (SE keeps its state in Git)",
	}
}

const (
	lockName = installed.LockName
	again    = "RUNME setup install, once the cause is fixed"
	repair   = "RUNME setup repair"
)

// testedOn gives the operating systems the suites of the release ran on (C01 use 4): SE is built and tested on Linux
// (C44).
func testedOn() []string { return []string{"linux"} }

// component and lock are the lockfile of the installation (C01) that SE reads too (se/internal/installed).
type (
	component = installed.Component
	lock      = installed.Lock
)

func readLock(x sio.IO) (lock, error) { return installed.Read(x) }

// writeLock writes the lockfile; with nothing installed it removes it.
func writeLock(x sio.IO, l lock) error {
	p := x.Install + "/" + lockName
	if l.SE == "" && len(l.Components) == 0 {
		return x.Files.Remove(p, files.Installer)
	}
	b, _ := json.MarshalIndent(l, "", " ")
	return x.Files.Write(p, append(b, '\n'), files.Installer)
}

func sum(b []byte) string { return installed.Sum(b) }

// moduleFiles gives SE's own modules as installed module folders: modules/<module>/<file> -> its text. The hub and
// the resolver read them in ~/.se/modules (MOD1.11 P2); there is no other source of a module.
func moduleFiles() map[string][]byte {
	files, err := resolve.Shipped()
	if err != nil {
		panic("SE's own modules do not load: " + err.Error()) // a broken build: a test loads them
	}
	out := map[string][]byte{}
	for p, b := range files {
		out["modules/"+p] = b
	}
	return out
}

// owned gives the release files of a component: the se component has every file, SE's own modules included.
func owned(x sio.IO, name string) []string {
	var out []string
	_ = fs.WalkDir(release, "release", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel := strings.TrimPrefix(p, "release/")
			if name == "se" {
				out = append(out, rel)
			}
		}
		return nil
	})
	if name == "se" {
		out = append(out, slices.Sorted(maps.Keys(moduleFiles()))...)
		for _, n := range programNames() {
			out = append(out, Program(x, n))
		}
	}
	return out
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
	if b, ok := moduleFiles()[p]; ok {
		return b, nil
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
	for _, p := range owned(x, name) {
		b, err := write(x, p)
		if err != nil {
			return err
		}
		l.Files[p] = sum(b)
	}
	return nil
}

// rebuilt gives the files of SE whose release content differs from the lock: another build of the same release.
func rebuilt(x sio.IO, l lock) ([]string, error) {
	var out []string
	for _, p := range owned(x, "se") {
		b, err := content(x, p)
		if err != nil {
			return nil, err
		}
		if l.Files[p] != sum(b) {
			out = append(out, p)
		}
	}
	return out, nil
}

// drop removes the files of a component from the installation and the lock.
func drop(x sio.IO, l *lock, name string) error {
	for _, p := range owned(x, name) {
		if err := x.Files.Remove(x.Install+"/"+p, files.Installer); err != nil {
			return err
		}
		delete(l.Files, p)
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
  remove [<component>]                         remove SE with its settings, logs and notes, or one component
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
		return cli.Fail("cannot read "+x.Install+"/"+lockName+" ("+err.Error()+")", repair)
	}
	osName, _, _ := x.OS.Name()
	s := &setup{x: x, t: t, progress: progress, l: l, source: map[string]string{"windows": "winget"}[osName]}
	if s.source == "" {
		s.source = "apt"
	}
	verb, rest := "", []string(nil)
	if len(args) > 0 {
		verb, rest = args[0], args[1:]
	}
	switch verb {
	case "install", "upgrade":
		version, only, err := s.installArgs(rest)
		if err != nil {
			return cli.Refuse(err.Error(), "RUNME setup install [--version <release>] [--git-name <name> --git-email <email>] [--new-port] [<component>]")
		}
		return s.install(version, only, verb == "install")
	case "list":
		return s.list()
	case "repair":
		return s.repair()
	case "remove":
		if len(rest) > 1 {
			return cli.Refuse("RUNME setup remove takes one component at most", "RUNME setup remove")
		}
		if len(rest) == 0 || rest[0] == "--all" { // --all: the word of an earlier SE
			return s.removeAll()
		}
		return s.remove(rest[0])
	}
	return cli.Refuse("unknown setup command: "+strings.Join(args, " "), "RUNME setup install, upgrade, list, repair or remove")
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
		return cli.Refuse(cause, remedy)
	}
	if err != nil {
		return cli.Fail("could not install "+name+": "+err.Error(), again)
	}
	s.l.Components[name] = component{Version: version, Source: s.source, Before: s.l.Components[name].Before}
	if err := s.save(); err != nil {
		return cli.Fail(err.Error(), again)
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
	found := plugin.Found(s.x.Programs) // none: SE is installed all the same, in no agent (CR-13 #831)
	offered, err := s.x.Releases.SE()
	if err != nil || len(offered) == 0 {
		return cli.Fail(fmt.Sprintf("cannot read SE's releases (%v)", err), again)
	}
	target := offered[len(offered)-1]
	if version != "" {
		if !slices.Contains(offered, version) {
			return cli.Refuse(version+" is not a release of SE", "one of: "+strings.Join(offered, ", "))
		}
		target = version
	}
	var lines, ups []string
	moveSE := s.l.SE == "" || version != "" && version != s.l.SE
	if version != "" && s.l.SE != "" && releases.Compare(version, s.l.SE) < 0 {
		moveSE = s.t.Confirm(version + " is older than " + s.l.SE + ": a fallback from a broken newer release. Go on?")
	}
	if version == "" && s.l.SE != "" {
		target = s.l.SE
		if releases.Compare(offered[len(offered)-1], s.l.SE) > 0 {
			ups = append(ups, "se "+s.l.SE+" -> "+offered[len(offered)-1])
		}
	}
	machine, err := s.x.OS.Packages()
	if err != nil {
		return cli.Fail("cannot list the packages of this machine ("+err.Error()+")", again)
	}
	var missing, older []string
	for _, p := range packages() {
		want, err := s.x.Releases.Package(p)
		if err != nil {
			return cli.Fail("cannot find "+p+" in the release source ("+err.Error()+")", again)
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
			return cli.Fail("cannot write the files of "+p+" ("+err.Error()+")", again)
		}
	}
	if !moveSE && target == s.l.SE {
		changed, err := rebuilt(s.x, s.l)
		if err != nil {
			return cli.Fail("cannot read SE's programs ("+err.Error()+")", again)
		}
		if len(changed) > 0 { // another build of the installed release, such as another branch (MS1.4 R1)
			moveSE = true
			lines = append(lines, "se "+target+": another build; replaced "+strings.Join(changed, ", "))
		}
	}
	if moveSE {
		if err := put(s.x, &s.l, "se"); err != nil {
			return cli.Fail("cannot write the installation ("+err.Error()+")", again)
		}
		s.l.SE, s.l.TestedOn = target, testedOn()
	}
	saved, warn := s.identity()
	if saved != "" {
		lines = append(lines, saved)
	}
	if isolated(s.x) { // a test or development SE takes no harness of the person (H4)
		found = nil
	} else if slices.Contains(found, "claude") {
		if err := ensureDoor(s.x, s.newPort); err != nil {
			return cli.Fail("cannot write the local door's hook.json ("+err.Error()+")", "RUNME setup install --new-port")
		}
	}
	registered := map[string]installed.Registration{}
	for _, h := range found {
		reg, err := register(s.x, h, s.l.SE)
		if err != nil {
			return cli.Fail("cannot register SE in "+h+" ("+err.Error()+")", repair)
		}
		registered[h] = reg
	}
	s.l.Harnesses, s.l.Registered = found, registered
	if err := s.save(); err != nil {
		return cli.Fail(err.Error(), again)
	}
	withWarn := func(a cli.Answer) cli.Answer {
		if warn != nil {
			a = a.Warn(warn.Cause, warn.Remedy)
		}
		return a
	}
	if len(found) == 0 {
		return withWarn(cli.Result(strings.Join(append(lines, "SE "+s.l.SE+" installed; no harness found: SE is not "+
			"registered in an agent (install Claude Code or Copilot, then run RUNME setup install again)"), "\n")))
	}
	report := strings.Join(append(lines, "SE "+s.l.SE+" installed for "+strings.Join(found, ", ")), "\n")
	if !start {
		return withWarn(cli.Result(report))
	}
	if !s.x.Programs.Terminal(s.t.In) { // headless: no session can take the terminal; the install is done
		return withWarn(cli.Result(report + "\nno terminal: no session started; start one with: " + found[0] + " --agent " + plugin.AgentName(found[0])))
	}
	// The report comes first; then the session gets the terminal, and its exit code is the command's (C38 use 6).
	fmt.Fprintln(s.t.Out, report)
	exit, err := s.x.Programs.Interactive(found[0], []string{"--agent", plugin.AgentName(found[0])}, s.t.In, s.t.Out, s.progress)
	if err != nil {
		return withWarn(cli.Result("").Warn("cannot start "+found[0]+" ("+err.Error()+")", found[0]+" --agent "+plugin.AgentName(found[0])))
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
	if !slices.Contains(packages(), name) {
		return cli.Refuse("unknown component: "+name, "one of: "+strings.Join(packages(), ", "))
	}
	if _, ok := s.l.Components[name]; ok {
		return cli.Result("")
	}
	want, err := s.x.Releases.Package(name)
	if err != nil {
		return cli.Fail("cannot find "+name+" in the release source ("+err.Error()+")", again)
	}
	machine, err := s.x.OS.Packages()
	if err != nil {
		return cli.Fail("cannot list the packages of this machine ("+err.Error()+")", again)
	}
	if have, ok := machine[name]; ok { // on the machine: taken as it is, as the install line does
		s.l.Components[name] = component{Version: have, Source: s.source, Before: true}
		if releases.Compare(have, want) >= 0 {
			return s.done(name)
		}
	}
	a := s.installPackage(name, want)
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
		return cli.Fail("cannot write the files of "+name+" ("+err.Error()+")", again)
	}
	if err := s.save(); err != nil {
		return cli.Fail(err.Error(), again)
	}
	return cli.Result("")
}

// list is `RUNME setup list`: each installed component with its version and source, and the pending upgrades.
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
	for _, p := range packages() {
		if c, ok := s.l.Components[p]; ok {
			lines = append(lines, p+" "+c.Version+" ("+c.Source+")")
		}
	}
	if ups := installed.UpgradesOf(s.x, s.l); len(ups) > 0 {
		lines = append(lines, "upgrades: "+strings.Join(ups, ", ")+"; RUNME setup upgrade installs them")
	}
	return cli.Result(strings.Join(lines, "\n"))
}

// repair writes again each installed file that differs from the lockfile, and the harness registration (C21).
func (s *setup) repair() cli.Answer {
	if s.l.SE == "" {
		return cli.Refuse("SE is not installed", "RUNME setup install")
	}
	fixed := installed.Differs(s.x, s.l)
	for _, p := range fixed {
		b, err := write(s.x, p)
		if err != nil {
			return cli.Fail("cannot write "+p+" ("+err.Error()+")", repair)
		}
		s.l.Files[p] = sum(b)
	}
	for _, h := range s.l.Harnesses {
		if !installed.InForce(s.x, s.l.Registered[h]) {
			if h == "claude" {
				if err := ensureDoor(s.x, false); err != nil {
					return cli.Fail("cannot write the local door's hook.json ("+err.Error()+")", repair)
				}
			}
			reg, err := register(s.x, h, s.l.SE)
			if err != nil {
				return cli.Fail("cannot register SE in "+h+" ("+err.Error()+")", repair)
			}
			if s.l.Registered == nil {
				s.l.Registered = map[string]installed.Registration{}
			}
			s.l.Registered[h] = reg
			fixed = append(fixed, "the registration in "+h)
		}
	}
	if err := s.save(); err != nil {
		return cli.Fail(err.Error(), repair)
	}
	if len(fixed) == 0 {
		return cli.Result("nothing to repair")
	}
	return cli.Result("repaired: " + strings.Join(fixed, ", "))
}

// removePackage removes a package SE installed; one that was there before stays.
func (s *setup) removePackage(name string) error {
	if !s.l.Components[name].Before {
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

// remove is `RUNME setup remove <component>`: it names what used the component (C21).
func (s *setup) remove(name string) cli.Answer {
	if !slices.Contains(packages(), name) {
		return cli.Refuse("unknown component: "+name, "one of: "+strings.Join(packages(), ", ")+"; RUNME setup remove removes all of SE")
	}
	if _, ok := s.l.Components[name]; !ok {
		return cli.Refuse(name+" is not installed", "RUNME setup list")
	}
	if err := s.removePackage(name); err != nil {
		return cli.Fail("could not remove "+name+": "+err.Error(), s.byHand(name))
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
func (s *setup) removeAll() cli.Answer {
	var kept, left []string
	var a cli.Answer
	none := s.l.SE == "" && len(s.l.Components) == 0
	for _, p := range packages() {
		c, ok := s.l.Components[p]
		if !ok {
			continue
		}
		if c.Before {
			kept = append(kept, p)
		}
		if err := s.removePackage(p); err != nil {
			left = append(left, p)
			a = a.Warn("could not remove "+p+": "+err.Error(), s.byHand(p))
		}
	}
	for _, h := range s.l.Harnesses {
		if err := unregister(s.x, h); err != nil {
			return cli.Fail("cannot remove SE from "+h+" ("+err.Error()+")", "RUNME setup remove")
		}
	}
	// The program goes first: the hub that runs it ends then, and writes nothing more into SE's folders.
	if err := drop(s.x, &s.l, "se"); err != nil {
		return cli.Fail("cannot remove the installation ("+err.Error()+")", "RUNME setup remove")
	}
	ended(s.x)
	folders := slices.Clone(s.x.Own)
	if len(left) == 0 {
		folders = append(folders, s.x.Install)
	} else { // the list still names what could not be removed
		s.l.SE, s.l.Harnesses, s.l.Registered, s.l.TestedOn = "", nil, nil, nil
		if err := s.save(); err != nil {
			return cli.Fail(err.Error(), "RUNME setup remove")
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
	a.Result = strings.Join(lines, "\n")
	return a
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
