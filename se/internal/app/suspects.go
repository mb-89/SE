package app

import (
	"sync"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testsel"
)

// Suspects tells the agent the suspects with the person's prompt (trc-002): the person changed the text of a requirement
// by hand, and asks for something else. The daemon keeps one per workspace. A look reads every page and test of the
// project, so its answer is kept for the state of the tree: a prompt with no change between costs one question to Git.
type Suspects struct {
	mu         sync.Mutex
	tree, text string
}

// Tell gives the text for the agent, "" for no suspect. A look that fails says nothing: se check --trace tells why.
func (s *Suspects) Tell(x sio.IO) string {
	x = withCalls(x)
	if state.Mode(x) != "SE" {
		return ""
	}
	tree, err := testsel.TreeNow(x)
	if err != nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tree != tree {
		text, err := checks.SuspectText(x)
		if err != nil {
			return ""
		}
		s.tree, s.text = tree, text
	}
	return s.text
}
