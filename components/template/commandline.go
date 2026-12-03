package template

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"kern/v4/cli"
	"kern/v4/git"
)

// Commands is SE's templates on the command line, `se templates <command>` (work issue
// "go-template-engine-only").
// list names the templates, draft prints a template's empty draft, schema its JSON Schema, check a
// text's findings or the Markdown to file, fill a template's document from the raw input, renew a
// document's new input phase, stale the documents an older template version made, and documents
// checks every document of a folder; check-files checks the files a template claims, and backstop
// plans what a GitHub event's off-template text gets. Flags may come before or after the template.
var Commands = cli.Verb{
	Name: "templates",
	Args: "list|draft|schema|check|fill|renew|stale|documents|check-files|backstop [flags] [template | path ...]",
	Doc:  "SE's templates on the command line: list, draft, schema, check, fill, renew, stale, documents, check-files, backstop",
	Lead: true,
	Exit: "0 done (check: nothing refuses), 1 refused, 2 a usage error",
	Flags: func(fs *flag.FlagSet) {
		fs.String("root", "", "the project: the root of --path's globs (default: the git checkout holding it, else the working directory), whose templates/ and template repositories resolve a name before SE's")
		fs.String("se", "", "SE's checkout, the catalog's last layer (default: the se component's folder, or the project where it is SE)")
		fs.String("path", "", "the file: the template that claims it (file.write); for stale and documents, the folder of the documents")
		fs.Bool("tree", false, "read the working tree's templates/")
		fs.String("templates", "", "read the templates and terms.toml from this folder instead")
		fs.String("body-file", "", "the body as a file")
		fs.String("fields", "", "the field values as a JSON file")
		fs.String("body", "", "the body as text")
		fs.String("fields-json", "", "the field values as JSON text, as --fields holds")
		fs.String("title", "", "the title it would be filed with")
		fs.Bool("render", false, "check: print the Markdown to file where nothing refuses")
		fs.String("action", "", "check: select the template as a write of this action would")
		fs.String("repo", "", "check with --action: the repository written to")
		fs.String("labels", "", "check with --action: the labels, comma-separated")
		fs.String("base", "", "check with --action, fill --filing --repo --head: a pull request's base branch")
		fs.Bool("json", false, "draft: the fields as JSON, not the Markdown")
		fs.Bool("owned", false, "list: the paths the templates own")
		fs.String("input", "", "fill, documents: the raw input, a file or a folder of material")
		fs.String("input-text", "", "fill: the raw input as text")
		fs.String("prompt", "", "fill: what the agent was asked to write")
		fs.String("prompt-file", "", "fill: the prompt as a file")
		fs.String("out", "", "fill: write the document of a template that claims no file here (default: stdout)")
		fs.Bool("filing", false, "check, fill: find what SE's filing commands would refuse (the private terms, the name rule, the dangling commands beside the template's checks) and answer passes or refused")
		fs.Bool("guidance", false, "draft: hand the template's guidance notes first, once per session and in pages; the fields as JSON unless --markdown")
		fs.Bool("markdown", false, "draft --guidance: the Markdown draft, not the fields")
		fs.String("worktree", "", "--filing, --guidance: the project whose private terms and guidance trees are read (default: the working directory)")
		fs.String("session", "", "--guidance, fill --filing: the session whose record names the guidance notes already printed to it")
		fs.Int("page", 1, "--guidance, fill --filing without --session: the page of a longer answer")
		fs.Int("number", 0, "fill --filing --repo: comment on this issue or pull request")
		fs.Var(&labelFlag{}, "label", "fill --filing --repo: a label the filed issue carries; repeatable")
		fs.String("head", "", "fill --filing --repo: open a pull request from this branch into --base, or update the one open from it")
		fs.Int("pull", 0, "fill --filing --repo: update this pull request; with --head, where no pull request open from head is listed")
		fs.String("changed", "", "check-files: check the files changed since this ref, untracked ones too, not the files given")
		fs.String("event-name", "", "backstop: the GitHub event's name, as GITHUB_EVENT_NAME gives it")
		fs.String("event", "", "backstop: the event's JSON file, as GITHUB_EVENT_PATH names it")
		fs.String("backstop", "", "backstop: off or on, in place of se.toml [templates] backstop")
		fs.String("gate", "", "gate: off, warn or refuse, in place of se.toml [templates] gate")
		fs.String("runtime", "", "gate: write the runtime file of the claimed paths under this project root, and judge nothing")
	},
	Run: runCommand,
}

