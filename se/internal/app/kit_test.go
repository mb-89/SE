package app

import testselpart "se/internal/testsel/part"

// theTests are the tests that the program hands in.
var theTests = testselpart.Tests{}

// desk is the desk of a project, as the program makes it.
func desk() *Desk {
	_, soon, ahead := theTests.Edits()
	return &Desk{Soon: soon, Ahead: ahead}
}
