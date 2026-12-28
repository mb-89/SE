package state

import (
	"strings"
	"testing"
)

// A part of a file ends at the next heading of its level or above; a heading in code is none.
func TestBelow(t *testing.T) {
	const text = "# Spec\n\n## 1. Stories\nS1\n### One\n```md\n## 2. Use cases\n```\nS2\n## 2. Use  cases ##\nUC1\n# Annex\nA\n"
	for heading, want := range map[string]string{"1. Stories": "S1\n### One\n```md\n## 2. Use cases\n```\nS2", "2. use cases": "UC1", "One": "```md\n## 2. Use cases\n```\nS2", "Annex": "A\n"} {
		body, before, ok := Below(text, heading)
		if !ok || body != want {
			t.Errorf("%s: %q, %t", heading, body, ok)
		}
		if first := strings.Split(text, "\n")[before]; ok && !strings.HasPrefix(body, first) {
			t.Errorf("%s: %d lines before %q", heading, before, body)
		}
	}
	for text, want := range map[string]string{
		"## A\n```se state``` shows it.\n## B\nx":   "```se state``` shows it.", // no block of code begins there
		"## A\n````\n```\n## B\n```\n````\n## B\nx": "````\n```\n## B\n```\n````",
		"## **A**\ny\n## B":                         "y",
		"## A\r\ny\r\n## B\r\n":                     "y\r",
	} {
		if body, _, ok := Below(text, "A"); !ok || body != want {
			t.Errorf("%q: %q, %t; want %q", text, body, ok, want)
		}
	}
	if body, _, ok := Below("## Stories in C#\ny\n", "Stories in C#"); !ok || body != "y\n" {
		t.Errorf("a heading that ends in #: %q, %t", body, ok)
	}
	if n := Headings("## A\n\n```\n## A\n```\n### a\n", "A"); n != 2 {
		t.Errorf("%d headings", n)
	}
	if _, _, ok := Below(text, "3. Requirements"); ok {
		t.Error("a heading that is not there")
	}
}
