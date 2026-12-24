// Package trail holds the words that SE and the flow tool write into a commit, and reads them. Who only reads a commit needs
// no more of the element Version control.
package trail

import (
	"regexp"
	"slices"

	sio "se/internal/io/port"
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

// AskRelease begins the step of the question that comes before a release; the version stands behind it.
const AskRelease = "release-"

// AskBenchmark begins the step of the question that comes before a run of the benchmark; the version stands behind it.
const AskBenchmark = "benchmark-"

var askStep = regexp.MustCompile(`^(?:` + AskRelease + `|` + AskBenchmark + `)\d+\.\d+\.\d+$`)

// IsAsk says whether the step of a trailer is a question that no process has, and so no step of a process.
func IsAsk(step string) bool { return askStep.MatchString(step) }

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
