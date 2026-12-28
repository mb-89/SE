package outputs

import (
	sio "se/internal/io"
	"se/internal/vc"
)

// Blessed gives the trailers of the merge of a blessed step, as the flow tool writes them: the bless, and the evidence that the
// newest checkpoint of the step names.
func Blessed(g sio.VersionControl, step string) (sio.Trailers, error) {
	ts := sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#7"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-22T21:08:00Z"}, {Key: vc.TrailerBlessedBy, Value: vc.ByPerson}, {Key: vc.TrailerStep, Value: step}}
	cs, _, err := g.Trailed("HEAD", vc.TrailerStep)
	for _, c := range vc.Marks(cs) {
		if c.Trailers.Get(vc.TrailerStep) == step {
			return append(ts, evidence(c)...), err
		}
	}
	return ts, err
}

// Squashed gives the trailers of the squash of the commits, as the flow tool writes them: the newest checkpoint of each step,
// oldest first, and then the lines of the bless.
func Squashed(commits []sio.Commit, bless sio.Trailers) sio.Trailers {
	seen := map[string]bool{bless.Get(vc.TrailerStep): true}
	out := bless
	for _, c := range vc.Marks(commits) {
		if step := c.Trailers.Get(vc.TrailerStep); !seen[step] && c.Trailers.Get(vc.TrailerOutput) != "" {
			seen[step] = true
			mark := append(sio.Trailers{{Key: vc.TrailerStep, Value: step}}, evidence(c)...)
			if r := c.Trailers.Get("SE-Review"); r != "" {
				mark = append(mark, sio.Trailer{Key: "SE-Review", Value: r})
			}
			out = append(mark, out...)
		}
	}
	return out
}

func evidence(c sio.Commit) (out sio.Trailers) {
	for _, key := range []string{vc.TrailerInputs, vc.TrailerOutput} {
		if v := c.Trailers.Get(key); v != "" {
			out = append(out, sio.Trailer{Key: key, Value: v})
		}
	}
	return out
}
