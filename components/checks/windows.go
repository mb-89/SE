package checks

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// The windows-parity check, `se windows-parity`: the mistakes that pass on Linux and fail on
// Windows, found before a push rather than by the Windows leg of CI after delivery (the guidance
// note test-paths-on-windows). Its rules, each named in a finding:
//
//   - line-endings: the repository's `.gitattributes` holds `* text=auto eol=lf`, then `*.cmd` and
//     `*.bat` kept CRLF (`text eol=crlf`) after it, so a Windows checkout reads the same bytes as a
//     Linux one;
//   - powershell-escape: a C-style escape (`\n`, `\t`, `\r`, `\"`) in a double-quoted PowerShell
//     string, where PowerShell writes a backtick (`n, `t, `r, `"), in a `.ps1`, `.psm1` or `.psd1`
//     file and in a workflow step PowerShell runs; a string that is a regular expression's pattern
//     (after `-match`, `-replace`, `-split` and their kin, `-Pattern`, `[regex]`) is left out, as
//     `\n` is a regex's own;
//   - powershell-dollar: a `$` in a double-quoted PowerShell string that starts no variable: `$`
//     before a digit (never set, so it is empty) or before nothing a name starts with (write `$);
//   - test-path-join: a test joins a folder (an expression named like one: tmp_path, home, root,
//     dir, folder, worktree, checkout, repo, TempDir()) to a name with "/" or "\\" instead of the
//     language's path join (filepath.Join, pathlib's /, os.path.join);
//   - test-cr-strip: a test splits on "\r\n" or strips "\r", which line-endings makes needless for
//     the files git checks out.
//
// A line the rule is wrong about carries a reasoned exception, a comment holding
// `windows-parity: <why>` on that line or the line above it, so the reason is committed beside it.
//
// The commit hook runs it on the files the commit changes (`--staged`), the push hook on those the
// pushed commits change (`--rev`, `--range`), in every repository SE's hooks serve: a finding in a
// changed file refuses until it is fixed or carries its reason; a `.gitattributes` the change leaves
// alone only warns. Each finding the hooks print is kept as the session's local note (`se note`),
// which its report carries to the retro. SE's own hygiene runs it on the whole tree (its check
// `windows-parity`).

// The rules' names.
const (
	RuleLineEndings = "line-endings"
	RulePSEscape    = "powershell-escape"
	RulePSDollar    = "powershell-dollar"
	RuleTestPath    = "test-path-join"
	RuleTestCR      = "test-cr-strip"
)

// Attributes is the file rule line-endings reads.
const Attributes = ".gitattributes"

// ExceptionMark opens a reasoned exception in a comment.
const ExceptionMark = "windows-parity:"

// Parity is one finding: the file, its line (1 for a file-wide one), its rule and what it says.
type Parity struct {
	Path string
	Line int
	Rule string
	What string
}

func (p Parity) String() string { return fmt.Sprintf("%s:%d: %s: %s", p.Path, p.Line, p.Rule, p.What) }

// ParityFile tells whether the check reads name: the attributes, PowerShell, a workflow or a test.
func ParityFile(name string) bool {
	return name == Attributes || powerShellFile(name) || workflowFile(name) || testFile(name) != ""
}

func powerShellFile(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".ps1", ".psm1", ".psd1":
		return true
	}
	return false
}

func workflowFile(name string) bool {
	ext := path.Ext(name)
	return workflows.MatchString(name) && (ext == ".yml" || ext == ".yaml")
}

// testFile is the language of a test file: "go" for `*_test.go`, "python" for a Python file in a
// `tests/` or `test/` folder or named `test_*.py` or `*_test.py`, else "".
func testFile(name string) string {
	base := path.Base(name)
	switch {
	case strings.HasSuffix(base, "_test.go"):
		return "go"
	case strings.HasSuffix(base, ".py") && (inFolder(name, "tests") || inFolder(name, "test") ||
		strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py")):
		return "python"
	}
	return ""
}

func inFolder(name, folder string) bool {
	return strings.HasPrefix(name, folder+"/") || strings.Contains(name, "/"+folder+"/")
}

// ParityFindings are the findings of one file's text; attributes is read for its own rule only.
func ParityFindings(name, text string) []Parity {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	var found []Parity
	switch {
	case name == Attributes:
		found = lineEndings(text)
	case powerShellFile(name):
		found = powerShell(name, lines, 0)
	case workflowFile(name):
		for _, block := range powerShellSteps(text) {
			found = append(found, powerShell(name, block.lines, block.first)...)
		}
	}
	if language := testFile(name); language != "" {
		found = append(found, testLines(name, language, lines)...)
	}
	var kept []Parity
	for _, p := range found {
		if !excepted(lines, p.Line) {
			kept = append(kept, p)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].Line < kept[j].Line })
	return kept
}

