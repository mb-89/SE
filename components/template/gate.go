package template

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"kern/v4/git"
)

// The template gate SE's PreToolUse hook runs on a write through the GitHub tools or `gh`, on a
// file tool's write of a path a template claims, and on the host's call that starts a session
// (docs/templating.md "Templates"), what scripts/se_templates.py's `gate` did; its rules are that
// docstring's, which this file keeps: the command layer first (commandlayer.go), then the write's
// template, judged as SE's filing commands judge a text (FilingFindings), by se.toml `[templates]
// gate` of the checkout whose home holds the target. It answers one JSON object, a deny or the
// findings as context, or nothing; never an allow. A payload it cannot read, or an error before it
// knows that a template applies, passes and logs one line; an error after that denies.

const (
	// GateSeconds bounds a judgement: past it the write passes and the log says so.
	GateSeconds = 10 * time.Second
	// GateSwitch is the machine's switch of the gate.
	GateSwitch    = "SE_TEMPLATES_GATE"
	gateFailed    = "SE's template gate failed on this write (%s), so it was not sent"
	mergeAction   = "pr.merge"
	sessionAction = "session.create"
	// FilesClaimed opens the runtime file of the claimed paths (FilesRuntime).
	FilesClaimed = "claimed"
	promptFill   = "uv run --no-project python %s/scripts/work_tickets.py message write %s --fields-json '<fields>'"
	unreadSaid   = "%s: SE cannot read this body (%s), so it cannot check it against the %s template. Write the body to a file and pass %s."
)

var (
	// GateLog is the gate's log of the writes it let pass without judging, under the project.
	GateLog = filepath.Join(".se", ".runtime", "templates-gate.log")
	// FilesRuntime is the file SE's start writes for the session hook (`gate --runtime`).
	FilesRuntime = filepath.Join(".se", ".runtime", "templates-files")
	// ShellKeys are the input keys of a shell tool, whose string the shell reader reads.
	ShellKeys = []string{"command", "input", "script"}
	// GateTools are the guarded GitHub tools, each its action and the arguments that hold its body,
	// title, labels and base ("" where the call has none).
	GateTools = map[string][5]string{
		"issue_write":                       {"issue.edit", "body", "title", "labels", ""},
		"add_issue_comment":                 {"comment.create", "body", "", "", ""},
		"update_issue_comment":              {"comment.edit", "body", "", "", ""},
		"create_pull_request":               {"pr.create", "body", "title", "", "base"},
		"update_pull_request":               {"pr.edit", "body", "title", "", "base"},
		"pull_request_review_write":         {"comment.create", "body", "", "", ""},
		"add_comment_to_pending_review":     {"comment.create", "body", "", "", ""},
		"add_reply_to_pull_request_comment": {"comment.create", "body", "", "", ""},
		"merge_pull_request":                {mergeAction, "commit_message", "commit_title", "", ""},
	}
	// FileTools are Claude Code's file tools, by their whole name; GitHubFileTools the GitHub tools
	// that write files; SessionTools the host's tools that start a session.
	FileTools       = []string{"Write", "Edit", "MultiEdit"}
	GitHubFileTools = []string{"push_files", "create_or_update_file"}
	SessionTools    = []string{"create_session"}
	documentEdits   = []string{"issue.edit", "comment.edit"}
	ghWord          = regexp.MustCompile(`(?:^|[ ;&|(/\n\t])gh `)
	ghWrites        = map[string]map[string]string{
		"issue": {"create": "issue.create", "edit": "issue.edit", "comment": "comment.create"},
		"pr":    {"create": "pr.create", "edit": "pr.edit", "comment": "comment.create", "review": "comment.create", "merge": mergeAction},
	}
	ghValues = []string{"-t", "--title", "-b", "--body", "-F", "--body-file", "-l", "--label", "-B", "--base",
		"-R", "--repo", "-a", "--assignee", "-m", "--milestone", "-p", "--project", "-H",
		"--head", "-r", "--reviewer", "-T", "--template", "--add-label", "--remove-label",
		"--add-assignee", "--remove-assignee", "--add-project", "--remove-project",
		"--add-reviewer", "--remove-reviewer", "--recover", "--type", "--subject",
		"--match-head-commit", "-A", "--author-email"}
	ghOwnBody  = []string{"--fill", "--fill-first", "--fill-verbose", "--template", "-T", "--editor", "-e"}
	ghAPIPaths = []struct {
		pattern *regexp.Regexp
		actions map[string]string
	}{
		{regexp.MustCompile(`^issues$`), map[string]string{"POST": "issue.create"}},
		{regexp.MustCompile(`^issues/(\d+)$`), map[string]string{"PATCH": "issue.edit"}},
		{regexp.MustCompile(`^issues/(\d+)/comments$`), map[string]string{"POST": "comment.create"}},
		{regexp.MustCompile(`^issues/comments/\d+$`), map[string]string{"PATCH": "comment.edit"}},
		{regexp.MustCompile(`^pulls$`), map[string]string{"POST": "pr.create"}},
		{regexp.MustCompile(`^pulls/\d+$`), map[string]string{"PATCH": "pr.edit"}},
		{regexp.MustCompile(`^pulls/\d+/merge$`), map[string]string{"PUT": mergeAction}},
	}
	repoURL = regexp.MustCompile(`^https?://[^/]+/([^/]+/[^/]+)`)
)

