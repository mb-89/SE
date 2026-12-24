package voice

import (
	"maps"
	"os"
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"
)

// The rules on invented messages of an agent, which a reader judged before (testdata/messages.yaml): a hint that is wrong costs more
// than a break that nobody sees, so at most one message of twenty may have a finding of a rule that the reader does not share.
// serves: F32.h, F32.i
func TestFewFalseAlarms(t *testing.T) {
	b, err := os.ReadFile("testdata/messages.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Messages []struct {
			Text   string
			Looked bool
			Breaks []string
		}
	}
	if err := yaml.Unmarshal(b, &doc); err != nil || len(doc.Messages) < 30 {
		t.Fatalf("%d messages, %v; want at least 30", len(doc.Messages), err)
	}
	type count struct{ right, wrong, unseen int }
	rules := map[string]*count{"chk-009": {}, "chk-011": {}, "chk-021": {}, "chk-022": {}, "vce-001": {}}
	for i, m := range doc.Messages {
		got := map[string]string{}
		fs := Check(m.Text, nil)
		if !m.Looked {
			fs = append(fs, Unchecked(m.Text)...)
		}
		for _, f := range fs {
			got[f.Rule] = f.Cause
		}
		for rule, n := range rules {
			switch cause, found := got[rule]; {
			case found && slices.Contains(m.Breaks, rule):
				n.right++
			case found:
				n.wrong++
				t.Logf("false alarm of %s in message %d: %s", rule, i+1, cause)
			case slices.Contains(m.Breaks, rule):
				n.unseen++
				t.Logf("%s does not see message %d: %s", rule, i+1, m.Text)
			}
		}
	}
	for _, rule := range slices.Sorted(maps.Keys(rules)) {
		n := *rules[rule]
		t.Logf("%s: %d right, %d false alarms, %d not seen, in %d messages", rule, n.right, n.wrong, n.unseen, len(doc.Messages))
		if n.wrong*20 > len(doc.Messages) {
			t.Errorf("%s: %d false alarms in %d messages; want at most one in twenty", rule, n.wrong, len(doc.Messages))
		}
		if n.right == 0 {
			t.Errorf("%s finds nothing", rule)
		}
	}
}
