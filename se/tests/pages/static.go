package pages

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html"

	"se/internal/pages/frame"
)

// Static is stage 1: every check that reads the HTML file (and its CSS) with no browser. The checks are parse,
// viewport, offline, forbidden, labels, actions, unavailable and band; the design input's table says what each
// decides.
func Static(page []byte, avail Availability) []Finding {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return []Finding{{Check: "parse", Where: "page", Msg: "the page is no readable HTML: " + err.Error(), Stage: 1}}
	}
	s := &static{hidden: hiddenRules(doc)}
	s.parse(doc)
	s.viewport(doc)
	for _, l := range frame.Offline(page) {
		s.add("offline", "page", l)
	}
	walk(doc, s.element)
	for _, a := range actions(doc) {
		if ok, why := avail(a.Request); !ok {
			if !a.Disabled {
				s.add("unavailable", a.Where, fmt.Sprintf("%s is enabled, but SE refuses it: %s", a.Request, why))
			} else if a.Why == "" {
				s.add("unavailable", a.Where, a.Request+" is disabled but gives no reason; give it a title or aria-describedby")
			}
		}
	}
	for _, band := range all(doc, func(n *html.Node) bool { return has(n, "data-top-band") }) {
		s.band(band)
	}
	return s.out
}

type static struct {
	hidden []cascadia.Sel
	out    []Finding
}

func (s *static) add(check, where, msg string) {
	s.out = append(s.out, Finding{Check: check, Where: where, Msg: msg, Stage: 1})
}

func (s *static) parse(doc *html.Node) {
	if h := first(doc, tag("html")); h == nil || strings.TrimSpace(attr(h, "lang")) == "" {
		s.add("parse", "html", "the page gives no lang")
	}
	if t := first(doc, tag("title")); t == nil || strings.TrimSpace(text(t)) == "" {
		s.add("parse", "head", "the page has no title")
	}
}

// viewport (DEC-U45): a phone shows the page at its own width and lets the person zoom.
func (s *static) viewport(doc *html.Node) {
	m := first(doc, func(n *html.Node) bool { return n.Data == "meta" && strings.EqualFold(attr(n, "name"), "viewport") })
	if m == nil {
		s.add("viewport", "head", `no <meta name="viewport" content="width=device-width">; a phone shows the page as a desktop`)
		return
	}
	c := map[string]string{}
	for _, part := range strings.FieldsFunc(strings.ToLower(attr(m, "content")), func(r rune) bool { return r == ',' || r == ';' }) {
		k, v, _ := strings.Cut(part, "=")
		c[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	if c["width"] != "device-width" {
		s.add("viewport", "meta", "the viewport has no width=device-width")
	}
	if v, ok := c["user-scalable"]; ok && (v == "no" || v == "0") {
		s.add("viewport", "meta", "the viewport sets user-scalable="+v+"; a person must be able to zoom")
	}
	if v, ok := c["maximum-scale"]; ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f < 2 {
			s.add("viewport", "meta", "the viewport sets maximum-scale="+v+"; a person must be able to zoom to 2 at least")
		}
	}
}

var forbiddenTags = map[string]string{
	"iframe": "an <iframe> loads another page",
	"object": "an <object> loads another file",
	"embed":  "an <embed> loads another file",
	"base":   "a <base> changes every address of the page",
}

var nameRE = regexp.MustCompile(`^[a-z][a-z0-9-]*(/[a-z][a-z0-9-]*)+$`)

// element runs the per-element rules: forbidden, labels, actions.
func (s *static) element(n *html.Node) {
	w := where(n)
	if why, ok := forbiddenTags[n.Data]; ok {
		s.add("forbidden", w, why)
	}
	if n.Data == "meta" && strings.EqualFold(attr(n, "http-equiv"), "refresh") {
		s.add("forbidden", w, `a <meta http-equiv="refresh"> moves the person away`)
	}
	for _, a := range n.Attr {
		if len(a.Key) > 2 && strings.HasPrefix(a.Key, "on") {
			s.add("forbidden", w, "the handler attribute "+a.Key+" runs code from the markup; add a listener in the script")
		}
		switch a.Key {
		case "href", "src", "action", "formaction", "xlink:href":
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(a.Val)), "javascript:") {
				s.add("forbidden", w, "a javascript: address in "+a.Key)
			}
		}
	}
	if control(n) && !s.ownHidden(n) && name(n) == "" {
		s.add("labels", w, "the control has no name: give it text, aria-label, aria-labelledby, title or a <label>")
	}
	if n.Data == "form" && !has(n, "data-se-action") {
		s.add("actions", w, "the form sends without a request name; mark it data-se-action=\"area/verb\"")
	}
	if has(n, "formaction") {
		s.add("actions", w, "formaction sends past SE's request names; use data-se-action=\"area/verb\"")
	}
	if has(n, "data-se-action") && !nameRE.MatchString(attr(n, "data-se-action")) {
		s.add("actions", w, fmt.Sprintf("the request name %q is not area/verb", attr(n, "data-se-action")))
	}
}

