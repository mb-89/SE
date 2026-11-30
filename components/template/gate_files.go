package template

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The gate's file tools and its runner (gate.go): a Write, Edit or MultiEdit of a path a
// `file.write` template claims, or a GitHub tool's write of such files, passes where each file it
// leaves behind parses as its template, as check-files checks it; else it is refused, naming each
// finding and the file's fill, or a code template's scaffold. Gate runs one judgement in at most
// GateSeconds; Runtime writes the file SE's start leaves for the session hook.

// githubFiles are the path, content pairs a GitHub file tool's call writes, each path relative to
// the target repository's root; those without a string path and content are left out.
func githubFiles(c ToolCall) ([]string, map[string]*string) {
	var listed []any
	if c.Tool == "push_files" {
		listed, _ = c.Input["files"].([]any)
	} else {
		listed = []any{c.Input}
	}
	var paths []string
	results := map[string]*string{}
	for _, item := range listed {
		object, ok := item.(map[string]any)
		if !ok {
			continue
		}
		path, isPath := object["path"].(string)
		content, isContent := object["content"].(string)
		if isPath && isContent {
			path = strings.Trim(path, "/")
			if _, seen := results[path]; !seen {
				paths = append(paths, path)
			}
			results[path] = &content
		}
	}
	return paths, results
}

// leftBehind is the file a Write, Edit or MultiEdit of path leaves behind: Write's content; the file
// with each edit applied in turn; nil where the tool itself fails, so nothing is written.
func leftBehind(c ToolCall, path string) *string {
	if c.Name == "Write" {
		if content, ok := c.Input["content"].(string); ok {
			return &content
		}
		return nil
	}
	var text *string
	if data, err := os.ReadFile(path); err == nil {
		read := normalizeNewlines(string(data))
		text = &read
	}
	var edits []any
	if c.Name == "MultiEdit" {
		edits, _ = c.Input["edits"].([]any)
	} else {
		edits = []any{c.Input}
	}
	for _, item := range edits {
		edit, _ := item.(map[string]any)
		old, isOld := edit["old_string"].(string)
		replacement, isNew := edit["new_string"].(string)
		if !isOld || !isNew {
			return nil
		}
		switch {
		case text == nil:
			if old != "" {
				return nil
			}
			text = &replacement
		case old == "" || !strings.Contains(*text, old):
			return nil
		default:
			n := 1
			if all, _ := edit["replace_all"].(bool); all {
				n = -1
			}
			edited := strings.Replace(*text, old, replacement, n)
			text = &edited
		}
	}
	return text
}

type claim struct {
	relative string
	owners   []string
}

// judgeFiles is the answer for a file tool's call.
func (g *gate) judgeFiles(call ToolCall) (string, error) {
	if g.switchOff() {
		return "", nil
	}
	var root, what, repo string
	var paths []string
	var before Standing // a GitHub write's: unknown, so a new-files-only template claims a marked file alone
	results := map[string]*string{}
	if in(call.Name, FileTools) {
		raw, _ := call.Input["file_path"].(string)
		if raw == "" {
			return "", nil
		}
		path := raw
		if !filepath.IsAbs(path) {
			path = filepath.Join(call.Cwd, raw)
		}
		path, _ = filepath.Abs(path)
		root = g.root
		if root == "" {
			root = checkoutOf(filepath.Dir(path))
		}
		if root == "" {
			return "", nil
		}
		relative, ok := relativeTo(path, root)
		if !ok {
			return "", nil
		}
		paths = []string{relative}
		what, repo = fmt.Sprintf("%s of %s", call.Name, relative), root
		results[relative] = leftBehind(call, path)
		before = onDisk{root}
	} else {
		repo = strip(str(call.Input["owner"])) + "/" + strip(str(call.Input["repo"]))
		if strings.HasPrefix(repo, "/") || strings.HasSuffix(repo, "/") {
			return "", nil
		}
		root = g.root
		if root == "" {
			root = g.deciding(repo)
		}
		if root == "" {
			return "", nil
		}
		paths, results = githubFiles(call)
		what = fmt.Sprintf("%s in %s", call.Tool, repo)
	}
	templates, source, err := claimCatalog(root, g.folder, g.se)
	if err != nil {
		g.log(err.Error())
		return "", nil
	}
	var claims []claim
	for _, relative := range paths {
		var owners []string
		for _, name := range sortedKeys(templates) {
			if t := templates[name]; t.IsFile() && t.Claims(relative) {
				owners = append(owners, name)
			}
		}
		if len(owners) > 0 {
			claims = append(claims, claim{relative, owners})
		}
	}
	if len(claims) == 0 {
		return "", nil
	}
	answer, err := g.judgedWrite(call, what, repo, root, templates, claims, results, source, before)
	if err != nil {
		return "", errJudged{err, &write{call: call, files: true}}
	}
	return answer, nil
}

