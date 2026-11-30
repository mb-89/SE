// se:template se/go-package 1.0.0

package delivery_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kern/v4/git"
	"se/components/delivery"
)

// repoCase is a repository on the git sim in its own folder, its identity set, a home of its own.
type repoCase struct {
	t    *testing.T
	sim  *gitSim
	root string
	repo *simRepo
}

func newRepoCase(t *testing.T) *repoCase {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	sim := newGitSim(t)
	base := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(base); err == nil {
		base = resolved
	}
	root := filepath.Join(base, "repo")
	r := sim.repo(root, false)
	r.config["user.name"], r.config["user.email"] = "Guard test", "guard-test@example.invalid"
	return &repoCase{t: t, sim: sim, root: root, repo: r}
}

func (c *repoCase) commit(files map[string]string) string {
	return c.sim.commitFiles(c.repo, "change", files)
}

func (c *repoCase) branch(name string) {
	c.repo.refs["refs/heads/"+name] = c.repo.headCommit()
	c.repo.head = name
}

func (c *repoCase) checkout(name string) {
	from := c.repo.headCommit()
	c.repo.head = name
	c.sim.write(c.repo, from, c.repo.headCommit())
}

// authoredCase is a repository whose authored content is docs/**/*.md, with docs/guide.md holding
// guide committed on main, checked out on the new branch.
func authoredCase(t *testing.T, branch, guide string) *repoCase {
	c := newRepoCase(t)
	c.commit(map[string]string{"se.toml": "[project]\nauthored_content = [\"docs/**/*.md\"]\n", "docs/guide.md": guide})
	c.branch(branch)
	return c
}

func removedReport(lines ...string) string {
	var b strings.Builder
	b.WriteString("<!-- se:field-report -->\n## Removed behaviour, deleted or weakened tests, and authored prose\n\n")
	if len(lines) == 0 {
		b.WriteString("None\n")
	}
	for _, line := range lines {
		b.WriteString("- " + line + "\n")
	}
	b.WriteString("<!-- se:field-report:end -->\n")
	return b.String()
}

// guardRun runs the command `guard` on branch with report as the description.
func (c *repoCase) guardRun(branch, report string) (int, string, string) {
	file := filepath.Join(c.t.TempDir(), "field-report.md")
	write(c.t, file, report)
	return run(c.t, "guard", "--branch", branch, "--pr-description", file, "--worktree", c.root)
}

func (c *repoCase) deleted(branch string) []string {
	c.t.Helper()
	found, err := delivery.DeletedAuthoredSentences(c.root, branch)
	if err != nil {
		c.t.Fatal(err)
	}
	return found
}

func TestGuardReportsRemovedTestsUntilFieldReportNamesThem(t *testing.T) {
	c := newRepoCase(t)
	c.commit(map[string]string{
		"test_example.py": "def test_removed_python():\n    pass\n\ndef test_kept_python():\n    pass\n",
		"example.test.js": "it(\"removed JavaScript\", () => {});\ntest(\"kept JavaScript\", () => {});\n",
	})
	c.branch("remove-tests")
	c.commit(map[string]string{"test_example.py": "def test_kept_python():\n    pass\n", "example.test.js": "test(\"kept JavaScript\", () => {});\n"})
	code, _, errs := c.guardRun("remove-tests", removedReport())
	if code != 1 || !strings.Contains(errs, "test_removed_python") || !strings.Contains(errs, "removed JavaScript") {
		t.Fatalf("the guard exits %d: %s", code, errs)
	}
	code, out, errs := c.guardRun("remove-tests", removedReport("`test_removed_python`: user approved its removal.", "\"removed JavaScript\": user approved its removal."))
	if code != 0 || !strings.Contains(out, "Field report names removed protected content: test_removed_python") || !strings.Contains(out, "removed JavaScript") {
		t.Fatalf("the guard exits %d: %s%s", code, out, errs)
	}
}

