// nolinks.go is the rule test.link (CK3.6): no test makes a link. Windows gives a normal user no right to make a symbolic link,
// so a test that makes one fails there or skips. Go is parsed; the other languages are read line by line, without
// their comments. A link that another program makes for a Go or Python test is not seen: such text stands in many
// tests that make no link.

package checks

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
)

// noLinkRule is the rule that no test makes a link.
const noLinkRule = string(errid.TestLink)

const noLinkRemedy = "copy the file, or use a stand-in: a normal user on Windows cannot make a link"

// language is how test.link reads the file p, by its ending; "" for a language it does not read.
func language(p string) string {
	switch path.Ext(p) {
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs":
		return "javascript"
	case ".sh", ".bash":
		return "shell"
	case ".cmd", ".bat":
		return "cmd"
	case ".ps1", ".psm1":
		return "powershell"
	}
	return ""
}

// testsLink says whether test.link reads p: a test file, a file that helps tests (conftest.py, a folder testkit), or a
// script with the path of a test.
func testsLink(p string) bool {
	if language(p) == "" {
		return false
	}
	if isCode(p) {
		return IsTest(p) || path.Base(p) == "conftest.py" || slices.Contains(strings.Split(path.Dir(p), "/"), "testkit")
	}
	return testPath.MatchString(p)
}

// testLinks is test.link: a finding for each call of the file p that makes a link.
func testLinks(_ sio.IO, _ *checkRun, p string, b []byte) []Finding {
	var out []Finding
	found := func(line int, call string) {
		out = append(out, Finding{Line: line, Cause: call + " makes a link", Remedy: noLinkRemedy})
	}
	switch lang := language(p); lang {
	case "go":
		goLinks(p, b, found)
	case "javascript":
		jsLinks(string(b), found)
	default:
		kept, code := mask(string(b), lang)
		for i, line := range strings.Split(kept, "\n") {
			lineLinks(lang, line, strings.Split(code, "\n")[i], func(call string) { found(i+1, call) })
		}
	}
	return out
}

// goLinks reports each call of a link function of os or syscall, under whatever name the file imports them. A file
// that does not parse gives none: the compiler reports it.
func goLinks(p string, b []byte, found func(int, string)) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, p, b, parser.SkipObjectResolution)
	if err != nil {
		return
	}
	names, dots := map[string]string{}, []string{}
	for _, im := range f.Imports {
		pkg, err := strconv.Unquote(im.Path.Value)
		if err != nil || pkg != "os" && pkg != "syscall" {
			continue
		}
		switch {
		case im.Name == nil:
			names[pkg] = pkg
		case im.Name.Name == ".":
			dots = append(dots, pkg)
		default:
			names[im.Name.Name] = pkg
		}
	}
	links := func(name string) bool { return name == "Symlink" || name == "Link" }
	ast.Inspect(f, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		line := fset.Position(c.Pos()).Line
		switch fun := c.Fun.(type) {
		case *ast.SelectorExpr:
			if x, ok := fun.X.(*ast.Ident); ok && names[x.Name] != "" && links(fun.Sel.Name) {
				found(line, names[x.Name]+"."+fun.Sel.Name)
			}
		case *ast.Ident:
			if len(dots) > 0 && links(fun.Name) {
				found(line, dots[0]+"."+fun.Name)
			}
		}
		return true
	})
}

