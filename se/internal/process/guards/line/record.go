package line

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/process/guards/shell"
)

var (
	// shortFile are short options of which the last one names the file of the message, as in -qaF.
	shortFile = regexp.MustCompile(`^-[a-zA-Z]+[Ft]$`)
	// fromFile is a file that a command reads as its standard input.
	fromFile = regexp.MustCompile(`(?:^|[^<])<[ \t]*["']?([^\s<>|;&()"']+)`)
	// recordLine is a line that Git reads as a trailer of SE. An option can stand before it in its word, and a line break can
	// be written as \n, for printf.
	recordLine = regexp.MustCompile(`(?m)(?:^|\\n|^-[a-zA-Z]+|^--[a-z-]+=)[ \t"']*(SE-[A-Za-z][A-Za-z-]*)[ \t]*[:=]`)
)

// messages gives the commands of Git that write a message.
func messages() []string {
	return []string{"commit", "commit-tree", "merge", "revert", "cherry-pick", "rebase", "am", "pull", "tag", "notes"}
}

// byHand is the trailer that a person or an agent writes: the decision of a retro that a commit builds.
const byHand = "SE-Decision"

// blessed is the trailer of the yes of the person (F61.d).
const blessed = "SE-Blessed"

// Record gives the name of the record of SE (SE-Fits, SE-Blessed, SE-Step) that a command of the line writes into the message
// of a commit by hand, or "". SE reads such a line as its own word, or as the yes of the person. It looks at the words, at
// the files that read can open, and at the whole line where the message comes on standard input.
func Record(runs []shell.Run, text string, read func(p string) ([]byte, error)) string {
	in := func(s string) string {
		first := ""
		for _, m := range recordLine.FindAllStringSubmatch(s, -1) {
			if m[1] == blessed {
				return blessed // the gravest of them, whatever stands before it
			}
			if m[1] != byHand {
				first = cmp.Or(first, m[1])
			}
		}
		return first
	}
	file := func(p string) string {
		if p == "" || read == nil {
			return ""
		}
		b, err := read(p)
		if err != nil {
			return ""
		}
		return in(string(b))
	}
	for _, r := range runs {
		if len(r.Words) == 0 || shell.Program(r.Words[0]) != "git" {
			continue
		}
		sub, rest, _ := gitSub(r.Words[1:])
		if !slices.Contains(messages(), sub) {
			continue
		}
		piped := sub == "am"
		dir, _ := gitFolder("", r.Words) // of git -C
		for i, w := range rest {
			if n := in(w); n != "" {
				return n
			}
			before := ""
			if i > 0 {
				before = rest[i-1]
			}
			from, named := messageFile(before, w)
			switch {
			case named && (from == "-" || from == "/dev/stdin"):
				piped = true
			case named, sub == "am" && !strings.HasPrefix(w, "-"):
				if n := cmp.Or(file(from), file(path.Join(dir, from)), in(text)); n != "" { // the line can write the file first
					return n
				}
			}
		}
		if !piped {
			continue
		}
		if n := in(text); n != "" { // a here-document, or the text of a printf
			return n
		}
		seen := map[string]bool{}
		for _, o := range runs { // what a command of the line can read into it; the words of the message itself name no file
			for _, w := range o.Words {
				if n := ""; !seen[w] {
					if seen[w], n = true, file(w); n != "" {
						return n
					}
				}
			}
		}
		for _, m := range fromFile.FindAllStringSubmatch(text, -1) {
			if n := file(m[1]); n != "" {
				return n
			}
		}
	}
	return ""
}

// messageFile gives the file that the word w names for a message, with before the word before it: -F x, -Fx, --file x,
// --file=x, and the same for a template (-t).
func messageFile(before, w string) (file string, ok bool) {
	if slices.Contains([]string{"-F", "--file", "-t", "--template"}, before) || shortFile.MatchString(before) {
		return w, true
	}
	for _, p := range []string{"--file=", "--template=", "-F", "-t"} {
		if f, ok := strings.CutPrefix(w, p); ok && f != "" {
			return f, true
		}
	}
	return w, false
}
