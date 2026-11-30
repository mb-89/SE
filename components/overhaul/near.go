// se:template se/go-package 1.0.0

package overhaul

import (
	"go/scanner"
	"go/token"
	"hash/fnv"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The shapes of functions: their tokens by line, names, strings and numbers reduced to their kind,
// as Python's tokenize gives them (3.12 and later: an f-string's literal parts are no token, its
// expressions' are) and as go/scanner gives Go's; then the near-duplicate pairs among them.

// shaped is one token of a shape: its line and its text.
type shaped struct {
	line int
	text string
}

// pyKeywords are Python's hard keywords (keyword.kwlist); a soft keyword is a name.
var pyKeywords = map[string]bool{}

func init() {
	for _, word := range strings.Fields("False None True and as assert async await break class continue def del " +
		"elif else except finally for from global if import in is lambda nonlocal not or pass raise return try " +
		"while with yield") {
		pyKeywords[word] = true
	}
}

// pyOperators are Python's operators, the longest first.
var pyOperators = []string{"**=", "//=", ">>=", "<<=", "...", "!=", "%=", "&=", "**", "*=", "+=", "-=", "->",
	"//", "/=", ":=", "<<", "<=", "==", ">=", ">>", "@=", "^=", "|=", "%", "&", "(", ")", "*", "+", ",", "-", ".",
	"/", ":", ";", "<", "=", ">", "@", "[", "]", "^", "{", "|", "}", "~", "!"}

// pyTokenizer reads Python source as tokenize does, for its shape.
type pyTokenizer struct {
	src    string
	pos    int
	line   int
	out    []shaped
	failed bool
}

func (t *pyTokenizer) emit(text string, line int) { t.out = append(t.out, shaped{line, text}) }

func (t *pyTokenizer) peek(offset int) byte {
	if t.pos+offset < len(t.src) {
		return t.src[t.pos+offset]
	}
	return 0
}

// advance moves past n bytes, counting the lines it crosses.
func (t *pyTokenizer) advance(n int) {
	for i := 0; i < n && t.pos < len(t.src); i++ {
		if t.src[t.pos] == '\n' {
			t.line++
		}
		t.pos++
	}
}

func isNameStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }
func isNamePart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r)
}