// labelFlag is a repeatable flag's values.
type labelFlag []string

func (l *labelFlag) String() string     { return strings.Join(*l, ",") }
func (l *labelFlag) Set(v string) error { *l = append(*l, v); return nil }
func (l *labelFlag) Get() any           { return []string(*l) }

// command is one call of Commands, its flags read once.
type command struct {
	name       string
	call       *cli.Call
	flagged    map[string]bool
	positional []string
	stdout     io.Writer
	stderr     io.Writer
}

func (c *command) str(name string) string { return c.call.String(name) }
func (c *command) set(name string) bool   { return c.flagged[name] }

// commandError is a usage error of a command, exit code 2, its text naming the command.
type commandError string

func (e commandError) Error() string { return string(e) }

func (c *command) fail(format string, args ...any) error {
	return commandError(fmt.Sprintf("se templates %s: ", c.name) + fmt.Sprintf(format, args...))
}

func runCommand(call *cli.Call) int {
	c := &command{name: call.Lead, call: call, flagged: map[string]bool{}, stdout: call.Stdout, stderr: call.Stderr}
	// flags may follow the template's name too, as on the Python command lines it replaces
	rest := call.Flags.Args()
	for len(rest) > 0 {
		if strings.HasPrefix(rest[0], "-") && rest[0] != "-" {
			if err := call.Flags.Parse(rest); err != nil {
				fmt.Fprintln(c.stderr, err)
				return 2
			}
			rest = call.Flags.Args()
			continue
		}
		c.positional = append(c.positional, rest[0])
		rest = rest[1:]
	}
	call.Flags.Visit(func(f *flag.Flag) { c.flagged[f.Name] = true })
	code, err := c.run()
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		return 2
	}
	return code
}

func (c *command) run() (int, error) {
	args := c.positional
	switch c.name {
	case "check-files":
		return c.checkFiles(args)
	case "gate":
		var stdin io.Reader = strings.NewReader("")
		if c.call.Stdin != nil {
			stdin = c.call.Stdin
		}
		return c.gateCommand(stdin)
	case "backstop":
		root := c.worktree()
		s.mu.Lock()
		s.root, s.repository, s.se, s.tree, s.at, s.templates = root, "", c.str("se"), false, "", ""
		s.mu.Unlock()
		return c.backstop()
	}
	if len(args) > 1 {
		return 0, c.fail("one template at most, after the flags; got %s", strings.Join(args, " "))
	}
	name := ""
	if len(args) == 1 {
		name = args[0]
	}
	switch c.name {
	case "list", "draft", "schema", "check", "fill", "renew", "stale", "documents":
	default:
		return 0, commandError(fmt.Sprintf("se templates: the command is list, draft, schema, check, fill, renew, stale or documents, not %q", c.name))
	}
	if c.name == "fill" {
		if err := c.refreshImports(); err != nil {
			return 0, err
		}
	}
	templates, err := c.catalog()
	if err != nil {
		return 0, err
	}
	switch c.name {
	case "list":
		return c.list(templates)
	case "draft", "schema":
		return c.draft(templates, name)
	case "renew":
		return c.renew(templates, name)
	case "stale":
		return c.stale(templates)
	case "documents":
		return c.documents(templates)
	case "fill":
		return c.fill(templates, name)
	}
	return c.check(templates, name)
}

// project is the checkout whose catalog resolves a name: --root, else the root of --path, else
// SE's own checkout where --se names it, else the checkout holding the working directory.
func (c *command) project() string {
	if c.set("root") || c.set("path") {
		return rootOf(c.str("path"), c.str("root"))
	}
	if se := c.str("se"); se != "" {
		return se
	}
	return rootOf(".", "")
}

