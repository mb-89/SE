package state

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	wstate "se/internal/work/state"
)

const (
	changesDir   = "docs/changes"
	changeFormat = "change/1"
)

// Item is one item of the trace data (C30): its id, kind, gate (a decision only), file and the ids it traces to.
type Item struct {
	ID, Kind, Gate, Path string
	Traces               []string
}

// Items reads the trace data of the files below the folders dirs (E6, C30).
type Items func(f sio.Files, dirs []string) ([]Item, error)

// changeRequest is one file of docs/changes/ (change/1): front matter, then the idea in the person's words.
type changeRequest struct {
	ID, Enters, State, Reason string
	Changes                   []string
	Idea                      string
}

func (c changeRequest) path() string { return changesDir + "/" + c.ID + ".md" }

func (c changeRequest) text() []byte {
	reason := ""
	if c.Reason != "" {
		reason = "reason: " + c.Reason + "\n"
	}
	return fmt.Appendf(nil, "---\nformat: %s\nid: %s\nenters: %s\nchanges: [%s]\nstate: %s\n%s---\n\n%s\n",
		changeFormat, c.ID, c.Enters, strings.Join(c.Changes, ", "), c.State, reason, c.Idea)
}

// Change is `se change add|suspects|gates|drop` (C34): it keeps an idea for an earlier step as a change request,
// and names what the change makes suspect and the review each gate it crosses needs, from the traces (C30).
func Change(x sio.IO, args []string, items Items) cli.Answer {
	use := `se change add "<idea>" --enters <step> | suspects <CR> | gates <CR> | drop <CR> --reason "<why>"`
	if Mode(x) != "SE" {
		return Foreign(x, "SE keeps no change requests here", "")
	}
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return unreadable(err, "check "+ModelPath)
	}
	switch {
	case len(args) == 4 && args[0] == "add" && args[2] == "--enters" && strings.TrimSpace(args[1]) != "":
		return add(x, model, args[1], args[3])
	case len(args) == 4 && args[0] == "drop" && args[2] == "--reason" && strings.TrimSpace(args[3]) != "":
		return drop(x, args[1], args[3])
	case len(args) == 2 && (args[0] == "suspects" || args[0] == "gates"):
		c, _, a, ok := readChange(x.Files, args[1])
		if !ok {
			return a
		}
		i := slices.IndexFunc(model, func(s Step) bool { return s.ID == c.Enters })
		if i < 0 {
			return cli.Refuse(errid.StateStepUnknown, c.ID+" enters at "+c.Enters+", no step of the process model", "set enters in "+c.path()+" to a step id")
		}
		var dirs []string
		for _, s := range model {
			dirs = append(dirs, s.Owns...)
		}
		all, err := items(wstate.InGit(x.VCS, x.Files), dirs)
		if err != nil {
			return cli.Fail(errid.StateRead, "cannot read the trace data ("+err.Error()+")", "run se change "+args[0]+" "+c.ID+" again")
		}
		later := model[i+1:]
		rework, check := suspects(c.Changes, all)
		if args[0] == "suspects" {
			return cli.Result(suspectLines(later, rework, check, all))
		}
		return cli.Result(gateLines(later, c, rework, check, all))
	}
	if len(args) == 1 && !strings.HasPrefix(args[0], "-") { // a plain idea: the add command with it, at the next step
		enters := "<step>"
		if st, err := ReadStatus(x); err == nil && st.Next != nil {
			enters = st.Next.ID
		}
		return cli.Refuse(errid.CliUsage, "se change takes add, suspects, gates or drop", "se change add "+strconv.Quote(args[0])+" --enters "+enters)
	}
	return cli.Refuse(errid.CliUsage, "se change takes add, suspects, gates or drop", use)
}

// add writes a new change request, state open, with the next free number (C34 use 4). It commits nothing: the
// open step stays open.
func add(x sio.IO, model []Step, idea, enters string) cli.Answer {
	if _, ok := findStep(model, enters); !ok {
		return noStep(model, enters)
	}
	names, err := x.Files.List(changesDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail(errid.StateRead, "cannot read "+changesDir+" ("+err.Error()+")", "run se change add again")
	}
	n := 0
	for _, name := range names {
		if k, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(name, "CR-"), ".md")); err == nil && k > n {
			n = k
		}
	}
	c := changeRequest{ID: fmt.Sprintf("CR-%d", n+1), Enters: enters, State: "open", Changes: []string{}, Idea: idea}
	if err := keep.Replace(x.Files, c.path(), owner, nil, c.text()); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+c.path()+" ("+err.Error()+")", "run se change add again")
	}
	return cli.Result("kept as change request " + c.ID + " (enters at " + enters + ")")
}

