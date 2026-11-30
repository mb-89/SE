package publiccheck

import (
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const unusedDigest = "unused-allow-entry ('<path> <label> sha256:<digest>' entry; unused: remove it or correct it in place)"

// allowRepo is four files that each hold a made-up home folder path, and the allow list.
func allowRepo(t *testing.T, allow string) *fakeRepo {
	r := newRepo(t)
	r.commit(map[string]string{"docs/a.md": leak + "\n", "docs/b.md": leak + "\n", "src/x.py": "ok = 1\n" + leak + "\n",
		"src/y.py": leak + "\n", AllowFile: allow}, "Add files")
	return r
}

func digestLine(path, label, text string) string {
	return path + " " + label + " sha256:" + textDigest(text) + "  # a made-up home-folder path\n"
}

func profileDigest(path string) string { return digestLine(path, "user-profile-path", leak) }

func TestAllowEntriesCoverGlobsAndFileLines(t *testing.T) {
	r := allowRepo(t, "# exceptions\ndocs/*.md  # sample paths in docs\nsrc/x.py:2  # fixture path\n")
	out, code := r.run(Options{})
	expect(t, out, code, 1)
	if got := hits(out); !reflect.DeepEqual(got, []string{"src/y.py:1:1: user-profile-path"}) {
		t.Fatalf("the hits are %v", got)
	}
}

func TestAnUnusedAllowEntryFailsAFullCheck(t *testing.T) {
	r := allowRepo(t, "docs/*  # sample paths\nsrc/*.py  # fixtures\nsrc/x.py:1  # stale\n")
	out, code := r.run(Options{})
	expect(t, out, code, 1, ".public-check-allow:3: unused-allow-entry ('<path>:<line>' entry; unused: remove it or correct it in place)")
	lacks(t, out, "unverifiable")
}

func TestUsedAllowEntriesAreCountedInTheVerdict(t *testing.T) {
	r := allowRepo(t, "docs/*  # sample paths\nsrc/*.py  # fixtures\n")
	out, code := r.run(Options{})
	expect(t, last(out), code, 0, "2 allow entries used")
	lacks(t, out, "unused", "unverifiable")
}

func TestWithoutALocalListAnUnusedEntryIsUnverifiableNotUnused(t *testing.T) {
	r := newRepo(t)
	r.remove(LocalFile)
	r.commit(map[string]string{"docs/a.md": leak + "\n", "src/y.py": leak + "\n",
		AllowFile: "docs/*  # sample paths\nsrc/*.py  # fixtures\nold/*  # moved away\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 0, "public-check: warning: allow entry .public-check-allow:3 ('<path glob>' entry) is "+
		"unverifiable without the local list: run with it ")
	lacks(t, out, "unused", "remove it")
	expect(t, last(out), 0, 0, "2 allow entries used")
}

func TestWithoutALocalListAnUnusedCommitEntryInAGateIsUnverifiable(t *testing.T) {
	r := newRepo(t)
	r.remove(LocalFile)
	sha := r.commit(map[string]string{"a.txt": "a\n"}, "Clean message")
	r.write(AllowFile, "commit:"+sha+" message  # stale\n")
	out, code := r.run(Options{Range: "HEAD"})
	expect(t, out, code, 0, "allow entry .public-check-allow:1 ('commit:<full sha> message' entry) is unverifiable without the local list")
}

func TestADigestEntryCoversItsTextOnAnyLine(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"t.txt": "one\n" + leak + "\n", AllowFile: profileDigest("t.txt")}, "Add files")
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, last(out), code, 0, "1 allow entries used")
	r.commit(map[string]string{"t.txt": "zero\none\n" + leak + "\n"}, "Insert a line")
	out, code = r.run(Options{Rev: "HEAD"})
	expect(t, last(out), code, 0, "1 allow entries used")
}

func TestADigestEntryCoversOnlyItsLabelAndText(t *testing.T) {
	r := newRepo(t)
	other, mail := "/"+"home/bob", "alice"+at+"corp.test"
	allow := profileDigest("t.txt") + digestLine("t.txt", "email-address", other) + digestLine("m.txt", "user-profile-path", mail)
	r.commit(map[string]string{"t.txt": leak + "\n" + other + "\n", "u.txt": leak + "\n", "m.txt": mail + "\n", AllowFile: allow}, "Add files")
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, out, code, 1)
	got := hits(out)
	sort.Strings(got)
	want := []string{"t.txt:2:1: user-profile-path", "u.txt:1:1: user-profile-path", "m.txt:1:1: email-address",
		".public-check-allow:2: " + unusedDigest, ".public-check-allow:3: " + unusedDigest}
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the hits are %v, want %v", got, want)
	}
}