// The guard compares the branch with origin's integration branch as sync fetched it, so a test the
// integration branch removed is no removal of the branch's.
func TestGuardComparesAgainstTheFetchedRemoteIntegrationBranch(t *testing.T) {
	upstream := newRepoCase(t)
	upstream.commit(map[string]string{"test_example.py": "def test_removed_upstream():\n    pass\n"})
	clone := upstream.sim.clone(upstream.root, filepath.Join(t.TempDir(), "clone"))
	upstream.commit(map[string]string{"test_example.py": "\x00delete"})
	c := &repoCase{t: t, sim: upstream.sim, root: clone.dir, repo: clone}
	if _, _, err := run(t, "identity", "--worktree", c.root); err != "" {
		t.Fatal(err)
	}
	if _, err := gitIn(c, "fetch", "-q", "origin"); err != nil {
		t.Fatal(err)
	}
	if _, err := gitIn(c, "checkout", "-q", "-b", "feature", "origin/main"); err != nil {
		t.Fatal(err)
	}
	code, out, errs := c.guardRun("feature", removedReport())
	if code != 0 || out != "No removed protected content found.\n" {
		t.Fatalf("the guard exits %d: %s%s", code, out, errs)
	}
}

func gitIn(c *repoCase, args ...string) (string, error) {
	return c.sim.Run(context.Background(), gitCommand(c.root, args))
}

// The guard reads a branch the clone only fetched (an integrator's cloud clone), and where neither
// the branch nor origin's is there, names the fetch rather than git's bare error.
func TestGuardReadsABranchTheCloneOnlyFetchedAndNamesTheFetchOtherwise(t *testing.T) {
	upstream := newRepoCase(t)
	upstream.commit(map[string]string{"test_example.py": "def test_removed_on_feature():\n    pass\n"})
	upstream.branch("feature")
	upstream.commit(map[string]string{"test_example.py": "\x00delete"})
	upstream.checkout("main")
	clone := upstream.sim.clone(upstream.root, filepath.Join(t.TempDir(), "clone"))
	c := &repoCase{t: t, sim: upstream.sim, root: clone.dir, repo: clone}
	code, _, errs := c.guardRun("feature", removedReport())
	if code != 1 || !strings.Contains(errs, "test_removed_on_feature") || strings.Contains(errs, "ambiguous argument") {
		t.Fatalf("the guard of origin/feature exits %d: %s", code, errs)
	}
	code, _, errs = c.guardRun("other", removedReport())
	if code != 1 || !strings.Contains(errs, "Cannot find branch other") || !strings.Contains(errs, "fetch origin other") {
		t.Fatalf("the guard of a missing branch exits %d: %s", code, errs)
	}
}

func TestGuardReportsRemovedAuthoredSentencesUntilFieldReportNamesThem(t *testing.T) {
	c := authoredCase(t, "remove-prose", "This sentence is removed.\nThis sentence is moved.\nThis sentence is retained.\n")
	c.commit(map[string]string{"docs/guide.md": "This sentence is retained.\n", "docs/moved.md": "This sentence is moved.\n"})
	code, _, errs := c.guardRun("remove-prose", removedReport())
	if code != 1 || !strings.Contains(errs, "docs/guide.md: This sentence is removed.") || strings.Contains(errs, "This sentence is moved.") {
		t.Fatalf("the guard exits %d: %s", code, errs)
	}
	code, out, errs := c.guardRun("remove-prose", removedReport("`docs/guide.md: This sentence is removed.`"))
	if code != 0 || !strings.Contains(out, "docs/guide.md: This sentence is removed.") {
		t.Fatalf("the guard exits %d: %s%s", code, out, errs)
	}
}

