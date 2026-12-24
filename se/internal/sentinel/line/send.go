package line

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"se/internal/sentinel/shell"
)

// This file reads what a command sends to another computer (WQ4.4): the refs of a git push, and the texts that gh, curl
// and the tool of se-flow write there.

// Ran is a command of the line that can send: git, gh, node, curl or wget. Dir is the folder that it works in, as targets are given; Astray
// says that the sentinel cannot follow the line there. In is what it reads on its standard input.
type Ran struct {
	Args   []string
	Dir    string
	Astray bool
	Host   string // GH_HOST in force for it
	In     Given

	said  []string // Args with a hole for each substitution that the sentinel can read (Text); nil: there is none
	holes []Given
	wrote []string // the files that the line changed before it
}

// Push is what a git push sends: the remote ("" for that of the branch) and the refs, here and as they are named. All is each
// branch, also for a ref that the sentinel cannot read, and Tags each tag. Unread is another word that the sentinel cannot read, "" for none.
type Push struct {
	Remote    string
	Refs      []string
	To        []string // the names that the refs get there, HEAD for the branch that is checked out
	All, Tags bool
	Unread    string
}

// Pushed reads the command as a git push; false: it is none, or it sends nothing (--delete, --dry-run).
func (r Ran) Pushed() (Push, bool) {
	if shell.Program(r.Args[0]) != "git" {
		return Push{}, false
	}
	sub, rest, configs := gitSub(r.Args[1:])
	if sub != "push" {
		return Push{}, false
	}
	c := grammar{short: "o", long: "push-option repo receive-pack exec"}.read(rest)
	if c.has("d", "delete", "n", "dry-run") {
		return Push{}, false
	}
	p := Push{All: c.has("all", "branches", "mirror"), Tags: c.has("tags", "mirror", "follow-tags")}
	plain := c.plain
	if c.has("repo") {
		p.Remote = c.last("repo")
	} else if len(plain) > 0 {
		p.Remote, plain = plain[0], plain[1:]
	}
	for i := 0; i < len(plain); i++ {
		src, dst, refspec := strings.Cut(strings.TrimPrefix(plain[i], "+"), ":")
		switch {
		case src == "tag" && !refspec && i+1 < len(plain): // git push origin tag v1
			i++
			p.Refs, p.To = append(p.Refs, "refs/tags/"+plain[i]), append(p.To, "refs/tags/"+plain[i])
		case src == "" && dst != "": // it deletes the branch there
			if len(plain) == 1 {
				return Push{}, false
			}
		case src == "" || strings.Contains(src, "*"): // the matching branches, or a pattern
			p.All = true
		default:
			p.Refs, p.To = append(p.Refs, src), append(p.To, cmp.Or(dst, src))
		}
	}
	if len(plain) == 0 && !p.All && !c.has("tags") {
		p.Refs, p.To = []string{"HEAD"}, []string{"HEAD"}
	}
	if n := len(p.Refs); n > 0 {
		p.Refs = slices.DeleteFunc(p.Refs, func(r string) bool { return !isKnown(r) })
		if len(p.Refs) < n { // it may be any of them
			p.Refs, p.All = append(p.Refs, "HEAD"), true
		}
	}
	for _, w := range append([]string{p.Remote}, configs...) {
		if !isKnown(w) {
			p.Unread = shown(w)
		}
	}
	for _, s := range configs { // the address that a setting of this call gives is not that of the remote
		if k := strings.ToLower(s); strings.HasPrefix(k, "remote.") || strings.HasPrefix(k, "url.") {
			p.Unread = "-c " + shown(s)
		}
	}
	return p, true
}

// Deletes gives the branches that the command deletes on the remote, as they are named; none: it deletes none, or sends nothing.
func (r Ran) Deletes() (remote string, names []string) {
	if shell.Program(r.Args[0]) != "git" {
		return "", nil
	}
	sub, rest, _ := gitSub(r.Args[1:])
	c := grammar{short: "o", long: "push-option repo receive-pack exec"}.read(rest)
	plain := c.plain
	if sub != "push" || c.has("n", "dry-run") {
		return "", nil
	}
	if remote = c.last("repo"); remote == "" && len(plain) > 0 {
		remote, plain = plain[0], plain[1:]
	}
	for _, w := range plain {
		name, only := strings.CutPrefix(strings.TrimPrefix(w, "+"), ":")
		if c.has("d", "delete") || only && name != "" {
			names = append(names, shown(name))
		}
	}
	return shown(remote), names
}

