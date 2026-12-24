package shell

import (
	"regexp"
	"slices"
	"strings"
)

// githubGraphQL is an address of GitHub's GraphQL: on a github host, or the /api/graphql of an Enterprise server.
var githubGraphQL = regexp.MustCompile(`^(?:https?://)?(?:[^/]*github[^/]*/(?:api/)?|[^/]+/api/)graphql/?(?:\?.*)?$`)

// ghAPIValued are the options of gh api that take their value in the next word.
func ghAPIValued(w string) bool {
	return slices.Contains([]string{"-X", "-f", "-F", "-H", "-q", "-t", "-p", "--method", "--field", "--raw-field",
		"--header", "--jq", "--template", "--preview", "--input", "--hostname", "--cache"}, w)
}

// GraphQL says whether the simple command w calls GitHub's GraphQL: gh api graphql, or curl or wget with its address.
// unread: the endpoint of gh api is a word that the guard cannot read at all, so it may be graphql.
func GraphQL(w []string) (call, unread bool) {
	if len(w) < 2 {
		return false, false
	}
	switch prog := Program(w[0]); {
	case prog == "gh" && w[1] == "api":
		for i := 2; i < len(w); i++ {
			switch a := w[i]; {
			case ghAPIValued(a):
				i++
			case !strings.HasPrefix(a, "-"):
				whole := varName(a) != "" || strings.HasPrefix(a, "$(") || strings.HasPrefix(a, "`")
				return graphQL.MatchString(a), whole
			}
		}
	case prog == "curl" || prog == "wget":
		return slices.ContainsFunc(w[1:], githubGraphQL.MatchString), false
	}
	return false, false
}