func TestGuardKeepsRemovedAuthoredSentenceThatRemainsInAnUnchangedFile(t *testing.T) {
	c := authoredCase(t, "remove-duplicate", "This sentence remains elsewhere.\n")
	c.checkout("main")
	c.commit(map[string]string{"docs/reference.md": "This sentence remains elsewhere.\n"})
	c.checkout("remove-duplicate")
	c.repo.refs["refs/heads/remove-duplicate"] = c.repo.refs["refs/heads/main"]
	c.commit(map[string]string{"docs/guide.md": ""})
	if got := c.deleted("remove-duplicate"); len(got) != 0 {
		t.Fatalf("the guard names %v", got)
	}
}

// A branch that forked before main gained a sentence, and edits the same file, deletes nothing: the
// guard compares it with its merge base, not with main's tip.
func TestGuardReadsABranchBehindMainFromItsMergeBase(t *testing.T) {
	c := authoredCase(t, "behind-main", "This sentence stays.\n")
	c.commit(map[string]string{"docs/guide.md": "This sentence stays.\nThe branch adds this one.\n"})
	c.checkout("main")
	c.commit(map[string]string{"docs/guide.md": "This sentence stays.\nMain landed this one since.\n"})
	if got := c.deleted("behind-main"); len(got) != 0 {
		t.Fatalf("the guard names %v", got)
	}
}

func TestGuardKeepsDotsInProtectedContentWhole(t *testing.T) {
	c := authoredCase(t, "remove-protected-content", "Deleting `pyproject.toml` keeps this sentence whole.\n"+
		"Visit https://example.com/path.name before removal.\n\n```powershell\nuv run python scripts/work_tickets.py\n```\n"+
		"The fenced block stays with this sentence.\n")
	c.commit(map[string]string{"docs/guide.md": ""})
	want := []string{
		"docs/guide.md: Deleting `pyproject.toml` keeps this sentence whole.",
		"docs/guide.md: Visit https://example.com/path.name before removal.",
		"docs/guide.md: ```powershell uv run python scripts/work_tickets.py ```",
		"docs/guide.md: The fenced block stays with this sentence.",
	}
	if got := c.deleted("remove-protected-content"); !reflect.DeepEqual(got, want) {
		t.Fatalf("the guard names\n%q\nwant\n%q", got, want)
	}
}

const obs627Guide = "Run the check before landing.\n\n```sh\nuv run python scripts/work_tickets.py guard\n```\n\n## Landing\n\nThe integrator lands it.\n"
const obs627Inserted = "A paragraph between the block and the heading. It has two sentences.\n\n"

// obs#627: a paragraph inserted between a fenced block and a heading removes nothing; the same
// paragraph taken out again is reported alone.
func TestGuardReportsOnlyTheParagraphChangedBetweenTwoUnchangedBlocks(t *testing.T) {
	inserted := strings.Replace(obs627Guide, "## Landing", obs627Inserted+"## Landing", 1)
	for _, c := range []struct {
		base, branch string
		removed      []string
	}{
		{obs627Guide, inserted, nil},
		{inserted, obs627Guide, []string{"docs/guide.md: A paragraph between the block and the heading.", "docs/guide.md: It has two sentences."}},
	} {
		r := authoredCase(t, "change-paragraph", c.base)
		r.commit(map[string]string{"docs/guide.md": c.branch})
		if got := r.deleted("change-paragraph"); !reflect.DeepEqual(got, c.removed) {
			t.Fatalf("the guard names %q, want %q", got, c.removed)
		}
	}
}

func TestAuthoredSentencesEndAtFencesHeadingsAndBlockIds(t *testing.T) {
	text := "Before the fence has no dot\n~~~text\na. b\n~~~\nAfter the fence\n# A heading. With a dot\nUnder the heading\n^block-id-1\nAfter the block id.\n"
	want := []string{"Before the fence has no dot", "~~~text a. b ~~~", "After the fence", "# A heading. With a dot", "Under the heading", "^block-id-1", "After the block id."}
	if got := delivery.AuthoredSentences(text); !reflect.DeepEqual(got, want) {
		t.Fatalf("the sentences are %q", got)
	}
}

