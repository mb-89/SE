package private

import (
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"se/internal/msg"
)

// The private data of these tests is made up: no real person, employer, machine or address.
const seededList = `# made-up private terms of the tests
Jane Roe
Kestrel Rotor Works
krw-lab-\d+
jroe@kestrel-rotor\.test
`

// seeded are the made-up private values the tests plant; none may be left after the check.
func seeded() []string {
	return []string{"Jane Roe", "Kestrel Rotor Works", "KRW-LAB-07", "jroe@kestrel-rotor.test",
		"jane.roe@mailbox.test", `C:\Users\jroe`, "/home/jroe"}
}

func seededListT(t *testing.T) *List {
	t.Helper()
	l, err := ParseList(seededList)
	if err != nil {
		t.Fatalf("ParseList: %v", err)
	}
	return l
}

// leftover names the seeded values still in text.
func leftover(text string) []string {
	var out []string
	for _, s := range seeded() {
		if strings.Contains(strings.ToLower(text), strings.ToLower(s)) {
			out = append(out, s)
		}
	}
	return out
}

// T1 (card): a seeded private item is removed from a field report, an issue text and a commit message.
func TestSeededItemIsRemoved(t *testing.T) {
	l := seededListT(t)
	texts := map[string]string{
		"field report": "# Field report WP-12\n\nJane Roe ran the rig on KRW-LAB-07 at Kestrel Rotor Works.\n" +
			"The log is in C:\\Users\\jroe\\rig\\log.txt; ask jroe@kestrel-rotor.test.\n",
		"issue": "The build fails on krw-lab-07: /home/jroe/se/go.mod is missing. Reported by jane.roe@mailbox.test.",
		"commit": "Fix the rig start for Kestrel Rotor Works\n\nJane Roe saw it.\n\n" +
			"Co-Authored-By: Claude <noreply@anthropic.com>\n",
	}
	for kind, text := range texts {
		out, hits := l.Scrub(text)
		if left := leftover(out); len(left) > 0 {
			t.Errorf("%s: %v left in %q", kind, left, out)
		}
		if len(hits) == 0 || !strings.Contains(out, "<") {
			t.Errorf("%s: no hit or no <label> in %q", kind, out)
		}
	}
	out, _ := l.Scrub(texts["commit"])
	if !strings.Contains(out, "noreply@anthropic.com") {
		t.Errorf("the service address of the attribution line is gone: %q", out)
	}
}

// T3: the public patterns hold with no private list.
func TestPublicPatterns(t *testing.T) {
	for text, label := range map[string]string{
		`see C:\Users\jroe\x.txt`:                                     "user-profile-path",
		"see c:/users/jroe/x.txt":                                     "user-profile-path",
		"see /home/jroe/x and /Users/jroe/y":                          "user-profile-path",
		"mail jane.roe@mailbox.test today":                            "email-address",
		"clone from rotor.ghe.com/team/rig":                           "enterprise-github-host",
		`open \\krwlab07\share\x`:                                     "unc-machine-name",
		"push to https://code.rotor.ghe.com/x":                        "enterprise-github-host",
		"ls /c/Users/jroe/x":                                          "user-profile-path",
		"ls /mnt/c/Users/jroe/x":                                      "user-profile-path",
		"PATH=/bin:/home/jroe/bin":                                    "user-profile-path",
		"cat ~/.claude/projects/-home-jroe-rig/x.jsonl":               "user-profile-path",
		"cat ~/.claude/projects/C--Users-jroe-rig/x.md":               "user-profile-path",
		"curl -H 'Authorization: Bearer abc123def456ghi'":             "secret",
		"curl -H 'X-Api-Key: abc123def456ghi'":                        "secret",
		"git clone https://x:hunter22@localhost/r.git":                "secret",
		"curl -u jane:hunter22 https://code.test":                     "secret",
		"deploy --token hunter22abc":                                  "secret",
		"DB_PASSWORD=hunter22 make":                                   "secret",
		"key ghp_" + strings.Repeat("a1", 18):                         "secret",
		"key sk-" + strings.Repeat("a1", 18):                          "secret",
		"-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----": "secret",
	} {
		out, hits := Public().Scrub(text)
		if len(hits) == 0 || hits[0].Label != label || !strings.Contains(out, "<"+label+">") {
			t.Errorf("%q: %q %+v; want label %s", text, out, hits, label)
		}
		shown := "`" + out + "` |"
		if again, _ := Public().Scrub(shown); again != shown {
			t.Errorf("%q: a second check changes %q to %q", text, shown, again)
		}
	}
}

