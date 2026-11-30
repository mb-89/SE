package publiccheck

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/dlclark/regexp2"
	"github.com/dlclark/regexp2/syntax"
)

// SetupError is a usage or configuration problem: exit code 2.
type SetupError struct{ Reason string }

func (e *SetupError) Error() string { return e.Reason }

func setup(format string, args ...any) error { return &SetupError{fmt.Sprintf(format, args...)} }

const (
	commitForm      = "commit:<full sha> author|committer|message"
	digestForm      = "<path> <label> sha256:<digest>"
	digestPrefix    = "sha256:"
	digestDigits    = 16
	localAllowForm  = "allow:<path> local-term:<n>"
	localRemoteForm = "remote:<remote name> <regex>"
	moveToLocal     = "move it to " + LocalFile + " as '" + localAllowForm + "  # reason', <n> the term's line there"
	localForms      = "'<regex>', '" + localRemoteForm + "', 'off:<public label>  # reason' or '" + localAllowForm + "  # reason'"
	untrackRemedy   = "run git rm --cached " + LocalFile + ", then ignore it (scripts/setup.sh or setup.ps1 adds it to .gitignore)"
)

var (
	commitEntry = regexp.MustCompile(`^commit:(\S*)(?:\s+(\S+))?$`)
	fullSha     = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	fileLine    = regexp.MustCompile(`^(.+):(\d+)$`)
	digestValue = regexp.MustCompile(`^[0-9a-f]{16}$`)
	localTerm   = regexp.MustCompile(`^local-term(?::(\d+))?$`)
	localOff    = regexp.MustCompile(`^off:(\S+)`)
	localRemote = regexp.MustCompile(`^remote:(\S*)\s*`)
)

// Digest keys a public label's hit by its text: the first 16 hex digits of SHA-256 over the UTF-8
// bytes of its whole match. A local term gets none, as a word list would reverse it.
func Digest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])[:digestDigits]
}

// AllowEntry is one entry of the allow list or one `allow:` line of the local list.
type AllowEntry struct {
	Line     int
	Glob     *regexp.Regexp
	globText string
	Path     string
	PathLine int // a <path>:<line> entry's line; 0 for none
	Commit   string
	Role     string
	Label    string // a digest entry's public label, a local entry's local-term:<n>
	Digest   string
	Local    bool
	used     bool
	seen     bool
	covered  []string
	public   bool
}

func (e *AllowEntry) form() string {
	switch {
	case e.Commit != "":
		return "commit:<full sha> " + e.Role
	case e.Local:
		return localAllowForm
	case e.Digest != "":
		return digestForm
	case e.Glob != nil:
		return "<path glob>"
	}
	return "<path>:<line>"
}

func (e *AllowEntry) where() string {
	if e.Local {
		return fmt.Sprintf("%s:%d", LocalFile, e.Line)
	}
	return fmt.Sprintf("%s:%d", AllowFile, e.Line)
}

// matches is whether the entry covers a hit of label in path: on line, 0 for its name; digest
// that of a public label's content hit.
func (e *AllowEntry) matches(path string, line int, label, digest string) bool {
	if e.Glob != nil {
		return e.Glob.MatchString(path)
	}
	if e.Commit != "" || e.Path != path {
		return false
	}
	if e.Label != "" {
		return line != 0 && label == e.Label && (e.Local || digest == e.Digest)
	}
	return line != 0 && line == e.PathLine
}

