package keep

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// YAML gives the YAML text old with the values of the tree to. An entry whose value is the same keeps its lines; one that
// changed gets new lines; one that is gone goes, and one that is new comes behind the entry it follows in to. Every
// comment, empty line, line end and the order of the entries stay. old is a map or empty. When to is the tree of old itself,
// changed, an entry whose key has another name keeps its place.
func YAML(old []byte, to *yaml.Node) ([]byte, error) {
	if to.Kind == yaml.DocumentNode {
		to = to.Content[0]
	}
	if rest, ok := bytes.CutPrefix(old, []byte(BOM)); ok {
		b, err := YAML(rest, to)
		if err != nil {
			return nil, err
		}
		return append([]byte(BOM), b...), nil
	}
	want, err := canon(to)
	if err != nil {
		return nil, Lost{Cause: "SE cannot read the YAML: " + err.Error()}
	}
	t := &text{lines: split(string(old)), eol: EOL(string(old))}
	if s := LF(string(old)); strings.ContainsAny(s, "\r\u0085\u2028\u2029") {
		return nil, Lost{Cause: "the text holds an end of line that is neither that of Linux nor that of Windows"}
	}
	from, err := t.parse(string(old))
	if err == nil {
		t.is, err = canon(from)
	}
	if err != nil {
		return nil, Lost{Cause: "SE cannot read the YAML: " + err.Error()}
	}
	if t.is == want {
		return old, nil
	}
	var out []string
	switch {
	case from == nil:
		add, err := lines(to, 0, t.eol)
		if err != nil {
			return nil, err
		}
		out = append(slices.Clone(t.lines), add...)
	case from.Kind == yaml.MappingNode && len(from.Content) == 0: // {}: as an empty file
		add, err := lines(to, 0, t.eol)
		if err != nil {
			return nil, err
		}
		at := from.Line - 1
		out = slices.Concat(t.lines[:at], t.left(at, at+1, 0), t.lines[at+1:], add)
	case !deep(from) || from.Kind != yaml.MappingNode || to.Kind != yaml.MappingNode:
		return nil, Lost{Cause: "the text is no YAML map with a line for each key"}
	default:
		at := from.Content[0].Line - 1
		body, err := t.block(t.lines[at:], at, from, to)
		if err != nil {
			return nil, err
		}
		out = append(slices.Clone(t.lines[:at]), body...)
	}
	b := join(out, t.eol, len(t.lines) > 0 && !ended(t.lines[len(t.lines)-1]))
	// The proof: the new text holds the values asked for, or it is not written.
	n, err := (&text{}).parse(b)
	if err == nil {
		var is string
		if is, err = canon(n); err == nil && is != want {
			err = errors.New("it would read as other values")
		}
	}
	if err != nil {
		return nil, Lost{Lines: t.touched, Cause: "the change cannot be written around the text that is there: " + err.Error()}
	}
	return []byte(b), nil
}

// text is a YAML text by its lines.
type text struct {
	lines   []string
	eol     string
	is      string // its values
	touched []Line // the lines that the change writes anew
}

// parse gives the top value of a text; nil for a text of comments only.
func (t *text) parse(s string) (*yaml.Node, error) {
	d := yaml.NewDecoder(strings.NewReader(s))
	var doc, more yaml.Node
	if err := d.Decode(&doc); errors.Is(err, io.EOF) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if err := d.Decode(&more); !errors.Is(err, io.EOF) {
		return nil, errors.New("it holds more than one document")
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	if n := doc.Content[0]; n.Kind != yaml.ScalarNode || n.Value != "" {
		return n, nil
	}
	return nil, nil
}

// canon gives the values of n as one text, the same for the same values: that of their JSON. A nil n and an empty map are
// the same: an empty file.
func canon(n *yaml.Node) (string, error) {
	if n == nil {
		return "{}", nil
	}
	var v any
	if err := n.Decode(&v); err != nil {
		return "", err
	}
	v = jsonable(v)
	b, err := json.Marshal(v)
	if err != nil { // .inf and .nan have no JSON
		return fmt.Sprintf("%#v", v), nil
	}
	var again any
	if err := json.Unmarshal(b, &again); err != nil {
		return "", err
	}
	b, err = json.Marshal(again)
	return string(b), err
}

// jsonable gives a map of any keys as JSON has it.
func jsonable(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			x[k] = jsonable(e)
		}
	case map[any]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[fmt.Sprint(k)] = jsonable(e)
		}
		return out
	case []any:
		for i, e := range x {
			x[i] = jsonable(e)
		}
	}
	return v
}

