package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kern/v4/cli"
	"kern/v4/components/github"
	"kern/v4/components/github/githubtest"
	"kern/v4/git"
	"kern/v4/git/gitfake"
	"kern/v4/index"
	"kern/v4/kerntest"
	"se/components/origin"
	"se/components/template"
)

// The names SE's components share are checked against their writers (the
// Expectations section of kern's docs/tests.md, kerntest.CheckShared): over
// the checkout's root wiring.toml, each reader states what it relies on of
// every name it reads and every request it sends, in
// components/<component>/expect.toml, and each writer's own module meets it.
// The readers and the shared names come from the wiring and the components'
// declarations, never a list here.

// seRoot is SE's checkout, three folders above this package.
var seRoot = filepath.Join("..", "..", "..")

// branchGiven is the precondition SE's origin module sets up for the readers
// of origin's names: a checkout whose origin is owner/repo, the placeholder
// kern's GitHub module reads too, holding main committed at githubtest.Read.
const branchGiven = "origin is owner/repo with a branch main"

// rawGiven is the precondition SE's template module sets up for the readers
// of its fill: a checkout whose template work has no required field, so its
// fill from the raw input alone passes.
const rawGiven = "the template work fills from its raw input alone"

// rawWork is that template, the least the engine fills.
const rawWork = `---
name: work
version: 1.0.0
kind: document
tags: ["test"]
reader: owner
says: A work item, its note optional.
applies:
  actions: ["issue.create", "comment.create"]
fields:
  - name: note
    kind: text
---

## Note

<!-- note: Anything worth noting. -->
`

// sharedWiring answers SE's root wiring and every component it names: those
// the `se` binary carries (index.Registered), and each declared by its
// component.toml under components/, as the core reads them (host.Catalog).
func sharedWiring(t *testing.T) (index.Wiring, []*index.Component) {
	t.Helper()
	w, err := cli.Wiring(seRoot)
	if err != nil {
		t.Fatal(err)
	}
	comps := index.Registered()
	have := map[string]bool{}
	for _, c := range comps {
		have[c.Name()] = true
	}
	for _, in := range w.Instances {
		if have[in.Component] {
			continue
		}
		c, err := index.ReadDeclaration(filepath.Join(seRoot, "components", in.Component, index.DeclarationFile))
		if err != nil {
			t.Fatal(err)
		}
		comps, have[in.Component] = append(comps, c), true
	}
	return w, comps
}

// seComponent says whether component is SE's own: it has its folder under
// SE's components/. The others are kern's, whose expectations kern states.
func seComponent(component string) bool {
	info, err := os.Stat(filepath.Join(seRoot, "components", component))
	return err == nil && info.IsDir()
}

// sharedModules answers each component of the wiring as the pool meets it:
// SE's with the expectation file beside it, where it keeps one; kern's
// GitHub component as kern's githubtest exports it; and the writers' setups
// for what their readers' givens name.
func sharedModules(t *testing.T, comps []*index.Component) []kerntest.Module {
	t.Helper()
	var mods []kerntest.Module
	for _, c := range comps {
		m := kerntest.Module{Component: c}
		if file := filepath.Join(seRoot, "components", c.Name(), "expect.toml"); seComponent(c.Name()) {
			if _, err := os.Stat(file); err == nil {
				m.File = file
			}
		}
		switch c.Name() {
		case github.Name:
			m = githubtest.Module(t)
		case origin.Name:
			m.Starts = map[string]kerntest.Setup{branchGiven: originWithMain(t, true)}
		case template.Name:
			m.Starts = map[string]kerntest.Setup{rawGiven: workFromRaw(t)}
		}
		mods = append(mods, m)
	}
	return mods
}

// originWithMain starts origin over a checkout on kern's git door's fake
// whose origin is https://example.com/owner/repo.git, holding main where
// withMain is set, and nothing where it is not.
func originWithMain(t *testing.T, withMain bool) kerntest.Setup {
	return func(f *kerntest.Fake) error {
		dir := t.TempDir()
		when := githubtest.Read.Format("2006-01-02T15:04:05Z")
		env := []string{"GIT_COMMITTER_DATE=" + when, "GIT_AUTHOR_DATE=" + when,
			"GIT_AUTHOR_NAME=alice", "GIT_AUTHOR_EMAIL=alice@example.com", "GIT_COMMITTER_NAME=alice", "GIT_COMMITTER_EMAIL=alice@example.com"}
		steps := [][]string{{"init", "-q"}, {"config", "remote.origin.url", "https://example.com/owner/repo.git"}}
		if withMain {
			steps = append(steps, []string{"commit", "-q", "--allow-empty", "-m", "one"}, []string{"update-ref", "refs/remotes/origin/main", "HEAD"})
		}
		for _, args := range steps {
			if _, err := git.RunEnv(context.Background(), dir, env, args...); err != nil {
				return err
			}
		}
		if err := f.Config("dir", dir); err != nil {
			return err
		}
		return f.Start(origin.Name)
	}
}

// workFromRaw starts the template component over a checkout of its own
// whose templates/ holds rawWork alone.
func workFromRaw(t *testing.T) kerntest.Setup {
	return func(f *kerntest.Fake) error {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "templates"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, "templates", "work.md"), []byte(rawWork), 0o644); err != nil {
			return err
		}
		if err := f.Config("root", root); err != nil {
			return err
		}
		return f.Start(template.Name)
	}
}

