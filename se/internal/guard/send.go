package guard

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/process/guards/line"
)

// This file reads what an agent sends to a public host (WQ4.4, F54.d), in each project, also in one that is not SE's: a git
// push, a text of gh, curl, wget or se-flow, and a call of a tool for GitHub or for se-flow.

// mostSent is how much text of a push the guard reads: a verdict that comes after the time of a hook lets the call pass.
const mostSent = 1 << 20

// mostFile is the largest file that the guard opens to see whether it is a text.
const mostFile = 64 << 20

// quietly gives the arguments of an action without its texts.
func quietly(args []string) []string {
	return slices.DeleteFunc(slices.Clone(args), func(a string) bool { return strings.HasPrefix(a, private.TextMark) })
}

// lists gives the entry of the rule private.send for a write of a private list, or nil.
func (e *Element) lists(a *msg.Action, at Place) *line.Entry {
	if at.Lists == nil {
		return nil
	}
	var writes []string
	switch {
	case (a.Tool == "bash" || a.Tool == "pwsh") && len(a.Args) > 0:
		text := a.Args[0]
		if a.Tool == "pwsh" {
			text = line.FromPwsh(text)
		}
		writes = line.Read(text, at.Env, func(string) (string, bool) { return "", false }, nil, nil).Targets
	case slices.Contains(writeTools(), a.Tool):
		writes = a.Paths
	}
	if len(writes) == 0 {
		return nil
	}
	lists := at.Lists()
	for _, t := range writes {
		p := path.Clean(at.Path(t))
		if slices.ContainsFunc(lists, func(l string) bool { return strings.EqualFold(p, path.Clean(l)) || strings.EqualFold(p, path.Dir(path.Clean(l))) }) {
			return &line.Entry{Rule: private.RuleSend, Cause: "a write of the private list " + t + ", which says what may leave this computer",
				Remedy: "the person changes the list: tell them the line that you propose, in the chat and with no private word"}
		}
	}
	return nil
}

