package retro

import (
	"cmp"
	"path"
	"slices"
	"strings"
)

// Script is one ad hoc script (F22.i): one that came into the repository since the last retro, or one that a session ran again and
// again. It has its place, the work that ran it, whether its output stands beside it, and how often the sessions ran it.
type Script struct {
	Path   string
	Work   []string // the folders of docs/scripts that hold a script of this name: the branches, or the days
	Output bool
	Runs   int // in the logs since the last retro
}

// Ran gives the scripts that the chats ran, each path as the call named it, with how often. Code in the call itself is no script.
func Ran(chats []Chat) map[string]int {
	out := map[string]int{}
	for _, c := range chats {
		for _, k := range c.Calls {
			if p := script(strings.Fields(k.Text)); p != "" && k.Refused == "" {
				out[p]++
			}
		}
	}
	return out
}

// script gives the script that the words of a command run: the program itself, or the first file that an interpreter gets.
func script(w []string) string {
	if len(w) == 0 {
		return ""
	}
	if IsScript(w[0]) {
		return strings.ReplaceAll(w[0], `\`, "/")
	}
	if !slices.Contains([]string{"sh", "bash", "zsh", "python", "python3", "py", "node", "ruby", "perl", "pwsh", "powershell"}, strings.TrimSuffix(w[0], ".exe")) {
		return ""
	}
	for _, a := range w[1:] {
		switch {
		case a == "-File" || a == "-file":
		case strings.HasPrefix(a, "-c") || a == "-e" || a == "-m" || a == "-" || strings.HasPrefix(a, "-C") || strings.HasPrefix(a, "-E"):
			return "" // code, or a module
		case strings.HasPrefix(a, "-"):
		case IsScript(a):
			return path.Clean(strings.ReplaceAll(a, `\`, "/"))
		default:
			return ""
		}
	}
	return ""
}

// IsScript says whether the ending of the file name p is that of a script.
func IsScript(p string) bool {
	return slices.Contains(strings.Fields(".py .sh .bash .zsh .ps1 .js .mjs .cjs .ts .rb .pl .php .lua .go .r .jl .sql .awk .jq .bat .cmd"),
		strings.ToLower(path.Ext(strings.ReplaceAll(p, `\`, "/"))))
}

// Disposition is what becomes of a script, once the person says yes.
type Disposition string

const (
	Promote Disposition = "promote" // it becomes a tool
	Freeze  Disposition = "freeze"  // it stays as it is, as evidence
	Drop    Disposition = "drop"    // it leaves the repository
)

// Disposed is a script with the one disposition that the retro proposes, and why.
type Disposed struct {
	Script
	Disposition Disposition
	Reason      string
}

// Dispositions proposes exactly one disposition for each script, sorted by path. The first rule that fits holds: what several
// pieces of work ran, or one ran again and again, is worth a tool; a script with its output is evidence; one with no output proves
// nothing.
func Dispositions(scripts []Script) []Disposed {
	var out []Disposed
	for _, s := range scripts {
		d := Disposed{s, Drop, "it kept no output, so it is no evidence"}
		switch {
		case len(s.Work) > 1:
			d.Disposition, d.Reason = Promote, count(len(s.Work), "piece", "pieces")+" of work ran it: "+strings.Join(s.Work, ", ")
		case s.Runs >= RepeatMin:
			d.Disposition, d.Reason = Promote, "it ran "+count(s.Runs, "time", "times")
		case s.Output:
			d.Disposition, d.Reason = Freeze, "one piece of work ran it, and its output is beside it"
		}
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b Disposed) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

const onYes = "on your yes, "

// action is what the yes of the person does with the script.
func (d Disposed) action() string {
	return onYes + string(d.Disposition) + " it: " + map[Disposition]string{
		Promote: "build one tool for it, then remove the script",
		Freeze:  "leave it as it is, and change it no more",
		Drop:    code("git rm " + d.Path),
	}[d.Disposition]
}

// finding gives the script as a finding of the report.
func (d Disposed) finding() Finding { return plan(code(d.Path), d.Reason, d.action()) }

// moving gives the scripts that a yes of the person changes: one that stays as it is asks nobody.
func moving(scripts []Script) []Finding {
	return Each(Those(Dispositions(scripts), func(d Disposed) bool { return d.Disposition != Freeze }), Disposed.finding)
}
