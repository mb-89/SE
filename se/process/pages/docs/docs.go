// Package docs is SE's documentation as one page (PG15): the learning path, and one entry for each topic of se help. It has
// no text of its own but the names of the chapters. It opens no file: its inputs come from who makes the page.
package docs

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	"se/internal/help"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/sheet"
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

// Page gives the entry of the page list: read gives the inputs at each snapshot.
func Page(read func(data.Ask) (Input, error)) data.Page {
	return data.Page{Name: Name, Kind: data.Ready, Document: true, Rule: data.HoldsAll{},
		Bytes: func(ask data.Ask, _ map[string]string) ([]byte, error) {
			in, err := read(ask)
			if err != nil {
				return nil, err
			}
			p, err := Content(in)
			if err != nil {
				return nil, err
			}
			return p.HTML(), nil
		}}
}

// Content gives the page. A topic with entries of two kinds is one row, in the chapter of its first kind, with both texts, as
// se help answers it. A chapter with nothing in it is left out.
func Content(in Input) (sheet.Page, error) {
	out := sheet.Page{Title: "SE documentation"}
	if len(in.Path) > 0 {
		out.Parts = append(out.Parts, sheet.Part{Slug: "chapter-path", Title: "Learning path", Body: markdown(string(in.Path))})
	}
	topics, slugs, err := group(in.Entries)
	if err != nil {
		return sheet.Page{}, err
	}
	for _, c := range chapters() {
		p := sheet.Part{Slug: "chapter-" + c.slug, Title: c.title}
		for _, es := range topics {
			if slices.Contains(c.kinds, es[0].Kind) {
				p.Rows = append(p.Rows, row(es, slugs))
			}
		}
		if len(p.Rows) > 0 {
			p.Count = strconv.Itoa(len(p.Rows))
			out.Parts = append(out.Parts, p)
		}
	}
	return out, nil
}

// unsafe are the characters of a topic that its address does not keep.
var unsafe = regexp.MustCompile(`[^a-z0-9._]+`)

// group gives the entries by topic, in the order of their first entry, and the slug of each topic in lower case. Two topics
// with one slug are refused: a link would lead to the wrong one.
func group(es []help.Entry) (topics [][]help.Entry, slugs map[string]string, err error) {
	at, by := map[string]int{}, map[string]string{}
	slugs = map[string]string{}
	for _, e := range es {
		k := strings.ToLower(e.Topic)
		if i, ok := at[k]; ok {
			topics[i] = append(topics[i], e)
			continue
		}
		s := unsafe.ReplaceAllString(k, "-")
		if by[s] != "" {
			return nil, nil, msg.Refuse(errid.PagesTopics, "the topics "+by[s]+" and "+e.Topic+" have one address, "+s,
				"each topic of the help has an address of its own", "give one of the two topics another name")
		}
		by[s], slugs[k], at[k] = e.Topic, s, len(topics)
		topics = append(topics, []help.Entry{e})
	}
	return topics, slugs, nil
}

// row gives the row of one topic: Help's text of each entry, how to reach it, and the topics it sees.
func row(es []help.Entry, slugs map[string]string) sheet.Row {
	var b strings.Builder
	var see []string
	for _, e := range es {
		b.WriteString(sheet.Para(e.Text))
		if r := help.Reach(e); r != "" {
			b.WriteString("<p class=\"how\">" + sheet.Text(r) + "</p>\n")
		}
		for _, s := range e.See {
			if !slices.Contains(see, s) && !strings.EqualFold(s, e.Topic) {
				see = append(see, s)
			}
		}
	}
	if len(see) > 0 {
		b.WriteString("<p class=\"how\">See ")
		for i, s := range see {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(link(s, slugs))
		}
		b.WriteString("</p>\n")
	}
	text := es[0].Purpose
	if text == "" {
		text = help.Sentence(es[0].Text)
	}
	return sheet.Row{Slug: slugs[strings.ToLower(es[0].Topic)], Name: es[0].Topic, Text: text, Body: b.String()}
}

// link leads to the topic s; a topic that Help does not have is its name alone.
func link(s string, slugs map[string]string) string {
	if at := slugs[strings.ToLower(s)]; at != "" {
		return "<a href=\"#" + at + "\">" + sheet.Text(s) + "</a>"
	}
	return sheet.Text(s)
}
