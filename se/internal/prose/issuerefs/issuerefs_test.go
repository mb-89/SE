package issuerefs

import (
	"strings"
	"testing"

	"se/internal/msg"
)

func rules(fs []msg.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule)
	}
	return out
}

// I-T1: a repository document that needs an issue to make sense is a warning.
// serves: IF6
func TestARepositoryDocumentThatNeedsAnIssueToMakeSenseIsAWarning(t *testing.T) {
	fs := Check("a.md", []byte("Title\n\nSee #12 for the rule.\n"))
	if len(fs) != 1 || fs[0].Rule != "chk-021" || fs[0].Severity != "warning" || fs[0].Line != 3 {
		t.Fatalf("got %+v", fs)
	}
	if fs[0].ID != "chk-021@a.md:3" {
		t.Fatalf("id %q", fs[0].ID)
	}
}

// I-T2: a bare reference is a warning.
// serves: IF6
func TestABareReferenceIsAWarning(t *testing.T) {
	doc := "- #12\n\n| A | B |\n|---|---|\n| https://github.com/o/r/issues/7 | x |\n"
	fs := Check("a.md", []byte(doc))
	got := rules(fs)
	if len(got) != 2 || got[0] != "chk-022" || got[1] != "chk-022" {
		t.Fatalf("got %+v", fs)
	}
	if fs[0].Line != 1 || fs[1].Line != 5 {
		t.Fatalf("lines %d %d", fs[0].Line, fs[1].Line)
	}
}

// I-T3: a reference beside a statement passes.
// serves: IF6
func TestAReferenceBesideAStatementPasses(t *testing.T) {
	for _, s := range []string{"Values live in memory (#2649).", "Values now live in memory (#2649).",
		"Fixed in o/r#4 and GH-5 as well as the memory rule."} {
		if fs := Check("a.md", []byte(s+"\n")); len(fs) != 0 {
			t.Errorf("%q: %+v", s, fs)
		}
	}
}

// I-T4: code is skipped.
// serves: IF6
func TestCodeIsSkipped(t *testing.T) {
	doc := "---\nrefs: [\"#12\"]\n---\nUse `see #12` here in the text.\n\n```\nsee #12\n- #12\n```\n\n~~~\n#13\n~~~\n"
	if fs := Check("a.md", []byte(doc)); len(fs) != 0 {
		t.Fatalf("got %+v", fs)
	}
}

// I-T5: no issue, no finding.
// serves: IF6
func TestNoIssueNoFinding(t *testing.T) {
	doc := "See step 3 for the rule.\n\nSee [setup](#setup) for the rule.\n\nSee step#3 and abc#12 here.\n"
	if fs := Check("a.md", []byte(doc)); len(fs) != 0 {
		t.Fatalf("got %+v", fs)
	}
}

// I-T6: each finding has four parts (Q5).
// serves: IF6
func TestEachFindingHasFourParts(t *testing.T) {
	for _, d := range []string{"See #12 for the rule.\n", "- #12\n"} {
		fs := Check("a.md", []byte(d))
		if len(fs) != 1 {
			t.Fatalf("%q: %+v", d, fs)
		}
		f := fs[0]
		if f.Type != "finding" || f.V != msg.Version("finding") || f.Path != "a.md" {
			t.Errorf("shape %+v", f)
		}
		for name, v := range map[string]string{"cause": f.Cause, "expectation": f.Expectation, "remedy": f.Remedy, "link": f.Link} {
			if strings.TrimSpace(v) == "" {
				t.Errorf("%q: no %s", d, name)
			}
		}
		if !strings.Contains(f.Cause, "#12") || f.Link != "se help "+f.Rule {
			t.Errorf("cause %q link %q", f.Cause, f.Link)
		}
		if !strings.Contains(f.Remedy, "pointer") {
			t.Errorf("remedy %q", f.Remedy)
		}
	}
}

// I-T7: no network. Check takes no port and reads no issue: it is a pure function.
// serves: IF6
func TestNoNetwork(t *testing.T) {
	var f func(string, []byte) []msg.Finding = Check
	if len(f("a.md", []byte("See #12 for the rule.\n"))) != 1 {
		t.Fatal("no finding")
	}
}

// serves: IF6
func TestOneFindingPerSentenceAndSortedByLine(t *testing.T) {
	fs := Check("a.md", []byte("Per #1, see #2 now.\n\n- #3\n"))
	if len(fs) != 2 || fs[0].Line != 1 || fs[1].Line != 3 {
		t.Fatalf("got %+v", fs)
	}
}

// serves: IF6
func TestForgeURLs(t *testing.T) {
	fs := Check("a.md", []byte("Details in https://github.com/o/r/pull/9 for you.\n"))
	if len(fs) != 1 || fs[0].Rule != "chk-021" {
		t.Fatalf("got %+v", fs)
	}
}

// serves: IF6
func TestAFileAnchorIsNoIssue(t *testing.T) {
	if fs := Check("a.md", []byte("The text is in dir/file.md#3 of the repository.\n")); len(fs) != 0 {
		t.Fatalf("got %+v", fs)
	}
}

// serves: IF6
func TestAWrappedSentenceIsOneSentence(t *testing.T) {
	doc := "Values now live in the memory of the\nhub (#2649).\n"
	if fs := Check("a.md", []byte(doc)); len(fs) != 0 {
		t.Fatalf("got %+v", fs)
	}
}

// serves: IF6
func TestALinkThatWrapsOverTwoLinesIsOneLink(t *testing.T) {
	doc := "That bug is open ([#114455](https://github.com/o/r/issues/114455), duplicate\n" +
		"[#116561](https://github.com/o/r/issues/116561)). Run 2 did not test project threads again.\n"
	fs := Check("a.md", []byte(doc))
	for _, f := range fs {
		t.Errorf("got %s: %s", f.ID, f.Cause)
	}
}

// A message of the agent: an ID of SE is a reference there too, unless the person used it or its meaning stands in the message.
// serves: F32.h, IF6
func TestAMessage(t *testing.T) {
	for text, want := range map[string]int{
		"Next is F32.d.": 1, "It breaks chk-009.": 1, "It uses sha-256.": 0, "Next is #7.": 0, "Next is #8.": 1,
		"F32.d, the shape of a text, is met. Next is F32.d.": 0, "It comes from #8 (the slow search).": 0,
	} {
		if got := Message(text, []string{"#7"}); len(got) != want {
			t.Errorf("%q: %v; want %d", text, got, want)
		}
	}
	if got := Refs("Take #7 and F32.d, not sha-256."); len(got) != 2 {
		t.Errorf("the references are %v; want two", got)
	}
}
