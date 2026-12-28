package app

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"regexp"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/state"
)

// This file finds the verdict of the person on a gate in the chat (F61.d). The agent sends the text of the gate, which ends with a question
// that has a number, and the person types "yes" or "no" and the number. SE looks for that answer in the record of the session itself, and takes
// no agent's word for it. The question names what the gate read and the report, so a yes counts for exactly these. This stops a mistake of
// an agent. It stops no fraud: an agent that writes into the record gets through.

// gateAsk is the question of a gate, or of a step in which the person decides: its number (numberOf) and the mark of the evidence.
type gateAsk struct {
	id, chapter, number, mark, where string
	step                             bool // a step inside a chapter, not its gate
}

func askOf(s state.Step, evidence string) gateAsk {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s.ID + "\n" + evidence))
	return gateAsk{s.ID, chapterName(s), numberOf(s.ID) + strconv.Itoa(10+int(h.Sum32()%90)), fmt.Sprintf("%08x", h.Sum32()), state.Places(s), !s.Gate}
}

// numberOf gives the digits with which each number of the question of the step begins: 5 for gate-5, 51 for 5.1 and 7103 for 7.1.W3. No two steps
// share them, so no two open questions have one number.
func numberOf(id string) string {
	parts := digits.FindAllString(id, -1)
	if len(parts) == 0 {
		h := fnv.New32a()
		_, _ = h.Write([]byte(id))
		return strconv.Itoa(int(1e9 + h.Sum32()%1e9))
	}
	out := ""
	for i, p := range parts {
		if i > 1 {
			out += "0"
		}
		out += cmp.Or(strings.TrimLeft(p, "0"), "0")
	}
	return out
}

// line is the end of the text for the chat: where the rest is, with the mark of what the answer is for, and the two answers.
func (q gateAsk) line() string {
	if q.step {
		return fmt.Sprintf("The whole is in %s (text %s).\n\nIs it right as it stands? Then type: yes %s. If not, type: no %s, and say what you want instead", q.where, q.mark, q.number, q.number)
	}
	return fmt.Sprintf("All the rest is in %s (text %s).\n\nTo pass %s, type: yes %s. To say failed, type: no %s", q.where, q.mark, q.chapter, q.number, q.number)
}

// typed is that end for a person whom SE cannot hear in the chat.
func (q gateAsk) typed() string {
	if q.step {
		return fmt.Sprintf("The whole is in %s.\n\nTo answer, open a terminal of your own in the folder of the project, type: se %s, and answer yes or no", q.where, q.id)
	}
	return fmt.Sprintf("All the rest is in %s.\n\nTo pass %s, or to say failed, open a terminal of your own in the folder of the project, type: se %s, and answer yes or no", q.where, q.chapter, q.id)
}

// unheard says why SE cannot see what the person types in this chat; "" when it can.
func unheard(x sio.IO) string {
	chat := x.Harness.Caller(x.Env).Chat
	if chat == "" {
		return "SE does not know which chat this is"
	}
	if _, err := x.Harness.Transcript(chat); err != nil {
		return "SE cannot read the record of this chat (" + err.Error() + ")"
	}
	return ""
}

var (
	yesForm = regexp.MustCompile(`^(?i:yes|ja)[ ,]{1,2}[0-9]+(?:(?:[ ,]| and | und )+(?:(?i:yes|ja)[ ,]{1,2})?[0-9]+)*[.!]?$`)
	noForm  = regexp.MustCompile(`^(?i:no|nein)[ ,]{1,2}([0-9]+)[.!]?$`)
	digits  = regexp.MustCompile(`[0-9]+`)
	// goesOn is a message that only goes on with the work: it takes no answer back. mayTakeBack is in each that could. In doubt the question stays open.
	goesOn      = regexp.MustCompile(`^(?i)(?:(?:please|now|and|then|bitte|und|go on|carry on|continue|proceed|next|weiter|mach weiter|thanks|thank you|danke|ok|okay|good|great|gut)(?: with (?:the work|the next step|(?:chapter |step |issue )?#?[0-9][0-9.]*))?[ ,.!]*)+$`)
	mayTakeBack = regexp.MustCompile(`(?i)\b(?:no|not|don'?t|never|wait|stop|hold|halt|undo|back|but|nein|nicht|kein\w*|warte|doch|aber|zur\x{fc}ck)\b`)
)

