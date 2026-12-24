package trail

import (
	"errors"
	"fmt"
	"slices"

	sio "se/internal/io/port"
	"se/internal/io/programs/quote"
)

// TrailerPush is the trailer of the merge commit that se push makes on the default branch.
const TrailerPush = "SE-Push-Dev"

// Behind says that the default branch of the remote has commits that HEAD lacks, as this machine knows it from the last fetch;
// "" for none, and where there is no remote. It asks no remote.
func Behind(g interface {
	DefaultBranch() (branch, remote string, err error)
	Head(ref string) (sio.Commit, error)
	Log(ref string) ([]sio.Commit, error)
}) (string, error) {
	main, remote, err := g.DefaultBranch()
	if err != nil || remote == "" {
		return "", nil // no default branch: se push says so
	}
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return "", nil // no commit yet
	}
	far := "refs/remotes/" + remote + "/" + main
	if _, err := g.Head(far); errors.Is(err, sio.ErrNotFound) {
		return "", nil // nothing was fetched yet
	} else if err != nil {
		return "", err
	}
	more, err := g.Log("HEAD.." + far)
	more = slices.DeleteFunc(more, func(c sio.Commit) bool { return c.Trailers.Get(TrailerPush) != "" }) // the join that a push made, of this work or beside the commits that it brought
	if err != nil || len(more) == 0 {
		return "", err
	}
	has := fmt.Sprintf("%d commits that are", len(more))
	if len(more) == 1 {
		has = "1 commit that is"
	}
	return fmt.Sprintf("behind: %s/%s has %s not here, as the last git fetch saw it; git merge %s brings them in", remote, main, has, quote.Word(remote+"/"+main)), nil
}
