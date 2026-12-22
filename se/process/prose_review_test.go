package processfiles_test

import (
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve"
	processfiles "se/process"
)

const proseReview = "steps/prose-review/prose-review.cue"

// loadReviews loads the definition #ProseReview with the uses, and two steps that they can read.
func loadReviews(t *testing.T, uses string) (map[string]process.Use, []msg.Finding) {
	t.Helper()
	def, err := fs.ReadFile(processfiles.Full, proseReview)
	if err != nil {
		t.Fatal(err)
	}
	m, fds := process.Load(fstest.MapFS{proseReview: {Data: def}, "uses.cue": {Data: []byte(`package model
uses: {
	"build": #Step & {owns: ["src/"]}
	"merge": #Step & {owns: ["merge/"]}
	` + uses + `
}
`)}})
	out := map[string]process.Use{}
	for _, u := range m.Uses() {
		out[u.ID] = u
	}
	return out, fds
}

// PR-1: a use for chapter 7 gives the step Prose review: its inputs, its folder, its tag and every row of the model.
func TestProseReviewResolves(t *testing.T) {
	uses, fds := loadReviews(t, `"p": #ProseReview & {with: {chapter: 7, reads: ["build", "merge"]}}`)
	if len(fds) != 0 {
		t.Fatalf("findings: %v", fds)
	}
	u := uses["p"]
	if u.Name != "Prose review" || u.Kind != "step" || !reflect.DeepEqual(u.Inputs, []string{"build", "merge"}) ||
		!reflect.DeepEqual(u.Owns, []string{"ch7/prose-review/"}) || !slices.Contains(u.Tags, "prose-review") {
		t.Errorf("the use is %+v", u)
	}
	for _, row := range []string{"suppliers", "inputs", "process", "outputs", "customers", "enablers", "why"} {
		if len(u.Model.Rows()[row]) == 0 {
			t.Errorf("the step model has no row %s", row)
		}
	}
}

// PR-2: two chapters use one definition, each with its own folder.
func TestDefinedOncePerChapter(t *testing.T) {
	uses, fds := loadReviews(t, `"p7": #ProseReview & {with: {chapter: 7, reads: ["build"]}}
	"p8": #ProseReview & {with: {chapter: 8, reads: ["merge"]}}`)
	if len(fds) != 0 {
		t.Fatalf("findings: %v", fds)
	}
	a, b := uses["p7"], uses["p8"]
	if a.DefHash == "" || a.DefHash != b.DefHash || reflect.DeepEqual(a.Owns, b.Owns) {
		t.Errorf("chapter 7: %s %v; chapter 8: %s %v", a.DefHash, a.Owns, b.DefHash, b.Owns)
	}
}

// PR-3: a review that reads nothing is a fault of the process model.
func TestReadsRequired(t *testing.T) {
	for _, with := range []string{`{chapter: 7}`, `{chapter: 7, reads: []}`} {
		if _, fds := loadReviews(t, `"p": #ProseReview & {with: `+with+`}`); len(fds) == 0 || !strings.HasPrefix(fds[0].Rule, "process.") {
			t.Errorf("%s gives the findings %v; want one of the process model", with, fds)
		}
	}
}

// F32: the full process runs the review at the end of the implementation, before the gate preparation of chapter 7.
func TestChapter7HasProseReview(t *testing.T) {
	m, fds := process.Installed(process.Full)
	if len(fds) != 0 {
		t.Fatalf("findings: %v", fds)
	}
	uses := m.Uses()
	i := slices.IndexFunc(uses, func(u process.Use) bool { return u.Step == "ProseReview" })
	if i < 0 {
		t.Fatal("no chapter uses #ProseReview")
	}
	if u := uses[i]; u.Chapter != 7 || !reflect.DeepEqual(u.Inputs, []string{"7.2", "7.3"}) {
		t.Errorf("the review is %+v", u)
	}
	if next := uses[i+1]; next.ID != "7.5" || !slices.Contains(next.Inputs, uses[i].ID) {
		t.Errorf("after the review comes %s with the inputs %v; want the gate preparation 7.5", next.ID, next.Inputs)
	}
}

// PR-4: the prompt of the reviewer names each rule of F32 and reads the levels in force.
func TestAgentCoversEachRule(t *testing.T) {
	b, err := os.ReadFile("../internal/process/agents/se-prose-review.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for i, id := range []string{"bluf", "once", "ste", "shape", "reader", "baseball", "foreshadow"} {
		if want := fmt.Sprintf("F32.%c, `prose.%s`", 'a'+i, id); !strings.Contains(text, want) {
			t.Errorf("the prompt does not name %s", want)
		}
	}
	if !strings.Contains(text, "se cfg get 'finding.prose.*'") || strings.Contains(text, "doc-003") {
		t.Error("the prompt reads the level of another rule than finding.prose.*")
	}
}

// PR-5: each rule that only the reviewer judges has its help entry; the two that a project may change have a level.
func TestJudgedRulesRegistered(t *testing.T) {
	fsys, _ := resolve.Builtin()
	b, err := fs.ReadFile(fsys, "internal/checks/module.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m, err := resolve.Parse("checks.yaml", b)
	if err != nil {
		t.Fatal(err)
	}
	for id, level := range map[string]bool{"bluf": false, "ste": true, "shape": false, "reader": false, "baseball": true} {
		if !slices.ContainsFunc(m.Help, func(e resolve.Entry) bool { return e.Topic == "prose."+id && e.Kind == "rule" }) {
			t.Errorf("no help entry of kind rule for prose.%s", id)
		}
		i := slices.IndexFunc(m.Parameters, func(p resolve.Parameter) bool { return p.Key == "finding.prose."+id })
		if (i >= 0) != level || level && m.Parameters[i].Default() != "warn" {
			t.Errorf("finding.prose.%s: a setting %v; want %v, with the default warn", id, i >= 0, level)
		}
	}
}