func TestAnUnusedDigestEntryIsAHitWithoutTheLocalList(t *testing.T) {
	r := newRepo(t)
	r.remove(LocalFile)
	r.commit(map[string]string{"t.txt": "/" + "home/carol\n", AllowFile: profileDigest("t.txt")}, "Add files")
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, out, code, 1, ".public-check-allow:1: "+unusedDigest)
	lacks(t, out, "unverifiable")
}

func TestADigestEntryForALabelSwitchedOffIsUnverifiable(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, "off:user-profile-path  # never private here\n")
	r.commit(map[string]string{"t.txt": leak + "\n", AllowFile: profileDigest("t.txt")}, "Add files")
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, out, code, 0, "public-check: warning: allow entry .public-check-allow:1 ('<path> <label> sha256:<digest>' entry) "+
		"is unverifiable: the local list switches user-profile-path off")
}

var zorbl = "zorbl" + "quux"

func TestACommittedLocalTermDigestEntryIsRefused(t *testing.T) {
	for _, label := range []string{"local-term", "local-term:1"} {
		r := newRepo(t)
		r.write(LocalFile, zorbl+"\n")
		r.commit(map[string]string{"z.txt": "a " + zorbl + " here\n", AllowFile: profileDigest("t.txt") + digestLine("z.txt", label, zorbl)}, "Add files")
		out, code := r.run(Options{Rev: "HEAD"})
		expect(t, out, code, 2, ".public-check-allow:2: no committed entry keys a local term: move it to .public-check.local as "+
			"'allow:<path> local-term:<n>  # reason', <n> the term's line there")
		lacks(t, out, zorbl)
	}
}

func TestAMalformedDigestEntryIsRefused(t *testing.T) {
	for _, value := range []string{strings.Repeat("a", 64), strings.Repeat("A", 16), strings.Repeat("a", 15), ""} {
		r := newRepo(t)
		r.commit(map[string]string{"t.txt": leak + "\n", AllowFile: "t.txt user-profile-path sha256:" + value + "  # why\n"}, "Add files")
		out, code := r.run(Options{Rev: "HEAD"})
		expect(t, out, code, 2, ".public-check-allow:1: write '<path> <label> sha256:<digest>  # reason'")
	}
}

func TestADigestEntryWithoutAPublicLabelIsRefused(t *testing.T) {
	digits := strings.Repeat("a", 16)
	for _, c := range []struct{ entry, err string }{
		{"t.txt sha256:" + digits + "  # no label\n", "write '<path> <label> sha256:<digest>  # reason'"},
		{"t.txt no-such-label sha256:" + digits + "  # why\n", "no public entry is labelled 'no-such-label'; the labels are email-address"},
	} {
		r := newRepo(t)
		r.commit(map[string]string{"t.txt": "clean\n", AllowFile: c.entry}, "Add files")
		out, code := r.run(Options{Rev: "HEAD"})
		expect(t, out, code, 2, ".public-check-allow:1: "+c.err)
	}
}

func TestADigestEntryPathMayHoldSpaces(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"a dir/t t.txt": leak + "\n", AllowFile: profileDigest("a dir/t t.txt")}, "Add files")
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, out, code, 0)
}

func TestALocalAllowEntryCoversALocalTermHit(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, zorbl+"\nallow:z.txt local-term:1  # a generic word in this file\n")
	r.commit(map[string]string{"z.txt": "one\na " + zorbl + " here\n", "t.txt": leak + "\n", AllowFile: profileDigest("t.txt")}, "Add files")
	for _, digests := range []bool{false, true} {
		out, code := r.run(Options{Rev: "HEAD", Digests: digests})
		expect(t, last(out), code, 0, "2 allow entries used")
		lacks(t, out, zorbl, textDigest(zorbl))
		if regexp.MustCompile(`local-term.*sha256:`).MatchString(out) {
			t.Fatalf("a local term got a digest:\n%s", out)
		}
	}
	r.commit(map[string]string{"z.txt": "zero\none\na " + zorbl + " here\n"}, "Insert a line")
	if out, code := r.run(Options{Rev: "HEAD"}); code != 0 {
		t.Fatalf("the moved term was refused:\n%s", out)
	}
}

