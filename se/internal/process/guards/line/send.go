package line

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"
)

// This file reads what a command sends to another computer (WQ4.4): the refs of a git push, and the texts that gh, curl, wget
// and the tool of se-flow write there.

// Ran is a command of the line that can send: git, gh, node, curl or wget. Dir is the folder that it works in, as targets are given; Astray
// says that the guard cannot follow the line there. Line is the line that holds it, with its here-documents.
type Ran struct {
	Args   []string
	Dir    string
	Astray bool
	Host   string // GH_HOST in force for it
	Line   string
}

// Push is what a git push sends: the remote ("" for that of the branch) and the refs, here and as they are named. All is each
// branch, also for a ref that the guard cannot read, and Tags each tag. Unread is another word that the guard cannot read, "" for none.
type Push struct {
	Remote    string
	Names     []string // the names that the refs get there
	Refs      []string
	All, Tags bool
	Unread    string
}

// Pushed reads the command as a git push; false: it is none, or it sends nothing (--delete, --dry-run).
func (r Ran) Pushed() (Push, bool) {
	if program(r.Args[0]) != "git" {
		return Push{}, false
	}
	sub, rest, configs := gitSub(r.Args[1:])
	if sub != "push" {
		return Push{}, false
	}
	c := landGrammar(sub).read(rest)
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
			p.Refs = append(p.Refs, "refs/tags/"+plain[i])
		case src == "" && dst != "": // it deletes the branch there
			if len(plain) == 1 {
				return Push{}, false
			}
		case src == "" || strings.Contains(src, "*"): // the matching branches, or a pattern
			tags := strings.HasPrefix(src, "refs/tags/") || strings.HasPrefix("refs/tags/", strings.TrimRight(src, "*")) && src != ""
			p.Tags = p.Tags || tags
			p.All = p.All || !strings.HasPrefix(src, "refs/tags/")
		default:
			p.Refs = append(p.Refs, src)
			if name := cmp.Or(dst, src); isKnown(name) && name != "HEAD" {
				p.Names = append(p.Names, strings.TrimPrefix(strings.TrimPrefix(name, "refs/heads/"), "refs/tags/"))
			}
		}
	}
	if len(plain) == 0 && !p.All && !c.has("tags") {
		p.Refs = []string{"HEAD"}
	}
	if n := len(p.Refs); n > 0 {
		p.Refs = slices.DeleteFunc(p.Refs, func(r string) bool { return !isKnown(r) })
		if len(p.Refs) < n { // it may be any of them
			p.Refs, p.All = append(p.Refs, "HEAD"), true
		}
	}
	for _, w := range append([]string{p.Remote}, configs...) {
		if !isKnown(w) {
			p.Unread = "a variable in the remote or in a setting" // the word can hold a token
		}
	}
	for _, s := range configs { // the address that a setting of this call gives is not that of the remote
		if k := strings.ToLower(s); strings.HasPrefix(k, "remote.") || strings.HasPrefix(k, "url.") {
			p.Unread = "a setting of an address (-c)"
		}
	}
	return p, true
}

// Makes says whether the command makes a commit or moves a branch or a tag: what a push after it sends is not there yet.
func (r Ran) Makes() bool {
	if program(r.Args[0]) != "git" {
		return false
	}
	sub, rest, _ := gitSub(r.Args[1:])
	if sub == "branch" && slices.ContainsFunc(rest, func(w string) bool { return oneOf("-m -M --move", w) }) { // the commits stay
		return false
	}
	return oneOf("commit am rebase commit-tree update-ref fast-import filter-branch", sub) || len(landed(sub, rest)) > 0 && sub != "push" && sub != "fetch" ||
		sub == "tag" && gitWritesIn(r.Args)
}

// Said is one text that a command sends: its words, or the file that holds them ("-" for standard input), and the name of the
// option that gives it. Any says that the file can be of any kind, such as a program: one that is no text holds none.
type Said struct {
	Name, Text, File string
	Any              bool
}

// Unread says that the guard cannot read the words of the text: they come out of a variable or of another command.
func (s Said) Unread() bool { return !isKnown(s.Text) || !isKnown(s.File) }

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
		"release create": true, "release new": true, "release edit": true, "release upload": true, "issue new": true, "pr new": true, "gist new": true, "repo new": true, "gist create": true, "gist edit": true, "repo create": true, "repo edit": true,
		"label create": true, "label edit": true}[group+" "+verb]
}

// assets gives the files that gh release sends with the tag, args being the words after its verb. The name that a file gets there
// stands behind a number sign.
func assets(args []string) (out []Said) {
	plain := grammar{short: "nFtR", long: "notes notes-file title target discussion-category notes-start-tag repo"}.read(args).plain
	for _, w := range plain[min(1, len(plain)):] {
		file, label, _ := strings.Cut(w, "#")
		out = append(out, Said{Name: "file", File: file, Any: true})
		if label != "" {
			out = append(out, Said{Name: "the name of " + file, Text: label})
		}
	}
	return out
}

