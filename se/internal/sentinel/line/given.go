package line

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/sentinel/shell"
)

// This file reads what a command gets of the line around it: on its standard input, and from a substitution in its words. The sentinel
// reads a text that stands in the line, and the files that a cat hands on. Any other program can give anything.

// sender is in each line that can send a text: any other needs no such reading.
var sender = regexp.MustCompile(`gh|curl|wget|node`)

// blind reads no substitution.
func blind(string) string { return unknown }

// Given is such an input: the texts and the files that it is made of. Unread says that there is more, which nobody can read before
// the line runs.
type Given struct {
	Texts  []string
	Files  []string // as targets are given
	Unread bool
}

func (g Given) and(o Given) Given {
	return Given{slices.Concat(g.Texts, o.Texts), slices.Concat(g.Files, o.Files), g.Unread || o.Unread}
}

// hole stands around the number of a substitution in a word: Ran.Text puts what it gives there.
const hole = "\x02"

// text gives a text of the line: one with a part that the sentinel cannot read is Unread too.
func text(s string) Given {
	return Given{Texts: []string{s}, Unread: !isKnown(s)}
}

// input gives what the command c reads on its standard input, pipe being the output of the command before it.
func (rd *Reading) input(c shell.Simple, pipe Given, vars map[string]string, dir string, depth int) Given {
	lookup := func(n string) (string, bool) { v, ok := vars[n]; return v, ok }
	if len(c.In) == 0 {
		if c.Piped {
			return pipe
		}
		return Given{Unread: true} // what the shell itself was given
	}
	switch in := c.In[len(c.In)-1]; {
	case in.Doc && in.Plain:
		return text(in.Body)
	case in.Doc: // a quote says nothing in it, so each one stands for itself
		v, _ := rd.value(`"`+strings.ReplaceAll(in.Body, `"`, `\"`)+`"`, lookup, blind)
		return text(v)
	case in.File != "":
		return rd.file(in.File, vars, dir)
	default:
		return rd.word(in.Text, vars, dir, depth)
	}
}

// file gives the file that the raw word w names.
func (rd *Reading) file(w string, vars map[string]string, dir string) Given {
	f, ok := rd.value(w, func(n string) (string, bool) { v, ok := vars[n]; return v, ok }, blind)
	if !ok || dir == unknownDir && !isAbs(f) {
		return Given{Unread: true}
	}
	return Given{Files: []string{join(dir, f)}}
}

// word gives the raw word w with what its substitutions give.
func (rd *Reading) word(w string, vars map[string]string, dir string, depth int) Given {
	var r Ran
	return r.Text(r.fill(rd, w, vars, dir, depth))
}

// fill gives the value of the raw word w with a hole for each substitution that the sentinel can read.
func (r *Ran) fill(rd *Reading, w string, vars map[string]string, dir string, depth int) string {
	v, _ := rd.value(w, func(n string) (string, bool) { v, ok := vars[n]; return v, ok }, func(raw string) string {
		if strings.HasPrefix(raw, "$((") && strings.HasSuffix(raw, "))") {
			return "0" // a number
		}
		in := shell.Substitutions(raw)
		if len(in) != 1 || depth >= maxDepth {
			return unknown
		}
		cmds, err := shell.Split(in[0], false)
		if err != nil || len(cmds) == 0 {
			return unknown
		}
		var pipe Given
		for i, c := range cmds { // one command, or a pipe of them
			if c.Sub != 0 || i > 0 && !c.Piped {
				return unknown
			}
			var args []string
			for _, w := range c.Words {
				v, _ := rd.value(w, func(n string) (string, bool) { v, ok := vars[n]; return v, ok }, blind)
				args = append(args, v)
			}
			pipe = rd.given(args, rd.input(c, pipe, vars, dir, depth+1), dir)
		}
		if pipe.Unread {
			return unknown
		}
		r.holes = append(r.holes, pipe)
		return hole + strconv.Itoa(len(r.holes)-1) + hole
	})
	return v
}

