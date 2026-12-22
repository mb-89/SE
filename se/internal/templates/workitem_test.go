package templates

import (
	"testing"
)

// The work item templates (PS2.6). The tests get them only through Load (W11), and the fixtures are copies in
// testdata, so no other package's files change the result.

func workItems(t *testing.T) *Set {
	t.Helper()
	set, found := Load(Default())
	if len(found) > 0 {
		t.Fatalf("the default templates give findings: %v", found)
	}
	return set
}

// T-1
func TestWorkItemTemplatesLoad(t *testing.T) {
	set := workItems(t)
	for _, n := range []string{"Card", "DesignInput", "DesignOutput", "Part"} {
		tm := set.Get(n)
		if tm == nil {
			t.Errorf("template %s not in the set %v", n, set.Names())
			continue
		}
		if tm.Schema == nil {
			t.Errorf("template %s has no schema", n)
		}
	}
}

// T-10 (W10)
func TestSchemaOfOpenSections(t *testing.T) {
	tm := workItems(t).Get("DesignInput")
	if tm == nil || tm.Schema == nil {
		t.Fatal("DesignInput has no schema")
	}
	body, _ := tm.Schema["properties"].(map[string]any)["body"].(map[string]any)
	secs, _ := body["properties"].(map[string]any)["sections"].(map[string]any)
	if secs == nil {
		t.Fatalf("no schema for body.sections: %v", body)
	}
	if _, closed := secs["additionalProperties"]; closed {
		t.Errorf("body.sections is closed in the schema: %v", secs)
	}
}