// rootOf is the project root path's globs are relative to: root, else the git checkout holding
// path, else the working directory.
func rootOf(path, root string) string {
	if root != "" {
		absolute, _ := filepath.Abs(root)
		return absolute
	}
	absolute, _ := filepath.Abs(path)
	for folder := absolute; ; folder = filepath.Dir(folder) {
		if _, err := os.Stat(filepath.Join(folder, ".git")); err == nil {
			return folder
		}
		if filepath.Dir(folder) == folder {
			break
		}
	}
	wd, _ := os.Getwd()
	return wd
}

// catalog is the catalog a name resolves in: the folder --templates names, else the project's
// (CatalogAt) beside SE's folder, --se or SEFor the project; the instance serves both as it reads
// them, so the template component's verbs a fill asks read the same.
func (c *command) catalog() (Catalog, error) {
	project := c.project()
	se := c.str("se")
	if se == "" {
		se = SEFor(project)
	}
	repository := servedRepository(project, se)
	folder := c.str("templates")
	s.mu.Lock()
	s.root, s.repository, s.se, s.tree, s.at, s.templates = project, repository, se, c.call.Bool("tree"), "", folder
	s.mu.Unlock()
	if folder != "" {
		if info, err := os.Stat(folder); err != nil || !info.IsDir() {
			return nil, commandError(fmt.Sprintf("templates: --templates %s is no folder; name the folder that holds the templates", folder))
		}
		return LoadFolder(folder, ProjectRepository)
	}
	return CatalogAt(project, repository, se)
}

func (c *command) template(templates Catalog, name string) (*Template, error) {
	t, ok := templates[name]
	if !ok {
		return nil, commandError(fmt.Sprintf("se templates: no template %s; the templates are %s. A name resolves from the project's %s/, then each repository se.toml [templates] repositories lists, then SE's: add %s/%s.md to one of them, or name one of these",
			repr(name), strings.Join(sortedKeys(templates), ", "), TemplatesFolder, TemplatesFolder, name))
	}
	return t, nil
}

// listed is the catalog in its list order: by order, then name.
func listed(templates Catalog) []*Template {
	all := make([]*Template, 0, len(templates))
	for _, t := range templates {
		all = append(all, t)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Order != all[j].Order {
			return all[i].Order < all[j].Order
		}
		return all[i].Name < all[j].Name
	})
	return all
}

func (c *command) list(templates Catalog) (int, error) {
	var lines []string
	if c.call.Bool("owned") {
		for _, t := range templates {
			if t.IsFile() {
				for _, glob := range t.Paths {
					lines = append(lines, glob+": "+t.Name)
				}
			}
		}
		sort.Strings(lines)
	} else {
		for _, t := range listed(templates) {
			lines = append(lines, ListLine(t))
		}
	}
	fmt.Fprintln(c.stdout, strings.Join(lines, "\n"))
	return 0, nil
}

// claimed is the file --path names, relative to its root, and the template that claims it: the
// file's own text selects where it exists, else body.
func (c *command) claimed(templates Catalog, body string) (string, Selection, error) {
	path := c.str("path")
	relative, ok := relativeTo(path, rootOf(path, c.str("root")))
	if !ok {
		return "", Selection{}, c.fail("--path %s is not under the project root %s; give --root, the folder the templates' paths are relative to", path, rootOf(path, c.str("root")))
	}
	text := body
	if data, err := os.ReadFile(path); err == nil && len(data) > 0 {
		text = normalizeNewlines(string(data))
	}
	var title *string
	if c.set("title") {
		value := c.str("title")
		title = &value
	}
	chosen, err := Select(templates, FileAction, text, title, Where{Path: &relative})
	return relative, chosen, err
}