// band (K9): the band shows only Home, the breadcrumbs, the tabs and the menu. A wrapper that shows nothing of
// its own is looked into.
func (s *static) band(b *html.Node) {
	for c := b.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || s.isHidden(c) || bandPart(c) {
			continue
		}
		if own(c) != "" || control(c) {
			label := name(c)
			if label == "" {
				label = own(c)
			}
			s.add("band", where(c), fmt.Sprintf("the band shows %q; it holds only Home, the breadcrumbs, the tabs and the menu", label))
			continue
		}
		s.band(c)
	}
}

func bandPart(n *html.Node) bool {
	return strings.EqualFold(attr(n, "aria-label"), "home") || has(n, "data-top-band-path") ||
		attr(n, "role") == "tablist" || has(n, "data-menu-button")
}

// ownHidden: the element's own markup does not show it (hidden, the browser's mark, or a style attribute). A
// control so hidden is not shown and needs no name; a script that shows it is checked on the drawn page.
func (s *static) ownHidden(n *html.Node) bool {
	if has(n, "hidden") || has(n, "data-se-kit-hidden") {
		return true
	}
	st := strings.ReplaceAll(strings.ToLower(attr(n, "style")), " ", "")
	return strings.Contains(st, "display:none") || strings.Contains(st, "visibility:hidden")
}

// isHidden: the element is not shown, by its own markup or by a page CSS rule outside @media.
func (s *static) isHidden(n *html.Node) bool {
	if s.ownHidden(n) {
		return true
	}
	for _, sel := range s.hidden {
		if sel.Match(n) {
			return true
		}
	}
	return false
}

var (
	cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	hidesDecl  = regexp.MustCompile(`(?i)(^|;|\s)(display\s*:\s*none|visibility\s*:\s*hidden)\s*(!important)?\s*(;|$)`)
)

// hiddenRules gives the selectors of the page's top-level CSS rules that hide: display: none or visibility:
// hidden. A rule in an at-rule (@media, @supports) and a selector with a pseudo-class are left to stage 2.
func hiddenRules(doc *html.Node) []cascadia.Sel {
	var sels []cascadia.Sel
	for _, st := range all(doc, tag("style")) {
		css := cssComment.ReplaceAllString(text(st), "")
		depth, start, prelude := 0, 0, ""
		for i, r := range css {
			switch r {
			case '{':
				if depth == 0 {
					prelude, start = strings.TrimSpace(css[start:i]), i+1
				}
				depth++
			case '}':
				depth--
				if depth == 0 {
					body := css[start:i]
					if !strings.HasPrefix(prelude, "@") && hidesDecl.MatchString(strings.TrimSpace(body)) {
						for _, one := range strings.Split(prelude, ",") {
							if strings.Contains(one, ":") {
								continue
							}
							if sel, err := cascadia.Parse(strings.TrimSpace(one)); err == nil {
								sels = append(sels, sel)
							}
						}
					}
					start = i + 1
				}
				if depth < 0 {
					depth = 0
				}
			}
		}
	}
	return sels
}

// Actions lists the page's actions from SE's marker data-se-action (K10), in the order of the page. A marked form
// is one action; its label is its first button's.
func Actions(page []byte) []Action {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil
	}
	return actions(doc)
}

func actions(doc *html.Node) []Action {
	var out []Action
	walk(doc, func(n *html.Node) {
		if !has(n, "data-se-action") {
			return
		}
		ctl := n
		if n.Data == "form" {
			if b := first(n, func(c *html.Node) bool { return c != n && (c.Data == "button" || attr(c, "type") == "submit") }); b != nil {
				ctl = b
			}
		}
		a := Action{Request: attr(n, "data-se-action"), Label: name(ctl), Where: where(n), Disabled: disabled(ctl)}
		if a.Disabled {
			a.Why = strings.TrimSpace(attr(ctl, "title"))
			if a.Why == "" {
				a.Why = described(doc, ctl)
			}
		}
		out = append(out, a)
	})
	return out
}