// ToolCall is a tool call as a PreToolUse payload gives it: the tool's name, its tool and server
// parts (the payload's mcp_server.name winning) and its input (tool_input, or the JSON object
// Copilot's toolArgs holds).
type ToolCall struct {
	Name, Tool, Server, Cwd, Session string
	Input                            map[string]any
}

// toolParts is a tool's name as its tool and server parts: `mcp__<server>__<tool>`,
// `<server>/<tool>` or `<server>-<tool>`; empty for any other name.
func toolParts(name string) (string, string) {
	if strings.HasPrefix(name, "mcp__") && strings.Contains(name[5:], "__") {
		i := strings.LastIndex(name[5:], "__")
		return name[5+i+2:], name[5 : 5+i]
	}
	for _, separator := range []string{"/", "-"} {
		if i := strings.LastIndex(name, separator); i >= 0 {
			return name[i+1:], name[:i]
		}
	}
	return "", ""
}

// ReadToolCall reads the call of a PreToolUse payload.
func ReadToolCall(payload map[string]any) ToolCall {
	c := ToolCall{Input: map[string]any{}}
	c.Name = firstString(payload, "tool_name", "toolName")
	c.Cwd = firstString(payload, "cwd")
	c.Session = firstString(payload, "session_id", "sessionId")
	c.Tool, c.Server = toolParts(c.Name)
	if server, ok := payload["mcp_server"].(map[string]any); ok {
		if name, ok := server["name"].(string); ok && name != "" {
			c.Server = name
		}
	}
	input, given := payload["tool_input"]
	if !given || input == nil {
		if args, ok := payload["toolArgs"]; ok {
			input = args
			if text, ok := args.(string); ok {
				var decoded any
				if json.Unmarshal([]byte(text), &decoded) == nil {
					input = decoded
				}
			}
		}
	}
	if object, ok := input.(map[string]any); ok {
		c.Input = object
	}
	return c
}

func firstString(payload map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := payload[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

// Shell is the string of the call's first shell key, where it has one.
func (c ToolCall) Shell() (string, bool) {
	for _, key := range ShellKeys {
		if value, ok := c.Input[key].(string); ok {
			return value, true
		}
	}
	return "", false
}

// write is one GitHub write the gate judges: a guarded tool's call, or one gh command of a shell
// call (said names it, unread why its body cannot be read, remedy the option that hands it over).
type write struct {
	call                    ToolCall
	said, action, repo      string
	body, title, base       *string
	labels                  []string
	labelsGiven             bool
	number, comment         *int
	addLabels, removeLabels []string
	unread, remedy          string
	defaultBase, files      bool
}

func whole(v any) *int {
	switch value := v.(type) {
	case float64:
		if value == float64(int(value)) {
			n := int(value)
			return &n
		}
	case int:
		return &value
	}
	return nil
}

func textOf(input map[string]any, key string) *string {
	if key == "" {
		return nil
	}
	if value, ok := input[key].(string); ok {
		return &value
	}
	return nil
}

// toolWrite is the write of a guarded GitHub tool's call.
func toolWrite(c ToolCall) *write {
	row := GateTools[c.Tool]
	w := &write{call: c, said: c.Name, action: row[0], remedy: "--body-file <file>"}
	if c.Tool == "issue_write" && str(c.Input["method"]) == "create" {
		w.action = "issue.create"
	}
	w.body, w.title, w.base = textOf(c.Input, row[1]), textOf(c.Input, row[2]), textOf(c.Input, row[4])
	if row[3] != "" {
		if list, ok := c.Input[row[3]].([]any); ok {
			w.labelsGiven = true
			w.labels = []string{}
			for _, item := range list {
				w.labels = append(w.labels, fmt.Sprint(item))
			}
		}
	}
	w.repo = strip(str(c.Input["owner"])) + "/" + strip(str(c.Input["repo"]))
	numberKey := "issue_number"
	if w.action == mergeAction {
		numberKey = "pullNumber"
	}
	w.number = whole(c.Input[numberKey])
	if w.action == "comment.edit" {
		w.comment = whole(c.Input["comment_id"])
	}
	return w
}

// ghOptions are gh's arguments as option, value pairs (a flag's value nil) and the positionals.
func ghOptions(words, valued []string) ([][2]*string, []string) {
	var found [][2]*string
	var positional []string
	for index := 0; index < len(words); {
		word := words[index]
		index++
		switch {
		case word == "--":
			return found, append(positional, words[index:]...)
		case strings.HasPrefix(word, "--") && strings.Contains(word, "="):
			name, value, _ := strings.Cut(word, "=")
			found = append(found, [2]*string{&name, &value})
		case strings.HasPrefix(word, "-") && len(word) > 1:
			name := word
			switch {
			case in(word, valued):
				value := ""
				if index < len(words) {
					value = words[index]
				}
				index++
				found = append(found, [2]*string{&name, &value})
			case !strings.HasPrefix(word, "--") && in(word[:2], valued):
				short, value := word[:2], word[2:]
				found = append(found, [2]*string{&short, &value})
			default:
				found = append(found, [2]*string{&name, nil})
			}
		default:
			positional = append(positional, word)
		}
	}
	return found, positional
}

func repositoryOf(value string) string {
	if m := repoURL.FindStringSubmatch(value); m != nil {
		return m[1]
	}
	return strings.Trim(strip(value), "/")
}

// readBodyFile is a body file's text (`-` the part's stdin), or why it cannot be read.
func readBodyFile(path, cwd string, stdin Stdin) (*string, string) {
	if strings.Contains(path, Computed) {
		return nil, "the shell computes its file's path"
	}
	if path == "-" {
		switch stdin.Kind {
		case "text":
			value := stdin.Value
			return &value, ""
		case "pipe":
			return nil, "a pipe into --body-file -"
		case "unread":
			return nil, stdin.Value
		case "file":
			path = stdin.Value
		default:
			return nil, "--body-file - with no stdin the gate can see"
		}
	}
	where := path
	if strings.HasPrefix(where, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			where = filepath.Join(home, strings.TrimPrefix(where, "~"))
		}
	}
	if !filepath.IsAbs(where) {
		base := cwd
		if base == "" {
			base = "."
		}
		where = filepath.Join(base, where)
	}
	data, err := os.ReadFile(where)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, path + " does not exist before the command runs"
	case err != nil:
		return nil, fmt.Sprintf("%s cannot be read: %T", path, err)
	case !validUTF8(data):
		return nil, path + " cannot be read: UnicodeDecodeError"
	}
	text := normalizeNewlines(string(data))
	return &text, ""
}