func TestAuthoredSentencesSplitOnlyWhereASentenceEnds(t *testing.T) {
	for text, want := range map[string][]string{
		"Each role follows its agent file (.github/agents/worker.agent.md) and the work model.": {"Each role follows its agent file (.github/agents/worker.agent.md) and the work model."},
		"See [the work model](../skills/work-model/SKILL.md#tests) for the rules.":              {"See [the work model](../skills/work-model/SKILL.md#tests) for the rules."},
		"SE v5.3.0 reads se.toml at start.":                                                     {"SE v5.3.0 reads se.toml at start."},
		"The first sentence ends here. (The second one ends in brackets.) A third! A `x? y` fourth?": {
			"The first sentence ends here.", "(The second one ends in brackets.)", "A third!", "A `x? y` fourth?"},
	} {
		if got := delivery.AuthoredSentences(text); !reflect.DeepEqual(got, want) {
			t.Fatalf("%q splits as %q", text, got)
		}
	}
}

func TestGuardAcceptsTheWholeSentenceWithAPathQuotedAcrossLines(t *testing.T) {
	sentence := "Each role follows its agent file (.github/agents/worker.agent.md) and the work model."
	c := authoredCase(t, "remove-path-sentence", sentence+"\nThis sentence stays.\n")
	c.commit(map[string]string{"docs/guide.md": "This sentence stays.\n"})
	if got := c.deleted("remove-path-sentence"); !reflect.DeepEqual(got, []string{"docs/guide.md: " + sentence}) {
		t.Fatalf("the guard names %q", got)
	}
	code, _, errs := c.guardRun("remove-path-sentence", removedReport("docs/guide.md: Each role follows its agent file\n  (.github/agents/worker.agent.md) and the work model."))
	if code != 0 {
		t.Fatalf("the guard exits %d: %s", code, errs)
	}
}

// What a generator wrote into an authored file is left out: a marked generated block.
func TestGuardLeavesOutARegeneratedCommandReference(t *testing.T) {
	begin, end := "<!-- generated by `work_tickets.py docs`: begin -->", "<!-- generated by `work_tickets.py docs`: end -->"
	stale := "# Guide\n\nThis sentence stays.\n\n" + begin + "\n```text\nwork_tickets.py gone\n    A command that is gone.\n```\n" + end + "\n\nThis sentence is removed.\n"
	c := authoredCase(t, "regenerate-reference", stale)
	c.commit(map[string]string{"docs/guide.md": "# Guide\n\nThis sentence stays.\n\n" + begin + "\n```text\nwork_tickets.py new\n```\n" + end + "\n\n"})
	if got := c.deleted("regenerate-reference"); !reflect.DeepEqual(got, []string{"docs/guide.md: This sentence is removed."}) {
		t.Fatalf("the guard names %q", got)
	}
}

// What a generator wrote into an authored file is left out: a file se_plugin.py's build generates
// whole.
func TestGuardLeavesOutAFileTheBuildGeneratesWhole(t *testing.T) {
	c := authoredCase(t, "remove-generated-file", "---\nname: guide\n---\n<!-- Code generated by se_plugin.py build from src/guide.md. DO NOT EDIT. -->\nA generated sentence.\n")
	c.commit(map[string]string{"docs/guide.md": "\x00delete"})
	if got := c.deleted("remove-generated-file"); len(got) != 0 {
		t.Fatalf("the guard names %q", got)
	}
}

// The notice the guard reads as a file the build generates whole is the one the build writes.
func TestTheBuildsNoticeIsTheOneTheGuardLeavesOut(t *testing.T) {
	text := mustRead(t, filepath.Join("..", "..", "agents", "worker.md"))
	if got := delivery.AuthoredSentences(text); len(got) != 0 {
		t.Fatalf("agents/worker.md, which the build writes, has authored sentences: %q", got[:1])
	}
}

