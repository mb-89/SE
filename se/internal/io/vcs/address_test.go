package vcs

import (
	"slices"
	"strings"
	"testing"
)

// SE reads from the settings where a push goes, and git remote -v says the same, whichever settings change the address.
func TestRealPushAddresses(t *testing.T) {
	r := keptRepo(t)
	for _, set := range [][]string{
		{"remote.one.url", "https://a.invalid/x.git"},
		{"remote.two.url", "https://b.invalid/x.git"},
		{"remote.two.pushurl", "short:x.git"},
		{"remote.six.url", "short:six.git"},
		{"url.https://long.invalid/.insteadOf", "short:"},
		{"remote.ten.url", "https://c.invalid/one.git"},
		{"--add", "remote.ten.url", "https://d.invalid/two.git"},
		{"url.ssh://push.invalid/.pushInsteadOf", "https://c.invalid/"},
		{"url.ssh://deep.invalid/.pushInsteadOf", "https://a.invalid/"},
	} {
		run(t, r.Dir, append([]string{"config"}, set...)...)
	}
	q := real(t, &Real{Dir: r.Dir})
	out, err := q.git("", "remote", "-v")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "two", "six", "ten"} {
		var want []string
		for _, l := range lines(out) {
			if n, a, _ := strings.Cut(l, "\t"); n == name && strings.HasSuffix(a, " (push)") {
				want = append(want, strings.TrimSuffix(a, " (push)"))
			}
		}
		if got, _, err := q.pushAddresses(name); err != nil || !slices.Equal(got, want) || len(want) == 0 {
			t.Errorf("%s: %q, %v; git says %q", name, got, err, want)
		}
	}
}