// what names what the question is on.
func (q gateAsk) what() string {
	if q.step {
		return q.id
	}
	return "the gate"
}

// answers says whether the text is a yes with this number, alone or beside those of other gates.
func (q gateAsk) answers(text string) bool {
	return yesForm.MatchString(text) && slices.Contains(digits.FindAllString(text, -1), q.number)
}

// refuses says whether the text is a no with this number, and nothing else.
func (q gateAsk) refuses(text string) bool {
	m := noForm.FindStringSubmatch(text)
	return m != nil && m[1] == q.number
}

// chatWord gives the answer that the person typed to the question: "yes", "no", or "" for none. shown is the text that stands before the question: all of
// it has to stand in the message of the agent as SE wrote it, but for spaces and the marks of a format. What the person writes after their answer, and
// before SE has taken it, takes it back, but for another answer and plain words to go on. doubt says why there is none; "" while they typed nothing with the number.
func chatWord(x sio.IO, shown string, q gateAsk) (word, doubt string) {
	chat := x.Harness.Caller(x.Env).Chat
	if chat == "" {
		return "", ""
	}
	entries, err := x.Harness.Transcript(chat)
	if err != nil {
		return "", unheard(x)
	}
	whole := strings.TrimRight(plain(shown+"\n\n"+q.line()), " .")
	asked, unasked, other := false, false, false
	for _, m := range harness.Messages(entries, chat) {
		text := plain(m.Text)
		if m.Who == harness.Agent {
			switch end := strings.TrimRight(text, " ."); {
			case strings.HasSuffix(end, whole):
				asked, other = true, false
				if word == "" {
					doubt = ""
				}
			case strings.HasSuffix(end, strings.TrimRight(plain(q.line()), " .")): // the question stands below other words: nobody knows what they saw last
				asked, unasked, word = false, unasked || word != "", ""
			case word == "" && strings.Contains(strings.ToLower(text), "yes "+q.number) && !strings.Contains(text, q.id) && !strings.Contains(text, q.chapter):
				other = true // the number got another meaning before the answer
			}
			continue
		}
		no := q.refuses(m.Text)
		switch yes := q.answers(m.Text) || no; {
		case yes && !asked:
			unasked = true
		case yes && m.Who == harness.Tapped:
			word, doubt = "", "the answer was tapped or suggested, and an agent can write such a text"
		case yes && m.Who != harness.Person:
			word, doubt = "", "SE cannot tell who sent the answer"
		case yes && other:
			word, doubt = "", "you gave the number "+q.number+" to something else after the question; send the text again"
		case yes:
			word, doubt = "yes", ""
			if no {
				word = "no"
			}
		case word != "" && (mayTakeBack.MatchString(m.Text) || !goesOn.MatchString(m.Text)) && !yesForm.MatchString(m.Text) && !noForm.MatchString(m.Text):
			word, doubt = "", "after their answer they wrote something that may take it back; ask them, and send the text again"
		case asked && word == "" && slices.Contains(digits.FindAllString(m.Text, -1), q.number):
			doubt = "their answer has more than yes " + q.number + " or no " + q.number + " in it"
		}
	}
	if !asked && unasked {
		doubt = "they typed an answer with " + q.number + ", and no message of yours in this chat has the text of " + q.what() + " as SE gives it now, whole, from its first sentence to the line with the number at its end; send it word for word, and they answer once more"
	}
	return word, doubt
}

// plain gives a text without the signs of a format and with single spaces.
func plain(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("*", "", "_", "", "`", "", "&lt;", "<").Replace(s)), " ")
}
