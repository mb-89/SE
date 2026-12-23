package state

import (
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/releases"
)

// A project is on the version of SE that its files fit (IN1.6, Q6): the line project.se of se.yaml names it. After another SE is
// installed, se new writes the line; the settings and the documents of the older SE stay as they are.

// VersionKey is the key of that line.
const VersionKey = "project.se"

// On gives the version of SE that the project is on; "" for a project from before the line.
func On(x sio.IO) string {
	v, _ := Read(x, Schema{VersionKey: ""}, "").Get(VersionKey)
	s, _ := v.Value.(string)
	return strings.TrimSpace(s)
}

// Behind says that the project is on another SE than the one that is here, and what to do; "" when it is on this one.
func Behind(x sio.IO) string {
	const do = "run se new, which writes this version into se.yaml, and se cfg renew, which renames its old settings"
	switch on := On(x); {
	case on == releases.This():
		return ""
	case on == "":
		return "this project names no version of SE yet; SE here is " + releases.This() + ": " + do
	case newer(on, releases.This()):
		return "this project is on SE " + on + ", SE here is " + releases.This() + ": RUNME.cmd setup upgrade brings SE " + on +
			"; or, when the person went back to " + releases.This() + " on purpose, " + do
	default:
		return "this project is on SE " + on + ", SE here is " + releases.This() + ": " + do
	}
}

// newer says whether the version a comes after b.
func newer(a, b string) bool {
	return slices.Compare(numbers(a), numbers(b)) > 0
}

func numbers(v string) (out []int) {
	for _, m := range regexp.MustCompile(`\d+`).FindAllString(v, 3) {
		n := 0
		for _, d := range m {
			n = n*10 + int(d-'0')
		}
		out = append(out, n)
	}
	return out
}