// Makes says whether the command makes a commit or moves a branch or a tag: what a push after it sends is not there yet.
func (r Ran) Makes() bool {
	if shell.Program(r.Args[0]) != "git" {
		return false
	}
	sub, rest, _ := gitSub(r.Args[1:])
	return oneOf("commit am rebase commit-tree update-ref fast-import filter-branch merge cherry-pick revert pull reset", sub) ||
		oneOf("branch checkout switch tag", sub) && gitWritesIn(r.Args) && len(rest) > 0
}

// Said is one text that a command sends: its words, or the file that holds them ("-" for standard input), and the name of the
// option that gives it. Any says that the file can be of any kind, such as a program: one that is no text holds none. Named says that the
// name of the file goes out too, and Asks that the command only asks for something: a part that nobody can read stops it not.
type Said struct {
	Name, Text, File string
	Any, Named, Asks bool
}

// ghTexts gives the options of gh that take a text, each with the name of the text, and ghFiles those that take a file with one.
func ghTexts() map[string]string {
	return map[string]string{"--title": "title", "-t": "title", "--body": "body", "-b": "body", "--notes": "notes", "-n": "notes",
		"--comment": "comment", "-c": "comment", "--subject": "subject", "--desc": "description", "-d": "description", "--description": "description", "--message": "message"}
}

func ghFiles() map[string]string {
	return map[string]string{"--body-file": "body", "--notes-file": "notes", "-F": "body", "--input": "input"}
}

var (
	// ghHost is the host in front of a repository: HOST/OWNER/REPO, or an address of the web.
	ghHost = regexp.MustCompile(`^(?:https?://)?([^/\s]+\.[^/\s]+)/[^/\s]+/[^/\s]+`)
	// flowTool is the tool of se-flow, wherever it is.
	flowTool = regexp.MustCompile(`(?:^|/)[\w.-]*flow[\w.-]*\.html$`)
)

// writes are the commands of gh that write a text to the host.
func writes(group, verb string) bool {
	return map[string]bool{"issue create": true, "issue edit": true, "issue comment": true, "issue close": true, "issue reopen": true,
		"pr create": true, "pr edit": true, "pr comment": true, "pr review": true, "pr close": true, "pr merge": true, "pr reopen": true,
		"release create": true, "release edit": true, "release upload": true, "gist create": true, "gist edit": true, "repo create": true, "repo edit": true,
		"label create": true, "label edit": true}[group+" "+verb]
}

// assets gives the files that gh release sends with the tag, args being the words after its verb. The name that a file gets there
// stands behind a number sign.
func assets(args []string) (out []Said) {
	plain := grammar{short: "nFtR", long: "notes notes-file title target discussion-category notes-start-tag repo"}.read(args).plain
	for _, w := range plain[min(1, len(plain)):] {
		file, label, _ := strings.Cut(w, "#")
		out = append(out, Said{Name: "file", File: file, Any: true, Named: true})
		if label != "" {
			out = append(out, Said{Name: "the label of a file", Text: label})
		}
	}
	return out
}

// gist gives what gh gist create and gh gist edit send, args being the words after gist. An edit names its gist first, then the file
// that has the new text.
func gist(args []string) (out []Said) {
	c := grammar{short: "dfa", long: "desc filename add"}.read(args[1:])
	if args[0] == "edit" {
		c.plain = c.plain[min(1, len(c.plain)):]
	} else if len(c.plain) == 0 {
		c.plain = []string{"-"}
	}
	for _, v := range append(c.values("d", "desc"), c.values("f", "filename")...) {
		out = append(out, Said{Name: "description or name", Text: v})
	}
	for _, f := range append(c.plain, c.values("a", "add")...) {
		out = append(out, Said{Name: "file", File: f, Named: true})
	}
	return out
}

