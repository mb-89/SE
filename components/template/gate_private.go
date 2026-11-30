package template

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	publiccheck "se/components/public-check"
)

// The private terms of a GitHub write (guidance/project/public-safety.md, work issue
// public-writes-check-private-terms): every write's text is checked against the public check's
// lists, a free one too; a term refuses the write to a public repository and is warned about in a
// private one's, each answer naming the target repository, whether it is public, the field and the
// list, never the term.

// visibilities is what the gate knows of a repository's visibility, by repository, for this process.
var visibilities = struct {
	sync.Mutex
	of map[string]string
}{of: map[string]string{}}

// visibility is `public` or `private`, as GitHub answers for repo (the world's REST read of the
// repository itself); `public` where it cannot tell, so a write the gate cannot place is held to
// the stricter rule.
func (g *gate) visibility(repo, root string) string {
	visibilities.Lock()
	defer visibilities.Unlock()
	if seen, ok := visibilities.of[repo]; ok {
		return seen
	}
	seen := "public"
	if g.world.REST != nil {
		if answer, err := g.world.REST(root, repo, ""); err == nil && answer["private"] == true {
			seen = "private"
		}
	}
	visibilities.of[repo] = seen
	return seen
}

// privateAnswer is the gate's answer on the private terms of w: a refusal where one stands in a
// public repository's text and the switch is not warn, a warning otherwise; a warning where the
// checkout at lists keeps no local list, which the check cannot read then; "" otherwise.
func (g *gate) privateAnswer(w *write, lists string, terms []Finding, switched, template string) string {
	visible := g.visibility(w.repo, lists)
	target := fmt.Sprintf("%s in %s (%s)", w.action, w.repo, visible)
	_, err := os.Stat(publiccheck.LocalListPath(lists))
	unlisted := err != nil
	missing := fmt.Sprintf("SE's gate cannot check this write (%s) against the private list: %s keeps no %s, so only the public list was read",
		target, lists, publiccheck.LocalFile)
	if len(terms) == 0 {
		if unlisted {
			return gateContext(missing)
		}
		return ""
	}
	var named []string
	for _, f := range terms {
		named = append(named, f.Field+": "+f.Fix)
	}
	of := ""
	if template != "" {
		of = fmt.Sprintf(" (the %s template)", template)
	}
	tail := ""
	if unlisted {
		tail = ". " + missing
	}
	if visible == "public" && switched != Warn {
		return deny(fmt.Sprintf("SE's gate refused this write (%s)%s: a public repository is publishable at any time, and %s%s",
			target, of, strings.Join(named, "; "), tail))
	}
	return gateContext(fmt.Sprintf("SE's gate let this write (%s)%s through, as the repository is private: %s; it is never moved to a public repository as it stands%s",
		target, of, strings.Join(named, "; "), tail))
}

// noted is answer with the private check's warning said after it, a context of its own where the
// answer is none.
func noted(answer, said string) string {
	if said == "" {
		return answer
	}
	if answer == "" {
		return said
	}
	var warned, data map[string]map[string]string
	if json.Unmarshal([]byte(said), &warned) != nil || json.Unmarshal([]byte(answer), &data) != nil {
		return answer
	}
	note, output := warned["hookSpecificOutput"]["additionalContext"], data["hookSpecificOutput"]
	if _, denied := output["permissionDecisionReason"]; denied {
		return deny(output["permissionDecisionReason"] + "\n" + note)
	}
	return gateContext(output["additionalContext"] + "\n" + note)
}