func TestALocalAllowEntryWithAPublicLabelIsRefused(t *testing.T) {
	digits := strings.Repeat("a", 16)
	for _, entry := range []string{"allow:t.txt user-profile-path sha256:" + digits + "  # why",
		"allow:t.txt user-profile-path  # why", "allow:t.txt local-term:1 sha256:" + digits + "  # why"} {
		r := newRepo(t)
		r.write(LocalFile, zorbl+"\n"+entry+"\n")
		r.commit(map[string]string{"t.txt": leak + "\n"}, "Add files")
		out, code := r.run(Options{Rev: "HEAD"})
		expect(t, out, code, 2, ".public-check.local:2: a public label is allowed by the committed form '<path> <label> "+
			"sha256:<digest>  # reason' in .public-check-allow")
	}
}

func TestAMalformedLocalAllowEntryIsRefused(t *testing.T) {
	form := "write 'allow:<path> local-term:<n>  # reason'"
	for _, c := range []struct{ entry, err string }{
		{"allow:z.txt local-term:2  # why", "2 is no term's line"},
		{"allow:z.txt local-term:3  # why", "3 is no term's line"},
		{"allow:z.txt local-term:1", form},
		{"allow:local-term:1  # why", form},
		{"allow:z.txt something  # why", form},
	} {
		r := newRepo(t)
		r.write(LocalFile, zorbl+"\n"+c.entry+"\n")
		r.commit(map[string]string{"z.txt": "clean\n"}, "Add files")
		out, code := r.run(Options{Rev: "HEAD"})
		expect(t, out, code, 2, ".public-check.local:2: "+c.err)
		lacks(t, out, zorbl)
	}
}

func TestAnUnusedLocalAllowEntryIsOnlyWarnedAbout(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, zorbl+"\nallow:z.txt local-term:1  # a generic word\n")
	r.commit(map[string]string{"o.txt": "other\n"}, "Add files")
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, out, code, 0, "public-check: warning: allow entry .public-check.local:2 covers no hit in this tree")
}

func TestAHitNamesTheUnusedLineEntryOfItsFile(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, zorbl+"\n")
	r.commit(map[string]string{"g.txt": "new\n" + leak + "\n", "z.txt": "new\n" + zorbl + "\n",
		AllowFile: "g.txt:1  # a made-up path\nz.txt:1  # a word\n"}, "Add files")
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, out, code, 1)
	for _, line := range []string{
		"g.txt:2:1: user-profile-path; .public-check-allow:1 names g.txt:1 and covers no hit: if it was for this one, its " +
			"line moved; key it by its text ('<path> <label> sha256:<digest>', which --digests prints)",
		"z.txt:2:1: local-term:1; .public-check-allow:2 names z.txt:1 and covers no hit: if it was for this one, its line " +
			"moved; key it in .public-check.local by its term's line ('allow:<path> local-term:<n>  # reason')",
	} {
		if !has(out, line) {
			t.Fatalf("no line %q:\n%s", line, out)
		}
	}
	lacks(t, out, zorbl)
}

func TestDigestsArePrintedOnlyWhenAsked(t *testing.T) {
	r := newRepo(t)
	other := "/" + "home/bob"
	r.commit(map[string]string{"t.txt": leak + "\n" + other + "\n", AllowFile: profileDigest("t.txt")}, "Add files")
	plain, code := r.run(Options{Rev: "HEAD"})
	expect(t, plain, code, 1)
	if regexp.MustCompile(`[0-9a-f]{16}`).MatchString(strings.ReplaceAll(plain, seHead[:7], "")) {
		t.Fatalf("a digest was printed unasked:\n%s", plain)
	}
	asked, code := r.run(Options{Rev: "HEAD", Digests: true})
	expect(t, asked, code, 1)
	for _, line := range []string{"t.txt:2:1: user-profile-path sha256:" + textDigest(other),
		"public-check: digest t.txt:1:1 user-profile-path sha256:" + textDigest(leak) + " (.public-check-allow:1)",
		"public-check: digest t.txt:2:1 user-profile-path sha256:" + textDigest(other)} {
		if !has(asked, line) {
			t.Fatalf("no line %q:\n%s", line, asked)
		}
	}
}

