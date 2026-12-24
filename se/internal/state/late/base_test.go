package late

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// A checkpoint that se step done of an older SE gave a gate has a reason, and nobody reviewed the gate there: the review after a
// change begins at the last real one.
// serves: F37.e
func TestAReasonIsNoReview(t *testing.T) {
	g := vcs.NewFake(files.NewFake(files.Rules{}))
	g.Init("main")
	mark := func(more ...sio.Trailer) string {
		id, err := g.CommitEmpty("gate-5", append(sio.Trailers{{Key: "SE-Step", Value: "gate-5"}}, more...))
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	want := mark()
	mark(sio.Trailer{Key: "SE-Reason", Value: "it holds"})
	if got, ok, err := Base(g, state.Step{Step: wstate.Step{ID: "gate-5"}}); got.ID != want || !ok || err != nil {
		t.Errorf("the base is %s %v %v; want the review %s", got.ID, ok, err, want)
	}
}
