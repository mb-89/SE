package line

import (
	"regexp"
	"slices"
	"strings"

	"se/internal/process/guards/shell"
)

// records gives the names of the lines that SE writes into a commit and reads there. Any other SE-word: is a text.
func records() []string {
	return []string{"SE-Blessed", "SE-Chat-Setting", "SE-Fits", "SE-Fits-By", "SE-Fits-Issue", "SE-Inputs", "SE-Issue", "SE-Looks-From",
		"SE-Output", "SE-Push-Dev", "SE-Reason", "SE-Record", "SE-Review", "SE-Setting", "SE-Step", "SE-Tests", "SE-Version"}
}

// messages gives the commands of Git that write a message.
func messages() []string {
	return []string{"commit", "commit-tree", "merge", "revert", "cherry-pick", "rebase", "am", "pull", "tag", "notes"}
}

// byHand is the trailer that a person or an agent writes: the decision of a retro that a commit builds.
const byHand = "SE-Decision"

// judge finds records in the texts of a line.
type judge struct {
	line  *regexp.Regexp // a line that Git reads as a trailer
	loose *regexp.Regexp // the same in a command that writes a text: a quote can stand before it, and a line break be written as \n
	whole *regexp.Regexp // the value of --trailer
	read  func(p string) ([]byte, error)
}

func judgeOf(read func(p string) ([]byte, error)) judge {
	name := "(" + strings.Join(records(), "|") + `)[ \t]*`
	return judge{regexp.MustCompile(`(?m)^[ \t]*` + name + ":"), regexp.MustCompile("(?m)(?:^|\\\\n|[\"'(])[ \\t]*" + name + ":"), regexp.MustCompile(`^[ \t]*` + name + "[:=]"), read}
}

func named(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

// message judges a whole message. Its first line is the subject, which Git never reads as a trailer.
func (j judge) message(s string) string {
	_, body, _ := strings.Cut(strings.TrimLeft(s, " \t\r\n"), "\n")
	return named(j.line, body)
}

func (j judge) file(p string) string {
	if p == "" || j.read == nil {
		return ""
	}
	b, err := j.read(p)
	if err != nil {
		return ""
	}
	return j.message(string(b))
}

// written judges a message that the line makes itself: by its here-documents, by the text of its commands, and by the files
// that it names.
func (j judge) written(text string) string {
	docs, rest := hereDocs(text)
	for _, d := range docs {
		if n := j.message(d); n != "" {
			return n
		}
	}
	if n := named(j.loose, rest); n != "" {
		return n
	}
	for _, w := range strings.FieldsFunc(rest, func(c rune) bool { return strings.ContainsRune(" \t\n<>|;&()\"'`$", c) }) {
		if n := j.file(w); n != "" {
			return n
		}
	}
	return ""
}

// hereDocs cuts the here-documents out of a line of bash.
func hereDocs(text string) (docs []string, rest string) {
	open := regexp.MustCompile(`<<-?[ \t]*["'\\]?(\w+)`)
	var out, doc []string
	end := ""
	for _, l := range strings.Split(text, "\n") {
		if end != "" {
			if strings.TrimSpace(l) == end {
				docs, doc, end = append(docs, strings.Join(doc, "\n")), nil, ""
			} else {
				doc = append(doc, l)
			}
			continue
		}
		out = append(out, l)
		if m := open.FindStringSubmatch(l); m != nil {
			end = m[1]
		}
	}
	if end != "" {
		docs = append(docs, strings.Join(doc, "\n"))
	}
	return docs, strings.Join(out, "\n")
}

// writes says whether the line writes the file p itself, so that nobody can read it yet.
func writes(text, p string) bool {
	return regexp.MustCompile("(?i)(?:>|\\btee(?:[ \\t]+-a)?|\\b(?:Set-Content|Add-Content|Out-File)(?:[ \\t]+-\\w+)?)[ \\t]*[\"']?" + regexp.QuoteMeta(p)).MatchString(text)
}

// Record gives the name of the record of SE (SE-Fits, SE-Blessed, SE-Step) that a command of the line writes into the message
// of a commit by hand, or "". SE reads such a line as its own word, or as the yes of the person. A message that the line makes
// itself is judged by the text of the line. What a program makes that the line only calls stays unknown, and passes.
func Record(runs []shell.Run, text string, read func(p string) ([]byte, error)) string {
	if !strings.Contains(text, "git") { // most lines
		return ""
	}
	j := judgeOf(read)
	for _, r := range runs {
		if len(r.Words) == 0 || shell.Program(r.Words[0]) != "git" {
			continue
		}
		sub, rest, _ := gitSub(r.Words[1:])
		if !slices.Contains(messages(), sub) {
			continue
		}
		made := sub == "am" // the line makes the message: it comes on standard input, from a file that the line writes, or from a command
		texts := 0
		for i, w := range rest {
			before := ""
			if i > 0 {
				before = rest[i-1]
			}
			if v, ok := valueOf(before, w, "--trailer", ""); ok {
				if n := named(j.whole, v); n != "" {
					return n
				}
				continue
			}
			if v, ok := valueOf(before, w, "--message", "m"); ok {
				if texts++; texts > 1 {
					v = "\n" + v
					if n := named(j.line, v); n != "" {
						return n
					}
				} else if n := j.message(v); n != "" {
					return n
				}
				made = made || strings.Contains(v, "$(") || strings.Contains(v, "`")
				continue
			}
			f, ok := valueOf(before, w, "--file", "F")
			if !ok {
				f, ok = valueOf(before, w, "--template", "t")
			}
			switch {
			case ok && (f == "-" || f == "/dev/stdin" || writes(text, f)):
				made = true
			case ok, sub == "am" && !strings.HasPrefix(w, "-"):
				if !ok {
					f = w
				}
				if n := j.file(f); n != "" {
					return n
				}
			}
		}
		if made {
			if n := j.written(text); n != "" {
				return n
			}
		}
	}
	return ""
}

// valueOf gives the value of an option that the word w holds, with before the word before it: --file x, --file=x, and with a
// letter -F x and -Fx, also behind other letters (-am x).
func valueOf(before, w, long, letter string) (string, bool) {
	if v, ok := strings.CutPrefix(w, long+"="); ok {
		return v, true
	}
	if before == long {
		return w, true
	}
	if letter == "" {
		return "", false
	}
	short := func(s string) (string, bool) { // -am gives "" and true
		if len(s) < 2 || s[0] != '-' || s[1] == '-' {
			return "", false
		}
		i := strings.Index(s, letter)
		if i < 0 || strings.ContainsFunc(s[1:i], func(c rune) bool { return c < 'a' || c > 'z' }) {
			return "", false
		}
		return s[i+1:], true
	}
	if v, ok := short(before); ok && v == "" {
		return w, true
	}
	v, ok := short(w)
	return v, ok && v != ""
}
