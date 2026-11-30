package template

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// The shell reader the gate and the command layer read a shell call with (gate.go,
// commandlayer.go): a command split with a POSIX shlex at `&&`, `||`, `;`, `|`, `&` and line
// breaks (ShellParts), each part with its stdin where it reads one (a heredoc, a here-string,
// `< <file>` or a pipe), a value the shell computes ($ or a backtick outside single quotes)
// standing as Computed; Unprefixed drops a part's assignments and its prefixes. In a PowerShell
// command a backslash escapes nothing. It never runs the command or any part of it.

const (
	// Computed stands in a prepared command for a value the shell computes.
	Computed = ""
	// heredocMark stands for a heredoc, followed by its index.
	heredocMark = ""
	// ComputedWhy is why a body the shell computes cannot be read.
	ComputedWhy = "the shell computes it: $(...), backticks or a variable"
)

// ErrShell is a command the reader cannot split: the call passes, and the log says why.
var ErrShell = errors.New("the shell reader cannot split the command")

type shellError string

func (e shellError) Error() string { return string(e) }
func (e shellError) Unwrap() error { return ErrShell }

var (
	heredocOpen     = regexp.MustCompile(`^<<(-?)[ \t]*(\\|'|")?([A-Za-z0-9_.-]+)['"]?`)
	fdDigits        = regexp.MustCompile(`^\d+[<>]`)
	shellAssignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
)

// ShellPrefixes are the prefixes a command may stand behind, and their options that take a value.
var ShellPrefixes = map[string][]string{
	"env": {"-u", "--unset", "-C", "--chdir", "-S", "--split-string"}, "command": {},
	"timeout": {"-s", "--signal", "-k", "--kill-after"}, "nohup": {},
}

type heredoc struct {
	quoted bool
	body   string
}

// prepared is the command with Computed for each $ and backtick the shell expands, each heredoc's
// operator replaced by heredocMark and its index, line breaks as `;`, comments and line
// continuations dropped; and the heredocs.
func prepared(text string, powershell bool) (string, []heredoc, error) {
	var out strings.Builder
	var docs []heredoc
	type pending struct {
		delimiter    string
		quoted, tabs bool
	}
	var waiting []pending
	quote := rune(0)
	runes := []rune(text)
	n := len(runes)
	for i := 0; i < n; {
		c := runes[i]
		if quote == '\'' {
			if c == '\'' {
				quote = 0
			}
			out.WriteRune(c)
			i++
			continue
		}
		if c == '\\' && i+1 < n && !powershell {
			following := runes[i+1]
			if following == '\n' {
				i += 2
				continue
			}
			if quote == '"' && (following == '$' || following == '`') {
				out.WriteRune(following)
			} else {
				out.WriteRune(c)
				out.WriteRune(following)
			}
			i += 2
			continue
		}
		if c == '$' || c == '`' {
			out.WriteString(Computed)
			i++
			continue
		}
		if quote == '"' {
			if c == '"' {
				quote = 0
			}
			out.WriteRune(c)
			i++
			continue
		}
		start := i == 0 || strings.ContainsRune(" \t\n;&|()", runes[i-1])
		switch {
		case c == '\'' || c == '"':
			quote = c
		case c == '#' && start:
			for i < n && runes[i] != '\n' {
				i++
			}
			continue
		case c >= '0' && c <= '9' && start:
			if m := fdDigits.FindString(string(runes[i:])); m != "" {
				i += len([]rune(m)) - 1
				continue
			}
		case c == '<' && strings.HasPrefix(string(runes[i:]), "<<") && !strings.HasPrefix(string(runes[i:]), "<<<"):
			if m := heredocOpen.FindStringSubmatch(string(runes[i:])); m != nil {
				out.WriteString(" " + heredocMark + strconv.Itoa(len(docs)+len(waiting)) + " ")
				waiting = append(waiting, pending{m[3], m[2] != "", m[1] == "-"})
				i += len([]rune(m[0]))
				continue
			}
		case c == '\n':
			out.WriteString(" ; ")
			i++
			for _, p := range waiting {
				var lines []string
				for i < n {
					end := i
					for end < n && runes[end] != '\n' {
						end++
					}
					line := string(runes[i:end])
					i = end + 1
					if p.tabs {
						line = strings.TrimLeft(line, "\t")
					}
					if line == p.delimiter {
						break
					}
					lines = append(lines, line)
				}
				body := ""
				for _, line := range lines {
					body += line + "\n"
				}
				docs = append(docs, heredoc{p.quoted, body})
			}
			waiting = nil
			continue
		}
		out.WriteRune(c)
		i++
	}
	if quote != 0 {
		return "", nil, shellError("an unclosed " + string(quote) + " quote")
	}
	return out.String(), docs, nil
}

const punctuation = "();<>|&"

