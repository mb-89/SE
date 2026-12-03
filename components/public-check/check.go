package publiccheck

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Options is one run of the check, as `se public-check` takes it (cli.go).
type Options struct {
	Repo          string
	SE            string // the se checkout whose commit every verdict names
	Staged        bool
	Rev           string
	MessageFile   string
	Built         string
	Range         string
	History       string
	NoHistory     bool
	OwnLine       bool // the history of SE's own line (OwnLine), as `se hygiene` checks SE's checkout
	Push          string
	HasPush       bool
	Digests       bool
	Remote        string
	Branch        string
	DefaultBranch string
}

// Open is how the check reaches a repository; the tests replace it with their fake.
var Open = func(dir string) Repo { return Git{Dir: dir} }

func checkPushOptions(o *Options) error {
	if o.Remote != "" && o.Rev == "" {
		return setup("--remote needs --rev: it names the commit pushed to that remote")
	}
	if !o.HasPush {
		if o.Branch != "" {
			return setup("--branch needs --push: it names the branch a push gates")
		}
		if o.DefaultBranch != "" {
			return setup("--default-branch needs --push: it names the branch a push gates")
		}
		return nil
	}
	for _, need := range []struct{ option, value string }{{"--rev", o.Rev}, {"--branch", o.Branch}, {"--default-branch", o.DefaultBranch}} {
		if need.value == "" {
			return setup("--push needs %s: a push's range is computed from it", need.option)
		}
	}
	for _, other := range []struct {
		option string
		set    bool
	}{{"--range", o.Range != ""}, {"--history", o.History != ""}, {"--no-history", o.NoHistory}} {
		if other.set {
			return setup("--push and %s exclude each other: --push gates the commits the push brings", other.option)
		}
	}
	return nil
}

func checkMachineList() error {
	where := ""
	if os.Getenv(MachineEnv) != "" {
		where = "the file " + MachineEnv + " names"
	} else if isFile(filepath.Join(Home(), ".se", "private-terms.txt")) {
		where = MachineDefault
	} else {
		return nil
	}
	return setup("the machine-level term list (%s) is retired: move its terms into <source>/%s, the local list at "+
		"the root of each repository or vault that needs them (never checked in), then delete it and unset %s; "+
		"guidance/project/public-safety.md", where, LocalFile, MachineEnv)
}

// PushRange is the revisions a push of after to branch gates, its old tip before (unknown where it
// is empty, all zeros or no commit here), by branch. To the integration branch: the commits after
// its old tip, or where that tip is unknown those no other branch of origin holds, gated whole. To
// a work branch, where the integration branch is the default branch and origin's ref for it
// exists: the commits after its old tip, or all its commits where that tip is unknown, without
// those the integration branch holds, which were gated where they reached it; otherwise as to the
// integration branch.
func PushRange(root string, repo Repo, before, after, branch, defaultBranch string) (string, error) {
	integration, err := IntegrationBranch(root)
	if err != nil {
		return "", err
	}
	held := "refs/remotes/origin/" + integration
	refs, err := repo.RemoteRefs()
	if err != nil {
		return "", err
	}
	hasHeld := false
	for _, ref := range refs {
		hasHeld = hasHeld || ref == held
	}
	narrow := branch != integration && integration == defaultBranch && hasHeld
	if repo.HasCommit(before) {
		if narrow {
			return before + ".." + after + " --not " + held, nil
		}
		return before + ".." + after, nil
	}
	if narrow {
		return after + " --not " + held, nil
	}
	words := []string{after, "--not"}
	for _, ref := range refs {
		if ref != "refs/remotes/origin/"+branch && ref != "refs/remotes/origin/HEAD" {
			words = append(words, ref)
		}
	}
	return strings.Join(words, " "), nil
}