// MissingAttributes is the finding of a repository without a `.gitattributes`.
func MissingAttributes() []Parity {
	return []Parity{{Attributes, 1, RuleLineEndings, "missing: add `* text=auto eol=lf`, then `*.cmd text eol=crlf` and `*.bat text eol=crlf`"}}
}

// excepted tells whether line n (1-based) or the line above it carries a reasoned exception.
func excepted(lines []string, n int) bool {
	for _, i := range []int{n - 1, n - 2} {
		if i < 0 || i >= len(lines) {
			continue
		}
		if _, why, ok := strings.Cut(lines[i], ExceptionMark); ok && strings.TrimSpace(why) != "" {
			return true
		}
	}
	return false
}

// lineEndings is rule line-endings over a `.gitattributes`' text.
func lineEndings(text string) []Parity {
	all, cmd, bat := 0, 0, 0
	for i, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		has := func(attribute string) bool {
			for _, f := range fields[1:] {
				if f == attribute {
					return true
				}
			}
			return false
		}
		switch fields[0] {
		case "*":
			if has("text=auto") && has("eol=lf") {
				all = i + 1
			}
		case "*.cmd":
			if has("eol=crlf") {
				cmd = i + 1
			}
		case "*.bat":
			if has("eol=crlf") {
				bat = i + 1
			}
		}
	}
	var found []Parity
	if all == 0 {
		found = append(found, Parity{Attributes, 1, RuleLineEndings, "no `* text=auto eol=lf` line: add it, so every text file checks out with LF on Windows too"})
	}
	for _, kept := range []struct {
		pattern string
		line    int
	}{{"*.cmd", cmd}, {"*.bat", bat}} {
		if kept.line == 0 || kept.line < all {
			found = append(found, Parity{Attributes, 1, RuleLineEndings, fmt.Sprintf("no `%s text eol=crlf` line after `* text=auto eol=lf`: add it, as cmd.exe reads CRLF", kept.pattern)})
		}
	}
	return found
}

// block is a run of PowerShell inside a file, its first line's index there.
type block struct {
	first int
	lines []string
}

var expansion = regexp.MustCompile(`\$\{\{.*?\}\}`)

func isPowerShell(shell string) bool {
	shell = strings.ToLower(strings.TrimSpace(shell))
	return strings.HasPrefix(shell, "pwsh") || strings.HasPrefix(shell, "powershell")
}

// key is a mapping node's value at name, else nil.
func key(node *yaml.Node, name string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == name {
			return node.Content[i+1]
		}
	}
	return nil
}

// at is the node down a path of keys, else nil.
func at(node *yaml.Node, names ...string) *yaml.Node {
	for _, name := range names {
		node = key(node, name)
	}
	return node
}

func scalar(node *yaml.Node) string {
	if node == nil || node.Kind != yaml.ScalarNode {
		return ""
	}
	return node.Value
}

// powerShellSteps are the `run:` scripts of a workflow's steps PowerShell runs: a step's own
// `shell:`, else its job's `defaults: run: shell:`, else the workflow's, else PowerShell where the
// job's `runs-on:` names a Windows runner, GitHub's default shell there. A composite action's
// `runs: steps:` is one job. A file YAML cannot read holds none.
func powerShellSteps(text string) []block {
	var document yaml.Node
	if yaml.Unmarshal([]byte(text), &document) != nil || len(document.Content) == 0 {
		return nil
	}
	root := document.Content[0]
	type job struct {
		shell string
		steps *yaml.Node
	}
	var jobs []job
	if steps := at(root, "runs", "steps"); steps != nil {
		jobs = append(jobs, job{"", steps})
	}
	workflowShell := scalar(at(root, "defaults", "run", "shell"))
	if all := key(root, "jobs"); all != nil && all.Kind == yaml.MappingNode {
		for i := 1; i < len(all.Content); i += 2 {
			j := all.Content[i]
			shell := scalar(at(j, "defaults", "run", "shell"))
			if shell == "" {
				shell = workflowShell
			}
			if shell == "" && strings.Contains(strings.ToLower(scalar(key(j, "runs-on"))), "windows") {
				shell = "pwsh"
			}
			jobs = append(jobs, job{shell, key(j, "steps")})
		}
	}
	var blocks []block
	for _, j := range jobs {
		if j.steps == nil || j.steps.Kind != yaml.SequenceNode {
			continue
		}
		for _, step := range j.steps.Content {
			run := key(step, "run")
			shell := scalar(key(step, "shell"))
			if shell == "" {
				shell = j.shell
			}
			if run == nil || run.Kind != yaml.ScalarNode || !isPowerShell(shell) {
				continue
			}
			first := run.Line - 1
			if run.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
				first = run.Line
			}
			blocks = append(blocks, block{first, strings.Split(run.Value, "\n")})
		}
	}
	return blocks
}