// shlexSplit is Python's shlex.shlex(text, posix=True, punctuation_chars=True) with
// whitespace_split and no commenters, as list(lexer) gives its tokens; in PowerShell no escape.
func shlexSplit(text string, powershell bool) ([]string, error) {
	var tokens []string
	runes := []rune(text)
	i, n := 0, len(runes)
	isSpace := func(r rune) bool { return r == ' ' || r == '\t' || r == '\r' || r == '\n' }
	isPunct := func(r rune) bool { return strings.ContainsRune(punctuation, r) }
	isEscape := func(r rune) bool { return r == '\\' && !powershell }
	for {
		var token strings.Builder
		quoted := false
		state := ' '
		escaped := rune(0)
		done := false
		for !done {
			if i >= n {
				switch state {
				case '\'', '"':
					return nil, shellError("No closing quotation")
				case '\\':
					return nil, shellError("No escaped character")
				}
				done = true
				break
			}
			c := runes[i]
			switch state {
			case ' ':
				i++
				switch {
				case isSpace(c):
					if token.Len() > 0 || quoted {
						done = true
					}
				case isEscape(c):
					escaped, state = 'a', '\\'
				case isPunct(c):
					token.WriteRune(c)
					state = 'c'
				case c == '\'' || c == '"':
					state = c
				default:
					token.WriteRune(c)
					state = 'a'
				}
			case '\'', '"':
				i++
				quoted = true
				switch {
				case c == state:
					state = 'a'
				case isEscape(c) && state == '"':
					escaped, state = state, '\\'
				default:
					token.WriteRune(c)
				}
			case '\\':
				i++
				if (escaped == '\'' || escaped == '"') && c != state && c != escaped {
					token.WriteRune('\\')
				}
				token.WriteRune(c)
				state = escaped
			case 'a', 'c':
				switch {
				case isSpace(c):
					i++
					state = ' '
					if token.Len() > 0 || quoted {
						done = true
					}
				case state == 'c':
					if isPunct(c) {
						i++
						token.WriteRune(c)
					} else {
						state = ' '
						done = true // the char is read again as the next token's first
					}
				case c == '\'' || c == '"':
					i++
					state = c
				case isEscape(c):
					i++
					escaped, state = 'a', '\\'
				case !isPunct(c):
					i++
					token.WriteRune(c)
				default:
					state = ' '
					if token.Len() > 0 || quoted {
						done = true
					}
				}
			}
		}
		if token.Len() == 0 && !quoted {
			if i >= n {
				return tokens, nil
			}
			continue
		}
		tokens = append(tokens, token.String())
	}
}

// Stdin is what one part of a shell command reads on its stdin: Kind "text" (Value the text),
// "file" (Value its path), "pipe", or "unread" (Value why); Kind "" for none.
type Stdin struct {
	Kind, Value string
}

// ShellPart is one part of a shell command: its words and its stdin.
type ShellPart struct {
	Words []string
	Stdin Stdin
}

// ShellParts is the command split at `&&`, `||`, `;`, `|` and `&`: each part's words and its stdin.
func ShellParts(text string, powershell bool) ([]ShellPart, error) {
	line, docs, err := prepared(text, powershell)
	if err != nil {
		return nil, err
	}
	tokens, err := shlexSplit(line, powershell)
	if err != nil {
		return nil, err
	}
	var parts []ShellPart
	var words []string
	stdin := Stdin{}
	for index := 0; index < len(tokens); {
		token := tokens[index]
		index++
		if strings.HasPrefix(token, heredocMark) && isDigits(strings.TrimPrefix(token, heredocMark)) {
			number := atoi(strings.TrimPrefix(token, heredocMark))
			doc := heredoc{true, ""}
			if number < len(docs) {
				doc = docs[number]
			}
			if doc.quoted || !strings.ContainsAny(doc.body, "$`") {
				stdin = Stdin{"text", doc.body}
			} else {
				stdin = Stdin{"unread", "an unquoted heredoc holding $ or a backtick"}
			}
			continue
		}
		if token == "" || strings.IndexFunc(token, func(r rune) bool { return !strings.ContainsRune(punctuation, r) }) >= 0 {
			words = append(words, token)
			continue
		}
		if strings.ContainsAny(token, "<>") {
			target := ""
			if index < len(tokens) {
				target = tokens[index]
			}
			index++
			switch {
			case token == "<<<":
				if strings.Contains(target, Computed) {
					stdin = Stdin{"unread", ComputedWhy}
				} else {
					stdin = Stdin{"text", target + "\n"}
				}
			case strings.HasSuffix(token, "<"):
				if strings.Contains(target, Computed) {
					stdin = Stdin{"unread", ComputedWhy}
				} else {
					stdin = Stdin{"file", target}
				}
			}
			continue
		}
		if len(words) > 0 {
			parts = append(parts, ShellPart{words, stdin})
		}
		words, stdin = nil, Stdin{}
		if strings.HasSuffix(token, "|") || token == "|&" {
			stdin = Stdin{"pipe", ""}
		}
	}
	if len(words) > 0 {
		parts = append(parts, ShellPart{words, stdin})
	}
	return parts, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}

// Unprefixed is the words of one part without its assignments and the prefixes ShellPrefixes names.
func Unprefixed(words []string) []string {
	words = append([]string{}, words...)
	for len(words) > 0 {
		if shellAssignment.MatchString(words[0]) {
			words = words[1:]
			continue
		}
		prefix := words[0]
		valued, known := ShellPrefixes[prefix]
		if !known {
			break
		}
		words = words[1:]
		for len(words) > 0 && strings.HasPrefix(words[0], "-") && words[0] != "-" {
			option := words[0]
			words = words[1:]
			if in(option, valued) && len(words) > 0 {
				words = words[1:]
			}
		}
		if prefix == "timeout" && len(words) > 0 {
			words = words[1:]
		}
	}
	return words
}