func TestGuardIgnoresARewrappedSentenceAndOneWhoseLinksOnlyPointElsewhere(t *testing.T) {
	for branch, change := range map[string][2]string{
		"rewrap-prose":   {"This paragraph has the same words after it is rewrapped for Markdown readability.\n", "This paragraph has the same words after it is rewrapped for Markdown\nreadability.\n"},
		"retarget-links": {"Read [the rule book](rules.md#use) before you start.\n", "Read [the rule book](../rules.md#use) before you start.\n"},
	} {
		c := authoredCase(t, branch, change[0])
		c.commit(map[string]string{"docs/guide.md": change[1]})
		if code, out, errs := c.guardRun(branch, removedReport()); code != 0 || out != "No removed protected content found.\n" {
			t.Fatalf("%s: the guard exits %d: %s%s", branch, code, out, errs)
		}
	}
}

// A page the branch adds outside the authored content keeps the words of a sentence moved there,
// while one reworded or dropped is still named (SE#1796).
func TestGuardKeepsASentenceMovedToAFileOutsideTheAuthoredContent(t *testing.T) {
	c := authoredCase(t, "move-across-files", "This sentence moves to the manual.\nThis sentence is reworded.\nThis sentence is dropped.\nSee [the rules](rules.md#use) first.\n")
	c.commit(map[string]string{"docs/guide.md": "# Guide\n", "manual/install.md": "This sentence moves to the manual.\nThis sentence was reworded.\nSee [the rules](../docs/rules.md#use) first.\n"})
	want := []string{"docs/guide.md: This sentence is reworded.", "docs/guide.md: This sentence is dropped."}
	if got := c.deleted("move-across-files"); !reflect.DeepEqual(got, want) {
		t.Fatalf("the guard names %q", got)
	}
}

const movedTests = "def test_renders_a_page():\n    pass\n\n\ndef test_renders_a_link():\n    pass\n"
const movedGuide = "The adapter renders a page.\nIt links each note.\n"

// movedFolderCase is a clone on the branch move-html that deletes the folder adapters/html with its
// two tests and the test test_outside beside it, its origin <case>/app.git; beside it html.git holds
// destinationTests as tests/test_html.py at the commit returned, or is missing where it is "".
// With destinationGuide, the authored content is **/*.md and the folder also holds movedGuide as
// spec/guide.md, which the destination holds as destinationGuide.
func movedFolderCase(t *testing.T, destinationTests, destinationGuide string) (*repoCase, string) {
	c := newRepoCase(t)
	caseDir := filepath.Dir(c.root)
	c.repo.config["remote.origin.url"] = filepath.Join(caseDir, "app.git")
	files := map[string]string{"adapters/html/tests/test_html.py": movedTests, "tests/test_app.py": "def test_outside():\n    pass\n"}
	if destinationGuide != "" {
		files["se.toml"] = "[project]\nauthored_content = [\"**/*.md\"]\n"
		files["adapters/html/spec/guide.md"] = movedGuide
	}
	c.commit(files)
	c.branch("move-html")
	gone := map[string]string{"adapters/html/tests/test_html.py": "\x00delete", "tests/test_app.py": "\x00delete"}
	if destinationGuide != "" {
		gone["adapters/html/spec/guide.md"] = "\x00delete"
	}
	c.commit(gone)
	if destinationTests == "" {
		return c, "0123456789abcdef0123456789abcdef01234567"
	}
	destination := c.sim.repo(filepath.Join(caseDir, "html-work"), false)
	held := map[string]string{"tests/test_html.py": destinationTests}
	if destinationGuide != "" {
		held["spec/guide.md"] = destinationGuide
	}
	commit := c.sim.commitFiles(destination, "the html adapter", held)
	bare := c.sim.repo(filepath.Join(caseDir, "html.git"), true)
	bare.refs["refs/heads/main"] = commit
	return c, commit
}