func TestNoDigestIsPrintedForALocalTerm(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, zorbl+"\n")
	r.commit(map[string]string{"z.txt": "a " + zorbl + " here\n", "t.txt": leak + "\n"}, "Add files")
	out, code := r.run(Options{Rev: "HEAD", Digests: true})
	expect(t, out, code, 1)
	if !has(out, "z.txt:1:3: local-term:1") || !has(out, "t.txt:1:1: user-profile-path sha256:"+textDigest(leak)) {
		t.Fatalf("the hits:\n%s", out)
	}
	lacks(t, out, textDigest(zorbl), zorbl)
	if len(matching(out, "public-check: digest")) != 1 || regexp.MustCompile(`local-term.*sha256:|sha256:.*local-term`).MatchString(out) {
		t.Fatalf("a local term got a digest:\n%s", out)
	}
}

func TestACommittedEntryCoveringOnlyLocalTermHitsIsWarned(t *testing.T) {
	r := newRepo(t)
	r.write(LocalFile, zorbl+"\n")
	r.commit(map[string]string{"z.txt": "a " + zorbl + " here\n", "g.txt": leak + " " + zorbl + "\n",
		AllowFile: "z.txt:1  # a word\ng.txt  # a fixture\n"}, "Add files")
	out, code := r.run(Options{Rev: "HEAD"})
	expect(t, out, code, 0, "public-check: warning: allow entry .public-check-allow:1 covers only local-term hits, so it tells "+
		"readers where a private term sits: move it to .public-check.local as 'allow:<path> local-term:<n>  # reason' lines, "+
		"<n> the term's line there: z.txt local-term:1")
	lacks(t, out, ".public-check-allow:2 covers only", zorbl)
}

func TestAnAllowEntryNeedsAReason(t *testing.T) {
	r := allowRepo(t, "docs/*\n")
	out, code := r.run(Options{})
	expect(t, out, code, 2, ".public-check-allow:1:")
}

func TestTheAllowListDoesNotCoverCommitMessages(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{AllowFile: "*  # everything\n", "a.txt": leak + "\n"}, "Copy from "+leak)
	out, code := r.run(Options{})
	expect(t, out, code, 1, "message:1: user-profile-path")
	lacks(t, out, "a.txt")
}

// commitEntryRepo is a project-identity repository with two commits by a foreign author; it
// answers their shas.
func commitEntryRepo(t *testing.T) (*fakeRepo, string, string) {
	r := owned(t, projectIdentity)
	claude := by("Claude <noreply" + at + "anthropic.com>")
	return r, r.commit(map[string]string{"a.txt": "clean\n"}, "Add a.txt", claude),
		r.commit(map[string]string{"b.txt": "clean\n"}, "Add b.txt", claude)
}

func TestACommitEntryAllowsThatIdentityOnThatCommitOnly(t *testing.T) {
	r, listed, other := commitEntryRepo(t)
	r.write(AllowFile, "commit:"+listed+" author  # merge made by a bot, already published\n")
	out, code := r.run(Options{Range: "HEAD~2..HEAD"})
	found := matching(out, "foreign-identity")
	if got := before(found, ":"); !reflect.DeepEqual(got, []string{"commit " + short(other) + " author"}) {
		t.Fatalf("the hits are %v:\n%s", got, out)
	}
	expect(t, found[0], code, 1, "or, for a commit already published")
	if out, code := r.run(Options{Range: "HEAD~2..HEAD~1"}); code != 0 {
		t.Fatalf("the allowed commit was refused:\n%s", out)
	}
	// A full check never sees the gate's hit, so the entry is not reported unused there.
	if out, code := r.run(Options{}); code != 0 {
		t.Fatalf("a full check refused:\n%s", out)
	}
}

func TestACommitEntryCoversPatternHitsOfItsRoleOnly(t *testing.T) {
	r := newRepo(t)
	sha := r.commit(map[string]string{"README.md": "clean\n"}, "Add readme", as("Test <alice"+at+"corp.test>"))
	r.write(AllowFile, "commit:"+sha+" committer  # wrong role\n")
	out, code := r.run(Options{})
	expect(t, out, code, 1, " author: email-address")
	r.write(AllowFile, "commit:"+sha+" author  # imported history\n")
	out, code = r.run(Options{})
	expect(t, out, code, 0)
}

