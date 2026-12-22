package checks

import "testing"

// A page of a docs site has an id and links of its own: its address in the site is no ID of an item, and an address of the
// site is no file. A file that it names is found from the top of the site too; a file that is nowhere is a finding.
func TestPagesOfADocsSite(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"site/docs/intro.md":     "---\nid: intro\n---\n[a](/docs/start) [b](../start?tab=2#x) [c](guide/use.md) [d](/img/x.png)\n",
		"site/v1/docs/intro.md":  "---\nid: intro\ntitle: Intro\n---\n[gone](guide/gone.md)\n",
		"site/docs/guide/use.md": "# Use\n",
		"site/docs/guide/b.md":   "---\nid: 1_b\n---\n[from the top](guide/use.md)\n",
		"README.md":              "[no ending](site/docs/intro) [gone](docs/none.md) [gone too](/site/none.md) [and this](none)\n",
	})
	for p, want := range map[string]string{"site/docs/intro.md": "", "site/docs/guide/b.md": "",
		"site/v1/docs/intro.md": "doc-001:the link guide/gone.md does not resolve: no site/v1/docs/guide/gone.md",
		"README.md": "doc-001:the link docs/none.md does not resolve: no docs/none.md; " +
			"doc-001:the link /site/none.md does not resolve: no site/none.md; doc-001:the link none does not resolve: no none"} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q; want %q", p, got, want)
		}
	}
}