// Creates gives the push of a gh repo create that sends what stands in the folder: the new repository has nothing yet, so the whole
// history goes. false: it sends none.
func (r Ran) Creates() (Ran, bool) {
	args := ghCommand(r.Args)
	if shell.Program(args[0]) != "gh" || len(args) < 3 || args[1] != "repo" || args[2] != "create" {
		return Ran{}, false
	}
	c := grammar{short: "dhlgprst", long: "description homepage license gitignore template remote source team"}.read(args[3:])
	if !c.has("push") || !slices.Contains([]string{"", "true"}, c.last("push")) {
		return Ran{}, false
	}
	host := cmp.Or(r.Host, "github.com")
	name := "new"
	if len(c.plain) > 0 && isKnown(c.plain[0]) {
		if name = c.plain[0]; ghHost.MatchString(name) {
			host = ghHost.FindStringSubmatch(name)[1]
		}
	}
	from := cmp.Or(c.last("s", "source"), ".")
	push := Ran{Args: []string{"git", "push", "https://" + host + "/" + name, "HEAD"}, Dir: r.Dir, Astray: r.Astray}
	if !isKnown(from) || r.Astray && !isAbs(from) {
		push.Dir, push.Astray = unknownDir, true
	} else {
		push.Dir, push.Astray = join(r.Dir, from), false
	}
	return push, true
}

// posted gives the texts that a curl or a wget sends to the API of GitHub, and the host. false: it goes elsewhere, or sends none.
func posted(prog string, args []string) (host string, texts []Said, ok bool) {
	c := grammars()[prog].read(args)
	for _, u := range append(c.values("url"), c.plain...) {
		if _, rest, scheme := strings.Cut(u, "://"); scheme {
			u = rest
		}
		at, _, _ := strings.Cut(u, "/")
		at, _, _ = strings.Cut(at[strings.LastIndex(at, "@")+1:], ":")
		if at = strings.ToLower(at); oneOf("api.github.com uploads.github.com", at) {
			host = at
		}
	}
	if host == "" {
		return "", nil, false
	}
	asks := prog == "curl" && (c.has("G", "get") || strings.EqualFold(c.last("X", "request"), "GET"))
	file := func(name, f string) { texts = append(texts, Said{Name: name, File: f, Any: true, Asks: asks}) }
	text := func(name, t string) { texts = append(texts, Said{Name: name, Text: t, Asks: asks}) }
	for _, o := range c.opts {
		switch {
		case prog == "wget":
			if oneOf("post-data body-data", o.name) {
				text("data", o.value)
			} else if oneOf("post-file body-file", o.name) {
				file("data", o.value)
			}
		case oneOf("d data data-ascii data-binary json", o.name):
			if f, is := strings.CutPrefix(o.value, "@"); is {
				file("data", f)
			} else {
				text("data", o.value)
			}
		case o.name == "data-urlencode": // content, name=content, @file or name@file
			if before, f, is := strings.Cut(o.value, "@"); is && !strings.Contains(before, "=") {
				file("data", f)
			} else {
				text("data", o.value)
			}
		case oneOf("F form", o.name): // name=content, name=@file or name=<file, each with ;type=
			name, v, _ := strings.Cut(o.value, "=")
			if strings.HasPrefix(v, "@") || strings.HasPrefix(v, "<") {
				f, _, _ := strings.Cut(v[1:], ";")
				file(name, strings.Trim(f, `"`))
			} else {
				text(name, v)
			}
		case oneOf("data-raw form-string", o.name):
			text("data", o.value)
		case oneOf("T upload-file", o.name):
			file("file", o.value)
		}
	}
	return host, texts, len(texts) > 0
}

