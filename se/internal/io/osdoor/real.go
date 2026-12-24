package osdoor

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	sio "se/internal/io/port"
)

// Real is the OS door of the machine SE runs on.
type Real struct{}

func chmod(path string, mode uint32) error { return os.Chmod(path, os.FileMode(mode)) }

// Name gives runtime.GOOS and the version of the system: NAME and VERSION_ID of /etc/os-release on Linux
// ("Ubuntu 24.04"), the build of `cmd /c ver` on Windows, `uname -r` elsewhere.
func (Real) Name() (string, string, error) {
	name := runtime.GOOS
	switch name {
	case "linux":
		b, err := os.ReadFile("/etc/os-release")
		if err == nil {
			v := map[string]string{}
			sc := bufio.NewScanner(bytes.NewReader(b))
			for sc.Scan() {
				if k, val, ok := strings.Cut(sc.Text(), "="); ok {
					v[k] = strings.Trim(val, `"'`)
				}
			}
			if s := strings.TrimSpace(v["NAME"] + " " + v["VERSION_ID"]); s != "" {
				return name, s, nil
			}
		}
	case "windows":
		out, err := exec.Command("cmd", "/c", "ver").Output()
		if m := regexp.MustCompile(`\d+(\.\d+)+`).Find(out); err == nil && m != nil {
			return name, string(m), nil
		}
	}
	out, err := exec.Command("uname", "-r").Output()
	if v := strings.TrimSpace(string(out)); err == nil && v != "" {
		return name, v, nil
	}
	return name, "unknown", nil
}

func (Real) Join(parts ...string) (string, error) { return filepath.Join(parts...), nil }

func (Real) Abs(p string) (string, error) { return filepath.Abs(p) }

// Start runs the program with its arguments in dir, with the process environment and env on top. An exit other
// than 0 is in the result, not an error; a program that is not on the machine is an error.
func (Real) Start(program string, args []string, env map[string]string, dir string) (sio.Result, error) {
	c := exec.Command(program, args...)
	c.Dir = dir
	c.Env = c.Environ()
	for k, v := range env {
		c.Env = append(c.Env, k+"="+v)
	}
	var o, e bytes.Buffer
	c.Stdout, c.Stderr = &o, &e
	err := c.Run()
	res := sio.Result{Stdout: o.String(), Stderr: e.String()}
	var x *exec.ExitError
	if errors.As(err, &x) {
		res.Exit = x.ExitCode()
		return res, nil
	}
	return res, err
}

func (Real) Env(key string) (string, bool, error) {
	v, ok := os.LookupEnv(key)
	return v, ok, nil
}

// Environ gives this process's environment as key=value pairs; Pid gives its id (a module program's start,
// HUB1.4, through the door since AT1.5).
func (Real) Environ() []string { return os.Environ() }

// Forget takes the variable name out of this program's environment: its children do not see it.
func (Real) Forget(name string) { _ = os.Unsetenv(name) }

func (Real) Pid() int { return os.Getpid() }

func (Real) Mode(path string, mode uint32) error { return chmod(path, mode) }

func (Real) Lines(b []byte) ([]string, error) { return sys(runtime.GOOS).lines(b), nil }

// Install installs the package through apt (Linux, with sudo when SE does not run as root) or winget (Windows).
func (r Real) Install(pkg string) error {
	m, args := sys(runtime.GOOS).manager(pkg)
	return r.manage(m, args)
}

// Remove removes the package through apt or winget.
func (r Real) Remove(pkg string) error {
	m, args := sys(runtime.GOOS).remover(pkg)
	return r.manage(m, args)
}

// Users: see sio.OS. apt says what a removal would do, and does nothing.
func (r Real) Users(pkg string) ([]string, error) {
	if runtime.GOOS != "linux" {
		return nil, nil
	}
	res, err := r.Start("apt-get", []string{"-s", "remove", pkg}, map[string]string{"LC_ALL": "C"}, "")
	if err != nil || res.Exit != 0 {
		return nil, errors.Join(err, errors.New("apt-get -s remove "+pkg+": "+firstLine(res.Stderr, res.Exit)))
	}
	return removed(res.Stdout, pkg), nil
}

// probes are the packages SE uses and the line that makes each program say its version: Git only (CR-13 #828, #829).
func probes() map[string][]string {
	return map[string][]string{"git": {"--version"}}
}

// Packages gives the packages SE uses that are on the machine: a package is there when its program answers with a
// version. A program that is missing, fails or names no version is not in the list.
func (r Real) Packages() (map[string]string, error) {
	out := map[string]string{}
	for p, args := range probes() {
		res, err := r.Start(p, args, nil, "")
		if v := versionOf(res.Stdout); err == nil && res.Exit == 0 && v != "" {
			out[p] = v
		}
	}
	return out, nil
}

// versionOf gives the first version (x.y or x.y.z) in a program's output, or "".
func versionOf(out string) string { return regexp.MustCompile(`\d+\.\d+(\.\d+)?`).FindString(out) }

// manage runs a line of the package manager (apt with sudo when SE does not run as root).
func (r Real) manage(m string, args []string) error {
	if _, err := exec.LookPath(m); err != nil {
		return noManager()
	}
	return run(m, args, func(m string, args []string) (sio.Result, error) {
		if m == "apt" && os.Geteuid() != 0 {
			m, args = "sudo", append([]string{"-n", "apt"}, args...)
		}
		return r.Start(m, args, map[string]string{"DEBIAN_FRONTEND": "noninteractive"}, "")
	})
}
