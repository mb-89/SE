package cli_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// The tests of RG1.7: every text input of a shell command takes @<file> or - (stdin) (DEC-U28).

// disk gives a ReadFile over the files.
func disk(files map[string]string) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		if s, ok := files[p]; ok {
			return []byte(s), nil
		}
		return nil, errors.New("no such file " + p)
	}
}

// longText is a text with quotes, a dollar and line breaks: what breaks a quoted shell argument.
const longText = "line one with \"quotes\" and $HOME\nline two; `ticks`"

// fileInput reports whether an input takes a file or stdin: text with no values.
func fileInput(in resolve.Input) bool { return in.Type == "text" && len(in.Values) == 0 }

// wordsFor gives the words of a command line that give the input the word w and every other required input x.
func wordsFor(tl resolve.Tool, target resolve.Input, w string) []string {
	var flags, pos []string
	for _, in := range tl.Inputs {
		v := "x"
		switch {
		case in.Name == target.Name:
			v = w
		case !in.Required:
			continue
		case len(in.Values) > 0:
			v = in.Values[0]
		case in.Type == "int" || in.Type == "number":
			v = "1"
		}
		if in.Positional {
			pos = append(pos, v)
		} else {
			flags = append(flags, "--"+in.Name, v)
		}
	}
	return append(pos, flags...)
}

// I1 (card, DEC-U28): each text input of each shell command takes @<file> and -.
func TestEveryTextInputTakesAFileAndStdin(t *testing.T) {
	n := 0
	for _, tl := range tools(t).In(resolve.PlaceShell) {
		for _, in := range tl.Inputs {
			if !fileInput(in) {
				continue
			}
			n++
			key := strings.ReplaceAll(in.Name, "-", "_")
			src := cli.Input{ReadFile: disk(map[string]string{"long.md": longText + "\n"})}
			args, _, err := src.Parse(tl, wordsFor(tl, in, "@long.md"))
			if err != nil || args[key] != longText {
				t.Errorf("se %s, %s from @long.md: %v %v", tl.Name, in.Name, args[key], err)
			}
			src = cli.Input{Stdin: strings.NewReader(longText + "\n")}
			args, _, err = src.Parse(tl, wordsFor(tl, in, "-"))
			if err != nil || args[key] != longText {
				t.Errorf("se %s, %s from -: %v %v", tl.Name, in.Name, args[key], err)
			}
		}
	}
	if n == 0 {
		t.Fatal("no shell command has a text input")
	}
}

// I2: the rules of the words.
func TestFileAndStdinRules(t *testing.T) {
	reg := tools(t)
	note, _ := reg.Get("note")
	set, _ := reg.Get("cfg set")
	src := cli.Input{Stdin: strings.NewReader("a\r\n\r\n"), ReadFile: disk(map[string]string{"f": "b\n\n"})}
	for _, c := range []struct {
		tool  resolve.Tool
		words []string
		key   string
		want  any
	}{
		{note, []string{"@f"}, "text", "b\n"},                   // one line break goes, the next stays
		{note, []string{"@@f"}, "text", "@f"},                   // @@ is a literal @
		{note, []string{"see", "@f"}, "text", "see @f"},         // a word among words stays text
		{set, []string{"k", "v", "--why", "-"}, "why", "a\r\n"}, // stdin, one \r\n goes
		{set, []string{"k", "v", "--scope", "session"}, "scope", "session"},
	} {
		args, _, err := src.Parse(c.tool, c.words)
		if err != nil || args[c.key] != c.want {
			t.Errorf("se %s %s: %q %v; want %q", c.tool.Name, strings.Join(c.words, " "), args[c.key], err, c.want)
		}
	}
	for _, c := range []struct {
		name  string
		src   cli.Input
		tool  resolve.Tool
		words []string
		cause string
	}{
		{"two -", cli.Input{Stdin: strings.NewReader("a")}, set, []string{"-", "v", "--why", "-"}, "stdin"},
		{"no stdin", cli.Input{}, note, []string{"-"}, "stdin"},
		{"no file", cli.Input{ReadFile: disk(nil)}, note, []string{"@gone.md"}, "gone.md"},
		{"no disk", cli.Input{}, note, []string{"@gone.md"}, "gone.md"},
	} {
		_, _, err := c.src.Parse(c.tool, c.words)
		if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, c.cause) {
			t.Errorf("%s: the cause %q does not name %s", c.name, r.Cause, c.cause)
		}
	}
}

// I3: the shell sends the text of the file, and of stdin.
func TestShellSendsTheFileText(t *testing.T) {
	for _, w := range []string{"@note.md", "-"} {
		h := hubkit.New(t, "shell")
		reply, _ := sample(t, "answer")
		h.Script(hubkit.Call{Name: "notes/add", Reply: reply})
		l := cli.Line{Tools: tools(t), Hub: h.Hub(),
			Stdin: strings.NewReader(longText + "\n"), ReadFile: disk(map[string]string{"note.md": longText + "\n"})}
		code, out, errs := run(l, "note", w)
		h.Done()
		var sent msg.Request
		if code != 0 || len(h.Made()) != 1 || json.Unmarshal(h.Made()[0].Ask, &sent) != nil || sent.Args["text"] != longText {
			t.Errorf("se note %s: %d %q %q; want notes/add with the text", w, code, out, errs)
		}
	}
}

// I4: the help of a command with a text input names @<file> and -; the help of one without does not.
func TestHelpNamesTheRoute(t *testing.T) {
	reg := tools(t)
	note, _ := reg.Get("note")
	if h := cli.Help(note); !strings.Contains(h, "@<file>") || !strings.Contains(h, "- (stdin)") {
		t.Errorf("se note -h:\n%s\nwant the route @<file> or -", h)
	}
	i := slices.IndexFunc(reg.In(resolve.PlaceShell), func(tl resolve.Tool) bool { return !slices.ContainsFunc(tl.Inputs, fileInput) })
	if i < 0 {
		t.Fatal("every shell command has a text input")
	}
	other := reg.In(resolve.PlaceShell)[i]
	if h := cli.Help(other); strings.Contains(h, "@<file>") {
		t.Errorf("se %s -h names @<file>, and it has no text input", other.Name)
	}
}

// PG2.2: a command takes the file that an input names from the folder where it runs, and no other input.
func TestAFileInputIsFromTheFolder(t *testing.T) {
	form := resolve.Tool{Command: resolve.Command{Name: "form", Inputs: []resolve.Input{
		{Name: "file", Type: "text", Positional: true, Required: true, Path: true}, {Name: "to", Type: "text", Path: true}, {Name: "note", Type: "text"}}}}
	src := cli.Input{Path: func(p string) string { return "docs/" + p }}
	got, _, err := src.Parse(form, []string{"back.html", "--note", "x"})
	if err != nil || got["file"] != "docs/back.html" || got["note"] != "x" || got["to"] != nil {
		t.Errorf("%v %v", got, err)
	}
}