func disabled(n *html.Node) bool {
	if attr(n, "aria-disabled") == "true" {
		return true
	}
	for p := n; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && has(p, "disabled") && (p == n || p.Data == "fieldset") {
			return true
		}
	}
	return false
}

func described(doc *html.Node, n *html.Node) string {
	var parts []string
	for _, id := range strings.Fields(attr(n, "aria-describedby")) {
		if d := first(doc, func(c *html.Node) bool { return attr(c, "id") == id }); d != nil {
			parts = append(parts, strings.TrimSpace(text(d)))
		}
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

var controlRoles = map[string]bool{"button": true, "link": true, "tab": true, "checkbox": true, "radio": true,
	"menuitem": true, "switch": true, "textbox": true, "combobox": true}

// control: an element a person acts on.
func control(n *html.Node) bool {
	switch n.Data {
	case "button", "select", "textarea", "summary":
		return true
	case "a":
		return has(n, "href")
	case "input":
		return !strings.EqualFold(attr(n, "type"), "hidden")
	}
	return controlRoles[attr(n, "role")]
}

// name is the control's accessible name, in the order of the accessible name rules (shortened): aria-labelledby,
// aria-label, a <label>, its text or an image's alt, a button input's value, title.
func name(n *html.Node) string {
	root := n
	for root.Parent != nil {
		root = root.Parent
	}
	if ids := strings.Fields(attr(n, "aria-labelledby")); len(ids) > 0 {
		var parts []string
		for _, id := range ids {
			if l := first(root, func(c *html.Node) bool { return attr(c, "id") == id }); l != nil {
				parts = append(parts, strings.TrimSpace(text(l)))
			}
		}
		if s := strings.TrimSpace(strings.Join(parts, " ")); s != "" {
			return s
		}
	}
	if s := strings.TrimSpace(attr(n, "aria-label")); s != "" {
		return s
	}
	if id := attr(n, "id"); id != "" && (n.Data == "input" || n.Data == "select" || n.Data == "textarea") {
		if l := first(root, func(c *html.Node) bool { return c.Data == "label" && attr(c, "for") == id }); l != nil {
			if s := strings.TrimSpace(text(l)); s != "" {
				return s
			}
		}
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Data == "label" {
			if s := strings.TrimSpace(text(p)); s != "" {
				return s
			}
		}
	}
	if n.Data != "input" && n.Data != "select" && n.Data != "textarea" {
		if s := strings.Join(strings.Fields(text(n)), " "); s != "" {
			return s
		}
		if img := first(n, tag("img")); img != nil && strings.TrimSpace(attr(img, "alt")) != "" {
			return strings.TrimSpace(attr(img, "alt"))
		}
	}
	if n.Data == "input" {
		switch strings.ToLower(attr(n, "type")) {
		case "submit", "button", "reset":
			if s := strings.TrimSpace(attr(n, "value")); s != "" {
				return s
			}
		}
	}
	return strings.TrimSpace(attr(n, "title"))
}

// where names an element as the browser script does: tag#id.class.class.
func where(n *html.Node) string {
	w := n.Data
	if id := attr(n, "id"); id != "" {
		w += "#" + id
	}
	if c := strings.Fields(attr(n, "class")); len(c) > 0 {
		w += "." + strings.Join(c, ".")
	}
	return w
}

// The tree helpers.

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func has(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

func tag(name string) func(*html.Node) bool { return func(n *html.Node) bool { return n.Data == name } }

// walk calls f on each element in document order.
func walk(n *html.Node, f func(*html.Node)) {
	if n.Type == html.ElementNode {
		f(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, f)
	}
}

func all(n *html.Node, ok func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	walk(n, func(c *html.Node) {
		if ok(c) {
			out = append(out, c)
		}
	})
	return out
}

func first(n *html.Node, ok func(*html.Node) bool) *html.Node {
	if l := all(n, ok); len(l) > 0 {
		return l[0]
	}
	return nil
}

// text is the text of the element and its children; script and style text are code, not text.
func text(n *html.Node) string {
	var b strings.Builder
	var rec func(*html.Node)
	rec = func(c *html.Node) {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
		if c.Type == html.ElementNode && (c.Data == "script" || c.Data == "template") {
			return
		}
		for k := c.FirstChild; k != nil; k = k.NextSibling {
			rec(k)
		}
	}
	rec(n)
	return b.String()
}

// own is the element's own text, without its children's.
func own(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
