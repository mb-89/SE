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
	if _, _, ok := Below(text, "3. Requirements"); ok {
		t.Error("a heading that is not there")
	}
}