// pyShapes are the source's tokens by line as Python's tokenize gives them, reduced; none where
// tokenize would refuse the source.
func pyShapes(source string) []shaped {
	t := &pyTokenizer{src: strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\r", "\n"), line: 1}
	t.run()
	if t.failed {
		return nil
	}
	return t.out
}

func (t *pyTokenizer) run() {
	indents := []int{0}
	depth := 0
	atLineStart := true
	for t.pos < len(t.src) && !t.failed {
		if atLineStart && depth == 0 {
			column := 0
			for t.pos < len(t.src) && (t.src[t.pos] == ' ' || t.src[t.pos] == '\t' || t.src[t.pos] == '\f') {
				switch t.src[t.pos] {
				case ' ':
					column++
				case '\t':
					column = (column/8 + 1) * 8
				case '\f':
					column = 0
				}
				t.pos++
			}
			atLineStart = false
			if t.pos >= len(t.src) {
				break
			}
			if c := t.src[t.pos]; c == '\n' || c == '#' {
				continue // a blank line or a comment: no indentation
			}
			if column > indents[len(indents)-1] {
				indents = append(indents, column)
				t.emit("INDENT", t.line)
			}
			for column < indents[len(indents)-1] {
				indents = indents[:len(indents)-1]
				t.emit("DEDENT", t.line)
			}
			if column != indents[len(indents)-1] {
				t.failed = true
				return
			}
		}
		c := t.src[t.pos]
		switch {
		case c == '\n':
			t.advance(1)
			if depth == 0 {
				atLineStart = true
			}
		case c == ' ' || c == '\t' || c == '\f':
			t.pos++
		case c == '#':
			for t.pos < len(t.src) && t.src[t.pos] != '\n' {
				t.pos++
			}
		case c == '\\':
			if t.peek(1) != '\n' {
				t.failed = true
				return
			}
			t.advance(2)
		default:
			depth = t.token(depth)
		}
	}
	if depth > 0 {
		t.failed = true
		return
	}
	last := t.line + 1 // past the last line, where tokenize ends the file
	if strings.HasSuffix(t.src, "\n") {
		last = t.line
	}
	for range indents[1:] {
		t.emit("DEDENT", last)
	}
}

// token reads one token at the position and answers the bracket depth after it.
func (t *pyTokenizer) token(depth int) int {
	c := t.src[t.pos]
	r, _ := utf8.DecodeRuneInString(t.src[t.pos:])
	switch {
	case c >= '0' && c <= '9' || (c == '.' && t.peek(1) >= '0' && t.peek(1) <= '9'):
		t.emit("0", t.line)
		t.number()
	case isNameStart(r):
		start := t.pos
		for t.pos < len(t.src) {
			r, size := utf8.DecodeRuneInString(t.src[t.pos:])
			if !isNamePart(r) {
				break
			}
			t.pos += size
		}
		word := t.src[start:t.pos]
		if t.pos < len(t.src) && (t.src[t.pos] == '"' || t.src[t.pos] == '\'') && isStringPrefix(word) {
			t.str(strings.ToLower(word))
			return depth
		}
		if pyKeywords[word] {
			t.emit(word, t.line)
		} else {
			t.emit("N", t.line)
		}
	case c == '"' || c == '\'':
		t.str("")
	default:
		for _, operator := range pyOperators {
			if strings.HasPrefix(t.src[t.pos:], operator) {
				t.emit(operator, t.line)
				t.pos += len(operator)
				switch operator {
				case "(", "[", "{":
					depth++
				case ")", "]", "}":
					depth = max(depth-1, 0)
				}
				return depth
			}
		}
		t.failed = true
	}
	return depth
}

func isStringPrefix(word string) bool {
	switch strings.ToLower(word) {
	case "r", "u", "b", "br", "rb", "f", "fr", "rf":
		return true
	}
	return false
}

// number reads a number literal.
func (t *pyTokenizer) number() {
	digits := func(accept func(byte) bool) {
		for t.pos < len(t.src) && (accept(t.src[t.pos]) || t.src[t.pos] == '_') {
			t.pos++
		}
	}
	decimal := func(b byte) bool { return b >= '0' && b <= '9' }
	if t.src[t.pos] == '0' && strings.ContainsRune("xXoObB", rune(t.peek(1))) {
		t.pos += 2
		digits(func(b byte) bool { return decimal(b) || (b|0x20 >= 'a' && b|0x20 <= 'f') })
		return
	}
	digits(decimal)
	if t.pos < len(t.src) && t.src[t.pos] == '.' {
		t.pos++
		digits(decimal)
	}
	if t.pos < len(t.src) && (t.src[t.pos] == 'e' || t.src[t.pos] == 'E') {
		next := t.peek(1)
		if decimal(next) || ((next == '+' || next == '-') && decimal(t.peek(2))) {
			t.pos += 2
			digits(decimal)
		}
	}
	if t.pos < len(t.src) && (t.src[t.pos] == 'j' || t.src[t.pos] == 'J') {
		t.pos++
	}
}

// str reads a string literal after its prefix: one token "S", or for an f-string the tokens of its
// replacement fields.
func (t *pyTokenizer) str(prefix string) {
	line := t.line
	quote := t.src[t.pos : t.pos+1]
	if strings.HasPrefix(t.src[t.pos:], strings.Repeat(quote, 3)) {
		quote = strings.Repeat(quote, 3)
	}
	t.advance(len(quote))
	raw := strings.Contains(prefix, "r")
	if strings.Contains(prefix, "f") {
		t.fstring(quote, raw)
		return
	}
	for t.pos < len(t.src) {
		if strings.HasPrefix(t.src[t.pos:], quote) {
			t.advance(len(quote))
			t.emit("S", line)
			return
		}
		switch t.src[t.pos] {
		case '\\':
			t.advance(2)
		case '\n':
			if len(quote) == 1 {
				t.failed = true
				return
			}
			t.advance(1)
		default:
			t.advance(1)
		}
	}
	t.failed = true
}

// fstring reads an f-string's body up to its closing quote: its literal parts are no token, each
// replacement field's `{`, expression, `!` conversion, `:` and nested fields, and `}` are.
func (t *pyTokenizer) fstring(quote string, raw bool) {
	for t.pos < len(t.src) && !t.failed {
		if strings.HasPrefix(t.src[t.pos:], quote) {
			t.advance(len(quote))
			return
		}
		switch c := t.src[t.pos]; {
		case c == '\\' && !raw:
			if t.peek(1) == 'N' && t.peek(2) == '{' {
				end := strings.IndexByte(t.src[t.pos:], '}')
				if end < 0 {
					t.failed = true
					return
				}
				t.advance(end + 1)
				continue
			}
			t.advance(2)
		case c == '\\':
			t.advance(2)
		case c == '{' && t.peek(1) == '{', c == '}' && t.peek(1) == '}':
			t.advance(2)
		case c == '{':
			t.field(quote)
		case c == '\n' && len(quote) == 1:
			t.failed = true
			return
		default:
			t.advance(1)
		}
	}
	if !t.failed && t.pos >= len(t.src) {
		t.failed = true
	}
}

// field reads one replacement field of an f-string, from its `{` to its `}`.
func (t *pyTokenizer) field(quote string) {
	t.emit("{", t.line)
	t.advance(1)
	depth := 0
	for t.pos < len(t.src) && !t.failed {
		c := t.src[t.pos]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\f':
			t.advance(1)
		case c == '#':
			for t.pos < len(t.src) && t.src[t.pos] != '\n' {
				t.pos++
			}
		case c == '}' && depth == 0:
			t.emit("}", t.line)
			t.advance(1)
			return
		case c == '!' && depth == 0 && t.peek(1) != '=':
			t.emit("!", t.line)
			t.advance(1)
		case c == ':' && depth == 0:
			t.emit(":", t.line)
			t.advance(1)
			t.spec(quote)
			if t.pos < len(t.src) && t.src[t.pos] == '}' {
				t.emit("}", t.line)
				t.advance(1)
			}
			return
		default:
			depth = t.token(depth)
		}
	}
}

