package sentinel

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/io/vcs/gitwords"
	"se/internal/msg"
	"se/internal/msg/toolwords"
	"se/internal/private"
	"se/internal/sentinel/line"
)

// This file reads what an agent sends to a public host (WQ4.4, F54.d), in each project, also in one that is not SE's: a git
// push, a text of gh or of se-flow, and a call of a tool for GitHub or for se-flow.

// mostSent is how much text of a push the sentinel reads: a verdict that comes after the time of a hook lets the call pass.
const mostSent = 1 << 20

// quietly gives the arguments of an action without its texts.
func quietly(args []string) []string {
	return slices.DeleteFunc(slices.Clone(args), func(a string) bool { return strings.HasPrefix(a, toolwords.TextMark) })
}

// sends gives the entry of the rule private.send that the action meets at the place, or nil.
func (e *Element) sends(a *msg.Action, at Place) *line.Entry {
	if at.Private == nil || at.Files == nil {
		return nil
	}
	err := e.goes(a, at)
	if err == nil {
		return nil
	}
	x := line.Entry{Rule: private.RuleSend, Cause: "the sentinel cannot read what goes out (" + err.Error() + ")"}
	var r *msg.Refusal
	if errors.As(err, &r) {
		x.Cause, x.Remedy = r.Cause, r.Remedy
	}
	return &x
}

const github = "https://github.com"

// goes gives why what the action sends does not go out, or nil.
func (e *Element) goes(a *msg.Action, at Place) error {
	list := sync.OnceValues(at.Private)
	check := func(address string, texts []private.Text) error {
		l, err := list()
		if err != nil {
			return err
		}
		return l.Send(address, texts)
	}
	if toolwords.SendsTexts(a.Tool) {
		var texts []private.Text
		for _, s := range a.Args {
			if s, ok := strings.CutPrefix(s, toolwords.TextMark); ok {
				name, text, _ := strings.Cut(s, "=")
				texts = append(texts, private.Text{At: name, Body: text})
			}
		}
		for _, p := range a.Paths {
			if !strings.HasPrefix(a.Tool, "mcp__flow__") { // se-flow reads a card from a file here; a path of GitHub's tools is one there
				break
			}
			switch b, err := at.Files.Read(at.Path(p)); {
			case err == nil:
				texts = append(texts, private.Text{At: p, Body: string(b)})
			case !errors.Is(err, sio.ErrNotFound): // the tool can read what the sentinel cannot
				return unread("the sentinel cannot read the file "+p+", which goes to "+github, "make the file readable, then send it again")
			}
		}
		return check(github, texts)
	}
	repo := func(r line.Ran) sio.VersionControl {
		if r.Astray || at.Repo == nil {
			return nil
		}
		return at.Repo(at.Path(cmpDot(r.Dir)))
	}
	ran := reached(a, at.Env).Ran
	from, each, read := map[string]bool{}, map[string]bool{}, map[string]bool{} // the folders that something goes out of, the pushes that differ, and those that are read
	of := map[string][]func() error{}                                           // the pushes of each folder
	var l *private.List                                                         // of those pushes
	made := false
	for _, r := range ran {
		made = made || r.Makes()
		p, pushes := r.Pushed()
		if _, _, says := r.Says(); pushes || says {
			from[r.Dir] = true
		}
		push := fmt.Sprintf("%q %#v", r.Dir, p)
		if key := fmt.Sprint(push, made); pushes && !read[key] {
			each[push], read[key] = true, true
			made := made
			of[r.Dir] = append(of[r.Dir], func() error { return e.pushes(l, repo(r), p, made) })
		}
	}
	if len(from) > mostFolders {
		return unread(fmt.Sprintf("the line sends from more than %d folders, too much to read before the call", mostFolders), "send from fewer folders in one call")
	}
	if len(each) > mostPushes {
		return unread(fmt.Sprintf("the line has more than %d different pushes, too much to read before the call", mostPushes),
			"push several branches with one git push, or make several calls")
	}
	if len(of) > 0 {
		var err error
		if l, err = list(); err == nil {
			err = together(of)
		}
		if err != nil {
			return err
		}
	}
	for _, r := range ran {
		host, said, ok := r.Says()
		if !ok {
			continue
		}
		address := github
		if host != "" {
			address = "https://" + host
		} else if g := repo(r); g != nil && r.Args[0] == "gh" {
			if rs, err := g.Remotes(); err == nil && len(rs) > 0 {
				address = usual(rs).URL
			}
		}
		var texts []private.Text
		for _, s := range said {
			if s.File == "-" {
				texts = append(texts, private.Text{At: s.Name, Body: r.Line})
				continue
			}
			if s.Text != "" {
				texts = append(texts, private.Text{At: s.Name, Body: s.Text})
			}
			if s.File == "" {
				continue
			}
			p := s.File
			if r.Dir != "" {
				p = r.Dir + "/" + s.File
			}
			b, err := at.Files.Read(at.Path(p))
			_, _, gone := at.Files.Look(at.Path(p), 0)
			switch {
			case err == nil:
				texts = append(texts, private.Text{At: s.File, Line: 1, Body: string(b)})
			case s.Text == "", gone == nil: // the option takes a file, and nothing else; or the word names one that is there
				return unread("the sentinel cannot read the file "+s.File+", which goes to "+address, "write the file first, and send it in a second call")
			}
		}
		if err := check(address, texts); err != nil {
			return err
		}
	}
	return nil
}