// judgedWrite is the answer for a write of the claimed paths: nothing where each file it leaves
// behind parses as its template; else a deny naming every refused finding and each file's fill, or
// a code template's scaffold, each refusal counted for the cap.
func (g *gate) judgedWrite(call ToolCall, what, repo, root string, templates Catalog, claims []claim, results map[string]*string, source string, before Standing) (string, error) {
	var lines []string
	scaffolded := false
	for _, c := range claims {
		var found []string
		if text := results[c.relative]; text != nil {
			_, refused, err := claimedRefusals(templates, c.relative, *text, before)
			if err != nil {
				return "", err
			}
			found = refused
		}
		if len(found) == 0 {
			continue
		}
		if _, err := countedRefusals(call.Session, RefusalsRequest{Template: c.owners[0], Repo: repo, Action: FileAction, Title: c.relative, Count: true}); err != nil {
			return "", err
		}
		for _, line := range found {
			lines = append(lines, "  "+line)
		}
		var code []string
		for _, name := range c.owners {
			if templates[name].Kind == codeKind {
				code = append(code, name)
			}
		}
		if len(code) > 0 {
			scaffolded = true
			for _, name := range code {
				lines = append(lines, fmt.Sprintf("  %s: its scaffold (%s): %s --root %s < {\"template\": \"%s\", \"path\": \"%s\", \"says\": \"<one line>\"}", c.relative, name, ScaffoldCall, root, name, c.relative))
			}
			continue
		}
		name := "<template>"
		if len(c.owners) == 1 {
			name = c.owners[0]
		}
		fill := fmt.Sprintf("se templates fill %s --path %s --root %s", name, filepath.Join(root, c.relative), root)
		if source != "" {
			fill += " --templates " + source
		}
		lines = append(lines, fmt.Sprintf("  %s: its fill: %s", c.relative, fill))
	}
	if len(lines) == 0 {
		return "", nil
	}
	advice := "Fix the write so the file parses, or fill it: without --fields the fill answers the template's instructions; with --fields and --input it writes the file"
	if scaffolded {
		advice = "Fix the write so the file keeps its template's shape, or scaffold a new file: the scaffold writes it with its marker and shape, its slots for the rest, and an edit that keeps them passes"
	}
	return deny(strings.Join(append(append([]string{what + ": the file it leaves breaks the template that claims its path:"}, lines...), advice), "\n")), nil
}

// GateOptions are one run's settings: the SE checkout, the switch given (empty: se.toml's), and,
// for a test, the templates folder and the project root the file tools read.
type GateOptions struct {
	SE, Switch, Templates, Root string
	World                       GateWorld
}

// Gate is the gate's answer for a PreToolUse payload, within GateSeconds: a JSON object, or "".
// An error after a template applies denies; any other passes, logged.
func Gate(payload string, o GateOptions) string {
	world := o.World
	if world.REST == nil {
		world.REST = RESTThroughGH
	}
	g := &gate{se: o.SE, switched: o.Switch, folder: o.Templates, root: o.Root, world: world}
	done := make(chan string, 1)
	go func() {
		defer func() {
			if failed := recover(); failed != nil {
				g.log(fmt.Sprintf("panic: %v", failed))
				done <- ""
			}
		}()
		answer, err := g.Judge(payload)
		if judged, ok := err.(errJudged); ok {
			answer = deny(fmt.Sprintf(gateFailed+": %s; or set %s=off to send it ungated on this machine", "error", g.instead(judged.w), GateSwitch))
		} else if err != nil {
			g.log(err.Error())
		}
		done <- answer
	}()
	select {
	case answer := <-done:
		return answer
	case <-time.After(GateSeconds):
		g.log(fmt.Sprintf("slow: no answer within %d s", int(GateSeconds/time.Second)))
		return ""
	}
}

// Runtime writes FilesRuntime under root where a template the gate reads for it claims a path,
// FilesClaimed and then each owned glob, and removes it otherwise.
func Runtime(root, se string) error {
	path := filepath.Join(root, FilesRuntime)
	var globs []string
	if templates, _, err := claimCatalog(root, "", se); err == nil {
		seen := map[string]bool{}
		for _, t := range templates {
			if !t.IsFile() {
				continue
			}
			for _, glob := range t.Paths {
				if !seen[glob] {
					seen[glob] = true
					globs = append(globs, glob)
				}
			}
		}
	}
	sort.Strings(globs)
	if len(globs) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(append([]string{FilesClaimed}, globs...), "\n")+"\n"), 0o644)
}

// gateCommand is `se templates gate`: the answer for the payload on stdin, or with --runtime
// ROOT the runtime file.
func (c *command) gateCommand(stdin io.Reader) (int, error) {
	se := c.str("se")
	if se == "" {
		se = seCheckout()
	}
	se, _ = filepath.Abs(se)
	if c.set("runtime") {
		if err := Runtime(c.str("runtime"), se); err != nil {
			fmt.Fprintf(c.stderr, "se templates gate --runtime: %v\n", err)
			return 1, nil
		}
		return 0, nil
	}
	data, _ := io.ReadAll(stdin)
	root := ""
	if c.set("root") {
		root, _ = filepath.Abs(c.str("root"))
	}
	if answer := Gate(string(data), GateOptions{SE: se, Switch: c.str("gate"), Templates: c.str("templates"), Root: root}); answer != "" {
		fmt.Fprintln(c.stdout, answer)
	}
	return 0, nil
}