// mask gives the text twice, each with the same length and lines: kept has its comments blanked, code its strings
// too, but for the Windows scripts, whose calls name their kind of link in one. A quote ends with its line at the
// latest; a block comment and a triple or back quote go on.
func mask(text, lang string) (kept, code string) {
	k, c := []byte(text), []byte(text)
	blank := func(b []byte, from, to int) {
		for i := from; i < to && i < len(b); i++ {
			if b[i] != '\n' {
				b[i] = ' '
			}
		}
	}
	until := func(from int, end string) int { // the index after the next end, else the end of the text
		if i := strings.Index(text[from:], end); i >= 0 {
			return from + i + len(end)
		}
		return len(text)
	}
	lineEnd := func(from int) int {
		if i := strings.IndexByte(text[from:], '\n'); i >= 0 {
			return from + i
		}
		return len(text)
	}
	comment := func(from, to int) int {
		blank(k, from, to)
		blank(c, from, to)
		return to
	}
	quotes := map[string]string{"python": `"'`, "javascript": "\"'`", "shell": `"'`}[lang]
	for i := 0; i < len(text); {
		rest, start := text[i:], strings.TrimSpace(text[strings.LastIndexByte(text[:i], '\n')+1:i]) == ""
		switch {
		case lang == "javascript" && strings.HasPrefix(rest, "//"),
			(lang == "python" || lang == "powershell") && rest[0] == '#',
			lang == "shell" && rest[0] == '#' && (i == 0 || strings.IndexByte(" \t\n;&|(", text[i-1]) >= 0),
			lang == "cmd" && start && isRem(rest):
			i = comment(i, lineEnd(i))
		case lang == "javascript" && strings.HasPrefix(rest, "/*"):
			i = comment(i, until(i+2, "*/"))
		case lang == "powershell" && strings.HasPrefix(rest, "<#"):
			i = comment(i, until(i+2, "#>"))
		case lang == "python" && (strings.HasPrefix(rest, `"""`) || strings.HasPrefix(rest, "'''")):
			to := until(i+3, rest[:3])
			blank(c, i+1, to)
			i = to
		case strings.IndexByte(quotes, rest[0]) >= 0:
			q, j := rest[0], i+1
			for j < len(text) && text[j] != q && (text[j] != '\n' || q == '`') {
				if text[j] == '\\' && !(lang == "shell" && q == '\'') {
					j++
				}
				j++
			}
			blank(c, i+1, j)
			i = j + 1
		case rest[0] == '\\' && lang == "shell":
			i += 2
		default:
			i++
		}
	}
	return string(k), string(c)
}

var remLine = regexp.MustCompile(`(?i)^(?:@?rem(?:\s|$)|::)`)

// isRem says whether the text starts a comment of a cmd script.
func isRem(s string) bool {
	line, _, _ := strings.Cut(s, "\n")
	return remLine.MatchString(strings.TrimRight(line, "\r"))
}

var (
	pyLink = regexp.MustCompile(`(\.(?:symlink_to|hardlink_to)|\bos\.(?:symlink|link))\s*\(`)
	// ln as a command, and its arguments
	shellLn  = regexp.MustCompile(`(?:^|[;&|(){!]|(?:^|\s)(?:then|do|else|sudo|-exec)\s)\s*ln\b([^;&|()]*)`)
	softFlag = regexp.MustCompile(`(?:^|\s)(?:-[A-Za-z]*s[A-Za-z]*|--symbolic)(?:\s|$)`)
	mklink   = regexp.MustCompile(`(?i)(?:^\s*@?|[;&|(){]\s*|\bcmd(?:\.exe)?\s+/[ck]\s+["']?)mklink\b`)
	newItem  = regexp.MustCompile(`(?i)(?:^\s*|[;&|(){=]\s*)New-Item\b[^;|&]*?-ItemType[\s:]+["']?(SymbolicLink|HardLink)\b`)
)

// lineLinks reports the links that one line of a script or a Python file makes. kept is the line without its
// comments, code the line without its strings too.
func lineLinks(lang, kept, code string, found func(string)) {
	switch lang {
	case "python":
		for _, m := range pyLink.FindAllStringSubmatchIndex(kept, -1) {
			if code[m[2]] == kept[m[2]] { // not in a string
				found(kept[m[2]:m[3]])
			}
		}
	case "shell":
		for _, m := range shellLn.FindAllStringSubmatch(code, -1) {
			if softFlag.MatchString(m[1]) {
				found("ln -s")
			}
		}
	default:
		for range mklink.FindAllString(kept, -1) {
			found("mklink")
		}
		for _, m := range newItem.FindAllStringSubmatch(kept, -1) {
			if lang == "powershell" {
				kind := "SymbolicLink" // the pattern takes two kinds only
				if strings.EqualFold(m[1], "HardLink") {
					kind = "HardLink"
				}
				found("New-Item -ItemType " + kind)
			}
		}
	}
}

