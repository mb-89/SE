package delegation

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// dispatch: the dispatcher (docs/fleet.md "Dispatcher"), a check with no model that fires the
// scheduled task whose session is a fresh integrator, where startable work waits, no integrator runs
// and the worker limit leaves room. It reads GitHub only, so a run that fires nothing makes no model
// call. The task's fire URL (its API trigger's, which names the task's id) and its token come from
// the variables below, set from repository secrets: no committed file names the task, its token or
// the service's host.

func init() { startHandlers["dispatch"] = runDispatch }

const (
	triggerVariable = "SE_DISPATCH_TRIGGER"
	tokenVariable   = "SE_DISPATCH_TOKEN"
	landingPrefix   = LandingPrefix
	fleetLeaseHours = 3 // [fleet] lease_hours, unset
)

// LandingPrefix starts the branch of a work branch's landing pull request, `land/<branch>`.
const LandingPrefix = "land/"

var triggerPath = regexp.MustCompile(`^/\S*/trig_[A-Za-z0-9]+/fire$`)

// Fire fires the scheduled task once through its API trigger's fire URL with token, the text its
// session starts with; the service's answer.
type Fire func(ctx context.Context, trigger, token, text string) (*Obj, error)

// fireOverHTTPS is the Fire of the service itself: one POST of the text, its answer's JSON.
var fireOverHTTPS = fireThrough(&http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}})

// fireThrough is the Fire through client; tests hand it a transport of their own.
func fireThrough(client *http.Client) Fire {
	return func(ctx context.Context, trigger, token, text string) (*Obj, error) {
		return firePost(ctx, client, trigger, token, text)
	}
}

func firePost(ctx context.Context, client *http.Client, trigger, token, text string) (*Obj, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, trigger, bytes.NewBufferString(Dumps(O("text", text), false)))
	if err != nil {
		return nil, refuse("dispatch: firing the scheduled task failed: %v", err)
	}
	request.Header.Set("anthropic-version", "2023-06-01")
	request.Header.Set("anthropic-beta", "experimental-cc-routine-2026-04-01")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := client.Do(request)
	if err != nil {
		return nil, refuse("dispatch: firing the scheduled task failed: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		return nil, refuse("dispatch: firing the scheduled task failed: HTTP %d %s", response.StatusCode, strings.TrimPrefix(response.Status, fmt.Sprintf("%d ", response.StatusCode)))
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, refuse("dispatch: firing the scheduled task failed: %v", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return O(), nil
	}
	v, err := Loads(string(data))
	if err != nil {
		return nil, refuse("dispatch: firing the scheduled task failed: %v", err)
	}
	answer, _ := v.(*Obj)
	if answer == nil {
		answer = O()
	}
	return answer, nil
}

// fire is env's Fire, the service itself where the env names none.
func (env Env) fire() Fire {
	if env.Fire != nil {
		return env.Fire
	}
	return fireOverHTTPS
}

// secrets are the scheduled task's fire URL and token from the environment, refused where one is
// missing or the URL is not an API trigger's.
func (env Env) secrets() (string, string, error) {
	trigger := strings.TrimFunc(env.getenv(triggerVariable), pySpace)
	token := strings.TrimFunc(env.getenv(tokenVariable), pySpace)
	var missing []string
	for _, pair := range [][2]string{{triggerVariable, trigger}, {tokenVariable, token}} {
		if pair[1] == "" {
			missing = append(missing, pair[0])
		}
	}
	if len(missing) > 0 {
		return "", "", refuse("dispatch --fire: %s not set; set the repository secrets docs/fleet.md \"Dispatcher\" names, or run --dry-run", strings.Join(missing, " and "))
	}
	u, err := url.Parse(trigger)
	if err != nil || u.Scheme != "https" || u.Host == "" || !triggerPath.MatchString(u.EscapedPath()) {
		return "", "", refuse("dispatch --fire: %s is not a scheduled task's fire URL (an https URL ending in /trig_<id>/fire, as its API trigger shows it)", triggerVariable)
	}
	return trigger, token, nil
}

// githubTime is a GitHub timestamp, false where it is none.
func githubTime(v any) (time.Time, bool) {
	text, ok := v.(string)
	if !ok || text == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, text)
	return t, err == nil
}

// fleetLease is [fleet] lease_hours: how long in-progress work may go without a push to its branch.
func fleetLease(root string) (time.Duration, error) {
	table, err := SeTable(root, "fleet")
	if err != nil {
		return 0, err
	}
	hours := float64(fleetLeaseHours)
	if v, ok := table["lease_hours"]; ok {
		switch n := v.(type) {
		case int64:
			hours = float64(n)
		case float64:
			hours = n
		default:
			hours = -1
		}
	}
	if hours <= 0 {
		return 0, refuse("fleet.lease_hours in %s must be a positive number of hours; fix it or remove it for the built-in 3", seToml(root))
	}
	return time.Duration(hours * float64(time.Hour)), nil
}