func same(a, b *yaml.Node) bool {
	x, err := canon(a)
	y, no := canon(b)
	return err == nil && no == nil && x == y
}

// entry is one entry of a block map or a block list: its lines, from its own to that of the next.
type entry struct {
	from, to int // in the lines of the block
	key, val *yaml.Node
	name     *yaml.Node // the key that it gets
}

// block gives the lines of a block map or a block list, whose first line is line at of the text, with the values of to.
func (t *text) block(lines []string, at int, n, to *yaml.Node) ([]string, error) {
	es, col, err := t.entries(lines, at, n)
	if err != nil {
		return nil, err
	}
	// The first entry may share its line with a "- " before it. It is set aside, so that every entry begins alike.
	lines = slices.Clone(lines)
	before := cut(lines[0], col)
	lines[0] = strings.Repeat(" ", col) + lines[0][len(before):]

	was, becomes := pair(es, n, to)
	var out []string
	put := func(i int) error {
		for _, w := range becomes[i] {
			add, err := render(w.key, w.val, col, t.eol)
			if err != nil {
				return err
			}
			out = append(out, add...)
		}
		return nil
	}
	if err := put(-1); err != nil {
		return nil, err
	}
	for i, e := range es {
		if e.name != nil && e.name.Value != e.key.Value {
			bare := &yaml.Node{Kind: yaml.ScalarNode, Tag: e.name.Tag, Value: e.name.Value, Style: e.name.Style}
			name, err := Text(&yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{bare, {Kind: yaml.ScalarNode, Tag: "!!int", Value: "0"}}})
			if err != nil {
				return nil, err
			}
			rest, ok := strings.CutPrefix(lines[e.from][col:], e.key.Value)
			if !ok {
				return nil, Lost{Lines: []Line{numbered(at+e.from, lines[e.from])}, Cause: "SE cannot give another name to a key in quotes"}
			}
			lines[e.from] = strings.Repeat(" ", col) + strings.TrimSuffix(name, ": 0\n") + rest
			e.key = e.name
		}
		end := t.end(at+e.from, at+e.to, e.val) - at
		switch w := was[i]; {
		case w == nil: // gone
			t.touch(at+e.from, at+end)
			out = append(out, t.left(at+e.from, at+end, col)...)
		case same(e.val, w):
			out = append(out, lines[e.from:end]...)
		case deep(e.val) && e.val.Kind == w.Kind && len(w.Content) > 0:
			first := e.val.Content[0].Line - 1 - at
			if e.val.Kind == yaml.SequenceNode {
				first = e.val.Line - 1 - at
			}
			in, err := t.block(lines[first:end], at+first, e.val, w)
			if err != nil {
				return nil, err
			}
			out = append(append(out, lines[e.from:first]...), in...)
		default:
			t.touch(at+e.from, at+end)
			add, err := render(e.key, like(e.val, w), col, t.eol)
			if err != nil {
				return nil, err
			}
			left := t.left(at+e.from, at+end, col)
			if len(left) > 0 && t.comment(at+e.from) >= 0 { // the comment of the first line stays on it
				l := t.lines[at+e.from] // as it was: its new name can have another length
				c := t.comment(at + e.from)
				gap := len(strings.TrimRight(l[:c], " \t"))
				body := strings.TrimRight(add[0], "\r\n")
				add[0], left = body+strings.TrimRight(l[gap:], "\r\n")+add[0][len(body):], left[1:]
			}
			out = append(append(out, add...), left...)
		}
		if err := put(i); err != nil {
			return nil, err
		}
		out = append(out, lines[end:e.to]...)
	}
	if strings.TrimSpace(before) == "" || len(out) == 0 {
		return out, nil
	}
	if blank := strings.Repeat(" ", col); strings.HasPrefix(out[0], blank) && !strings.HasPrefix(strings.TrimSpace(out[0]), "#") {
		out[0] = before + out[0][col:]
		return out, nil
	}
	return append([]string{strings.TrimRight(before, " \t") + t.eol}, out...), nil
}

