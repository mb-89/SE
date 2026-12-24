// Package tools is the launcher of SE's side tools (TL1.1): se tool <name> [args] builds the tool from its source in
// tools/<name>/ of SE's copy on the first call, keeps the program in a cache keyed by the source, and runs it with the
// terminal handed over. It opens no hub, reads no project and writes no log line (F62, L9).
package tools

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/io/files/owns"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// Cache is the folder of the built tools in SE's copy (L4); Owner is the only writer there.
const (
	Cache = ".build/tools/"
	Owner = "TL1 Side tools"
)

// Launcher builds and runs side tools. A side tool is the folder tools/<name>/ of SE's copy with its own go.mod and
// a main package at its root (L1).
type Launcher struct {
	Copy     string    // the folder of SE's copy (absolute, L3)
	Files    sio.Files // the files of that folder; it writes only Cache, as Owner
	Programs sio.Programs
}

// Has says whether SE's copy, whose files are f, has the source of the side tool name (L1).
func Has(f sio.Files, name string) bool {
	_, err := f.Read("tools/" + name + "/go.mod")
	return err == nil
}

// Launch runs the side tool name with args and gives its exit code (L2). It builds the tool first when the cache
// holds no build of its source (L4 to L6). A tool with no source gives an error that wraps sio.ErrNotImplemented
// ("not built yet", L8); Go missing and a failed build give a *msg.Refusal.
func (l Launcher) Launch(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if stderr == nil {
		stderr = io.Discard
	}
	src := "tools/" + name
	if strings.ContainsAny(name, `/\`) || name == "" || name == "." || name == ".." {
		return 0, notBuilt(name)
	}
	if !Has(l.Files, name) {
		return 0, notBuilt(name)
	}
	sum, err := l.source(src)
	if err != nil {
		return 0, err
	}
	dir := l.abs(src)
	env, err := l.Programs.Run("go", []string{"-C", dir, "env", "GOVERSION", "GOOS", "GOARCH"}, "")
	if err != nil || env.Exit != 0 {
		return 0, noGo(name, err, env)
	}
	goenv := strings.Fields(env.Stdout)
	if len(goenv) != 3 {
		return 0, noGo(name, fmt.Errorf("go env gave %q", env.Stdout), env)
	}
	k := sha256.Sum256([]byte(sum + "\x00" + strings.Join(goenv, "\x00")))
	key := hex.EncodeToString(k[:8])
	exe := name
	if goenv[1] == "windows" {
		exe += ".exe"
	}
	at := Cache + name + "/" + key + "/"
	prog := l.abs(at + exe)
	// The marker is written only after a good build, under the files module's lock: a second call waits, then finds
	// the marker and builds nothing; a cut build leaves no marker, so the next call builds again (L5).
	err = l.Files.Update(at+"built", Owner, func(old []byte) ([]byte, error) {
		if old != nil {
			return nil, nil
		}
		fmt.Fprintf(stderr, "se tool: building %s (first call after a change)\n", name)
		res, err := l.Programs.Run("go", []string{"-C", dir, "build", "-trimpath", "-buildvcs=false", "-o", prog, "."}, "")
		if err != nil {
			return nil, noGo(name, err, res)
		}
		if res.Exit != 0 {
			return nil, buildFailed(name, res)
		}
		return []byte(exe + "\n"), nil
	})
	if err != nil {
		return 0, err
	}
	return l.Programs.Tool(prog, args, stdin, stdout, stderr)
}

// abs gives the absolute path of a path of the copy.
func (l Launcher) abs(p string) string { return path.Join(filepath.ToSlash(l.Copy), p) }

// source gives a hash over the sorted relative paths and contents of the files below src (L4).
func (l Launcher) source(src string) (string, error) {
	files, err := Below(l.Files, src+"/")
	if err != nil {
		return "", err
	}
	slices.Sort(files)
	return owns.TreeHash(func(p string) ([]byte, error) { return l.Files.Read(src + "/" + p) }, files)
}

// Below gives the files below the folder dir, which ends in /, relative to it; none for no folder.
func Below(f sio.Files, dir string) (out []string, err error) {
	var walk func(rel string) error
	walk = func(rel string) error {
		names, err := f.List(dir + rel)
		if err != nil {
			return err
		}
		for _, n := range names {
			_, file := f.Read(dir + rel + n)
			if file == nil {
				out = append(out, rel+n)
			} else if folder := walk(rel + n + "/"); folder != nil { // neither can be read
				return fmt.Errorf("%v; %v", file, folder)
			}
		}
		return nil
	}
	_, err = f.List(dir)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err == nil {
		err = walk("")
	}
	return out, err
}

// CopyOf gives the folder of SE's copy from the path of the running se program: the folder above the program's
// folder, where RUNME puts se in bin/ or .build/ (L3), with slashes as each path of SE.
func CopyOf(exe string) string { return path.Dir(path.Dir(filepath.ToSlash(exe))) }

// notBuiltErr is a refusal that is also sio.ErrNotImplemented: the command line gives it as "not built yet", exit 3.
type notBuiltErr struct{ *msg.Refusal }

func (e notBuiltErr) Unwrap() []error { return []error{e.Refusal, sio.ErrNotImplemented} }

func notBuilt(name string) error {
	return notBuiltErr{msg.Refuse(errid.ToolsNotBuilt, "not built yet: this copy of SE has no side tool "+name,
		"the tool's source with its go.mod in tools/"+name+"/ of SE's copy",
		"update SE once the package that builds the tool is merged; se -h lists the commands")}
}

func noGo(name string, err error, res sio.Result) error {
	why := strings.TrimSpace(res.Stderr)
	if err != nil {
		why = err.Error()
	}
	return msg.Refuse(errid.ToolsNoGo, "Go is needed to build the side tool "+name+", and it cannot run: "+first(why, 1),
		"Go on the PATH builds the tool on its first call",
		"run se/RUNME setup install, then call the tool again")
}

func buildFailed(name string, res sio.Result) error {
	return msg.Refuse(errid.ToolsBuildFailed, "the build of the side tool "+name+" failed: "+first(res.Stderr+res.Stdout, 5),
		"tools/"+name+"/ builds with go build",
		"repair the tool's source; the next call builds it again")
}

// first gives the first n lines of out that are not blank, joined with " | " so the refusal stays one line.
func first(out string, n int) string {
	var ls []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" && len(ls) < n {
			ls = append(ls, l)
		}
	}
	return strings.Join(ls, " | ")
}