// fnmatch is Python's fnmatch.translate of a glob: `*` any run, `/` too; `?` one character;
// `[seq]` and `[!seq]`.
func fnmatch(glob string) *regexp.Regexp {
	var out strings.Builder
	out.WriteString(`(?s)^`)
	runes := []rune(glob)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		switch c {
		case '*':
			out.WriteString(".*")
		case '?':
			out.WriteString(".")
		case '[':
			j := i + 1
			if j < len(runes) && runes[j] == '!' {
				j++
			}
			if j < len(runes) && runes[j] == ']' {
				j++
			}
			for j < len(runes) && runes[j] != ']' {
				j++
			}
			if j >= len(runes) {
				out.WriteString(`\[`)
				continue
			}
			body := string(runes[i+1 : j])
			body = strings.ReplaceAll(body, `\`, `\\`)
			if strings.HasPrefix(body, "!") {
				body = "^" + body[1:]
			} else if strings.HasPrefix(body, "^") {
				body = `\` + body
			}
			out.WriteString("[" + body + "]")
			i = j
		default:
			out.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	out.WriteString(`$`)
	compiled, err := regexp.Compile(out.String())
	if err != nil {
		return regexp.MustCompile(`^` + regexp.QuoteMeta(glob) + `$`)
	}
	return compiled
}

// splitLines splits text as Python's str.splitlines does.
func splitLines(text string) []string {
	var lines []string
	var current strings.Builder
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		switch r := runes[i]; r {
		case '\r':
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
			fallthrough
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', ' ', ' ':
			lines = append(lines, current.String())
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}

// partition is Python's str.partition.
func partition(text, sep string) (string, string) {
	before, after, _ := strings.Cut(text, sep)
	return before, after
}

// LocalList is a source's local list: its own terms, the public labels it switches off, its allow
// entries for its own terms, and the remote each `remote:` term's line belongs to.
type LocalList struct {
	Terms   []Pattern
	Off     map[string]bool
	Allow   []*AllowEntry
	Remotes map[int]string
}

func newLocal() *LocalList {
	return &LocalList{Off: map[string]bool{}, Remotes: map[int]string{}}
}

// OffLabels is the public labels the list switches off, sorted.
func (l *LocalList) OffLabels() []string {
	var labels []string
	for label := range l.Off {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	return labels
}

// LocalListPath is the local list of the source at root: its own, or, in a linked git worktree
// that has none, its main checkout's, so a worktree is checked with the same private terms as the
// checkout it was made from. Only a linked worktree's git directory has a `commondir`; a
// submodule's has none and keeps its own.
func LocalListPath(root string) string {
	own := filepath.Join(root, LocalFile)
	if isFile(own) {
		return own
	}
	dotGit := filepath.Join(root, ".git")
	if !isFile(dotGit) {
		return own
	}
	data, err := os.ReadFile(dotGit)
	if err != nil {
		return own
	}
	text := strings.TrimSpace(string(data))
	if !strings.HasPrefix(text, "gitdir:") {
		return own
	}
	gitdir := strings.TrimSpace(text[len("gitdir:"):])
	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(root, gitdir)
	}
	common, err := os.ReadFile(filepath.Join(gitdir, "commondir"))
	if err != nil {
		return own
	}
	dir := strings.TrimSpace(string(common))
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(gitdir, dir)
	}
	main := filepath.Join(filepath.Dir(filepath.Clean(dir)), LocalFile)
	if isFile(main) {
		return main
	}
	return own
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// LoadLocal is the local list at the source's root, nil where it has none.
func LoadLocal(root, remote string) (*LocalList, error) {
	data, err := os.ReadFile(LocalListPath(root))
	if err != nil {
		return nil, nil
	}
	return ParseLocal(string(data), remote)
}

// ParseLocal reads a local list's text. Hits name only its line number, never the term. A
// `remote:<remote name> <regex>` line is a term only of a push to that remote (remote, "" where
// the check names no destination), and so is the `allow:` line of its term; every other term
// applies to every check.
func ParseLocal(text, remote string) (*LocalList, error) {
	public := map[string]bool{}
	for _, label := range PublicLabels() {
		public[label] = true
	}
	local := newLocal()
	for _, item := range entryLines(text) {
		number, line := item.number, item.line
		if off := localOff.FindStringSubmatchIndex(line); off != nil {
			label, reason := partition(line[off[1]:], "#")
			if strings.TrimSpace(label) != "" || strings.TrimSpace(reason) == "" {
				return nil, setup("%s:%d: write %s", LocalFile, number, localForms)
			}
			name := line[off[2]:off[3]]
			if !public[name] {
				return nil, setup("%s:%d: no public entry is labelled '%s'; the labels are %s",
					LocalFile, number, name, strings.Join(PublicLabels(), ", "))
			}
			local.Off[name] = true
			continue
		}
		if strings.HasPrefix(line, "allow:") {
			entry, err := localAllow(number, line[len("allow:"):], public)
			if err != nil {
				return nil, err
			}
			local.Allow = append(local.Allow, entry)
			continue
		}
		if scoped := localRemote.FindStringSubmatchIndex(line); scoped != nil {
			name := line[scoped[2]:scoped[3]]
			line = line[scoped[1]:]
			if name == "" || line == "" {
				return nil, setup("%s:%d: write '%s', the remote as git names it", LocalFile, number, localRemoteForm)
			}
			local.Remotes[number] = name
		}
		regex, err := compile(line, regexp2.IgnoreCase)
		if err != nil {
			return nil, setup("%s:%d is not a valid regex (%s)", LocalFile, number, regexReason(err))
		}
		local.Terms = append(local.Terms, Pattern{Label: fmt.Sprintf("local-term:%d", number), Regex: regex,
			Accept: always, Hint: localHint(line)})
	}
	terms := map[string]bool{}
	for _, term := range local.Terms {
		terms[term.Label] = true
	}
	for _, entry := range local.Allow {
		if !terms[entry.Label] {
			_, n := partition(entry.Label, ":")
			return nil, setup("%s:%d: %s is no term's line; write '%s  # reason', <n> the line of one of "+
				"this list's terms", LocalFile, entry.Line, n, localAllowForm)
		}
	}
	other := map[string]bool{}
	for number, name := range local.Remotes {
		if name != remote {
			other[fmt.Sprintf("local-term:%d", number)] = true
		}
	}
	var kept []Pattern
	for _, term := range local.Terms {
		if !other[term.Label] {
			kept = append(kept, term)
		}
	}
	local.Terms = kept
	var allowed []*AllowEntry
	for _, entry := range local.Allow {
		if !other[entry.Label] {
			allowed = append(allowed, entry)
		}
	}
	local.Allow = allowed
	return local, nil
}

// plainTerm is a local term both engines read alike: words, alternatives and groups, no class,
// quantifier or anchor, whose reading could differ between Python's syntax and RE2's.
var plainTerm = regexp.MustCompile(`^(?:[\p{L}\p{N} _|.@/:'-]|\\[.@/:'-]|\(\?:|\))*$`)

// localHint is a plain local term as RE2 reads it, nil for any other: a hint never misses a match
// the term's regex makes.
func localHint(term string) *regexp.Regexp {
	if !plainTerm.MatchString(term) {
		return nil
	}
	hint, err := regexp.Compile("(?i)" + term)
	if err != nil {
		return nil
	}
	return hint
}

// regexReason is the reason regexp2 gives for a pattern it refuses, without the pattern, which is
// a private term.
func regexReason(err error) string {
	var refusal *syntax.Error
	if errors.As(err, &refusal) {
		if len(refusal.Args) == 0 {
			return refusal.Code.String()
		}
		return fmt.Sprintf(refusal.Code.String(), refusal.Args...)
	}
	return "it does not compile"
}

// localAllow is the local list's `allow:<path> local-term:<n>  # reason` line, past `allow:`.
func localAllow(number int, body string, public map[string]bool) (*AllowEntry, error) {
	entry, reason := partition(body, "#")
	words := strings.Fields(entry)
	if n := len(words); n > 0 && (strings.HasPrefix(words[n-1], digestPrefix) || public[words[n-1]] ||
		(n > 1 && public[words[n-2]])) {
		return nil, setup("%s:%d: a public label is allowed by the committed form '%s  # reason' in %s, never in the local list",
			LocalFile, number, digestForm, AllowFile)
	}
	trimmed := strings.TrimSpace(entry)
	path, label := "", trimmed
	if i := strings.LastIndex(trimmed, " "); i >= 0 {
		path, label = trimmed[:i], trimmed[i+1:]
	}
	term := localTerm.FindStringSubmatch(label)
	if strings.TrimSpace(path) == "" || term == nil || term[1] == "" || strings.TrimSpace(reason) == "" {
		return nil, setup("%s:%d: write '%s  # reason'", LocalFile, number, localAllowForm)
	}
	return &AllowEntry{Line: number, Path: strings.TrimSpace(path), Label: label, Local: true}, nil
}

// digestEntry is the committed entry `<path> <label> sha256:<digest>`.
func digestEntry(number int, entry string) (*AllowEntry, error) {
	form := setup("%s:%d: write '%s  # reason', <digest> the first %d lowercase hex digits --digests prints",
		AllowFile, number, digestForm, digestDigits)
	words := rsplit3(entry)
	if len(words) < 3 || !digestValue.MatchString(strings.TrimPrefix(words[2], digestPrefix)) ||
		!strings.HasPrefix(words[2], digestPrefix) {
		return nil, form
	}
	path, label, value := words[0], words[1], words[2]
	if localTerm.MatchString(label) {
		return nil, setup("%s:%d: no committed entry keys a local term: %s", AllowFile, number, moveToLocal)
	}
	known := false
	for _, l := range PublicLabels() {
		known = known || l == label
	}
	if !known {
		return nil, setup("%s:%d: no public entry is labelled '%s'; the labels are %s",
			AllowFile, number, label, strings.Join(PublicLabels(), ", "))
	}
	return &AllowEntry{Line: number, Path: path, Label: label, Digest: value[len(digestPrefix):]}, nil
}

// rsplit3 is Python's str.rsplit(None, 2).
func rsplit3(text string) []string {
	text = strings.TrimRight(text, " \t\n\r\v\f")
	var words []string
	for len(words) < 2 {
		i := strings.LastIndexAny(text, " \t\n\r\v\f")
		if i < 0 {
			break
		}
		words = append([]string{text[i+1:]}, words...)
		text = strings.TrimRight(text[:i], " \t\n\r\v\f")
	}
	if text != "" {
		words = append([]string{text}, words...)
	}
	return words
}

// entryLine is one line of a list that holds an entry: its number and its text, trimmed.
type entryLine struct {
	number int
	line   string
}

// entryLines are a list's lines that hold an entry, a blank line and a `#` comment left out.
func entryLines(text string) []entryLine {
	var found []entryLine
	for i, raw := range splitLines(text) {
		if line := strings.TrimSpace(raw); line != "" && !strings.HasPrefix(line, "#") {
			found = append(found, entryLine{i + 1, line})
		}
	}
	return found
}

// ParseAllow reads an allow list's text; "" holds no entries.
func ParseAllow(text string) ([]*AllowEntry, error) {
	var entries []*AllowEntry
	for _, item := range entryLines(text) {
		number, line := item.number, item.line
		entry, reason := partition(line, "#")
		entry = strings.TrimSpace(entry)
		if entry == "" || strings.TrimSpace(reason) == "" {
			return nil, setup("%s:%d: write '<path glob or file:line>  # reason', '%s  # reason' or '%s  # reason'",
				AllowFile, number, digestForm, commitForm)
		}
		words := strings.Fields(entry)
		if strings.HasPrefix(words[len(words)-1], digestPrefix) {
			e, err := digestEntry(number, entry)
			if err != nil {
				return nil, err
			}
			entries = append(entries, e)
			continue
		}
		if commit := commitEntry.FindStringSubmatch(entry); commit != nil {
			sha, role := strings.ToLower(commit[1]), commit[2]
			if !fullSha.MatchString(sha) || (role != "author" && role != "committer" && role != "message") {
				return nil, setup("%s:%d: write '%s  # reason'", AllowFile, number, commitForm)
			}
			entries = append(entries, &AllowEntry{Line: number, Commit: sha, Role: role})
			continue
		}
		if m := fileLine.FindStringSubmatch(entry); m != nil {
			n, _ := strconv.Atoi(m[2])
			entries = append(entries, &AllowEntry{Line: number, Path: m[1], PathLine: n})
			continue
		}
		entries = append(entries, &AllowEntry{Line: number, Glob: fnmatch(entry), globText: entry})
	}
	return entries, nil
}