// T4: generic names, placeholders and service addresses stay.
func TestGenericNamesStay(t *testing.T) {
	for _, text := range []string{
		"cd /home/user/SE", `C:\Users\Public\x`, `C:\Users\<name>\x`, "/home/$USER/x", "<name>@example.com",
		"a@example.org", "noreply@anthropic.com", "noreply@github.com", "git@github.com:mb-89/SE.git",
		"12345+someone@users.noreply.github.com", `\\localhost\c$`, "plain text",
		"see https://example.org/home/jroe/page", "cat ~/.claude/projects/-home-user-SE/x.jsonl",
		"curl -H 'Authorization: Bearer $TOKEN'", "deploy --token=${TOKEN}", "docker run -u 1000:1000 x",
		"A token names a session. The secret stays: it has a basic understanding.", "https://example.org:8080/a@b",
	} {
		out, hits := Public().Scrub(text)
		if len(hits) != 0 || out != text {
			t.Errorf("%q: %q %+v; want it unchanged", text, out, hits)
		}
	}
}

// T5: hits and refusals hold no matched text.
func TestHitsHoldNoText(t *testing.T) {
	l := seededListT(t)
	_, hits := l.Scrub("line one\nJane Roe at KRW-LAB-07")
	if len(hits) != 2 {
		t.Fatalf("hits: %+v; want 2", hits)
	}
	if hits[0].Line != 2 || hits[0].Column != 1 || hits[0].Label != LabelPrivate {
		t.Errorf("the first hit: %+v; want line 2, column 1, %s", hits[0], LabelPrivate)
	}
	b, _ := json.Marshal(hits)
	if len(leftover(string(b))) > 0 {
		t.Errorf("the hits hold the text: %s", b)
	}
}

// T6: the form of the private list.
func TestListForm(t *testing.T) {
	l, err := ParseList("# comment\n\n  \noff:email-address  # the team's addresses are public\nKestrel\n")
	if err != nil {
		t.Fatalf("ParseList: %v", err)
	}
	out, _ := l.Scrub("mail jane.roe@mailbox.test at kestrel")
	if !strings.Contains(out, "jane.roe@mailbox.test") || strings.Contains(strings.ToLower(out), "kestrel") {
		t.Errorf("off and a term: %q", out)
	}
	_, err = ParseList("Jane\n(unclosed\n")
	var r *msg.Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Cause, "line 2") {
		t.Errorf("a bad regex: %v; want a refusal naming line 2", err)
	}
	if _, err := ParseList("off:no-such-label\n"); err == nil {
		t.Error("off of an unknown label is taken")
	}
}

// The list loads from the path of the setting; a missing file gives the public list alone.
func TestLoad(t *testing.T) {
	read := func(p string) ([]byte, error) {
		if p == "/h/jdoe/.se/private.local" {
			return []byte(seededList), nil
		}
		return nil, fs.ErrNotExist
	}
	l, err := Load(Config{List: DefaultList}, "/h/jdoe", read)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if out, _ := l.Scrub("Jane Roe"); out != "<"+LabelPrivate+">" {
		t.Errorf("the loaded list: %q", out)
	}
	l, err = Load(Config{List: "/elsewhere"}, "/h/jdoe", read)
	if err != nil || len(l.patterns) != len(publicPatterns()) {
		t.Errorf("a missing list: %v, %+v; want the public list alone", err, l)
	}
}
