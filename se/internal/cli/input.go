package cli

import (
	"io"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/resolve"
)

// Input is where the long text of a command comes from (RG1.7, DEC-U28): the word @<path> gives a file's text, the
// word - gives standard input, and @@... is the text @.... No long text then goes through a quoted shell argument.
type Input struct {
	// Stdin is the command's standard input; nil: none.
	Stdin io.Reader
	// ReadFile reads a file at the path the command gives (the files door, from the working folder). nil: none.
	ReadFile func(path string) ([]byte, error)
	// Path gives a file that the command names, from the folder where it runs, as the project knows it. nil: as it is.
	Path func(path string) string

	read bool // stdin was read: it gives its text once
}

// Parse is ParseCorrected that also reads @<path> and - (RG1.7).
func (s Input) Parse(t resolve.Tool, words []string) (map[string]any, []resolve.Correction, error) {
	return parse(t, words, &s)
}

// takesText says whether an input takes its text from a file or stdin: a text with no values (F1).
func takesText(in resolve.Input) bool { return in.Type == "text" && len(in.Values) == 0 }

// text gives the text of the word of a text input: the file's text for @<path>, stdin's for -, @... for @@...,
// else the word. One trailing line break goes (F2). label names the input in a refusal.
func (s *Input) text(label, word string) (string, error) {
	route := "give the text as a word, @<file> for a file's text, or - for standard input"
	switch {
	case s == nil:
		return word, nil
	case strings.HasPrefix(word, "@@"):
		return word[1:], nil
	case word == "-":
		if s.Stdin == nil || s.read {
			cause := label + " - reads standard input (stdin), and this command has none"
			if s.read {
				cause = label + " - reads standard input (stdin), which another input of this command read already"
			}
			return "", msg.Refuse(errid.CliInputTwice, cause, "one input of a command reads standard input",
				route)
		}
		s.read = true
		b, err := io.ReadAll(s.Stdin)
		if err != nil {
			return "", msg.Refuse(errid.CliInputUnreadable, label+" - cannot read standard input: "+err.Error(),
				"standard input that can be read", route)
		}
		return chomp(string(b)), nil
	case strings.HasPrefix(word, "@") && len(word) > 1:
		path := word[1:]
		if s.ReadFile == nil {
			return "", msg.Refuse(errid.CliInputUnreadable, label+" "+word+": no file can be read in this run",
				"se reads the file "+path, "run it from the se binary, or "+route)
		}
		b, err := s.ReadFile(path)
		if err != nil {
			return "", msg.Refuse(errid.CliInputUnreadable, label+" "+word+": cannot read the file "+path+": "+err.Error(),
				"a file that se can read, from the working folder", "check the path; or "+route)
		}
		return chomp(string(b)), nil
	}
	return word, nil
}

// chomp drops one trailing line break (\n or \r\n).
func chomp(s string) string {
	if strings.HasSuffix(s, "\r\n") {
		return s[:len(s)-2]
	}
	return strings.TrimSuffix(s, "\n")
}