// drop closes a change request with the reason; the file stays (C34 use 5).
func drop(x sio.IO, id, reason string) cli.Answer {
	c, old, a, ok := readChange(x.Files, id)
	if !ok {
		return a
	}
	if c.State == "closed" {
		return cli.Refuse(errid.StateChangeClosed, c.ID+" is closed already", "nothing to do")
	}
	f, _ := keep.Cut(old) // readChange read it
	h, err := keep.Set([]byte(f.Head), [2]string{"state", "closed"}, [2]string{"reason", strings.Join(strings.Fields(reason), " ")})
	if err != nil {
		if l := (keep.Lost{}); errors.As(err, &l) {
			err = l.Below(1)
		}
		return cli.Refuse(errid.StateWrite, "cannot close "+c.path()+" ("+err.Error()+")", "write state: closed and the reason there by hand")
	}
	f.Head = string(h)
	if err := keep.Replace(x.Files, c.path(), owner, old, f.Bytes()); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+c.path()+" ("+err.Error()+")", "run se change drop again")
	}
	return cli.Result("closed " + c.ID)
}

// readChange reads the change request id, with its bytes; else the refusal, with the closest names.
func readChange(f sio.Files, id string) (changeRequest, []byte, cli.Answer, bool) {
	c := changeRequest{ID: id}
	b, err := f.Read(c.path())
	if errors.Is(err, sio.ErrNotFound) {
		names, _ := f.List(changesDir)
		var known []string
		for _, n := range names {
			known = append(known, strings.TrimSuffix(n, ".md"))
		}
		if len(known) == 0 {
			return c, nil, cli.Refuse(errid.StateChangeUnknown, "no change request "+id, `se change add "<idea>" --enters <step> keeps one`), false
		}
		return c, nil, cli.Refuse(errid.StateChangeUnknown, "no change request "+id, "use "+strings.Join(cli.Closest(id, known), " or ")), false
	}
	if err != nil {
		return c, nil, cli.Fail(errid.StateRead, "cannot read "+c.path()+" ("+err.Error()+")", "run the command again"), false
	}
	keys, body := FrontMatter(b)
	if err := api.Format(c.path(), keys["format"], changeFormat); err != nil {
		return c, nil, unreadable(err, "check "+c.path()), false
	}
	c.Enters, c.State, c.Reason = keys["enters"], keys["state"], keys["reason"]
	c.Changes, c.Idea = List(keys["changes"]), strings.TrimSpace(body)
	return c, b, cli.Answer{}, true
}

// suspects gives the items to rework, those that trace to a changed item, and the items to check, those that trace
// to an item to rework; a check is not followed further (the E2 design's evidence, iteration 2).
func suspects(changed []string, all []Item) (rework, check map[string]bool) {
	rework, check = map[string]bool{}, map[string]bool{}
	tracesTo := func(it Item, set func(string) bool) bool { return slices.ContainsFunc(it.Traces, set) }
	for _, it := range all {
		if !slices.Contains(changed, it.ID) && tracesTo(it, func(id string) bool { return slices.Contains(changed, id) }) {
			rework[it.ID] = true
		}
	}
	for _, it := range all {
		if !rework[it.ID] && !slices.Contains(changed, it.ID) && tracesTo(it, func(id string) bool { return rework[id] }) {
			check[it.ID] = true
		}
	}
	return rework, check
}

// suspectLines names the suspects of each later step and the later steps that are no gate and hold no suspect
// (C34 use 2, error 1): "s3: F11 (rework); s6: C04 (check); not reached: s7".
func suspectLines(later []Step, rework, check map[string]bool, all []Item) string {
	var parts, unreached []string
	for _, s := range later {
		var r, c []string
		for _, it := range all {
			if s.owned(it.Path) && rework[it.ID] {
				r = append(r, it.ID)
			}
			if s.owned(it.Path) && check[it.ID] {
				c = append(c, it.ID)
			}
		}
		var ps []string
		if len(r) > 0 {
			ps = append(ps, strings.Join(r, ", ")+" (rework)")
		}
		if len(c) > 0 {
			ps = append(ps, strings.Join(c, ", ")+" (check)")
		}
		switch {
		case len(ps) > 0:
			parts = append(parts, s.ID+": "+strings.Join(ps, ", "))
		case !s.Gate:
			unreached = append(unreached, s.ID)
		}
	}
	if len(parts) == 0 {
		parts = []string{"no suspects"}
	}
	if len(unreached) > 0 {
		parts = append(parts, "not reached: "+strings.Join(unreached, ", "))
	}
	return strings.Join(parts, "; ")
}

