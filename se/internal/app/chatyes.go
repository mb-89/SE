package app

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"strings"

	sio "se/internal/io"
	"se/internal/io/harness"
)

// This file finds the yes of the person to a gate in the chat (F61.d). The agent sends the text of the gate, which ends with a question
// that has a number, and the person types "yes" and the number. SE looks for that answer in the record of the session itself, and takes
// no agent's word for it. The number comes from the text and from what the gate read, so a yes counts for exactly these. This stops a
// mistake of an agent. It stops no fraud: an agent that writes into the record gets through.

// yesNumber gives the number of two digits for the text of the gate id, whose inputs and report mark names.
func yesNumber(id, text, mark string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id + "\n" + mark + "\n" + text))
	return 10 + int(h.Sum32()%90)
}

// yesAsk is the end of the text for the chat.
func yesAsk(chapter string, number int) string {
	return fmt.Sprintf("To pass %s, type: yes %d. That is your yes to this text and to nothing else.", chapter, number)
}

var yesForm = regexp.MustCompile(`^(?i:yes|ja)[ ,]{1,2}([1-9][0-9])[.!]?$`)

// chatYes says whether the person typed their yes to the text, which ends with yesAsk. doubt says why an answer does not count; "" while
// there is none.
func chatYes(x sio.IO, text string, number int) (ok bool, doubt string) {
	chat := x.Harness.Caller(x.Env).Chat
	if chat == "" {
		return false, ""
	}
	entries, err := x.Harness.Transcript(chat)
	if err != nil {
		return false, ""
	}
	asked, other := false, false
	var last *harness.Message // the newest message that a person may have sent since the question
	for _, m := range harness.Messages(entries, chat) {
		switch {
		case m.Who != harness.Agent:
			last = &m
		case strings.HasSuffix(plain(m.Text), plain(text)):
			asked, other, last = true, false, nil
		case last == nil: // the number got another meaning before the answer
			other = other || regexp.MustCompile(fmt.Sprintf(`\b%d\b`, number)).MatchString(m.Text)
		}
	}
	if !asked || last == nil {
		return false, ""
	}
	n := yesForm.FindStringSubmatch(last.Text)
	switch {
	case n == nil:
		return false, fmt.Sprintf("their newest message is not yes %d alone", number)
	case n[1] != fmt.Sprint(number):
		return false, fmt.Sprintf("they typed yes %s, and the number of this text is %d", n[1], number)
	case last.Who == harness.Tapped:
		return false, "the answer was tapped or suggested, and an agent can write such a text"
	case last.Who != harness.Person:
		return false, "SE cannot tell who sent the answer"
	case other:
		return false, fmt.Sprintf("you used the number %d for something else after the question", number)
	}
	return true, ""
}

// plain gives a text without the signs of a format and with single spaces.
func plain(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("*", "", "_", "", "`", "", "&lt;", "<").Replace(s)), " ")
}
