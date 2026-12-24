package state

import (
	"cmp"
	_ "embed"
	"strings"

	sio "se/internal/io"
)

// The hooks of Git that SE brings into a project (PS3.4). They ask the sentinel at the moment of an act (se hook <name>); its rules for
// them stand in se/internal/guard/acts.go.

// hookText is the one script for all hooks of Git that SE needs: Git gives it the name of the hook.
//
//go:embed githook.sh
var hookText string

// GitHooks are the hooks of Git that SE needs, each with what nobody judges where it is missing.
func GitHooks() map[string]string {
	return map[string]string{
		"commit-msg": "a commit on the default branch, a record of SE in a message",
		"post-merge": "a merge on the default branch",
		"pre-push":   "a push to the default branch, the release branch or a tag, a forced push",
	}
}

// SetHooks makes the hooks of Git in the repository of x, with release as its release branch, and says what is missing: ""
// when all are there. A hook that the repository has itself stays, and nothing runs in its place.
func SetHooks(x sio.IO, release string) string {
	if x.VCS == nil || x.Install == "" {
		return ""
	}
	dev, _, err := x.VCS.DefaultBranch()
	if err != nil {
		dev = "main"
	}
	text := strings.NewReplacer("@se@", quoted(x.Install+"/bin/se"), "@dev@", quoted(dev),
		"@release@", quoted(cmp.Or(release, "release"))).Replace(hookText)
	var missing []string
	at := ""
	hooks := GitHooks()
	for _, n := range []string{"commit-msg", "post-merge", "pre-push"} {
		other, err := x.VCS.SetHook(n, text)
		switch {
		case err != nil:
			missing, at = append(missing, hooks[n]), "SE cannot write its hooks of Git ("+err.Error()+")"
		case other != "":
			missing, at = append(missing, hooks[n]), "the repository has its own hooks of Git ("+other+"), and SE leaves them"
		}
	}
	if missing == nil {
		return ""
	}
	return at + ": no hook of SE judges " + strings.Join(missing, "; ") +
		"; remedy: do these acts through se push and se release"
}

// quoted gives s as one word of sh.
func quoted(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
