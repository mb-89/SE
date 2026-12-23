package releases

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
)

// Semver reads "v1.2.3" or "1.2.3".
func Semver(s string) ([3]int, bool) {
	m := regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`).FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return [3]int{}, false
	}
	var v [3]int
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

func MustSemver(s string) [3]int { v, _ := Semver(s); return v }

func Less(a, b [3]int) bool { return slices.Compare(a[:], b[:]) < 0 }

// Next gives the version of the release of a project that names no version file (Semantic Versioning 2.0) and the kind of the bump, from the Conventional
// Commits 1.0 types of the commits since the last tag: a breaking change ("!" or a BREAKING CHANGE footer) is major, feat
// minor, anything else patch. With no tag the first release is 0.1.0.
func Next(last string, since []sio.Commit) (string, string) {
	if last == "" {
		return "0.1.0", "first release"
	}
	from := MustSemver(last)
	// the header of a Conventional Commits 1.0 message: "type(scope)!: description"
	conventional := regexp.MustCompile(`^(\w+)(\([^)]*\))?(!)?: `)
	level := 2 // 0 major, 1 minor, 2 patch
	for _, c := range since {
		m := conventional.FindStringSubmatch(c.Message)
		switch {
		case m != nil && m[3] == "!" || strings.Contains(c.Message, "\nBREAKING CHANGE: ") || strings.Contains(c.Message, "\nBREAKING-CHANGE: "):
			level = 0
		case m != nil && m[1] == "feat":
			level = min(level, 1)
		}
	}
	v := Raised(from, level)
	return Format(v), Bump(from, v)
}

func Format(v [3]int) string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

// Bump names the kind of the step from a to b.
func Bump(a, b [3]int) string {
	for i, kind := range []string{"major", "minor", "patch"} {
		if a[i] != b[i] {
			return kind
		}
	}
	return "no change"
}

// Raised gives v with its part raised by one, and the parts after it at 0.
func Raised(v [3]int, part int) [3]int {
	v[part]++
	for i := part + 1; i < len(v); i++ {
		v[i] = 0
	}
	return v
}
