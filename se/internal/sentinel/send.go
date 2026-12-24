package sentinel

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/msg"
	"se/internal/msg/toolwords"
	"se/internal/private"
	"se/internal/sentinel/line"
)

// This file reads what an agent sends to a public host (WQ4.4, F54.d), in each project, also in one that is not SE's: a git
// push, a text of gh, of curl or of se-flow, and a call of a tool for GitHub or for se-flow.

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
	refuse := func(err error) *line.Entry {
		x := line.Entry{Rule: private.RuleSend, Cause: "the sentinel cannot read what goes out (" + err.Error() + ")"}
		var r *msg.Refusal
		if errors.As(err, &r) {
			x.Cause, x.Remedy = r.Cause, r.Remedy
		}
		return &x
	}
	var list *private.List
	check := func(address string, texts []private.Text) *line.Entry {
		if list == nil {
			l, err := at.Private()
			if err != nil {
				return refuse(err)
			}
			list = l
		}
		if err := list.Send(address, texts); err != nil {
			return refuse(err)
		}
		return nil
	}
	const github = "https://github.com"
	if toolwords.SendsTexts(a.Tool, a.Args) {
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
				return refuse(msg.Refuse(errid.PrivateUnread, "the sentinel cannot read the file "+p+", which goes to "+github, readable,
					"make the file readable, then send it again"))
			}
		}
		return check(github, texts)
	}
	l, sh := line.Of(a)
	if !sh {
		return nil
	}
	repo := func(r line.Ran) sio.VersionControl {
		if r.Astray || at.Repo == nil {
			return nil
		}
		return at.Repo(at.Path(cmpDot(r.Dir)))
	}
	made := false
	var ran []line.Ran
	for _, r := range line.Read(l, at.Env, func(string) (string, bool) { return "", false }, nil, nil).Ran {
		ran = append(ran, r)
		if p, ok := r.Creates(); ok {
			ran = append(ran, p)
		}
	}
	from, each := map[string]bool{}, map[string]bool{} // the folders that something goes out of, and the pushes that differ
	for _, r := range ran {
		p, pushes := r.Pushed()
		if pushes {
			each[fmt.Sprintf("%q %#v", r.Dir, p)] = true
		}
		if _, _, says := r.Says(); pushes || says {
			from[r.Dir] = true
		}
	}
	if len(from) > mostFolders {
		return refuse(msg.Refuse(errid.PrivateUnread, fmt.Sprintf("the line sends from more than %d folders, too much to read before the call", mostFolders), readable,
			"send from fewer folders in one call"))
	}
	if len(each) > mostPushes {
		return refuse(msg.Refuse(errid.PrivateUnread, fmt.Sprintf("the line has more than %d different pushes, too much to read before the call", mostPushes), readable,
			"push several branches with one git push, or make several calls"))
	}
	read, of := map[string]bool{}, map[string][]func() error{} // the pushes that are read, and those of each folder
	for _, r := range ran {
		if r.Makes() {
			made = true
		}
		p, ok := r.Pushed()
		key := fmt.Sprintf("%q %#v %t", r.Dir, p, made)
		if !ok || read[key] {
			continue
		}
		read[key] = true
		if list == nil {
			given, err := at.Private()
			if err != nil {
				return refuse(err)
			}
			list = given
		}
		made := made
		of[r.Dir] = append(of[r.Dir], func() error { return e.pushes(list, repo(r), p, made) })
	}
	if err := together(of); err != nil {
		return refuse(err)
	}
	for _, r := range ran {
		if _, ok := r.Pushed(); ok {
			continue
		}
		host, said, ok := r.Says()
		if !ok {
			continue
		}
		address := github
		if host != "" {
			address = "https://" + host
		} else if g := repo(r); g != nil && r.Args[0] == "gh" {
			if rs, err := g.Remotes(); err == nil && len(rs) > 0 {
				address = rs[0].URL
				for _, x := range rs {
					if x.Name == "origin" {
						address = x.URL
					}
				}
			}
		}
		if list == nil {
			l, err := at.Private()
			if err != nil {
				return refuse(err)
			}
			list = l
		}
		if !list.Public(private.HostOf(address)) {
			continue
		}
		texts, err := given(at, list, r, said, address)
		if err != nil {
			return refuse(err)
		}
		if x := check(address, texts); x != nil {
			return x
		}
	}
	return nil
}

