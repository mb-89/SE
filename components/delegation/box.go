package delegation

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"kern/v4/cli"
	"se/components/queue"
)

// The box: one worker session that owns one or more parts through their leases and works every
// ready issue on them, each issue atomic and claimed for the box's one branch, which names the box
// (the work model's "Atomic issues, batched boxes"). `se box start` takes the leases and claims the
// batch, the first issue as start starts it (worktree, branch, label, beat), the rest for the same
// branch; `se queue pull --box <branch>` is the box's poll (pull.go); `se box end` releases its
// leases, `se box sweep` frees the leases of ended or silent boxes (lease.go).

func init() {
	startHandlers["box start"] = runBoxStart
	startHandlers["box end"] = runBoxEnd
	startHandlers["box sweep"] = runBoxSweep
	startHandlers["pull"] = runPull
}

// BoxCommands are the box's commands in the order the help lists them.
var BoxCommands = []string{"start", "end", "sweep"}

// boxNumbers is a batch's issue numbers as a session title names them: `<n>+<m>+...`.
func boxNumbers(numbers []int) string {
	parts := make([]string, len(numbers))
	for i, n := range numbers {
		parts[i] = itoa(n)
	}
	return strings.Join(parts, "+")
}

// batchParts are the parts a box start takes: those given, checked against the repository's parts,
// else the part of the oldest ready issue whose native blockers are closed and whose part no box
// holds, a fix only where no other qualifies.
func (env Env) batchParts(ctx context.Context, g gitHub, given []string, leases map[string]*lease) ([]string, error) {
	if len(given) > 0 {
		var parts []string
		for _, part := range given {
			if strings.HasPrefix(part, "issue-") {
				parts = append(parts, part)
				continue
			}
			if err := knownPart(g, "box start", part); err != nil {
				return nil, err
			}
			if !contains(parts, part) {
				parts = append(parts, part)
			}
		}
		return parts, nil
	}
	ready, err := env.readyIssues(ctx, g)
	if err != nil {
		return nil, err
	}
	oldestFirst(ready)
	var features, fixes []*Obj
	for _, item := range ready {
		if hasLabel(item, []string{FixLabel}) {
			fixes = append(fixes, item)
		} else {
			features = append(features, item)
		}
	}
	for _, item := range append(features, fixes...) {
		part := partOfIssue(item)
		if leases[part] != nil {
			continue
		}
		blockers, err := openBlockers(g, Int(item.Get("number")))
		if err != nil {
			return nil, err
		}
		if len(blockers) == 0 {
			return []string{part}, nil
		}
	}
	return nil, nil
}

// heldByOther refuses parts another box than box holds, naming each holder.
func heldByOther(parts []string, leases map[string]*lease, box string) error {
	var held []string
	for _, part := range parts {
		if l := leases[part]; l != nil && l.box != box {
			held = append(held, "part "+part+" by box "+l.box)
		}
	}
	if len(held) > 0 {
		return refuse("box start: no second box runs on a part: %s holds it (lease branch %s<part>); its next pull takes the part's new work, so start no box on it", strings.Join(held, ", "), leaseBranch)
	}
	return nil
}

