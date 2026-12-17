// verdict.go is CK1.2: the Checks element's answer to checks/verdict (CK1 D3). The ask names a tree and a target.
// dev refuses on any open error or critical finding; release also on a warning; info never blocks. The findings are
// derived on read from the items Checks holds (CK1 D2): no findings file. The first item rule is the link rule.
package checks

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
)

// The names the verdict answers and reads (wiring.yaml: checks.verdict, checks.items, checks.settings).
const (
	VerdictName  = "checks/verdict"
	ItemsName    = "items/changed"
	SettingsName = "settings/effective"
	// RuleLinksMissing is the link rule: a link names no held item.
	RuleLinksMissing = "links.missing"
	// shown is how many findings a refusal names.
	shown = 3
	// keep is how many verdicts the element keeps before it starts again.
	keepAtMost = 64
)

// blocks gives the levels that refuse each target.
func blocks(target string) []string {
	if target == "release" {
		return []string{"critical", "error", "warning"}
	}
	return []string{"critical", "error"}
}

// Verdicts is the element that answers checks/verdict. It holds the items it has read from items/changed, by path,
// and keeps each verdict by tree, target and the hash of what the verdict read.
type Verdicts struct {
	mu   sync.Mutex
	held map[string]*msg.Item
	kept map[string]*msg.Verdict
	runs int // how many verdicts were derived, not reused
}

// NewVerdicts gives an element with no held item.
func NewVerdicts() *Verdicts {
	return &Verdicts{held: map[string]*msg.Item{}, kept: map[string]*msg.Verdict{}}
}

// Hold adds items to the held tree, by path. A later item of one path replaces the earlier one.
func (v *Verdicts) Hold(items ...msg.Message) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, m := range items {
		if it, ok := m.(*msg.Item); ok && it.Path != "" {
			v.held[it.Path] = it
		}
	}
}

// tree gives the held items, sorted by path.
func (v *Verdicts) tree() []msg.Message {
	v.mu.Lock()
	defer v.mu.Unlock()
	out := make([]msg.Message, 0, len(v.held))
	for _, p := range slices.Sorted(func(yield func(string) bool) {
		for p := range v.held {
			if !yield(p) {
				return
			}
		}
	}) {
		out = append(out, v.held[p])
	}
	return out
}

// Serve holds each write of items/changed and answers checks/verdict on p, the port of the instance checks, until
// stop.
func (v *Verdicts) Serve(p sio.HubPort) (stop func(), err error) {
	unwatch, err := p.Watch(ItemsName, func(val sio.Value) { v.Hold(val.Messages...) })
	if err != nil {
		return nil, err
	}
	unanswer, err := p.Answer(VerdictName, func(ask msg.Message) ([]msg.Message, error) { return v.Ask(p, ask) })
	if err != nil {
		unwatch()
		return nil, err
	}
	return func() { unanswer(); unwatch() }, nil
}

// Ask answers one ask of checks/verdict. It reads items/changed and settings/effective from p. It writes nothing and
// calls nothing.
func (v *Verdicts) Ask(p sio.HubPort, ask msg.Message) ([]msg.Message, error) {
	tree, target, err := askOf(ask)
	if err != nil {
		return nil, err
	}
	items, err := p.Read(ItemsName)
	if err != nil {
		return nil, err
	}
	v.Hold(items.Messages...)
	settings, err := p.Read(SettingsName)
	if err != nil {
		return nil, err
	}
	return []msg.Message{v.judge(tree, target, v.tree(), settings)}, nil
}

// askOf reads the tree and the target of an ask, or refuses it with Q5.
func askOf(ask msg.Message) (tree, target string, err error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return "", "", outsideAsk(fmt.Sprintf("the ask is a %s", msg.NameOf(ask)))
	}
	for k, a := range r.Args {
		s, ok := a.(string)
		switch {
		case k != "tree" && k != "target":
			return "", "", outsideAsk("the argument " + k + " is not one of checks/verdict")
		case !ok:
			return "", "", outsideAsk(fmt.Sprintf("the %s is a %T, not text", k, a))
		case k == "tree":
			tree = s
		default:
			target = s
		}
	}
	switch {
	case strings.TrimSpace(tree) == "":
		return "", "", outsideAsk("the ask names no tree")
	case target != "dev" && target != "release":
		return "", "", outsideAsk(fmt.Sprintf("the target %q is neither dev nor release", target))
	}
	return tree, target, nil
}

func outsideAsk(cause string) *msg.Refusal {
	return &msg.Refusal{Cause: cause,
		Expectation: "checks/verdict takes the arguments tree (a commit id) and target (dev or release)",
		Remedy:      "ask with args {tree: <commit id>, target: dev} or target release"}
}

