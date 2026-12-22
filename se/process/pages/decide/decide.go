// Package decide draws the page on which a person decides (PG4): one card for each decision, one Send for all answers, and
// a panel that says what will happen. In a file the buttons are off.
package decide

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"slices"
	"strings"
	"time"

	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/sedoc"
	"se/process/pages/form"
)

//go:embed page.css
var css string

//go:embed page.js
var script string

// Drawing is what the page shows.
type Drawing struct {
	Name, Title, Lead string // of the page: "retro", "Retro 4", and one sentence for its bottom line
	Item              string // which one it is about; "" for the newest
	Served            bool
	Decisions         []data.Decision
	// After a confirm: what became of each answer, the answers that were not taken, and what SE says.
	Outcomes []data.Outcome
	Left     []data.Answer
	Says     string
	Failed   bool
}

// Page gives the page p, whose Decisions say what it asks, with its bytes.
func Page(p data.Page, tokens json.RawMessage) data.Page {
	p.Kind, p.Rule = data.Ready, data.HoldsAll{}
	p.Bytes = func(ask data.Ask, choices map[string]string) ([]byte, error) {
		ask.Item = choices[form.Item]
		ds, err := p.Decisions(ask)
		if err != nil {
			return nil, err
		}
		return Draw(Drawing{Name: p.Name, Title: p.Title, Lead: p.Lead, Item: ask.Item, Served: ask.Served, Decisions: ds}, tokens)
	}
	return p
}

var esc = html.EscapeString

// alone says whether d has a button of its own: it takes only a yes, and it is the only one, or its button says it all.
func alone(d data.Decision, n int) bool {
	return len(d.Acts) == 1 && d.Acts[0] == data.ActBless && (n == 1 || d.Direct)
}

func open(d data.Decision) bool { return d.Off == "" && (d.Answer == nil || !d.Answer.Closes()) }

// Draw gives the finished page.
func Draw(d Drawing, tokens json.RawMessage) ([]byte, error) {
	var b strings.Builder
	waits, choices := 0, false
	for _, x := range d.Decisions {
		if open(x) {
			waits++
			choices = choices || !alone(x, len(d.Decisions))
		}
	}
	fmt.Fprintf(&b, "<main data-mode=\"%s\" data-page=\"%s\" data-item=\"%s\">\n<h1>%s</h1>\n", map[bool]string{true: "send", false: "file"}[d.Served], esc(d.Name), esc(d.Item), esc(d.Title))
	state := map[bool]string{true: "Nothing waits for you here.", false: fmt.Sprintf("%d decisions wait for you.", waits)}[waits == 0]
	if waits == 1 {
		state = "1 decision waits for you."
	}
	fmt.Fprintf(&b, "<div class=\"bluf\"><strong>Bottom line</strong> %s</div>\n", esc(strings.TrimSpace(d.Lead+" "+state)))
	if !d.Served && waits > 0 {
		page := "se open " + d.Name
		if d.Item != "" {
			page += " --item " + d.Item
		}
		fmt.Fprintf(&b, "<p class=\"off\">To act, open this page with SE: <code>%s</code></p>\n", esc(page))
	}
	for _, x := range d.Decisions {
		card(&b, d, x)
	}
	class := ""
	if d.Failed {
		class = " class=\"bad\""
	}
	fmt.Fprintf(&b, "<div class=\"act\">")
	if choices {
		fmt.Fprintf(&b, "<button type=\"button\" id=\"se-act\" data-se-action=\"page/decide\"%s>Send</button>", off(!d.Served))
	}
	says := d.Says
	if says == "" && waits > 0 {
		says = "Nothing sent yet."
	}
	fmt.Fprintf(&b, "<span id=\"se-says\" role=\"status\"%s>%s</span></div>\n</main>\n", class, esc(says))
	b.WriteString("<dialog id=\"se-panel\" aria-labelledby=\"se-panel-title\"><h2 id=\"se-panel-title\">Confirm</h2><ul></ul><div class=\"row\">" +
		"<button type=\"button\" id=\"se-yes\">Confirm</button><button type=\"button\" id=\"se-no\" class=\"quiet\">Cancel</button></div></dialog>\n")
	b.WriteString("<script>\n" + script + "</script>\n")
	s := sedoc.Shell{Doc: sedoc.Doc{ID: d.Name, Instance: map[string]any{}}, Title: d.Title, Tokens: tokens, CSS: form.Base + css, Body: []byte(b.String())}
	page, err := s.Page()
	if err != nil {
		return nil, err
	}
	return data.Dictate(page), nil
}

func off(is bool) string { return map[bool]string{true: " disabled"}[is] }

