package pages

import (
	"fmt"
	"strings"
)

// Layout is stage 2: every check that needs the browser, decided on its snapshot (clipped, overflow, text size,
// requests, console, refusal). The stage 1 rules run again on the drawn markup of each view, since a script can
// draw or change the markup.
func Layout(s Snapshot, avail Availability, refusals []Refusal) []Finding {
	var out []Finding
	seen := map[Finding]bool{}
	add := func(f Finding) {
		f.Stage = 2
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	for _, v := range s.Views {
		view := fmt.Sprintf("%dpx %s", v.Width, v.Theme)
		if v.DocWidth > v.WinWidth+0.5 {
			add(Finding{Check: "overflow", Where: view, Msg: fmt.Sprintf("the page is %g px wide in a %g px window; it scrolls sideways", v.DocWidth, v.WinWidth)})
		}
		for _, e := range v.Elements {
			if why := clipped(e); why != "" {
				add(Finding{Check: "clipped", Where: e.Where, Msg: fmt.Sprintf("%q is cut off at %s: %s", e.Text, view, why)})
			}
			if e.Font > 0 && e.Font < 14 {
				add(Finding{Check: "text size", Where: e.Where, Msg: fmt.Sprintf("%q is %g px at %s; text is 14 px at least (DEC-U45)", e.Text, e.Font, view)})
			}
		}
		for _, r := range v.Requests {
			if r != v.Page && !strings.HasPrefix(r, "data:") && !strings.HasPrefix(r, "blob:") {
				add(Finding{Check: "requests", Where: view, Msg: "the page asked for " + r + "; it loads nothing from outside its file"})
			}
		}
		for _, e := range v.Errors {
			add(Finding{Check: "console", Where: view, Msg: e})
		}
		if v.HTML != "" {
			for _, f := range Static([]byte(v.HTML), avail) {
				add(f)
			}
		}
	}
	for _, r := range refusals {
		if f := refused(r, s.Refusals); f.Check != "" {
			add(f)
		}
	}
	return out
}

// clipped says why a shown text is cut off, or "" when it is not (K4). Tolerance: 1 px.
func clipped(e Element) string {
	if e.Hides[0] && e.Scroll[0] > e.Client[0]+1 {
		return fmt.Sprintf("its text is %g px wide in a %g px box that hides the rest", e.Scroll[0], e.Client[0])
	}
	if e.Hides[1] && e.Scroll[1] > e.Client[1]+1 {
		return fmt.Sprintf("its text is %g px high in a %g px box that hides the rest", e.Scroll[1], e.Client[1])
	}
	if len(e.Clip) == 4 {
		b, c := e.Box, e.Clip
		if b[0] < c[0]-1 || b[1] < c[1]-1 || b[0]+b[2] > c[0]+c[2]+1 || b[1]+b[3] > c[1]+c[3]+1 {
			return fmt.Sprintf("its box %v leaves the box %v of a parent that hides the rest", b, c)
		}
	}
	return ""
}

// refused checks one refusal (K7); its finding has no Check when the page showed all three texts.
func refused(r Refusal, shown []Shown) Finding {
	f := Finding{Check: "refusal", Where: r.Request}
	for _, s := range shown {
		if s.Request != r.Request {
			continue
		}
		if !s.Clicked {
			f.Msg = fmt.Sprintf(`no enabled control carries data-se-action="%s"; the refusal could not be tried`, r.Request)
			return f
		}
		var lack []string
		for _, part := range []struct{ name, text string }{{"cause", r.Cause}, {"expectation", r.Expectation}, {"remedy", r.Remedy}} {
			if !strings.Contains(s.Text, part.text) {
				lack = append(lack, fmt.Sprintf("the %s %q", part.name, part.text))
			}
		}
		if len(lack) == 0 {
			return Finding{}
		}
		f.Msg = "after SE refused it, the page does not show " + strings.Join(lack, " and ")
		return f
	}
	f.Msg = "the browser did not try this refusal"
	return f
}