// given gives the texts of said that the command r sends to the address. The error names the first that the sentinel cannot read before
// the line runs, and never a private word.
func given(at Place, list *private.List, r line.Ran, said []line.Said, address string) (texts []private.Text, err error) {
	left := int64(mostSent)
	named := func(p string) string {
		if len(list.Hits(private.Text{Body: p})) > 0 {
			return "a file whose name is private"
		}
		return p
	}
	unread := func(what string) error {
		return msg.Refuse(errid.PrivateUnread, "the sentinel cannot read "+what+", which goes to "+address, readable,
			"write the file first, and send it in a second call")
	}
	// file reads the file at the path p; optional: the word can be a text too
	file := func(p string, whole, optional bool) error {
		if r.Wrote(p, at.Path) {
			return unread("the file " + named(p) + " as the line leaves it")
		}
		if whole {
			size, start, err := at.Files.Look(at.Path(p), 8000)
			if err == nil && bytes.IndexByte(start, 0) >= 0 { // as git tells a program or a picture from a text
				return nil
			}
			if left -= size; err == nil && left < 0 {
				return msg.Refuse(errid.PrivateUnread, fmt.Sprintf("the call sends more than %d MB of text in files, too much to read before the call", mostSent>>20), readable,
					"send fewer files, or smaller ones, in one call")
			}
		}
		b, err := at.Files.Read(at.Path(p))
		if err == nil {
			texts = append(texts, private.Text{At: named(p), Line: 1, Body: string(b)})
			return nil
		}
		if _, _, gone := at.Files.Look(at.Path(p), 0); optional && gone != nil {
			return nil
		}
		return unread("the file " + named(p))
	}
	// all takes what a word or the standard input gives
	all := func(s line.Said, g line.Given) error {
		if g.Unread && !s.Asks {
			return unread("the " + s.Name + " of the command: it comes from another command or from a variable")
		}
		for _, t := range g.Texts {
			texts = append(texts, private.Text{At: s.Name, Body: t})
		}
		for _, f := range g.Files {
			if err := file(f, s.Any, false); err != nil {
				return err
			}
		}
		return nil
	}
	for _, s := range matched(at, r.Dir, said) {
		if s.File == "-" {
			err = all(s, r.In)
		} else if s.Text != "" {
			err = all(s, r.Text(s.Text))
		}
		if err != nil {
			return nil, err
		}
		if s.File == "-" || s.File == "" {
			continue
		}
		p := r.Text(s.File)
		if p.Unread || len(p.Files) > 0 {
			if s.Asks {
				continue
			}
			return nil, unread("the name of the " + s.Name)
		}
		if s.Named {
			texts = append(texts, private.Text{At: "the name of a file", Body: path.Base(p.Texts[0])})
		}
		if err := file(inFolder(r.Dir, p.Texts[0]), s.Any, s.Text != ""); err != nil {
			return nil, err
		}
	}
	return texts, nil
}

// inFolder gives the path of a word that a program in the folder dir reads as a file.
func inFolder(dir, p string) string {
	if dir == "" || path.IsAbs(p) || sio.Drive(p) {
		return p
	}
	return dir + "/" + p
}

// matched gives said with the files that a pattern of the shell names, such as dist/*.txt, in place of the pattern. One that names none
// stays: nobody can read it.
func matched(at Place, dir string, said []line.Said) (out []line.Said) {
	for _, s := range said {
		folder, pattern := path.Split(s.File)
		if !s.Any || !strings.ContainsAny(pattern, "*?[") {
			out = append(out, s)
			continue
		}
		names, _ := at.Files.List(at.Path(inFolder(dir, cmpDot(strings.TrimSuffix(folder, "/")))))
		n := len(out)
		for _, name := range names {
			if ok, _ := path.Match(pattern, name); ok && strings.HasPrefix(name, ".") == strings.HasPrefix(pattern, ".") {
				out = append(out, line.Said{Name: s.Name, File: folder + name, Any: true, Named: s.Named})
			}
		}
		if len(out) == n {
			out = append(out, s)
		}
	}
	return out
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

func cmpDot(dir string) string {
	if dir == "" {
		return "."
	}
	return dir
}

// mostFolders is from how many folders one call may send: git starts three times for each, all at the same time.
const mostFolders = 10

// mostPushes is how many pushes that differ one call may have: git is asked about each too.
const mostPushes = 40

// readable is what the sentinel expects of a send.
const readable = "the sentinel reads each text before it goes to a public host"

// pushes gives why the push p from the repository g does not go out: what the private check finds, or what the sentinel cannot
// read; nil when it may. made says that the line makes a commit first, which is not there yet.
func (e *Element) pushes(l *private.List, g sio.VersionControl, p line.Push, made bool) error {
	again := func(cause, remedy string) error { return msg.Refuse(errid.PrivateUnread, cause, readable, remedy) }
	switch {
	case g == nil:
		return again("the sentinel cannot follow the line to the repository that it pushes from", "send the push as a call of its own, with the folder written out: git -C <folder> push ...")
	case p.Unread != "":
		return again("the sentinel cannot read what the push sends: "+p.Unread, "write the remote and the branch out, with no variable and no setting of an address")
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
			remote = rs[max(0, slices.IndexFunc(rs, func(r sio.Remote) bool { return r.Name == "origin" }))].Name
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
			return cmp.Or(err, again("the line makes a commit and pushes it, and the sentinel cannot read a commit that is not there yet", "commit first, then push in a second call"))
		}
		return nil
	}
	for _, ref := range refs {
		err := private.Outgoing(g, l, remote, ref, mostSent)
		if errors.Is(err, sio.ErrTooMuch) {
			return again(fmt.Sprintf("the push of %s has more than %d MB of new text, too much to read before the call", ref, mostSent>>20),
				"push fewer commits at once (git push "+sio.Quote(sio.NoLogin(remote))+" <commit>:refs/heads/<branch>); or, in a project of SE, se push, which reads them all; or a person pushes it in a terminal")
		}
		if err != nil {
			return err
		}
	}
	return nil
}