// regexOperand is the end of the text before a string that makes it a regular expression's pattern.
var regexOperand = regexp.MustCompile(`(?i)(?:-[ci]?(?:not)?match|-[ci]?replace|-[ci]?split|-pattern|\[regex\]|\[regex\]::\w+\([^,]*,)\s*$`)

// powerShell is the rules powershell-escape and powershell-dollar over PowerShell's lines, the
// first of them line first of the file (0-based).
func powerShell(name string, lines []string, first int) []Parity {
	text := strings.Join(lines, "\n")
	text = expansion.ReplaceAllStringFunc(text, func(s string) string { return strings.Repeat(" ", len(s)) })
	var found []Parity
	line := func(at int) int { return first + strings.Count(text[:at], "\n") + 1 }
	add := func(at int, rule, what string) { found = append(found, Parity{name, line(at), rule, what}) }
	hereEnd := func(from int, quote byte) int {
		for i := from; i < len(text); i++ {
			if text[i] == '\n' && i+2 < len(text) {
				rest := strings.TrimLeft(text[i+1:], " \t")
				if len(rest) >= 2 && rest[0] == quote && rest[1] == '@' {
					return i + 1 + (len(text[i+1:]) - len(rest)) + 2
				}
			}
		}
		return len(text)
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '`':
			i++
		case c == '#':
			for i < len(text) && text[i] != '\n' {
				i++
			}
		case c == '<' && i+1 < len(text) && text[i+1] == '#':
			end := strings.Index(text[i+2:], "#>")
			if end < 0 {
				i = len(text)
			} else {
				i += end + 3
			}
		case c == '@' && i+1 < len(text) && (text[i+1] == '"' || text[i+1] == '\''):
			end := hereEnd(i+2, text[i+1])
			if text[i+1] == '"' {
				doubleQuoted(text[i+2:end-2], i+2, false, add)
			}
			i = end - 1
		case c == '\'':
			for i++; i < len(text); i++ {
				if text[i] == '\'' {
					if i+1 < len(text) && text[i+1] == '\'' {
						i++
						continue
					}
					break
				}
			}
		case c == '"':
			start := i + 1
			for i++; i < len(text); i++ {
				if text[i] == '`' {
					i++
					continue
				}
				if text[i] == '"' {
					if i+1 < len(text) && text[i+1] == '"' {
						i++
						continue
					}
					break
				}
			}
			before := text[:start-1]
			if nl := strings.LastIndexByte(before, '\n'); nl >= 0 {
				before = before[nl+1:]
			}
			if !regexOperand.MatchString(before) {
				doubleQuoted(text[start:min(i, len(text))], start, true, add)
			}
		}
	}
	return found
}

// doubleQuoted is the two string rules over a double-quoted string's body, at offset at; closed
// tells whether a `"` ends it (not a here-string's).
func doubleQuoted(body string, at int, closed bool, add func(int, string, string)) {
	for j := 0; j < len(body); j++ {
		switch body[j] {
		case '`':
			j++
		case '\\':
			if j+1 < len(body) && strings.IndexByte("ntr", body[j+1]) >= 0 {
				add(at+j, RulePSEscape, fmt.Sprintf("`\\%c` in a double-quoted string is two characters: write `%c", body[j+1], body[j+1]))
				j++
			} else if j+1 == len(body) && closed {
				add(at+j, RulePSEscape, "`\\\"` ends the string at the quote: write `\" (or \"\" ) for a quote inside it")
			}
		case '$':
			if j+1 < len(body) && body[j+1] == '(' {
				depth := 0
				for ; j < len(body); j++ {
					if body[j] == '(' {
						depth++
					} else if body[j] == ')' {
						if depth--; depth == 0 {
							break
						}
					}
				}
				continue
			}
			next := byte(0)
			if j+1 < len(body) {
				next = body[j+1]
			}
			switch {
			case next == '$' || next == '?' || next == '^':
				j++ // an automatic variable of one sign: $$, $?, $^
			case next >= '0' && next <= '9':
				add(at+j, RulePSDollar, fmt.Sprintf("`$%c` names no variable PowerShell sets, so it is empty: write `$ for a dollar sign, or $Matches[%c]", next, next))
			case !(next == '_' || next == '{' || next == ':' ||
				next >= 'a' && next <= 'z' || next >= 'A' && next <= 'Z'):
				add(at+j, RulePSDollar, "a `$` that starts no variable: write `$ for a dollar sign")
			}
		}
	}
}

