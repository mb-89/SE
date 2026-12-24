package app

import (
	"regexp"
	"strings"
	"testing"
)

// atTerminal is a text that sends a person to a terminal.
var atTerminal = regexp.MustCompile(`(?i)\b(in|at) (a|an|the|your|your own|their|their own) (new )?terminal\b|\bterminal of (your|their) own\b`)

// atTerminalOnly gives the texts that may name a terminal, each by a part of it, with the reason: the act has no other place, or the
// text names the other place too.
func atTerminalOnly() map[string]string {
	return map[string]string{
		// SE itself on a machine: who installs it or takes it away sits at that machine
		"then RUNME setup install in a terminal":                                  "the setup",
		"run RUNME setup install in a terminal":                                   "the setup",
		"to type se in a terminal yourself":                                       "the setup",
		"run in a terminal: ":                                                     "the setup",
		"nobody is at a terminal to say yes":                                      "the setup",
		"they run node .flow/flow.html urgent <issue> in a terminal":              "the page has no button for urgent",
		"in a project without se-flow they type se <gate> in a terminal of their": "it names the cockpit first",
		// the bless on the page is the other place, and these texts stand where the project has none, or name it
		"or in a terminal, and commit that":                              "it names the page on GitHub first",
		"it asks for your yes in a terminal, then pushes":                "it goes on with the issue that asks an agent's person",
		"or runs se release in a terminal":                               "it names the bless first",
		"a person runs se release in a terminal":                         "the release has no issue there",
		"the person runs se release in a terminal":                       "the project has no flow tool, so no issue asks",
		", then se release in a terminal":                                "Git needs a person's push first",
		"a person in a terminal":                                         "a record of who said yes",
		"in a terminal of their own or with their bless":                 "it names the bless too",
		" in a terminal of their own; se check --trace":                  "a look has no typed command; the bless of the work closes it too",
		"runs se fits --yes in a terminal of their own":                  "a look has no typed command; the bless of the work closes it too",
		"se note list in a terminal of their own":                        "a note is private: the chat would show it to the agent",
		"in the chat, or answers y at the y/N prompt of se":              "it names the chat first",
		"run it yourself in a terminal and answer y, or":                 "a command that the chat does not have",
		"runs in a terminal of your own":                                 "it names the chat first",
		"internal/app/gateprep.go: in a terminal of their own and reads": "a note is private: the chat would show it to the agent",
		"act on the SE page, or run it yourself in a terminal":           "it names the page first",
		"internal/land/send.go: in a terminal of their own":              "a push of a yes that SE does not know: no page and no typed command pushes",
		"internal/app/handin.go: in a terminal of their own":             "a gate of a project without the flow tool: no page and no typed command blesses it",
		"Tell the agent to go on, or type in your terminal: ":            "it names the chat first",
		"that you push yourself in your own terminal passes":             "it says what SE does not check",
		"se trust in a terminal":                                         "trust has no typed command",
		"se pre-push --on in a terminal":                                 "the check of a push by hand has no typed command",
		"or a person pushes it in a terminal":                            "it names two ways of the agent first",
	}
}

// The owner may work in the cloud alone, with a chat, the cockpit and GitHub. So no text sends a person to a terminal for what the
// chat or a page does too: a setting of the project is a line in the chat.
// serves: F64.b
func TestNoTextSendsThePersonToATerminalForNothing(t *testing.T) {
	met := map[string]bool{}
	eachText(t, func(where, text string) {
		if !atTerminal.MatchString(text) {
			return
		}
		file, _, _ := strings.Cut(where, ":")
		right := false
		for part := range atTerminalOnly() {
			if strings.Contains(file+":"+text, part) {
				right, met[part] = true, true
			}
		}
		if !right {
			t.Errorf("%s sends a person to a terminal: %q; name the line of the chat or the page, or add the text to atTerminalOnly with the reason", where, text)
		}
	})
	for part := range atTerminalOnly() {
		if !met[part] {
			t.Errorf("no text has %q: take it out of atTerminalOnly", part)
		}
	}
}
