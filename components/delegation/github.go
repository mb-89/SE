package delegation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// The GitHub door: every read and write the commands make, over GitHub's REST API through
// `gh api`, as work_tickets.py made them on its REST path (gh_rest.py), so the calls are the same
// whether gh is signed in or only its REST API answers through a cloud session's proxy, and no call
// reaches GraphQL. Tests answer it with a fake (Door).

// WithoutGh is the work model's page on working without gh, which a refusal names.
const WithoutGh = "src/skills/work-model/references/without-gh.md#without-gh"

// MissingGh is the refusal where gh is not usable; the command line names the command before it.
type MissingGh struct{ Text string }

func (m *MissingGh) Error() string { return m.Text }

// Door is GitHub as the commands reach it: whether gh is usable here, and one REST call, `method` on
// `path` below the API root with `body` as its JSON (nil for none), on `host` ("" for github.com);
// its parsed answer, an empty Obj for an empty one.
type Door interface {
	Usable() error
	Call(ctx context.Context, method, path string, body any, host string) (any, error)
}

// Process runs a program with stdin and answers its stdout, its stderr and its exit code; err is set
// only where it could not start. Tests never reach it: they hand the commands a Door.
type Process func(ctx context.Context, dir string, argv []string, stdin string) (stdout, stderr string, code int, err error)

// Program is the Process that starts the program as a child process, with gh's prompts off.
func Program(ctx context.Context, dir string, argv []string, stdin string) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	cmd.Stdin = strings.NewReader(stdin)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out.String(), errs.String(), exit.ExitCode(), nil
	}
	if err != nil {
		return out.String(), errs.String(), -1, err
	}
	return out.String(), errs.String(), 0, nil
}

// Gh is the Door through the gh on PATH.
type Gh struct {
	Root    string
	Says    io.Writer // where each call is announced before it is made, as feedback.py `reading` does
	Run     Process
	look    func(string) (string, error)
	once    sync.Once
	exe     string
	refusal error
}

// NewGh is the Door through gh for the checkout root.
func NewGh(root string, says io.Writer) *Gh {
	return &Gh{Root: root, Says: says, Run: Program, look: exec.LookPath}
}

// reading announces a call before it is made: `Reading GitHub: gh <its words>`.
func (g *Gh) reading(words ...string) {
	if g.Says != nil {
		fmt.Fprintf(g.Says, "Reading GitHub: gh %s\n", strings.Join(words, " "))
	}
}

// Usable decides once how gh reaches GitHub: signed in where `gh auth status` passes, else over REST
// where `gh api rate_limit` answers; refused where neither does, or gh is not on PATH.
func (g *Gh) Usable() error {
	g.once.Do(func() {
		exe, err := g.look("gh")
		if err != nil {
			g.refusal = &MissingGh{"needs the GitHub CLI (gh), which is not on PATH. Install it with the setup command the project's AGENTS.md names, or, where the host has no gh (Claude's cloud), do this step by hand as the se checkout's " + WithoutGh + " says"}
			return
		}
		g.exe = exe
		ctx := context.Background()
		g.reading("auth", "status")
		_, _, status, _ := g.Run(ctx, g.Root, []string{exe, "auth", "status"}, "")
		if status == 0 {
			return
		}
		g.reading("api", "rate_limit")
		_, _, probe, _ := g.Run(ctx, g.Root, []string{exe, "api", "rate_limit"}, "")
		if probe == 0 {
			return
		}
		g.refusal = &MissingGh{"needs the GitHub CLI (gh), which is installed but neither signed in (gh auth status: exit code " +
			itoa(status) + ") nor answered over REST (gh api rate_limit: exit code " + itoa(probe) +
			"), so it counts as no gh. Sign in with gh auth login, or, where the host gives gh no account (Claude's cloud), do this step by hand as the se checkout's " + WithoutGh + " says"}
	})
	return g.refusal
}

// Call is one REST call through `gh api`, its body on stdin.
func (g *Gh) Call(ctx context.Context, method, path string, body any, host string) (any, error) {
	if err := g.Usable(); err != nil {
		return nil, err
	}
	argv := []string{g.exe, "api", "-X", method, path}
	if host != "" && host != "github.com" {
		argv = append(argv, "--hostname", host)
	}
	stdin := ""
	if body != nil {
		argv = append(argv, "--input", "-")
		stdin = Dumps(body, false)
	}
	g.reading(argv[1:]...)
	out, errs, code, err := g.Run(ctx, g.Root, argv, stdin)
	if err != nil {
		return nil, refuse("gh api %s %s failed: %v", method, strings.SplitN(path, "?", 2)[0], err)
	}
	if code != 0 {
		detail := strings.TrimSpace(errs)
		if detail == "" {
			detail = "exit code " + itoa(code)
		}
		return nil, refuse("gh api %s %s failed: %s", method, strings.SplitN(path, "?", 2)[0], detail)
	}
	if strings.TrimSpace(out) == "" {
		return O(), nil
	}
	v, err := Loads(out)
	if err != nil {
		return nil, refuse("GitHub returned invalid JSON for %s", path)
	}
	return v, nil
}

