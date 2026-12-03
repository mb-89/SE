package template

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"kern/v4/cli"
	"kern/v4/components/github"
	"kern/v4/index"
)

// The templates component: SE's templates commands as kern's MCP door serves them (docs/start.md
// "Commands as components"). Its commands run the
// same code as `se templates` (commandline.go) in its filing modes: list names the templates,
// draft hands a template's guidance and its fields, check finds everything SE's filing commands
// would refuse, and fill fills a template from the raw input and, with --repo, files the document
// it checked through kern's GitHub component: it asks this binary's template component for the
// filled template (the request port fill-template), then the GitHub component's write verb with it,
// never a body; a refused request fails the command with its reason, and nothing is filed. With
// --head and --base the document is a pull request's description, a field report among them: the
// fill also lists the open pull requests (open-pulls), and updates the one open from head into base,
// else the one --pull names, which a list read before it was opened may lack (update-pull), else
// opens it (open-pull); with --pull alone it updates that one.

// TemplatesName is the component's name, which the wiring's instance names.
const TemplatesName = "templates"

var (
	fillTemplatePort = index.JSONRequest("fill-template", "Makes the filled template of a fill it checked through SE's template component: the template's name, the fields and the raw input.", FillShape, FilledShape)
	fileIssuePort    = index.JSONRequest("file-issue", "Files the issue a fill checked through kern's GitHub component: the filled template the template component made, never a body.", "github.issue-create", "github.written")
	fileCommentPort  = index.JSONRequest("file-comment", "Comments on an issue or a pull request from a fill it checked, through kern's GitHub component: the filled template the template component made, never a body.", "github.issue-comment", "github.written")
	openPullPort     = index.JSONRequest("open-pull", "Opens the pull request a fill checked, from its head into its base, through kern's GitHub component: the filled template the template component made, never a title or a body.", github.PullCreateShape, github.WrittenShape)
	updatePullPort   = index.JSONRequest("update-pull", "Updates the description, and the title, of the pull request a fill checked through kern's GitHub component: the filled template the template component made, never a title or a body.", github.PullUpdateShape, github.WrittenShape)
	openPullsPort    = index.Request[github.ListRef, github.List]("open-pulls", "Lists a repository's open pull requests through kern's GitHub component, so a fill with --head updates the one open from its head into its base in place of opening another.")
	findPullPort     = index.JSONRequest("find-pull", "Lists the pull requests open from a fill's head into its base through kern's relay, a step the session runs: open-pulls where a read cannot wait.", github.StepShape, github.StepAnswerShape)
)