// filled gives r with the words of its command where a substitution stands in them: args are all its words, with those that the
// sentinel took off, such as env.
func (r Ran) filled(rd *Reading, c shell.Simple, words, args []string, vars map[string]string, dir string, depth int) Ran {
	if len(words) != len(args) || !slices.ContainsFunc(words, func(w string) bool { return len(shell.Substitutions(w)) > 0 }) {
		return r
	}
	for _, w := range words[max(0, len(words)-len(r.Args)):] {
		r.said = append(r.said, r.fill(rd, w, vars, dir, depth))
	}
	if len(r.said) != len(r.Args) {
		r.said = nil
	}
	return r
}

// Text gives what the word s of the command sends.
func (r Ran) Text(s string) Given {
	parts := strings.Split(s, hole)
	var out Given
	var b strings.Builder
	for i, p := range parts {
		if i%2 == 0 {
			b.WriteString(p)
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n >= len(r.holes) || i == len(parts)-1 {
			out.Unread = true
			continue
		}
		g := r.holes[n]
		b.WriteString(strings.TrimRight(strings.Join(g.Texts, "\n"), "\n"))
		out.Files, out.Unread = append(out.Files, g.Files...), out.Unread || g.Unread
	}
	out.Texts, out.Unread = []string{b.String()}, out.Unread || !isKnown(b.String())
	return out
}

// Wrote says whether the line changes the text of the file at p before the command runs, or can do so in a folder above it. abs makes a
// path of the line an absolute one.
func (r Ran) Wrote(p string, abs func(string) string) bool {
	p = clean(abs(p))
	return slices.ContainsFunc(r.wrote, func(w string) bool { w = clean(abs(w)); return w == p || strings.HasPrefix(p, w+"/") })
}

// given gives the output of the command args, whose standard input is in, and counts its text.
func (rd *Reading) given(args []string, in Given, dir string) Given {
	out := output(args, in, dir)
	for _, t := range out.Texts {
		rd.left -= len(t)
	}
	return out
}

// output gives the output of the command args, whose standard input is in.
func output(args []string, in Given, dir string) Given {
	if len(args) == 0 {
		return in // $(< file)
	}
	rest := args[1:]
	switch shell.Program(args[0]) {
	case "cat":
		var out Given
		files := 0
		for _, f := range rest {
			switch {
			case f == "-":
				out = out.and(in)
			case strings.HasPrefix(f, "-"):
				continue
			case !isKnown(f) || strings.ContainsAny(f, "*?[{") || dir == unknownDir && !isAbs(f):
				out.Unread = true
			default:
				out.Files = append(out.Files, join(dir, f))
			}
			files++
		}
		if files == 0 {
			return in
		}
		return out
	case "echo":
		for len(rest) > 0 && strings.HasPrefix(rest[0], "-") && strings.Trim(rest[0][1:], "neE") == "" {
			rest = rest[1:]
		}
		return text(breaks.Replace(strings.Join(rest, " ")))
	case "printf":
		if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
			return Given{Unread: true}
		}
		var out strings.Builder
		values := rest[1:]
		for i, p := range strings.Split(rest[0], "%") {
			switch {
			case i == 0:
			case strings.HasPrefix(p, "s"), strings.HasPrefix(p, "b"):
				if p = p[1:]; len(values) > 0 {
					p, values = values[0]+p, values[1:]
				}
			default: // a number, or a form that nobody needs in a text
				return Given{Unread: true}
			}
			out.WriteString(p)
		}
		return text(breaks.Replace(out.String() + strings.Join(values, " "))) // the shell takes the form again for the rest
	}
	return Given{Unread: true}
}

// breaks reads the escapes of echo and printf that part words.
var breaks = strings.NewReplacer(`\n`, "\n", `\t`, "\t", `\r`, "\r")
