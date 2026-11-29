package delegation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/pelletier/go-toml/v2/unstable"
	"kern/v4/home"
	"se/components/queue"
	"se/components/template"
)

// intake: the work issue's tickets, one per numbered requirement and a delivery ticket, written into
// the queue's todo, with intake's records beside them (the snapshot, the comments and the body as
// read, the claim's beat); --outside lists the outside issues SE has not handled yet.

func init() { handlers["intake"] = runIntake }

func runIntake(ctx context.Context, env Env, a Args) (int, error) {
	modes := 0
	for _, m := range []string{"issue", "issue-body", "outside"} {
		if a.Given(m) {
			modes++
		}
	}
	if modes != 1 {
		return 0, usageError{"issues intake: error: one of the arguments --issue --issue-body --outside is required"}
	}
	if a.On("outside") {
		if a.Given("repo") || a.On("discovery") || a.Given("probe-root") {
			return 0, refuse("intake --outside takes its repositories from se.toml [outside], and no --repo, --discovery or --probe-root")
		}
		found, err := intakeOutside(ctx, env)
		if err != nil {
			return 0, err
		}
		if len(found) == 0 {
			fmt.Fprintln(env.Stdout, "No outside issues to handle.")
			return 0, nil
		}
		fmt.Fprintf(env.Stdout, "Outside issues (%d), not yet handled:\n", len(found))
		for _, i := range found {
			line := fmt.Sprintf("  %s#%d %s %s", i.repo, i.number, i.title, i.url)
			if i.association != nil {
				line += fmt.Sprintf(" (author association: %s, hidden parts: %d)", *i.association, i.hidden)
			}
			fmt.Fprintln(env.Stdout, line)
		}
		return 0, nil
	}
	if a.Given("comments-file") && !a.Given("issue-body") {
		return 0, refuse("intake: --comments-file goes with --issue-body; with --issue, gh reads the comments")
	}
	if a.Given("issue-body") && a.Given("repo") {
		return 0, refuse("intake --issue-body takes the repository from the issue's address, and no --repo")
	}
	var answered *Issue
	if a.Given("issue-body") {
		issue, err := answeredIssue(a.Str("issue-body"), a.Str("comments-file"), a.Given("comments-file"))
		if err != nil {
			return 0, err
		}
		answered = &issue
	}
	issue, created, kept, err := intake(ctx, env, a.Int("issue"), a.Str("repo"), a.On("discovery"), a.Str("probe-root"), answered)
	if err != nil {
		return 0, err
	}
	fmt.Fprintf(env.Stdout, "Work issue #%d: %s (%s)\n", issue.Number, issue.Title, issue.URL)
	for _, id := range created {
		fmt.Fprintf(env.Stdout, "created todo/%s.md\n", id)
	}
	for _, id := range kept {
		fmt.Fprintf(env.Stdout, "kept existing ticket for %s\n", id)
	}
	for _, reference := range bareCrossReferences(issue.Body, issue.Repo) {
		fmt.Fprintf(env.Stderr, "warning: intake: work issue #%d cites %s with no quoted block next to it; a cloud worker cannot read another repository, so quote what it needs inline, with its source (work-model skill, \"Writing work issues\")\n", issue.Number, reference)
	}
	if len(issue.Comments) > 0 {
		fmt.Fprintf(env.Stdout, "%d comment(s) may change the requirements:\n", len(issue.Comments))
		for _, c := range issue.Comments {
			fmt.Fprintf(env.Stdout, "  %s %s: %s%s\n", c.CreatedAt, c.Author, c.URL, Mark(c.ByOwner))
		}
	}
	return 0, nil
}

// jsonAnswer is the JSON a GitHub tool answered, as the session saved it to file.
func jsonAnswer(path, what string) (any, error) {
	text, err := readFile(path, what)
	if err != nil {
		return nil, err
	}
	v, err := Loads(text)
	if err != nil {
		return nil, refuse("The %s %s is no JSON: %v; save the GitHub tool's answer to the file as it came (work-model skill, \"Without gh\")", what, path, err)
	}
	return v, nil
}

// issueAnswer is the issue a GitHub tool's or the REST API's answer saved to file holds.
func issueAnswer(path string) (*Obj, error) {
	v, err := jsonAnswer(path, "work issue")
	if err != nil {
		return nil, err
	}
	o, ok := v.(*Obj)
	if !ok || !o.Has("number") || !o.Has("title") {
		return nil, refuse("The work issue file %s holds no issue: save the answer of your GitHub tools' issue read (number, title, body, html_url) to it", path)
	}
	return o, nil
}

