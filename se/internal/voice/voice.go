// Package voice is the module Voice (F32.h): it checks a message of the agent to the person against the prose rules of SE
// (se/internal/prose), as a document is checked. It is a pure function of the message. It keeps nothing, and the caller
// decides what a finding does.
package voice

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/prose"
	"se/internal/prose/issuerefs"
)

// The standard names of the module (the wiring).
const (
	Name         = "voice/check"
	SettingsName = "settings/effective"
)

// Run is the part of the module: it answers voice/check in each workspace that the hub opens.
func Run(h host.Host) (func(), error) {
	h.Each(func(_ string, hb sio.Hub) func() {
		p, err := hb.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		stop, err := Serve(p)
		if err != nil {
			return func() {}
		}
		return stop
	})
	return func() {}, nil
}

// Serve answers voice/check on the port p until stop.
func Serve(p sio.HubPort) (stop func(), err error) {
	return p.Answer(Name, func(ask msg.Message) ([]msg.Message, error) {
		r, ok := ask.(*msg.Request)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, Name+" got a "+msg.NameOf(ask)+" message", "a request", "send a request on "+Name)
		}
		text, _ := r.Args["text"].(string)
		found := Check(text, texts(r.Args["known"]))
		if looked, ok := r.Args["looked"].(bool); ok && !looked {
			found = append(found, Unchecked(text)...)
		}
		if len(found) == 0 {
			return nil, nil
		}
		set, err := p.Read(SettingsName)
		if err != nil {
			return nil, err
		}
		var out []msg.Message
		for _, f := range leveled(found, set, r.Session) {
			out = append(out, &f)
		}
		return out, nil
	})
}

// texts gives the texts of a list of a request.
func texts(v any) []string {
	var out []string
	list, _ := v.([]any)
	for _, x := range list {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// leveled gives the findings at the levels in force in the chat: its own, else the project's, else the default of the rule. A rule
// that is off has none. A message stands when the rule reads it, so block is the highest level of a finding.
func leveled(fs []msg.Finding, set sio.Value, chat string) []msg.Finding {
	own := api.ChatLevels(set, chat)
	var out []msg.Finding
	for _, f := range fs {
		level, ok := api.LevelOf(set, f.Rule, f.Severity)
		if l := own[api.LevelKey(f.Rule)]; l != "" {
			level, ok = l, l != "off"
		}
		if !ok {
			continue
		}
		if f.Severity = level; level == "block" {
			f.Severity = "critical"
		}
		out = append(out, f)
	}
	return out
}

var (
	codeSpan = regexp.MustCompile("`+[^`]*`+")
	mdLink   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	webLink  = regexp.MustCompile(`https?://[^\s<>|]*[^\s<>|.,;:!?)\]*_]`)
	quoted   = regexp.MustCompile(`"[^"]*[^"\s]"|“[^”]*”`)
	// notProse is a line of a quote, a table, a command or a rule between two parts.
	notProse = regexp.MustCompile(`^\s*(?:[>|$]|[-*_=]{3,}\s*$)`)
)

// said gives the prose of a message, one line for each line of it: code, tables, quotes and commands are the words of others, and a
// link is one word. A line of a chat is not wrapped by hand, so its end is the end of a sentence.
func said(text string) []string {
	_, ok := prose.Codeless([]byte(text), false)
	var out []string
	for i, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if !ok[i] || notProse.MatchString(l) {
			l = ""
		}
		l = codeSpan.ReplaceAllString(l, "code")
		l = mdLink.ReplaceAllStringFunc(l, func(m string) string {
			if t := mdLink.FindStringSubmatch(m)[1]; len(issuerefs.Refs(t)) == 0 {
				return t
			}
			return "link" // it leads the reader there
		})
		l = webLink.ReplaceAllString(l, "link")
		out = append(out, quoted.ReplaceAllStringFunc(l, func(q string) string {
			q = strings.Trim(q, `"“”`)
			if q != "" && strings.Contains(".!?", q[len(q)-1:]) {
				return "quote" + q[len(q)-1:]
			}
			return "quote"
		}))
	}
	return out
}

// Check gives the findings of the message text at the default levels, those of one rule after the other. known are the numbers and
// the IDs that the person wrote.
func Check(text string, known []string) []msg.Finding {
	lines := said(text)
	var out []msg.Finding
	add := func(rule, cause, remedy string) {
		out = append(out, finding(rule, len(out)+1, cause, remedy))
	}
	whole := []byte(strings.Join(lines, "\n\n"))
	for _, f := range prose.Find(whole) {
		at := lines[(f.Line-1)/2]
		if f.Rule == string(errid.ProseSentence) {
			f.Cause = fmt.Sprintf("the sentence %q has more than %d words", clip(at[min(f.Col, len(at)):]), prose.MaxWords)
		}
		add(f.Rule, f.Cause, f.Remedy)
	}
	for _, f := range issuerefs.Message(string(whole), known) {
		add(f.Rule, f.Cause, "say in the sentence what it is, and keep the number only as a pointer")
	}
	slices.SortStableFunc(out, func(a, b msg.Finding) int { return cmp.Compare(a.Rule, b.Rule) })
	return out
}

// finding gives the n-th finding of a message. Its level and what it expects are those of the register.
func finding(rule string, n int, cause, remedy string) msg.Finding {
	f := msg.Finding{Type: "finding", V: msg.Version("finding"), ID: fmt.Sprintf("%s@message:%d", rule, n), Rule: rule, Severity: "warning",
		Cause: cause, Expectation: "a message follows the prose rules of SE (F32)", Remedy: remedy, Link: "se help " + rule}
	for _, e := range register.Rules() {
		if e.ID.String() == rule {
			f.Severity, f.Expectation = e.Level, cmp.Or(e.Expects, f.Expectation)
		}
	}
	return f
}

// clip gives the first words of a sentence.
func clip(s string) string {
	const most = 8
	if w := strings.Fields(s); len(w) > most {
		return strings.Join(w[:most], " ") + " ..."
	}
	return s
}
