package publiccheck

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/dlclark/regexp2"
)

// TextRequest is one ask of `se public-check text`, the text verbs SE's scripts ask through
// scripts/public_check_door.py, so none of them keeps a detector of its own. Local is the text of
// the source's local list where it has one (the door reads it), so a request names no folder and
// a test answers it from its recording (tests/go_answers.py).
type TextRequest struct {
	Ask       string  `json:"ask"`
	Text      string  `json:"text,omitempty"`
	Title     string  `json:"title,omitempty"`
	Body      string  `json:"body,omitempty"`
	Local     *string `json:"local,omitempty"`
	Spans     []Span  `json:"spans,omitempty"`
	Author    string  `json:"author,omitempty"`
	Committer string  `json:"committer,omitempty"`
	Owner     string  `json:"owner,omitempty"`
}

// Span is one section of a templated body, as the template engine's parse names it.
type Span struct {
	Field string `json:"field"`
	First int    `json:"first"`
	Lines int    `json:"lines"`
}

// Finding is a refused finding, as the template engine answers one.
type Finding struct {
	Field    string `json:"field"`
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Fix      string `json:"fix"`
}

// Email is one e-mail address of a text, by the public list's email-address term: its line and
// its kind, `personal` where the term's filter flags it, `github-noreply` for a GitHub account's
// noreply address, `other` for the rest.
type Email struct {
	Line int    `json:"line"`
	Kind string `json:"kind"`
}

// PrivateRule is the rule a finding of a private term in a templated text names.
const PrivateRule = "private"

// ServeText answers one text request.
func ServeText(in io.Reader, out io.Writer) error {
	var request TextRequest
	decoder := json.NewDecoder(in)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return fmt.Errorf("the request is no text request: %w", err)
	}
	answer, err := Text(request)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(answer)
}

func localOf(request TextRequest) (*LocalList, error) {
	if request.Local == nil {
		return nil, nil
	}
	return ParseLocal(*request.Local, "")
}

// Text answers a text request.
func Text(request TextRequest) (any, error) {
	switch request.Ask {
	case "patterns":
		email := ""
		for _, p := range Generic {
			if p.Label == "email-address" {
				email = p.Regex.String()
			}
		}
		return map[string]string{"tracker_reference": TrackerReference, "attribution_trailer": AttributionTrailer,
			"message_address": MessageAddress, "email_address": email}, nil
	case "message":
		return map[string]any{"references": TrackerReferences(request.Text), "trailers": AttributionTrailers(request.Text),
			"addresses": MessageAddresses(request.Text), "emails": Emails(request.Text)}, nil
	case "github-owner":
		return map[string]bool{"made": MadeOnGitHubByOwner(request.Author, request.Committer, request.Owner)}, nil
	case "local":
		local, err := localOf(request)
		if err != nil {
			return nil, err
		}
		off := []string{}
		if local != nil {
			off = local.OffLabels()
		}
		return map[string]any{"found": local != nil, "off": off}, nil
	case "mask":
		local, err := localOf(request)
		if err != nil {
			return nil, err
		}
		text := request.Text
		for _, p := range Generic { // a generic one too, such as /home/user: still local
			if p.Label == "user-profile-path" {
				if text, err = p.Regex.Replace(text, "~", -1, -1); err != nil {
					return nil, err
				}
			}
		}
		return map[string]string{"text": Redact(text, Patterns(local))}, nil
	case "find":
		local, err := localOf(request)
		if err != nil {
			return nil, err
		}
		found := []map[string]any{}
		for _, m := range Matches(request.Text, Patterns(local)) {
			found = append(found, map[string]any{"line": m.Line, "column": m.Column, "label": m.Label})
		}
		return map[string]any{"found": found}, nil
	case "findings":
		local, err := localOf(request)
		if err != nil {
			return nil, err
		}
		return map[string]any{"findings": PrivateFindings(request.Title, request.Body, local, request.Spans)}, nil
	}
	return nil, fmt.Errorf("no ask %q: the asks are patterns, message, github-owner, local, mask, find and findings", request.Ask)
}

// Emails is every e-mail address of text by the public list's email-address term, each with its
// line and kind; every match counts, the term's filter only sorts them.
func Emails(text string) []Email {
	found := []Email{}
	runes := []rune(text)
	for _, p := range Generic {
		if p.Label != "email-address" {
			continue
		}
		each(p.Regex, runes, func(m *regexp2.Match) {
			kind := "other"
			if p.Accept(m) {
				kind = "personal"
			} else if strings.ToLower(m.GroupByNumber(2).String()) == "users.noreply.github.com" {
				kind = "github-noreply"
			}
			found = append(found, Email{lineOf(runes, m.Index), kind})
		})
	}
	return found
}

// PrivateFindings is a refused finding for every term of the check's lists (its public list and
// local where given) in a templated text's title or body: it names the field (the body's section
// that holds the line, by spans) and the list's label, never the term.
func PrivateFindings(title, body string, local *LocalList, spans []Span) []Finding {
	patterns := Patterns(local)
	found := []Finding{}
	seen := map[[2]string]bool{}
	for _, part := range []struct{ where, text string }{{"title", title}, {"body", body}} {
		for _, m := range Matches(part.text, patterns) {
			field := part.where
			if part.where == "body" && spans != nil {
				for _, span := range spans {
					if span.First <= m.Line && m.Line < span.First+span.Lines {
						field = span.Field
						break
					}
				}
			}
			key := [2]string{field, m.Label}
			if seen[key] {
				continue
			}
			seen[key] = true
			named := "the public list (" + m.Label + ")"
			if isLocalTerm(m.Label) {
				named = "the local list (" + LocalFile + " line " + strings.TrimPrefix(m.Label, "local-term:") + ")"
			}
			found = append(found, Finding{field, PrivateRule, "refuse",
				"holds a term of " + named + ": stop and ask the owner before anything is filed"})
		}
	}
	return found
}
