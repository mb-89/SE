package boundary

import (
	"go/ast"
	"go/token"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// readers are the functions of SE that ask Git for more than the newest commit, each with who starts it, how much it reads, and why
// it cannot do without. SE reads no history by itself: what it has to know it compares with the last push, or it lets Git search
// for a line. A new reader fails here. Before it gets a line, ask whether two states are enough.
func readers() map[string]string {
	const (
		steps  = "by itself, once for each new commit, and no file: that a step is done stands in a commit and nowhere else"
		push   = "se push: the commits that are not pushed"
		retro  = "se retro: it is about what was done"
		meet   = "the newest common commit alone, which git merge-base gives"
		search = "Git searches a line and gives only what it finds"
	)
	return map[string]string{
		"internal/checks/joinloss/lost.go LostInJoins Joins": push, "internal/checks/joinloss/lost.go LostInJoins Log": push + ", and only after a join that lost something",
		"internal/checks/joinloss/deletion.go LostByDeletion Log":    push + ", and only after a deletion that took something from somebody",
		"internal/checks/joinloss/lost.go Lost Meet":                 push + ": " + meet,
		"internal/checks/takes/handover.go PushTakes Carries":        push + ", at each way to push, and their newest 1,000",
		"internal/checks/check.go sinceCheckpoint WithTrailer":       "se check with no path; " + search,
		"internal/checks/worktree/lastpush.go LastPush Meet":         "by itself: " + meet,
		"internal/checks/worktree/lastpush.go LastPush Trailed":      "by itself, in a shallow clone alone that is cut after the last push: the commits of the branch that it has",
		"internal/checks/worktree/lastpush.go LastPush WithTrailer":  "by itself, on the dev branch of a project with no remote; " + search,
		"internal/checks/worktree/lastpush.go looksFrom WithTrailer": "by itself, before the first push of a new SE project; " + search,
		"internal/checks/looks/ripple.go at WithTrailer":             "by itself, while a look is open: the commits that are not pushed; " + search,
		"internal/sentinel/send.go pushes Outgoing":                  push + ", at a git push of an agent",
		"internal/land/send.go kept Outgoing":                        push,
		"internal/sentinel/gone.go unhookedDeletes Meet":             "a push of an agent that deletes a branch, past hooks of the repository: whether it is merged",
		"internal/sentinel/gone.go losses Lost":                      "a push of an agent that deletes a branch, and only when the branch is not merged: the commits that no other branch has",
		"internal/land/send.go unproven Trailed":                     push + " by an agent; " + search,
		"internal/land/send.go unproven Outgoing":                    push + " by an agent, and only when one of them has a yes that SE does not know",
		"internal/private/send.go Outgoing Outgoing":                 push,
		"internal/private/send.go Goes Outgoing":                     push,
		"internal/land/dev.go leave Meet":                            "se push: " + meet,
		"internal/land/dev.go merged WithTrailer":                    "se push, for the number of the push; " + search,
		"internal/land/tree.go holds Meet":                           "se push and se release: " + meet,
		"internal/land/version.go versionStart Log":                  push + ", and only with --bump",
		"internal/land/version.go versionStart Meet":                 "se push --bump: " + meet,
		"internal/land/due.go majorSince Search":                     "by itself, once for each new commit, from the last release on; " + search,
		"internal/land/confirm.go confirmed Trailed":                 "se release: the issue of the release",
		"internal/land/release.go toRelease Log":                     "se release: the release notes, and what the release would lack",
		"internal/learn/idle.go there LogSince":                      retro,
		"internal/learn/retro.go commitsSince LogSince":              retro,
		"internal/learn/retro.go overhaul LogSince":                  retro,
		"internal/learn/retro.go leftover Unpushed":                  retro,
		"internal/learn/retro.go RetroDue WithTrailer":               "by itself, once for each new commit: the newest pushes; " + search,
		"internal/learn/retro.go Blessed WithTrailer":                "by itself, while a blessed decision is not built; " + search,
		"internal/process/foreign/rules.go Read Newest":              "by itself, in a project without SE: the newest commits, a fixed number",
		"internal/app/handin.go issueID Trailed":                     "the end of a gate: which issues it had",
		"internal/state/session/decided.go decidedThis WithTrailer":  "se step done; " + search,
		"internal/state/late/review.go Base Trailed":                 "a gate: where it was last reviewed",
		"internal/state/session/dropped.go goneItems Trailed":        "the end of a step: what its output had before",
		"internal/vc/trail/behind.go Behind Log":                     "by itself, in the status: the commits of the last git fetch that are not here, none in a clone that is not behind; it counts them",
		"internal/state/session/status.go unpushed Meet":             "by itself: " + meet,
		"internal/process/steps.go GoesOn Trailed":                   steps,
		"internal/work/state/state.go Read Trailed":                  steps,
		"internal/work/module.go history Trailed":                    steps + "; the hub reads the new commits only",
		"internal/work/module.go handover Trailed":                   "a session start with a handover: the commits since it",
		"internal/work/recover.go lastChange Log":                    "a fault of the process: the newest commits, a fixed number",
		"internal/work/recover.go goodBefore Trailed":                "a fault of the process: the last good checkpoint",
		"internal/work/recover.go conflicts Trailed":                 "a conflict in the output of a step: its last good checkpoint",
		"internal/vc/gatepush.go GateFinding Unpushed":               "no program starts it",
		"internal/vc/resume.go newest WithTrailer":                   "no program starts it (#2580)",
		"internal/vc/resume.go Resume Log":                           "no program starts it (#2580): the commits since the last checkpoint",
		"internal/vc/serve.go read Log":                              "answers vc/read, which lastChange alone asks for a log",
		"internal/vc/serve.go read Trailed":                          "answers vc/read, which the work module asks for the steps",
	}
}

// The list holds each function that asks Git for the history, and none that does it no more.
// serves: Q21
func TestWhoReadsTheHistory(t *testing.T) {
	asks := map[string][2]int{ // each question of the door, with the least and the most arguments
		"Log": {1, 1}, "LogSince": {2, 2}, "Newest": {2, 2}, "Trailed": {2, 2}, "Search": {3, 3}, "WithTrailer": {4, 4},
		"Joins": {4, 4}, "Lost": {3, 3}, "Outgoing": {4, 6}, "Carries": {4, 4}, "Unpushed": {2, 2}, "Meet": {2, 2},
	}
	left := readers()
	err := walkGo(os.DirFS(module(t)), "the list of who reads the history", func(fset *token.FileSet, p string, f *ast.File) {
		if strings.HasPrefix(p, "internal/io/") || strings.HasPrefix(p, "internal/gate/") || strings.HasPrefix(p, "internal/testkit/") || strings.HasPrefix(p, "tests/") {
			return
		}
		for _, d := range f.Decls {
			ast.Inspect(d, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				s, ok := c.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if most, ok := asks[s.Sel.Name]; !ok || len(c.Args) < most[0] || len(c.Args) > most[1] {
					return true
				}
				if _, ok := s.X.(*ast.CallExpr); ok && s.Sel.Name == "Log" { // the line for the log on an answer: cli.Refuse(...).Log(...)
					return true
				}
				name := "a variable"
				if fn, ok := d.(*ast.FuncDecl); ok {
					name = fn.Name.Name
				}
				who := p + " " + name + " " + s.Sel.Name
				if _, ok := readers()[who]; !ok && !(s.Sel.Name == "Log" && name == "refuseRelease") {
					t.Errorf("%s: %s asks Git for more than the newest commit; expected: nobody new does; remedy: compare with the last push, or give it a line in readers() with its reason", fset.Position(c.Pos()), who)
				}
				delete(left, who)
				return true
			})
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, who := range slices.Sorted(maps.Keys(left)) {
		t.Errorf("%s asks no more: take its line out of readers()", who)
	}
}