// Says gives the texts that the command sends, and the host that it names ("" for that of the repository). false: it is no
// command of gh, of curl to GitHub or of se-flow that sends a text.
func (r Ran) Says() (host string, texts []Said, ok bool) {
	args := r.said
	if args == nil {
		args = r.Args
	}
	args = ghCommand(args)
	if prog := shell.Program(args[0]); prog == "curl" || prog == "wget" {
		return posted(prog, args[1:])
	}
	if shell.Program(args[0]) == "node" && len(args) > 2 && flowTool.MatchString(args[1]) {
		for _, w := range args[2:] { // a card's file, or a text: the sentinel reads the file when there is one
			_, v, eq := strings.Cut(w, "=")
			if !eq || !strings.HasPrefix(w, "--") {
				v = w
			}
			texts = append(texts, Said{Name: args[2], Text: v, File: v, Asks: oneOf("help how look waiting moves template settings check watch", args[2])})
		}
		return "", texts, true
	}
	if shell.Program(args[0]) != "gh" || len(args) < 2 {
		return "", nil, false
	}
	host = r.Host
	api := args[1] == "api"
	if !api && (len(args) < 3 || !writes(args[1], args[2])) {
		return "", nil, false
	}
	release := args[1] == "release"
	if release && oneOf("create upload", args[2]) {
		texts = assets(args[3:])
	}
	if args[1] == "gist" {
		return cmp.Or(host, "github.com"), gist(args[2:]), true
	}
	if args[1] == "repo" && args[2] == "create" { // the remote of the folder is another one
		host = cmp.Or(host, "github.com")
	}
	method, query := "", ""
	for i := 2; i < len(args); i++ {
		name, v, eq := strings.Cut(args[i], "=")
		if !strings.HasPrefix(name, "-") {
			continue
		}
		if len(name) > 2 && name[1] != '-' { // -fbody=x, -Rowner/repo
			v, eq, name = args[i][2:], true, name[:2]
		}
		value := func() string {
			if !eq && i+1 < len(args) {
				i++
				return args[i]
			}
			return v
		}
		switch {
		case name == "--hostname":
			host = value()
		case name == "-R" || name == "--repo":
			if m := ghHost.FindStringSubmatch(value()); m != nil {
				host = m[1]
			}
		case api && slices.Contains([]string{"-X", "--method"}, name):
			method = strings.ToUpper(strings.TrimPrefix(value(), "="))
		case api && slices.Contains([]string{"-f", "--raw-field"}, name):
			k, text, _ := strings.Cut(value(), "=")
			if k == "query" {
				query = text
			}
			texts = append(texts, Said{Name: k, Text: text})
		case api && slices.Contains([]string{"-F", "--field"}, name):
			k, text, _ := strings.Cut(value(), "=")
			if f, file := strings.CutPrefix(text, "@"); file {
				texts = append(texts, Said{Name: k, File: f})
			} else {
				texts = append(texts, Said{Name: k, Text: text})
			}
		case ghFiles()[name] != "" && (!api || name == "--input"):
			texts = append(texts, Said{Name: ghFiles()[name], File: value()})
		case ghTexts()[name] != "" && !api && !(release && name == "-d"): // -d makes the release a draft
			texts = append(texts, Said{Name: ghTexts()[name], Text: value()})
		}
	}
	if api && (method == "GET" || slices.Contains(args, "graphql") && query != "" && isKnown(query) && !strings.Contains(query, "mutation")) {
		for i := range texts { // a look at GitHub
			texts[i].Asks = true
		}
	}
	return host, texts, true
}

// Commits says whether the command is a git commit.
func (r Ran) Commits() bool {
	sub, _, _ := gitSub(r.Args[1:])
	return shell.Program(r.Args[0]) == "git" && sub == "commit"
}

// Branch gives the branch that is checked out after the command, where on was before it. is says whether a branch is there. A
// branch that the sentinel cannot read is dev, the default branch.
func (r Ran) Branch(on, dev string, is func(string) bool) string {
	if shell.Program(r.Args[0]) != "git" {
		return on
	}
	sub, rest, _ := gitSub(r.Args[1:])
	c := grammar{short: "bBcC", long: "orphan create force-create conflict pathspec-from-file"}.read(rest)
	switch {
	case sub == "symbolic-ref" && len(c.plain) > 1:
		return strings.TrimPrefix(c.plain[1], "refs/heads/")
	case sub != "checkout" && sub != "switch":
		return on
	}
	to := cmp.Or(c.last("b", "c", "orphan", "create"), c.last("B", "C", "force-create"))
	switch {
	case to != "" && isKnown(to):
		if !c.has("B", "C", "force-create") && is(to) { // it is there, so Git refuses to make it
			return on
		}
		return to
	case to == "" && (len(c.plain) != 1 || c.dashed): // the files of a branch, or nothing
		return on
	case to != "" || c.plain[0] == "-" || !isKnown(c.plain[0]):
		return dev
	case c.plain[0] == dev || is(c.plain[0]):
		return c.plain[0]
	}
	return on // a file, or a commit
}