// parsed is a command of Commands read from args, run by nothing yet: its flags and its words.
func parsed(lead string, args []string, stdout, stderr io.Writer) (*command, error) {
	fs := flag.NewFlagSet("se templates "+lead, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	Commands.Flags(fs)
	c := &command{name: lead, call: &cli.Call{Name: "se", Verb: "templates", Lead: lead, Flags: fs, Stdout: stdout, Stderr: stderr},
		flagged: map[string]bool{}, stdout: stdout, stderr: stderr}
	rest := args
	for len(rest) > 0 {
		if strings.HasPrefix(rest[0], "-") && rest[0] != "-" {
			if err := fs.Parse(rest); err != nil {
				return nil, commandError(fmt.Sprintf("se templates %s: %v", lead, err))
			}
			rest = fs.Args()
			continue
		}
		c.positional = append(c.positional, rest[0])
		rest = rest[1:]
	}
	fs.Visit(func(f *flag.Flag) { c.flagged[f.Name] = true })
	return c, nil
}

// answered runs the command lead of args, as `se templates` would: its output, stdout then stderr,
// and an error where it is a usage error.
func answered(lead string, args []string) (string, error) {
	var out, errText bytes.Buffer
	c, err := parsed(lead, args, &out, &errText)
	if err != nil {
		return "", err
	}
	code, err := c.run()
	if err != nil {
		return out.String() + errText.String(), err
	}
	text := out.String() + errText.String()
	if code == 2 {
		return text, commandError(strings.TrimRight(text, "\n"))
	}
	return text, nil
}

// withSE is args with --se naming SE's folder for the core's root (SEFor), where they name none,
// and, where the root is a project's, with --root naming it where they name neither --root nor
// --path: the project's own templates resolve a name before SE's, and SE's are never looked for in
// the project.
func withSE(args []string) []string {
	named := map[string]bool{}
	for _, arg := range args {
		name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if strings.HasPrefix(arg, "-") {
			named[name] = true
		}
	}
	s.mu.Lock()
	root := s.root
	s.mu.Unlock()
	absolute, _ := filepath.Abs(root)
	se := SEFor(absolute)
	if !named["root"] && !named["path"] && !samePath(absolute, se) {
		args = append([]string{"--root", absolute}, args...)
	}
	if named["se"] {
		return args
	}
	return append([]string{"--se", se}, args...)
}

func templatesCommand(lead, mode, usage, summary, mcp string, readOnly bool) index.Part {
	decl := index.CommandDecl{Name: "templates " + lead, Usage: "templates " + lead + " " + usage, Summary: summary,
		Group: "Templates", Class: index.Interactive, Help: summary, MCP: mcp, ReadOnly: readOnly, Writes: !readOnly}
	return index.Command(decl, func(in commandInputs, args []string) (index.Result, error) {
		args = withSE(args)
		if mode != "" {
			args = append([]string{mode}, args...)
		}
		if lead == "fill" {
			return filingFill(args, in.Backend)
		}
		text, err := answered(lead, args)
		return index.Result{Text: text}, err
	})
}

// commandInputs are what a command reads beside its arguments: the backend kern's GitHub component
// chose at start, which the wiring binds to github/backend.
type commandInputs struct {
	Backend string `index:"github-backend"`
}

// filingFill is the component's fill: checked as `se templates fill --filing` checks it, then, with
// --repo, filed through the request ports.
func filingFill(args []string, backend string) (index.Result, error) {
	var out, errText bytes.Buffer
	c, err := parsed("fill", args, &out, &errText)
	if err != nil {
		return index.Result{}, err
	}
	if !c.set("repo") {
		text, err := answered("fill", args)
		return index.Result{Text: text}, err
	}
	var kept []string // the same call without filing, whose check decides
	for i := 0; i < len(args); i++ {
		switch word := args[i]; {
		case filingFlags[word]:
			i++
		case filingFlags[strings.SplitN(word, "=", 2)[0]]:
		default:
			kept = append(kept, word)
		}
	}
	templates, err := c.catalog()
	if err != nil {
		return index.Result{}, err
	}
	if len(c.positional) != 1 {
		return index.Result{}, c.fail("name the template to fill")
	}
	t, err := c.template(templates, c.positional[0])
	if err != nil {
		return index.Result{}, err
	}
	action, err := c.filingAction(t)
	if err != nil {
		return index.Result{}, err
	}
	text, err := answered("fill", kept)
	if err != nil || !strings.HasPrefix(text, Passes+"\n") {
		return index.Result{Text: text}, err
	}
	request := map[string]any{"template": t.Name}
	switch {
	case c.set("input"):
		raw, err := RawInput(c.str("input"))
		if err != nil {
			return index.Result{}, c.fail("%v", err)
		}
		request["raw"] = raw
	default:
		request["raw"] = c.str("input-text")
	}
	if c.set("body-file") {
		body, _, err := c.text("body-file", "body-file")
		if err != nil {
			return index.Result{}, err
		}
		request["body"] = body
	} else {
		source, given := c.str("fields-json"), "--fields-json"
		if c.set("fields") {
			text, _, err := c.text("fields", "fields")
			if err != nil {
				return index.Result{}, err
			}
			source, given = text, "--fields "+c.str("fields")
		}
		values, err := c.fieldValues(source, given)
		if err != nil {
			return index.Result{}, err
		}
		request["fields"] = values
	}
	if c.set("title") {
		request["title"] = c.str("title")
	}
	owner, name, _ := strings.Cut(c.str("repo"), "/")
	write := map[string]any{"owner": owner, "repo": name}
	filling := []index.Ask{fillTemplatePort.Ask(request)}
	switch action {
	case "pr.create":
		head, base := c.str("head"), c.str("base")
		// On the relay a read answers at once or fails, so the list is a step the session runs, which
		// waits for it; on the token and the proxy, a read.
		listing := openPullsPort.Ask(github.ListRef{Owner: owner, Repo: name, State: "open"})
		if backend == github.Relay {
			listing = findPullPort.Ask(github.StepAsk{Tool: "list_pull_requests",
				Input: map[string]any{"owner": owner, "repo": name, "state": "open", "head": owner + ":" + head, "base": base},
				Note:  fmt.Sprintf("list the pull requests open from %s into %s in %s, to update the one open", head, base, c.str("repo"))})
		}
		return index.Result{Requests: append(filling, listing), Then: func(answers []any) (index.Result, error) {
			write["filled"] = answers[0]
			number := openFrom(answers[1], head, base)
			if number == 0 {
				number = c.call.Int("pull") // the one the caller wrote, which a list read before it may lack
			}
			if number > 0 {
				write["number"] = number
				return pullWritten(updatePullPort, write, "updated", c.str("repo"))
			}
			write["head"], write["base"] = head, base
			return pullWritten(openPullPort, write, "opened", c.str("repo"))
		}}, nil
	case "pr.edit":
		return index.Result{Requests: filling, Then: func(answers []any) (index.Result, error) {
			write["filled"], write["number"] = answers[0], c.call.Int("pull")
			return pullWritten(updatePullPort, write, "updated", c.str("repo"))
		}}, nil
	}
	port := fileIssuePort
	if action == "comment.create" {
		write["number"], port = c.call.Int("number"), fileCommentPort
	} else if given := c.call.Flags.Lookup("label").Value.(flag.Getter).Get().([]string); len(given) > 0 {
		write["labels"] = given
	}
	return index.Result{Requests: filling, Then: func(answers []any) (index.Result, error) {
		write["filled"] = answers[0]
		what := "filed"
		if action == "comment.create" {
			what = "commented on"
		}
		return written(port, write, what, c.str("repo"), c.call.Int("number"))
	}}, nil
}

// filingFlags are fill's flags that file the document, which its check runs without: each takes
// a value.
var filingFlags = map[string]bool{"--repo": true, "--number": true, "--label": true, "--head": true, "--base": true, "--pull": true}

// written asks port to write what the fill made, and answers `passes` and the line naming what it
// wrote: `<what> <repo>#<number>: <link>`, the repository and number given where GitHub's answer
// names none.
func written(port *index.RequestPort[any, any], write map[string]any, what, repo string, number int) (index.Result, error) {
	return index.Result{Requests: []index.Ask{port.Ask(write)}, Then: func(answers []any) (index.Result, error) {
		w, _ := answers[0].(map[string]any)
		var shown, n any = w["repo"], w["number"]
		if shown == nil {
			shown = repo
		}
		if n == nil {
			n = number
		}
		url, _ := w["url"].(string)
		return index.Result{Text: fmt.Sprintf("%s\n%s %v#%v: %s\n", Passes, what, shown, n, url)}, nil
	}, Stop: func(string) {}}, nil
}

// pullWritten is written for a pull request, whose number GitHub's answer names.
func pullWritten(port *index.RequestPort[any, any], write map[string]any, what, repo string) (index.Result, error) {
	number, _ := write["number"].(int)
	return written(port, write, what, repo, number)
}

// openFrom is the number of the open pull request from head into base the answer holds, 0 for
// none: a list read's items, or a step's answer of list_pull_requests, each item as GitHub's REST
// API or its tool answers it, with its head's and base's ref.
func openFrom(answer any, head, base string) int {
	var read struct {
		Data any `json:"data"`
	}
	if index.Recode(answer, &read) != nil {
		return 0
	}
	items, _ := read.Data.([]any)
	if wrapped, ok := read.Data.(map[string]any); ok {
		items, _ = wrapped["pull_requests"].([]any)
	}
	for _, item := range items {
		pull, _ := item.(map[string]any)
		h, _ := pull["head"].(map[string]any)
		b, _ := pull["base"].(map[string]any)
		if h["ref"] != head || b != nil && b["ref"] != base {
			continue
		}
		var n int
		if index.Recode(pull["number"], &n) == nil && n > 0 {
			return n
		}
	}
	return 0
}

// TemplatesComponent is the templates component the binary carries.
var TemplatesComponent = index.Declare(TemplatesName, "SE's templates: list names them, draft gives a template's fields, their instructions and their shape, check finds everything SE's filing commands would refuse in a text, or gives the Markdown to file, and fill checks an agent's fields against the raw input and gives the document.",
	index.IO(),
	index.Config("root", ".", "SE's checkout, whose templates the commands read; a detached core runs in its root."),
	templatesCommand("list", "", "[--tree]", "name every template with its actions",
		"Lists SE's templates with the actions each shapes. Use it to find the template for a text before writing it.", true),
	templatesCommand("draft", "--guidance", "[--markdown] [--worktree WORKTREE] [--tree] [--session SESSION] [--page PAGE] template",
		"print a template's fields, their instructions, their shape and its schema",
		"Gives a template's guidance first, once per session (--session) and in pages, then on the last page its fields, what belongs in each (field_says), their shape and a JSON Schema of them. Use it before writing an issue, a pull request or a report SE checks.", true),
	templatesCommand("check", "--filing", "(--body-file BODY_FILE | --fields FIELDS | --body BODY | --fields-json FIELDS_JSON) [--title TITLE] [--render] [--action ACTION] [--repo REPO] [--labels LABELS] [--base BASE] [--worktree WORKTREE] [--tree] [template]",
		"check a text against a template as SE's filing commands would",
		"Checks a text or a fields object against a template as SE's filing commands would: its first line is passes or refused, then every finding or, with --render, the Markdown to file. Use it before filing; it files nothing.", true),
	templatesCommand("fill", "--filing", "[--prompt PROMPT] [--input INPUT | --input-text INPUT_TEXT] [--fields FIELDS | --fields-json FIELDS_JSON | --body-file BODY_FILE] [--title TITLE] [--repo OWNER/REPO] [--number NUMBER] [--label LABEL] [--head HEAD --base BASE] [--pull PULL] [--worktree WORKTREE] [--templates TEMPLATES] [--tree] [--session SESSION] [--page PAGE] template",
		"fill a template from the raw input: the instructions, or the checked document",
		"Fills a template from the raw input: without fields it gives the template's guidance first, once per session (--session) and in pages, then its instructions and empty draft; with fields (or the whole document as --body-file) and the raw input its first line is passes, then the document, or refused, then every finding with its fix and why; trivial deviations are corrected and listed. With --repo it files the document it checked through kern's GitHub component: an issue, or with --number a comment, or with --head and --base a pull request's description, updating the one open from head into base, else the one --pull names, else opening it, or with --pull alone that pull request's, and answers its link. Use it to write any text a template shapes, and to file an issue or a comment.", false),
	fillTemplatePort, fileIssuePort, fileCommentPort, openPullPort, updatePullPort, openPullsPort, findPullPort,
	index.Inlet(func(_ string, read index.Reader, _ index.Commit) error {
		if root, ok := read(index.ConfigPrefix + "root").(string); ok && root != "" {
			s.mu.Lock()
			s.root = root
			s.mu.Unlock()
		}
		return nil
	}),
)
