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

// The versions of obs that SE installs (DEC-U91): what draws SE's pages, at one commit each, so that every machine makes
// the same page. ObsPackages is the day whose packages of Python they get. To take a newer obs, change these lines.
const (
	ObsCommit      = "95cb7c999504dcc8d412b9de6c1b36548181e4aa" // mb-89/obs, which obs.schema.json is a copy of
	ObsHTMLCommit  = "dd2f58d1e31bb4807c52b442c0a98f6a1ca13fd7" // mb-89/obs-html
	ObsStyleCommit = "f272fefef8bd6e4205ca737ee7be16188cfd875e" // mb-89/obs-html-style-generic
	ObsPackages    = "2026-12-17"
	ObsPython      = ">=3.11,<3.15" // those packages come ready to use for these; for a newer one uv builds some, and fails
)

// ObsVersion names these versions in one word, short enough for a person.
func ObsVersion() string {
	return ObsHTMLCommit[:8] + "+" + ObsCommit[:8] + "+" + ObsStyleCommit[:8] + "+" + ObsPackages
}

// GetObs installs what makes a page of notes: obs, obs-html and their style.
const GetObs = "RUNME setup install obs"

// ObsStyleEnv names a folder with the style of the pages that obs-html makes.
const ObsStyleEnv = "SE_OBS_STYLE"

// ObsIn gives the folder of obs in the installation at install. All of it is there: its programs, their packages and the style.
func ObsIn(install string) string { return install + "/obs" }

// ObsBin gives the folder of the programs of obs that SE installed.
func ObsBin(env map[string]string) string { return ObsIn(Home(env)+"/.se") + "/bin" }

// ObsStyle gives the folder of that style: the one that env names, else the one that SE installed.
func ObsStyle(env map[string]string) string {
	return cmp.Or(env[ObsStyleEnv], ObsIn(Home(env)+"/.se")+"/style")
}

// Temp gives the folder of temporary files that env names, as the OS does: TMPDIR, TEMP or TMP, else /tmp.
func Temp(env map[string]string) string {
	return cmp.Or(env["TMPDIR"], env["TEMP"], env["TMP"], "/tmp")
}
