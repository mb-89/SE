// Package vc is what the parts of SE share of version control: the marks in the messages of commits and the form of an ID. It answers
// nothing on the hub; its package serve does.
package vc

import (
	"regexp"
	"slices"

	sio "se/internal/io"
)

// The trailers of a checkpoint (VC2 D3), in the order of the message.
const (
	TrailerStep    = "SE-Step"
	TrailerInputs  = "SE-Inputs"
	TrailerOutput  = "SE-Output"
	TrailerVersion = "SE-Version"
)

// The trailers that the flow tool writes for a blessed issue. A step names itself after them, with its evidence: the
// SE-Inputs and SE-Output of its checkpoint on the branch.
const (
	TrailerIssue   = "SE-Issue"   // owner/name#n
	TrailerBlessed = "SE-Blessed" // "<login> <time>"
)

// YesSection begins the name of each setting of Git that says which yes the person gave in a terminal here.
const YesSection = "se-yes."

// Marks gives each checkpoint and each bless of commits as a commit of its own, newest first, with the ID of the commit that
// holds it. A squash drops the commits of a branch, so its message holds their checkpoints, oldest first, and then the bless.
func Marks(commits []sio.Commit) []sio.Commit {
	var out []sio.Commit
	for _, c := range commits {
		var parts []sio.Trailers
		named := true // the part has its step
		for _, t := range c.Trailers {
			if t.Key == TrailerIssue || t.Key == TrailerStep && named {
				parts, named = append(parts, nil), false
			}
			if len(parts) == 0 {
				continue
			}
			parts[len(parts)-1] = append(parts[len(parts)-1], t)
			named = named || t.Key == TrailerStep
		}
		for _, p := range slices.Backward(parts) {
			if p.Get(TrailerStep) != "" {
				c.Trailers = p
				out = append(out, c)
			}
		}
	}
	return out
}

// AskRelease begins the step of a question that no process has: may this version go out? Its version stands behind it.
const AskRelease = "release-"

var askStep = regexp.MustCompile(`^` + AskRelease + `\d+\.\d+\.\d+$`)

// IsAsk says whether the step of a trailer is such a question, and so no step of a process.
func IsAsk(step string) bool { return askStep.MatchString(step) }
