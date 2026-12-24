// Package docs is SE's documentation as one page (PG15): the learning path, and one entry for each topic of se help. It has
// no text of its own but the names of the chapters. It opens no file: its inputs come from who makes the page.
package docs

import (
	"regexp"
	"slices"
	"strings"

	"se/internal/help"
	"se/internal/pages/data"
	"se/internal/pages/frame"
	"se/internal/said"
)

// Name is the name of the page: se snapshot docs.
const Name = "docs"

// Input is what the page shows.
type Input struct {
	Entries []help.Entry // in the order of se help
	Path    []byte       // the Markdown of the learning path; nil: the chapter is not there
}

// chapter is one chapter with the kinds of the entries in it.
type chapter struct {
	slug, title string
	kinds       []string
}

// chapters are the chapters after the learning path, in their order.
func chapters() []chapter {
	return []chapter{
		{"commands", "Commands", []string{"command"}},
		{"settings", "Settings", []string{"parameter", "guard"}},
		{"glossary", "Glossary", []string{"term", "topic"}},
		{"rules", "Rules and errors", []string{"rule", "error"}},
		{"templates", "Templates", []string{"template", "field"}},
	}
}

// PathFile is the learning path in the repository of SE; its front matter has the kind PathKind.
const (
	PathFile = "stories/README.md"
	PathKind = "kind: learning-path"
	pathDir  = said.Source + "/blob/main/stories/"
	pathSlug = "learning-path"
)

// Page gives the entry of the page list: read gives the inputs at each snapshot.
func Page(read func(data.Ask) (Input, error)) data.Page {
	return data.Page{Name: Name, Kind: data.Vault, Document: true, Rule: data.HoldsAll{},
		Content: func(ask data.Ask) (frame.Page, error) {
			in, err := read(ask)
			if err != nil {
				return frame.Page{}, err
			}
			return Content(in)
		}}
}

// Content gives the page as Markdown notes: one for each chapter, with a heading for each topic. A topic with entries of two
// kinds has one heading, in the chapter of its first kind, with both texts, as se help answers it. A chapter with nothing in it is
// left out.
func Content(in Input) (frame.Page, error) {
	out := frame.Page{Title: "SE documentation"}
	if len(in.Path) > 0 {
		out.Views = append(out.Views, frame.View{Note: frame.Note{Slug: pathSlug, Title: "Learning path", Body: path(string(in.Path))}})
	}
	topics := group(in.Entries)
	at := map[string]string{} // a topic in lower case -> the link to its heading
	for _, c := range chapters() {
		for _, es := range topics {
			if slices.Contains(c.kinds, es[0].Kind) {
				at[strings.ToLower(es[0].Topic)] = "[[" + c.slug + "#" + es[0].Topic + "|" + es[0].Topic + "]]"
			}
		}
	}
	for _, c := range chapters() {
		var b strings.Builder
		for _, es := range topics {
			if slices.Contains(c.kinds, es[0].Kind) {
				entry(&b, es, at)
			}
		}
		if b.Len() > 0 {
			out.Views = append(out.Views, frame.View{Note: frame.Note{Slug: c.slug, Title: c.title, Body: b.String()}})
		}
	}
	return out, nil
}

// group gives the entries by topic, in the order of their first entry.
func group(es []help.Entry) (topics [][]help.Entry) {
	at := map[string]int{}
	for _, e := range es {
		k := strings.ToLower(e.Topic)
		if i, ok := at[k]; ok {
			topics[i] = append(topics[i], e)
			continue
		}
		at[k] = len(topics)
		topics = append(topics, []help.Entry{e})
	}
	return topics
}

// entry writes the heading of one topic: Help's text of each entry, how to reach it, and the topics it sees.
func entry(b *strings.Builder, es []help.Entry, at map[string]string) {
	b.WriteString("## " + es[0].Topic + "\n\n")
	var see []string
	for _, e := range es {
		b.WriteString(plain(e.Text) + "\n\n")
		if r := help.Reach(e); r != "" {
			b.WriteString(plain(r) + "\n\n")
		}
		for _, s := range e.See {
			link := at[strings.ToLower(s)]
			if link == "" {
				link = plain(s)
			}
			if !strings.EqualFold(s, e.Topic) && !slices.Contains(see, link) {
				see = append(see, link)
			}
		}
	}
	if len(see) > 0 {
		b.WriteString("See " + strings.Join(see, ", ") + ".\n\n")
	}
}

// plain writes a text of the help so that Markdown shows it as it is.
func plain(s string) string {
	return strings.NewReplacer("\\", "\\\\", "<", "\\<", "*", "\\*", "_", "\\_", "`", "\\`", "[", "\\[", "]", "\\]", "|", "\\|", "#", "\\#", "$", "\\$", "~", "\\~", "^", "\\^").Replace(s)
}

// authors starts what the learning path holds for the authors of the stories; the page ends before it.
const authors = "**Decisions and open points**"

var (
	wiki  = regexp.MustCompile(`\[\[([^\]|#]+)\|([^\]]+)\]\]`)
	local = regexp.MustCompile(`\]\(([^)#:\s]+)\)`)
)

// path gives the learning path without its front matter and its title. A link to another file leads to it on GitHub.
func path(src string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if rest, ok := strings.CutPrefix(src, "---\n"); ok {
		if _, body, found := strings.Cut(rest, "\n---\n"); found {
			src = body
		}
	}
	src, _, _ = strings.Cut(strings.TrimSpace(src), authors)
	if strings.HasPrefix(src, "# ") {
		_, src, _ = strings.Cut(src, "\n")
	}
	src = wiki.ReplaceAllString(src, "[$2]("+pathDir+"$1.md)")
	return strings.TrimSpace(local.ReplaceAllString(src, "]("+pathDir+"$1)"))
}
