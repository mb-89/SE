package templates

import "strings"

// Parts reads a Markdown body into the value that the work item templates check (#Part, PS2.6). It only splits:
// every rule on the parts is CUE's. A part has the text before its first heading of the next level ("lead"), those
// headings in order, one per line ("outline"), and one part per heading ("sections"). The body's parts are its
// "## " headings, theirs are "### ", and so on. A heading inside a fenced code block is text. A repeated heading
// gets " (2)", " (3)", ... so that no part is lost.
func Parts(body string) map[string]any {
	return parts(strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n"), 2)
}

func parts(lines []string, level int) map[string]any {
	mark := strings.Repeat("#", level) + " "
	var lead []string
	var names []string
	byName := map[string][]string{}
	cur := ""
	fence := false
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if !fence && level <= 6 && strings.HasPrefix(l, mark) {
			cur = strings.TrimSpace(l[len(mark):])
			base, n := cur, 1
			for _, seen := byName[cur]; seen; _, seen = byName[cur] {
				n++
				cur = base + " (" + itoa(n) + ")"
			}
			names = append(names, cur)
			byName[cur] = []string{}
			continue
		}
		if cur == "" {
			lead = append(lead, l)
		} else {
			byName[cur] = append(byName[cur], l)
		}
	}
	secs := map[string]any{}
	for _, n := range names {
		secs[n] = parts(byName[n], level+1)
	}
	return map[string]any{
		"lead":     strings.TrimSpace(strings.Join(lead, "\n")),
		"outline":  strings.Join(names, "\n"),
		"sections": secs,
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
