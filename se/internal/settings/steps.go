package settings

// This file finds the words with which the person ends a step (F8.d). They are free text ("good, take it"), so SE does not read
// what they mean: the agent decides that. SE knows that they are the person's, that they answer the question for this step, and
// that the output has not changed since. The witnesses are those of a setting (words.go).

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"

	"se/internal/errid"
	"se/internal/msg"
)

// WordName is the request for the words that end a step.
const WordName = "step/word"

// ask is SE's question for the output of a step.
type ask struct {
	top, step, output string
	text              string
	out               bool // it ends the last message of the agent
}

// newest is the newest message that a person sent into a chat, as far as SE can tell.
type newest struct {
	text string
	who  sender
	to   *ask   // the question that ended the last message of the agent before it; nil: none
	at   *place // nil: the record does not show that question before it
}

// stepQuestion is the question for a step. The person reads this end last.
func stepQuestion(project, label string) string {
	return fmt.Sprintf("Is step %s of %s right as you see it here? SE keeps your next message as your answer.", label, project)
}

// Word gives the words of the person that end the step with this output: the newest message that they typed, when it answers the
// question for it and is the one that the agent names. Else words is "", and the question is to be sent; doubt says why.
func (w *Words) Word(chat, top, step, label, output, named string) (words, doubt, question string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.chat(chat)
	i := slices.IndexFunc(s.asks, func(a *ask) bool { return a.top == top && a.step == step })
	if i >= 0 && s.asks[i].output != output {
		s.asks, i, doubt = slices.Delete(s.asks, i, i+1), -1, "the output changed after the question"
	}
	if i < 0 {
		s.asks = append(s.asks, &ask{top: top, step: step, output: output, text: stepQuestion(shown(s.name(top)), label)})
		return "", doubt, s.asks[len(s.asks)-1].text
	}
	a := s.asks[i]
	switch l := s.last; {
	case len(s.pending) > 0: // only a look before a tool of the agent settles who sent them
		doubt = "SE cannot tell yet who sent the last message"
	case s.record == "":
		doubt = "SE sees no message of the person in this session"
	case l == nil || l.to != a:
		doubt = "the person typed nothing since the question went out at the end of your message"
	case l.who == tapped:
		doubt = "the answer was tapped or suggested, and an agent can write such a text: the person types it"
	case l.who != person || l.at == nil:
		doubt = "SE cannot tell who sent the last message"
	case named == "":
		doubt = "the person answered, and the command does not name their answer"
	default:
		doubt = w.after(chat, l.at)
	}
	if doubt == "" && !sameWords(s.last.text, named) {
		doubt = "the newest message of the person is another one"
	}
	if doubt != "" {
		return "", doubt, a.text
	}
	return s.last.text, "", ""
}

// sameWords says whether the agent names this message. Its signs do not count, for a shell takes some of them away.
func sameWords(message, named string) bool {
	plain := func(s string) string {
		letters := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, s)
		return cmp.Or(letters, strings.Join(strings.Fields(s), " "))
	}
	return plain(message) == plain(named)
}

// word answers step/word.
func (o *Service) word(r *msg.Request) ([]msg.Message, error) {
	arg := func(k string) string { s, _ := r.Args[k].(string); return strings.TrimSpace(s) }
	if o.Words == nil || r.Session == "" {
		return nil, msg.Refuse(errid.SettingsNoChat, "SE sees no session here", "a step ends with words from a session",
			"the person types se "+arg("step")+" in a terminal of their own")
	}
	words, doubt, question := o.Words.Word(r.Session, cmp.Or(o.Top, path.Clean(".")), arg("step"), arg("label"), arg("output"), arg("words"))
	a := &msg.Answer{Text: words}
	if words == "" {
		a = &msg.Answer{Text: question, NeedsPerson: true}
		if doubt != "" {
			a.Lines = []string{doubt}
		}
	}
	return []msg.Message{a}, nil
}
