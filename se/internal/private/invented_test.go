package private

import (
	"strings"
	"testing"

	sio "se/internal/io"
)

// The signs of these tokens are random, and nobody holds them: each is put together, so that no scanner takes it for a real one.
var (
	randomHex  = "9f3c71e0b8a45d26" + "c07e18fb5a92d364"
	githubForm = "ghp_" + "q7Zt2LmXv9KcR4sWb1Ny" + "E8uHd3PfJ6Ga5TkQ"
)

const target = "https://github.com/o/r"

// stops says whether the line, added to the file p, stops a push.
func stops(l *List, p, line string) bool {
	return l.Send(target, []Text{{At: p, Path: p, Line: 1, Body: line}}) != nil
}

// F54.d: an invented name or token stops no send, in no file; the check that takes private data out of a text still takes it.
func TestInventedPassesASend(t *testing.T) {
	for _, line := range []string{
		"mail jane.roe@mailbox.test or j@corp.invalid", "jane@sub.example.net",
		"git clone https://x@github.com/o/r", "curl -d@body.json", "@slow\\n@pytest.mark.slow", "install.version@se.yaml: old",
		"cp a /home/p/x", `C:\Users\u\AppData`, "/home/../etc/hosts", "/home/.se/modules",
		"key: finding.tst-004", "sorts: [{ key: lead[0].key, dir: 1 }]", "login(password=options.password)", "get(url, token=access_token)", "x(api_key=read_it(1))", "Authorization: TPM2BData{", "Secret: &oauth2.Token{", "a single-token option", "/home/runner/work/x",
		"Authorization: Bearer " + strings.Repeat("ab", 32), "ghp_" + strings.Repeat("a1", 18), "sk-" + strings.Repeat("x", 30) + "1", "AKIA" + "IOSFODNN7" + "EXAMPLE",
		"ghp_" + "abcdefghijklmnopqrstuvwxyz0123456789", "-----BEGIN PRIVATE " + "KEY-----\nabc\n-----END PRIVATE " + "KEY-----", `if strings.Contains(s, "-----BEGIN PRIVATE ` + `KEY-----") {`,
	} {
		if stops(Public(), "src/a.go", line) {
			t.Errorf("%q stops a send", line)
		}
	}
	for _, line := range []string{"mail jane.roe@mailbox.test", "ghp_" + strings.Repeat("a1", 18)} {
		if _, hits := Public().Scrub(line); len(hits) == 0 {
			t.Errorf("%q stays in a report", line)
		}
	}
}

// F54.d: what can be real stops a send, in each file but a test.
func TestRealStopsASend(t *testing.T) {
	for _, line := range []string{
		"mail jane.roe@corp.net", "j.roe@mail.firm.local", "j.roe@firm.corp", "see /home/jroe/x", `C:\Users\jroe\x`, "clone rotor.ghe.com/team", `open \\krwlab07\share\x`,
		"DB_PASSWORD=hunter22 make", "password=swordfish", "deploy --token hunter22abc", "https://x:hunter22@git.corp.net/r", "Authorization: Bearer " + randomHex, "token: " + randomHex,
		githubForm, "sk-" + randomHex, "-----BEGIN PRIVATE " + "KEY-----\n" + randomHex + "Zk4Lw8TnQb1VxYp6" + "\n-----END PRIVATE " + "KEY-----",
	} {
		if !stops(Public(), "src/a.go", line) {
			t.Errorf("%q goes out", line)
		}
	}
}

// F54.d: a test holds made-up names and passwords. Only a real form of a key, a random token, a term of the private list and the
// name of the person's own home folder stop a send there.
func TestTestFilesReadMildly(t *testing.T) {
	l := listOf(t, "Kestrel Rotor\n")
	l.user = "Jroe"
	mild := []string{"mail jane.roe@corp.net", "/home/anna/x", "rotor.ghe.com/team", `\\krwlab07\share\x`, "DB_PASSWORD=hunter22 make", "Bearer abc123def456ghi", "https://x:hunter22@h/r"}
	hard := []string{githubForm, "sk-" + randomHex, "Authorization: Bearer " + randomHex, "with Kestrel Rotor", "/home/jroe/x", `C:\Users\jroe\x`}
	for _, p := range []string{"se/a_test.go", "tests/test_a.py", "web/a.spec.ts", "a/testdata/x.json", "se/fixtures/x.yaml", "se/examples.cue", "docs/examples/a.md", "conftest.py", "src/ATest.java"} {
		for _, line := range mild {
			if stops(l, p, line) {
				t.Errorf("%s: %q stops a send", p, line)
			}
		}
		for _, line := range hard {
			if !stops(l, p, line) {
				t.Errorf("%s: %q goes out", p, line)
			}
		}
	}
	for _, p := range []string{"src/latest.go", "contest/a.py", "attestation.md", "", "docs/protest.md"} {
		if !stops(l, p, mild[0]) {
			t.Errorf("%q reads as a test", p)
		}
	}
}

// The file of an added line decides how it is read; the name of the file itself is read as each other text.
func TestTextsOfNameTheirFile(t *testing.T) {
	c := sio.Sent{Commit: sio.Commit{ID: "1a2b3c4d", Message: "Fix"}, Adds: []sio.Added{{Path: "a_test.go", Line: 1, Text: "jane.roe@corp.net"}}}
	if err := Public().Send(target, TextsOf(c)); err != nil {
		t.Error(err)
	}
	c.Adds[0].Path = "jane.roe@corp.net/a_test.go"
	if Public().Send(target, TextsOf(c)) == nil {
		t.Error("an address in the name of a file goes out")
	}
}