// Check runs the check; out takes the lines it prints before its report (the range it gates).
func Check(o *Options, out io.Writer) (*Report, error) {
	if o.Built != "" {
		for _, other := range []struct{ option, value string }{{"--range", o.Range}, {"--history", o.History}} {
			if other.value != "" {
				return nil, setup("--built and %s exclude each other: a built page has no commits", other.option)
			}
		}
	}
	if err := checkPushOptions(o); err != nil {
		return nil, err
	}
	dir, err := filepath.Abs(o.Repo)
	if err != nil {
		return nil, setup("--repo %s: %v", o.Repo, err)
	}
	root, err := Open(dir).Toplevel(dir)
	if err != nil {
		return nil, err
	}
	root = filepath.FromSlash(root)
	repo := Open(root)
	if o.HasPush {
		if o.Range, err = PushRange(root, repo, o.Push, o.Rev, o.Branch, o.DefaultBranch); err != nil {
			return nil, err
		}
		fmt.Fprintf(out, "public-check: gating %s, the commits pushed to %s\n", o.Range, o.Branch)
	} else if o.Remote != "" && o.Range == "" {
		o.Range = o.Rev + " --not --remotes=" + o.Remote
		fmt.Fprintf(out, "public-check: gating %s, the commits %s does not hold yet\n", o.Range, o.Remote)
	}
	if err := checkMachineList(); err != nil {
		return nil, err
	}
	if tracked, err := repo.Tracked(LocalFile, o.Rev); err != nil {
		return nil, err
	} else if tracked {
		return nil, setup("%s is tracked by git, but a local list is never checked in: %s", LocalFile, untrackRemedy)
	}
	report := &Report{}
	local, err := LoadLocal(root, o.Remote)
	if err != nil {
		return nil, err
	}
	hasLocal := local != nil
	if local == nil {
		local = newLocal()
		report.Warnings = append(report.Warnings, "no local list ("+LocalFile+"); only the public list was checked")
	} else {
		report.Off = local.OffLabels()
		names, err := repo.Remotes()
		if err != nil {
			return nil, err
		}
		known := map[string]bool{}
		for _, name := range names {
			known[name] = true
		}
		var lines []int
		for number := range local.Remotes {
			lines = append(lines, number)
		}
		sort.Ints(lines)
		for _, number := range lines {
			if name := local.Remotes[number]; !known[name] {
				report.Warnings = append(report.Warnings, fmt.Sprintf(
					"%s:%d: no remote of this checkout is named '%s', so its term applies to no push", LocalFile, number, name))
			}
		}
	}
	patterns := Patterns(local)
	if o.MessageFile != "" {
		return report, scanMessageFile(repo, o.MessageFile, patterns, report)
	}
	if o.Built != "" {
		path, _ := filepath.Abs(o.Built)
		files, err := BuiltFiles(path)
		if err != nil {
			return nil, err
		}
		return report, scanBuilt(files, patterns, report)
	}
	var files []File
	var allow []*AllowEntry
	var clean *cleanStore
	if o.Staged || o.Rev != "" {
		clean = openClean(repo, patterns)
		skip := func(path, sha string) bool { return path != AllowFile && clean.clean(sha) }
		if files, err = repo.TreeFiles(o.Rev, o.Staged, skip); err != nil {
			return nil, err
		}
		text := ""
		for _, file := range files {
			if file.Path == AllowFile {
				text = string(file.Data)
				break
			}
		}
		allow, err = ParseAllow(text)
	} else {
		data, readErr := os.ReadFile(filepath.Join(root, AllowFile))
		if readErr == nil {
			allow, err = ParseAllow(string(data))
		}
		if err == nil {
			files, err = repo.WorktreeFiles()
		}
	}
	if err != nil {
		return nil, err
	}
	allow = append(allow, local.Allow...)
	found := len(report.Hits)
	scanFiles(files, patterns, allow, report, o.Digests, clean)
	clean.save()
	if o.Remote != "" { // a push's refusal names the commit whose tree it read
		commit, err := repo.CommitOf(o.Rev)
		if err != nil {
			return nil, err
		}
		for i := found; i < len(report.Hits); i++ {
			report.Hits[i].Location = "commit " + commit[:min(12, len(commit))] + " " + report.Hits[i].Location
		}
	}
	if o.Range != "" && (o.History != "" || o.OwnLine) {
		return nil, setup("--range and --history exclude each other: a gate or a full check")
	}
	if o.OwnLine {
		if o.History, err = OwnLine(repo); err != nil {
			return nil, err
		}
	}
	revisions := o.Range
	if revisions == "" {
		revisions = o.History
	}
	if revisions == "" && !o.Staged {
		revisions = o.Rev
		if revisions == "" {
			revisions = "HEAD"
		}
	}
	if !o.NoHistory && revisions != "" && (o.Range != "" || repo.HasCommit("HEAD")) {
		if o.Range != "" {
			if err := checkFetched(repo, o.Range); err != nil {
				return nil, err
			}
		}
		if err := scanHistory(root, repo, strings.Fields(revisions), patterns, report, o.Range != "", allow); err != nil {
			return nil, err
		}
	}
	reportUnused(allow, hasLocal, local.Off, report)
	return report, nil
}

// Patterns is the public list without the labels local switches off, then local's own terms.
func Patterns(local *LocalList) []Pattern {
	var patterns []Pattern
	for _, pattern := range Generic {
		if local == nil || !local.Off[pattern.Label] {
			patterns = append(patterns, pattern)
		}
	}
	if local != nil {
		patterns = append(patterns, local.Terms...)
	}
	return patterns
}

