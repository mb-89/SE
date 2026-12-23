package review

import (
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/pages/frame"
)

var (
	localLink = regexp.MustCompile(`!?\[([^\]]*)\]\((?:[^):\s]+\.md(?:#[^)\s]*)?|[^)#:\s]+)\)`)
	wikiLink  = regexp.MustCompile(`!?\[\[(?:[^\]|]*\|)?([^\]|]+)\]\]`)
	noTitle   = strings.NewReplacer("[", "(", "]", ")", "|", "/")
)

// Document gives the Markdown document text of the file p as a page that a reader comments on, block by block (Story 15). The
// page goes to somebody who has no other file of the project, so a link to one shows its words alone. The fields before the
// text stand in the page too, for a reader has something to say on them.
func Document(p, text string) frame.Page {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	title, fields := strings.TrimSuffix(path.Base(p), ".md"), ""
	if rest, ok := strings.CutPrefix(text, "---\n"); ok {
		if head, body, found := strings.Cut(rest, "\n---\n"); found {
			text, fields = body, "```yaml\n"+head+"\n```\n\n"
			var f struct{ Title string }
			if yaml.Unmarshal([]byte(head), &f) == nil && f.Title != "" {
				title = f.Title
			}
		}
	}
	text = strings.TrimLeft(text, "\n")
	if first, rest, _ := strings.Cut(text, "\n"); strings.HasPrefix(first, "# ") {
		title, text = strings.TrimSpace(first[2:]), rest
	}
	lines, code := strings.Split(text, "\n"), false
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			code = !code
		}
		if !code {
			lines[i] = wikiLink.ReplaceAllString(localLink.ReplaceAllString(l, "$1"), "$1")
		}
	}
	title = noTitle.Replace(strings.Join(strings.Fields(title), " "))
	slug := fileNameForm(strings.TrimSuffix(path.Base(p), ".md"))
	if slug == "" || slug == "manifest" {
		slug = "document"
	}
	return frame.Page{Title: title,
		Views: []frame.View{{Note: frame.Note{Slug: slug, Title: title, Body: howTo + fields + strings.Join(lines, "\n")}}}}
}

// howTo tells a reader who does not know SE how a comment gets into the file and back.
const howTo = "> [!tip] To comment\n> Open ☰ at the top right, and in the line Comments press →. Write your name in the first field of that bar. Then press 💬 beside a paragraph, and write. " +
	"Save, in the same bar, gives you the file to send back. It works without a network.\n\n"
