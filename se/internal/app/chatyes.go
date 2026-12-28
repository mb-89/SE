package app

import (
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

// This file finds the yes of the person to a gate or to a real choice in the chat (F61.d, F8.c). The agent sends the text of the gate, which ends with a question
// that has a number, and the person types "yes" and the number. SE looks for that answer in the record of the session itself, and takes
// no agent's word for it. The question names what the gate read and the report, so a yes counts for exactly these. This stops a mistake of
// an agent. It stops no fraud: an agent that writes into the record gets through.

// gateAsk is the question of a gate: its number, which begins with the chapter or the step, so that no two of a project share one, and the mark
// of the evidence.
type gateAsk struct{ id, chapter, number, mark, where string }

func askOf(s state.Step, evidence string) gateAsk {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s.ID + "\n" + evidence))
	first := chapterOf(s)
	if first == "" { // a choice: its number begins with that of the step
		first = strings.ReplaceAll(s.ID, ".", "")
	}
	return gateAsk{s.ID, called(s), first + strconv.Itoa(10+int(h.Sum32()%90)), fmt.Sprintf("%08x", h.Sum32()), state.Places(s)}
}

// line is the end of the text for the chat: where the rest is, with the mark of what the yes is for, and the yes.
func (q gateAsk) line() string {
	return fmt.Sprintf("All the rest is in %s (text %s).\n\n%s, type: yes %s", q.where, q.mark, q.do(), q.number)
}

// typed is that end for a person whom SE cannot hear in the chat.
func (q gateAsk) typed() string {
	return fmt.Sprintf("All the rest is in %s.\n\n%s, open a terminal of your own in the folder of the project, type: se %s, and answer y", q.where, q.do(), q.id)
}

// do says what the yes does.
func (q gateAsk) do() string {
	if gateID.MatchString(q.id) {
		return "To pass " + q.chapter
	}
	return "To take this proposal"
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
	digits  = regexp.MustCompile(`[0-9]+`)
	// mayTakeBack is in each message that could take a yes back. In doubt the gate stays open.
	mayTakeBack = regexp.MustCompile(`(?i)\b(?:no|not|don'?t|never|wait|stop|hold|halt|undo|back|but|nein|nicht|kein\w*|warte|doch|aber|zur\x{fc}ck)\b`)
)

// fewWords is how many words a message has at most that takes back the yes before it without a name: "no, wait". A longer one after a yes to a
// choice is about something else, unless it names the choice. After a yes to a gate each such word counts.
const fewWords = 6

// answers says whether the text is a yes with this number, alone or beside those of other gates.
func (q gateAsk) answers(text string) bool {
	return yesForm.MatchString(text) && slices.Contains(digits.FindAllString(text, -1), q.number)
}

// chatYes says whether the person typed their yes to the question. needs is what has to stand before the question in the message of the
// agent: without it the person did not read what their yes takes. More than one question can stand in a message, each after its own text. doubt says why there is none; "" while they typed nothing with the number.
func chatYes(x sio.IO, needs []string, q gateAsk) (ok bool, doubt string) {
	chat := x.Harness.Caller(x.Env).Chat
	if chat == "" {
		return false, ""
	}
	entries, err := x.Harness.Transcript(chat)
	if err != nil {
		return false, unheard(x)
	}
	asked, unasked, other, lacks, next := false, false, false, "", false
	for _, m := range harness.Messages(entries, chat) {
		text := plain(m.Text)
		if m.Who == harness.Agent {
			before, after, whole := strings.Cut(text, plain(q.line()))
			if after = strings.Trim(after, " ."); whole && (after == "" || strings.HasPrefix(after, "What it is.")) {
				lacks = ""
				for _, n := range needs {
					if !strings.Contains(before, plain(n)) {
						lacks = n
						break
					}
				}
			} else {
				whole = false
			}
			switch {
			case whole && lacks == "":
				asked, other = true, false
				if !ok {
					doubt = ""
				}
			case !ok && !whole && strings.Contains(strings.ToLower(text), "yes "+q.number) && !strings.Contains(text, q.id) && !strings.Contains(text, q.chapter):
				other = true // the number got another meaning before the answer
			}
			continue
		}
		switch yes := q.answers(m.Text); {
		case yes && !asked:
			unasked = true
		case yes && m.Who == harness.Tapped:
			ok, doubt = false, "the answer was tapped or suggested, and an agent can write such a text"
		case yes && m.Who != harness.Person:
			ok, doubt = false, "SE cannot tell who sent the answer"
		case yes && other:
			ok, doubt = false, "you asked for yes "+q.number+" to something else after the question; send the text again"
		case yes:
			ok, doubt, next = true, "", true
			continue
		case ok && mayTakeBack.MatchString(m.Text) && (next && len(strings.Fields(m.Text)) <= fewWords || gateID.MatchString(q.id) || strings.Contains(m.Text, q.id) || strings.Contains(m.Text, q.number)):
			ok, doubt = false, "after their yes they wrote something that may take it back; ask them, and send the text again"
		case asked && !ok && slices.Contains(digits.FindAllString(m.Text, -1), q.number):
			doubt = "their answer has more than yes " + q.number + " in it"
		}
		next = false
	}
	if !asked && unasked && lacks != "" {
		doubt = "they typed yes " + q.number + ", and your message left out a part of what their yes takes: \"" + cut(lacks, namedMost) + "\"; send the whole text word for word, and they answer once more"
	} else if !asked && unasked {
		doubt = "they typed yes " + q.number + ", and no message of yours in this chat has the text of the gate, from its first sentence to the line with the number at its end; send it word for word, and they answer once more"
	}
	return ok, doubt
}

// typedYes says whether the person typed any yes with a number in this chat: else SE need not look for one.
func typedYes(x sio.IO) bool {
	chat := x.Harness.Caller(x.Env).Chat
	entries, err := x.Harness.Transcript(chat)
	return chat != "" && err == nil && slices.ContainsFunc(harness.Messages(entries, chat), func(m harness.Message) bool {
		return m.Who == harness.Person && yesForm.MatchString(m.Text)
	})
}

// plain gives a text without the signs of a format and with single spaces.
func plain(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("*", "", "_", "", "`", "", "&lt;", "<").Replace(s)), " ")
}
