package state

import (
	"testing"

	sio "se/internal/io"
)

// serves: F61.d
// The verdict of the person counts whatever name Git gives them. A report needs a name that says something.
func TestAVerdictCountsWithAnyName(t *testing.T) {
	for _, name := range []string{"Kim Example", "J", "J.", "\u674e", "Na", "Null"} {
		v, ok := VerdictIn(sio.Commit{ID: "c1", Trailers: sio.Trailers{{Key: TrailerVerdict, Value: Verdict{Word: WithFixes, By: name}.Line()}}})
		if !ok || v.Word != WithFixes || v.By == "" {
			t.Errorf("%q: %+v, %v", name, v, ok)
		}
	}
	if _, ok := VerdictIn(sio.Commit{Trailers: sio.Trailers{{Key: TrailerVerdict, Value: "passed"}}}); ok {
		t.Error("a verdict of nobody counts")
	}
	if _, ok := verdictOf("passed, by tbd"); ok {
		t.Error("a report with a name to come has a verdict")
	}
}
