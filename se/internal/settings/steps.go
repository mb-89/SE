package settings

// This file finds the words with which the person ends a step (F8.d). They are free text ("good, take it"), so SE does not read
// what they mean: the agent decides that. SE knows that they are the person's (words.go), and that they answer the question for
// exactly this text. The question carries a mark of the text and its inputs, so the record of the session alone shows which
// question went out and what came after it: SE keeps no question, and a new start of its server changes nothing.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"se/internal/errid"
	"se/internal/msg"
)

// WordName is the request for the words that end a step.
const WordName = "step/word"

// newest is the newest message that a person sent into a chat, as far as SE can tell.
type newest struct {
	text string
	who  sender
	at   *place // nil: SE did not find its row
}

// stepQuestion is the question for a step. The person reads this end last. Its first part is the same for each text of the step.
func stepQuestion(project, label, mark string) (first, whole string) {
	first = fmt.Sprintf("Is step %s of %s right as you see it here (text ", label, project)
	return first, first + mark + ")? SE keeps your next message as your answer."
}

// asksMore is a question mark that ends a word: one inside an address is none.
var asksMore = regexp.MustCompile(`[?？](\W|$)`)

// flat gives a text without the signs of a format and with single spaces: an agent can set the question in bold.
func flat(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("*", "", "_", "", "`", "", ">", "").Replace(s)), " ")
}

// stands says why the question does not wait for an answer after the rows before end; "" when it does. What the agent says after
// it does not end it, such as an answer to a notice. Another question of the agent does, or its answer to other words of the person.
func stands(ls []line, end int64, chat, first, question string) string {
	first, question = flat(first), flat(question)
	why, talked := "the question did not go out yet", false
	for _, l := range ls {
		if l.at >= end {
			break
		}
		if l.Type != "assistant" {
			talked = talked || l.sender(chat) != nobody
			continue
		}
		text := flat(strings.Join(blocks(l.Message.Content), "\n"))
		if l.Side || text == "" {
			continue
		}
		_, rest, whole := strings.Cut(text, question)
		switch {
		case whole && !strings.Contains(rest, first):
			if why, talked = "", false; asksMore.MatchString(rest) {
				why = "you asked something else after the question"
			}
		case strings.Contains(text, first):
			why = "the text or an input changed after the question"
		case why != "":
		case asksMore.MatchString(text):
			why = "you asked something else after the question"
		case talked:
			why = "the person wrote something else after the question, and you answered it"
		}
	}
	return why
}

// answer is what Word gives. Words: what the person typed; else Doubt says why there is none, and Question is to be sent, "" when
// only the command has to name their message rightly.
type answer struct{ Words, Doubt, Question string }

// Word gives the words of the person that end the step: the newest message that they typed, when it answers the question for the
// text and the inputs that seen names, and is the one that the agent names.
func (w *Words) Word(chat, top, label, seen, named string) answer {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.chat(chat)
	sum := sha256.Sum256([]byte(top + "\n" + seen))
	first, question := stepQuestion(shown(s.name(top)), label, hex.EncodeToString(sum[:4]))
	no := func(doubt string) answer { return answer{Doubt: doubt, Question: question} }
	if s.record == "" {
		return no(Unheard)
	}
	ls, err := w.rows(s.record)
	if err != nil {
		return no("SE cannot read the record of the session")
	}
	const all = int64(1) << 62
	if why := stands(ls, all, chat, first, question); why != "" && (s.last == nil || s.last.at == nil) {
		return no(why)
	}
	l := s.last
	switch {
	case len(s.pending) > 0: // only a look before a tool of the agent settles who sent them
		return no("SE cannot tell yet who sent the last message")
	case l == nil:
		return no("the person typed nothing since the question")
	case l.at == nil:
		return no("SE cannot tell who sent the last message")
	}
	if why := stands(ls, l.at.from, chat, first, question); why != "" {
		if stands(ls, all, chat, first, question) == "" {
			why = "the person typed nothing since the question"
		}
		return no(why)
	}
	switch {
	case l.who == tapped:
		return no("the answer was tapped or suggested, and an agent can write such a text: the person types it")
	case l.who != person:
		return no("SE cannot tell who sent the last message")
	}
	if doubt := w.after(chat, l.at); doubt != "" {
		return no(doubt)
	}
	switch {
	case named == "":
		return answer{Doubt: "the person answered, and the command does not name their answer"}
	case !sameWords(l.text, named):
		return answer{Doubt: "the command does not name the newest message of the person"}
	}
	return answer{Words: l.text}
}

// Unheard is the doubt of a session whose messages SE did not hear.
const Unheard = "SE heard no message of the person in this session yet"

// sameWords says whether the agent names this message. Only the letters count, for a shell takes signs away, and $5 too.
func sameWords(message, named string) bool {
	letters := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, norm.NFC.String(s))
	}
	return letters(message) == letters(named)
}

// word answers step/word.
func (o *Service) word(r *msg.Request) ([]msg.Message, error) {
	arg := func(k string) string { s, _ := r.Args[k].(string); return strings.TrimSpace(s) }
	if o.Words == nil || r.Session == "" {
		return nil, msg.Refuse(errid.SettingsNoChat, "SE sees no session here", "a step ends with words from a session",
			"the person types se "+arg("step")+" in a terminal of their own")
	}
	got := o.Words.Word(r.Session, path.Clean(o.Top), arg("label"), arg("seen"), arg("words"))
	a := &msg.Answer{Text: got.Words}
	if got.Doubt != "" {
		a = &msg.Answer{Text: got.Question, NeedsPerson: got.Question != "", Lines: []string{got.Doubt}}
		if got.Question == "" {
			a.Text = "give their whole message after --yes; the shell takes away $ and what stands in backticks, so leave these signs out there"
		}
	}
	return []msg.Message{a}, nil
}