// spec reads a format spec up to the `}` that closes its field, a nested field's tokens included.
func (t *pyTokenizer) spec(quote string) {
	for t.pos < len(t.src) && !t.failed {
		if strings.HasPrefix(t.src[t.pos:], quote) {
			t.failed = true
			return
		}
		switch c := t.src[t.pos]; {
		case c == '{' && t.peek(1) == '{':
			t.advance(2)
		case c == '{':
			t.field(quote)
		case c == '}':
			return
		default:
			t.advance(1)
		}
	}
}

// goShapes are a Go source's tokens by line: identifiers as N, literals as S or 0, keywords and
// operators as written; comments and inserted semicolons are no token.
func goShapes(source string) []shaped {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(source))
	var s scanner.Scanner
	s.Init(file, []byte(source), nil, 0)
	var found []shaped
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return found
		}
		line := fset.Position(pos).Line
		switch {
		case tok == token.SEMICOLON && lit == "\n":
		case tok == token.COMMENT:
		case tok == token.IDENT:
			found = append(found, shaped{line, "N"})
		case tok == token.STRING || tok == token.CHAR:
			found = append(found, shaped{line, "S"})
		case tok == token.INT || tok == token.FLOAT || tok == token.IMAG:
			found = append(found, shaped{line, "0"})
		default:
			found = append(found, shaped{line, tok.String()})
		}
	}
}

// Near is a pair of functions whose shapes are alike.
type Near struct {
	Alike int    `json:"alike"`
	A     string `json:"a"`
	B     string `json:"b"`
}

func shingleHash(tokens []string) uint64 {
	h := fnv.New64a()
	for _, text := range tokens {
		h.Write([]byte(text))
		h.Write([]byte{0})
	}
	return h.Sum64()
}

// functionShingles are each function's shingles of its shape, by its place `path:line name`, for
// the functions of MinTokens tokens or more, in the order of the files and their functions.
func functionShingles(code *codeModel) ([]string, map[string]map[uint64]bool) {
	var places []string
	shingles := map[string]map[uint64]bool{}
	for _, file := range sortedKeys(code.sources) {
		var tokens []shaped
		if isGo(file) {
			tokens = goShapes(code.sources[file])
		} else {
			tokens = pyShapes(code.sources[file])
		}
		lines := make([]int, len(tokens))
		for i, token := range tokens {
			lines[i] = token.line
		}
		for _, fn := range code.functions[file] {
			from := sort.SearchInts(lines, fn.line)
			to := sort.SearchInts(lines, fn.end+1)
			if to-from < MinTokens {
				continue
			}
			body := make([]string, 0, to-from)
			for _, token := range tokens[from:to] {
				body = append(body, token.text)
			}
			hashes := map[uint64]bool{}
			for start := 0; start+Shingle <= len(body); start++ {
				hashes[shingleHash(body[start:start+Shingle])] = true
			}
			at := file + ":" + itoa(fn.line) + " " + fn.name
			if _, ok := shingles[at]; !ok {
				places = append(places, at)
			}
			shingles[at] = hashes
		}
	}
	return places, shingles
}

// nearDuplicates are the pairs of functions whose shapes share NearAlike percent of their
// uncommon shingles.
func nearDuplicates(code *codeModel) []Near {
	places, shingles := functionShingles(code)
	owners := map[uint64][]string{}
	for _, at := range places {
		for value := range shingles[at] {
			owners[value] = append(owners[value], at)
		}
	}
	uncommon := map[string]int{}
	for _, at := range places {
		for value := range shingles[at] {
			if len(owners[value]) <= Common {
				uncommon[at]++
			}
		}
	}
	shared := map[[2]string]int{}
	for _, holders := range owners {
		if len(holders) > Common {
			continue
		}
		for i, first := range holders {
			for _, second := range holders[i+1:] {
				key := [2]string{first, second}
				if second < first {
					key = [2]string{second, first}
				}
				shared[key]++
			}
		}
	}
	var found []Near
	for key, count := range shared {
		union := uncommon[key[0]] + uncommon[key[1]] - count
		alike := 0
		if union > 0 {
			alike = 100 * count / union
		}
		if alike >= NearAlike {
			found = append(found, Near{Alike: alike, A: key[0], B: key[1]})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].Alike != found[j].Alike {
			return found[i].Alike > found[j].Alike
		}
		if found[i].A != found[j].A {
			return found[i].A < found[j].A
		}
		return found[i].B < found[j].B
	})
	return found
}
