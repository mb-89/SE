package guard

import (
	"strings"
	"testing"

	"se/internal/msg"
)

// Every call of GitHub's GraphQL is refused, so that each call of GitHub is one that the guard can read. Other calls
// pass. The person can switch the rule off.
func TestNoGraphQLOfGitHub(t *testing.T) {
	h := served(t, "")
	for _, line := range []string{"gh api graphql -f query=x", "gh api -H a:b /graphql -F query=@q.graphql",
		"for n in 1 2; do gh api graphql -f query=x; done", "eval 'gh api graphql -f query=x'",
		"curl -X POST https://api.github.com/graphql -d @q.json", "curl -H a:b api.github.com/graphql",
		"wget https://ghe.example/api/graphql"} {
		v := verdict(t, h, action("agent", "hook", "bash", line))
		if v.Allow || v.Guard != GraphQL || !strings.Contains(v.Remedy, "REST") {
			t.Errorf("%s: %+v; want refused by %s", line, v, GraphQL)
		}
	}
	if v := verdict(t, h, action("agent", "hook", "pwsh", "gh api graphql -f query=x")); v.Allow || v.Guard != GraphQL {
		t.Errorf("in pwsh: %+v; want refused", v)
	}
	for _, line := range []string{"gh api repos/o/r/pulls", "gh api repos/$R/pulls -f body=graphql",
		"curl https://example.com/graphql", "grep -rn graphql .", "gh api search/code -f q=graphql"} {
		if v := verdict(t, h, action("agent", "hook", "bash", line)); !v.Allow || v.Guard == GraphQL {
			t.Errorf("%s: %+v; want allowed", line, v)
		}
	}
	h.GivenMessages(SettingsName, &msg.Settings{Key: "guard." + GraphQL, Value: "off", Source: "project", By: "person", Why: "a try"})
	if v := verdict(t, h, action("agent", "hook", "bash", "gh api graphql -f query=x")); !v.Allow {
		t.Errorf("switched off: %+v; want it to pass", v)
	}
}
