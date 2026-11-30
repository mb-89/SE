// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// GitHub is delivery's door to GitHub's REST API through gh (`gh api`), as work_tickets.py's
// `GitHub` reached it: every call announced before it is made, a body always in a file. It makes
// no porcelain call, so a gh that answers REST alone (Claude's cloud, whose proxy signs `gh api`
// and refuses GraphQL) serves it as a signed-in one does.
type GitHub struct {
	Root string // the checkout gh runs in
	Repo string // <host>/<owner>/<repo>, or <owner>/<repo> on github.com
}

// WithoutGH is the work model's section on working where the host has no gh.
const WithoutGH = "src/skills/work-model/references/without-gh.md#without-gh"

// ghEnvironment keeps gh from asking anything of a person.
var ghEnvironment = []string{"GH_PROMPT_DISABLED=1"}

// lookPath finds gh; a test sets it.
var lookPath = exec.LookPath

var (
	ghMu      sync.Mutex
	ghChecked = map[string]error{}
)

// MissingGh is a refusal for want of a gh that reaches GitHub.
type MissingGh struct{ Reason string }

func (m *MissingGh) Error() string { return m.Reason }

// ghExecutable is the gh on PATH, refused where it is missing or reaches GitHub neither signed in
// (`gh auth status`) nor over REST (`gh api rate_limit`); a decision holds for the process.
func ghExecutable(ctx context.Context, out *Feedback) (string, error) {
	gh, err := lookPath("gh")
	if err != nil {
		return "", &MissingGh{"needs the GitHub CLI (gh), which is not on PATH. Install it with the setup command " +
			"the project's AGENTS.md names, or, where the host has no gh (Claude's cloud), do this " +
			"step by hand as the se checkout's " + WithoutGH + " says"}
	}
	ghMu.Lock()
	defer ghMu.Unlock()
	if err, ok := ghChecked[gh]; ok {
		return gh, err
	}
	out.Reading("GitHub", []string{"gh", "auth", "status"})
	status := runProgram(ctx, Program{Argv: []string{gh, "auth", "status"}, Env: ghEnvironment})
	if status.Code == 0 {
		ghChecked[gh] = nil
		return gh, nil
	}
	out.Reading("GitHub", []string{"gh", "api", "rate_limit"})
	probe := runProgram(ctx, Program{Argv: []string{gh, "api", "rate_limit"}, Env: ghEnvironment})
	if probe.Code == 0 {
		ghChecked[gh] = nil
		return gh, nil
	}
	err = &MissingGh{fmt.Sprintf("needs the GitHub CLI (gh), which is installed but neither signed in "+
		"(gh auth status: exit code %d) nor answered over REST (gh api rate_limit: exit code %d), so it "+
		"counts as no gh. Sign in with gh auth login, or, where the host gives gh no account (Claude's "+
		"cloud), do this step by hand as the se checkout's %s says", status.Code, probe.Code, WithoutGH)}
	ghChecked[gh] = err
	return gh, err
}

// forgetGhRefusals forgets each gh found unusable, so the next call asks it again; a gh found
// usable stays so for the process.
func forgetGhRefusals() {
	ghMu.Lock()
	defer ghMu.Unlock()
	for gh, err := range ghChecked {
		if err != nil {
			delete(ghChecked, gh)
		}
	}
}

// GhUsable says whether gh reaches GitHub (ghExecutable refuses nothing).
func GhUsable(ctx context.Context, out *Feedback) bool {
	_, err := ghExecutable(ctx, out)
	return err == nil
}

// slug is <owner>/<repo> of a repository name, host or no host.
func slug(repo string) string {
	parts := strings.Split(repo, "/")
	if len(parts) < 2 {
		return repo
	}
	return strings.Join(parts[len(parts)-2:], "/")
}

// host is the host a <host>/<owner>/<repo> name names, "" for <owner>/<repo>.
func host(repo string) string {
	parts := strings.Split(repo, "/")
	if len(parts) == 3 {
		return parts[0]
	}
	return ""
}

// rateLimited is GitHub's refusal of a call for a rate limit, as gh reports it.
var rateLimited = regexp.MustCompile(`(?i)rate limit|HTTP 429|abuse detection`)

// Text is the raw answer to method on repos/<repo>/<path>, data its JSON body.
func (g GitHub) Text(ctx context.Context, out *Feedback, method, path string, data any) (string, error) {
	gh, err := ghExecutable(ctx, out)
	if err != nil {
		return "", err
	}
	args := []string{"api", "-X", method, "repos/" + slug(g.Repo) + "/" + path}
	if h := host(g.Repo); h != "" && h != "github.com" {
		args = append(args, "--hostname", h)
	}
	if data != nil {
		dir, err := os.MkdirTemp("", "se-delivery-")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(dir)
		body := filepath.Join(dir, "body.json")
		encoded, err := json.Marshal(data)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(body, encoded, 0o600); err != nil {
			return "", err
		}
		args = append(args, "--input", body)
	}
	out.Reading("GitHub", append([]string{"gh"}, args...))
	done := runProgram(ctx, Program{Argv: append([]string{gh}, args...), Dir: g.Root, Env: ghEnvironment})
	if done.Code != 0 {
		return "", refuse("gh %s failed: %s", callName(args), done.detail())
	}
	return done.Stdout, nil
}

// API is the parsed answer to method on repos/<repo>/<path>; an empty answer is an empty object.
func (g GitHub) API(ctx context.Context, out *Feedback, method, path string, data any) (any, error) {
	text, err := g.Text(ctx, out, method, path, data)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(text) == "" {
		return map[string]any{}, nil
	}
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		return nil, refuse("gh api %s %s answered no JSON: %v", method, path, err)
	}
	return v, nil
}

// callName is a gh call as a failure names it: for `gh api` its method and path without the query.
func callName(args []string) string {
	if len(args) == 0 || args[0] != "api" {
		if len(args) > 2 {
			args = args[:2]
		}
		return strings.Join(args, " ")
	}
	method, path := "GET", ""
	for i := 1; i < len(args); i++ {
		switch {
		case args[i] == "-X" && i+1 < len(args):
			method = args[i+1]
			i++
		case strings.HasPrefix(args[i], "-"):
			i++
		case path == "":
			path = args[i]
		}
	}
	path, _, _ = strings.Cut(path, "?")
	return "api " + method + " " + path
}

// Statuses are the commit statuses on sha, as the host lists them.
func (g GitHub) Statuses(ctx context.Context, out *Feedback, sha string) ([]any, error) {
	v, err := g.API(ctx, out, "GET", "commits/"+sha+"/statuses?per_page=100", nil)
	if err != nil {
		return nil, err
	}
	list, _ := v.([]any)
	return list, nil
}

// MergedHeads are the head commits of the merged pull requests that landed sha.
func (g GitHub) MergedHeads(ctx context.Context, out *Feedback, sha string) ([]string, error) {
	v, err := g.API(ctx, out, "GET", "commits/"+sha+"/pulls", nil)
	if err != nil {
		return nil, err
	}
	var heads []string
	list, _ := v.([]any)
	for _, item := range list {
		pull, _ := item.(map[string]any)
		head, _ := pull["head"].(map[string]any)
		if pull["merged_at"] != nil && pull["merged_at"] != "" && head != nil {
			heads = append(heads, fmt.Sprint(head["sha"]))
		}
	}
	return heads, nil
}