func (c *command) draft(templates Catalog, name string) (int, error) {
	if (name == "") == (c.str("path") == "") {
		return 0, c.fail("name a template, or give --path to take the template that claims the file, not both")
	}
	if c.set("root") && !c.set("path") {
		return 0, c.fail("--root is the root of --path; give --path")
	}
	var t *Template
	if c.str("path") != "" {
		relative, chosen, err := c.claimed(templates, "")
		if err != nil {
			return 0, err
		}
		if chosen.Template == nil {
			if len(chosen.Findings) > 0 {
				fmt.Fprintln(c.stdout, strings.Join(capped(chosen.Findings), "\n"))
				return 1, nil
			}
			fmt.Fprintln(c.stdout, "free: no template claims "+relative)
			return 0, nil
		}
		t = chosen.Template
	} else {
		var err error
		if t, err = c.template(templates, name); err != nil {
			return 0, err
		}
	}
	if c.name == "draft" && c.call.Bool("guidance") {
		text := pyDumps(DraftFields(t), 2) + "\n"
		if c.call.Bool("markdown") {
			text = Draft(t)
		}
		guided, err := c.guided(t, text, "")
		if err != nil {
			return 0, err
		}
		fmt.Fprint(c.stdout, guided)
		return 0, nil
	}
	switch {
	case c.name == "schema":
		fmt.Fprintln(c.stdout, pyDumps(Schema(t), 2))
	case c.call.Bool("json"):
		fmt.Fprintln(c.stdout, pyDumps(DraftFields(t), 2))
	default:
		fmt.Fprint(c.stdout, Draft(t))
	}
	return 0, nil
}

// capped is a list of findings as lines, at most ten, the rest counted.
func capped(found []Finding) []string {
	lines := make([]string, 0, len(found))
	for _, f := range found {
		lines = append(lines, f.String())
	}
	if len(lines) > 10 {
		lines = append(lines[:9], fmt.Sprintf("... and %d more findings", len(lines)-9))
	}
	return lines
}

// given is the body or the field values a check was given: --body, --body-file, --fields-json or
// --fields, in that order, else the text of --path.
func (c *command) given() (*string, Object, error) {
	switch {
	case c.set("body"):
		body := c.str("body")
		return &body, nil, nil
	case c.set("body-file"):
		data, err := os.ReadFile(c.str("body-file"))
		if err != nil {
			return nil, nil, c.fail("cannot read --body-file %s (%v)", c.str("body-file"), err)
		}
		body := normalizeNewlines(string(data))
		return &body, nil, nil
	case c.set("fields-json"):
		values, err := c.fieldValues(c.str("fields-json"), "--fields-json")
		return nil, values, err
	case c.set("fields"):
		data, err := os.ReadFile(c.str("fields"))
		if err != nil {
			return nil, nil, c.fail("--fields %s is no JSON file (%v)", c.str("fields"), err)
		}
		values, err := c.fieldValues(string(data), "--fields "+c.str("fields"))
		return nil, values, err
	case c.str("path") != "":
		data, err := os.ReadFile(c.str("path"))
		if err != nil {
			return nil, nil, c.fail("cannot read --path %s (%v)", c.str("path"), err)
		}
		body := normalizeNewlines(string(data))
		return &body, nil, nil
	}
	return nil, nil, c.fail("give the text: --body-file, --fields, --body, --fields-json or --path")
}

// fieldValues is the field values of JSON text: an object of them, or a draft's answer, whose
// fields it takes.
func (c *command) fieldValues(text, given string) (Object, error) {
	data, err := pyJSON(text)
	if err != nil {
		return nil, c.fail("%s is no JSON (%v)", given, err)
	}
	if object, ok := data.(Object); ok {
		if fields, ok := object.Value("fields").(Object); ok {
			return fields, nil
		}
		return object, nil
	}
	return nil, c.fail("%s must hold an object of field values", given)
}

