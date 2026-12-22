package checks

import (
	"fmt"
	"strings"
	"testing"
)

// texts gives "<id>@<line>=<text>" of each requirement of the page.
func textsOf(md string) string {
	var out []string
	for _, r := range requirementsIn("docs/requirements.md", []byte(md)) {
		out = append(out, fmt.Sprintf("%s@%d=%s", r.ID, r.Line, r.Text))
	}
	return strings.Join(out, "; ")
}

// A requirement is a line, a table row or a section with an ID. A new wrap, a move to another line and a change of a
// status column leave its text as it is; an ID in a code block or in the middle of a paragraph is no requirement.
func TestRequirementsOfAPage(t *testing.T) {
	for md, want := range map[string]string{
		"- R1: a day costs at most 15 euros\n":                                                     "R1@1=a day costs at most 15 euros",
		"# Fees\n\n* **R1:** a day costs\n  at most   15 euros\n\n* R2 - no fee\n":                 "R1@3=a day costs at most 15 euros; R2@6=no fee",
		"R1. A day costs\nat most 15 euros.\n\nR1 is hard.\n":                                      "R1@1=A day costs at most 15 euros.",
		"| ID | Requirement | Status |\n|---|---|---|\n| REQ-FEE-01 | At most 15 euros | open |\n": "REQ-FEE-01@3=At most 15 euros",
		"### F31.a Trace\n\nEach one\ntraces.\n\n### F31.b Gap\n\nx\n":                             "F31.a@1=Trace Each one traces.; F31.b@6=Gap x",
		"```\n- R1: an example\n```\ntext that names\nR2: in the middle\n":                         "",
		"- UTF-8 is the encoding\n":                                                                "",
		"---\nid: F12\nkind: requirement\n---\n\nSE shall do.\n":                                   "F12@6=SE shall do.",
		"---\nid: D1\nkind: element\n---\n\nA design.\n":                                           "",
	} {
		if got := textsOf(md); got != want {
			t.Errorf("%q\n got  %s\n want %s", md, got, want)
		}
	}
}

// servedBy gives "<test>=<ids>" of each test of the file.
func servedBy(p, code string) string {
	var out []string
	for _, x := range testsIn(p, []byte(code)) {
		out = append(out, x.ID+"="+strings.Join(x.Serves, ","))
	}
	return strings.Join(out, "; ")
}

// A test names the requirement in a comment line: above it, in it, or in its file outside every test (then each test
// of the file). Both words count, in any letter case (serves, traces).
func TestTestsOfAFile(t *testing.T) {
	for _, c := range []struct{ p, code, want string }{
		{"tests/test_fee.py", "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n\n\nclass TestFree:\n    def test_free(self):\n        # traces: R2, R3\n        assert fee(0) == 0\n\ndef test_other():\n    pass\n",
			"tests/test_fee.py::test_max=R1; tests/test_fee.py::TestFree::test_free=R2,R3; tests/test_fee.py::test_other="},
		{"fee_test.go", "package fee\n\n// TestMax checks it.\n// Serves: R1\nfunc TestMax(t *testing.T) {\n\tx()\n}\n\nfunc TestB(t *testing.T) { y() }\n",
			"fee_test.go::TestMax=R1; fee_test.go::TestB="},
		{"fee.test.js", "// serves: R9\ndescribe('fee', () => {\n  // serves: R1\n  test('has a max', () => {\n    a();\n  });\n  it(\"b\", () => b());\n});\n",
			"fee.test.js::has a max=R9,R1; fee.test.js::b=R9"},
		{"tests/fee.rs", "// serves: R1\n#[test]\nfn max() {}\n", "tests/fee.rs=R1"},
		{"src/fee.py", "# serves: R1\ndef fee(h): return 1\n", ""}, // no test file
	} {
		if got := servedBy(c.p, c.code); got != c.want {
			t.Errorf("%s\n got  %s\n want %s", c.p, got, c.want)
		}
	}
}

// The hash of a test is its own lines and what it uses of its file: a change of another test leaves it, a change of
// a value it uses changes it.
func TestHashOfATest(t *testing.T) {
	hash := func(max, a, b string) string {
		return testsIn("test_fee.py", []byte("MAX = "+max+"\n\n# serves: R1\ndef test_a():\n    assert fee() == "+a+"\n\ndef test_b():\n    assert "+b+"\n"))[0].Hash
	}
	base := hash("15", "MAX", "1")
	if hash("15", "MAX", "2") != base {
		t.Error("a change of another test changed the hash")
	}
	if hash("20", "MAX", "1") == base {
		t.Error("a change of a value the test uses did not change the hash")
	}
	if hash("15", "15", "1") == hash("20", "15", "2") && hash("15", "15", "1") != hash("20", "15", "1") {
		t.Error("a value the test does not use changed the hash")
	}
}