// judge gives the verdict on items under settings: the kept one when the tree, the target, the items and the levels
// are the same; else a new one, which it keeps.
func (v *Verdicts) judge(tree, target string, items []msg.Message, settings sio.Value) *msg.Verdict {
	key := keyOf(tree, target, items, settings)
	v.mu.Lock()
	if k, ok := v.kept[key]; ok {
		v.mu.Unlock()
		return k
	}
	v.mu.Unlock()
	fs := Leveled(LinkFindings(items), settings)
	out := Judge(tree, target, fs)
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.kept) >= keepAtMost {
		clear(v.kept)
	}
	v.kept[key] = out
	v.runs++
	return out
}

// keyOf gives the key of a verdict: the tree, the target, each item's path and hash, and each finding level set.
func keyOf(tree, target string, items []msg.Message, settings sio.Value) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00", tree, target)
	for _, m := range items {
		if it, ok := m.(*msg.Item); ok {
			fmt.Fprintf(h, "i\x00%s\x00%s\x00", it.Path, it.Hash)
		}
	}
	var levels []string
	for _, m := range settings.Messages {
		if s, ok := m.(*msg.Settings); ok && strings.HasPrefix(s.Key, "finding.") {
			levels = append(levels, fmt.Sprintf("s\x00%s\x00%v\x00", s.Key, s.Value))
		}
	}
	sort.Strings(levels)
	for _, l := range levels {
		h.Write([]byte(l))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Leveled gives fs at the levels of settings (Level): a finding set off is dropped.
func Leveled(fs []msg.Finding, settings sio.Value) []msg.Finding {
	out := make([]msg.Finding, 0, len(fs))
	for _, f := range fs {
		level, ok := Level(settings, f.Rule, f.Severity)
		if !ok {
			continue
		}
		f.Severity = level
		out = append(out, f)
	}
	return out
}

// Level gives the level of a finding of rule from settings/effective, key finding.<rule> (CK1.1 K5): off drops the
// finding (false), warn is warning, the others are as written. With no key, the level the check reported.
func Level(settings sio.Value, rule, reported string) (string, bool) {
	for _, m := range settings.Messages {
		s, ok := m.(*msg.Settings)
		if !ok || s.Key != "finding."+rule {
			continue
		}
		switch l := fmt.Sprint(s.Value); l {
		case "off":
			return "", false
		case "warn":
			return "warning", true
		case "info", "warning", "error", "critical":
			return l, true
		}
	}
	return reported, true
}

// rank orders the levels, the most severe first.
func rank(level string) int {
	return map[string]int{"critical": 0, "error": 1, "warning": 2, "info": 3}[level]
}

// Judge gives the verdict on the findings fs of tree for target (C5). A refusal with one blocking finding carries
// that finding's cause, expectation and remedy; with more, it names the first three by level and id.
func Judge(tree, target string, fs []msg.Finding) *msg.Verdict {
	out := &msg.Verdict{Stamp: msg.Stamp{Type: "verdict", V: msg.Version("verdict")}, Allow: true}
	levels := blocks(target)
	var stop []msg.Finding
	count := map[string]int{}
	for _, f := range fs {
		count[f.Severity]++
		if slices.Contains(levels, f.Severity) {
			stop = append(stop, f)
		}
	}
	counts := countsOf(count)
	what := "no open " + strings.Join(levels, " or ") + " finding"
	if len(stop) == 0 {
		out.Reason = fmt.Sprintf("%s: %s for %s (%s)", tree, what, target, counts)
		return out
	}
	sort.SliceStable(stop, func(i, j int) bool {
		if rank(stop[i].Severity) != rank(stop[j].Severity) {
			return rank(stop[i].Severity) < rank(stop[j].Severity)
		}
		return stop[i].ID < stop[j].ID
	})
	first := stop[0]
	lower := fmt.Sprintf("se cfg set finding.%s warning --why <reason>", first.Rule)
	if target == "release" {
		lower = fmt.Sprintf("se cfg set finding.%s info --why <reason>", first.Rule)
	}
	out.Allow = false
	out.Reason = fmt.Sprintf("%s: %d open %s %s (%s)", tree, len(stop), plural(len(stop), "finding blocks",
		"findings block"), target, counts)
	if len(stop) == 1 {
		out.Cause = first.Cause
		out.Expectation = first.Expectation
		out.Remedy = first.Remedy + "; or ask the person to lower the level: " + lower
		return out
	}
	ids := make([]string, 0, shown)
	for _, f := range stop[:min(shown, len(stop))] {
		ids = append(ids, f.ID)
	}
	out.Cause = fmt.Sprintf("%d open findings block %s: %s", len(stop), target, strings.Join(ids, ", "))
	if more := len(stop) - shown; more > 0 {
		out.Cause += fmt.Sprintf(" and %d more", more)
	}
	out.Expectation = what + " in the tree for " + target
	out.Remedy = "fix the findings (se help <rule> says why each rule exists), or ask the person to lower a level: " +
		lower
	return out
}

// countsOf gives the counts per level, the most severe first: "1 error, 2 warnings", or "no findings".
func countsOf(count map[string]int) string {
	var parts []string
	for _, l := range []string{"critical", "error", "warning", "info"} {
		if n := count[l]; n > 0 {
			name := l
			if n > 1 && l != "info" {
				name += "s"
			}
			parts = append(parts, fmt.Sprintf("%d %s", n, name))
		}
	}
	if len(parts) == 0 {
		return "no findings"
	}
	return strings.Join(parts, ", ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// LinkFindings is the link rule (C3): each link of a held item whose target names no held item is an error finding.
// A link is a [[target]] in the body or in a text of the front matter, or an entry of the field links. A target
// names an item by its path (with or without .md), its id (front matter id, else the file name), or a file name;
// an anchor (#) and an alias (|) are cut off. Two links to one target in one item give one finding. The matching is
// ported from the items index (IT1.2, items.resolve), which ports it from quackitect.
func LinkFindings(items []msg.Message) []msg.Finding {
	paths := map[string]bool{}
	ids := map[string]bool{}
	for _, m := range items {
		it, ok := m.(*msg.Item)
		if !ok {
			continue
		}
		paths[it.Path] = true
		base := strings.TrimSuffix(path.Base(it.Path), ".md")
		ids[base] = true
		if id, ok := it.Fields["id"].(string); ok && id != "" {
			ids[id] = true
		}
	}
	found := func(name string) bool {
		return paths[name] || paths[name+".md"] || ids[strings.TrimSuffix(name, ".md")]
	}
	var out []msg.Finding
	for _, m := range items {
		it, ok := m.(*msg.Item)
		if !ok {
			continue
		}
		seen := map[string]bool{}
		for _, t := range linksOf(it) {
			name := linkName(t)
			if name == "" || seen[name] || found(name) {
				continue
			}
			seen[name] = true
			part := strings.NewReplacer(" ", "_", "@", "_").Replace(name) // a part has no space and no @ (K2)
			out = append(out, New(RuleLinksMissing, "error", it.Path, 0, part, "link [["+name+"]] names no item",
				"every link names an existing item", "fix the link or add "+name))
		}
	}
	return out
}

// linksOf gives the link targets of an item: the field links, then the [[ ]] of the other fields, then of the body.
func linksOf(it *msg.Item) []string {
	var out []string
	if ls, ok := it.Fields["links"].([]any); ok {
		for _, l := range ls {
			if s, ok := l.(string); ok {
				if b := bracketed(s); len(b) > 0 {
					out = append(out, b...)
				} else {
					out = append(out, s)
				}
			}
		}
	}
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range it.Fields {
			if !yield(k) {
				return
			}
		}
	}) {
		if k != "links" {
			out = append(out, textLinks(it.Fields[k])...)
		}
	}
	return append(out, bracketed(it.Body)...)
}

// textLinks gives the [[ ]] targets of every text inside a front matter value.
func textLinks(v any) []string {
	switch x := v.(type) {
	case string:
		return bracketed(x)
	case []any:
		var out []string
		for _, e := range x {
			out = append(out, textLinks(e)...)
		}
		return out
	case map[string]any:
		var out []string
		for _, k := range slices.Sorted(func(yield func(string) bool) {
			for k := range x {
				if !yield(k) {
					return
				}
			}
		}) {
			out = append(out, textLinks(x[k])...)
		}
		return out
	}
	return nil
}

// bracketed gives what stands inside every [[ ]] of a text. A placeholder in angle brackets, like [[<name>]], is no
// link. Ported from items (index.go), which ports it from quackitect (src/index/front.go).
func bracketed(said string) []string {
	var out []string
	rest := said
	for {
		open := strings.Index(rest, "[[")
		if open < 0 {
			return out
		}
		rest = rest[open+2:]
		shut := strings.Index(rest, "]]")
		if shut < 0 {
			return out
		}
		target := strings.TrimSpace(rest[:shut])
		if target != "" && !strings.ContainsAny(target, "<>\n") {
			out = append(out, target)
		}
		rest = rest[shut+2:]
	}
}

// linkName gives the name a link target looks up: without its anchor or alias, and without / at the ends. Ported
// from items (findings.go).
func linkName(target string) string {
	name := target
	if i := strings.IndexAny(name, "#|"); i >= 0 {
		name = name[:i]
	}
	return strings.Trim(strings.TrimSpace(name), "/")
}
