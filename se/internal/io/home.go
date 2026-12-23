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