func validUTF8(data []byte) bool { return strings.ToValidUTF8(string(data), "�") == string(data) }

func (w *write) computed(value, what string) *string {
	if strings.Contains(value, Computed) {
		if what == "body" {
			w.unread = ComputedWhy
		}
		return nil
	}
	return &value
}

func splitLabels(value string) []string {
	var found []string
	for _, label := range strings.Split(value, ",") {
		if label = strip(label); label != "" {
			found = append(found, label)
		}
	}
	return found
}

// ghWrite is the write one part's gh command makes, nil where it makes none the gate reads.
func ghWrite(c ToolCall, words []string, stdin Stdin, origin string) *write {
	if len(words) == 0 || strings.Contains(words[0], Computed) {
		return nil
	}
	if base := words[0][strings.LastIndexAny(words[0], `/\`)+1:]; base != "gh" && base != "gh.exe" {
		return nil
	}
	if len(words) > 1 && words[1] == "api" {
		return ghAPI(c, words[2:], stdin, origin)
	}
	found, positional := ghOptions(words[1:], ghValues)
	if len(positional) >= 2 && positional[0] == "pr" && positional[1] == "review" {
		var valued []string
		for _, value := range ghValues {
			if value != "-a" && value != "-r" {
				valued = append(valued, value)
			}
		}
		found, positional = ghOptions(words[1:], valued)
	}
	if len(positional) < 2 {
		return nil
	}
	action := ghWrites[positional[0]][positional[1]]
	if action == "" {
		return nil
	}
	given := map[string]bool{}
	for _, pair := range found {
		given[*pair[0]] = true
	}
	if action == "comment.create" && given["--edit-last"] {
		action = "comment.edit"
	}
	if given["--delete-last"] {
		return nil
	}
	target := ""
	if len(positional) > 2 {
		target = positional[2]
	}
	repo := ""
	for _, pair := range found {
		if (*pair[0] == "-R" || *pair[0] == "--repo") && pair[1] != nil && *pair[1] != "" {
			repo = *pair[1]
			break
		}
	}
	switch {
	case repo != "":
		repo = repositoryOf(repo)
	case strings.Contains(target, "://"):
		repo = repositoryOf(target)
	default:
		repo = origin
	}
	w := &write{call: c, said: "gh " + positional[0] + " " + positional[1], action: action, repo: repo, remedy: "--body-file <file>"}
	if m := regexp.MustCompile(`(\d+)$`).FindStringSubmatch(strings.TrimRight(target, "/")); m != nil && !strings.Contains(target, Computed) {
		n, _ := strconv.Atoi(m[1])
		w.number = &n
	}
	for _, pair := range found {
		name, value := *pair[0], ""
		if pair[1] != nil {
			value = *pair[1]
		}
		switch {
		case name == "-t" || name == "--title" || name == "--subject":
			w.title = w.computed(value, "title")
		case name == "-l" || name == "--label":
			w.labelsGiven = true
			w.labels = append(w.labels, splitLabels(value)...)
		case name == "--add-label":
			w.addLabels = append(w.addLabels, splitLabels(value)...)
		case name == "--remove-label":
			w.removeLabels = append(w.removeLabels, splitLabels(value)...)
		case name == "-B" || name == "--base":
			w.base = w.computed(value, "base")
		case name == "-b" || name == "--body":
			w.body = w.computed(value, "body")
		case name == "-F" || name == "--body-file":
			w.body, w.unread = readBodyFile(value, c.Cwd, stdin)
		case in(name, ghOwnBody):
			w.unread = fmt.Sprintf("gh writes it itself (%s)", name)
		}
	}
	if w.unread != "" {
		w.body = nil
	}
	if action == "pr.create" && w.base == nil {
		w.defaultBase = true
	}
	return w
}

// ghAPI is the write `gh api` makes on one of ghAPIPaths, nil for a read or another endpoint.
func ghAPI(c ToolCall, words []string, stdin Stdin, origin string) *write {
	found, positional := ghOptions(words, GHAPIValues)
	if len(positional) == 0 || strings.Contains(positional[0], Computed) {
		return nil
	}
	owner, name := "", ""
	if parts := strings.Split(origin, "/"); len(parts) >= 2 {
		owner, name = parts[len(parts)-2], parts[len(parts)-1]
	}
	path := strings.NewReplacer("{owner}", owner, "{repo}", name).Replace(positional[0])
	path = strings.Trim(strings.SplitN(path, "?", 2)[0], "/")
	where := regexp.MustCompile(`^repos/([^/]+/[^/]+)/(.+)$`).FindStringSubmatch(path)
	if where == nil {
		return nil
	}
	var fields [][2]string
	var inputs []string
	method := ""
	for _, pair := range found {
		value := ""
		if pair[1] != nil {
			value = *pair[1]
		}
		switch *pair[0] {
		case "-f", "--raw-field", "-F", "--field":
			fields = append(fields, [2]string{*pair[0], value})
		case "--input":
			inputs = append(inputs, value)
		case "-X", "--method":
			if method == "" {
				method = value
			}
		}
	}
	if method == "" {
		method = "GET"
		if len(fields) > 0 || len(inputs) > 0 {
			method = "POST"
		}
	}
	method = strings.ToUpper(method)
	action := ""
	for _, p := range ghAPIPaths {
		if p.pattern.MatchString(where[2]) {
			action = p.actions[method]
		}
	}
	if action == "" {
		return nil
	}
	bodyKey, titleKey := "body", "title"
	if action == mergeAction {
		bodyKey, titleKey = "commit_message", "commit_title"
	}
	w := &write{call: c, said: "gh api " + positional[0], action: action, repo: where[1], remedy: "-F " + bodyKey + "=@<file>"}
	if m := regexp.MustCompile(`^(?:issues|pulls)/(\d+)(?:/merge)?$`).FindStringSubmatch(where[2]); m != nil {
		n, _ := strconv.Atoi(m[1])
		w.number = &n
	}
	if m := regexp.MustCompile(`^issues/comments/(\d+)$`).FindStringSubmatch(where[2]); m != nil {
		n, _ := strconv.Atoi(m[1])
		w.comment = &n
	}
	for _, value := range inputs {
		text, unread := readBodyFile(value, c.Cwd, stdin)
		w.unread = unread
		data := map[string]any{}
		if text != nil {
			if json.Unmarshal([]byte(*text), &data) != nil {
				data = map[string]any{}
			}
		}
		if body, ok := data[bodyKey].(string); ok {
			w.body = &body
		}
		if title, ok := data[titleKey].(string); ok {
			w.title = &title
		}
		if list, ok := data["labels"].([]any); ok {
			w.labelsGiven, w.labels = true, nil
			for _, item := range list {
				w.labels = append(w.labels, fmt.Sprint(item))
			}
		}
		if base, ok := data["base"].(string); ok {
			w.base = &base
		}
	}
	for _, field := range fields {
		key, value, _ := strings.Cut(field[1], "=")
		switch {
		case key == bodyKey && (field[0] == "-F" || field[0] == "--field") && strings.HasPrefix(value, "@"):
			w.body, w.unread = readBodyFile(value[1:], c.Cwd, stdin)
		case key == bodyKey:
			w.body = w.computed(value, "body")
		case key == titleKey:
			w.title = w.computed(value, "title")
		case key == "labels[]":
			w.labelsGiven = true
			w.labels = append(w.labels, value)
		case key == "base":
			w.base = w.computed(value, "base")
		}
	}
	if w.unread != "" {
		w.body = nil
	}
	if action == "pr.create" && w.base == nil {
		w.defaultBase = true
	}
	return w
}

// shellWrites are the gh writes of a shell call; none for any other.
func shellWrites(c ToolCall, project string) ([]*write, error) {
	command, ok := c.Shell()
	if !ok || !ghWord.MatchString(command) {
		return nil, nil
	}
	origin := ""
	if project != "" {
		origin = remoteRepository(project)
	}
	parts, err := ShellParts(command, casefold(c.Name) == "powershell")
	if err != nil {
		return nil, err
	}
	var found []*write
	for _, part := range parts {
		if w := ghWrite(c, Unprefixed(part.Words), part.Stdin, origin); w != nil {
			found = append(found, w)
		}
	}
	return found, nil
}

// remoteRepository is `<host>/<owner>/<repo>` of the checkout's origin remote, "" where it has none.
func remoteRepository(root string) string {
	url, err := git.Run(context.Background(), "", "-C", root, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return urlRepository(strip(url))
}

// GateWorld is what the gate reads outside the checkout: a fresh snapshot kern holds of an issue
// or a pull request (nil where none stands), and one REST read of GitHub.
type GateWorld struct {
	Snapshot func(kind, repo string, number int) map[string]any
	REST     func(root, repo, path string) (map[string]any, error)
}

// RESTThroughGH is one REST read of GitHub through gh, as work_tickets.py `issue_api` reads it.
func RESTThroughGH(root, repo, path string) (map[string]any, error) {
	args := []string{"api", "repos/" + apiRepository(repo) + "/" + path}
	if parts := strings.Split(repo, "/"); len(parts) == 3 {
		args = append(args, "--hostname", parts[0])
	}
	cmd := exec.Command("gh", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh api %s: %v", path, err)
	}
	var found map[string]any
	if err := json.Unmarshal(out, &found); err != nil {
		return nil, fmt.Errorf("GitHub returned invalid JSON for %s", path)
	}
	return found, nil
}

// gate is one run of the gate: the SE checkout whose templates it reads, its world, the switch
// given for a test, and the project where the log goes.
type gate struct {
	se, switched, folder, root string
	world                      GateWorld
	project                    string
}

func (g *gate) log(why string) {
	folder := g.project
	if folder == "" {
		folder = g.se
	}
	path := filepath.Join(folder, GateLog)
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
		return
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer file.Close()
	if lines := splitLines(why, false); len(lines) > 0 {
		why = lines[0]
	}
	fmt.Fprintf(file, "%s passed unjudged: %s\n", time.Now().UTC().Format("2006-01-02T15:04:05Z"), why)
}

// deny and gateContext are the hook's answers, written as json.dumps writes them on one line.
func deny(reason string) string {
	return pyDumps(Object{{"hookSpecificOutput", Object{{"hookEventName", "PreToolUse"},
		{"permissionDecision", "deny"}, {"permissionDecisionReason", reason}}}}, -1)
}

func gateContext(text string) string {
	return pyDumps(Object{{"hookSpecificOutput", Object{{"hookEventName", "PreToolUse"}, {"additionalContext", text}}}}, -1)
}

// checkoutOf is the git checkout holding dir, "" outside any.
func checkoutOf(dir string) string {
	if dir == "" {
		return ""
	}
	for folder := dir; ; folder = filepath.Dir(folder) {
		if _, err := os.Stat(filepath.Join(folder, ".git")); err == nil {
			return folder
		}
		if filepath.Dir(folder) == folder {
			return ""
		}
	}
}

// deciding is the checkout whose se.toml decides for a write to repo: the project's where its
// home holds the target, else SE's own where its home does; "": the write is free.
func (g *gate) deciding(repo string) string {
	var roots []string
	if g.project != "" && isFile(filepath.Join(g.project, "se.toml")) {
		roots = append(roots, g.project)
	}
	for _, root := range append(roots, g.se) {
		if atHome(repo, homeRepositories(root)) {
			return root
		}
	}
	return ""
}

// errJudged is an error after the gate knows that a template applies: it denies.
type errJudged struct {
	err error
	w   *write
}

func (e errJudged) Error() string { return e.err.Error() }

// Judge is the gate's answer for a PreToolUse payload: a JSON object, or "" where it passes.
func (g *gate) Judge(text string) (string, error) {
	var payload map[string]any
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		g.log(fmt.Sprintf("ValueError: the payload is no JSON object (%v)", err))
		return "", nil
	}
	call := ReadToolCall(payload)
	g.project = checkoutOf(call.Cwd)
	entries, err := BlockList(filepath.Join(g.se, "scripts", "doors"))
	if err != nil {
		g.log(err.Error())
		return "", nil
	}
	if refused := CommandRefusal(entries, call); refused != "" {
		return deny(refused), nil
	}
	if in(call.Tool, SessionTools) {
		return g.judgeSession(call), nil
	}
	github := strings.Contains(casefold(call.Server), GateServer)
	if in(call.Name, FileTools) || in(call.Tool, GitHubFileTools) && github {
		return g.judgeFiles(call)
	}
	var writes []*write
	if _, guarded := GateTools[call.Tool]; guarded && github {
		writes = []*write{toolWrite(call)}
	} else if writes, err = shellWrites(call, g.project); err != nil {
		g.log(err.Error())
		return "", nil
	}
	var answers []string
	for _, w := range writes {
		answer, err := g.judgeOne(w)
		if err != nil {
			return "", err
		}
		if answer != "" {
			answers = append(answers, answer)
		}
	}
	for _, answer := range answers {
		if strings.Contains(answer, `"deny"`) {
			return answer, nil
		}
	}
	if len(answers) > 0 {
		return answers[0], nil
	}
	return "", nil
}

func (g *gate) switchOff() bool {
	return g.switched == "" && casefold(strip(os.Getenv(GateSwitch))) == Off
}

func (g *gate) catalog() (Catalog, error) {
	s.mu.Lock()
	s.root, s.repository, s.se, s.tree, s.at = g.se, SERepository, g.se, false, ""
	s.mu.Unlock()
	return CatalogAt(g.se, SERepository, g.se)
}

// namedTemplate is the template a document's own text names for action: the first template
// marker naming a template that shapes action, else the template of the lowest order that shapes
// action and whose own marker the body carries; nil where it names none.
func namedTemplate(templates Catalog, action, body string) *Template {
	for _, m := range templateMarkerLine.FindAllStringSubmatch(body, -1) {
		if t := templates[m[1]]; t != nil && in(action, t.Actions) {
			return t
		}
	}
	lines := map[string]bool{}
	for _, line := range splitLines(body, false) {
		lines[strip(line)] = true
	}
	for _, t := range listed(templates) {
		if in(action, t.Actions) && (t.Marker != "" || t.MarkerPattern != "") && carries(t, lines) {
			return t
		}
	}
	return nil
}

// currentDocument is the issue or comment w edits as it stands on GitHub: kern's fresh snapshot of
// the issue, else one REST read; nil where w names no number or neither answers (logged).
func (g *gate) currentDocument(w *write, root string) map[string]any {
	var found map[string]any
	path := ""
	switch {
	case w.action == "issue.edit" && w.number != nil:
		if g.world.Snapshot != nil {
			found = g.world.Snapshot("issues", w.repo, *w.number)
		}
		path = fmt.Sprintf("issues/%d", *w.number)
	case w.action == "comment.edit" && w.comment != nil:
		path = fmt.Sprintf("issues/comments/%d", *w.comment)
	default:
		return nil
	}
	if found == nil {
		var err error
		if found, err = g.world.REST(root, w.repo, path); err != nil {
			g.log(fmt.Sprintf("%s in %s: the document it edits cannot be read (%v)", w.action, w.repo, err))
			return nil
		}
	}
	if found == nil {
		return nil
	}
	if _, isText := found["body"].(string); found["body"] != nil && !isText {
		return nil
	}
	document := map[string]any{"body": str(found["body"])}
	if w.action == "issue.edit" {
		document["title"] = str(found["title"])
		var labels []string
		if list, ok := found["labels"].([]any); ok {
			for _, label := range list {
				if object, ok := label.(map[string]any); ok {
					labels = append(labels, str(object["name"]))
				} else {
					labels = append(labels, fmt.Sprint(label))
				}
			}
		}
		document["labels"] = labels
	}
	return document
}

// pullDocument is the pull request a merge merges as it stands on GitHub.
func (g *gate) pullDocument(w *write, root string) map[string]any {
	if w.number == nil {
		g.log(fmt.Sprintf("%s in %s: the call names no pull request number, so its pull request is not read", w.action, w.repo))
		return nil
	}
	if g.world.Snapshot != nil {
		if found := g.world.Snapshot("pulls", w.repo, *w.number); found != nil {
			return found
		}
	}
	found, err := g.world.REST(root, w.repo, fmt.Sprintf("pulls/%d", *w.number))
	if err != nil {
		g.log(fmt.Sprintf("%s in %s: the pull request it merges cannot be read (%v)", w.action, w.repo, err))
		return nil
	}
	return found
}

// merging fills a merge call with what GitHub merges by; true where its message is the description.
func (g *gate) merging(w *write, root string) bool {
	where := g.project
	if where == "" {
		where = root
	}
	pull := g.pullDocument(w, where)
	base := ""
	if pull != nil {
		if object, ok := pull["base"].(map[string]any); ok {
			base = str(object["ref"])
		}
	}
	if base == "" {
		base = integrationBranch(root)
	}
	w.base = &base
	if w.unread != "" {
		return false
	}
	if pull == nil {
		if w.body == nil {
			empty := ""
			w.body = &empty
		}
		return false
	}
	if w.title == nil && str(pull["title"]) != "" {
		title := fmt.Sprintf("%s (#%d)", str(pull["title"]), *w.number)
		w.title = &title
	}
	if w.body == nil {
		body := str(pull["body"])
		w.body = &body
		return true
	}
	return false
}

// edited is an edit's template, its findings so far and, where its document names no template,
// the refusal that says so; w becomes the document the edit leaves behind.
func (g *gate) edited(templates Catalog, w *write, root string) (*Template, []Finding, string) {
	where := g.project
	if where == "" {
		where = root
	}
	current := g.currentDocument(w, where)
	var named, before *Template
	given := w.body != nil // the call's own body, before the current one fills in
	if given {
		named = namedTemplate(templates, w.action, *w.body)
	}
	if current != nil {
		before = namedTemplate(templates, w.action, current["body"].(string))
		if w.body == nil && w.unread == "" {
			body := current["body"].(string)
			w.body = &body
		}
		if w.action == "issue.edit" {
			if w.title == nil {
				title := current["title"].(string)
				w.title = &title
			}
			labels := w.labels
			if !w.labelsGiven {
				labels, _ = current["labels"].([]string)
			}
			removed, have := map[string]bool{}, map[string]bool{}
			for _, label := range w.removeLabels {
				removed[casefold(label)] = true
			}
			var kept []string
			for _, label := range labels {
				have[casefold(label)] = true
				if !removed[casefold(label)] {
					kept = append(kept, label)
				}
			}
			for _, label := range w.addLabels {
				if !have[casefold(label)] {
					kept = append(kept, label)
				}
			}
			w.labels, w.labelsGiven = kept, true
		}
	}
	t := named
	if t == nil {
		t = before
	}
	if t == nil {
		if current == nil {
			return nil, nil, ""
		}
		body := ""
		if w.body != nil {
			body = *w.body
		}
		guess, err := Select(templates, w.action, body, w.title, Where{Labels: w.labels, Integration: integrationBranch(root)})
		if err != nil || guess.Template == nil {
			return nil, nil, ""
		}
		return nil, nil, g.unmarkedRefusal(w, guess.Template, where)
	}
	var found []Finding
	if before != nil && given && named == nil {
		found = append(found, Finding{"body", "template", Refuse, fmt.Sprintf("the edit drops the line that names its template (%s); keep `%s`", before.Name, markerOf(before, current["body"].(string)))})
	}
	if w.labelsGiven {
		have := map[string]bool{}
		for _, label := range w.labels {
			have[casefold(label)] = true
		}
		missing := false
		for _, label := range t.Labels {
			missing = missing || !have[casefold(label)]
		}
		if missing {
			found = append(found, Finding{"labels", "template", Refuse, whyNot(t, w.action) + ", and the edit leaves it without them: keep them"})
		}
	}
	return t, found, ""
}

func (g *gate) unmarkedRefusal(w *write, guess *Template, root string) string {
	target := ""
	if w.action == "issue.edit" && w.number != nil {
		target = fmt.Sprintf("#%d", *w.number)
	} else if w.comment != nil {
		target = fmt.Sprintf("comment %d", *w.comment)
	}
	lines := []string{fmt.Sprintf("%s in %s: %s names no template: its body carries no `<!-- se:template <repository>/<name> <version> <digest> -->` line, so SE does not know which template it derives from and judges the edit against none.", w.action, w.repo, target)}
	if w.action == "issue.edit" && w.number != nil {
		stamp := fmt.Sprintf("uv run --no-project python %s stamp %d --worktree %s --repo %s --template %s", filepath.Join(g.se, "scripts", "work_tickets.py"), *w.number, root, w.repo, guess.Name)
		lines = append(lines, fmt.Sprintf("Stamp it with its template once it passes that template's check: %s (the %s template is what a new document like it would take; name another with --template), then send the edit again.", stamp, guess.Name))
	}
	lines = append(lines, fmt.Sprintf("Or %s, through the fill, which writes the marker.", g.instead(w)))
	return strings.Join(lines, "\n")
}

func (g *gate) instead(w *write) string {
	if w != nil && w.files {
		return "write it with se templates fill <template> --path <file>"
	}
	if w != nil && in(w.action, IssueActions) {
		return fmt.Sprintf("file it with uv run --no-project python %s file (backlog file for a ticket)", filepath.Join(g.se, "scripts", "work_tickets.py"))
	}
	return "check it with the se server's templates tool (templates check) and send it again"
}

// judgeOne is the answer for one write, a GitHub tool's or one gh command's of a shell call.
func (g *gate) judgeOne(w *write) (string, error) {
	edit, merge := in(w.action, documentEdits), w.action == mergeAction
	changed := w.body != nil || edit && (w.title != nil || w.labelsGiven)
	if !changed && w.unread == "" && !merge && !(edit && (len(w.addLabels) > 0 || len(w.removeLabels) > 0)) ||
		strings.HasPrefix(w.repo, "/") || strings.HasSuffix(w.repo, "/") || g.switchOff() {
		return "", nil
	}
	root := g.deciding(w.repo)
	if root == "" {
		return "", nil
	}
	settings, err := ReadEnforcement(context.Background(), root)
	if err != nil {
		g.log(err.Error())
		return "", nil
	}
	switched := g.switched
	if switched == "" {
		switched = settings.Gate
	}
	if switched == Off {
		return "", nil
	}
	if w.defaultBase {
		base := integrationBranch(root)
		w.base = &base
	}
	templates, err := g.catalog()
	if err != nil {
		g.log(err.Error())
		return "", nil
	}
	described := merge && g.merging(w, root)
	var t *Template
	var met []Finding
	unmarked := ""
	if edit {
		t, met, unmarked = g.edited(templates, w, root)
	} else {
		body := ""
		if w.body != nil {
			body = *w.body
		}
		var labels []string
		if w.labelsGiven {
			labels = w.labels
		}
		t, met, err = GateTemplate(templates, GateWrite{Action: w.action, Body: body, Title: w.title, Labels: labels, Base: w.base}, root)
		if err != nil {
			g.log(err.Error())
			return "", nil
		}
	}
	if described {
		met = nil
	}
	if unmarked != "" {
		if switched == Warn {
			return gateContext(unmarked), nil
		}
		return deny(unmarked), nil
	}
	if t == nil {
		if w.unread != "" {
			g.log(fmt.Sprintf("%s in %s: SE cannot read its body (%s), and no template applies to an empty one", w.said, w.repo, w.unread))
		}
		return "", nil
	}
	if w.unread != "" {
		said := fmt.Sprintf(unreadSaid, w.said, w.unread, t.Name, w.remedy)
		if switched == Warn {
			return gateContext(said), nil
		}
		return deny(said), nil
	}
	answer, err := g.judged(w, t, met, root, settings, switched)
	if err != nil {
		return "", errJudged{err, w}
	}
	return answer, nil
}

// judged is the answer for w once t applies: its findings judged by the switch.
func (g *gate) judged(w *write, t *Template, found []Finding, root string, settings Enforcement, switched string) (string, error) {
	where := g.project
	if where == "" {
		where = root
	}
	rendered, title, err := filed(t, w.body, nil, w.title)
	if err != nil {
		return "", err
	}
	more, err := FilingFindings(t, g.se, where, w.repo, title, rendered)
	if err != nil {
		return "", err
	}
	found = append(found, more...)
	if len(found) == 0 {
		return "", nil
	}
	command := fmt.Sprintf("%s in %s", w.action, w.repo)
	scripts := filepath.Join(g.se, "scripts")
	if switched == Warn {
		return gateContext(strings.Replace(Report(t, command, found, ReportOptions{Gate: true, Scripts: scripts}),
			"([templates] enforce = warn); filed anyway", "([templates] gate = warn); sent anyway", 1)), nil
	}
	if !Refused(found) {
		return "", nil
	}
	private := false
	for _, f := range found {
		private = private || f.Rule == "private"
	}
	request := RefusalsRequest{Template: t.Name, Repo: w.repo, Action: w.action, Number: w.number}
	if w.title != nil {
		request.Title = *w.title
	}
	issue := in(w.action, IssueActions)
	labels := map[string]bool{}
	for _, label := range w.labels {
		labels[casefold(label)] = true
	}
	held := issue && labels[OffTemplateLabel] && !labels["ready"]
	if held && !private {
		if counted, err := countedRefusals(w.call.Session, request); err == nil && counted.Count >= settings.Refusals {
			return "", nil
		}
	}
	request.Count = true
	counted, err := countedRefusals(w.call.Session, request)
	if err != nil {
		return "", err
	}
	count := counted.Count
	offer := ""
	if issue && !private && count >= settings.Refusals {
		offer = OffTemplateLabel
	}
	return deny(Report(t, command, found, ReportOptions{Refused: true, Hold: offer, Gate: true, Scripts: scripts})), nil
}

// judgeSession is the session gate's answer for a create_session call.
func (g *gate) judgeSession(call ToolCall) string {
	prompt, ok := call.Input["prompt"].(string)
	if !ok || strip(prompt) == "" || g.switchOff() {
		return ""
	}
	s.mu.Lock()
	s.root, s.repository, s.se, s.tree, s.at = g.se, SERepository, g.se, true, ""
	s.mu.Unlock()
	templates, err := CatalogAt(g.se, SERepository, g.se)
	if err != nil {
		g.log(err.Error())
		return ""
	}
	var prompts []*Template
	var names []string
	for _, t := range templates {
		if in(sessionAction, t.Actions) {
			prompts = append(prompts, t)
			names = append(names, t.Name)
		}
	}
	sort.Strings(names)
	first := strip(strings.SplitN(strip(prompt), "\n", 2)[0])
	var t *Template
	for _, name := range names {
		candidate := templates[name]
		if candidate.MarkerPattern != "" {
			if re, err := regexp.Compile(`^(?:` + candidate.MarkerPattern + `)$`); err == nil && re.MatchString(first) {
				t = candidate
				break
			}
		}
	}
	name := "<role>-prompt"
	if t != nil {
		name = t.Name
	}
	fill := fmt.Sprintf(promptFill, filepath.ToSlash(g.se), name)
	if t == nil {
		return deny(fmt.Sprintf("SE's sessions start with a filled session-prompt template, and this prompt is none of %s: write it with %s and start the session with the text it prints; or set %s=off to start it ungated on this machine", strings.Join(names, ", "), fill, GateSwitch))
	}
	fields := promptFields(t, strip(prompt))
	if fields == nil {
		return deny(fmt.Sprintf("this prompt starts as the %s template but is not it as a whole (a line is missing, out of order or extra): write it with %s, its lines as it prints them, notes as its `notes` rows", t.Name, fill))
	}
	repository := str(fields.Value("repository"))
	source, _ := call.Input["source_url"].(string)
	if strip(source) == "" {
		return deny(fmt.Sprintf("the session would start without its repository: the prompt names %s, and the call carries no source_url; give source_url that repository's URL", repository))
	}
	if repositoryNamed(source) != repositoryNamed(repository) {
		return deny(fmt.Sprintf("the prompt names the repository %s, and source_url %s another: start the session with the repository its prompt names", repository, source))
	}
	return ""
}

// promptFields are the fields of a session prompt that is its template's message as a whole; nil
// where it is not.
func promptFields(t *Template, prompt string) Object {
	if strings.Contains(t.Message, "\n") {
		if found := snippetFields(t, prompt); len(found) > 0 {
			return found
		}
		return nil
	}
	for _, line := range splitLines(prompt, false) {
		if found, matched := matchLine(t.Message, line); matched {
			return found
		}
	}
	return nil
}

// repositoryNamed is `<owner>/<repository>` of a repository's URL or name, folded, `.git` dropped.
func repositoryNamed(value string) string {
	value = strings.TrimSuffix(strings.TrimRight(strip(value), "/"), ".git")
	var parts []string
	for _, part := range strings.Split(strings.ReplaceAll(value, ":", "/"), "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	}
	return casefold(strings.Join(parts, "/"))
}
