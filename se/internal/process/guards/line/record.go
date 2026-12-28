package line

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/process/guards/shell"
	"se/internal/vc"
)

// shortFile are short options of which the last one names the file of the message, as in -qaF msg.txt or -aFmsg.txt.
var shortFile = regexp.MustCompile(`^-[aeinopqsvz]*[Ft](.*)$`)

// messages gives the commands of Git that write a message.
func messages() []string {
	return []string{"commit", "commit-tree", "merge", "revert", "cherry-pick", "rebase", "am", "pull", "tag", "notes"}
}

// pulls gives the acts of gh pr that write a text which GitHub puts into the commit of a merge.
func pulls() []string { return []string{"create", "new", "edit", "merge"} }

// writesCommit is a path of the API of GitHub that writes a commit, a merge or the text of a pull request.
var writesCommit = regexp.MustCompile(`(?:^|/)(?:pulls(?:/[0-9]+(?:/merge)?)?|merges|git/commits|git/tags|contents/.+)$`)

// Record gives the name of the record of SE (SE-Fits, SE-Blessed, SE-Step) that a command of the line writes by hand into the message
// of a commit or a merge, or into the text of a pull request, which GitHub puts into its merge; or "". No other text on GitHub counts. SE reads such a line as its own word, or as the yes of the person. It looks at the
// words, at the files that read can open, at the editor that the line sets, and at the whole line where the text comes on standard
// input. Another program that starts git is not seen.
func Record(runs []shell.Run, text string, read func(p string) ([]byte, error)) string {
	file := func(p string) string {
		if p == "" || read == nil {
			return ""
		}
		b, err := read(p)
		if err != nil {
			return ""
		}
		return vc.RecordIn(string(b))
	}
	files := func(s string) string { // each word of s that is a file
		for _, w := range strings.FieldsFunc(s, func(c rune) bool { return strings.ContainsRune(" \t\n<>|;&()\"'`$", c) }) {
			if n := file(w); n != "" {
				return n
			}
		}
		return ""
	}
	for _, r := range runs {
		rest, editors, ok := writesText(r)
		if !ok {
			continue
		}
		dir, _ := gitFolder("", r.Words) // of git -C
		for _, e := range editors {
			if n := cmp.Or(vc.RecordIn(e), files(e)); n != "" {
				return n
			}
		}
		piped := shell.Program(r.Words[0]) == "git" && slices.Contains(rest, "am")
		for i, w := range rest {
			_, value, _ := strings.Cut(w, "=") // gh api -f body=...
			if n := cmp.Or(vc.RecordIn(w), vc.RecordIn(value)); n != "" {
				return n
			}
			if strings.Contains(w, "$(") || strings.Contains(w, "`") || strings.Contains(w, "<(") { // what a command prints
				if n := files(w); n != "" {
					return n
				}
			}
			before := ""
			if i > 0 {
				before = rest[i-1]
			}
			from, named := messageFile(before, w)
			switch {
			case named && slices.Contains([]string{"-", "/dev/stdin", "/dev/fd/0", "/proc/self/fd/0"}, from):
				piped = true
			case named, piped && !strings.HasPrefix(w, "-"):
				if n := cmp.Or(file(from), file(path.Join(dir, from)), vc.RecordIn(text)); n != "" { // the line can write the file first
					return n
				}
			}
		}
		if piped {
			if n := cmp.Or(vc.RecordIn(text), files(text)); n != "" { // a here-document, the text of a printf, or a file
				return n
			}
		}
	}
	return ""
}

// writesText gives the words of a command of git or gh that writes a message of a commit, after the program, and the
// editors that it gets; false for any other command.
func writesText(r shell.Run) (rest, editors []string, ok bool) {
	if len(r.Words) == 0 {
		return nil, nil, false
	}
	for _, n := range []string{"GIT_EDITOR", "GIT_SEQUENCE_EDITOR", "GH_EDITOR", "VISUAL", "EDITOR"} {
		editors = append(editors, r.Vars[n])
	}
	switch shell.Program(r.Words[0]) {
	case "git":
		sub, after, configs := gitSub(r.Words[1:])
		for _, c := range configs {
			if k, v, _ := strings.Cut(c, "="); strings.EqualFold(k, "core.editor") || strings.EqualFold(k, "sequence.editor") {
				editors = append(editors, v)
			}
		}
		return append([]string{sub}, after...), editors, slices.Contains(messages(), sub)
	case "gh":
		rest = r.Words[1:]
		var acts []string
		for _, w := range rest {
			if !strings.HasPrefix(w, "-") {
				acts = append(acts, w)
			}
		}
		return rest, editors, len(acts) > 1 && (acts[0] == "pr" && slices.Contains(pulls(), acts[1]) || acts[0] == "api" && slices.ContainsFunc(acts, writesCommit.MatchString))
	}
	return nil, nil, false
}

// messageFile gives the file that the word w names for a message, with before the word before it: -F x, -Fx, -aF x, --file x,
// --file=x, the same for a template (-t), and what gh has: --body-file, --notes-file, --input and -F body=@x.
func messageFile(before, w string) (file string, ok bool) {
	long := []string{"--file", "--template", "--body-file", "--notes-file", "--input"}
	if m := shortFile.FindStringSubmatch(before); m != nil && m[1] == "" || slices.Contains(long, before) {
		if _, at, field := strings.Cut(w, "=@"); field {
			return at, true
		}
		return w, true
	}
	for _, p := range long {
		if f, ok := strings.CutPrefix(w, p+"="); ok && f != "" {
			return f, true
		}
	}
	if m := shortFile.FindStringSubmatch(w); m != nil && m[1] != "" {
		return m[1], true
	}
	return w, false
}