func runBoxStart(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if err := env.Door.Usable(); err != nil {
		return 0, err
	}
	g := gitHub{env.Door, repo, ctx}
	leases, err := allLeases(g)
	if err != nil {
		return 0, err
	}
	limit, err := claimTimeout(env.Root)
	if err != nil {
		return 0, err
	}
	freed, err := env.sweep(ctx, g, leases, limit)
	if err != nil {
		return 0, err
	}
	for _, f := range freed {
		fmt.Fprintln(env.Stdout, "Freed the lease of part "+f)
	}
	parts, err := env.batchParts(ctx, g, a.All("part"), leases)
	if err != nil {
		return 0, err
	}
	if len(parts) == 0 {
		fmt.Fprintln(env.Stdout, "No box to start: no ready issue on a part no box holds")
		return 0, nil
	}
	ready, err := env.readyIssues(ctx, g)
	if err != nil {
		return 0, err
	}
	batch, err := batchOf(g, ready, parts)
	if err != nil {
		return 0, err
	}
	if len(batch) == 0 {
		return 0, refuse("box start: no ready issue on the parts %s has its native blockers closed; nothing was changed", strings.Join(parts, ", "))
	}
	box := a.Str("box")
	if box == "" {
		box = startBranch(env.Root, batch[0].number(), batch[0].item)
	}
	if _, err := checkedName("box start", box); err != nil {
		return 0, err
	}
	if err := heldByOther(parts, leases, box); err != nil {
		return 0, err
	}
	for _, part := range parts {
		took, holder, err := takeLease(ctx, env, g, part, box)
		if err != nil {
			return 0, err
		}
		if !took {
			return 0, refuse("box start: box %s took the lease of part %s first; start no box on it", holder, part)
		}
	}
	first := batch[0]
	path, err := env.start(ctx, first.number(), repo, a.withBranch(box))
	if err != nil {
		for _, part := range parts {
			_ = env.releaseLease(ctx, g, part, box)
		}
		return 0, err
	}
	tip, err := env.boxTip(ctx, g, box)
	if err != nil {
		return 0, err
	}
	numbers := []int{first.number()}
	for _, p := range batch[1:] {
		if err := env.claimForBox(ctx, g, p.number(), box, tip); err != nil {
			return 0, err
		}
		numbers = append(numbers, p.number())
	}
	title, err := workerTitle(repo.Name(), first.title(), boxNumbers(numbers))
	if err != nil {
		return 0, err
	}
	place, checkout := "worktree", path
	if path == "" {
		place, checkout = "branch", box
	}
	scope := []any{}
	for _, p := range batch[1:] {
		scope = append(scope, O("item", webURL(p.item)))
	}
	fmt.Fprintf(env.Stdout, "Box %s holds the parts %s and claimed, in this order: %s\n", box, strings.Join(parts, ", "), issueList(batch))
	fmt.Fprintf(env.Stdout, "Launch worker: agent=worker issue=%s %s=%s title=%s\n", webURL(first.item), place, checkout, title)
	fields := O("issue", webURL(first.item), "repository", repo.Slug(), "place", place, "checkout", checkout,
		"report_to", a.Str("report-to"), "box", []any{O("branch", box)}, "scope", scope, "notes", []any{})
	if a.Str("report-to") == "" {
		fmt.Fprintf(env.Stdout, "Its prompt: work_tickets.py message write worker-prompt --fields-json '%s', with report_to the integrator session\n", Dumps(fields, false))
		return 0, nil
	}
	values := fields.Copy()
	values.Set("se", promptSE(env, place))
	prompt, err := interfaceMessage(env.SE, "worker-prompt", values)
	if err != nil {
		return 0, err
	}
	fmt.Fprintf(env.Stdout, "Its prompt:\n%s\n", prompt)
	return 0, nil
}

// promptSE is the SE root a worker prompt names: a cloud session's skill folder where it works on a
// branch, else this SE's root (the worker-prompt template's `se`).
func promptSE(env Env, place string) string {
	if place == "branch" {
		return "~/.claude/skills/se"
	}
	return resolvedPath(env.SE)
}

func issueList(batch []pulled) string {
	parts := make([]string, len(batch))
	for i, p := range batch {
		parts[i] = fmt.Sprintf("#%d %s", p.number(), p.title())
	}
	return strings.Join(parts, ", ")
}

// withBranch is the arguments a box start hands start for its first issue: the box's branch named.
func (a Args) withBranch(branch string) Args {
	b := a
	b.text = map[string]string{}
	for k, v := range a.text {
		b.text[k] = v
	}
	b.text["branch"] = branch
	return b
}

func runPull(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	answer, err := env.pull(ctx, repo, a.Str("box"))
	if err != nil {
		return 0, err
	}
	if a.On("json") {
		fmt.Fprintln(env.Stdout, answer.json())
	} else {
		fmt.Fprint(env.Stdout, answer.text())
	}
	return 0, nil
}