const (
	fsModule  = `["'](?:node:)?fs(?:/promises)?["']`
	linkCalls = `(symlinkSync|symlink|linkSync|link)`
)

var (
	jsImport  = regexp.MustCompile(`\bimport\s+(?:type\s+)?([\w$]+)?\s*,?\s*(?:\*\s*as\s+([\w$]+))?\s*(?:\{([^}]*)\})?\s*from\s*` + fsModule)
	jsRequire = regexp.MustCompile(`\b(?:const|let|var)\s+(?:([\w$]+)|\{([^}]*)\})\s*=\s*(?:await\s+)?(?:require|import)\s*\(\s*` + fsModule + `\s*\)`)
	jsName    = regexp.MustCompile(`^\s*([\w$]+)(?:(?:\s+as\s+|\s*:\s*)([\w$]+))?\s*$`)
	jsInline  = regexp.MustCompile(`\brequire\s*\(\s*` + fsModule + `\s*\)(?:\.promises)?\.` + linkCalls + `\s*\(`)
)

// jsLinks reports each call of symlink, symlinkSync, link and linkSync of fs: through a name of the module (fs, or
// what the file binds to it), through require, or by the names that the file imports from it.
func jsLinks(text string, found func(int, string)) {
	kept, code := mask(text, "javascript")
	modules, imported := []string{"fs"}, map[string]string{} // imported: the local name of each link function
	bind := func(module, names string) {
		if module != "" {
			modules = append(modules, module)
		}
		for _, n := range strings.Split(names, ",") {
			m := jsName.FindStringSubmatch(n)
			if m == nil {
				continue
			}
			local := m[1]
			if m[2] != "" {
				local = m[2]
			}
			switch m[1] {
			case "promises":
				modules = append(modules, local)
			case "symlink", "symlinkSync", "link", "linkSync":
				imported[local] = m[1]
			}
		}
	}
	for _, m := range jsImport.FindAllStringSubmatch(kept, -1) {
		bind(m[1], "")
		bind(m[2], m[3])
	}
	for _, m := range jsRequire.FindAllStringSubmatch(kept, -1) {
		bind(m[1], m[2])
	}
	type call struct {
		at   int
		name string
	}
	var calls []call
	// find takes the matches of re whose group names a call that no string holds.
	find := func(re *regexp.Regexp, name func(string) string) {
		for _, m := range re.FindAllStringSubmatchIndex(kept, -1) {
			if code[m[2]] == kept[m[2]] {
				calls = append(calls, call{m[2], "fs." + name(kept[m[2]:m[3]])})
			}
		}
	}
	same := func(s string) string { return s }
	quoted := func(names []string) string {
		for i, n := range names {
			names[i] = regexp.QuoteMeta(n)
		}
		slices.Sort(names)
		return strings.Join(slices.Compact(names), "|")
	}
	find(regexp.MustCompile(`(?:^|[^.\w$])(?:`+quoted(modules)+`)(?:\.promises)?\.`+linkCalls+`\s*\(`), same)
	find(jsInline, same)
	if len(imported) > 0 {
		var names []string
		for n := range imported {
			names = append(names, n)
		}
		find(regexp.MustCompile(`(?m)(?:^|[^.\w$])(`+quoted(names)+`)\s*\(`), func(s string) string { return imported[s] })
	}
	slices.SortFunc(calls, func(a, b call) int { return a.at - b.at })
	for _, c := range calls {
		found(strings.Count(kept[:c.at], "\n")+1, c.name)
	}
}