func TestACommitEntryWithoutReasonFullShaOrRoleIsRejected(t *testing.T) {
	for _, entry := range []string{"commit:{sha} author", "commit:{sha} author  #", "commit:{short} author  # an abbreviated SHA",
		"commit:{sha} reviewer  # no such role", "commit:{sha}  # no role"} {
		r := newRepo(t)
		sha := r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
		r.write(AllowFile, strings.NewReplacer("{sha}", sha, "{short}", short(sha)).Replace(entry)+"\n")
		out, code := r.run(Options{})
		expect(t, out, code, 2, ".public-check-allow:1:")
	}
}

// messageEntryRepo is two commits whose messages carry the same tracker reference.
func messageEntryRepo(t *testing.T) (*fakeRepo, string, string) {
	r := newRepo(t)
	return r, r.commit(map[string]string{"a.txt": "clean\n"}, "Merge work into a.txt ("+"#7)"),
		r.commit(map[string]string{"b.txt": "clean\n"}, "Merge work into b.txt ("+"#7)")
}

func TestAMessageEntryAllowsTheMessageOfThatCommitOnly(t *testing.T) {
	r, listed, other := messageEntryRepo(t)
	r.write(AllowFile, "commit:"+listed+" message  # merge already published\n")
	if out, code := r.run(Options{Range: "HEAD~1"}); code != 0 {
		t.Fatalf("the allowed message was refused:\n%s", out)
	}
	out, code := r.run(Options{Range: "HEAD"})
	expect(t, out, code, 1)
	if got := before(matching(out, "tracker-reference"), " message:"); !reflect.DeepEqual(got, []string{"commit " + short(other)}) {
		t.Fatalf("the hits are %v:\n%s", got, out)
	}
}

func TestAMessageEntryCoversPatternHitsInItsMessage(t *testing.T) {
	r := newRepo(t)
	sha := r.commit(map[string]string{"a.txt": "a\n"}, "Copy from "+leak)
	r.write(AllowFile, "commit:"+sha+" message  # imported history\n")
	out, code := r.run(Options{})
	expect(t, out, code, 0)
}

func TestAMessageEntryWithoutReasonIsRejected(t *testing.T) {
	r, listed, _ := messageEntryRepo(t)
	r.write(AllowFile, "commit:"+listed+" message\n")
	out, code := r.run(Options{Range: "HEAD~1"})
	expect(t, out, code, 2, ".public-check-allow:1: write", "author|committer|message")
}

func TestAnUnusedCommitEntryInAGateIsReportedWithItsLineAndForm(t *testing.T) {
	r := newRepo(t)
	sha := r.commit(map[string]string{"a.txt": "a\n"}, "Clean message")
	r.write(AllowFile, "commit:"+sha+" message  # stale\n")
	if out, code := r.run(Options{}); code != 0 {
		t.Fatalf("a full check decided the entry:\n%s", out)
	}
	out, code := r.run(Options{Range: "HEAD"})
	expect(t, out, code, 1, ".public-check-allow:1: unused-allow-entry ('commit:<full sha> message' entry; unused: remove it or correct it in place)")
}

func TestARevCheckAppliesThatCommitsAllowList(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"u.txt": leak + "\n"}, "Add files")
	r.write(AllowFile, "u.txt:1  # a made-up path\n")
	out, code := r.run(Options{Rev: "HEAD", NoHistory: true})
	expect(t, out, code, 1, "u.txt:1:1: user-profile-path")
	r.commit(nil, "Allow the path")
	out, code = r.run(Options{Rev: "HEAD", NoHistory: true})
	expect(t, out, code, 0, "1 allow entries used")
}

func TestAStagedCheckAppliesTheStagedAllowList(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	r.write("v.txt", leak+"\n")
	r.add("v.txt")
	r.write(AllowFile, "v.txt:1  # a made-up path\n")
	out, code := r.run(Options{Staged: true})
	expect(t, out, code, 1, "v.txt:1:1: user-profile-path")
	r.add(AllowFile)
	out, code = r.run(Options{Staged: true})
	expect(t, out, code, 0, "1 allow entries used")
}

func TestAWorkingTreeCheckAppliesTheWorkingTreeAllowList(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"w.txt": leak + "\n"}, "Add files")
	if _, code := r.run(Options{NoHistory: true}); code != 1 {
		t.Fatal("the path passed without its entry")
	}
	r.write(AllowFile, "w.txt:1  # a made-up path\n")
	out, code := r.run(Options{NoHistory: true})
	expect(t, out, code, 0, "1 allow entries used")
}
