package vc

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/msg"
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
	// TrailerBlessedBy says who gave the bless: ByPerson, or a session that wrote it down. A line that is not there says nothing.
	TrailerBlessedBy = "SE-Blessed-By"
	// TrailerAsItIs stands in a checkpoint of a gate whose review failed and that goes to the person all the same.
	TrailerAsItIs = "SE-As-It-Is"
)

// The words of TrailerBlessedBy that count for a gate: the person pressed or answered themselves, or SE found the words that they
// typed in a session.
const (
	ByPerson = "person"
	ByWords  = "words"
)

// recordLine is a line that Git reads as a trailer of SE. An option can stand before it in its word, and a line break can be written
// as \n, for printf.
var recordLine = regexp.MustCompile(`(?m)(?:^|\\n|^-[a-zA-Z]+|^--[a-z-]+=)[ \t"']*(SE-[A-Za-z][A-Za-z-]*)[ \t]*[:=]`)

// byHand is the trailer that a person or an agent writes: the decision of a retro that a commit builds.
const byHand = "SE-Decision"

// RecordIn gives the name of the record of SE (SE-Fits, SE-Step) that a text holds at the start of a line, or "". The bless comes
// first, for it is the gravest.
func RecordIn(text string) string {
	first := ""
	for _, m := range recordLine.FindAllStringSubmatch(text, -1) {
		if m[1] == TrailerBlessed || m[1] == TrailerBlessedBy {
			return m[1]
		}
		if m[1] != byHand {
			first = cmp.Or(first, m[1])
		}
	}
	return first
}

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

// Checkpoint is one checkpoint of a step on the work branch (VC2.1, DEC-4b). Step "" is a handover-only checkpoint
// (before a compaction or a clear): it commits no file and marks no step.
type Checkpoint struct {
	Step     string   // the step's id; "" for a handover-only checkpoint
	Title    string   // the first line of the message
	Owns     []string // the step's owned paths: files, or folders that end in /
	Inputs   string   // the hash of the step's inputs (SE-Inputs)
	Version  string   // the SE version (SE-Version); "" is this build's
	Handover Handover
}

// Handover is the open step, what is done and what is next (VC2 D2). An empty field reads "none".
type Handover struct{ Open, Done, Next string }

// Left is a changed path that the checkpoint left in the tree, with its owner.
type Left struct{ Path, Owner string }

// Result is what a checkpoint committed and what it left in the tree.
type Result struct {
	ID        string
	Committed []string
	Left      []Left
	Warn      string // the checkpoint stands on the default branch: what to do
}

// Commit commits the checkpoint c through g on the work branch. It takes only the changes in the step's owned paths;
// every other change stays in the tree and comes back in Left with owner(path) (VC2 D1). A step with no change of
// its own is refused; a handover-only checkpoint is an empty commit (K7). It runs no git itself: the port does.
func Commit(g sio.VersionControl, c Checkpoint, owner func(path string) string) (Result, error) {
	var r Result
	if no := onDefault(g); no != nil && no.ID != errid.VcBranchDefault {
		return Result{}, no // a commit on no branch gets lost
	} else if no != nil {
		r.Warn = no.Cause + "; remedy: " + no.Remedy
	}
	changed, err := g.Changed("HEAD")
	if err != nil {
		changed, err = g.Untracked() // a repository with no commit yet: every file is new
	}
	if err != nil {
		return Result{}, msg.Refuse(errid.VcNoRepository, "the changed files cannot be read: "+firstLine(err),
			"a checkpoint runs in a Git repository", "run it in the project's repository")
	}
	for _, p := range changed {
		if c.Step != "" && owned(p, c.Owns) {
			r.Committed = append(r.Committed, p)
			continue
		}
		o := "no step"
		if owner != nil {
			if x := owner(p); x != "" {
				o = x
			}
		}
		r.Left = append(r.Left, Left{Path: p, Owner: o})
	}
	if c.Step == "" {
		r.ID, err = g.CommitEmpty(c.message(), c.trailers())
	} else {
		if len(r.Committed) == 0 {
			return Result{}, msg.Refuse(errid.StateStepEmpty, "step "+c.Step+" has no output; nothing committed",
				"a checkpoint of a step commits a change in its owned paths "+strings.Join(c.Owns, ", "),
				"write the step's output there, then checkpoint again; other changes stay in the tree")
		}
		r.ID, err = g.Commit(c.message(), c.trailers(), r.Committed)
	}
	if err != nil {
		return Result{}, msg.Refuse(errid.VcGit, "the checkpoint commit failed: "+firstLine(err),
			"the version control port commits the checkpoint", "fix what the cause names, then checkpoint again")
	}
	return r, nil
}

