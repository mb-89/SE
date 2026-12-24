package trail

import (
	"slices"
	"testing"

	sio "se/internal/io"
)

// The message of a squash has the checkpoints of its branch, oldest first, and the bless last: each is a mark of its own.
func TestMarksOfASquash(t *testing.T) {
	ts := func(kv ...string) (out sio.Trailers) {
		for i := 0; i < len(kv); i += 2 {
			out = append(out, sio.Trailer{Key: kv[i], Value: kv[i+1]})
		}
		return out
	}
	for _, c := range []struct {
		name string
		have sio.Trailers
		want []sio.Trailers
	}{
		{"a checkpoint", ts("SE-Step", "1", "SE-Version", "9", "SE-Inputs", "a"), []sio.Trailers{ts("SE-Step", "1", "SE-Version", "9", "SE-Inputs", "a")}},
		{"a squash with a blessed step", ts("Release-Note", "x", "SE-Step", "1", "SE-Output", "a", "SE-Step", "2", "SE-Issue", "o/r#1", "SE-Blessed", "kim", "SE-Step", "3", "SE-Output", "c"),
			[]sio.Trailers{ts("SE-Issue", "o/r#1", "SE-Blessed", "kim", "SE-Step", "3", "SE-Output", "c"), ts("SE-Step", "2"), ts("SE-Step", "1", "SE-Output", "a")}},
		{"a squash of a card", ts("SE-Step", "1", "SE-Issue", "o/r#1", "SE-Blessed", "kim"), []sio.Trailers{ts("SE-Step", "1")}},
		{"no step", ts("SE-Issue", "o/r#1", "SE-Blessed", "kim"), nil},
	} {
		var got []sio.Trailers
		for _, m := range Marks([]sio.Commit{{ID: "c1", Trailers: c.have}}) {
			if m.ID != "c1" {
				t.Errorf("%s: the ID is %q", c.name, m.ID)
			}
			got = append(got, m.Trailers)
		}
		if !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("%s:\n%v, want\n%v", c.name, got, c.want)
		}
	}
}