func (c *command) check(templates Catalog, name string) (int, error) {
	action, path := c.str("action"), c.str("path")
	switch {
	case name == "" && action == "" && path == "":
		return 0, c.fail("name a template, or give --action to select one as a write would (--path for a file)")
	case name != "" && action != "":
		return 0, c.fail("give a template or --action, not both")
	case action == "" && (c.set("repo") || c.set("labels") || c.set("base")):
		return 0, c.fail("--repo, --labels and --base select a template; give them with --action")
	case action == FileAction && path == "":
		return 0, c.fail("%s selects by the file; give --path", FileAction)
	case path != "" && action != "" && action != FileAction:
		return 0, c.fail("--path selects a template for %s; give it without --action %s", FileAction, action)
	case c.set("root") && path == "":
		return 0, c.fail("--root is the root of --path; give --path")
	}
	body, values, err := c.given()
	if err != nil {
		return 0, err
	}
	text := ""
	if body != nil {
		text = *body
	}
	var title *string
	if c.set("title") {
		value := c.str("title")
		title = &value
	}
	var t *Template
	var met []Finding
	switch {
	case name != "":
		if t, err = c.template(templates, name); err != nil {
			return 0, err
		}
	case path != "":
		_, chosen, err := c.claimed(templates, text)
		if err != nil {
			return 0, err
		}
		t, met = chosen.Template, chosen.Findings
	default:
		where := Where{Integration: integrationBranch(seCheckout())}
		for _, label := range strings.Split(c.str("labels"), ",") {
			if label = strip(label); label != "" {
				where.Labels = append(where.Labels, label)
			}
		}
		if c.set("base") {
			base := c.str("base")
			where.Base = &base
		}
		if c.set("repo") {
			repo := c.str("repo")
			where.Repo, where.Home = &repo, homeRepositories(seCheckout())
		}
		chosen, err := Select(templates, action, text, title, where)
		if err != nil {
			return 0, err
		}
		t, met = chosen.Template, chosen.Findings
	}
	if c.call.Bool("filing") {
		return c.filingCheck(t, met, body, values)
	}
	rendered := text
	found := append([]Finding{}, met...)
	if t != nil {
		var doc *Document
		if values == nil {
			doc = Parse(t, text, title)
			if doc.err != nil {
				return 0, doc.err
			}
			if rendered, err = Render(t, doc); err != nil {
				return 0, err
			}
		} else {
			values = Answer(t, values)
			var named *string
			for _, item := range t.Fields {
				if item.Source == "title" {
					if title != nil {
						values.Set(item.Name, *title)
					}
					if value, ok := values.Value(item.Name).(string); ok {
						named = &value
					}
					break
				}
			}
			if rendered, err = RenderFields(t, values); err != nil {
				return 0, err
			}
			doc = Parse(t, rendered, named)
		}
		checked, err := CheckText(t, doc, nil)
		if err != nil {
			return 0, err
		}
		found = append(found, checked...)
	}
	lines := capped(found)
	if t == nil && len(found) == 0 {
		free := fmt.Sprintf("free: no template applies (%s)", action)
		if path != "" && name == "" {
			relative, _ := relativeTo(path, rootOf(path, c.str("root")))
			free = "free: no template claims " + relative
		}
		if c.call.Bool("render") {
			fmt.Fprintln(c.stderr, free)
			fmt.Fprint(c.stdout, rendered)
		} else {
			fmt.Fprintln(c.stdout, free)
		}
		return 0, nil
	}
	if c.call.Bool("render") && !Refused(found) {
		if len(lines) > 0 {
			fmt.Fprintln(c.stderr, strings.Join(lines, "\n"))
		}
		fmt.Fprint(c.stdout, rendered)
		return 0, nil
	}
	if len(lines) == 0 {
		lines = []string{t.Name + ": no findings"}
	}
	fmt.Fprintln(c.stdout, strings.Join(lines, "\n"))
	if Refused(found) {
		return 1, nil
	}
	return 0, nil
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

var (
	remoteURL = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*://(?:[^@/]*@)?([^/:@]+)(?::\d+)?/([^:]+?)(?:\.git)?/?$`)
	scpRemote = regexp.MustCompile(`^(?:[^@/]+@)?([^/:@]{2,}):([^\\]+?)(?:\.git)?/?$`)
)

// urlRepository is `<host>/<owner>/<repo>` a remote URL names, without credentials; "" for another
// form (work_tickets.py `url_repo`).
func urlRepository(url string) string {
	m := remoteURL.FindStringSubmatch(url)
	if m == nil {
		m = scpRemote.FindStringSubmatch(url)
	}
	if m == nil {
		return ""
	}
	parts := strings.Split(strings.Trim(m[2], "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return m[1] + "/" + parts[0] + "/" + parts[1]
}

// homeRepositories are the repositories SE writes templates for: origin's of the checkout root,
// and each one its se.toml `[outside]` lists.
func homeRepositories(root string) []string {
	var found []string
	if url, err := git.Run(context.Background(), "", "-C", root, "remote", "get-url", "origin"); err == nil {
		if repo := urlRepository(strip(url)); repo != "" {
			found = append(found, repo)
		}
	}
	if data, err := readTOML(filepath.Join(root, "se.toml")); err == nil {
		if outside, ok := data["outside"].(map[string]any); ok {
			found = append(found, sortedKeys(outside)...)
		}
	}
	return found
}

// guidanceNotes are the guidance notes SE's guidance resolves for template t in root's trees,
// general before specific, each its name, path and text; none where its trees do not load. Go has
// no guidance reader yet, so it asks SE's (scripts/se_guidance.py collect).
var guidanceNotes = func(se, root string, t *Template) []any {
	out, err := runPython(se, root, filepath.Join(se, "scripts", "se_guidance.py"), "collect", "--template", t.Name, "--json", "--root", root)
	if err != nil {
		return []any{}
	}
	notes, err := pyJSON(out)
	list, ok := notes.([]any)
	if err != nil || !ok {
		return []any{}
	}
	kept := []any{}
	for _, note := range list {
		if object, ok := note.(Object); ok {
			kept = append(kept, Object{{"name", object.Value("name")}, {"path", object.Value("path")}, {"text", object.Value("text")}})
		}
	}
	return kept
}

// Program runs one program the engine starts, name with args in dir: its stdout, its stderr and
// an error where it fails to start or exits other than 0. It is the engine's one door to other
// programs (SE's Python scripts through uv, gh); SE's test host (cmd/engine-host) hands each one to
// its caller, as it does git. A script it starts runs its command directly (SE_KERN=off): the
// engine is the call already, often inside kern's core, and routing it back through kern adds a
// round trip, or kern's ten-second wait for a component instance that never attached.
var Program = func(dir, name string, args ...string) (string, string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "SE_KERN=off")
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// runPython runs one of SE's Python scripts in dir, as SE's hooks do through uv, with the
// interpreter `uv run --no-project python` would start (`python`) where it is known, so a call
// pays uv's resolution once a day rather than each time; its stdout, or an error with its stderr.
var runPython = func(se, dir, script string, args ...string) (string, error) {
	name, lead := python(dir)
	stdout, stderr, err := Program(dir, name, append(append(lead, script), args...)...)
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) && name != "uv" { // the interpreter kept is gone: ask uv
		os.Remove(pythonFile())
		stdout, stderr, err = Program(dir, "uv", append([]string{"run", "--no-project", "python", script}, args...)...)
	}
	if err != nil {
		return stdout, fmt.Errorf("%s: %v: %s", filepath.Base(script), err, strip(stderr))
	}
	return stdout, nil
}

// pythonAge is how long the interpreter uv found is kept before uv is asked again.
const pythonAge = 24 * time.Hour

// pythonFile is where the interpreter uv found is kept: se/python.path in the user's cache.
func pythonFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "se", "python.path")
}