// entries finds the entries of the block n in its lines, and the column where each begins.
func (t *text) entries(lines []string, at int, n *yaml.Node) (es []entry, col int, err error) {
	no := func(i int) error {
		return Lost{Lines: []Line{numbered(at+i, lines[i])}, Cause: "SE cannot change YAML of this form"}
	}
	if n.Kind == yaml.MappingNode {
		col = n.Content[0].Column - 1
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i]
			l := k.Line - 1 - at
			if l < 0 || l >= len(lines) {
				return nil, 0, no(0)
			}
			lead := cut(lines[l], col)
			if k.Kind != yaml.ScalarNode || k.Tag == "!!merge" || k.Anchor != "" || k.Column-1 != col || i > 0 && strings.TrimSpace(lead) != "" ||
				strings.Trim(lead, " \t-") != "" || len(es) > 0 && l <= es[len(es)-1].from {
				return nil, 0, no(l)
			}
			es = append(es, entry{from: l, key: k, val: n.Content[i+1]})
		}
	} else {
		col = n.Column - 1
		for l, line := range lines {
			lead := cut(line, col)
			item := strings.TrimRight(line[len(lead):], "\r\n")
			if (l == 0 || strings.TrimSpace(lead) == "" && len(lead) == col) && (item == "-" || strings.HasPrefix(item, "- ") || strings.HasPrefix(item, "-\t")) {
				es = append(es, entry{from: l})
			}
		}
		if len(es) != len(n.Content) || es[0].from != 0 {
			return nil, 0, no(0)
		}
		for i := range es {
			es[i].val = n.Content[i]
		}
	}
	for i := range es {
		es[i].to = len(lines)
		if i+1 < len(es) {
			es[i].to = es[i+1].from
		}
	}
	return es, col, nil
}

// pair gives for each entry the value it gets, nil for one that goes, and the new entries behind each; -1 is the top.
func pair(es []entry, n, to *yaml.Node) (was []*yaml.Node, becomes map[int][]entry) {
	was, becomes = make([]*yaml.Node, len(es)), map[int][]entry{}
	last := -1
	if n.Kind == yaml.MappingNode {
		for i := 0; i < len(to.Content); i += 2 {
			k, v := to.Content[i], to.Content[i+1]
			j := slices.IndexFunc(es, func(e entry) bool { return e.key.Value == k.Value })
			if j < 0 && k.Line > 0 { // another name, on the line of an entry that is gone
				j = slices.IndexFunc(es, func(e entry) bool { return e.key.Line == k.Line && e.key.Column == k.Column })
				if j >= 0 && slices.ContainsFunc(to.Content, func(n *yaml.Node) bool { return n.Value == es[j].key.Value && isKey(to, n) }) {
					j = -1
				}
			}
			if j >= 0 {
				was[j], last = v, j
				es[j].name = k
			} else {
				becomes[last] = append(becomes[last], entry{key: k, val: v})
			}
		}
		return was, becomes
	}
	// a list: the items that stay are the longest common row; as many new as old between two of them are the same items
	a, b := make([]string, len(es)), make([]string, len(to.Content))
	for i := range es {
		a[i], _ = canon(es[i].val)
	}
	for i, v := range to.Content {
		b[i], _ = canon(v)
	}
	long := make([][]int, len(a)+1)
	for i := range long {
		long[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				long[i][j] = 1 + long[i+1][j+1]
			} else {
				long[i][j] = max(long[i+1][j], long[i][j+1])
			}
		}
	}
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		x, y := i, j
		for (x < len(a) || y < len(b)) && !(x < len(a) && y < len(b) && a[x] == b[y]) {
			if y == len(b) || x < len(a) && long[x+1][y] >= long[x][y+1] {
				x++
			} else {
				y++
			}
		}
		if x-i == y-j {
			for ; i < x; i, j = i+1, j+1 {
				was[i], last = to.Content[j], i
			}
		} else {
			if x > i {
				last = x - 1
			}
			for ; j < y; j++ {
				becomes[last] = append(becomes[last], entry{val: to.Content[j]})
			}
			i = x
		}
		if i < len(a) && j < len(b) {
			was[i], last = to.Content[j], i
			i, j = i+1, j+1
		}
	}
	return was, becomes
}

