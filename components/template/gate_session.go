package template

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The session gate (the package doc, "The session gate"): a call of the host's tool that starts a
// session is judged by its prompt, which must be one of SE's session-prompt templates as a whole,
// naming the repository the call's source_url names.

// judgeSession is the session gate's answer for a create_session call.
func (g *gate) judgeSession(call ToolCall) string {
	prompt, ok := call.Input["prompt"].(string)
	if !ok || strip(prompt) == "" || g.switchOff() {
		return ""
	}
	s.mu.Lock()
	s.root, s.repository, s.se, s.tree, s.at, s.templates = g.se, SERepository, g.se, true, "", ""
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
