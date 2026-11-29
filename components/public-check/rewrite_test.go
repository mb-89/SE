package publiccheck

// The history rewrite's parts (rewrite.go): the message filter, the census and the reading of
// commit and tag objects. The rewrite end to end writes commits and tags, which only real git does:
// SE's door contract suite holds it against real git (tests/test_git_door.py, the history rewrite).

import (
	"strings"
	"testing"
)

var corp = at + "corp.org" // a personal address's domain, assembled so the check reads no address

func TestAMessageLosesOnlyItsTrailersTrackerReferencesAndAddressLines(t *testing.T) {
	for _, c := range []struct{ message, cleaned string }{
		{"Fix it\n", "Fix it\n"},
		{"Fix it\n\nCo-Authored-By: A <a" + at + "example.com>\nClaude-Session: https://example.com/s\n", "Fix it\n"},
		{"Fix it\n\nBody.\n\nco-authored-by: A\n\nMore.\n", "Fix it\n\nBody.\n\nMore.\n"},
		{"Fix (#593, requirement 2)\n", "Fix (requirement 2)\n"},
		{"Fix (#593)\n", "Fix\n"},
		{"Fix it, as GH-4 asked, #5\n", "Fix it, as asked\n"},
		{"C# 5 and &#39; stay\n", "C# 5 and &#39; stay\n"},
		{"Fix it\n\nSigned-off-by: A <a" + at + "example.com>\nAsk bob" + at + "corp.example.org.\nKept.\n", "Fix it\n\nKept.\n"},
		{"Thank alice <alice" + corp + "> for it\n", "Thank alice for it\n"},
		{"Merge from 1+alice" + at + "users.noreply.github.com, (#5)\n", "Merge from,\n"},
	} {
		if got, _, _, _ := CleanMessage(c.message); got != c.cleaned {
			t.Errorf("%q cleans to %q, wants %q", c.message, got, c.cleaned)
		}
	}
}

func TestAMessageCountsWhatItLost(t *testing.T) {
	message := "Fix (#593)\n\nSigned-off-by: B <b" + corp + ">\n\nCo-Authored-By: A <a" + at + "example.com>\n"
	_, trailers, references, found := CleanMessage(message)
	if trailers != 1 || references != 1 || found != 2 {
		t.Fatalf("counted %d trailers, %d references, %d addresses; wants 1, 1, 2", trailers, references, found)
	}
}

func TestAnAddressIsSortedByThePublicListsOwnFilter(t *testing.T) {
	text := "alice" + corp + " 1+alice" + at + "users.noreply.github.com noreply" + at + "github.com bob" + at +
		"example.com git" + at + "host.example:o/r"
	var kinds []string
	for _, e := range Emails(text) {
		kinds = append(kinds, e.Kind)
	}
	if strings.Join(kinds, " ") != "personal github-noreply other other other" {
		t.Fatalf("the kinds are %v", kinds)
	}
}

func TestTheCensusCountsAddressesByPlaceAndKindAndTheForeignIdentities(t *testing.T) {
	owner := person{name: "mb", email: "mb"}
	c := Census{Found: map[[2]string]int{}}
	commit := [][2]string{{"author"}, {"committer"}}
	c.Commits = 3
	c.count("commit", commit, []person{owner, owner}, "Start\n", owner)
	claude := person{name: "Claude", email: "c" + at + "example.com"}
	c.count("commit", commit, []person{claude, claude}, "Fix\n\nSigned-off-by: B <b"+corp+">\nby a"+at+"example.com\n", owner)
	c.count("commit", commit, []person{{name: "alice", email: "1+alice" + at + "users.noreply.github.com"},
		{name: "GitHub", email: "noreply" + at + "github.com"}}, "Merge it\n", owner)
	c.Tags = 1
	c.count("tag", [][2]string{{"tagger"}}, []person{{name: "alice", email: "alice" + corp}}, "Release (#7)\n", owner)
	if c.Carriers != 3 || c.Foreign != 5 || c.Total() != 7 {
		t.Fatalf("carriers %d, foreign %d, total %d; wants 3, 5, 7", c.Carriers, c.Foreign, c.Total())
	}
	want := map[[2]string]int{{"author", "other"}: 1, {"committer", "other"}: 2, {"author", "github-noreply"}: 1,
		{"tagger", "personal"}: 1, {"commit-message", "personal"}: 1, {"commit-message", "other"}: 1}
	for key, n := range want {
		if c.Found[key] != n {
			t.Errorf("%v: %d, wants %d", key, c.Found[key], n)
		}
	}
	printed := strings.Join(c.Lines("before"), "\n")
	if !strings.Contains(printed, "3 commits, 1 annotated tags; 7 addresses in 3 of them; 5 identities") ||
		!strings.Contains(printed, "tagger personal 1") || strings.Contains(printed, at) {
		t.Fatalf("the census prints\n%s", printed)
	}
	empty := Census{Found: map[[2]string]int{}}
	if !strings.HasSuffix(empty.Lines("after")[1], "addresses by place and kind: none") {
		t.Fatalf("an empty census prints %v", empty.Lines("after"))
	}
}

func TestACommitObjectIsReadHeaderByHeaderItsSignatureAContinuation(t *testing.T) {
	raw := "tree abc\nparent p1\nparent p2\nauthor A B <a" + at + "example.com> 1700000000 +0100\n" +
		"committer C <c> 1700000001 -0200\ngpgsig -----BEGIN PGP SIGNATURE-----\n \n line\n -----END PGP SIGNATURE-----\n\nSubject\n\nBody\n"
	o := parseObject(raw)
	if o.value("tree") != "abc" || strings.Join(o.values("parent"), " ") != "p1 p2" || o.message != "Subject\n\nBody\n" {
		t.Fatalf("read %+v", o)
	}
	if !strings.HasSuffix(o.value("gpgsig"), "-----END PGP SIGNATURE-----") {
		t.Fatalf("the signature is %q", o.value("gpgsig"))
	}
	author, err := parsePerson(o.value("author"))
	if err != nil || author != (person{"A B", "a" + at + "example.com", "1700000000 +0100"}) {
		t.Fatalf("the author is %+v (%v)", author, err)
	}
	if _, err := parsePerson("nobody"); err == nil || !strings.Contains(err.Error(), "cannot read the identity line") {
		t.Fatalf("an unreadable identity answers %v", err)
	}
}

func TestATagMessageLosesItsSignature(t *testing.T) {
	message := "Release v1\n-----BEGIN PGP SIGNATURE-----\n\nabc\n-----END PGP SIGNATURE-----\n"
	if got := withoutSignature(message); got != "Release v1\n" {
		t.Fatalf("the message without its signature is %q", got)
	}
	if got := withoutSignature("Release v1\n"); got != "Release v1\n" {
		t.Fatalf("an unsigned message becomes %q", got)
	}
}
