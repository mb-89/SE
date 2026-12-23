package widgets

// The HTML of a form. Each widget holds in data-v the value it was drawn from, as JSON: what nobody edits comes back
// exactly as it was (W9), so no browser may fill in what it remembers (autocomplete). Every text of a document or a template goes through html.EscapeString.

import (
	"encoding/json"
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// buttons is the most options that a choice shows as buttons; more make a select.
const buttons = 5

// drawer writes one form.
type drawer struct {
	b        strings.Builder
	problems map[string][]string // by pointer
	readOnly []string
	fixed    []string // the pointers of the values that nobody changes here
	names    int      // the radio groups and problems so far: each has a name of its own
}

func draw(fields []*node, inst map[string]any, problems []Problem, fixed []string) Drawn {
	d := &drawer{problems: map[string][]string{}, fixed: fixed}
	for _, p := range problems {
		d.problems[p.Pointer] = append(d.problems[p.Pointer], p.Text)
	}
	for _, n := range fields {
		d.widget(n)
	}
	body := d.b.String()
	d.b.Reset()
	d.b.WriteString("<div class=\"se-form\">\n")
	var top []string
	for _, p := range problems { // what no widget took
		if _, left := d.problems[p.Pointer]; left {
			s := p.Text
			if p.Pointer != "" {
				s = p.Pointer + ": " + s
			}
			top = append(top, s)
		}
	}
	d.errors(top, "")
	d.b.WriteString(body)
	d.b.WriteString("</div>\n")
	answers, _ := json.Marshal(inst) // Marshal escapes <, > and &, so no value ends the block
	fmt.Fprintf(&d.b, "<script type=\"application/json\" id=\"se-answers\">%s</script>\n", answers)
	return Drawn{HTML: d.b.String(), ReadOnly: d.readOnly}
}

// widget writes the widget of n: its frame, its name and help, its control, its hint and its problems.
func (d *drawer) widget(n *node) {
	id, texts := d.take(n.Pointer)
	tag, name, class := "div", "span", "w"
	if n.kind == Group && !n.unfit {
		tag, name, class = "fieldset", "legend", "w group"
	}
	kind := n.kind
	held := !n.unfit && n.has && slices.Contains(d.fixed, n.Pointer)
	switch {
	case n.unfit:
		kind = gone
	case held:
		kind = Nothing // the script gives back the value as it is
	}
	bare := ""
	if n.bare {
		bare = " data-empty"
	}
	fmt.Fprintf(&d.b, "<%s class=\"%s\" data-n=\"%s\" data-k=\"%s\"%s%s>", tag, class, html.EscapeString(n.Name), kind, stored(n), bare)
	labelled := !n.unfit && (kind == Text || kind == Whole || kind == Number)
	if labelled {
		d.b.WriteString("<label>")
	}
	required := ""
	if n.Required && !held {
		required = " <span class=\"req\">required</span>"
	}
	fmt.Fprintf(&d.b, "<%s class=\"name\">%s%s</%s>", name, html.EscapeString(n.Label), required, name)
	if n.Help != "" && !held {
		fmt.Fprintf(&d.b, "<span class=\"help\">%s</span>", html.EscapeString(n.Help))
	}
	switch {
	case n.unfit:
		d.held("The template does not allow this value here.", n)
	case held:
		fmt.Fprintf(&d.b, "<p class=\"fixed\">%s</p>", html.EscapeString(shown(n.value)))
	default:
		d.control(n, id)
	}
	if labelled {
		d.b.WriteString("</label>")
	}
	if n.Hint != "" && !held {
		fmt.Fprintf(&d.b, "<p class=\"hint\">%s</p>", html.EscapeString(n.Hint))
	}
	d.errors(texts, id)
	fmt.Fprintf(&d.b, "</%s>\n", tag)
}

// control writes the control of n. id names its problems, or is "".
func (d *drawer) control(n *node, id string) {
	switch n.kind {
	case Text, Whole, Number, Choice, YesNo:
		d.single(n, id)
	case Group:
		for _, f := range n.sub {
			d.widget(f)
		}
		if len(n.sub) == 0 {
			d.empty("fields")
		}
	case List:
		d.b.WriteString("<div class=\"list\">")
		for _, e := range n.sub {
			d.entry(n, e)
		}
		if d.b.WriteString("</div>"); n.shape[0].Kind == Choice && len(n.shape[0].Options) == 0 {
			d.empty("options")
			return
		}
		d.b.WriteString("<template>")
		d.entry(n, n.shape[0])
		d.b.WriteString("</template><button type=\"button\" class=\"btn\" data-act=\"add\">Add an entry</button>")
	case Items:
		d.b.WriteString("<div class=\"list\">")
		for _, it := range n.sub {
			d.item(it, n.one)
		}
		d.b.WriteString("</div><template>")
		d.item(&node{Field: Field{Label: "New " + n.one}, kind: Group, sub: n.shape}, n.one)
		article := "a"
		if strings.ContainsRune("aeiou", rune(n.one[0])) {
			article = "an"
		}
		fmt.Fprintf(&d.b, "</template><button type=\"button\" class=\"btn\" data-act=\"add\">Add %s %s</button>", article, html.EscapeString(n.one))
	case gone:
		d.held("The template has no field here.", n)
	case Nothing:
		why := "No widget for this type yet, so it is read-only"
		if n.waits {
			why = "No field here yet: another field is not finished. The document holds"
		}
		if n.has {
			why += ": " + asJSON(n.value)
		}
		fmt.Fprintf(&d.b, "<p class=\"fall\">%s</p>", html.EscapeString(why))
		d.readOnly = append(d.readOnly, n.Pointer)
	}
}

// held writes a value that no control can show, with why, and the button that takes it away (W8).
func (d *drawer) held(why string, n *node) {
	fmt.Fprintf(&d.b, "<p class=\"fall\">%s The document holds: %s</p><button type=\"button\" class=\"btn\" data-act=\"gone\">Remove this value</button>",
		why, html.EscapeString(asJSON(n.value)))
}

func (d *drawer) empty(what string) {
	fmt.Fprintf(&d.b, "<p class=\"fall\">No %s yet. They come from other fields: add those, then let SE draw the form again.</p>", what)
}

// single writes the control of one plain value.
func (d *drawer) single(n *node, id string) {
	text := ""
	if n.has && !n.unfit {
		text = shown(n.value)
	}
	attrs := invalid(id)
	unset := "Not set"
	if n.Default != nil {
		unset = "Not set (SE uses " + shown(n.Default) + ")"
		attrs += " placeholder=\"" + html.EscapeString(unset) + "\""
	}
	if n.Name == "" {
		attrs += " aria-label=\"Entry\""
	}
	switch n.kind {
	case Whole, Number:
		mode := "decimal"
		if n.kind == Whole {
			mode = "numeric"
		}
		fmt.Fprintf(&d.b, "<input type=\"text\" autocomplete=\"off\" data-dictate=\"off\" class=\"num\" inputmode=\"%s\" value=\"%s\"%s>", mode, html.EscapeString(text), attrs)
	case Text:
		if (n.form || n.Name == "") && !strings.ContainsAny(text, "\r\n") { // one line, unless it holds more
			fmt.Fprintf(&d.b, "<input type=\"text\" autocomplete=\"off\" value=\"%s\"%s>", html.EscapeString(text), attrs)
			return
		}
		fmt.Fprintf(&d.b, "<textarea rows=\"1\" autocomplete=\"off\"%s>\n%s</textarea>", attrs, html.EscapeString(text)) // it drops one line break
	case Choice, YesNo:
		d.choice(n, unset, id)
	}
}

// choice writes the buttons of a choice, or its select. A value that is no option is one more, so that it stays.
func (d *drawer) choice(n *node, unset, id string) {
	opts := slices.Clone(n.Options)
	if n.has && !slices.Contains(opts, n.value) {
		opts = append(opts, n.value)
	}
	if len(opts) == 0 {
		d.empty("options")
		return
	}
	signed := slices.ContainsFunc(opts, func(o any) bool { x, ok := o.(float64); return ok && x < 0 })
	name := func(o any) string {
		s := shown(o)
		switch x := o.(type) {
		case bool:
			if x {
				return "Yes"
			}
			return "No"
		case float64:
			if signed && x > 0 {
				return "+" + s
			}
		}
		return s
	}
	if n.Default != nil {
		unset = "Not set (SE uses " + name(n.Default) + ")"
	}
	lab := n.Label
	if n.Name == "" {
		lab = "Entry"
	}
	on := func(yes bool, word string) string {
		if yes {
			return " " + word
		}
		return ""
	}
	if len(n.Options) > buttons || n.Name == "" {
		fmt.Fprintf(&d.b, "<select autocomplete=\"off\" aria-label=\"%s\"%s><option value=\"\">%s</option>", html.EscapeString(lab), invalid(id), html.EscapeString(unset))
		for _, o := range opts {
			fmt.Fprintf(&d.b, "<option value=\"%s\"%s>%s</option>", html.EscapeString(asJSON(o)), on(n.has && o == n.value, "selected"), html.EscapeString(name(o)))
		}
		d.b.WriteString("</select>")
		return
	}
	d.names++
	radio := func(value, text string, yes bool) {
		fmt.Fprintf(&d.b, "<label><input type=\"radio\" autocomplete=\"off\" name=\"c%d\" value=\"%s\"%s>%s</label>", d.names, html.EscapeString(value), on(yes, "checked"), html.EscapeString(text))
	}
	fmt.Fprintf(&d.b, "<div class=\"picks\" role=\"radiogroup\" aria-label=\"%s\"%s>", html.EscapeString(lab), invalid(id))
	for _, o := range opts {
		radio(asJSON(o), name(o), n.has && o == n.value)
	}
	if fixed := len(opts) == 1 && n.has && opts[0] == n.Default; !n.Required && !fixed {
		radio("", unset, !n.has)
	}
	d.b.WriteString("</div>")
}

// entry writes one entry of the list n.
func (d *drawer) entry(n, e *node) {
	id, texts := d.take(e.Pointer)
	kind := e.kind
	if e.unfit {
		kind = gone
	}
	fmt.Fprintf(&d.b, "<div class=\"entry\" data-k=\"%s\"%s><div class=\"row\">", kind, stored(e))
	if e.unfit {
		fmt.Fprintf(&d.b, "<p class=\"fall\">The template does not allow this value here. The document holds: %s</p>", html.EscapeString(asJSON(e.value)))
	} else {
		d.single(e, id)
	}
	d.b.WriteString("<button type=\"button\" class=\"btn\" data-act=\"drop\">Remove</button></div>")
	d.errors(texts, id)
	d.b.WriteString("</div>")
}

// item writes one item of a list of objects.
func (d *drawer) item(it *node, one string) {
	id, texts := d.take(it.Pointer)
	kind := Group
	if it.unfit {
		kind = gone
	}
	fmt.Fprintf(&d.b, "<fieldset class=\"item\" data-k=\"%s\"%s><legend>%s</legend>", kind, stored(it), html.EscapeString(it.Label))
	if it.unfit {
		fmt.Fprintf(&d.b, "<p class=\"fall\">The template does not allow this value here. The document holds: %s</p>", html.EscapeString(asJSON(it.value)))
	}
	for _, f := range it.sub {
		d.widget(f)
	}
	d.errors(texts, id)
	fmt.Fprintf(&d.b, "<button type=\"button\" class=\"btn\" data-act=\"drop\">Remove this %s</button></fieldset>", html.EscapeString(one))
}

// take gives the problems at the pointer p and the ID that names them, and takes them off the list.
func (d *drawer) take(p string) (id string, texts []string) {
	if texts = d.problems[p]; p == "" || len(texts) == 0 {
		return "", nil
	}
	delete(d.problems, p)
	d.names++
	return "e" + strconv.Itoa(d.names), texts
}

// errors writes problems; id names them for their control.
func (d *drawer) errors(texts []string, id string) {
	if len(texts) == 0 {
		return
	}
	if id != "" {
		id = " id=\"" + id + "\""
	}
	fmt.Fprintf(&d.b, "<div class=\"err\" role=\"alert\"%s>", id)
	for _, t := range texts {
		fmt.Fprintf(&d.b, "<p>%s</p>", html.EscapeString(t))
	}
	d.b.WriteString("</div>")
}

// invalid gives the attributes of a control whose problems have the ID id.
func invalid(id string) string {
	if id == "" {
		return ""
	}
	return " aria-invalid=\"true\" aria-describedby=\"" + id + "\""
}

// stored gives the attribute with the value that n was drawn from: of a group or a list only an empty one, for the
// others come back from their own fields.
func stored(n *node) string {
	if !n.has {
		return ""
	}
	if !n.unfit {
		switch x := n.value.(type) {
		case map[string]any:
			if n.kind == Group && len(x) > 0 {
				return ""
			}
		case []any:
			if (n.kind == List || n.kind == Items) && len(x) > 0 {
				return ""
			}
		}
	}
	return " data-v=\"" + html.EscapeString(asJSON(n.value)) + "\""
}

// shown gives a plain value as its control shows it.
func shown(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return asJSON(v)
}

func asJSON(v any) string {
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false) // each use escapes for HTML
	_ = e.Encode(v)        // it came from JSON
	return strings.TrimSuffix(b.String(), "\n")
}

// label gives the name of a field in words: estimate_min is "Estimate min".
func label(name string) string {
	if name == "id" || name == "sipoc" {
		return strings.ToUpper(name)
	}
	s := strings.Join(strings.FieldsFunc(name, func(r rune) bool { return r == '_' || r == '-' }), " ")
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return name
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// singular gives what one item of the list name is called: a criterion of criteria.
func singular(name string) string {
	s := strings.ToLower(label(name))
	switch {
	case s == "criteria":
		return "criterion"
	case strings.HasSuffix(s, "ies"):
		return strings.TrimSuffix(s, "ies") + "y"
	case strings.HasSuffix(s, "s") && !strings.HasSuffix(s, "ss"):
		return strings.TrimSuffix(s, "s")
	}
	return "item"
}

// itemLabel gives the title of the item number i with the fields fs: its label, or the first field that names it.
func itemLabel(fs []*node, one string, i int) string {
	for _, k := range []string{"label", "title", "name", "key", "id"} {
		for _, f := range fs {
			if s, _ := f.value.(string); f.Name == k && s != "" {
				return s
			}
		}
	}
	return label(one) + " " + strconv.Itoa(i+1)
}