func itoa(n int) string { return Str(n) }

// handOff is whether a command hands its GitHub steps to the session: where gh is not usable.
func handOff(d Door) bool { return d.Usable() != nil }

// Repo is a repository as the commands name it, `[host/]owner/name`.
type Repo string

// Slug is `owner/name`.
func (r Repo) Slug() string {
	parts := strings.Split(string(r), "/")
	if len(parts) < 2 {
		return string(r)
	}
	return strings.Join(parts[len(parts)-2:], "/")
}

// Host is the host a three-part name names, "" otherwise.
func (r Repo) Host() string {
	parts := strings.Split(string(r), "/")
	if len(parts) == 3 {
		return parts[0]
	}
	return ""
}

// Owner and Name are the two parts of the slug.
func (r Repo) Owner() string { return strings.SplitN(r.Slug(), "/", 2)[0] }
func (r Repo) Name() string {
	parts := strings.SplitN(r.Slug(), "/", 2)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

// IssueURL is the page address of issue n.
func (r Repo) IssueURL(n int) string {
	host := r.Host()
	if host == "" {
		host = "github.com"
	}
	return "https://" + host + "/" + r.Slug() + "/issues/" + itoa(n)
}

// gitHub is a Door bound to one repository: its REST calls below `repos/<slug>/`.
type gitHub struct {
	door Door
	repo Repo
	ctx  context.Context
}

func (g gitHub) host() string {
	if h := g.repo.Host(); h != "github.com" {
		return h
	}
	return ""
}

func (g gitHub) get(path string) (any, error) {
	return g.door.Call(g.ctx, "GET", "repos/"+g.repo.Slug()+"/"+path, nil, g.host())
}

func (g gitHub) write(method, path string, body any) (any, error) {
	return g.door.Call(g.ctx, method, "repos/"+g.repo.Slug()+"/"+path, body, g.host())
}

func (g gitHub) obj(path string) (*Obj, error) {
	v, err := g.get(path)
	if err != nil {
		return nil, err
	}
	o, _ := v.(*Obj)
	if o == nil {
		o = O()
	}
	return o, nil
}

// pages is up to limit items of the listing path, 100 to a page, until a short page, as gh_rest.py
// pages them; keep filters the items, items names the key a search answer holds them under, top a
// path below the API root.
func (g gitHub) pages(path string, limit int, keep func(*Obj) bool, items string, top bool) ([]*Obj, error) {
	var found []*Obj
	joiner := "?"
	if strings.Contains(path, "?") {
		joiner = "&"
	}
	last := (limit + 99) / 100
	if last < 1 {
		last = 1
	}
	for page := 1; page <= last; page++ {
		paged := path + joiner + "per_page=100&page=" + itoa(page)
		var answer any
		var err error
		if top {
			answer, err = g.door.Call(g.ctx, "GET", paged, nil, g.host())
		} else {
			answer, err = g.get(paged)
		}
		if err != nil {
			return nil, err
		}
		listed := answer
		if items != "" {
			if o, ok := answer.(*Obj); ok {
				listed = o.Get(items)
			} else {
				listed = nil
			}
		}
		list, ok := listed.([]any)
		if !ok {
			return nil, refuse("gh issue list over REST: GitHub answered no list for %s", path)
		}
		for _, item := range list {
			if o, ok := item.(*Obj); ok && (keep == nil || keep(o)) {
				found = append(found, o)
			}
		}
		if len(list) < 100 || len(found) >= limit {
			break
		}
	}
	if len(found) > limit {
		found = found[:limit]
	}
	return found, nil
}

// labels are an issue's label names as REST reads them now.
func (g gitHub) labels(number int) ([]string, error) {
	o, err := g.obj("issues/" + itoa(number))
	if err != nil {
		return nil, err
	}
	return labelNames(o), nil
}

// editLabels adds and removes labels in one update of the whole list, as gh_rest.py's issue edit
// does, so a label that is not there is no error.
func (g gitHub) editLabels(number int, add, remove []string) error {
	have, err := g.labels(number)
	if err != nil {
		return err
	}
	gone := map[string]bool{}
	for _, r := range remove {
		gone[r] = true
	}
	list := []any{}
	held := map[string]bool{}
	for _, name := range have {
		held[name] = true
		if !gone[name] {
			list = append(list, name)
		}
	}
	for _, name := range add {
		if !held[name] && !gone[name] {
			list = append(list, name)
		}
	}
	_, err = g.write("PATCH", "issues/"+itoa(number), O("labels", list))
	return err
}

// comment posts body on issue number.
func (g gitHub) comment(number int, body string) error {
	_, err := g.write("POST", "issues/"+itoa(number)+"/comments", O("body", body))
	return err
}
