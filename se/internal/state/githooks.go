package state

import (
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"maps"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/keep"
)

// The hooks of Git that SE brings into a project (PS3.4). They ask the sentinel at the moment of an act (se hook <name>); its rules for
// them stand in se/internal/sentinel/acts.go.

// hookText is the one script for all hooks of Git that SE needs: Git gives it the name of the hook.
//
//go:embed githook.sh
var hookText string

// GitHooks are the hooks of Git that SE needs, each with what nobody judges where it is missing.
func GitHooks() map[string]string {
	return map[string]string{
		"commit-msg": "a commit on the default branch, a record of SE in a message, a file that no commit takes",
		"post-merge": "a merge on the default branch",
		"pre-push":   "a push to the default branch, the release branch or a tag, a forced push, a branch that a push deletes, the files that a push by hand sends",
	}
}

// script gives the hook for the repository of x.
func script(x sio.IO, release string) string {
	dev, _, err := x.VCS.DefaultBranch()
	if err != nil {
		dev = "main"
	}
	return strings.NewReplacer("@se@", sio.Quote(x.Install+"/bin/se"), "@dev@", sio.Quote(dev),
		"@release@", sio.Quote(cmp.Or(release, "release"))).Replace(hookText)
}

// olderDir is the folder of hooks that se pre-push --on of an older SE named to Git.
const olderDir = ".githooks"

// StartHooks is SetHooks at the start of a session, and where the person switches the check of their pushes on again. moved says in one line
// that the check of an older SE stood in olderDir, and stands in SE's hook now; or that nobody knows whose that folder is.
func StartHooks(x sio.IO, release string) (moved, missing string) {
	names, why, others := setHooks(x, release)
	missing = lacks(names, why)
	if others["pre-push"] != olderDir || x.Files == nil {
		return "", missing
	}
	moved, done := adopt(x)
	if done {
		missing = SetHooks(x, release)
	}
	return moved, missing
}

// adopt takes the setting away that names olderDir to Git. It does so only where the folder holds the script of SE as SE wrote it, and
// nothing else: any other folder is the person's, also one that this branch does not have.
func adopt(x sio.IO) (says string, done bool) {
	ps, err := x.Files.List(olderDir)
	if errors.Is(err, sio.ErrNotFound) || err == nil && len(ps) == 0 {
		return "Git looks for its hooks in " + olderDir + ", which is not in this branch, so no hook runs, also no check of the person's pushes. Tell the person. " +
			"Did se pre-push --on set it, they run: git config --unset core.hooksPath; then se pre-push --on", false
	}
	if err != nil || len(ps) != 1 {
		return "", false
	}
	b, err := x.Files.Read(olderDir + "/pre-push")
	if sum := sha256.Sum256([]byte(keep.LF(string(b)))); err != nil || !slices.Contains([]string{ // of each text that se pre-push --on wrote
		"4f83980cc0215c8c8df7664b1a3961509e163e7f31c820db4397c6f053a1e55a",
		"6ab9b6358f14fb3a2d1baa6c9be52ea7a561acb35f15996e9c8254230e2cd612",
		"897cd645d2e4e0c00ce85d689772da0d2b942f6c1a985dc747e6f872205a3f7a",
	}, hex.EncodeToString(sum[:])) {
		return "", false
	}
	if x.VCS.SetConfig("se.pre-push", "true") != nil || x.VCS.SetConfig("core.hooksPath", "") != nil {
		return "", false
	}
	return "SE moved its check of the person's pushes by hand from " + olderDir + " into its hook .git/hooks/pre-push. Tell the person. " +
		"Back: git config core.hooksPath " + olderDir, true
}

// SetHooks makes the hooks of Git in the repository of x, with release as its release branch, and says what is missing: ""
// when all are there. A hook that the repository has itself stays, and nothing runs in its place.
func SetHooks(x sio.IO, release string) string {
	names, why, _ := setHooks(x, release)
	return lacks(names, why)
}

// lacks says in one line what nobody judges where the hooks names are missing.
func lacks(names []string, why string) string {
	if len(names) == 0 {
		return ""
	}
	var acts []string
	for _, n := range names {
		acts = append(acts, GitHooks()[n])
	}
	return why + ": no hook of SE judges " + strings.Join(acts, "; ") +
		hooksRemedy + "do these acts through se push and se release"
}

// hooksRemedy stands between what is missing and what helps.
const hooksRemedy = "; remedy: "

// MissingHooks is SetHooks, with the names of the hooks that are missing.
func MissingHooks(x sio.IO, release string) []string {
	names, _, _ := setHooks(x, release)
	return names
}

// setHooks makes the hooks. It gives the names of those that are missing and why, and what the repository has in place of each hook.
func setHooks(x sio.IO, release string) (missing []string, why string, others map[string]string) {
	if x.VCS == nil || x.Install == "" {
		return nil, "", nil
	}
	names := slices.Sorted(maps.Keys(GitHooks()))
	others, err := x.VCS.SetHooks(script(x, release), names...)
	for _, n := range names {
		switch other := others[n]; {
		case err != nil:
			missing, why = append(missing, n), "SE cannot write its hooks of Git ("+err.Error()+")"
		case other != "":
			missing, why = append(missing, n), "the repository has its own hooks of Git ("+other+"), and SE leaves them"
		}
	}
	return missing, why, others
}