// location is an expression named like a folder: the last name in it, its calls and brackets left
// out, is one of folderNames.
var (
	folderNames = `(?:tmp_?path|tmp|temp|tempdir|home|root|dir|folder|directory|worktree|checkout|repo|clone)`
	expression  = `[A-Za-z_][\w.]*(?:\(\))?(?:\.[A-Za-z_]\w*(?:\(\))?)*`
	pyJoins     = []*regexp.Regexp{
		regexp.MustCompile(`\{\s*(` + expression + `)\s*\}(/|\\\\)`),
		regexp.MustCompile(`(?:str\()?(` + expression + `)\)?\s*\+\s*[bf]?["'](/|\\\\)`),
	}
	goJoins = []*regexp.Regexp{
		regexp.MustCompile(`(` + expression + `)\s*\+\s*"(/|\\\\)`),
		regexp.MustCompile(`Sprintf\("%s(/|\\\\)[^"]*",\s*(` + expression + `)`),
	}
	folderName = regexp.MustCompile(`(?i)` + folderNames + `$`)
	notAFolder = regexp.MustCompile(`(?i)posix|url|slash`)
	pyStrip    = regexp.MustCompile(`\.(?:r?split|replace|[lr]?strip|removesuffix)\(\s*b?["'](?:\\r\\n|\\r)["']`)
	goStrip    = regexp.MustCompile(`(?:strings|bytes)\.(?:Split|SplitN|SplitAfter|Replace|ReplaceAll|Trim|TrimRight|TrimLeft|TrimSuffix)\((?:[^,()"]|\([^()]*\))*,\s*"(?:\\r\\n|\\r)"|NewReplacer\(\s*"(?:\\r\\n|\\r)"`)
)

// folder tells whether an expression names a folder.
func folder(expr string) bool {
	if notAFolder.MatchString(expr) {
		return false
	}
	expr = strings.TrimSuffix(expr, "()")
	if i := strings.LastIndexByte(expr, '.'); i >= 0 {
		last := strings.TrimSuffix(expr[i+1:], "()")
		if last == "resolve" || last == "absolute" || last == "parent" {
			expr = strings.TrimSuffix(expr[:i], "()")
		} else {
			expr = last
		}
	}
	if i := strings.LastIndexByte(expr, '.'); i >= 0 {
		expr = expr[i+1:]
	}
	return folderName.MatchString(expr)
}

// testLines is the rules test-path-join and test-cr-strip over a test file's lines.
func testLines(name, language string, lines []string) []Parity {
	joins, strip, comment := pyJoins, pyStrip, "#"
	if language == "go" {
		joins, strip, comment = goJoins, goStrip, "//"
	}
	var found []Parity
	for i, line := range lines {
		code := line
		if trimmed := strings.TrimSpace(code); strings.HasPrefix(trimmed, comment) {
			continue
		}
		if strings.Contains(code, "://") {
			code = ""
		}
		for k, join := range joins {
			for _, m := range join.FindAllStringSubmatchIndex(code, -1) {
				expr, sep := code[m[2]:m[3]], code[m[4]:m[5]]
				if language == "go" && k == 1 {
					expr, sep = sep, expr
				}
				if language == "python" && k == 0 && m[0] > 0 && inPath(code[m[0]-1]) {
					continue // ${NAME} is a shell's, and a name after "/" or a word is inside a URL
				}
				if folder(expr) {
					found = append(found, Parity{name, i + 1, RuleTestPath, fmt.Sprintf("%s joined with %q: use %s", expr, unescape(sep), pathJoin(language))})
					break
				}
			}
		}
		if strip.MatchString(line) {
			found = append(found, Parity{name, i + 1, RuleTestCR, "a split on \\r\\n or strip of \\r: `* text=auto eol=lf` checks the files out with LF, so read them as they are"})
		}
	}
	return found
}

// inPath tells whether the character before an interpolation puts it inside a larger name.
func inPath(c byte) bool {
	return c == '$' || c == '/' || c == '\\' || c == '_' || c == '-' || c == '.' ||
		c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func unescape(sep string) string {
	if sep == `\\` {
		return `\`
	}
	return sep
}

func pathJoin(language string) string {
	if language == "go" {
		return "filepath.Join (path.Join for a slash path, such as an fs.FS name)"
	}
	return "pathlib's / (or os.path.join)"
}
