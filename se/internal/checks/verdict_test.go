package checks

import (
	"fmt"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// aFinding gives a finding of rule at severity for the element tests.
func aFinding(rule, severity string, n int) msg.Finding {
	return New(rule, severity, fmt.Sprintf("docs/f%d.md", n), 0, "", "cause "+rule, "expect "+rule, "fix "+rule)
}

// V-1, the card: dev refuses on an open error, and passes on a warning.
func TestDevRefusesOnErrorPassesOnWarning(t *testing.T) {
	if v := Judge("4f2a1c", "dev", []msg.Finding{aFinding("a", "error", 1)}); v.Allow {
		t.Errorf("dev with an error: %+v; want refused", v)
	}
	if v := Judge("4f2a1c", "dev", []msg.Finding{aFinding("a", "critical", 1)}); v.Allow {
		t.Errorf("dev with a critical finding: %+v; want refused", v)
	}
	if v := Judge("4f2a1c", "dev", []msg.Finding{aFinding("a", "warning", 1)}); !v.Allow || v.Check() != nil {
		t.Errorf("dev with a warning: %+v; want allowed", v)
	}
}

// V-2, the card: release refuses on a warning.
func TestReleaseRefusesOnWarning(t *testing.T) {
	v := Judge("4f2a1c", "release", []msg.Finding{aFinding("a", "warning", 1)})
	if v.Allow || v.Cause == "" || v.Expectation == "" || v.Remedy == "" || v.Check() != nil {
		t.Errorf("release with a warning: %+v; want refused with Q5", v)
	}
	if v := Judge("4f2a1c", "release", nil); !v.Allow {
		t.Errorf("release with no finding: %+v; want allowed", v)
	}
}

// V-3: info never blocks.
func TestInfoNeverBlocks(t *testing.T) {
	fs := []msg.Finding{aFinding("a", "info", 1), aFinding("b", "info", 2)}
	for _, target := range []string{"dev", "release"} {
		if v := Judge("4f2a1c", target, fs); !v.Allow || !strings.Contains(v.Reason, "2 info") {
			t.Errorf("%s with info: %+v; want allowed, the reason counting 2 info", target, v)
		}
	}
}

// V-4: finding.links.missing set to warning lets dev pass and release refuse; off drops it.
func TestLevelFromSettings(t *testing.T) {
	items := kit.Load(t, "item/plan-links-f99.yaml")
	for _, c := range []struct {
		value      string
		dev, relea bool
	}{{"warn", true, false}, {"warning", true, false}, {"off", true, true}, {"error", false, false}, {"", false, false}} {
		var settings sio.Value
		if c.value != "" {
			settings.Messages = []msg.Message{&msg.Settings{Stamp: msg.Stamp{Type: "settings", V: 1},
				Key: "finding." + RuleLinksMissing, Value: c.value, Origin: "session", By: "person"}}
		}
		for target, want := range map[string]bool{"dev": c.dev, "release": c.relea} {
			v := NewVerdicts().judge("4f2a1c", target, items, settings)
			if v.Allow != want {
				t.Errorf("finding.links.missing %q, %s: allow %v; want %v (%+v)", c.value, target, v.Allow, want, v)
			}
		}
	}
}

// V-5: a refusal names at most three findings, then how many more.
func TestCauseListsAtMostThree(t *testing.T) {
	var fs []msg.Finding
	for i := range 5 {
		fs = append(fs, aFinding("a", "error", i))
	}
	v := Judge("4f2a1c", "dev", fs)
	named := 0
	for _, f := range fs {
		if strings.Contains(v.Cause, f.ID) {
			named++
		}
	}
	if v.Allow || named != 3 || !strings.Contains(v.Cause, "and 2 more") || !strings.Contains(v.Cause, "5 open") {
		t.Errorf("the cause %q names %d of 5 findings; want 3, the count 5 and \"and 2 more\"", v.Cause, named)
	}
	if !strings.Contains(v.Remedy, "se cfg set finding.a warning") {
		t.Errorf("the remedy %q does not say how to lower the level", v.Remedy)
	}
}

// V-6: the same tree and items give the kept verdict; a changed item or setting gives a new one.
func TestVerdictReused(t *testing.T) {
	e := NewVerdicts()
	items := kit.Load(t, "item/clean-tree.yaml")
	first := e.judge("4f2a1c", "dev", items, sio.Value{})
	if again := e.judge("4f2a1c", "dev", items, sio.Value{}); again != first || e.runs != 1 {
		t.Errorf("the same tree ran %d times; want 1 and the kept verdict", e.runs)
	}
	if e.judge("4f2a1c", "release", items, sio.Value{}); e.runs != 2 {
		t.Errorf("another target ran %d times in all; want 2", e.runs)
	}
	changed := kit.Load(t, "item/plan-links-f99.yaml")
	if v := e.judge("4f2a1c", "dev", changed, sio.Value{}); v.Allow || e.runs != 3 {
		t.Errorf("a changed item: %+v after %d runs; want a new refusal", v, e.runs)
	}
	off := sio.Value{Messages: []msg.Message{&msg.Settings{Stamp: msg.Stamp{Type: "settings", V: 1},
		Key: "finding." + RuleLinksMissing, Value: "off", Origin: "session", By: "person"}}}
	if v := e.judge("4f2a1c", "dev", changed, off); !v.Allow || e.runs != 4 {
		t.Errorf("a changed setting: %+v after %d runs; want a new verdict that allows", v, e.runs)
	}
}

// V-7: the link rule: a link to a held id, to a path, to a file name and in a link field resolves; a missing target
// in the body and in a link field each give one error finding in the one shape.
func TestLinkRule(t *testing.T) {
	item := func(p, id, body string, links ...any) msg.Message {
		fields := map[string]any{"title": "t"}
		if id != "" {
			fields["id"] = id
		}
		if links != nil {
			fields["links"] = links
		}
		return &msg.Item{Stamp: msg.Stamp{Type: "item", V: 1}, Path: p, Template: "requirement/1", Hash: p,
			Fields: fields, Body: body}
	}
	items := []msg.Message{
		item("docs/a.md", "A1", "[[B2]] [[docs/c]] [[c|the c]] [[d#part]] [[<name>]]", "B2"),
		item("docs/b.md", "B2", "see [[X9]] and again [[X9]]", "Y8", "[[A1]]"),
		item("docs/c.md", "", ""),
		item("docs/d.md", "", ""),
	}
	fs := LinkFindings(items)
	got := map[string]msg.Finding{}
	for _, f := range fs {
		got[f.ID] = f
		if err := f.Check(); err != nil || f.Severity != "error" || f.Rule != RuleLinksMissing ||
			f.Link != "se help links.missing" {
			t.Errorf("finding %s is not in the shape: %v %+v", f.ID, err, f)
		}
	}
	for _, id := range []string{"links.missing@docs/b.md#X9", "links.missing@docs/b.md#Y8"} {
		if _, ok := got[id]; !ok {
			t.Errorf("no finding %s; got %v", id, keys(got))
		}
	}
	if len(fs) != 2 {
		t.Errorf("%d findings: %v; want 2", len(fs), keys(got))
	}
	if f := got["links.missing@docs/b.md#X9"]; f.Cause != "link [[X9]] names no item" ||
		f.Expectation != "every link names an existing item" || f.Remedy != "fix the link or add X9" {
		t.Errorf("the finding of X9: %+v; want the texts of the findings/checks example", f)
	}
}

func keys(m map[string]msg.Finding) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
