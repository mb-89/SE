package docs

import (
	"regexp"
	"strings"

	"se/internal/api"
	"se/internal/pages/sheet"
)

// PathFile is the learning path in the repository of SE; its front matter has the kind PathKind.
const (
	PathFile = "stories/README.md"
	PathKind = "kind: learning-path"
	pathDir  = api.Source + "/blob/main/stories/"
)

// authors starts what the learning path holds for the authors of the stories; the page ends before it.
const authors = "**Decisions and open points**"

var (
	inline = regexp.MustCompile("`([^`]+)`" + `|\*\*([^*]+)\*\*|\[\[([^\]|]+)\|([^\]]+)\]\]|\[([^\]]+)\]\(([^)\s]+)\)`)
	number = regexp.MustCompile(`^\d+\. `)
)

// markdown gives the part of Markdown that the learning path uses as HTML: headings, paragraphs, lists, code, bold text and
// links. The first heading goes: the chapter has it.
func markdown(src string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if rest, ok := strings.CutPrefix(src, "---\n"); ok {
		if _, body, found := strings.Cut(rest, "\n---\n"); found {
			src = body
		}
	}
	src, _, _ = strings.Cut(src, authors)
	var b strings.Builder
	var para []string
	list := ""
	flush := func() {
		if len(para) == 0 {
			return
		}
		text := spans(strings.Join(para, "\n"))
		if list != "" {
			b.WriteString("<li>" + text + "</li>\n")
		} else {
			b.WriteString("<p>" + text + "</p>\n")
		}
		para = nil
	}
	end := func() {
		if flush(); list != "" {
			b.WriteString("</" + list + ">\n")
			list = ""
		}
	}
	item := func(tag, text string) {
		if flush(); list != tag {
			end()
			b.WriteString("<" + tag + ">\n")
			list = tag
		}
		para = []string{text}
	}
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines); i++ {
		l := strings.TrimSpace(lines[i])
		switch {
		case strings.HasPrefix(l, "```"):
			end()
			var code []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				code = append(code, lines[i])
			}
			b.WriteString("<pre>" + sheet.Text(strings.Join(code, "\n")) + "</pre>\n")
		case strings.HasPrefix(l, "# "):
			end()
		case strings.HasPrefix(l, "## "):
			end()
			b.WriteString("<h3>" + spans(l[3:]) + "</h3>\n")
		case strings.HasPrefix(l, "### "):
			end()
			b.WriteString("<h4>" + spans(l[4:]) + "</h4>\n")
		case strings.HasPrefix(l, "- "):
			item("ul", l[2:])
		case number.MatchString(l):
			item("ol", number.ReplaceAllString(l, ""))
		case l == "":
			flush()
		default:
			if list != "" && len(para) == 0 {
				end()
			}
			para = append(para, l)
		}
	}
	end()
	return b.String()
}

// spans gives a text with its code, its bold parts and its links. A link inside the repository leads to it on GitHub.
func spans(s string) string {
	var b strings.Builder
	at := 0
	for _, m := range inline.FindAllStringSubmatchIndex(s, -1) {
		b.WriteString(sheet.Text(s[at:m[0]]))
		part := func(i int) string { return s[m[2*i]:m[2*i+1]] }
		switch {
		case m[2] >= 0:
			b.WriteString("<code>" + sheet.Text(part(1)) + "</code>")
		case m[4] >= 0:
			b.WriteString("<strong>" + sheet.Text(part(2)) + "</strong>")
		case m[6] >= 0:
			b.WriteString(anchor(pathDir+part(3)+".md", part(4)))
		default:
			to := part(6)
			if strings.HasPrefix(to, "#") {
				b.WriteString(sheet.Text(part(5))) // a heading of the file itself, which the page shows with no address
				break
			}
			if !strings.Contains(to, "://") {
				to = pathDir + to
			}
			b.WriteString(anchor(to, part(5)))
		}
		at = m[1]
	}
	b.WriteString(sheet.Text(s[at:]))
	return b.String()
}

func anchor(to, text string) string {
	return "<a href=\"" + sheet.Text(to) + "\">" + sheet.Text(text) + "</a>"
}
