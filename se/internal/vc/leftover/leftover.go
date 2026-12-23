// Package leftover decides what the branch cleanup does with each pushed branch (F22.f): it goes, it stays, or it holds
// work that nobody sees. It reads facts and writes lines. The step of .github/workflows/branch-cleanup.yml asks Git and
// GitHub for the facts, deletes the branches and shows the page.
package leftover

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Facts is what the step found, one line for each fact, its fields separated by tabs:
//
//	branch <name> <sha> <ahead> <tip> <same> <age>   ahead: its commits that main lacks; tip: 1 at main's tip;
//	                                                 same: 1 when a merge into main changes nothing
//	pull <number> <branch> <base> <issue>            an open pull request; "-": it names no issue
//	merged <sha>                                     the last commit of a pull request that was merged into main
//	issue <number> <word>                            an open issue, with the first word of its title
//	refused <name>                                   GitHub refused to delete this branch
type Facts struct {
	branches []branch
	pulls    []pull
	merged   map[string]bool
	issues   map[string]bool // the open issues, by number
	words    map[string]bool // the first words of their titles
	refused  map[string]bool
}

type branch struct {
	name, sha string
	ahead     int
	tip, same bool
	age       string
}

type pull struct {
	number              int
	branch, into, about string
}

// Read reads the facts. A line that is no fact is an error that names the line: a fact that is lost could delete work.
func Read(r io.Reader) (*Facts, error) {
	f := &Facts{merged: map[string]bool{}, issues: map[string]bool{}, words: map[string]bool{}, refused: map[string]bool{}}
	s := bufio.NewScanner(r)
	for n := 1; s.Scan(); n++ {
		if err := f.add(strings.Split(s.Text(), "\t")); err != nil {
			return nil, fmt.Errorf("line %d: %w: %q", n, err, s.Text())
		}
	}
	slices.SortFunc(f.branches, func(a, b branch) int { return cmp.Compare(a.name, b.name) })
	slices.SortFunc(f.pulls, func(a, b pull) int { return cmp.Compare(a.number, b.number) })
	return f, s.Err()
}

// add takes the fact of one line.
func (f *Facts) add(w []string) error {
	fields := map[string]int{"branch": 7, "pull": 5, "merged": 2, "issue": 3, "refused": 2}[w[0]]
	switch {
	case fields == 0:
		return errors.New("no such fact")
	case len(w) != fields || slices.Contains(w, ""):
		return fmt.Errorf("a %s has %d fields, none of them empty", w[0], fields)
	}
	switch w[0] {
	case "branch":
		ahead, err := strconv.Atoi(w[3])
		if err != nil {
			return err
		}
		for _, yes := range w[4:6] {
			if yes != "0" && yes != "1" {
				return errors.New("tip and same are 0 or 1")
			}
		}
		f.branches = append(f.branches, branch{w[1], w[2], ahead, w[4] == "1", w[5] == "1", w[6]})
	case "pull":
		n, err := strconv.Atoi(w[1])
		if err != nil {
			return err
		}
		f.pulls = append(f.pulls, pull{n, w[2], w[3], w[4]})
	case "merged":
		f.merged[w[1]] = true
	case "issue":
		f.issues[w[1]], f.words[w[2]] = true, true
	case "refused":
		f.refused[w[1]] = true
	}
	return nil
}

// act is what happens to a branch.
type act int

const (
	keep act = iota
	remove
	unseen
)

// judge gives what happens to b, and why it stays. The first rule that fits holds.
func (f *Facts) judge(b branch) (act, string) {
	own := count(b.ahead) + " not in main; last commit " + b.age
	switch {
	case slices.ContainsFunc(f.pulls, func(p pull) bool { return p.branch == b.name }):
		return keep, "open pull request"
	case slices.ContainsFunc(f.pulls, func(p pull) bool { return p.into == b.name }):
		return keep, "open pull request into it" // GitHub closes a pull request when the branch that it goes into goes
	case b.tip:
		return keep, "at main's tip" // a session may have just made it
	case b.ahead == 0, f.merged[b.sha]: // main holds its commits, or the merged pull request keeps them
		return remove, ""
	case b.same:
		return keep, "its content is in main, but no merged pull request keeps its " + count(b.ahead) + "; last commit " + b.age
	case f.asked(b.name):
		return keep, "open issue; " + own
	}
	return unseen, own
}

