package checks

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
)

// ruleCost is what one rule cost in one check of the whole tree, and what it found.
type ruleCost struct {
	rule         string
	files, found int
	took         time.Duration
}

// costs counts the time of each rule. A run that nobody asked for the cost of has none, and reads no clock.
type costs struct {
	clock sio.Clock
	of    map[string]*ruleCost
}

// timed gives what find gives, and counts its time for the rule on one file.
func (c *costs) timed(rule string, find func() []Finding) []Finding {
	if c == nil {
		return find()
	}
	start := c.clock.Now()
	fs := find()
	r := c.of[rule]
	if r == nil {
		r = &ruleCost{rule: rule}
		c.of[rule] = r
	}
	r.took += c.clock.Now().Sub(start)
	r.files++
	r.found += len(fs)
	return fs
}

// The work of a check that is no rule's own.
const (
	readsFiles = "reads the files and asks the index"
	looksAgain = "what to look at again"
)

// proseGroup names the prose rules together: they read a text in one go.
func proseGroup() string { return strings.Join(proseRules(), " ") }

// Costs is `se check --cost`: it checks the whole tree in this process, keeps nothing, and gives the time of each rule
// with what it found, the dearest first. With the refusals and overrides of the retro it says whether a rule earns its keep.
func Costs(x sio.IO) cli.Answer {
	ps, err := Tree(x.VCS)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the files to check ("+gitwords.Line(err)+")", "se check --cost")
	}
	t := newRun(x)
	t.costs = &costs{clock: x.Clock, of: map[string]*ruleCost{}}
	start := x.Clock.Now()
	t.costs.timed(readsFiles, func() []Finding { t.gather(ps); return nil })
	chat := x.Harness.Caller(x.Env).Chat
	for _, p := range ps {
		if _, err := t.check(chat, p, true); err != nil {
			return cli.Fail(errid.ChecksFailed, "cannot check "+p+" ("+err.Error()+")", "se check "+p)
		}
	}
	t.costs.timed(looksAgain, func() []Finding {
		var res Result
		_, err = t.looked(chat, &res)
		return res.Found
	})
	if err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot tell what to look at again ("+err.Error()+")", "se check --trace")
	}
	return cli.Result(t.costs.table(len(ps), x.Clock.Now().Sub(start)))
}

// table gives a line for each rule, the dearest first: its time, its share, the files that it read and its findings.
func (c *costs) table(files int, all time.Duration) string {
	var rs []*ruleCost
	for _, r := range c.of {
		rs = append(rs, r)
	}
	slices.SortFunc(rs, func(a, b *ruleCost) int {
		if a.took != b.took {
			return int(b.took - a.took)
		}
		return strings.Compare(a.rule, b.rule)
	})
	names := map[string]string{}
	for _, e := range register.Rules() {
		names[e.ID.String()] = e.Name
	}
	lines := []string{fmt.Sprintf("a check of %d files took %d ms; nothing was kept", files, all.Milliseconds())}
	for _, r := range rs {
		name := r.rule
		if n := names[name]; n != "" {
			name += " " + n
		}
		lines = append(lines, fmt.Sprintf("%6d ms %3.0f %%  %5d files %4d found  %s", r.took.Milliseconds(),
			100*float64(r.took)/float64(max(all, 1)), r.files, r.found, name))
	}
	return strings.Join(lines, "\n")
}

// proseRules are the prose rules that a tool decides (se/internal/prose), each with its own level.
func proseRules() []string {
	return []string{string(errid.ProseSentence), string(errid.ProseWords), string(errid.ProseTable), string(errid.ReportAnswer)}
}