// gateLines names the review of each later gate (C34 use 3, error 2): a full review where the change overturns a
// decision of the gate; a delta review where the change or its suspects touch a requirement, interface, budget or
// decision; else the tools only.
func gateLines(later []Step, c changeRequest, rework, check map[string]bool, all []Item) string {
	var lines, delta, tools []string
	var touched []string
	for _, kind := range []string{"requirement", "interface", "budget", "decision"} {
		if slices.ContainsFunc(all, func(it Item) bool {
			return it.Kind == kind && (rework[it.ID] || check[it.ID] || slices.Contains(c.Changes, it.ID))
		}) {
			touched = append(touched, kind)
		}
	}
	for _, s := range later {
		if !s.Gate {
			continue
		}
		var overturned []string
		for _, it := range all {
			if it.Kind == "decision" && it.Gate == s.ID && slices.Contains(c.Changes, it.ID) {
				overturned = append(overturned, it.ID)
			}
		}
		switch {
		case len(overturned) > 0:
			lines = append(lines, "gate "+s.ID+" decision "+strings.Join(overturned, ", ")+" changes: full review of gate "+s.ID)
		case len(touched) > 0:
			delta = append(delta, s.ID)
		default:
			tools = append(tools, s.ID)
		}
	}
	if len(delta) > 0 {
		lines = append(lines, "delta review: "+strings.Join(delta, ", ")+" ("+strings.Join(touched, ", ")+" touched)")
	}
	if len(tools) > 0 {
		lines = append(lines, "tools only: "+strings.Join(tools, ", "))
	}
	if len(lines) == 0 {
		return "no gate after " + c.Enters + ": no review"
	}
	return strings.Join(lines, "\n")
}

// FrontMatter gives the keys of the front matter of a Markdown file at its top level, each as a text without quotes and comments: a list of
// texts as "[a, b]", and no map. It gives the text after it too. A file with no front matter gives no keys and the whole text. Where the
// front matter is no YAML, as a note of a person can be, the lines "key: value" count.
func FrontMatter(b []byte) (map[string]string, string) {
	keys := map[string]string{}
	f, ok := keep.Cut(b)
	if !ok {
		return keys, keep.Plain(f.Body)
	}
	var doc yaml.Node
	if yaml.Unmarshal([]byte(f.Head), &doc) == nil && len(doc.Content) == 1 && doc.Content[0].Kind == yaml.MappingNode {
		for i, m := 0, doc.Content[0].Content; i+1 < len(m); i += 2 {
			switch v := m[i+1]; v.Kind {
			case yaml.ScalarNode, yaml.AliasNode:
				keys[m[i].Value] = strings.TrimSpace(strings.Join(texts(v), ""))
			case yaml.SequenceNode:
				keys[m[i].Value] = "[" + strings.Join(texts(v), ", ") + "]"
			}
		}
		return keys, keep.LF(f.Body)
	}
	for _, l := range strings.Split(keep.LF(f.Head), "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok && l[0] != ' ' && l[0] != '\t' { // an indented line belongs to the key above it
			keys[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return keys, keep.LF(f.Body)
}

// texts gives the texts of a value of YAML: those of a list in a list too, and an entry of a map as it is written, "F1: x".
func texts(n *yaml.Node) (out []string) {
	switch n.Kind {
	case yaml.AliasNode: // it is not followed: an anchor can hold itself
		return []string{"*" + n.Value}
	case yaml.SequenceNode:
		for _, e := range n.Content {
			out = append(out, texts(e)...)
		}
		return out
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			out = append(out, n.Content[i].Value+": "+strings.Join(texts(n.Content[i+1]), " "))
		}
		return out
	}
	return []string{n.Value}
}

// List reads a front matter list, "[a, b]", as its items.
func List(v string) []string {
	out := []string{}
	for _, s := range strings.Split(strings.Trim(v, "[]"), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// ids gives the ids of the steps.
func ids(model []Step) []string {
	out := make([]string, len(model))
	for i, s := range model {
		out[i] = s.ID
	}
	return out
}
