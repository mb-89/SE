// Package itemlist answers what the project holds: the items of the trace, one of them with all that hangs on it, and the backlog.
package itemlist

import (
	"errors"
	"fmt"
	"strings"

	"se/internal/checks/worktree"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/items"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// Items gives the nodes of the trace, each with what it rests on (C30). A decision
// has the gate that its front matter names.
func Items(x sio.IO) ([]state.Item, error) {
	t := worktree.NewRun(x)
	g := t.Graph()
	if t.Broken != nil {
		return nil, t.Broken
	}
	var out []state.Item
	for i, n := range g.Nodes {
		it := state.Item{ID: n.ID, Kind: n.Kind, Path: n.Path}
		for _, e := range g.Above[i] {
			if e.Part == "" {
				it.Traces = append(it.Traces, g.Nodes[e.To].ID)
			}
			for _, c := range e.Part {
				it.Traces = append(it.Traces, g.Nodes[e.To].ID+"."+string(c))
			}
		}
		if n.Kind == "decision" {
			b, err := t.Read(n.Path)
			if err != nil {
				return nil, err
			}
			keys, _ := wstate.FrontMatter(b)
			if keys["id"] == n.ID { // the page is the decision itself
				it.Gate = keys["gate"]
			}
		}
		out = append(out, it)
	}
	return out, nil
}

// Clipped gives the IDs of what is in the backlog, and of what hangs on it alone, as trace/current names them; and cut, which
// gives a file without them (items.Without).
func Clipped(x sio.IO) (ids []string, cut func(p string, b []byte) (out []byte, keep bool), err error) {
	t := worktree.NewRun(x)
	g := t.Graph()
	if t.Broken != nil {
		return nil, nil, t.Broken
	}
	needs := t.Needs()
	return g.Clipped, func(p string, b []byte) ([]byte, bool) { return items.Without(p, b, g.Clipped, needs...) }, nil
}

// Backlog gives the items in the backlog that the Markdown files below the folders dirs hold: the front matter of each names
// its id, its title and the reason. A missing folder holds none.
func Backlog(f sio.Files, dirs []string) (out []state.Item, err error) {
	for _, p := range dirs {
		p = strings.TrimSuffix(p, "/")
		if b, err := f.Read(p); err == nil {
			if keys, _ := wstate.FrontMatter(b); strings.HasSuffix(p, ".md") && keys["id"] != "" && keys["state"] == "backlogged" {
				out = append(out, state.Item{ID: keys["id"], Path: p, Title: keys["title"], Reason: keys["reason"]})
			}
			continue
		}
		names, err := f.List(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		below := make([]string, len(names))
		for i, n := range names {
			below[i] = p + "/" + n
		}
		is, err := Backlog(f, below)
		if err != nil {
			return nil, err
		}
		out = append(out, is...)
	}
	return out, nil
}

// Trace is `se trace <id>`: what the item, the code file or the test rests on, and what hangs on it, over every step of
// the chain. A question before a change. The change itself opens the looks (Looks).
func Trace(x sio.IO, args []string) cli.Answer {
	if len(args) != 1 {
		return cli.Refuse(errid.CliUsage, "name one item, code file or test", "se trace <id>")
	}
	t := worktree.NewRun(x)
	g := t.Graph()
	if t.Broken != nil {
		return cli.Fail(errid.ChecksTraceUnread, "cannot read the trace ("+t.Broken.Error()+")", "se trace "+quote.Word(args[0]))
	}
	if g.InBacklog(args[0]) {
		says := args[0] + " is in the backlog, and out of the trace"
		if with := g.Hangs[args[0]]; len(with) > 0 {
			says += "; with it: " + strings.Join(with, ", ")
		}
		return cli.Result(says)
	}
	i, part, near := g.Named(args[0])
	if i < 0 {
		if len(near) == 0 {
			return cli.Refuse(errid.ChecksTraceUnknown, "nothing has the ID "+args[0], fmt.Sprintf("give the item its ID: a line of its own (- %[1]s: <text>), or the front matter of a Markdown file (id: %[1]s)", args[0]))
		}
		var words []string
		for _, n := range near {
			words = append(words, quote.Word(n))
		}
		return cli.Refuse(errid.ChecksTraceUnknown, "nothing has the ID "+args[0], "se trace "+strings.Join(words, " or se trace "))
	}
	if n := g.Nodes[i]; part != "" {
		if _, ok := n.Facet(part); !ok {
			return cli.Refuse(errid.ChecksTraceUnknown, n.ID+" has no facet "+part, "se trace "+quote.Word(n.ID))
		}
	}
	return cli.Result(g.Tell(i, part))
}

// Defined gives what the text of the page p defines, as the review of a late change compares it (F37.e).
func Defined(p, text string) []state.Definition {
	var out []state.Definition
	for _, d := range items.Definitions(p, []byte(text)) {
		out = append(out, state.Definition{ID: d.ID, Kind: d.Kind, Text: d.Text, Own: d.Own})
	}
	return out
}
