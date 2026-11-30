package publiccheck

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	projectIdentity = "[project]\nidentity = \"mb <mb>\"\n"
	fastForward     = "\n[integrate]\nlanding = \"fast-forward\"\n"
	noreply         = "users.noreply.github.com"
	mb              = "mb <mb>"
)

// owned is a repository whose commits are the project identity's, mb, set in se.toml.
func owned(t *testing.T, settings string) *fakeRepo {
	r := newRepo(t)
	r.name, r.email = "mb", "mb"
	r.commit(map[string]string{"se.toml": settings}, "Add files")
	return r
}

// matching is the printed lines that hold text.
func matching(out, text string) []string {
	var found []string
	for _, line := range lines(out) {
		if strings.Contains(line, text) {
			found = append(found, line)
		}
	}
	return found
}

func before(lines []string, sep string) []string {
	var found []string
	for _, line := range lines {
		head, _, _ := strings.Cut(line, sep)
		found = append(found, head)
	}
	return found
}

func TestACommitMessageHit(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "clean\n"}, "Mirror of https://acme"+".ghe"+".com/x/y")
	out, code := r.run(Options{})
	expect(t, out, code, 1, "message:1: enterprise-github-host")
}

func TestAuthorAndCommitterIdentityHits(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add readme", as("Test <alice"+at+"corp.test>"))
	out, code := r.run(Options{})
	expect(t, out, code, 1, " author: email-address")
	r.commit(map[string]string{"README.md": "changed\n"}, "Change readme", committedBy("Test <bob"+at+"corp.test>"))
	out, code = r.run(Options{Range: "HEAD^!"})
	expect(t, out, code, 1)
	if !strings.HasSuffix(lines(out)[0], " committer: email-address") {
		t.Fatalf("the first line is not the committer's hit:\n%s", out)
	}
}

func TestACommitNotYetPushedWithAForeignIdentityIsRefusedNamingTheRemedy(t *testing.T) {
	r := owned(t, projectIdentity)
	sha := r.commit(map[string]string{"README.md": "clean\n"}, "Add readme", as("agent <agent"+at+"example.com>"))
	out, code := r.run(Options{Range: "HEAD~1..HEAD"})
	expect(t, out, code, 1)
	found := matching(out, "foreign-identity")
	if got := before(found, ":"); !reflect.DeepEqual(got, []string{"commit " + short(sha) + " author", "commit " + short(sha) + " committer"}) {
		t.Fatalf("the hits are %v:\n%s", got, out)
	}
	expect(t, found[0], 0, 0, "'agent <agent"+at+"example.com>' is not the project identity 'mb <mb>'; set the project identity in the checkout (work_tickets.py sync",
		"git commit --amend --no-edit --reset-author")
	lacks(t, out, "remove them or add a reasoned entry")
	// History already pushed stays as it is: a full check and the project's own commits pass.
	if _, code := r.run(Options{}); code != 0 {
		t.Fatal("a full check refused the history")
	}
	if out, code := r.run(Options{Range: "HEAD~1"}); code != 0 {
		t.Fatalf("the project's own commit was refused:\n%s", out)
	}
}

func TestAForeignCommitterAloneIsRefusedAndARedactedIdentityNamesNoPerson(t *testing.T) {
	r := owned(t, projectIdentity)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add readme", committedBy("mb <bob"+at+"corp.test>"))
	out, code := r.run(Options{Range: "HEAD^!"})
	expect(t, out, code, 1)
	found := matching(out, "foreign-identity")
	if len(found) != 1 || !strings.Contains(found[0], " committer: foreign-identity ") {
		t.Fatalf("the hits are %v", found)
	}
	lacks(t, out, "corp.test")
}

