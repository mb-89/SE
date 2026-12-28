package state

import (
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/keep"
)

// The output of a step may be a part of a file: "SPEC.md#1. Stories" is what stands below that heading, up to the next one of
// its level or above. So several steps can write in one file, and a change in one part opens no step of another.

// PlaceOf gives the file of an owned path and the heading in it, "" for the whole file.
func PlaceOf(p string) (file, heading string) {
	file, heading, _ = strings.Cut(p, "#")
	return file, heading
}

// parted says whether an owned path of owns is a part of a file.
func parted(owns []string) bool {
	return slices.ContainsFunc(owns, func(o string) bool { _, h := PlaceOf(o); return h != "" })
}

// Parted says whether the output of the step is a part of a file.
func (s Step) Parted() bool { return parted(s.Owns) }

var anyHeading = regexp.MustCompile(`^ {0,3}(#{1,6})[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)

// Below gives the text below the heading, with the headings in it, and how many lines stand before it. ok is false when the
// text has no such heading. Letter case and more than one blank make no difference; code between fences has no headings.
func Below(text, heading string) (body string, before int, ok bool) {
	level, from := 0, 0
	var fence keep.Fence
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		code := fence.In(l)
		m := anyHeading.FindStringSubmatch(strings.TrimSuffix(l, "\r"))
		switch {
		case code || m == nil:
		case level > 0 && len(m[1]) <= level:
			return strings.Join(lines[from:i], "\n"), from, true
		case level == 0 && sameHeading(m[2], heading):
			level, from = len(m[1]), i+1
		}
	}
	if level == 0 {
		return "", 0, false
	}
	return strings.Join(lines[from:], "\n"), from, true
}

// sameHeading compares two headings without letter case, more than one blank and the marks of bold and code.
func sameHeading(a, b string) bool {
	plain := func(s string) string { return strings.Join(strings.Fields(strings.NewReplacer("*", "", "`", "").Replace(s)), " ") }
	return strings.EqualFold(plain(a), plain(b))
}

// Headings gives how often the text has the heading, outside code.
func Headings(text, heading string) int {
	n := 0
	var fence keep.Fence
	for _, l := range strings.Split(text, "\n") {
		if m := anyHeading.FindStringSubmatch(strings.TrimSuffix(l, "\r")); !fence.In(l) && m != nil && sameHeading(m[2], heading) {
			n++
		}
	}
	return n
}

// partText gives the text of the part of the file; "" when the file or the heading is missing.
func partText(f sio.Files, file, heading string) (string, error) {
	text, err := textOf(f, file)
	if err != nil {
		return "", err
	}
	body, _, _ := Below(text, heading)
	return body, nil
}

// written says whether the output of a step in parts says anything.
func (s Step) written(f sio.Files) (bool, error) {
	for _, o := range s.Owns {
		text, err := textOf(f, o)
		if err != nil || len(words(text)) > 0 {
			return err == nil, err
		}
	}
	return false, nil
}