func isKey(m, n *yaml.Node) bool {
	i := slices.Index(m.Content, n)
	return i >= 0 && i%2 == 0
}

// deep says whether n is a block map or a block list with entries: a change goes into it.
func deep(n *yaml.Node) bool {
	return (n.Kind == yaml.MappingNode || n.Kind == yaml.SequenceNode) && n.Style&yaml.FlowStyle == 0 && len(n.Content) > 0
}

// like gives the new value the form of the old one: a list or a map on one line, a text in quotes.
func like(old, to *yaml.Node) *yaml.Node {
	n := *to
	n.HeadComment, n.LineComment, n.FootComment = "", "", "" // those of the old value stay on their lines
	switch {
	case old.Kind == to.Kind && (to.Kind == yaml.MappingNode || to.Kind == yaml.SequenceNode) && len(old.Content) > 0 && old.Style&yaml.FlowStyle != 0:
		n.Style |= yaml.FlowStyle
	case old.Kind == yaml.ScalarNode && to.Kind == yaml.ScalarNode && to.Style == 0 && old.Tag == "!!str" && to.Tag == "!!str" && !strings.Contains(to.Value, "\n"):
		n.Style = old.Style & (yaml.DoubleQuotedStyle | yaml.SingleQuotedStyle)
	}
	return &n
}

// render gives the lines of an entry at the column col: of a map with a key, of a list without one.
func render(key, val *yaml.Node, col int, eol string) ([]string, error) {
	n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{val}}
	if key != nil {
		k := *key
		k.HeadComment, k.LineComment, k.FootComment = "", "", ""
		n = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{&k, val}}
	}
	return lines(n, col, eol)
}

// lines gives a value as YAML lines at the column col.
func lines(n *yaml.Node, col int, eol string) ([]string, error) {
	s, err := Text(unsaid(n))
	if err != nil {
		return nil, err
	}
	out := split(s)
	for i, l := range out {
		if l = strings.TrimSuffix(l, "\n"); l != "" {
			l = strings.Repeat(" ", col) + l
		}
		out[i] = l + eol
	}
	return out, nil
}

// unsaid gives n without the comments of the nodes that were read from a text: they stand there already.
func unsaid(n *yaml.Node) *yaml.Node {
	c := *n
	if n.Line > 0 {
		c.HeadComment, c.LineComment, c.FootComment = "", "", ""
	}
	c.Content = make([]*yaml.Node, len(n.Content))
	for i, e := range n.Content {
		c.Content[i] = unsaid(e)
	}
	return &c
}

// Text gives a value as YAML with an indent of two. It reads as the same value: a text of several lines that begins with a
// blank is in quotes, since the library writes it in a list so that nobody can read it, and so is one with a rare end of line.
func Text(n *yaml.Node) (string, error) {
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	err := errors.Join(enc.Encode(quoted(n)), enc.Close())
	return b.String(), err
}