var (
	idForm    = regexp.MustCompile(`^[A-Z]+[0-9]+(\.[0-9]+)*$`)
	digitDash = regexp.MustCompile(`([0-9])-([0-9])`)
)

// asked says whether the name of a branch names an open issue. The flow calls a branch work/<first word of the title> or
// work/<number>; any name can hold the ID of the title in its words, as in claude/cp1-17-whole-cards.
func (f *Facts) asked(name string) bool {
	if w, ok := strings.CutPrefix(name, "work/"); ok && (f.words[w] || f.issues[w]) {
		return true
	}
	dotted := digitDash.ReplaceAllString(name, "$1.$2")
	dotted = digitDash.ReplaceAllString(dotted, "$1.$2") // 1-2-3: the first match takes the digit that the next one needs
	words := strings.FieldsFunc(dotted, func(r rune) bool { return strings.ContainsRune("/-_", r) })
	return slices.ContainsFunc(words, func(w string) bool {
		id := strings.ToUpper(w)
		return idForm.MatchString(id) && f.words[id]
	})
}

// orphans gives the open pull requests whose issue is closed.
func (f *Facts) orphans() []pull {
	return slices.DeleteFunc(slices.Clone(f.pulls), func(p pull) bool { return p.about == "-" || f.issues[p.about] })
}

// Plan gives what the step does: "delete <name> <sha>", "unseen <name>" and "orphan <number>", with tabs between the fields.
func (f *Facts) Plan() []string {
	var out []string
	for _, b := range f.branches {
		switch a, _ := f.judge(b); a {
		case remove:
			out = append(out, "delete\t"+b.name+"\t"+b.sha)
		case unseen:
			out = append(out, "unseen\t"+b.name)
		}
	}
	for _, p := range f.orphans() {
		out = append(out, "orphan\t"+strconv.Itoa(p.number))
	}
	return out
}

// Summary gives the page of the run in Markdown, the work that nobody sees first. repo is the address of the repository.
func (f *Facts) Summary(repo string) string {
	var lost, orphans, deleted, kept []string
	for _, b := range f.branches {
		a, why := f.judge(b)
		if a == remove && f.refused[b.name] {
			a, why = keep, "delete refused; it moved or is protected"
		}
		switch a {
		case unseen:
			lost = append(lost, b.name+" ("+why+")")
		case remove:
			deleted = append(deleted, b.name)
		case keep:
			kept = append(kept, b.name+" ("+why+")")
		}
	}
	for _, p := range f.orphans() {
		orphans = append(orphans, fmt.Sprintf("[#%d](%s/pull/%d) from %s, for issue [#%s](%s/issues/%s)",
			p.number, repo, p.number, p.branch, p.about, repo, p.about))
	}
	var s strings.Builder
	s.WriteString("## Branch cleanup\n")
	list := func(head string, rows []string) {
		fmt.Fprintf(&s, "\n**%s: %d**\n", head, len(rows))
		if len(rows) > 0 {
			s.WriteString("\n- " + strings.Join(rows, "\n- ") + "\n")
		}
	}
	list("Work without a pull request or an issue", lost)
	if len(lost) > 0 {
		s.WriteString("\nOpen a pull request for each, or run this cleanup by hand with the branch in `archive`.\n")
	}
	list("Open pull requests whose issue is closed", orphans)
	list("Deleted, the work is in main", deleted)
	list("Kept", kept)
	return s.String()
}

func count(n int) string {
	if n == 1 {
		return "1 commit"
	}
	return strconv.Itoa(n) + " commits"
}

// Main runs the call that args name on the facts of in, and gives the exit code: 1 when a line is no fact, 2 for no such call.
func Main(args []string, in io.Reader, out, errs io.Writer) int {
	plan := len(args) == 1 && args[0] == "plan"
	if !plan && (len(args) != 2 || args[0] != "summary") {
		_, _ = fmt.Fprintln(errs, "usage: plan | summary <address of the repository>; the facts come on standard input")
		return 2
	}
	f, err := Read(in)
	if err != nil {
		_, _ = fmt.Fprintln(errs, err)
		return 1
	}
	if !plan {
		_, _ = io.WriteString(out, f.Summary(args[1]))
		return 0
	}
	for _, l := range f.Plan() {
		_, _ = fmt.Fprintln(out, l)
	}
	return 0
}
