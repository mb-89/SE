package template

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"kern/v4/git"
	publiccheck "se/components/public-check"
)

// The gh writes of a shell call (gate.go): the shell reader splits the call (shell.go), and each
// part that is a `gh issue`, `gh pr` or `gh api` write becomes the write the gate judges, as the
// package doc's "The gate" says (the shell reader's bullet): its body, title, labels, base, number
// and repository as gh would send them, or why its body cannot be read.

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

// read is the write once its options are read: no body where one could not be read, and a pull
// request's base its repository's default where none is given.
func (w *write) read(action string) *write {
	if w.unread != "" {
		w.body = nil
	}
	if action == "pr.create" && w.base == nil {
		w.defaultBase = true
	}
	return w
}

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
	return w.read(action)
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
	return w.read(action)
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
	return publiccheck.URLRepo(strip(url))
}