// python is the program and its leading arguments that run a script as `uv run --no-project
// python` does: the interpreter kept in pythonFile where it is younger than pythonAge and still
// there, else the one `uv python find` names in dir, kept for the next call; uv itself where
// neither answers.
func python(dir string) (string, []string) {
	file := pythonFile()
	if info, err := os.Stat(file); err == nil && time.Since(info.ModTime()) < pythonAge {
		if data, err := os.ReadFile(file); err == nil {
			if found := strings.TrimSpace(string(data)); isFile(found) {
				return found, nil
			}
		}
	}
	if out, _, err := Program(dir, "uv", "python", "find"); err == nil {
		if found := strings.TrimSpace(out); isFile(found) {
			if file != "" && os.MkdirAll(filepath.Dir(file), 0o755) == nil {
				part := fmt.Sprintf("%s.%d", file, os.Getpid())
				if os.WriteFile(part, []byte(found+"\n"), 0o644) == nil && os.Rename(part, file) != nil {
					os.Remove(part)
				}
			}
			return found, nil
		}
	}
	return "uv", []string{"run", "--no-project", "python"}
}

// ImportsFile lists the templates a templates/ folder imports from their source tools.
const ImportsFile = "imports.yaml"

// refreshImports brings the imported templates up to date before a fill: those of --templates, or
// of the project's templates/ and each template repository it lists, each folder that holds
// ImportsFile; the project's own imports are then read from its working tree. Go has no importer
// yet, so it asks SE's (scripts/template_import.py refresh), whose lines go to stderr.
func (c *command) refreshImports() error {
	project, se := c.project(), c.str("se")
	if se == "" {
		se = SEFor(project)
	}
	var folders []string
	own := filepath.Join(project, TemplatesFolder)
	if folder := c.str("templates"); folder != "" {
		folders = []string{folder}
	} else {
		folders = []string{own}
		listed, err := templateRepositories(project)
		if err != nil {
			return commandError("templates: " + err.Error())
		}
		for _, r := range listed {
			folders = append(folders, r.folder)
		}
	}
	for _, folder := range folders {
		if !isFile(filepath.Join(folder, ImportsFile)) {
			continue
		}
		out, err := runPython(se, project, filepath.Join(se, "scripts", "template_import.py"), "refresh", "--templates", folder)
		if err != nil {
			return commandError(err.Error())
		}
		if text := strings.TrimRight(out, "\n"); text != "" {
			fmt.Fprintln(c.stderr, text)
		}
		if folder == own && c.str("templates") == "" {
			c.flagged["tree"] = true
			_ = c.call.Flags.Set("tree", "true")
		}
	}
	return nil
}