func TestGuardPassesAMovedFolderWhoseTestsItsDestinationCommitHolds(t *testing.T) {
	for _, abbreviated := range []bool{false, true} {
		c, commit := movedFolderCase(t, movedTests, "")
		named := commit
		if abbreviated {
			named = commit[:7]
		}
		removed, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport("Moved: `adapters/html` to `html` at `"+named+"`.", "`test_outside`"))
		if err != nil || !reflect.DeepEqual(removed, []string{"test_renders_a_page", "test_renders_a_link", "test_outside"}) {
			t.Fatalf("abbreviated %v: the guard answers %q, %v", abbreviated, removed, err)
		}
	}
}

func TestGuardRebasesAMovedFolderToItsAsPath(t *testing.T) {
	c, commit := movedFolderCase(t, movedTests, "")
	if removed, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport("Moved: adapters/html/tests to html at "+commit+" as tests", "test_outside")); err != nil || len(removed) != 3 {
		t.Fatalf("a move with its as path answers %q, %v", removed, err)
	}
	_, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport("Moved: adapters/html/tests to html at "+commit, "test_outside"))
	if err == nil || !strings.Contains(err.Error(), "test_renders_a_page, test_renders_a_link,") {
		t.Fatalf("a move to the root answers %v", err)
	}
}

func TestGuardRefusesAMovedFolderWhoseDestinationLacksADeletedTest(t *testing.T) {
	c, commit := movedFolderCase(t, "def test_renders_a_page():\n    pass\n", "")
	line := "Moved: adapters/html to html at " + commit
	_, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport(line, "test_outside"))
	if err == nil || !strings.HasPrefix(err.Error(), "Field report must name each deleted or renamed test and authored sentence: test_renders_a_link, each compared") ||
		strings.Contains(err.Error(), "test_renders_a_page") || !strings.Contains(err.Error(), "checked at their destination by '"+line+"'") {
		t.Fatalf("the guard answers %v", err)
	}
	removed, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport(line, "test_outside", "test_renders_a_link"))
	if err != nil || removed[1] != "test_renders_a_link" {
		t.Fatalf("named, the guard answers %q, %v", removed, err)
	}
}

func TestGuardStillRequiresByNameADeletedTestOutsideTheMovedFolder(t *testing.T) {
	c, commit := movedFolderCase(t, movedTests, "")
	_, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport("Moved: adapters/html to html at "+commit))
	if err == nil || !strings.HasPrefix(err.Error(), "Field report must name each deleted or renamed test and authored sentence: test_outside, each compared") {
		t.Fatalf("the guard answers %v", err)
	}
}

func TestGuardPassesTheAuthoredSentencesOfAMovedFolderItsDestinationHolds(t *testing.T) {
	c, commit := movedFolderCase(t, movedTests, movedGuide)
	removed, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport("Moved: adapters/html to html at "+commit, "test_outside"))
	want := []string{"adapters/html/spec/guide.md: The adapter renders a page.", "adapters/html/spec/guide.md: It links each note."}
	if err != nil || len(removed) < 3 || !reflect.DeepEqual(removed[3:], want) {
		t.Fatalf("the guard answers %q, %v", removed, err)
	}
}

func TestGuardRefusesAMovedAuthoredSentenceItsDestinationLacks(t *testing.T) {
	c, commit := movedFolderCase(t, movedTests, "The adapter renders a page.\n")
	line := "Moved: adapters/html to html at " + commit
	_, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport(line, "test_outside"))
	if err == nil || !strings.HasPrefix(err.Error(), "Field report must name each deleted or renamed test and authored sentence: adapters/html/spec/guide.md: It links each note., each") ||
		strings.Contains(err.Error(), "The adapter renders a page.") {
		t.Fatalf("the guard answers %v", err)
	}
	if _, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport(line, "test_outside", "adapters/html/spec/guide.md: It links each note.")); err != nil {
		t.Fatalf("named, the guard answers %v", err)
	}
}