func TestACommitGitHubMadePassesTheGateOnlyWhileLandingsAreSquashMerges(t *testing.T) {
	webFlow := "GitHub <noreply" + at + "github.com>"
	both := []string{"author", "committer"}
	for _, c := range []struct {
		origin, author, committer string
		squash, strict            []string
	}{
		// GitHub's squash merge of a pull request into main, for the owning account.
		{"https://github.com/alice/example.git", "Alice <123+alice" + at + noreply + ">", webFlow, nil, both},
		{"git" + at + "github.com:Alice/example.git", "alice <alice" + at + noreply + ">", webFlow, nil, both},
		// The project identity as author with GitHub's committer: a commit made on GitHub.
		{"https://github.com/alice/example.git", mb, webFlow, nil, []string{"committer"}},
		// Another account's noreply address stays foreign, as does the owner's off GitHub.
		{"https://github.com/alice/example.git", "Bob <456+bob" + at + noreply + ">", webFlow, []string{"author"}, both},
		{"https://github.com/alice/example.git", "Alice <alice" + at + "example.com>", webFlow, []string{"author"}, both},
		{"https://github.com/alice/example.git", "Alice <123+alice" + at + "noreply.github.com.example.com>", webFlow, []string{"author"}, both},
		{"https://github.com/alice/example.git", "Alice <123+alice" + at + noreply + ">", "", both, both},
		// Without an origin on github.com no account owns the repository.
		{"", "agent <agent>", webFlow, []string{"author"}, both},
		// The integrator's own landing commit: the project identity in both roles.
		{"https://github.com/alice/example.git", mb, "", nil, nil},
	} {
		for _, landing := range []string{"squash", "fast-forward"} {
			settings := projectIdentity
			if landing == "fast-forward" {
				settings += fastForward
			}
			r := owned(t, settings)
			if c.origin != "" {
				r.addRemote("origin", c.origin)
			}
			committer := c.committer
			if committer == "" {
				committer = c.author
			}
			r.commit(map[string]string{"README.md": "clean\n"}, "Squash the topic", by(c.author), committedBy(committer))
			out, code := r.run(Options{Range: "HEAD^!"})
			var roles []string
			for _, hit := range matching(out, "foreign-identity") {
				head, _, _ := strings.Cut(hit, ": ")
				roles = append(roles, head[strings.LastIndex(head, " ")+1:])
			}
			refused := c.squash
			if landing == "fast-forward" {
				refused = c.strict
			}
			if !reflect.DeepEqual(roles, refused) || (code == 1) != (len(refused) > 0) {
				t.Errorf("%s by %s, %s: refused %v (exit %d), want %v:\n%s", landing, c.author, committer, roles, code, refused, out)
			}
		}
	}
}

func TestAnUnknownLandingSettingStopsTheGate(t *testing.T) {
	r := owned(t, projectIdentity+"\n[integrate]\nlanding = \"rebase\"\n")
	out, code := r.run(Options{Range: "HEAD^!"})
	expect(t, out, code, 2, "[integrate] landing")
}

func TestAMessageWithAnyAddressFailsBothCommitGatesNamingNoAddress(t *testing.T) {
	for _, address := range []string{"alice" + at + "corp.test", "123+mb" + at + noreply, "noreply" + at + "github.com",
		"noreply" + at + "anthropic.com", "someone" + at + "example.com"} {
		r := owned(t, projectIdentity)
		text := "Land the topic\n\nReviewed with " + address + " and again " + address + "\n"
		sha := r.commit(map[string]string{"README.md": "clean\n"}, text)
		out, code := r.run(Options{Range: "HEAD^!"})
		found := matching(out, "message-address")
		if got := before(found, ": "); !reflect.DeepEqual(got, []string{"commit " + short(sha) + " message:3", "commit " + short(sha) + " message:3"}) {
			t.Fatalf("%s: the hits are %v:\n%s", address, got, out)
		}
		expect(t, found[0], 0, 0, "no e-mail address", "git commit --amend")
		expect(t, out, code, 1)
		lacks(t, out, address)
		message := filepath.Join(filepath.Dir(r.dir), "COMMIT_EDITMSG")
		writeFile(t, message, text)
		out, code = r.run(Options{MessageFile: message})
		expect(t, out, code, 1, "commit message:3: message-address")
		// A full check leaves history already pushed to the public list alone.
		full, _ := r.run(Options{})
		lacks(t, full, "message-address")
	}
}

func TestAMessageWithoutAnAddressPassesTheGates(t *testing.T) {
	r := owned(t, projectIdentity)
	r.commit(map[string]string{"README.md": "clean\n"}, "Integrate fix/topic: load se"+at+"se:work-model\n\nRelease: minor\n")
	out, code := r.run(Options{Range: "HEAD^!"})
	expect(t, out, code, 0)
}

func TestWithoutAProjectIdentityAnyGenericIdentityPassesTheGate(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	out, code := r.run(Options{Range: "HEAD^!"})
	expect(t, out, code, 0)
}

func TestAnIdentityWithoutAMailDomainIsGeneric(t *testing.T) {
	r := newRepo(t)
	r.name, r.email = "mb", "mb"
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	out, code := r.run(Options{})
	expect(t, out, code, 0)
	message := filepath.Join(filepath.Dir(r.dir), "COMMIT_EDITMSG")
	writeFile(t, message, "Change readme\n")
	out, code = r.run(Options{MessageFile: message})
	expect(t, out, code, 0)
	r.email = "mb" + at + "corp.test"
	out, code = r.run(Options{MessageFile: message})
	expect(t, out, code, 1, "commit author: email-address")
}

func TestAStagedScanReadsTheIndex(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	r.write("README.md", leak+"\n")
	r.add("README.md")
	r.write("README.md", "clean again\n")
	if out, code := r.run(Options{}); code != 0 {
		t.Fatalf("the working tree was refused:\n%s", out)
	}
	out, code := r.run(Options{Staged: true})
	expect(t, out, code, 1, "README.md:1:1: user-profile-path", "(1 files, 0 commits, se "+seHead[:7]+")")
}