// Honest is what every fill tells the agent first, beside a rule per quote field.
const Honest = "Fill each field from the raw input alone. Where the raw input does not answer a field, write `" + NotInInput + "`: every field takes it, whatever its rules; never invent a value."

// Instructions is what a fill without fields answers, its instructions first: the template and the
// prompt, its says, the rules of honest fields, its guidance notes, then the empty draft as
// Markdown and as data.
func Instructions(t *Template, prompt string, notes []any) Object {
	rules := []any{Honest}
	for _, item := range t.Fields {
		if item.Quote {
			heading := item.Heading
			if heading == "" {
				heading = item.Name
			}
			rules = append(rules, heading+": quote the raw input word for word, in \"...\" or as a `>` line; a quote the raw input does not hold is refused")
		}
	}
	data := DraftFields(t)
	answer := Object{{"template", t.Name}, {"prompt", prompt}, {"says", t.Says}, {"rules", rules},
		{"guidance", notes}, {"version", t.Version}, {"draft", Draft(t)}}
	for _, key := range []string{"fields", "field_says", "field_shape", "schema"} {
		answer.Set(key, data.Value(key))
	}
	return answer
}

func (c *command) text(textFlag, fileFlag string) (string, bool, error) {
	if c.set(fileFlag) {
		data, err := os.ReadFile(c.str(fileFlag))
		if err != nil {
			return "", false, c.fail("cannot read --%s %s (%v)", fileFlag, c.str(fileFlag), err)
		}
		return normalizeNewlines(string(data)), true, nil
	}
	return c.str(textFlag), c.set(textFlag), nil
}