func runBoxEnd(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if err := env.Door.Usable(); err != nil {
		return 0, err
	}
	g := gitHub{env.Door, repo, ctx}
	leases, err := allLeases(g)
	if err != nil {
		return 0, err
	}
	parts := boxParts(leases, a.Str("box"))
	for _, part := range parts {
		if _, err := env.dropLease(ctx, g, leases[part]); err != nil {
			return 0, err
		}
	}
	if len(parts) == 0 {
		fmt.Fprintf(env.Stdout, "Box %s holds no lease\n", a.Str("box"))
	} else {
		fmt.Fprintf(env.Stdout, "Box %s ended: released the leases of %s\n", a.Str("box"), strings.Join(parts, ", "))
	}
	return 0, nil
}

func runBoxSweep(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if err := env.Door.Usable(); err != nil {
		return 0, err
	}
	g := gitHub{env.Door, repo, ctx}
	leases, err := allLeases(g)
	if err != nil {
		return 0, err
	}
	limit, err := claimTimeout(env.Root)
	if err != nil {
		return 0, err
	}
	freed, err := env.sweep(ctx, g, leases, limit)
	if err != nil {
		return 0, err
	}
	for _, f := range freed {
		fmt.Fprintln(env.Stdout, "Freed the lease of part "+f)
	}
	for _, part := range sortedLeaseParts(leases) {
		fmt.Fprintf(env.Stdout, "part %s: box %s, renewed %s ago\n", part, leases[part].box, hoursText(env.Now().Sub(leases[part].renewed)))
	}
	if len(freed) == 0 && len(leases) == 0 {
		fmt.Fprintln(env.Stdout, "No part is leased")
	}
	return 0, nil
}

// BoxVerb is the command line's door to the boxes: `se box start|end|sweep [arguments]`.
var BoxVerb = cli.Verb{
	Name:  "box",
	Args:  "{start,end,sweep} --worktree WORKTREE [arguments]",
	Doc:   "a box, one worker session on one or more parts: start takes the parts' leases and claims their ready issues for its one branch, end releases its leases, sweep frees those of ended or silent boxes",
	Lead:  true,
	Flags: declareStartWords,
	Exit:  "0 done, 1 refused or failed, 2 a usage error",
	Run: func(c *cli.Call) int {
		words := append(append([]string{}, heard...), c.Args()...)
		heard = nil
		command := "box " + c.Lead
		if _, ok := startSpecs[command]; !ok {
			fmt.Fprintf(c.Stderr, "%s box: the commands are %s; not %q\n", c.Name, strings.Join(BoxCommands, ", "), c.Lead)
			return 2
		}
		se, rest := seFlag(words)
		return RunStart(context.Background(), Env{SE: se, Stdout: c.Stdout, Stderr: c.Stderr}, command, rest)
	},
}

// QueueVerb is `se queue`: the ticket queue's commands (components/queue), and pull, a box's poll
// of the work queue, which this package answers.
var QueueVerb = func() cli.Verb {
	v := queue.Verb
	v.Args = strings.Replace(v.Args, "probe,close}", "probe,close,pull}", 1)
	v.Doc += "; pull, a box's poll of the work queue (`se queue pull --box <branch>`), claims the ready issues on the box's parts"
	inner, flags := v.Run, v.Flags
	v.Flags = func(fs *flag.FlagSet) {
		flags(fs)
		fs.String("box", "", "pull: the box, named by its one branch")
		fs.String("repo", "", "pull: [HOST/]OWNER/REPO")
		fs.String("se", "", "pull: SE's checkout")
	}
	v.Run = func(c *cli.Call) int {
		if c.Lead != "pull" {
			return inner(c)
		}
		words := []string{"--box", c.String("box")}
		if w := c.Flags.Lookup("worktree").Value.String(); w != "" {
			words = append(words, "--worktree", w)
		}
		if r := c.String("repo"); r != "" {
			words = append(words, "--repo", r)
		}
		if f := c.Flags.Lookup("json"); f != nil && f.Value.String() == "true" {
			words = append(words, "--json")
		}
		return RunStart(context.Background(), Env{SE: c.String("se"), Stdout: c.Stdout, Stderr: c.Stderr}, "pull", append(words, c.Args()...))
	}
	return v
}()