func TestARevScanReadsTheCommitsTree(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"a.txt": leak + "\n"}, "Add files")
	r.commit(map[string]string{"a.txt": "clean\n"}, "Add files")
	out, code := r.run(Options{Rev: "HEAD~1", NoHistory: true})
	expect(t, out, code, 1, "a.txt:1:1: user-profile-path")
}

func TestAMessageFileScanLeavesItsCommentLinesOut(t *testing.T) {
	r := newRepo(t)
	message := filepath.Join(filepath.Dir(r.dir), "COMMIT_EDITMSG")
	writeFile(t, message, "Fix it\n# comment "+leak+"\nsee "+leak+"\n")
	out, code := r.run(Options{MessageFile: message})
	expect(t, out, code, 1, "(0 files, 1 commits, se "+seHead[:7]+")")
	if lines(out)[0] != "commit message:3: user-profile-path" {
		t.Fatalf("the first line:\n%s", out)
	}
}

func TestHistoryAndRangeExcludeEachOther(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{"README.md": "clean\n"}, "Add files")
	out, code := r.run(Options{History: "HEAD", Range: "HEAD"})
	expect(t, out, code, 2, "--range and --history exclude each other")
}

func TestAFullCheckLeavesTrackerReferencesInOldHistoryAlone(t *testing.T) {
	for _, reference := range []string{"#" + "1", "repo#" + "1", "owner/repo#" + "1"} {
		r := newRepo(t)
		r.commit(map[string]string{"a.txt": "a\n"}, "Old work ("+reference+")")
		if out, code := r.run(Options{}); code != 0 {
			t.Fatalf("a full check refused old history:\n%s", out)
		}
		out, code := r.run(Options{Range: "HEAD"})
		expect(t, out, code, 1, "tracker-reference '"+reference+"'")
	}
}

var (
	coAuthor = "Co-Authored-By: Bot <bot" + at + "example.com>"
	session  = "Claude-Session: https://session.example.com/s1"
)

func TestTheMessageGateRefusesAnAttributionTrailer(t *testing.T) {
	for _, c := range []struct{ trailer, key string }{
		{coAuthor, "Co-Authored-By"}, {"co-authored-by: Bot", "co-authored-by"}, {session, "Claude-Session"},
	} {
		r := newRepo(t)
		message := filepath.Join(filepath.Dir(r.dir), "msg")
		writeFile(t, message, "Add file\n\nBody\n\n"+c.trailer+"\n")
		out, code := r.run(Options{MessageFile: message})
		expect(t, out, code, 1, "commit message:5: attribution-trailer '"+c.key+":'",
			"commits carry no attribution trailers", "reword the message before committing")
	}
}

func TestTheMessageGatePassesACleanMessage(t *testing.T) {
	r := newRepo(t)
	message := filepath.Join(filepath.Dir(r.dir), "msg")
	writeFile(t, message, "Add file\n\nThe co-authored-by rule is named in prose.\n")
	out, code := r.run(Options{MessageFile: message})
	expect(t, out, code, 0)
}

func TestTheRangeGateRefusesUnpushedTrailersAndLeavesPublishedOnes(t *testing.T) {
	r := newRepo(t)
	r.addRemote("origin", "")
	r.commit(map[string]string{"a.txt": "a\n"}, "Published work\n\n"+coAuthor)
	r.push("origin", "main")
	unpushed := "HEAD --not --remotes"
	if out, code := r.run(Options{Range: unpushed}); code != 0 {
		t.Fatalf("a published trailer was refused:\n%s", out)
	}
	sha := r.commit(map[string]string{"b.txt": "b\n"}, "New work\n\n"+session)
	out, code := r.run(Options{Range: unpushed})
	expect(t, out, code, 1)
	found := matching(out, "attribution-trailer")
	if len(found) != 1 {
		t.Fatalf("the hits are %v", found)
	}
	expect(t, found[0], 0, 0, "commit "+short(sha)+" message:3: attribution-trailer 'Claude-Session:'", "git commit --amend")
}

// shallow is four commits, of which a clone of depth 2 holds the last two.
func shallow(t *testing.T) *fakeRepo {
	r := newRepo(t)
	var shas []string
	for i := range 4 {
		shas = append(shas, r.commit(map[string]string{"f" + string(rune('0'+i)) + ".txt": "x\n"}, "Change"))
	}
	r.shallow[shas[2]] = true
	return r
}

func TestARangeBeyondAShallowCloneIsRefusedNamingTheRemedy(t *testing.T) {
	r := shallow(t)
	out, code := r.run(Options{Range: "HEAD"})
	expect(t, out, code, 2, "reaches beyond the fetched history of this shallow clone", "git fetch --unshallow")
}

func TestARangeWithinAShallowClonePasses(t *testing.T) {
	r := shallow(t)
	out, code := r.run(Options{Range: "HEAD~1..HEAD"})
	expect(t, out, code, 0, ", 1 commits,")
}
