package line

import (
	"regexp"
	"strings"
)

// The programs that change a file which they name (C04 error 3), beside sed. The guard reads what the command says: its files and its
// options. It reads no code: what a script file does, a patch that names its files itself (git apply, patch < a.diff), and the code that
// python or node gets on its input. Code in quotes on the line has a rule of its own (shell.inline-code).

// changed gives the files that the command c of the program writes.
func changed(prog string, c command) []string {
	switch prog {
	case "perl", "ruby":
		if !c.has("i") {
			return nil
		}
		files := scripted(c, "e", "E")
		if prog == "ruby" { // -E is an encoding there, and -C the folder
			return below(c.last("C"), scripted(c, "e"))
		}
		return files
	case "awk", "gawk", "mawk", "nawk":
		return awk(c)
	case "ed":
		return c.plain
	case "ex", "vi", "vim", "nvim":
		return editor(c)
	case "patch":
		return patch(c)
	case "yq":
		if !c.has("i", "inplace", "in-place") {
			return nil
		}
		plain := c.plain
		if len(plain) > 0 && oneOf("e eval ea eval-all", plain[0]) {
			plain = plain[1:]
		}
		return command{opts: c.opts, plain: plain}.behind(!c.has("from-file", "expression") && len(plain) > 1)
	case "dos2unix", "unix2dos":
		switch {
		case c.has("i", "info", "O", "to-stdout"):
			return nil
		case c.has("n", "newfile"): // pairs: a file, and the new one
			var out []string
			for i := 1; i < len(c.plain); i += 2 {
				out = append(out, c.plain[i])
			}
			return out
		}
	}
	return c.plain // sponge too
}

// scripted gives the plain words behind the script: the first is the script, unless an option gives it.
func scripted(c command, options ...string) []string { return c.behind(!c.has(options...)) }

// behind gives the plain words, without the first one when it is none of the files.
func (c command) behind(first bool) []string {
	if first && len(c.plain) > 0 {
		return c.plain[1:]
	}
	return c.plain
}

// below gives the files as named from the folder dir, "" for the command's own.
func below(dir string, files []string) []string {
	if dir == "" {
		return files
	}
	var out []string
	for _, f := range files {
		out = append(out, join(dir, f))
	}
	return out
}

// awkWrite is a print of awk into a file with a name of its own. A > that compares two values stands in no print.
var awkWrite = regexp.MustCompile(`\bprintf?\b(?:"(?:\\.|[^"\\])*"|[^;{}\n"])*?>>?\s*"([^"]+)"`)

// awk gives the files that awk changes in place (its library inplace), and those that its program prints into.
func awk(c command) []string {
	var out []string
	files := scripted(c, "f", "file", "e", "source", "E", "exec")
	for _, l := range c.values("i", "include") {
		if l = l[strings.LastIndex(l, "/")+1:]; l == "inplace" || l == "inplace.awk" {
			out = append(out, files...)
		}
	}
	programs := c.values("e", "source")
	if len(files) < len(c.plain) {
		programs = append(programs, c.plain[0])
	}
	for _, p := range programs {
		for _, m := range awkWrite.FindAllStringSubmatch(p, -1) {
			if !quiet(m[1]) {
				out = append(out, m[1])
			}
		}
	}
	return out
}

// exWrite is a command of ex that writes a file of another name.
var exWrite = regexp.MustCompile(`(?:^|[|:])\s*(?:w|wri|write|sav|saveas)!?\s+(?:>>\s*)?([^|!\s]+)`)

// editor gives the files that ex or vim has open to change them, and those that its commands write: -c and +. With -R it only reads its files.
func editor(c command) []string {
	var out []string
	commands := c.values("c", "cmd")
	for _, p := range c.plain {
		if cmd, ok := strings.CutPrefix(p, "+"); ok {
			commands = append(commands, cmd)
		} else if !c.has("R", "M") {
			out = append(out, p)
		}
	}
	for _, cmd := range commands {
		for _, m := range exWrite.FindAllStringSubmatch(cmd, -1) {
			out = append(out, m[1])
		}
	}
	return out
}

// patch gives the file that patch changes, when the command names it: the first plain word, or -o. The second one is the patch.
func patch(c command) []string {
	if c.has("dry-run", "C", "check") {
		return nil
	}
	files := c.values("o", "output")
	if len(files) == 0 && len(c.plain) > 0 {
		files = c.plain[:1]
	}
	return below(c.last("d", "directory"), files)
}