// checkShared runs kerntest.CheckShared over SE's wiring and answers what it
// refuses of SE's components: each refusal of a name a kern component reads,
// which kern's own expectation file states, is left to kern's repository.
// It fails the test where kern's readers are pooled whole, so the filter goes
// once kern states them.
func checkShared(t *testing.T, w index.Wiring, comps []*index.Component, mods []kerntest.Module) error {
	t.Helper()
	shared, err := kerntest.SharedNames(w, comps...)
	if err != nil {
		t.Fatal(err)
	}
	kerns := map[string]bool{}
	for _, s := range shared {
		if !seComponent(s.ReaderComponent) {
			kerns["unpooled: "+s.String()+", and "] = true
		}
	}
	var kept []error
	left := map[string]bool{}
	gapped := map[string]bool{}
	for _, e := range leaves(kerntest.CheckShared(w, mods...)) {
		if gap := kernGap(e.Error()); gap != "" {
			gapped[gap] = true
			continue
		}
		prefix := ""
		for p := range kerns {
			if strings.HasPrefix(e.Error(), p) {
				prefix = p
			}
		}
		if prefix == "" {
			kept = append(kept, e)
		}
		left[prefix] = true
	}
	for p := range kerns {
		if !left[p] {
			t.Errorf("kern now pools %q: CheckShared's answer stands whole, so drop checkShared's filter of kern's readers", strings.TrimSuffix(strings.TrimPrefix(p, "unpooled: "), ", and "))
		}
	}
	for _, gap := range kernGaps {
		if !gapped[gap] {
			t.Errorf("kern now meets %q: drop it from kernGaps, so the check holds it", gap)
		}
	}
	return errors.Join(kept...)
}

// kernGaps are the names of kern's GitHub component that SE reads and kern's own module cannot meet
// yet: it claims no name github.open-lists, and its githubtest answers no open-list, so neither the
// work queue's and the fleet's reads of the open lists nor work-root's ask of them can be met here.
// kern's repository owns the fix (a claim of the family and a fake answer of the verb); the check
// leaves each refusal naming one to it, and fails once kern meets it, so the gap closes here too.
var kernGaps = []string{`"github.open-lists"`, `"github.open-list"`}

// kernGap is the gap of kernGaps a refusal names, "" for none.
func kernGap(refusal string) string {
	for _, gap := range kernGaps {
		if strings.Contains(refusal, gap) {
			return gap
		}
	}
	return ""
}

// leaves answers the errors err joins, each one of its own.
func leaves(err error) []error {
	if err == nil {
		return nil
	}
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		var out []error
		for _, e := range j.Unwrap() {
			out = append(out, leaves(e)...)
		}
		return out
	}
	return []error{err}
}

// Every name SE's components read is pooled and met by its writer.
func TestEveryNameSEsComponentsReadIsMetByItsWriter(t *testing.T) {
	t.Cleanup(git.Use(gitfake.New()))
	w, comps := sharedWiring(t)
	if err := checkShared(t, w, comps, sharedModules(t, comps)); err != nil {
		t.Fatal(err)
	}
	// Each SE component the wiring has read a shared name keeps its expectation file.
	shared, _ := kerntest.SharedNames(w, comps...)
	for _, s := range shared {
		if _, err := os.Stat(filepath.Join(seRoot, "components", s.ReaderComponent, "expect.toml")); seComponent(s.ReaderComponent) && err != nil {
			t.Errorf("%s: components/%s keeps no expect.toml", s, s.ReaderComponent)
		}
	}
}

// The acceptance: a writer whose output no longer meets a reader's
// expectation fails SE's check, naming the name and the reader's file.
func TestAWriterThatNoLongerMeetsAReadersExpectationFailsTheCheck(t *testing.T) {
	t.Cleanup(git.Use(gitfake.New()))
	// The origin it breaks on purpose leaves every reader's expectation of origin's branches
	// unmet; one the integration branch does not hold yet would read as pending, so the run's
	// report of pending expectations hears nothing of this case.
	t.Setenv(kerntest.ReportVariable, "")
	w, comps := sharedWiring(t)
	mods := sharedModules(t, comps)
	for i := range mods {
		if mods[i].Component.Name() == origin.Name {
			mods[i].Starts = map[string]kerntest.Setup{branchGiven: originWithMain(t, false)} // origin holds no branch
		}
	}
	file := filepath.Join(seRoot, "components", "fleet", "expect.toml")
	x, err := kerntest.ReadExpectations(file)
	if err != nil {
		t.Fatal(err)
	}
	var branches kerntest.Expectation
	for _, e := range x.Expect {
		if e.Name == "origin.branches" {
			branches = e
		}
	}
	err = checkShared(t, w, comps, mods)
	want := `unmet: name "origin.branches": origin does not meet ` + branches.String() + ` of ` + file
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("the check answered %v, want %q", err, want)
	}
}

// A reader that states nothing of a name the wiring has it read fails SE's
// check, naming the wire.
func TestAReaderThatStatesNothingOfASharedNameFailsTheCheck(t *testing.T) {
	t.Cleanup(git.Use(gitfake.New()))
	w, comps := sharedWiring(t)
	mods := sharedModules(t, comps)
	for i := range mods {
		if mods[i].Component.Name() == "retro-due" {
			mods[i].File = ""
		}
	}
	err := checkShared(t, w, comps, mods)
	want := `unpooled: retro-due.tracker reads origin/tracker, which origin.tracker writes, and retro-due, with no expectation file, states no expectation on its port tracker`
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("the check answered %v, want %q", err, want)
	}
}