// pyQuote is Python's urllib.parse.quote(text, safe=""): every byte but letters, digits and _.-~
// percent-encoded.
func pyQuote(text string) string {
	var b strings.Builder
	for _, c := range []byte(text) {
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', strings.IndexByte("_.-~", c) >= 0:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// branchPushedAt is when branch's tip on GitHub was committed, false where GitHub has no such branch.
func branchPushedAt(g gitHub, branch string) (time.Time, bool, error) {
	found, err := g.obj("branches/" + pyQuote(branch))
	if err != nil {
		if text := err.Error(); strings.Contains(text, "404") || strings.Contains(text, "Not Found") {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, err
	}
	commit, _ := found.Get("commit").(*Obj)
	inner, _ := commit.Get("commit").(*Obj)
	committer, _ := inner.Get("committer").(*Obj)
	at, ok := githubTime(committer.Get("date"))
	return at, ok, nil
}

// integratorActivity is what shows that an integrator runs, one line each, read from GitHub alone:
// an open landing pull request updated within the fleet's lease, or in-progress work whose issue or
// branch moved within it. None: no integrator runs.
func (env Env) integratorActivity(ctx context.Context, repo Repo) ([]string, error) {
	now := env.Now().UTC()
	lease, err := fleetLease(env.Root)
	if err != nil {
		return nil, err
	}
	code := gitHub{env.Door, env.pullRepo(ctx, repo), ctx}
	var pulls, active []*Obj
	err = concurrently(func() (err error) {
		pulls, err = code.pages("pulls?"+query("state", "open"), 200, nil, "", false)
		return
	}, func() (err error) {
		active, err = gitHub{env.Door, repo, ctx}.issueList("open", scoped(ctx, env.Root, false, "work", InProgressLabel), 200, "")
		return
	})
	if err != nil {
		return nil, err
	}
	recent := func(at time.Time, ok bool) bool { return ok && now.Sub(at) <= lease }
	var found []string
	for _, p := range pulls {
		head, _ := p.Get("head").(*Obj)
		ref := Str(head.Get("ref"))
		if strings.HasPrefix(ref, landingPrefix) && recent(githubTime(p.Get("updated_at"))) {
			found = append(found, fmt.Sprintf("landing pull request #%d (%s) is open", Int(p.Get("number")), ref))
		}
	}
	tips := make([]time.Time, len(active))
	pushed := make([]bool, len(active))
	var calls []func() error
	for i, issue := range active {
		calls = append(calls, func() (err error) {
			tips[i], pushed[i], err = branchPushedAt(code, Str(issue.Get("title")))
			return
		})
	}
	if err := concurrently(calls...); err != nil {
		return nil, err
	}
	for i, issue := range active {
		if recent(githubTime(issue.Get("updated_at"))) || recent(tips[i], pushed[i]) {
			found = append(found, fmt.Sprintf("#%d %s is in progress", Int(issue.Get("number")), Str(issue.Get("title"))))
		}
	}
	return found, nil
}

func runDispatch(ctx context.Context, env Env, a Args) (int, error) {
	mode := "report"
	if a.On("fire") {
		mode = "fire"
	} else if a.On("dry-run") {
		mode = "dry-run"
	}
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	var pause []*Obj
	var startable []candidate
	var slots int
	var limited bool
	err = concurrently(func() (err error) {
		pause, err = pauseIssues(gitHub{env.Door, repo, ctx})
		return
	}, func() (err error) {
		startable, _, err = env.readyAndClaimed(ctx, repo, false, false, false)
		return
	}, func() (err error) {
		slots, limited, err = env.capacity(ctx, repo, false, nil)
		return
	})
	if err != nil {
		return 0, err
	}
	running, err := env.integratorActivity(ctx, repo)
	if err != nil {
		return 0, err
	}
	var lines []string
	for _, c := range startable {
		lines = append(lines, fmt.Sprintf("Startable: #%d %s", c.number(), c.title()))
	}
	if len(startable) == 0 {
		lines = append(lines, "Startable: none")
	}
	for _, line := range running {
		lines = append(lines, "Integrator runs: "+line)
	}
	if len(running) == 0 {
		lines = append(lines, "Integrator runs: none seen")
	}
	if limited {
		lines = append(lines, fmt.Sprintf("Capacity: %d", slots))
	}
	switch {
	case len(pause) > 0:
		lines = append(lines, "Fires nothing: the fleet is paused by "+pauseNames(pause))
	case len(startable) == 0:
		lines = append(lines, "Fires nothing: no startable work")
	case len(running) > 0:
		lines = append(lines, "Fires nothing: an integrator runs")
	case limited && slots <= 0:
		lines = append(lines, "Fires nothing: the worker limit is reached ([workers] in se.toml)")
	default:
		numbers := make([]string, len(startable))
		for i, c := range startable {
			numbers[i] = "#" + itoa(c.number())
		}
		text := "Startable work waits and no integrator runs: " + strings.Join(numbers, ", ")
		switch mode {
		case "dry-run":
			lines = append(lines, "Would fire the scheduled task once: "+text)
		case "report":
			lines = append(lines, "Would fire the scheduled task once; pass --fire to fire it")
		default:
			trigger, token, err := env.secrets() // before anything is fired, so a missing one fires nothing
			if err != nil {
				return 0, err
			}
			answer, err := env.fire()(ctx, trigger, token, text)
			if err != nil {
				return 0, err
			}
			session := "no session named"
			if truthy(answer.Get("claude_code_session_url")) {
				session = Str(answer.Get("claude_code_session_url"))
			}
			lines = append(lines, "Fired the scheduled task once: "+session)
		}
	}
	for _, line := range lines {
		fmt.Fprintln(env.Stdout, line)
	}
	return 0, nil
}
