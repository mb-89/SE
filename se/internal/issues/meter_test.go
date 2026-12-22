package issues

import (
	"strings"
	"testing"
	"time"
)

// IF6.b: a meter names each caller with its calls of the last hour, a 200 and a 304 apart; an older call goes, and the last
// rate that GitHub reported stays.
func TestMeterCountsAnHour(t *testing.T) {
	at := time.Date(2026, 12, 21, 14, 2, 0, 0, time.UTC)
	m := NewMeter(func() time.Time { return at })
	if got := m.Text(); got != "GitHub, last hour: 0 calls; rate not reported" {
		t.Errorf("empty: %q", got)
	}
	m.Add(Call{Caller: "old", Way: "gh"})
	at = at.Add(30 * time.Minute)
	m.Add(Call{Caller: "se", Way: "forge", Answered: true, Rate: Rate{Limit: 5000, Remaining: 4211, Used: 789}})
	m.Add(Call{Caller: "se", Way: "forge", Answered: true, Conditional: true, Free: true, Rate: Rate{Limit: 5000, Remaining: 4210, Used: 790}})
	m.Add(Call{Caller: "chat s-1", Way: "gh", Repeats: true})
	m.Add(Call{Caller: "chat s-1", Way: "gh"})
	m.Add(Call{Caller: "chat s-1", Way: "curl"})
	at = at.Add(30 * time.Minute)
	want := `GitHub, last hour: 5 calls; 2 with a known answer: 1 conditional, 1 free (304), 1 paid; 1 of them in a loop or for all pages, so GitHub got more; rate left 4210 of 5000 (used 790) at 14:32
  chat s-1: 3 calls; 1 of them in a loop or for all pages, so GitHub got more (gh 2, curl 1)
  se: 2 calls, 1 conditional, 1 free (304), 1 paid (forge 2)`
	if got := m.Text(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	at = at.Add(31 * time.Minute)
	if m.Add(Call{Caller: "new", Way: "gh"}); strings.Contains(m.Text(), "s-1") || len(m.minutes) != 1 {
		t.Errorf("after an hour: %d minutes\n%s", len(m.minutes), m.Text())
	}
}
