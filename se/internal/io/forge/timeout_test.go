package forge

import (
	"testing"
	"time"
)

// A request to GitHub that gets no answer ends: the queue refreshes one at a time, so one that hangs would keep the
// queue old for good, with no word.
func TestARequestEnds(t *testing.T) {
	r, err := NewFrom(map[string]string{"GH_TOKEN": "t"}, nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if d := r.Client.Timeout; d <= 0 || d > time.Minute {
		t.Errorf("a request may take %s; want an end within a minute", d)
	}
}
