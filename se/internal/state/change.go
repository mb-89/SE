package state

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
)

const (
	changesDir   = "docs/changes"
	changeFormat = "change/1"
)

// Item is one node of the trace (C30): its id, kind, gate (a decision only), file and the ids it rests on, a part of an item
// as it names it (F1.a). A code file and a test are items too.
type Item struct {
	ID, Kind, Gate, Path string
	Title, State, Reason string // State is "backlogged" for an item in the backlog, with its Reason
	Traces               []string
}

// Items gives the trace of the project (E6, C30).
type Items func(x sio.IO) ([]Item, error)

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
		all, err := items(x)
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

// ChangedBy gives the items that the file p changes when it is an open change request, else none.
func ChangedBy(p string, b []byte) []string {
	if path.Dir(p) != changesDir {
		return nil
	}
	if keys, _ := FrontMatter(b); keys["state"] == "open" {
		return List(keys["changes"])
	}
	return nil
}

// partOf gives the item and the letter of a part of it: F1 and a for F1.a, "" for any other ID.
func partOf(id string) (whole, letter string) {
	if len(id) < 3 || id[len(id)-1] < 'a' || id[len(id)-1] > 'z' {
		return "", ""
	}
	whole, letter = id[:len(id)-1], id[len(id)-1:]
	whole = strings.TrimSuffix(whole, ".")
	if last := whole[len(whole)-1]; last < '0' || last > '9' {
		return "", ""
	}
	return whole, letter
}

// suspects gives the items to rework, those that rest on a changed item, and the items to check, all that rest on these, to
// the end of the trace. A changed item is in neither. A change of a part of an item (F1.a) reaches what rests on that part
// or on the whole.
func suspects(changed []string, all []Item) (rework, check map[string]bool) {
	rework, check = map[string]bool{}, map[string]bool{}
	is := map[string]bool{}
	below := map[string][]string{} // an ID as the items name it -> the items that rest on it
	for _, it := range all {
		is[it.ID] = true
	}
	for _, it := range all {
		for _, on := range it.Traces {
			below[on] = append(below[on], it.ID)
			if w, _ := partOf(on); w != "" && !is[on] {
				below[w+".*"] = append(below[w+".*"], it.ID)
			}
		}
	}
	from := func(id string) []string { return slices.Concat(below[id], below[id+".*"]) }
	done := map[string]bool{}
	for _, id := range changed {
		done[id] = true
	}
	var next []string
	for _, id := range changed {
		direct := from(id)
		if w, letter := partOf(id); w != "" && !is[id] {
			direct = slices.Concat(below[w], below[w+"."+letter])
		}
		for _, on := range direct {
			if !done[on] {
				done[on], rework[on], next = true, true, append(next, on)
			}
		}
	}
	for ; len(next) > 0; next = next[1:] {
		for _, on := range from(next[0]) {
			if !done[on] {
				done[on], check[on], next = true, true, append(next, on)
			}
		}
	}
	return rework, check
}

// suspectLines names the suspects of each later step, and then each later chapter without one (C34 use 2, error 1; F37.f):
// "s3: F11 (rework); s6: C04 (check); not reached: chapter 8". A step of no chapter stands for itself, and a gate is no
// chapter.
func suspectLines(later []Step, rework, check map[string]bool, all []Item) string {
	var parts, unreached []string
	reached := map[int]bool{}
	var free []Step // the steps with no suspect, without the gates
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
			reached[s.Chapter] = true
		case !s.Gate:
			free = append(free, s)
		}
	}
	for _, s := range free {
		name := s.ID
		if s.Chapter > 0 {
			name = "chapter " + strconv.Itoa(s.Chapter)
		}
		if (s.Chapter == 0 || !reached[s.Chapter]) && !slices.Contains(unreached, name) {
			unreached = append(unreached, name)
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
	var changed, reached []Item
	for _, it := range all {
		if it.Kind == "" {
			continue // a row of a table that says nothing of its kind: the forecast leaves it to the review
		}
		if slices.Contains(c.Changes, it.ID) {
			changed = append(changed, it)
		} else if rework[it.ID] || check[it.ID] {
			reached = append(reached, it)
		}
	}
	var touched []string
	for _, kind := range []string{"requirement", "interface", "budget", kindDecision} {
		if slices.ContainsFunc(slices.Concat(changed, reached), func(it Item) bool { return it.Kind == kind }) {
			touched = append(touched, kind)
		}
	}
	for _, s := range later {
		if !s.Gate {
			continue
		}
		switch size, why := sizeOf(s, changed, reached); size {
		case SizeFull:
			lines = append(lines, "gate "+s.ID+" "+strings.TrimSuffix(strings.TrimPrefix(why, "the "), "changed")+"changes: full review of gate "+s.ID)
		case SizeDelta:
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