func scanMessageFile(repo Repo, path string, patterns []Pattern, report *Report) error {
	report.Commits++
	data, err := os.ReadFile(path)
	if err != nil {
		return setup("--message-file %s: %v", path, err)
	}
	text := string(data)
	if !stringsValidUTF8(text) {
		text = strings.ToValidUTF8(text, "�")
	}
	lines := splitLines(text)
	for i, line := range lines {
		if strings.HasPrefix(line, "#") {
			lines[i] = ""
		}
	}
	scanMessage("commit", strings.Join(lines, "\n"), patterns, report, rewordBeforeCommit)
	for _, role := range []string{"author", "committer"} {
		identity, err := repo.Ident(role)
		if err != nil {
			return err
		}
		scanIdentity("commit", role, identity, patterns, report)
	}
	return nil
}

func stringsValidUTF8(text string) bool { return strings.ToValidUTF8(text, "") == text }

// reportUnused judges each entry this run could judge, by kind: used (counted in the verdict);
// unused, a hit where the check is full; unverifiable, a warning without the local list, as the
// entry may cover a local-term hit this run cannot see. A commit entry is judged only where its
// commit was gated. A digest entry covers no local term, so unused it is a hit with or without
// the local list, unless that list switches its label off; an unused local entry is only warned
// about, as one clone's list serves every branch it checks. With the local list, a committed file
// entry that covers only local-term hits is warned about, as it tells readers where a private
// term sits.
func reportUnused(allow []*AllowEntry, full bool, off map[string]bool, report *Report) {
	for _, entry := range allow {
		switch {
		case entry.used:
			report.AllowUsed++
			if full && len(entry.covered) > 0 && !entry.public {
				var covered []string
				seen := map[string]bool{}
				for _, c := range entry.covered {
					if !seen[c] {
						seen[c] = true
						covered = append(covered, c)
					}
				}
				report.Warnings = append(report.Warnings, fmt.Sprintf(
					"allow entry %s covers only local-term hits, so it tells readers where a private term sits: move it "+
						"to %s as '%s  # reason' lines, <n> the term's line there: %s",
					entry.where(), LocalFile, localAllowForm, strings.Join(covered, ", ")))
			}
		case entry.Commit != "" && !entry.seen:
		case entry.Local:
			report.Warnings = append(report.Warnings, fmt.Sprintf("allow entry %s covers no hit in this tree", entry.where()))
		case entry.Digest != "" && off[entry.Label]:
			report.Warnings = append(report.Warnings, fmt.Sprintf(
				"allow entry %s ('%s' entry) is unverifiable: the local list switches %s off", entry.where(), entry.form(), entry.Label))
		case full || entry.Digest != "":
			report.Hits = append(report.Hits, Hit{fmt.Sprintf("%s:%d", AllowFile, entry.Line), "unused-allow-entry",
				fmt.Sprintf(" ('%s' entry; unused: remove it or correct it in place)", entry.form())})
		default:
			report.Warnings = append(report.Warnings, fmt.Sprintf(
				"allow entry %s:%d ('%s' entry) is unverifiable without the local list: run with it (%s) to check "+
					"whether it is still used", AllowFile, entry.Line, entry.form(), LocalFile))
		}
	}
}

// LineMarkers is the files whose presence in a commit's tree marks SE's own line: the public
// check's public list, and before its port to Go the Python check itself.
var LineMarkers = []string{"components/public-check/terms.toml", "scripts/public_check.py"}

// OwnLine is the history revisions of SE's own line: every commit reachable from HEAD whose tree
// carries the public check (LineMarkers), stopping at the parents that do not. A commit's tree never
// changes, so each commit is asked of git once per clone (ownLineStore): one git process a commit
// cost 0.1 s on Windows, two minutes over SE's history on every hygiene run.
//
// main keeps the old Go line below SE's switch commit, by the owner's decision. That line never
// carried the public check, was published before it existed, and publishes an address this check
// refuses; blessing it with an allow entry would bless a real address (pub-002). So SE's own check
// covers SE's line only, and the CI gate on main checks every new commit. The rule is structural,
// so it holds on GitHub's merge ref of a pull request into main and on main after a squash merge.
func OwnLine(repo Repo) (string, error) {
	commits, err := repo.Parents()
	if err != nil {
		return "", err
	}
	known := ownLineStore(repo)
	own := map[string]bool{}
	for _, c := range commits {
		switch {
		case known.clean(c[0]):
			own[c[0]] = true
		case known.clean(notOwn + c[0]):
		default:
			for _, marker := range LineMarkers {
				if repo.Holds(c[0], marker) {
					own[c[0]] = true
					break
				}
			}
			if own[c[0]] {
				known.add(c[0])
			} else {
				known.add(notOwn + c[0])
			}
		}
	}
	known.save()
	tips := map[string]bool{}
	for _, c := range commits {
		if own[c[0]] {
			for _, parent := range c[1:] {
				if !own[parent] {
					tips[parent] = true
				}
			}
		}
	}
	if len(tips) == 0 {
		return "HEAD", nil
	}
	var sorted []string
	for tip := range tips {
		sorted = append(sorted, tip)
	}
	sort.Strings(sorted)
	return "HEAD --not " + strings.Join(sorted, " "), nil
}

