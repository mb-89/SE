package publiccheck

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// Leaky sample values are assembled from fragments, so this file itself passes the check.
var positive = map[string][]string{
	"user-profile-path": {
		"C:" + bs + "Users" + bs + "alice" + bs + "repo",
		"d:" + "/users/alice/repo",
		"C:" + bs + bs + "Users" + bs + bs + "alice",
		"/" + "home/alice/repo",
		"/" + "Users/alice/Documents",
	},
	"email-address": {
		"alice" + at + "corp.test",
		"Alice.Smith+x" + at + "mail.corp.test",
		"alice" + at + "github.com",
		"alice" + at + "anthropic.com",
		"noreply" + at + "mail.github.com",
	},
	"enterprise-github-host": {
		"https://acme" + ".ghe" + ".com/org/repo",
		"git" + at + "code.acme" + ".ghe" + ".com:org/repo",
	},
	"unc-machine-name": {
		bs + bs + "fileserver01" + bs + "share",
		`"` + strings.Repeat(bs, 4) + "fileserver01" + bs + bs + `share"`,
	},
}

var negative = map[string][]string{
	"user-profile-path": {
		"C:" + bs + "Users" + bs + "<name>" + bs + "repo",
		"C:" + bs + "Users" + bs + "%USERNAME%",
		"C:" + bs + "Users" + bs + "Public" + bs + "Documents",
		"/" + "home/<name>",
		"/" + "home/user/repo",
		"/" + "Users/{name}/x",
		"https://site.test/home/about",
	},
	"email-address": {
		"12345+someone" + at + "users.noreply.github.com",
		"noreply" + at + "github.com",
		"noreply" + at + "anthropic.com",
		"Claude <noreply" + at + "anthropic.com>",
		"alice" + at + "example.com",
		"bob" + at + "mail.example.org",
		"git" + at + "github.com:owner/repo",
		"package" + at + "1.2.3",
	},
	"enterprise-github-host": {
		"*" + ".ghe" + ".com",
		"github.com/org/repo",
	},
	"unc-machine-name": {
		bs + bs + "?" + bs + "C:" + bs + "long",
		bs + bs + "." + bs + "pipe" + bs + "x",
		bs + bs + "localhost" + bs + "c$",
		bs + bs + "<server>" + bs + "share",
		"C:" + bs + bs + "tools" + bs + bs + "x",
		`"` + bs + bs + `n"`,
		// JSON-escaped control characters and backslashes in source text, not UNC paths.
		`"%%` + bs + bs + "nkept" + bs + bs + `n%%"`,
		`"%%` + bs + bs + "tkept" + bs + bs + `t%%"`,
		`"%%` + bs + bs + "rkept" + bs + bs + `r%%"`,
		`"%%` + strings.Repeat(bs, 4) + "kept" + strings.Repeat(bs, 4) + `%%"`,
	},
}

func labelSet(text string) map[string]bool {
	found := map[string]bool{}
	for _, label := range Labels(text, Generic) {
		found[label] = true
	}
	return found
}

func TestTheRulesAreThePublicListsLabelsAndTheCommitGates(t *testing.T) {
	want := append(PublicLabels(), "tracker-reference", "attribution-trailer", "message-address")
	got := Rules()
	if len(got) != len(want) {
		t.Fatalf("rules %v, want each of %v once", got, want)
	}
	seen := map[string]bool{}
	for _, rule := range got {
		seen[rule] = true
	}
	for _, rule := range want {
		if !seen[rule] {
			t.Fatalf("rules %v lack %s", got, rule)
		}
	}
}

func TestEachPublicTermFindsItsSamples(t *testing.T) {
	for label, texts := range positive {
		for _, text := range texts {
			if !labelSet("prefix " + text + " suffix")[label] {
				t.Errorf("%s does not find %q", label, text)
			}
		}
	}
}

func TestEachPublicTermIgnoresItsGenericSamples(t *testing.T) {
	for label, texts := range negative {
		for _, text := range texts {
			if labelSet("prefix " + text + " suffix")[label] {
				t.Errorf("%s finds %q", label, text)
			}
		}
	}
}

func TestEachTermsHintMatchesWhereverItsRegexDoes(t *testing.T) {
	for _, texts := range positive {
		for _, text := range texts {
			for _, p := range Generic {
				if len(Matches(text, []Pattern{{Label: p.Label, Regex: p.Regex, Accept: p.Accept}})) > 0 && !p.worth(text) {
					t.Errorf("the hint of %s misses %q", p.Label, text)
				}
			}
		}
	}
}

func TestThePublicListIsTheDataFileBuiltIn(t *testing.T) {
	var data struct {
		Term []struct{ Label, Regex string } `toml:"term"`
	}
	if err := toml.Unmarshal([]byte(termsFile), &data); err != nil {
		t.Fatal(err)
	}
	var labels, regexes, ownLabels, ownRegexes []string
	for _, term := range data.Term {
		labels, regexes = append(labels, term.Label), append(regexes, term.Regex)
	}
	for _, p := range Generic {
		ownLabels, ownRegexes = append(ownLabels, p.Label), append(ownRegexes, p.Regex.String())
	}
	if !reflect.DeepEqual(labels, ownLabels) || !reflect.DeepEqual(regexes, ownRegexes) {
		t.Fatalf("the patterns %v are not the data file's %v", ownLabels, labels)
	}
}

func TestTrackerReferences(t *testing.T) {
	cases := []struct {
		text  string
		found []string
	}{
		{"Worker role (" + "#593, requirement 3)", []string{"#593"}},
		{"See GH" + "-12 and #7", []string{"GH-12", "#7"}},
		{"Fixes https://github.com/o/r/" + "issues/8", []string{"https://github.com/o/r/issues/8"}},
		{"Port the C# client; #include <stdio.h>; issue #x", nil},
		{"Escape &" + "#39; and color #fff", nil},
		{"Integrate fix/breaking-release-without-" + "gh-20261106: release kind", nil},
		{"Branch issue_" + "gh-3 and fix/" + "gh-4", nil},
		{"GH" + "-12", []string{"GH-12"}},
		{"gh" + "-12", []string{"gh-12"}},
		{"(GH" + "-12)", []string{"GH-12"}},
		{"As obs" + "#627 showed", []string{"obs#627"}},
		{"Fix SE" + "#874, then o-1/my.repo" + "#9.", []string{"SE#874", "o-1/my.repo#9"}},
		{"(repo" + "#1)", []string{"repo#1"}},
		{"F" + "#6 and C" + "#5 stay, as do ab" + "#12x and a/b" + "#c", nil},
	}
	for _, c := range cases {
		var found []string
		for _, r := range TrackerReferences(c.text) {
			found = append(found, r.Text)
		}
		if !reflect.DeepEqual(found, c.found) {
			t.Errorf("%q: %v, want %v", c.text, found, c.found)
		}
	}
}