// usual gives the remote that Git takes when nothing names one: origin, else the first.
func usual(rs []sio.Remote) sio.Remote {
	return rs[max(0, slices.IndexFunc(rs, func(r sio.Remote) bool { return r.Name == "origin" }))]
}

// together reads the pushes of all folders at the same time, for git starts for each and the call waits: so many folders take as long
// as one. Those of one folder are read one after the other. It gives the first refusal, by the name of the folder.
func together(of map[string][]func() error) error {
	dirs := slices.Sorted(maps.Keys(of))
	errs := make([]error, len(dirs))
	var wait sync.WaitGroup
	for i, d := range dirs {
		wait.Go(func() {
			defer func() {
				if broke := recover(); broke != nil {
					errs[i] = fmt.Errorf("the sentinel broke at this push (%v)", broke)
				}
			}()
			for _, push := range of[d] {
				if err := push(); err != nil && !errors.Is(err, gitwords.ErrNoRepo) { // no repository: git sends nothing
					errs[i] = err
					return
				}
			}
		})
	}
	wait.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func cmpDot(dir string) string { return cmp.Or(dir, ".") }

// mostFolders is from how many folders one call may send: git starts three times for each, all at the same time.
const mostFolders = 10

// mostPushes is how many pushes that differ one call may have: git is asked about each too.
const mostPushes = 40

// unread refuses to send what the sentinel cannot read.
func unread(cause, remedy string) error {
	return msg.Refuse(errid.PrivateUnread, cause, "the sentinel reads each text before it goes to a public host", remedy)
}

// pushes gives why the push p from the repository g does not go out: what the private check finds, or what the sentinel cannot
// read; nil when it may. made says that the line makes a commit first, which is not there yet.
func (e *Element) pushes(l *private.List, g sio.VersionControl, p line.Push, made bool) error {
	switch {
	case g == nil:
		return unread("the sentinel cannot follow the line to the repository that it pushes from", "send the push as a call of its own, with the folder written out: git -C <folder> push ...")
	case p.Unread != "":
		return unread("the sentinel cannot read what the push sends: "+p.Unread, "write the remote and the branch out, with no variable and no setting of an address")
	}
	remote := p.Remote
	if remote == "" {
		rs, err := g.Remotes()
		if err != nil {
			return err
		}
		if len(rs) == 0 {
			return nil // git has no place to push to
		}
		if branch, no := g.Branch(); no == nil { // as git does: the remote of the branch, else origin
			if remote, err = g.PushRemote(branch); err != nil {
				return err
			}
		}
		if remote == "" {
			remote = usual(rs).Name
		}
	}
	refs := p.Refs
	if p.All {
		bs, err := g.Branches()
		if err != nil {
			return err
		}
		for _, b := range bs {
			refs = append(refs, "refs/heads/"+b)
		}
	}
	if p.Tags {
		ts, err := g.Tags()
		if err != nil {
			return err
		}
		for _, t := range ts {
			refs = append(refs, "refs/tags/"+t.Name)
		}
	}
	if made {
		if goes, err := private.Goes(g, l, remote); err != nil || goes {
			return cmp.Or(err, unread("the line makes a commit and pushes it, and the sentinel cannot read a commit that is not there yet", "commit first, then push in a second call"))
		}
		return nil
	}
	for _, ref := range refs {
		err := private.Outgoing(g, l, remote, ref, mostSent)
		if errors.Is(err, sio.ErrTooMuch) {
			return unread(fmt.Sprintf("the push of %s has more than %d MB of new text, too much to read before the call", ref, mostSent>>20),
				"push fewer commits at once (git push "+quote.Word(quote.NoLogin(remote))+" <commit>:refs/heads/<branch>); or, in a project of SE, se push, which reads them all; or a person pushes it in a terminal")
		}
		if err != nil {
			return err
		}
	}
	return nil
}