// checkFetched refuses a range that reaches beyond a shallow clone's fetched history: a gate over
// commits it cannot see would pass vacuously.
func checkFetched(repo Repo, revisions string) error {
	boundary, err := repo.ShallowBoundary()
	if err != nil || len(boundary) == 0 {
		return err
	}
	listed, err := repo.RevList(strings.Fields(revisions))
	if err != nil {
		return err
	}
	var beyond []string
	for _, sha := range listed {
		if boundary[sha] {
			beyond = append(beyond, sha)
		}
	}
	sort.Strings(beyond)
	if len(beyond) > 0 {
		return setup("--range '%s' reaches beyond the fetched history of this shallow clone (at %s, whose parents are "+
			"not fetched); run git fetch --unshallow and check again", revisions, beyond[0][:min(12, len(beyond[0]))])
	}
	return nil
}

// recordVerdict records a check of --rev on that tree in the repository's verdict store
// (scripts/verdicts.py's), which the push to the integration branch needs; one of --built records
// none, nor one for a push to another remote than origin, as its `remote:` terms are not origin's.
func recordVerdict(o *Options, passed bool, out io.Writer) {
	if o.Rev == "" || o.NoHistory || o.Built != "" || (o.Remote != "" && o.Remote != "origin") {
		return
	}
	dir, _ := filepath.Abs(o.Repo)
	repo := Open(dir)
	tree, err := repo.TreeOf(o.Rev)
	if err == nil && tree == "" {
		err = fmt.Errorf("no tree for %s", o.Rev)
	}
	var commit, common string
	if err == nil {
		commit, err = repo.CommitOf(o.Rev)
	}
	if err == nil {
		common, err = repo.CommonDir()
	}
	if err == nil {
		target := filepath.Join(common, "se-verdicts", "public-check", tree+".json")
		if err = os.MkdirAll(filepath.Dir(target), 0o755); err == nil {
			text := fmt.Sprintf("{\n  \"check\": \"public-check\",\n  \"passed\": %t,\n  \"commit\": %q,\n  \"seconds\": null\n}\n", passed, commit)
			err = os.WriteFile(target, []byte(text), 0o644)
		}
	}
	if err != nil {
		fmt.Fprintf(out, "public-check: warning: verdict not recorded: %v\n", err)
		return
	}
	fmt.Fprintf(out, "public-check: verdict recorded on tree %s\n", tree[:min(12, len(tree))])
}

// Main runs the check as the command line does and answers its exit code.
func Main(o *Options, out io.Writer) int {
	commit := SeCommit(o.SE)
	version := "se commit unknown"
	if commit != "" {
		version = "se " + commit[:min(7, len(commit))]
	}
	report, err := Check(o, out)
	if err != nil {
		fmt.Fprintf(out, "public-check: error (%s): %v\n", version, err)
		return 2
	}
	recordVerdict(o, len(report.Hits) == 0, out)
	for _, warning := range report.Warnings {
		fmt.Fprintf(out, "public-check: warning: %s\n", warning)
	}
	for _, line := range report.Digests {
		fmt.Fprintf(out, "public-check: %s\n", line)
	}
	for _, hit := range report.Hits {
		fmt.Fprintln(out, hit)
	}
	used, off := "", ""
	if report.AllowUsed > 0 {
		used = fmt.Sprintf("%d allow entries used, ", report.AllowUsed)
	}
	if len(report.Off) > 0 {
		off = "public entries off locally: " + strings.Join(report.Off, ", ") + ", "
	}
	counted := fmt.Sprintf("%d files, %d commits", report.Files, report.Commits)
	if o.Built != "" {
		counted = fmt.Sprintf("%d built files", report.Files)
	}
	scope := counted + ", " + used + off + version
	if len(report.Hits) > 0 {
		remedy := "fix each as its line says"
		if o.Built != "" {
			remedy = "remove them from what the page is built from; no allow entry applies to it"
		} else {
			for _, hit := range report.Hits {
				if !ownRemedy[hit.Label] {
					remedy = "remove them or add a reasoned entry to " + AllowFile
					break
				}
			}
		}
		fmt.Fprintf(out, "public-check: FAILED with %d hit(s) (%s); %s\n", len(report.Hits), scope, remedy)
		return 1
	}
	fmt.Fprintf(out, "public-check: passed (%s)\n", scope)
	return 0
}