// posted gives the texts that a curl or a wget sends to the API of GitHub, and the host. false: it goes elsewhere, or sends none.
func posted(program string, args []string) (host string, texts []Said, ok bool) {
	c := grammars()[program].read(args)
	for _, u := range append(c.values("url"), c.plain...) {
		if at := hostOf(u); oneOf("api.github.com uploads.github.com", at) {
			host = at
		}
	}
	if host == "" {
		return "", nil, false
	}
	file := func(name, f string) { texts = append(texts, Said{Name: name, File: f, Any: true}) }
	text := func(name, t string) { texts = append(texts, Said{Name: name, Text: t}) }
	for _, o := range c.opts {
		switch {
		case program == "wget" && oneOf("post-data body-data", o.name):
			text("data", o.value)
		case program == "wget" && oneOf("post-file body-file", o.name):
			file("data", o.value)
		case program == "wget":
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

// hostOf gives the host of a web address, with or without its scheme.
func hostOf(u string) string {
	if _, rest, scheme := strings.Cut(u, "://"); scheme {
		u = rest
	}
	at, _, _ := strings.Cut(u, "/")
	at, _, _ = strings.Cut(at[strings.LastIndex(at, "@")+1:], ":")
	return strings.ToLower(at)
}

// program gives the name of the program of a word, with no folder and no .exe.
func program(w string) string {
	return strings.TrimSuffix(strings.ToLower(path.Base(strings.ReplaceAll(w, `\`, "/"))), ".exe")
}

// Creates says whether the command makes a repository on the host and pushes the history of the folder dir there (gh repo create
// --push), with the branch that is checked out.
func (r Ran) Creates() (dir, host string, ok bool) {
	if len(r.Args) < 3 || program(r.Args[0]) != "gh" || r.Args[1] != "repo" || !oneOf("create new", r.Args[2]) {
		return "", "", false
	}
	dir = "."
	for i, w := range r.Args {
		name, v, eq := strings.Cut(w, "=")
		switch {
		case name == "--push" && v != "false":
			ok = true
		case (name == "--source" || name == "-s") && eq:
			dir = v
		case (name == "--source" || name == "-s") && i+1 < len(r.Args):
			dir = r.Args[i+1]
		}
	}
	return dir, r.Host, ok
}

// flags gives the short and long options of a command of gh that take no value, though they take one in another.
func flags(group, verb string) string {
	return map[string]string{"pr create": "-d -f -w", "pr new": "-d -f -w", "pr review": "-c --comment -a -r", "pr merge": "-d -s -m -r", "pr close": "-d",
		"issue create": "-w", "release create": "-d", "release new": "-d", "release edit": "-d", "gist create": "-w"}[group+" "+verb]
}

// Says gives the texts that the command sends, and the host that it names ("" for that of the repository). false: it is no
// command of gh, of se-flow, or of curl and wget to GitHub that sends a text.
func (r Ran) Says() (host string, texts []Said, ok bool) {
	args := r.Args
	if program(args[0]) == "node" && len(args) > 2 && flowTool.MatchString(args[1]) {
		for _, w := range args[2:] { // a card's file, or a text: the guard reads the file when there is one
			_, v, eq := strings.Cut(w, "=")
			if !eq || !strings.HasPrefix(w, "--") {
				v = w
			}
			texts = append(texts, Said{Name: args[2], Text: v, File: v})
		}
		return "", texts, true
	}
	if p := program(args[0]); p == "curl" || p == "wget" {
		return posted(p, args[1:])
	}
	if program(args[0]) != "gh" || len(args) < 2 {
		return "", nil, false
	}
	host = r.Host
	api := args[1] == "api"
	if !api && (len(args) < 3 || !writes(args[1], args[2])) {
		return "", nil, false
	}
	words := 0
	release := args[1] == "release"
	if release && oneOf("create new upload", args[2]) {
		texts = assets(args[3:])
	}
	for i := 2; i < len(args); i++ {
		name, v, eq := strings.Cut(args[i], "=")
		if !strings.HasPrefix(name, "-") {
			if args[1] == "gist" && i > 2 { // each word is a file that it sends, but the first of an edit, which names the gist
				if words++; args[2] != "edit" || words > 1 {
					texts = append(texts, Said{Name: "file", File: args[i]})
				}
			}
			continue
		}
		if !api && oneOf(flags(args[1], args[2]), name) {
			continue
		}
		if !api && len(name) > 2 && name[1] != '-' && oneOf(flags(args[1], args[2]), name[:2]) { // -db x is -d -b x
			args = slices.Clone(args)
			args[i] = "-" + args[i][2:]
			i--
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
		case args[1] == "gist" && oneOf("-f --filename", name): // the name that standard input gets there
			texts = append(texts, Said{Name: "the name of the file", Text: value()})
		case args[1] == "gist" && oneOf("-a --add", name):
			texts = append(texts, Said{Name: "file", File: value()})
		case name == "--hostname":
			host = value()
		case name == "-R" || name == "--repo":
			if m := ghHost.FindStringSubmatch(value()); m != nil {
				host = m[1]
			}
		case api && slices.Contains([]string{"-f", "--raw-field"}, name):
			k, text, _ := strings.Cut(value(), "=")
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
		case ghTexts()[name] != "" && !api:
			texts = append(texts, Said{Name: ghTexts()[name], Text: value()})
		}
	}
	if args[1] == "gist" && args[2] != "edit" && words == 0 {
		texts = append(texts, Said{Name: "standard input", File: "-"})
	}
	return host, texts, true
}