// onDefault gives the objection to a checkpoint off a work branch: on the default branch, or with no branch checked out (C02
// error 4). A repository with no commit yet takes the first commit of a new project.
func onDefault(g sio.VersionControl) *msg.Refusal {
	const remedy = "switch to a work branch (git checkout -b <name>), then checkpoint again"
	if _, err := g.Head("HEAD"); err != nil {
		return nil
	}
	cur, err := g.Branch()
	if err != nil {
		return msg.Refuse(errid.VcBranchNone, "no branch is checked out ("+firstLine(err)+")",
			"a checkpoint is a commit on a work branch", remedy)
	}
	def, _, err := g.DefaultBranch()
	switch {
	case err != nil:
		return msg.Refuse(errid.VcDefaultNone, "the default branch is not known: "+firstLine(err),
			"a checkpoint knows the default branch, so that it never writes it",
			"name it with git config init.defaultBranch <branch>")
	case cur == def:
		return msg.Refuse(errid.VcBranchDefault, def+" is the default branch; only a merge writes it",
			"a checkpoint is a commit on a work branch", remedy)
	}
	return nil
}

// owned says whether p is one of the owned paths, or lies in an owned folder.
func owned(p string, owns []string) bool {
	for _, o := range owns {
		o = strings.TrimSuffix(path.Clean(o), "/")
		if o == "." || p == o || strings.HasPrefix(p, o+"/") {
			return true
		}
	}
	return false
}

// message gives the title and the handover paragraph (K6). The port adds the trailers as the last paragraph.
func (c Checkpoint) message() string {
	title := c.Title
	if title == "" {
		title = "handover"
		if c.Step != "" {
			title = "step " + c.Step
		}
	}
	return title + "\n\nopen: " + none(c.Handover.Open) + "\ndone: " + none(c.Handover.Done) + "\nnext: " +
		none(c.Handover.Next)
}

// trailers gives SE-Step, SE-Inputs and SE-Version; a handover-only checkpoint has SE-Version only.
func (c Checkpoint) trailers() sio.Trailers {
	v := c.Version
	if v == "" {
		v = releases.This
	}
	var ts sio.Trailers
	if c.Step != "" {
		ts = append(ts, sio.Trailer{Key: TrailerStep, Value: c.Step})
		if c.Inputs != "" {
			ts = append(ts, sio.Trailer{Key: TrailerInputs, Value: c.Inputs})
		}
	}
	return append(ts, sio.Trailer{Key: TrailerVersion, Value: v})
}

func none(s string) string {
	if strings.TrimSpace(s) == "" {
		return "none"
	}
	return s
}

// Read gives the checkpoint that a commit holds: its step, inputs, version, title and handover. A commit with no
// SE-Version trailer is no checkpoint (K8). The owned paths are not in the commit.
func Read(cm sio.Commit) (Checkpoint, bool) {
	v := cm.Trailers.Get(TrailerVersion)
	if v == "" {
		return Checkpoint{}, false
	}
	c := Checkpoint{Step: cm.Trailers.Get(TrailerStep), Inputs: cm.Trailers.Get(TrailerInputs), Version: v}
	paras := strings.Split(cm.Message, "\n\n")
	c.Title = strings.TrimSpace(paras[0])
	for _, para := range paras[1:] {
		for _, l := range strings.Split(para, "\n") {
			k, val, ok := strings.Cut(l, ": ")
			switch {
			case !ok:
			case k == "open":
				c.Handover.Open = val
			case k == "done":
				c.Handover.Done = val
			case k == "next":
				c.Handover.Next = val
			}
		}
	}
	return c, true
}
