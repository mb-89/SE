package publiccheck

import (
	"sort"
	"strings"
	"testing"
)

var githubAccount2 = []option{by("acct <1+acct" + at + noreply + ">"), committedBy("GitHub <noreply" + at + "github.com>")}

// landing is a strict project whose main holds a GitHub squash landing made after the branch
// `work` left it: main's first commit (main0), work's pushed tip (before) and the landing.
type landing struct {
	r                      *fakeRepo
	main0, before, landing string
}

func landed(t *testing.T) landing {
	r := owned(t, projectIdentity+fastForward)
	r.addRemote("origin", "")
	r.push("origin", "main")
	l := landing{r: r, main0: r.head}
	r.switchTo("work", "")
	r.commit(map[string]string{"a.txt": "a\n"}, "Add a")
	r.push("origin", "work")
	l.before = r.head
	r.switchTo("main", "")
	l.landing = r.commit(map[string]string{"l.txt": "l\n"}, "Integrate old-landing: a squash landing", githubAccount2...)
	r.push("origin", "main")
	r.refs["refs/remotes/origin/HEAD"] = r.head
	return l
}

// mergedWork is `work` merging main and adding one commit, pushed; it answers its tip.
func (l landing) mergedWork() string {
	l.r.switchTo("work", "")
	l.r.merge("main")
	l.r.commit(map[string]string{"b.txt": "b\n"}, "Add b")
	l.r.push("origin", "work")
	return l.r.head
}

func (l landing) pushRange(t *testing.T, before, after, branch string) string {
	t.Helper()
	found, err := PushRange(l.r.dir, l.r, before, after, branch, "main")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestAPushRangeLeavesOutWhatTheIntegrationBranchHoldsAndGatesItWhole(t *testing.T) {
	for _, c := range []struct {
		pushed   string
		known    bool
		expected string
	}{
		// A work branch leaves out what the integration branch holds, its old tip known or not.
		{"work", true, "{before}..{after} --not refs/remotes/origin/main"},
		{"work", false, "{after} --not refs/remotes/origin/main"},
		// The integration branch is gated whole, or on what no other branch holds.
		{"main", true, "{before}..{after}"},
		{"main", false, "{after} --not refs/remotes/origin/work"},
	} {
		l := landed(t)
		after, before := l.landing, l.main0
		if c.pushed == "work" {
			after, before = l.mergedWork(), l.before
		}
		old := before
		if !c.known {
			old = strings.Repeat("0", 40)
		}
		want := strings.NewReplacer("{before}", before, "{after}", after).Replace(c.expected)
		if got := l.pushRange(t, old, after, c.pushed); got != want {
			t.Errorf("%s (known %t): %s, want %s", c.pushed, c.known, got, want)
		}
	}
}

func TestAPushRangeTakesAnOldTipThisCloneLacksAsUnknown(t *testing.T) {
	for _, old := range []string{"", strings.Repeat("0", 40), strings.Repeat("1", 40)} {
		l := landed(t)
		after := l.mergedWork()
		if got := l.pushRange(t, old, after, "work"); got != after+" --not refs/remotes/origin/main" {
			t.Errorf("old tip %q: %s", old, got)
		}
	}
}

func TestAPushRangeWithoutTheIntegrationRef(t *testing.T) {
	l := landed(t)
	after := l.mergedWork()
	delete(l.r.refs, "refs/remotes/origin/main")
	if got := l.pushRange(t, l.before, after, "work"); got != l.before+".."+after {
		t.Errorf("known: %s", got)
	}
	if got := l.pushRange(t, "", after, "work"); got != after+" --not" {
		t.Errorf("unknown: %s", got)
	}
}

// foreignHits is the commits a run refuses a foreign identity of, each once.
func foreignHits(out string) []string {
	seen := map[string]bool{}
	var found []string
	for _, line := range matching(out, "foreign-identity") {
		if sha := strings.SplitN(line, " ", 3)[1]; !seen[sha] {
			seen[sha] = true
			found = append(found, sha)
		}
	}
	sort.Strings(found)
	return found
}

func TestAPushRangeGatesWholeWhereSETomlNamesAnotherBranch(t *testing.T) {
	l := landed(t)
	l.r.switchTo("work", "")
	l.r.commit(map[string]string{"se.toml": strings.Replace(projectIdentity, "[project]\n", "[project]\nintegration_branch = \"trunk\"\n", 1) +
		fastForward}, "Name trunk")
	l.r.merge("main")
	l.r.push("origin", "work")
	after := l.r.head
	if got := l.pushRange(t, l.before, after, "work"); got != l.before+".."+after {
		t.Fatalf("the range is %s", got)
	}
	out, code := l.r.run(Options{Rev: after, Push: l.before, HasPush: true, Branch: "work", DefaultBranch: "main"})
	expect(t, out, code, 1) // main's landing is gated again, and refused
	if got := foreignHits(out); len(got) != 1 || got[0] != short(l.landing) {
		t.Fatalf("the refused commits are %v:\n%s", got, out)
	}
}

func TestPushOptionsMissingOrClashingAreASetupError(t *testing.T) {
	push := Options{Rev: "HEAD", Push: "x", HasPush: true, Branch: "b", DefaultBranch: "main"}
	with := func(change func(o *Options)) Options {
		o := push
		change(&o)
		return o
	}
	for _, c := range []struct {
		options Options
		named   string
	}{
		{with(func(o *Options) { o.Rev = "" }), "--push needs --rev"},
		{with(func(o *Options) { o.Branch = "" }), "--push needs --branch"},
		{with(func(o *Options) { o.DefaultBranch = "" }), "--push needs --default-branch"},
		{with(func(o *Options) { o.Range = "HEAD" }), "--push and --range exclude each other"},
		{with(func(o *Options) { o.History = "HEAD" }), "--push and --history exclude each other"},
		{with(func(o *Options) { o.NoHistory = true }), "--push and --no-history exclude each other"},
		{Options{Rev: "HEAD", Branch: "b"}, "--branch needs --push"},
	} {
		r := newRepo(t)
		r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
		out, code := r.run(c.options)
		expect(t, out, code, 2, c.named)
	}
}