// sends gives the entry of the rule private.send that the action meets at the place, or nil.
func (e *Element) sends(a *msg.Action, at Place) *line.Entry {
	if at.Private == nil || at.Files == nil {
		return nil
	}
	refuse := func(err error) *line.Entry {
		x := line.Entry{Rule: private.RuleSend, Cause: "the guard cannot read what goes out (" + err.Error() + ")"}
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
	if strings.HasPrefix(a.Tool, "mcp__") && private.Carries(a.Tool, a.Args) {
		var texts []private.Text
		for _, s := range a.Args {
			if s, ok := strings.CutPrefix(s, private.TextMark); ok {
				name, text, _ := strings.Cut(s, "=")
				texts = append(texts, private.Text{At: name, Body: text})
			}
		}
		for _, p := range a.Paths { // a card that the tool of se-flow reads from a file
			if b, err := at.Files.Read(at.Path(p)); err == nil {
				texts = append(texts, private.Text{At: p, Body: string(b)})
			}
		}
		return check(github, texts)
	}
	if a.Tool != "bash" || len(a.Args) == 0 {
		return nil
	}
	repo := func(r line.Ran) sio.VersionControl {
		if r.Astray || at.Repo == nil {
			return nil
		}
		return at.Repo(at.Path(cmpDot(r.Dir)))
	}
	made := false
	for _, r := range line.Read(a.Args[0], at.Env, func(string) (string, bool) { return "", false }, nil, nil).Ran {
		if r.Makes() {
			made = true
		}
		if p, ok := r.Pushed(); ok {
			if list == nil {
				l, err := at.Private()
				if err != nil {
					return refuse(err)
				}
				list = l
			}
			if err := e.pushes(list, repo(r), p, made); err != nil && !errors.Is(err, vcs.ErrNoRepo) { // no repository: git sends nothing
				return refuse(err)
			}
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
		var texts []private.Text
		left := mostSent
		for _, s := range matched(at, r.Dir, said) {
			if s.Unread() { // the words of a here-document stand in the line
				if texts = append(texts, private.Text{At: s.Name, Body: r.Line}); elsewhere(r.Line) {
					return refuse(&msg.Refusal{ID: errid.PrivateUnread, Cause: "the guard cannot read the text " + s.Name + ", which goes to " + address,
						Remedy: "write the text to a file first, and send that in a second call"})
				}
				continue
			}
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
			p := inFolder(r.Dir, s.File)
			if s.Any {
				b, err := at.Files.Small(at.Path(p), mostFile)
				if err == nil && bytes.IndexByte(b[:min(len(b), 8000)], 0) >= 0 { // as git tells a program or a picture from a text
					continue
				}
				if left -= len(b); err == nil && left < 0 {
					return refuse(&msg.Refusal{ID: errid.PrivateUnread, Cause: fmt.Sprintf("the call sends more than %d MB of text in files, too much to read before the call", mostSent>>20),
						Remedy: "send fewer files, or smaller ones, in one call"})
				}
			}
			b, err := at.Files.Read(at.Path(p))
			switch {
			case err == nil:
				texts = append(texts, private.Text{At: s.File, Line: 1, Body: string(b)})
			case s.Text == "": // the option takes a file, and nothing else
				return refuse(&msg.Refusal{ID: errid.PrivateUnread, Cause: "the guard cannot read the file " + s.File + ", which goes to " + address,
					Remedy: "write the file first, and send it in a second call"})
			}
		}
		if x := check(address, texts); x != nil {
			return x
		}
	}
	return nil
}

// hereDoc is the start of a text that the line holds itself: $(cat <<'EOF'.
var hereDoc = regexp.MustCompile(`\$\(\s*cat\s+<<`)

// other is a text that comes from elsewhere: another command, or a variable.
var other = regexp.MustCompile("\\$\\(|`|\\$\\{?[A-Za-z_]")

// elsewhere says whether a text of the line can come from another place than the line.
func elsewhere(text string) bool { return other.MatchString(hereDoc.ReplaceAllString(text, "")) }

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
				out = append(out, line.Said{Name: s.Name, File: folder + name, Any: true})
			}
		}
		if len(out) == n {
			out = append(out, s)
		}
	}
	return out
}

func cmpDot(dir string) string {
	if dir == "" {
		return "."
	}
	return dir
}

// pushes gives why the push p from the repository g does not go out: what the private check finds, or what the guard cannot
// read; nil when it may. made says that the line makes a commit first, which is not there yet.
func (e *Element) pushes(l *private.List, g sio.VersionControl, p line.Push, made bool) error {
	again := func(cause, remedy string) error {
		return &msg.Refusal{ID: errid.PrivateUnread, Cause: cause, Remedy: remedy}
	}
	switch {
	case g == nil:
		return again("the guard cannot follow the line to the repository that it pushes from", "send the push as a call of its own, with the folder written out: git -C <folder> push ...")
	case p.Unread != "":
		return again("the guard cannot read what the push sends: "+p.Unread, "write the remote and the branch out, with no variable and no setting of an address")
	}
	remote := p.Remote
	if remote == "" {
		_, r, err := g.DefaultBranch()
		if remote = r; err != nil || r == "" {
			rs, _ := g.Remotes()
			if len(rs) == 0 {
				return nil // git has no place to push to
			}
			remote = rs[0].Name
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
			return cmp.Or(err, again("the line makes a commit and pushes it, and the guard cannot read a commit that is not there yet", "commit first, then push in a second call"))
		}
		return nil
	}
	for _, ref := range refs {
		err := private.Outgoing(g, l, remote, ref, mostSent)
		if errors.Is(err, sio.ErrTooMuch) {
			return again(fmt.Sprintf("the push of %s has more than %d MB of new text, too much to read before the call", ref, mostSent>>20),
				"push fewer commits at once (git push "+remote+" <commit>:refs/heads/<branch>); or, in a project of SE, se push, which reads them all; or a person pushes it in a terminal")
		}
		if err != nil {
			return err
		}
	}
	return nil
}