// answeredIssue is the work issue from the files the session saved its GitHub tools' answers to.
func answeredIssue(issueFile, commentsFile string, withComments bool) (Issue, error) {
	data, err := issueAnswer(issueFile)
	if err != nil {
		return Issue{}, err
	}
	var comments []*Obj
	if withComments {
		listed, err := jsonAnswer(commentsFile, "work issue comments")
		if err != nil {
			return Issue{}, err
		}
		if o, ok := listed.(*Obj); ok {
			if o.Has("comments") {
				listed = o.Get("comments")
			} else {
				listed = o.Get("items")
			}
		}
		list, ok := listed.([]any)
		comments = []*Obj{}
		for _, item := range list {
			c, isObj := item.(*Obj)
			ok = ok && isObj
			comments = append(comments, c)
		}
		if !ok {
			return Issue{}, refuse("The comments file %s holds no list of comments: save the answer of your GitHub tools' comment read to it", commentsFile)
		}
	}
	return IssueOf(data, comments, false)
}

// readIssue is the work issue and its comments through gh; where gh is not usable, the no-gh
// refusal.
func readIssue(ctx context.Context, env Env, number int, repo Repo, associations bool) (Issue, error) {
	return fetchIssue(gitHub{env.Door, repo, ctx}, number, associations)
}

func requirementPrefix(issue, number int) string { return fmt.Sprintf("%d-r%d-", issue, number) }

func deliveryTicket(issue int) string { return fmt.Sprintf("%d-delivery", issue) }

type plannedTicket struct{ id, content string }

// plannedTickets are one ticket per numbered requirement plus the delivery ticket.
func plannedTickets(issue Issue) []plannedTicket {
	sections := issueSections(issue.Body)
	items := requirementItems(issue.Body)
	requirements := map[int]string{}
	for n, r := range items {
		requirements[n] = r.text
	}
	if len(requirements) == 0 {
		goal := section(sections, "goal")
		if goal == "" {
			goal = issue.Title
		}
		requirements[1] = goal
	}
	owner := section(sections, "design owner")
	if owner == "" {
		owner = "Named in the work issue."
	}
	discovery := issue.LabelSet()[DiscoveryLabel]
	numbers := make([]int, 0, len(requirements))
	for n := range requirements {
		numbers = append(numbers, n)
	}
	sort.Ints(numbers)
	var tickets []plannedTicket
	previous := "None"
	for _, n := range numbers {
		text := requirements[n]
		id := requirementPrefix(issue.Number, n) + slug(text, 40)
		verification := "- [ ] Its focused tests and the affected real command pass.\n"
		if discovery {
			verification = "- [ ] Discovery evidence is recorded in the evidence index.\n"
		}
		first := strings.SplitN(text, "\n", 2)[0]
		if lines := splitLines(text); len(lines) > 0 {
			first = lines[0]
		} else {
			first = ""
		}
		tickets = append(tickets, plannedTicket{id, "# " + id + ": " + oneLine(first, 90) + "\n\n" +
			"## Design\n\n" +
			"Work issue " + issue.URL + ", requirement " + itoa(n) + "; before starting, check whether it changed (its updated_at and comment count) and reread it only then.\n\n" +
			"Design owner: " + owner + "\n\n" +
			"## Scope\n\n" + text + "\n\n" +
			"## Dependencies\n\n" + previous + "\n\n" +
			"## Acceptance\n\n" +
			"- [ ] Requirement " + itoa(n) + " is implemented as the work issue states it now.\n" +
			verification + "\n" +
			"## Evidence\n"})
		previous = "`" + id + "` (the work issue orders its requirements)."
	}
	acceptance := section(sections, "acceptance")
	verification := "Discovery evidence from the work issue."
	if !discovery {
		verification = section(sections, "verification")
		if verification == "" {
			verification = "As the work issue states."
		}
	}
	delivery := deliveryTicket(issue.Number)
	var deps []string
	for _, t := range tickets {
		deps = append(deps, "`"+t.id+"`")
	}
	accept := acceptance + "\n"
	if discovery {
		accept = "- [ ] Discovery evidence is complete and linked from the field report.\n"
	}
	for _, step := range ownerSteps(issue.Body) {
		accept += "- [ ] The field report's \"## Owner step\" carries the owner step: " + step + "\n"
	}
	tickets = append(tickets, plannedTicket{delivery, "# " + delivery + ": Deliver " + issue.Title + "\n\n" +
		"## Design\n\n" +
		"Work issue " + issue.URL + ", sections Acceptance and Verification; the delivery steps are in `src/agents/worker.md`.\n\n" +
		"## Scope\n\nVerification from the work issue:\n\n" + verification + "\n\n" +
		"## Dependencies\n\n" + strings.Join(deps, ", ") + "\n\n" +
		"## Acceptance\n\n" + accept +
		"- [ ] Branch pushed, pull request to the integration branch opened with the field report as its description.\n\n" +
		"## Evidence\n"})
	return tickets
}

