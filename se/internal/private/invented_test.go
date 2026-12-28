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

// F54.d: each kind of a real secret stops a send. The first ones have a form of their own, or a long random value: they stop it in
// a test too. The others are known by the place where they stand, and in a test such a short value is made up.
func TestEachKindOfSecretStops(t *testing.T) {
	const mixed = "q7Zt2LmXv9KcR4sWb1NyE8uHd3PfJ6Ga5TkQ"
	everywhere := map[string]string{
		"GitHub token": "ghp_" + mixed, "GitHub token of an app": "ghs_" + mixed, "GitHub token with rights": "github_pat_" + "11A" + mixed,
		"GitLab token": "glpat-" + mixed[:20], "Slack token": "xoxb-" + "2718281828-" + mixed[:24], "npm token": "npm_" + mixed, "Hugging Face token": "hf_" + mixed,
		"AWS key": "AKIA" + "QZ7M2XW9KD4RTB6P", "AWS key for a time": "ASIA" + "QZ7M2XW9KD4RTB6P",
		"Google key": "AIza" + mixed[:33] + "_a", "Google key with a line": "AIza" + "a_" + mixed[:33], "sk- key": "sk-" + mixed,
		"JSON web token": "eyJ" + "hbGciOiJIUzI1NiJ9" + ".eyJ" + "zdWIiOiI0MiJ9" + ".Zk4Lw8TnQb1V-a", "private key": "-----BEGIN RSA PRIVATE " + "KEY-----\n" + mixed + mixed[:20] + "\n",
		"header": "Authorization: Bearer " + mixed, "header with a key": "X-Api-Key: " + mixed, "long value": "TOKEN=" + mixed, "long flag": "--token " + mixed,
	}
	place := map[string]string{
		"password": "PASSWORD=hunter22", "flag": "--password hunter22", "login of an address": "https://jroe:hunter22@git.corp.net/r", "login of curl": "curl -u jroe:hunter22 x",
		"short key in a header": "X-Api-Key: abd123dff456gkk",
	}
	for _, p := range []string{"src/a.go", "src/a_test.go"} {
		for kind, line := range everywhere {
			if !stops(Public(), p, line) {
				t.Errorf("%s: a %s goes out", p, kind)
			}
		}
	}
	for kind, line := range place {
		if !stops(Public(), "src/a.go", line) {
			t.Errorf("a %s goes out", kind)
		}
		if stops(Public(), "src/a_test.go", line) {
			t.Errorf("a made-up %s in a test stops a send", kind)
		}
	}
}

// The forms of an assignment in code and data, and the values that stand for a secret and are none.
func TestAssignedSecretsStop(t *testing.T) {
	const mixed = "q7Zt2LmXv9KcR4sWb1NyE8uHd3PfJ6Ga5TkQ"
	for _, line := range []string{`password = "S3cr3tPassw0rd9x"`, `apiKey := "` + mixed + `"`, `API_KEY = '` + mixed + `'`, `const token = "` + mixed + `"`,
		"aws_secret_access_key = " + mixed, `{"password": "hunter22"}`, "password: Hunter22xx", "DB_PASS=" + mixed, "sk_live_" + mixed, "xapp-" + "1-" + mixed,
		"SG." + mixed[:22] + "." + mixed, "GOCSPX-" + mixed[:28], "ya29." + mixed, "dop_v1_" + mixed, "pypi-" + mixed,
		"-----BEGIN PGP PRIVATE " + "KEY BLOCK-----\n" + mixed + mixed[:20] + "\n"} {
		if !stops(Public(), "src/a.go", line) {
			t.Errorf("%q goes out", line)
		}
	}
	for _, line := range []string{"WORKDIR /home/node/app", "/home/ubuntu/x", "/home/vscode/y", "key: npm-cache-v2-node20", `"key": "chapter-12-section"`, "POSTGRES_PASSWORD=postgres",
		"postgres://postgres:postgres@localhost:5432/db", "PASSWORD=changeme", "--token YOUR_TOKEN_HERE", "security@github.com", `password = os.Getenv("DB_PASSWORD_2")`, `token := readToken(path, 20)`} {
		if stops(Public(), "src/a.go", line) {
			t.Errorf("%q stops a send", line)
		}
	}
}

// A long line full of finds costs no more than its length.
func TestManyFindsInOneLine(t *testing.T) {
	text := strings.Repeat("a.b@corp.net,", 20000) + "\nx\n  j.roe@corp.net"
	_, hits := Public().Scrub(text)
	if last := hits[len(hits)-1]; len(hits) != 20001 || last.Line != 3 || last.Column != 3 || hits[2].Column != 27 {
		t.Errorf("%d hits, the third %+v, the last %+v", len(hits), hits[2], last)
	}
}
