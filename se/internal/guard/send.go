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
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/process/guards/line"
	"se/internal/process/guards/shell"
)

// This file reads what an agent sends to a public host (WQ4.4, F54.d), in each project, also in one that is not SE's: a git
// push, a text of gh, curl, wget or se-flow, and a call of a tool for GitHub or for se-flow.

// mostSent is how much text of a push the guard reads: a verdict that comes after the time of a hook lets the call pass.
const mostSent = 512 << 10

// mostFile is the largest file that the guard opens to see whether it is a text.
const mostFile = 64 << 20

// readable is what a send must be.
const readable = "the guard reads each text before it goes to a host that everybody can read (F54.d)"

// quietly gives the arguments of an action without its texts.
func quietly(args []string) []string {
	return slices.DeleteFunc(slices.Clone(args), func(a string) bool { return strings.HasPrefix(a, private.TextMark) })
}

// senders matches a line with a program that can send a text.
var senders = regexp.MustCompile(`(?i)\b(?:git|gh|node|curl|wget)\b`)

// lists gives the entry of the rule private.send for a write of a private list, or nil.
func (e *Element) lists(a *msg.Action, at Place) *line.Entry {
	if at.Lists == nil {
		return nil
	}
	lists := at.Lists()
	if shell.Shell(a.Tool) { // a long line costs time: only one that can name a list is read
		text := marks.Replace(strings.Join(a.Args, " "))
		if !strings.ContainsAny(text, "$*?") && !slices.ContainsFunc(lists, func(l string) bool {
			return strings.Contains(strings.ToLower(text), strings.ToLower(path.Base(l))) || strings.Contains(text, path.Base(path.Dir(l)))
		}) {
			return nil
		}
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
	for _, t := range writes {
		p := path.Clean(at.Path(t))
		if slices.ContainsFunc(lists, func(l string) bool {
			return strings.EqualFold(p, path.Clean(l)) || strings.EqualFold(p, path.Dir(path.Clean(l)))
		}) {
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
	if a.Tool != "bash" && a.Tool != "pwsh" || len(a.Args) == 0 {
		return nil
	}
	whole := a.Args[0]
	if !senders.MatchString(marks.Replace(whole)) && !strings.Contains(whole, "$") {
		return nil
	}
	if a.Tool == "pwsh" {
		whole = line.FromPwsh(whole)
	}
	repo := func(r line.Ran) sio.VersionControl {
		if r.Astray || at.Repo == nil {
			return nil
		}
		return at.Repo(at.Path(cmpDot(r.Dir)))
	}
	made := false
	all := sync.OnceValue(func() line.Reading { // with each write, also one in the repository
		return line.Read(whole, at.Env, func(string) (string, bool) { return "", false }, nil, nil)
	})
	var ran []line.Ran
	if a.Tool == "bash" && at.read != nil {
		ran = at.read.Ran
	} else {
		ran = all().Ran
	}
	unread := func(what, address string) *line.Entry {
		return refuse(msg.Refuse(errid.PrivateUnread, "the guard cannot read "+what+", which goes to "+cmp.Or(private.HostOf(address), "another computer"), readable,
			"write the text to a file first, and send that in a second call"))
	}
	for _, r := range ran {
		if r.Makes() {
			made = true
		}
		if dir, host, ok := r.Creates(); ok { // a new repository gets the whole history
			if list == nil {
				l, err := at.Private()
				if err != nil {
					return refuse(err)
				}
				list = l
			}
			q := r
			q.Dir = inFolder(r.Dir, dir)
			to := line.Push{Remote: "https://" + cmp.Or(host, "github.com") + "/new/repository.git", Refs: []string{"HEAD"}}
			if err := e.pushes(list, repo(q), to, made); err != nil && !errors.Is(err, vcs.ErrNoRepo) {
				return refuse(err)
			}
		}
		if p, ok := r.Pushed(); ok {
			if at.nowhere(r) { // no repository: git sends nothing
				continue
			}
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
		} else if g := repo(r); g != nil && strings.TrimSuffix(path.Base(r.Args[0]), ".exe") == "gh" {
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
			if s.Unread() || s.File == "-" { // the words of a here-document stand in the line
				if elsewhere(whole) || s.File == "-" && piped(whole) {
					return unread("the text "+s.Name, address)
				}
				texts = append(texts, private.Text{At: s.Name, Body: whole})
				continue
			}
			if s.File != "" {
				switch n := writesOf(all().Targets, s.File); { // the file has another text when the call runs
				case n == 1 && here(whole, s.File) && !elsewhere(whole):
					texts = append(texts, private.Text{At: "the line that writes " + s.File, Body: whole})
				case n > 0:
					return unread("the file "+s.File+", which the same line writes", address)
				}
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
				if left -= len(b); err == nil && left < 0 || err != nil && !errors.Is(err, sio.ErrNotFound) {
					return refuse(msg.Refuse(errid.PrivateUnread, fmt.Sprintf("the call sends more than %d KB of text in files, too much to read before the call", mostSent>>10), readable,
						"send fewer files, or smaller ones, in one call; or the person sends them in a terminal"))
				}
			}
			b, err := at.Files.Small(at.Path(p), mostFile)
			switch {
			case err == nil:
				texts = append(texts, private.Text{At: s.File, Line: 1, Body: string(b)})
			case s.Text == "": // the option takes a file, and nothing else
				return unread("the file "+s.File, address)
			}
		}
		if x := check(address, texts); x != nil {
			return x
		}
	}
	return nil
}

// nowhere says whether the command works in a folder of no repository.
func (p Place) nowhere(r line.Ran) bool {
	if r.Astray {
		return false
	}
	dir := p.Path(cmpDot(r.Dir))
	if _, err := p.Files.Rel(dir); err == nil {
		return false
	}
	_, ok := p.Files.Holder(dir)
	return !ok
}

// hereDoc is the start of a text that the line holds itself: $(cat <<'EOF'. docStart is that of any here-document, with its mark.
var (
	hereDoc  = regexp.MustCompile(`\$\(\s*cat\s+<<`)
	docStart = regexp.MustCompile(`<<-?[ \t]*(\\|'|")?([\w.-]+)['"]?`)
)

// withoutDocs gives the line without the texts of its here-documents: of those whose mark stands in quotes, for the shell changes
// nothing in them, or with all of each one.
func withoutDocs(text string, all bool) string {
	var out strings.Builder
	for {
		m := docStart.FindStringSubmatchIndex(text)
		if m == nil {
			return out.String() + text
		}
		mark, literal := text[m[4]:m[5]], m[2] >= 0
		begin := strings.IndexByte(text[m[1]:], '\n')
		if begin < 0 {
			return out.String() + text
		}
		begin += m[1] + 1
		end := begin
		for end < len(text) {
			l, _, _ := strings.Cut(text[end:], "\n")
			end = min(end+len(l)+1, len(text))
			if strings.TrimLeft(l, "\t") == mark {
				break
			}
		}
		out.WriteString(text[:begin])
		if !literal && !all {
			out.WriteString(text[begin:end])
		}
		text = text[end:]
	}
}

// from is a file that the shell gives as standard input. sender is a command that takes it.
var (
	from   = regexp.MustCompile(`(?:^|[^<])<\s*[^<(&\s]`)
	sender = regexp.MustCompile(`(?:^|[\s;&(])(?:gh|curl|wget)(?:\.exe)?\s`)
	says   = regexp.MustCompile(`(?:^|[;&(\n]|&&)\s*(?:(?:echo|printf)\s[^;&\n]*|cat\s*<<-?\s*\S+\s*)$`)
)

// piped says whether standard input of a sender in the line comes from a place that the guard does not read: a file, or a command
// other than one that says its own words.
func piped(text string) bool {
	text = withoutDocs(text, true)
	if from.MatchString(text) {
		return true
	}
	parts := strings.Split(strings.ReplaceAll(text, "||", ";"), "|")
	for i := 1; i < len(parts); i++ {
		if sender.MatchString(" "+parts[i]+" ") && !says.MatchString(strings.TrimRight(parts[i-1], " \t\n")) {
			return true
		}
	}
	return false
}

// writesOf counts the writes of the file among the targets of a line.
func writesOf(targets []string, file string) (n int) {
	for _, t := range targets {
		if path.Clean(t) == path.Clean(file) {
			n++
		}
	}
	return n
}

// here says whether the line itself holds the words that it writes into the file.
func here(text, file string) bool {
	name := regexp.QuoteMeta(strings.TrimPrefix(file, "./"))
	return regexp.MustCompile(`(?:^|[;&(\n])\s*(?:cat\s*|cat\s*<<-?\s*\S+\s*|(?:echo|printf)\s[^|;&\n]*)>{1,2}\s*["']?(?:\./)?` + name).MatchString(text)
}

// other is a text that comes from elsewhere: another command, or a variable.
var other = regexp.MustCompile("\\$\\(|`|\\$\\{?[A-Za-z_]")

// elsewhere says whether a text of the line can come from another place than the line.
func elsewhere(text string) bool {
	return other.MatchString(hereDoc.ReplaceAllString(withoutDocs(text, false), ""))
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
		return msg.Refuse(errid.PrivateUnread, cause, readable, remedy)
	}
	switch {
	case g == nil:
		return again("the guard cannot follow the line to the repository that it pushes from", "send the push as a call of its own, with the folder written out: git -C <folder> push ...")
	case p.Unread != "":
		return again("the guard cannot read what the push sends: "+p.Unread, "write the remote and the branch out, with no variable and no setting of an address")
	}
	remotes := []string{p.Remote}
	if p.Remote == "" { // a setting of the branch can name any of them
		rs, err := g.Remotes()
		if err != nil {
			return err
		}
		remotes = nil // with none, git has no place to push to
		for _, r := range rs {
			remotes = append(remotes, r.Name)
		}
	}
	for _, remote := range remotes {
		if err := e.pushesTo(l, g, p, remote, made, again); err != nil {
			return err
		}
	}
	return nil
}

// maxRefs is how many branches and tags of one push the guard reads.
const maxRefs = 20

// pushesTo is pushes for one remote.
func (e *Element) pushesTo(l *private.List, g sio.VersionControl, p line.Push, remote string, made bool, again func(cause, remedy string) error) error {
	goes, err := private.Goes(g, l, remote)
	if err != nil || !goes {
		return err
	}
	refs := slices.Clone(p.Refs)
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
	name := remote
	if strings.Contains(name, "://") { // it can hold a token
		name = "<remote>"
	}
	if made {
		return again("the line makes a commit and pushes it, and the guard cannot read a commit that is not there yet", "commit first, then push in a second call")
	}
	if len(refs) > maxRefs {
		return again(fmt.Sprintf("the push has %d branches and tags, too many to read before the call", len(refs)), "push them one after another; or, in a project of SE, se push")
	}
	var names []private.Text
	for _, n := range p.Names {
		names = append(names, private.Text{At: "the name of a branch or a tag", Body: n})
	}
	for _, ref := range refs {
		err := private.Outgoing(g, l, remote, ref, mostSent, names...)
		if r := (*msg.Refusal)(nil); err != nil && ref != "HEAD" && !errors.As(err, &r) && !errors.Is(err, sio.ErrTooMuch) { // the line makes the branch itself, at the commit of now
			err = private.Outgoing(g, l, remote, "HEAD", mostSent, names...)
		}
		if errors.Is(err, sio.ErrTooMuch) {
			return again(fmt.Sprintf("the push of %s has more than %d KB of new text, too much to read before the call", ref, mostSent>>10),
				"push fewer commits at once (git push "+name+" <commit>:refs/heads/<branch>); or, in a project of SE, se push, which reads them all; or a person pushes it in a terminal")
		}
		if err != nil {
			return err
		}
	}
	return nil
}