// intake writes the work issue's tickets: read with gh, or answered, as the session's GitHub tools
// read it.
func intake(ctx context.Context, env Env, number int, explicit string, discovery bool, probeRoot string, answered *Issue) (Issue, []string, []string, error) {
	var issue Issue
	if answered != nil {
		issue = *answered
	} else {
		repo, err := ResolveRepo(ctx, env.Root, explicit)
		if err != nil {
			return Issue{}, nil, nil, err
		}
		issue, err = readIssue(ctx, env, number, repo, false)
		if err != nil {
			return Issue{}, nil, nil, err
		}
	}
	if err := queue.Init(env.Root); err != nil {
		return Issue{}, nil, nil, err
	}
	paths, tickets, problems, err := queue.Scan(env.Root)
	if err != nil {
		return Issue{}, nil, nil, err
	}
	if len(problems) > 0 {
		return Issue{}, nil, nil, refuse("%s", strings.Join(problems, "; "))
	}
	warning, err := CheckKind(issue, Work, "work_tickets.py intake")
	if err != nil {
		return Issue{}, nil, nil, err
	}
	if warning != "" {
		fmt.Fprintln(env.Stderr, warning)
	}
	var created, kept []string
	delivery := deliveryTicket(issue.Number)
	for _, t := range plannedTickets(issue) {
		key := delivery
		if t.id != delivery {
			parts := strings.SplitN(t.id, "-", 3)
			key = parts[0] + "-" + parts[1] + "-"
		}
		exists := false
		for _, existing := range tickets {
			exists = exists || existing.ID == key || strings.HasPrefix(existing.ID, key)
		}
		if exists {
			kept = append(kept, t.id)
			continue
		}
		path := filepath.Join(paths["todo"], t.id+".md")
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return Issue{}, nil, nil, refuse("%s", pyOSError(err, path))
		}
		_, err = f.WriteString(t.content)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return Issue{}, nil, nil, err
		}
		created = append(created, t.id)
	}
	if discovery || issue.LabelSet()[DiscoveryLabel] {
		if _, err := queue.InitDiscovery(env.Root, probeRoot); err != nil {
			return Issue{}, nil, nil, err
		}
	}
	if err := saveSnapshot(env.Root, issue); err != nil {
		return Issue{}, nil, nil, err
	}
	newest := ""
	if len(issue.Comments) > 0 {
		newest = issue.Comments[len(issue.Comments)-1].ID
	}
	if err := recordCommentsRead(env.Root, len(issue.Comments), newest); err != nil {
		return Issue{}, nil, nil, err
	}
	if err := recordBodyRead(env.Root, issue.Body); err != nil {
		return Issue{}, nil, nil, err
	}
	if err := recordClaim(env, issue); err != nil {
		return Issue{}, nil, nil, err
	}
	if answered != nil {
		if err := writeRecord(env.Root, rereadRecord, Dumps(O("updatedAt", issue.UpdatedAt), false)+"\n"); err != nil {
			return Issue{}, nil, nil, err
		}
	}
	return issue, created, kept, nil
}

func saveSnapshot(root string, issue Issue) error {
	return writeRecord(root, issueSnapshot, Dumps(issue.Record(), true)+"\n")
}

// The claim's heartbeat record: scripts/se_hook.sh starts a beat on a tool call once `due` passed.
const (
	beatRecord        = "beat.yaml"
	beatFormat        = "2006-01-02T15:04Z"
	claimTimeoutHours = 12.0
)

// beatOf is the time of the body's beat line, false where it has none.
func beatOf(body string) (time.Time, bool) {
	m := beatPattern.FindStringSubmatch(body)
	if m == nil {
		return time.Time{}, false
	}
	t, err := time.Parse(beatFormat, m[1])
	return t, err == nil
}

