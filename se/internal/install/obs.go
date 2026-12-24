package install

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
)

// obs is the component that draws SE's pages (DEC-U91): obs, obs-html and their style, at the versions that sio names. SE
// keeps all of it in its own folder, with a Python of its own where the machine has none, so an obs of the person stays as
// it is, and a removal of SE leaves nothing of it. SE works without it: only a page says that it needs obs.
const obs = "obs"

// The repositories of mb-89 that obs comes from, and the release channel of uv, which installs it (Q7).
const (
	obsFrom      = "https://github.com/mb-89/obs"
	obsHTMLFrom  = "https://github.com/mb-89/obs-html"
	obsStyleFrom = "https://github.com/mb-89/obs-html-style-generic"
	uvFrom       = "https://astral.sh/uv/install.sh"
	nodeFrom     = "https://nodejs.org/dist/v26.15.1/node-v26.15.1-"
)

// getNode unpacks the Node at the address $1 for this system into the folder $0. The sums are those of its release (SHASUMS256.txt).
const getNode = `set -eu
case "$(uname -s) $(uname -m)" in
"Linux x86_64") at=linux-x64 sum=1866b4e5a0116e006cdffd40c32980429760613406df18fa5e8900efd0a662cd ;;
"Linux aarch64") at=linux-arm64 sum=445cbe20f8dd106dabd470c81bcb0f7758684dac81dc2b68dffcb8af6de927b5 ;;
"Darwin x86_64") at=darwin-x64 sum=e03baed9ebdf74d98987bff133984d3546458ace517fe6669c6e995ff0c61a32 ;;
"Darwin arm64") at=darwin-arm64 sum=61736b6519adcc3142aba5a7cffe0763cd750f96b58a27ea4c95f109d9fe6515 ;;
*) echo "no Node for $(uname -s) $(uname -m)" >&2; exit 1 ;;
esac
rm -rf "$0"
mkdir -p "$0"
curl -fsSL --retry 2 --max-time 300 -o "$0/tgz" "$1$at.tar.gz"
got=$( (sha256sum "$0/tgz" 2>/dev/null || shasum -a 256 "$0/tgz") | cut -d " " -f 1)
[ "$got" = "$sum" ] || { echo "the Node of $1$at.tar.gz is not the one that SE knows" >&2; exit 1; }
tar -xzf "$0/tgz" -C "$0" --strip-components 1
rm "$0/tgz"`

// optional are the components that SE installs beside the packages, and lives without.
func optional() []string { return []string{obs} }

// obsMark is the file in the folder of obs that names the version there. It is written last, so a part of an install has none.
func obsMark(x sio.IO) string { return sio.ObsIn(x.Install) + "/version" }

// hasObs says whether the obs of this SE is installed. It reads one small file, and asks no network.
func hasObs(x sio.IO) bool {
	b, err := x.Files.Read(obsMark(x))
	return err == nil && strings.TrimSpace(string(b)) == sio.ObsVersion()
}

// putObs brings obs, obs-html and their style into the installation at their fixed versions, and records them. Where they
// are there already, it does nothing.
func (s *setup) putObs() (line string, err error) {
	if hasObs(s.x) {
		s.l.Components[obs] = component{Version: sio.ObsVersion(), Source: "uv"}
		return "", nil
	}
	if err := s.slow("install obs, which draws the pages", s.fetchObs); err != nil {
		return "", err
	}
	if err := s.x.Files.Write(obsMark(s.x), []byte(sio.ObsVersion()+"\n"), files.Installer); err != nil {
		return "", err
	}
	s.l.Components[obs] = component{Version: sio.ObsVersion(), Source: "uv"}
	return "installed obs, which draws SE's pages", nil
}

// fetchObs gets the three parts. Each step gives up on a silent server and asks nobody for a password.
func (s *setup) fetchObs() error {
	dir := sio.ObsIn(s.x.Install)
	env := map[string]string{
		"UV_TOOL_DIR": dir + "/tools", "UV_TOOL_BIN_DIR": dir + "/bin", "UV_PYTHON_INSTALL_DIR": dir + "/python", "UV_CACHE_DIR": dir + "/cache", "npm_config_cache": dir + "/cache/npm", "UV_CREDENTIALS_DIR": dir + "/uv-own",
		"UV_HTTP_TIMEOUT": "20", "GIT_TERMINAL_PROMPT": "0", "GCM_INTERACTIVE": "never", "GIT_HTTP_LOW_SPEED_LIMIT": "1", "GIT_HTTP_LOW_SPEED_TIME": "20",
	}
	run := func(program string, args ...string) error {
		r, err := s.x.OS.Start(program, args, env, "")
		if err == nil && r.Exit != 0 {
			err = errors.New(cmp.Or(lastLine(r.Stderr), lastLine(r.Stdout), "it ended with an error"))
		}
		if err != nil {
			return errors.New(program + ": " + err.Error())
		}
		return nil
	}
	uv, err := s.uv(run)
	if err != nil {
		return err
	}
	if err := s.npm(run, dir, env); err != nil {
		return err
	}
	// obs-html names a branch of obs, which moves: the override gives the one commit.
	pins := dir + "/pins.txt"
	if err := s.x.Files.Write(pins, []byte("obs @ git+"+obsFrom+"@"+sio.ObsCommit+"\n"), files.Installer); err != nil {
		return err
	}
	if err := run(uv, "tool", "install", "--force", "git+"+obsHTMLFrom+"@"+sio.ObsHTMLCommit, "--with-executables-from", "obs",
		"--overrides", pins, "--exclude-newer", sio.ObsPackages); err != nil {
		return err
	}
	style := dir + "/style"
	for _, args := range [][]string{{"init", "-q", style}, {"-C", style, "fetch", "-q", "--depth", "1", obsStyleFrom, sio.ObsStyleCommit},
		{"-C", style, "checkout", "-q", "-f", sio.ObsStyleCommit}} { // unbatched: each step needs the one before it
		if err := run("git", args...); err != nil {
			return err
		}
	}
	for _, once := range []string{"/cache", "/node"} { // unbatched: two folders that nothing reads any more
		if err := s.x.Files.RemoveAll(dir+once, files.Installer); err != nil {
			return err
		}
	}
	return nil
}