func TestGuardStillRequiresByNameAMovedFoldersSentenceWithoutAMoveLine(t *testing.T) {
	c, _ := movedFolderCase(t, movedTests, movedGuide)
	_, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport("test_outside", "test_renders_a_page", "test_renders_a_link"))
	if err == nil || !strings.Contains(err.Error(), "adapters/html/spec/guide.md: The adapter renders a page.") {
		t.Fatalf("the guard answers %v", err)
	}
}

// A repository that is missing, or that lacks the commit, passes no move.
func TestGuardRefusesAMovedFolderWhoseDestinationCannotBeFetched(t *testing.T) {
	for _, missing := range []string{"", "fedcba9876543210fedcba9876543210fedcba98"} {
		tests := ""
		if missing != "" {
			tests = movedTests
		}
		c, held := movedFolderCase(t, tests, "")
		commit := held
		if missing != "" {
			commit = missing
		}
		line := "Moved: adapters/html to html at " + commit
		_, err := delivery.Guard(context.Background(), c.root, "move-html", removedReport(line, "test_outside", "test_renders_a_page", "test_renders_a_link"))
		if err == nil || !strings.HasPrefix(err.Error(), "Cannot check the moved-folder line '"+line+"': html at ") || !strings.Contains(err.Error(), "cannot be fetched") ||
			!strings.Contains(err.Error(), "name each test the branch deletes under adapters/html under Removed behaviour") {
			t.Fatalf("the guard answers %v", err)
		}
	}
}

// The module URL of a moved folder's repository is resolved against origin as git resolves a
// relative submodule URL.
func TestAModuleURLIsResolvedAgainstOrigin(t *testing.T) {
	for origin, want := range map[string]string{
		"https://github.com/acme/app.git": "https://github.com/acme/html.git",
		"git@github.com:acme/app.git":     "git@github.com:acme/html.git",
		"/srv/git/app.git":                "/srv/git/html.git",
	} {
		if got, err := delivery.ModuleURL(origin, "../html.git"); err != nil || got != want {
			t.Fatalf("%s: %q, %v", origin, got, err)
		}
	}
	if _, err := delivery.ModuleURL("/app.git", "../../x.git"); err == nil {
		t.Fatal("a URL above the origin's path resolves")
	}
}

// A generated block's markers quoted in prose mark nothing: authored text keeps them and the prose
// around them (the splitter then drops every HTML comment, quoted or not, as Python's did).
func TestAuthoredTextKeepsMarkersQuotedInProse(t *testing.T) {
	text := "Quote `<!-- generated by tool: begin -->` here.\nThis sentence stays.\nAnd `<!-- generated by tool: end -->` there.\n"
	if got := delivery.AuthoredText(text); got != text {
		t.Fatalf("authored text is %q", got)
	}
	want := []string{"Quote `` here.", "This sentence stays.", "And `` there."}
	if got := delivery.AuthoredSentences(text); !reflect.DeepEqual(got, want) {
		t.Fatalf("the sentences are %q", got)
	}
}

// The authored content is se.toml's `project.authored_content` alone: pyproject.toml's names none.
func TestAuthoredContentGlobsIgnoresPyprojectSettings(t *testing.T) {
	c := newRepoCase(t)
	c.commit(map[string]string{"pyproject.toml": "[tool.se]\nauthored_content = [\"docs/**/*.md\"]\n", "docs/guide.md": "A sentence.\n"})
	c.branch("drop")
	c.commit(map[string]string{"docs/guide.md": ""})
	if got := c.deleted("drop"); len(got) != 0 {
		t.Fatalf("without se.toml's authored content the guard names %q", got)
	}
	write(t, filepath.Join(c.root, "se.toml"), "[project]\nauthored_content = \"docs/**/*.md\"\n")
	if _, err := delivery.DeletedAuthoredSentences(c.root, "drop"); err == nil || !strings.Contains(err.Error(), "project.authored_content must be a list of non-empty globs") {
		t.Fatalf("a malformed setting answers %v", err)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func gitCommand(dir string, args []string) git.Command { return git.Command{Dir: dir, Args: args} }