func quoted(n *yaml.Node) *yaml.Node {
	c := *n
	if n.Kind == yaml.ScalarNode && (strings.Contains(n.Value, "\n") && strings.TrimLeft(n.Value, " \t\r\n") != n.Value || strings.ContainsAny(n.Value, "\r\u0085\u2028\u2029")) {
		c.Style = yaml.DoubleQuotedStyle
	}
	c.Content = make([]*yaml.Node, len(n.Content))
	for i, e := range n.Content {
		c.Content[i] = quoted(e)
	}
	return &c
}

// end gives the line behind the last line of an entry's own: the empty lines and the comments behind it are not its own.
func (t *text) end(from, to int, val *yaml.Node) int {
	last := val
	for deep(last) {
		last = last.Content[len(last.Content)-1]
	}
	block, keeps := -1, false // the column of a text of several lines, and whether the empty lines behind it are its own
	if last.Kind == yaml.ScalarNode && last.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 && last.Line-1 < to {
		head := t.lines[last.Line-1]
		mark := strings.TrimLeft(head[len(cut(head, last.Column-1)):], "|>0123456789")
		keeps = strings.HasPrefix(mark, "+")
		for _, l := range t.lines[last.Line:to] {
			if strings.TrimSpace(l) != "" {
				block = len(l) - len(strings.TrimLeft(l, " "))
				break
			}
		}
	}
	for ; to > from+1; to-- {
		l := t.lines[to-1]
		s := strings.TrimSpace(l)
		own := s != "" && !strings.HasPrefix(s, "#") && s != "..."
		if s == "" && keeps || strings.HasPrefix(s, "#") && block >= 0 && len(l)-len(strings.TrimLeft(l, " ")) >= block {
			own = true
		}
		if own {
			break
		}
	}
	return to
}

// left gives what stays of the lines of an entry at the column col when its values go: the comments, each on its line. None
// stands deeper than the entry did: behind a text of several lines it would be read as a line of that text.
func (t *text) left(from, to, col int) []string {
	var out []string
	for i := from; i < to; i++ {
		c := t.comment(i)
		if c < 0 {
			continue
		}
		l, in := t.lines[i], col
		if i > from {
			in = min(col, len(l)-len(strings.TrimLeft(l, " ")))
		}
		out = append(out, strings.Repeat(" ", in)+l[c:])
	}
	return out
}

// comment gives where the comment of a line begins, or -1: a "#" is one when the values are the same without it.
func (t *text) comment(i int) int {
	l := t.lines[i]
	for c := 0; c < len(l); c++ {
		if l[c] != '#' || c > 0 && l[c-1] != ' ' && l[c-1] != '\t' {
			continue
		}
		rest := l[c:]
		less := slices.Clone(t.lines)
		less[i] = l[:c] + rest[len(strings.TrimRight(rest, "\r\n")):]
		if n, err := t.parse(strings.Join(less, "")); err == nil {
			if is, err := canon(n); err == nil && is == t.is {
				return c
			}
		}
	}
	return -1
}

func (t *text) touch(from, to int) {
	for i := from; i < to; i++ {
		t.touched = append(t.touched, numbered(i, t.lines[i]))
	}
}

// cut gives the first col characters of a line.
func cut(l string, col int) string {
	i := 0
	for ; col > 0 && i < len(l); col-- {
		_, n := utf8.DecodeRuneInString(l[i:])
		i += n
	}
	return l[:i]
}

func ended(l string) bool { return strings.HasSuffix(l, "\n") }

// join gives the text of the lines. A line that a new one follows gets its line end; the last line has none when bare.
func join(ls []string, eol string, bare bool) string {
	var b strings.Builder
	for i, l := range ls {
		if i < len(ls)-1 && !ended(l) {
			l += eol
		}
		if i == len(ls)-1 && bare {
			l = strings.TrimRight(l, "\r\n")
		}
		b.WriteString(l)
	}
	return b.String()
}
