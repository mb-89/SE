package io

import (
	"cmp"
	"runtime"
)

// Home gives the person's home folder under env, on this machine.
func Home(env map[string]string) string { return HomeOn(runtime.GOOS, env) }

// HomeOn is Home on the system goos. Windows names it USERPROFILE, and Claude Code reads its files there. There HOME can be
// another folder: Git's bash, under which RUNME.cmd starts SE, sets it from HOMEDRIVE and HOMEPATH, such as a network drive.
func HomeOn(goos string, env map[string]string) string {
	if goos == "windows" {
		return cmp.Or(env["USERPROFILE"], env["HOME"])
	}
	return cmp.Or(env["HOME"], env["USERPROFILE"])
}

// ObsStyleBranch is the branch of obs-html-style-generic whose checkout a page uses (DEC-U40).
const ObsStyleBranch = "claude/se-ui-provisional"

// GetObs installs what makes a page of notes: obs, obs-html and their style.
const GetObs = `uv tool install "git+https://github.com/mb-89/obs-html@` + ObsStyleBranch + `" --with-executables-from obs, ` +
	`and git clone -b ` + ObsStyleBranch + ` https://github.com/mb-89/obs-html-style-generic ~/.se/obs-style`

// ObsStyleEnv names a folder with the style of the pages that obs-html makes.
const ObsStyleEnv = "SE_OBS_STYLE"

// ObsStyle gives the folder of that style: the one that env names, else the folder obs-style of the installation.
func ObsStyle(env map[string]string) string {
	return cmp.Or(env[ObsStyleEnv], Home(env)+"/.se/obs-style")
}

// Temp gives the folder of temporary files that env names, as the OS does: TMPDIR, TEMP or TMP, else /tmp.
func Temp(env map[string]string) string {
	return cmp.Or(env["TMPDIR"], env["TEMP"], env["TMP"], "/tmp")
}

// InstallDir gives the folder of the installed SE (C01), and InstalledSE its program with no ending (.exe). They are the one
// place that says which SE is installed: the hooks and the MCP entry of the plugin name that program, RUNME puts it there,
// and the hub of the machine belongs to it.
func InstallDir(env map[string]string) string { return Home(env) + "/.se" }

func InstalledSE(env map[string]string) string { return InstallDir(env) + "/bin/se" }

// RemovedMark is the file in the folder of the installed SE that says that RUNME removes SE. The hub ends for it, and not
// for a program file that is gone by accident.
const RemovedMark = "removed"