// claimTimeout is se.toml [workers] claim_timeout_hours, built in 12.
func claimTimeout(root string) (time.Duration, error) {
	table, err := SeTable(root, "workers")
	if err != nil {
		return 0, err
	}
	hours := claimTimeoutHours
	if v, ok := table["claim_timeout_hours"]; ok {
		switch n := v.(type) {
		case int64:
			hours = float64(n)
		case float64:
			hours = n
		default:
			hours = -1
		}
		if hours <= 0 {
			return 0, refuse("[workers] claim_timeout_hours in %s must be a positive number of hours, not %s; remove it for the built-in 12", filepath.Join(root, "se.toml"), Dumps(v, false))
		}
	}
	return time.Duration(hours * float64(time.Hour)), nil
}

// recordClaim records, after intake, the claimed work issue's beat: the next one due half the claim
// timeout after its beat line, at once where it has none; it removes the record of an issue nobody
// claims.
func recordClaim(env Env, issue Issue) error {
	folder, err := records(env.Root)
	if err != nil {
		return err
	}
	path := filepath.Join(folder, beatRecord)
	if !issue.LabelSet()[InProgressLabel] {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	last, has := beatOf(issue.Body)
	due := env.Now().UTC()
	if has {
		timeout, err := claimTimeout(env.Root)
		if err != nil {
			return err
		}
		due = last.Add(timeout / 2)
	}
	beat := "none"
	if has {
		beat = last.Format(beatFormat)
	}
	lines := []string{
		"# The claim's heartbeat (work_tickets.py beat, docs/settings.md \"Workers\"): scripts/se_hook.sh",
		"# starts a beat on a tool call once the Unix time `due` has passed.",
		"issue: " + itoa(issue.Number),
		"repo: " + Dumps(issue.Repo, false),
		"beat: " + beat,
		"due: " + strconv.FormatInt(due.Unix(), 10),
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
}

func isWordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func inClass(r rune, extra string) bool { return isWordRune(r) || strings.ContainsRune(extra, r) }

var crossURL = regexp.MustCompile(`^https?://([\p{L}\p{N}_.-]+)/([\p{L}\p{N}_.-]+)/([\p{L}\p{N}_.-]+)/(?:issues|pull|blob|tree)`)
var crossShort = regexp.MustCompile(`^([\p{L}\p{N}_.-]+)/([\p{L}\p{N}_.-]+)#\d+`)

type crossMatch struct{ text, host, owner, repo string }

// crossReferences are the cross-repository references of a line, as work_tickets.py's
// CROSS_REFERENCE_PATTERN finds them left to right.
func crossReferences(line string) []crossMatch {
	var found []crossMatch
	runes := []rune(line)
	for pos := 0; pos < len(runes); {
		rest := string(runes[pos:])
		if m := crossURL.FindStringSubmatch(rest); m != nil {
			end := pos + len([]rune(m[0]))
			if end >= len(runes) || !inClass(runes[end], ".-") {
				for end < len(runes) && !unicode.IsSpace(runes[end]) && !strings.ContainsRune(")>]", runes[end]) {
					end++
				}
				for end > pos+len([]rune(m[0])) && strings.ContainsRune(".,;:!?", runes[end-1]) {
					end--
				}
				if !strings.ContainsRune(".,;:!?", runes[end-1]) {
					found = append(found, crossMatch{string(runes[pos:end]), m[1], m[2], m[3]})
					pos = end
					continue
				}
			}
		}
		if pos == 0 || !inClass(runes[pos-1], "/.-") {
			if m := crossShort.FindStringSubmatch(rest); m != nil {
				found = append(found, crossMatch{m[0], "", m[1], m[2]})
				pos += len([]rune(m[0]))
				continue
			}
		}
		pos++
	}
	return found
}

// bareCrossReferences are a work issue's references to another repository with no quoted block next
// to them: one counts as quoted in a quote or code block, after one, or where the nearest non-blank
// line after it opens one; the URL form only on GitHub hosts.
func bareCrossReferences(body, repo string) []string {
	parts := strings.Split(strings.ToLower(repo), "/")
	if len(parts) < 2 {
		return nil
	}
	ownOwner, ownRepo := parts[len(parts)-2], parts[len(parts)-1]
	hosts := map[string]bool{"github.com": true}
	for _, h := range parts[:len(parts)-2] {
		hosts[h] = true
	}
	lines := splitLines(body)
	fenced := false
	inBlock := make([]bool, len(lines))
	for i, line := range lines {
		trimmed := strings.TrimLeftFunc(line, unicode.IsSpace)
		opens := strings.HasPrefix(trimmed, "```")
		inBlock[i] = fenced || opens || strings.HasPrefix(trimmed, ">")
		fenced = fenced != opens
	}
	quoted := func(i int) bool {
		if inBlock[i] || (i > 0 && inBlock[i-1]) {
			return true
		}
		i++
		for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
			i++
		}
		return i < len(lines) && inBlock[i]
	}
	var bare []string
	for i, line := range lines {
		if quoted(i) {
			continue
		}
		for _, m := range crossReferences(line) {
			if m.host != "" && !hosts[strings.ToLower(m.host)] {
				continue
			}
			if strings.ToLower(m.owner) != ownOwner || strings.ToLower(m.repo) != ownRepo {
				bare = append(bare, m.text)
			}
		}
	}
	return bare
}

// outsideIssue is one outside issue SE has not handled: with the [outside-text] switch on, its
// author's association and its hidden parts.
type outsideIssue struct {
	repo        string
	number      int
	title, url  string
	association *string
	hidden      int
}

// tableOrder is the order of the keys of se.toml's table name, as the file writes them.
func tableOrder(root, name string) []string {
	data, err := os.ReadFile(filepath.Join(root, "se.toml"))
	if err != nil {
		return nil
	}
	p := unstable.Parser{}
	p.Reset(data)
	var keys []string
	current := ""
	for p.NextExpression() {
		e := p.Expression()
		switch e.Kind {
		case unstable.Table:
			current = joinKey(e.Key())
		case unstable.KeyValue:
			if current == name {
				keys = append(keys, joinKey(e.Key()))
			}
		}
	}
	return keys
}

func joinKey(it unstable.Iterator) string {
	var parts []string
	for it.Next() {
		parts = append(parts, string(it.Node().Data))
	}
	return strings.Join(parts, ".")
}

type cutoff struct {
	repo  string
	limit int
}

// outsideCutoffs is se.toml's [outside] table: each repository SE watches and the last issue number
// before the fleet marked its own, in its order.
func outsideCutoffs(ctx context.Context, root string) ([]cutoff, error) {
	table, err := SeTable(root, "outside")
	if err != nil {
		return nil, err
	}
	remedy := fmt.Sprintf(`name each repository and its cut-off in %s, as [outside] "<repo>" (beside the checkout's origin) or "<host>/<owner>/<repo>" = <last issue number before the fleet marker> (the se checkout's src/skills/work-model/references/other-repositories.md#outside-issues)`, filepath.Join(root, "se.toml"))
	if len(table) == 0 {
		return nil, refuse("intake --outside: no [outside] table; %s", remedy)
	}
	order := tableOrder(root, "outside")
	if len(order) != len(table) {
		order = nil
		for k := range table {
			order = append(order, k)
		}
		sort.Strings(order)
	}
	var cutoffs []cutoff
	var found *home.Home
	for _, key := range order {
		value := table[key]
		repo := key
		if !strings.Contains(repo, "/") {
			if found == nil {
				h, err := home.Of(ctx, root)
				if err != nil {
					return nil, refuse("intake --outside: [outside] entry %s is a bare name: %v", template.ReprString(repo), err)
				}
				found = &h
			}
			repo = found.Named(repo)
		}
		n, isInt := value.(int64)
		parts := strings.Split(repo, "/")
		valid := len(parts) == 3 && parts[0] != "" && parts[1] != "" && parts[2] != "" && isInt && n >= 0
		if !valid {
			return nil, refuse("intake --outside: [outside] entry %s = %s is invalid; %s", template.ReprString(repo), pyValue(value), remedy)
		}
		cutoffs = append(cutoffs, cutoff{repo, int(n)})
	}
	hosts := map[string]bool{}
	for _, c := range cutoffs {
		hosts[strings.Split(c.repo, "/")[0]] = true
	}
	if len(hosts) != 1 {
		return nil, refuse("intake --outside: [outside] names repositories on more than one host, which one query cannot read; %s", remedy)
	}
	return cutoffs, nil
}

// pyValue is Python's repr of a TOML value.
func pyValue(v any) string {
	switch v := v.(type) {
	case string:
		return template.ReprString(v)
	case bool:
		if v {
			return "True"
		}
		return "False"
	}
	return fmt.Sprint(v)
}

// intakeOutside are the outside issues SE has not handled yet, over REST: each repository's newest
// 100 open issues and the last 100 comments of each above its cut-off.
func intakeOutside(ctx context.Context, env Env) ([]outsideIssue, error) {
	cutoffs, err := outsideCutoffs(ctx, env.Root)
	if err != nil {
		return nil, err
	}
	inside, err := outsideSwitch(env.Root)
	if err != nil {
		return nil, err
	}
	if err := env.Door.Usable(); err != nil {
		return nil, err
	}
	var found []outsideIssue
	listings := make([][]*Obj, len(cutoffs))
	for i, c := range cutoffs {
		g := gitHub{env.Door, Repo(c.repo), ctx}
		v, err := g.get("issues?state=open&sort=created&direction=desc&per_page=100")
		if err != nil {
			return nil, err
		}
		list, ok := v.([]any)
		if !ok {
			return nil, refuse("intake --outside: GitHub returned no issues of %s; check [outside] in se.toml", c.repo)
		}
		for _, item := range list {
			if o, ok := item.(*Obj); ok {
				listings[i] = append(listings[i], o)
			}
		}
	}
	for i, c := range cutoffs {
		g := gitHub{env.Door, Repo(c.repo), ctx}
		listed := listings[i]
		var nodes []*Obj
		for _, item := range listed {
			if !item.Has("pull_request") {
				nodes = append(nodes, item)
			}
		}
		if len(listed) >= 100 && len(nodes) > 0 {
			lowest := Int(nodes[0].Get("number"))
			for _, n := range nodes {
				if Int(n.Get("number")) < lowest {
					lowest = Int(n.Get("number"))
				}
			}
			if lowest > c.limit+1 {
				return nil, refuse("intake --outside: %s has more than 100 open issues above its cut-off, more than one query reads; handle or close some, or raise its cut-off in se.toml [outside]", c.repo)
			}
		}
		for _, item := range nodes {
			number := Int(item.Get("number"))
			var comments []*Obj
			if count := Int(item.Get("comments")); number > c.limit && count > 0 {
				page := (count + 99) / 100
				read, err := g.get(fmt.Sprintf("issues/%d/comments?per_page=100&page=%d", number, page))
				if err != nil {
					return nil, err
				}
				list, _ := read.([]any)
				if page > 1 && len(list) < 100 {
					earlier, err := g.get(fmt.Sprintf("issues/%d/comments?per_page=100&page=%d", number, page-1))
					if err != nil {
						return nil, err
					}
					before, _ := earlier.([]any)
					list = append(append([]any{}, before...), list...)
					if len(list) > 100 {
						list = list[len(list)-100:]
					}
				}
				for _, x := range list {
					if o, ok := x.(*Obj); ok {
						comments = append(comments, o)
					}
				}
			}
			labels := map[string]bool{}
			for _, l := range labelNames(item) {
				labels[l] = true
			}
			body := Str(item.Get("body"))
			judged := comments
			if inside != nil {
				if !(Inside(associationOf(item), inside) || labels[WorkLabels[1]]) {
					body = ""
				}
				judged = nil
				for _, cm := range comments {
					if Inside(associationOf(cm), inside) {
						judged = append(judged, cm)
					}
				}
			}
			handled := number <= c.limit || strings.Contains(body, FleetMarker) || strings.Contains(body, HandledMarker) ||
				labels["field-report"] || labels[BacklogLabel]
			for _, cm := range judged {
				handled = handled || strings.Contains(Str(cm.Get("body")), HandledMarker)
			}
			if handled {
				continue
			}
			listedIssue := outsideIssue{repo: c.repo, number: number, title: Str(item.Get("title")), url: Str(item.Get("html_url"))}
			if inside != nil {
				association := associationOf(item)
				if association == "" {
					association = "unknown"
				}
				listedIssue.association = &association
				texts := []string{Str(item.Get("body"))}
				for _, cm := range comments {
					texts = append(texts, Str(cm.Get("body")))
				}
				for _, text := range texts {
					_, hidden := Envelope(text, "", "")
					listedIssue.hidden += hidden
				}
			}
			found = append(found, listedIssue)
		}
	}
	return found, nil
}