// npm sees that the build of obs-html finds npm, with which it fetches its maths library, once. Where the machine has none, a Node
// comes from its release channel into the folder of obs for that build, and on Windows from winget, where it stays.
func (s *setup) npm(run func(string, ...string) error, dir string, env map[string]string) error {
	if run("npm", "--version") == nil {
		return nil
	}
	var err error
	if s.source == "winget" { // it changes the PATH of the next terminal only
		err = s.x.OS.Install("npm")
		env["PATH"] = cmp.Or(s.x.Env["PATH"], s.x.Env["Path"]) + ";" + s.x.Env["ProgramFiles"] + `\nodejs`
	} else {
		err = run("sh", "-c", getNode, dir+"/node", nodeFrom)
		env["PATH"] = dir + "/node/bin:" + s.x.Env["PATH"]
	}
	if err != nil {
		return errors.New("npm, which the build of obs-html needs, is missing: " + err.Error())
	}
	return nil
}

// uv gives the program uv: the one of the machine, else the one that SE installs, from the package manager on Windows and
// from the release channel of uv elsewhere, for no package manager there has it.
func (s *setup) uv(run func(string, ...string) error) (string, error) {
	own := sio.ObsIn(s.x.Install) + "/uv"
	at := []string{"uv", own + "/uv", s.x.Home + "/.local/bin/uv"}
	if s.source == "winget" { // winget changes the PATH of the next terminal only
		at = append(at, strings.ReplaceAll(s.x.Env["LOCALAPPDATA"], `\`, "/")+"/Microsoft/WinGet/Links/uv.exe")
	}
	find := func() string {
		for _, p := range at {
			if run(p, "--version") == nil {
				return p
			}
		}
		return ""
	}
	if p := find(); p != "" {
		return p, nil
	}
	var err error
	if s.source == "winget" {
		err = s.x.OS.Install("uv")
	} else {
		err = run("sh", "-c", `set -e; got=$(curl -LsSf --retry 2 --max-time 120 `+uvFrom+`); `+
			`printf '%s\n' "$got" | env UV_UNMANAGED_INSTALL="$0" sh`, own)
	}
	if p := find(); p != "" {
		return p, nil
	}
	why := "it did not install"
	if err != nil {
		why = err.Error()
	}
	return "", errors.New("uv, which installs obs, is missing: " + why)
}

// lastLine gives the last line that names a cause: uv can put hints below it.
func lastLine(text string) string {
	for _, l := range slices.Backward(strings.Split(strings.TrimSpace(text), "\n")) {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "hint:") {
			return l
		}
	}
	return ""
}

// noObs is the warning of an install that could not get obs: with no network, SE is installed all the same.
func noObs(err error) (cause, remedy string) {
	return "obs, which draws SE's pages, is not installed (" + err.Error() + "); all else works", sio.GetObs + ", once the cause is fixed"
}

// installObs is RUNME setup install obs.
func (s *setup) installObs() cli.Answer {
	line, err := s.putObs()
	if err != nil {
		return cli.Fail(errid.InstallPackageFailed, "could not install obs: "+err.Error(), sio.GetObs+", once the cause is fixed")
	}
	if err := s.save(); err != nil {
		return cli.Fail(errid.InstallWrite, err.Error(), again)
	}
	return s.tell(cli.Result(line))
}

// dropObs removes obs with all that it brought.
func (s *setup) dropObs() error {
	if err := s.x.Files.RemoveAll(sio.ObsIn(s.x.Install), files.Installer); err != nil {
		return err
	}
	delete(s.l.Components, obs)
	return s.save()
}

// removeObs is RUNME setup remove obs.
func (s *setup) removeObs() cli.Answer {
	if _, ok := s.l.Components[obs]; !ok {
		return cli.Refuse(errid.InstallComponentNone, "obs is not installed", "RUNME setup list")
	}
	if err := s.dropObs(); err != nil {
		return cli.Fail(errid.InstallRemove, "could not remove obs: "+err.Error(), "close the sessions of SE, then RUNME setup remove obs")
	}
	return cli.Result("removed obs; used by: " + usedBy()[obs])
}