func (c *command) fill(templates Catalog, name string) (int, error) {
	if c.set("repo") && !c.call.Bool("filing") {
		return 0, c.fail("--repo files the document through kern's GitHub component: give it with --filing")
	}
	path := c.str("path")
	if name == "" && path == "" {
		return 0, c.fail("name a template, or give --path to take the template that claims the file")
	}
	root := rootOf(path, c.str("root"))
	if path == "" {
		if root = c.str("root"); root == "" {
			root, _ = os.Getwd()
		}
	}
	var t *Template
	relative := ""
	if path != "" {
		var chosen Selection
		var err error
		if relative, chosen, err = c.claimed(templates, ""); err != nil {
			return 0, err
		}
		switch {
		case name != "":
			if t, err = c.template(templates, name); err != nil {
				return 0, err
			}
			if !t.Claims(relative) {
				globs := joinStrings(t.Paths)
				if globs == "" {
					globs = "none"
				}
				return 0, c.fail("%s claims no path %s; give a path its paths match (%s)", t.Name, relative, globs)
			}
		case chosen.Template == nil:
			var fixes []string
			for _, f := range chosen.Findings {
				fixes = append(fixes, f.Fix)
			}
			if len(fixes) > 0 {
				return 0, c.fail("no template claims %s: %s", relative, strings.Join(fixes, "; "))
			}
			return 0, c.fail("no template claims %s", relative)
		default:
			t = chosen.Template
		}
		if c.set("out") {
			return 0, c.fail("--path is where the file goes; give it without --out")
		}
	} else {
		var err error
		if t, err = c.template(templates, name); err != nil {
			return 0, err
		}
	}
	prompt, _, err := c.text("prompt", "prompt-file")
	if err != nil {
		return 0, err
	}
	if c.call.Bool("filing") {
		return c.fillForFiling(t, prompt)
	}
	if !c.set("fields") && !c.set("fields-json") && !c.set("body-file") {
		se := seCheckout()
		fmt.Fprintln(c.stdout, pyDumps(Instructions(t, prompt, guidanceNotes(se, root, t)), 2))
		return 0, nil
	}
	var raw string
	switch {
	case c.set("input"):
		if raw, err = RawInput(c.str("input")); err != nil {
			return 0, c.fail("%v", err)
		}
	case c.set("input-text"):
		raw = c.str("input-text")
	default:
		return 0, c.fail("give the raw input the fields come from: --input FILE or --input-text TEXT")
	}
	if t.IsFile() && path == "" {
		return 0, c.fail("%s writes its file: give --path, a file its paths match (%s)", t.Name, joinStrings(t.Paths))
	}
	var title *string
	if c.set("title") {
		value := c.str("title")
		title = &value
	}
	target := path
	if target == "" {
		target = c.str("out")
	}
	var rendered string
	var found []Finding
	var corrections []Correction
	if c.set("body-file") {
		body, _, err := c.text("body-file", "body-file")
		if err != nil {
			return 0, err
		}
		rendered, found, corrections, err = FillBodyDocument(t, body, raw, title)
		if err != nil {
			return 0, err
		}
	} else {
		var values Object
		if c.set("fields") {
			data, err := os.ReadFile(c.str("fields"))
			if err != nil {
				return 0, c.fail("--fields %s is no JSON file (%v)", c.str("fields"), err)
			}
			values, err = c.fieldValues(string(data), "--fields "+c.str("fields"))
			if err != nil {
				return 0, err
			}
		} else if values, err = c.fieldValues(c.str("fields-json"), "--fields-json"); err != nil {
			return 0, err
		}
		existing := ""
		if kept := path; kept != "" || t.Manifest && c.str("out") != "" {
			if kept == "" {
				kept = c.str("out")
			}
			if data, err := os.ReadFile(kept); err == nil {
				existing = normalizeNewlines(string(data))
			}
		}
		if rendered, found, corrections, err = FillDocument(t, values, raw, title, existing); err != nil {
			return 0, err
		}
	}
	lines := capped(found)
	for _, correction := range corrections {
		lines = append(lines, correction.String())
	}
	if Refused(found) {
		fmt.Fprintln(c.stdout, strings.Join(append(lines, "se templates fill: nothing was written; fix every finding and fill again"), "\n"))
		return 1, nil
	}
	if len(lines) > 0 {
		fmt.Fprintln(c.stderr, strings.Join(lines, "\n"))
	}
	if target == "" {
		fmt.Fprint(c.stdout, rendered)
		return 0, nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return 0, c.fail("cannot write %s (%v)", target, err)
	}
	if err := os.WriteFile(target, []byte(rendered), 0o644); err != nil {
		return 0, c.fail("cannot write %s (%v)", target, err)
	}
	shown := target
	if relative != "" {
		shown = relative
	}
	fmt.Fprintf(c.stdout, "wrote %s: %s %s\n", shown, t.Name, t.Version)
	return 0, nil
}