// card writes one decision: what it is about, what was said, and the choices while it is open.
func card(b *strings.Builder, d Drawing, x data.Decision) {
	fmt.Fprintf(b, "<section class=\"card\" data-id=\"%s\" data-version=\"%s\">\n<h2>%s</h2>\n", esc(x.ID), esc(x.Version), esc(x.Title))
	if x.Says != "" {
		fmt.Fprintf(b, "<p>%s</p>\n", esc(x.Says))
	}
	if len(x.Facts) > 0 {
		b.WriteString("<ul>")
		for _, f := range x.Facts {
			b.WriteString("<li>" + esc(f) + "</li>")
		}
		b.WriteString("</ul>\n")
	}
	if a := x.Answer; a != nil {
		said(b, x, *a)
	}
	if i := slices.IndexFunc(d.Outcomes, func(o data.Outcome) bool { return o.ID == x.ID }); i >= 0 && d.Outcomes[i].Refusal != nil {
		b.WriteString("<div class=\"refused\" role=\"alert\">")
		for _, l := range Refusal(d.Outcomes[i].Refusal) {
			b.WriteString("<p>" + esc(l) + "</p>")
		}
		b.WriteString("</div>\n")
	}
	if !open(x) {
		if x.Off != "" && (x.Answer == nil || !x.Answer.Closes()) {
			fmt.Fprintf(b, "<p class=\"off\">%s</p>\n", esc(Sentence(x.Off)))
		}
		b.WriteString("</section>\n")
		return
	}
	var left data.Answer
	if i := slices.IndexFunc(d.Left, func(a data.Answer) bool { return a.ID == x.ID }); i >= 0 {
		left = d.Left[i]
	}
	single, no := alone(x, len(d.Decisions)), off(!d.Served)
	if !single {
		b.WriteString("<div class=\"choices\" role=\"radiogroup\" aria-label=\"" + esc(x.Title) + "\">\n")
		pick := func(act, option, text, tag string) {
			on := ""
			if left.Act == act && left.Option == option {
				on = " checked"
			}
			if tag != "" {
				tag = " <small>" + tag + "</small>"
			}
			fmt.Fprintf(b, "<label><input type=\"radio\" name=\"d-%s\" data-act=\"%s\" data-option=\"%s\"%s%s><span>%s%s</span></label>\n", esc(x.ID), act, esc(option), on, no, esc(text), tag)
		}
		pick("", "", "Not yet", "")
		for _, act := range []string{data.ActBless, data.ActPick, data.ActDecline, data.ActAsk} {
			if !slices.Contains(x.Acts, act) {
				continue
			}
			switch act {
			case data.ActBless:
				text := x.Yes()
				for _, o := range x.Options {
					if o.ID == x.Suggest {
						text += ": " + o.Text
					}
				}
				tag := ""
				if x.Suggest != "" {
					tag = "recommended"
				}
				pick(act, "", text, tag)
			case data.ActPick:
				for _, o := range x.Options {
					if o.ID != x.Suggest {
						pick(act, o.ID, o.Text, "")
					}
				}
			case data.ActDecline:
				pick(act, "", "Decline", "")
			case data.ActAsk:
				pick(act, "", "Ask about it", "")
			}
		}
		b.WriteString("</div>\n")
	}
	if !single || x.Reason != "" {
		label := x.Reason
		if label == "" {
			label = "Comment"
		}
		fmt.Fprintf(b, "<label class=\"text\"><span>%s</span><textarea rows=\"1\" autocomplete=\"off\"%s>\n%s</textarea></label>\n", esc(label), no, esc(left.Text))
	}
	if single {
		fmt.Fprintf(b, "<button type=\"button\" class=\"one\" data-se-action=\"page/decide\"%s>%s</button>\n", no, esc(x.Yes()))
	}
	b.WriteString("</section>\n")
}

// said writes what the person said before: what, who and when, and the text.
func said(b *strings.Builder, x data.Decision, a data.Answer) {
	class := "said"
	if a.Closes() {
		class += " closed"
	}
	fmt.Fprintf(b, "<div class=\"%s\"><p><strong>%s</strong></p>", class, esc(x.Did(a)))
	if a.Text != "" {
		fmt.Fprintf(b, "<p>%s</p>", esc(a.Text))
	}
	var by []string
	if a.By != "" {
		by = append(by, esc(a.By))
	}
	if !a.At.IsZero() {
		at := a.At.UTC()
		by = append(by, "<time datetime=\""+at.Format(time.RFC3339)+"\">"+at.Format("2 Jan 2006, 15:04")+" UTC</time>")
	}
	if len(by) > 0 {
		fmt.Fprintf(b, "<p class=\"by\">%s</p>", strings.Join(by, " · "))
	}
	b.WriteString("</div>\n")
}

// Refusal gives the lines of a refusal: its cause, what was expected and the remedy, unchanged.
func Refusal(r *msg.Refusal) []string {
	return []string{Sentence(r.Cause), Sentence("Expected: " + r.Expectation), Sentence(r.Remedy)}
}

// Sentence gives s with a capital first and a full stop.
func Sentence(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + strings.TrimSuffix(s[1:], ".") + "."
}
